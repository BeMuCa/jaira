package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/epic"
	"github.com/BeMuCa/jaira/core/filter"
	"github.com/BeMuCa/jaira/core/gate"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/pr"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// openWebRepo is how 'jaira web' opens one repository: the epic portal's
// source and the board's are the same webSource, with its own store and syncer.
func openWebRepo(root string) (*web.Handle, error) {
	src, err := newWebSource(root)
	if err != nil {
		return nil, err
	}
	srv := &web.Server{Source: src}
	if src.y.Usable() == nil {
		srv.Fetch = func() error { return fetchInChild(src.root) }
		srv.Push = src.push
	}
	return &web.Handle{Server: srv, Board: src, Writer: src, Roadmap: src, Config: src, Search: src.Search, Root: src.root, StateDir: src.s.StateDir()}, nil
}

// WatchDirs are the directories a change in which the page shows live: the
// tickets and sessions, .jaira itself, where the tag registry is rewritten,
// the logbook, where a day's folder appears, and the milestone and lane
// directories.
func (w *webSource) WatchDirs() []string {
	return append([]string{w.s.TicketsDir(), w.s.SessionsDir(), w.s.LogbookDir(), filepath.Dir(tag.Path(w.root))}, w.mdDirs()...)
}

// mdDirs are the directories of markdown files besides the tickets that Board
// reads: the milestones and the lane files of every board.
func (w *webSource) mdDirs() []string {
	return append([]string{milestone.Dir(w.root), lane.ProjectLanesDir(w.root)}, lane.BoardLaneDirs(w.root)...)
}

// boardInputs are the files besides the tickets that Board reads: the tag
// registry and every regular file of mdDirs - the lane dirs also hold order,
// corrections and description, which LoadBoard reads. Scan stats them, so a
// change the watcher missed still moves the fingerprint.
func (w *webSource) boardInputs() []string {
	files := []string{tag.Path(w.root)}
	for _, d := range w.mdDirs() {
		es, _ := os.ReadDir(d)
		for _, e := range es {
			if e.Type().IsRegular() {
				files = append(files, filepath.Join(d, e.Name()))
			}
		}
	}
	return files
}

// partial splits a listing error: a PartialError is a warning and the tickets
// that did read are used, anything else is the error.
func partial(err error) (warnings []string, fatal error) {
	if err == nil {
		return nil, nil
	}
	var pe *ticket.PartialError
	if errors.As(err, &pe) {
		return pe.Problems, nil
	}
	return nil, err
}

// Board is the board 'jaira list' shows, read for the page in one go: the
// lanes of the board name, the tickets in each as ticketJSON prints them
// (newest change first, as the terminal board sorts them), the colours cards
// are drawn with, the sessions and what is wrong with the lane files. A ticket
// the filter q does not match is marked hidden, never left out.
func (w *webSource) Board(name, q string) (*web.Board, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	board, err := lane.NormalizeBoard(name)
	if err != nil {
		return nil, fmt.Errorf("%v: %w", err, web.ErrInvalid)
	}
	set, err := lane.LoadBoard(w.root, board)
	if errors.Is(err, lane.ErrNoSuchBoard) {
		return nil, fmt.Errorf("%v: %w", err, web.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	warnings := append([]string{}, set.Warnings...)
	all, err := w.s.List()
	problems, err := partial(err)
	if err != nil {
		return nil, err
	}
	warnings = append(warnings, problems...)

	now := w.clock()
	mine := onBoard(all, board)
	statuses := []string{}
	for _, t := range mine {
		statuses = append(statuses, t.Status)
	}
	sort.Slice(mine, func(i, j int) bool {
		if mine[i].UpdatedAt.Equal(mine[j].UpdatedAt) {
			return mine[i].ID < mine[j].ID
		}
		return mine[i].UpdatedAt.After(mine[j].UpdatedAt)
	})
	who := coreidentity.People(w.root).Canonical
	b := &web.Board{
		Board: board, Boards: append([]string{lane.DefaultBoardName}, lane.Boards(w.root)...),
		Lanes: []web.Lane{}, Tickets: map[string][]map[string]any{}, Tags: map[string]int{},
		Milestones: []web.MilestoneInfo{}, Logbook: []map[string]any{}, Sessions: []session.Session{}, Unsent: []string{}, Warnings: warnings,
	}
	if board == "" {
		b.Board = lane.DefaultBoardName
	}
	def := set.Default()
	for _, l := range set.Columns(statuses) {
		wl := webLane(l)
		wl.Default = def != nil && l.ID == def.ID
		b.Lanes = append(b.Lanes, wl)
		b.Tickets[l.ID] = []map[string]any{}
	}
	ix := link.Build(w.s, set, all)
	env := gate.Env{People: coreidentity.People(w.root), Lanes: set, All: all, Satisfied: ix.Satisfied, PR: prCacheWaiter(w.s)}
	isMe := coreidentity.Matcher(w.root)
	b.StaleAfterMS = session.StaleAfter.Milliseconds()
	epics := epic.Names(w.y, ix)
	ms, msErr := milestone.LoadAll(w.root)
	match := filter.Env{People: env.People, Epics: func() map[string][]string { return epics }}
	if msErr == nil {
		match.Milestones = milestone.Build(ms)
	}
	b.Marks = filter.Marks(q)
	query := filter.Parse(q)
	flags := func(t *ticket.Ticket) web.Card {
		c := cardFlags(t, set, env, isMe, now)
		c.Hidden = !query.Match(t, match)
		return c
	}
	for _, t := range mine {
		j := ticketJSONAs(t, set, who)
		j["card"] = flags(t)
		j["epics"] = epicsOf(epics, t.ID)
		b.Tickets[t.Status] = append(b.Tickets[t.Status], j)
	}
	b.ToFile = lane.ReadyToFile(set, mine)
	// Under the terminal lane, as the terminal board does; a ticket of another
	// board is that board's to show.
	for _, l := range w.s.LoggedSince(now, settings.Load().LogbookWindow()) {
		if lane.BoardOf(l.Ticket) != board {
			continue
		}
		j := ticketJSONAs(l.Ticket, set, who)
		j["card"] = flags(l.Ticket)
		j["epics"] = epicsOf(epics, l.Ticket.ID)
		j["filed"] = l.Day.Format("2006-01-02")
		b.Logbook = append(b.Logbook, j)
	}
	if reg, err := tag.Load(w.root); err == nil {
		for _, n := range reg.Names() {
			if c, ok := reg.Colour(n); ok {
				b.Tags[n] = c
			}
		}
	}
	if msErr == nil {
		for _, m := range ms {
			b.Milestones = append(b.Milestones, web.MilestoneInfo{ID: m.ID, Name: m.Name, Colour: m.Colour, Status: m.Status, Members: m.Members()})
		}
	}
	if w.y.Usable() == nil {
		if queued, err := w.y.Box.List(); err == nil {
			for _, e := range queued {
				if e.Kind == outbox.KindTicket { // epics and milestones queue here too, under other keys
					b.Unsent = append(b.Unsent, e.ID)
				}
			}
		}
	}
	if sess, err := session.Load(w.s); err == nil && sess != nil {
		b.Sessions = sess
	}
	return b, nil
}

// Detail is 'jaira show --json' of one ticket, found wherever it lies and as
// new as its ref.
func (w *webSource) Detail(id string) (map[string]any, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	t, path, err := w.s.LoadAnywhere(id)
	if err != nil {
		if errors.Is(err, ticket.ErrNotFound) {
			return nil, fmt.Errorf("ticket %s: %w", id, web.ErrNotFound)
		}
		return nil, err
	}
	return w.detailOf(w.s.Newest(t), path)
}

// detailOf is Detail of a ticket already in hand; w.mu is held.
func (w *webSource) detailOf(t *ticket.Ticket, path string) (map[string]any, error) {
	set, err := lane.LoadBoard(w.root, lane.BoardOf(t))
	if err != nil {
		if set, err = lane.Load(w.root); err != nil {
			return nil, err
		}
	}
	d := showJSONAs(t, set, path, coreidentity.People(w.root).Canonical)
	// An opaque token that changes with every write to the file, however close
	// together; PATCH takes it back as "version" to refuse a change made on a
	// stale read (updated_at has a resolution of one second).
	d["version"] = t.Version()
	// The assignee reads as one name; a form that sent another needs them all.
	d["assignee_names"] = coreidentity.People(w.root).Names(t.Assignee)
	d["epics"] = []string{}
	// One index for the epics and the panel's links; nil when it cannot be built.
	ix, _, err := boardIndex(w.s)
	if err == nil {
		d["epics"] = epicsOf(epic.Names(w.y, ix), t.ID)
	}
	d["panel"] = w.panel(t, set, ix)
	return d, nil
}

// epicsOf is the list for one ticket, empty and never nil so it reads as [].
func epicsOf(names map[string][]string, id string) []string {
	if n := names[id]; n != nil {
		return n
	}
	return []string{}
}

// Scan is the cheap look the rescan takes: how many tickets are open and a
// hash of everything a card shows that a file change would not announce - the
// id, lane, time of change and ref state of every ticket, the writes waiting
// in the outbox, the epics, the session files and the tag, milestone and lane
// files. A move on a ref changes it though no file did, and so does an inotify event
// that never came.
func (w *webSource) Scan() (web.Scanned, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, err := os.Stat(w.s.TicketsDir()); err != nil {
		return web.Scanned{}, fmt.Errorf("the board is not readable: %w", err)
	}
	if _, err := lane.Load(w.root); err != nil {
		return web.Scanned{}, err
	}
	all, err := w.s.List()
	if _, err := partial(err); err != nil {
		return web.Scanned{}, err
	}
	h := sha256.New()
	for _, t := range all {
		fmt.Fprintf(h, "%s|%s|%s|%s|%t|%t\n", t.ID, t.Board, t.Status, ticket.FormatStamp(t.UpdatedAt), t.ReadOnly, t.BehindRef)
	}
	// What the clock and a process decide, which no file announces: an agent's
	// ring going out, and the day a logbook card leaves its window.
	now := w.clock()
	for _, t := range all {
		if t.ClaimedBy != "" {
			fmt.Fprintf(h, "live|%s|%t\n", t.ID, claimLive(t, now))
		}
	}
	if days := settings.Load().LogbookWindow(); days > 0 {
		fmt.Fprintf(h, "window|%s\n", ticket.LogbookWindowStart(now, days).Format("2006-01-02"))
	}
	if w.y.Usable() == nil {
		if queued, err := w.y.Box.List(); err == nil {
			ids := make([]string, 0, len(queued))
			for _, e := range queued {
				ids = append(ids, e.ID)
			}
			sort.Strings(ids)
			fmt.Fprintf(h, "outbox|%s\n", strings.Join(ids, ","))
			// An unsent epic edit moves no ref tip, and with no file on disk the
			// queue holds its only copy: hash the content, not just the id.
			for _, e := range queued {
				if e.Kind == outbox.KindEpic {
					fmt.Fprintf(h, "epic-unsent|%s|%x\n", e.ID, sha256.Sum256([]byte(e.Content)))
				}
			}
		}
		// The epics live on refs, never in a file: a ticket sorted in or out moves
		// no ticket and no watched file, yet it changes the epic flags on the
		// cards and the panel. One for-each-ref over the tips, as Ahead does,
		// since this runs every two seconds.
		if tips, err := w.y.Repo.EpicHashes(); err == nil {
			for _, n := range slices.Sorted(maps.Keys(tips)) {
				fmt.Fprintf(h, "epic|%s|%s\n", n, tips[n])
			}
		}
	}
	if files, err := filepath.Glob(filepath.Join(w.s.SessionsDir(), "*.json")); err == nil {
		for _, f := range files {
			if fi, err := os.Stat(f); err == nil {
				fmt.Fprintf(h, "%s|%d|%d\n", filepath.Base(f), fi.Size(), fi.ModTime().UnixNano())
			}
		}
	}
	// The logbook cards: a day's folder appearing, or a ticket filed into or
	// restored out of one (a folder's mtime moves with its entries).
	if es, err := os.ReadDir(w.s.LogbookDir()); err == nil {
		for _, e := range es {
			if fi, err := e.Info(); err == nil && e.IsDir() {
				fmt.Fprintf(h, "logbook|%s|%d\n", e.Name(), fi.ModTime().UnixNano())
			}
		}
	}
	// The PR cache 'jaira list' and 'next' fill: a merge there lifts the pr# flag.
	if w.prFile == "" {
		w.prFile = filepath.Join(w.s.RepoStateDir(), pr.CacheFile)
	}
	for _, f := range append(w.boardInputs(), w.prFile) {
		if fi, err := os.Stat(f); err == nil {
			fmt.Fprintf(h, "%s|%d|%d\n", f, fi.Size(), fi.ModTime().UnixNano())
		}
	}
	return web.Scanned{Open: len(all), Fingerprint: hex.EncodeToString(h.Sum(nil))[:16], Reopen: w.remoteMoved()}, nil
}

// clock is the time card state is judged by.
func (w *webSource) clock() time.Time {
	if w.now != nil {
		return w.now()
	}
	return time.Now()
}
