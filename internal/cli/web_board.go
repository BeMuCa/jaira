package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BeMuCa/jaira/core/epic"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/session"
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
	return &web.Handle{Server: srv, Board: src, Writer: src, Root: src.root}, nil
}

// WatchDirs are the directories a change in which the page shows live: the
// tickets and sessions, .jaira itself, where the tag registry is rewritten,
// and the milestone and lane directories.
func (w *webSource) WatchDirs() []string {
	return append([]string{w.s.TicketsDir(), w.s.SessionsDir(), filepath.Dir(tag.Path(w.root))}, w.mdDirs()...)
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
// are drawn with, the sessions and what is wrong with the lane files.
func (w *webSource) Board(name string) (*web.Board, error) {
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
		Milestones: []web.MilestoneInfo{}, Sessions: []session.Session{}, Unsent: []string{}, Warnings: warnings,
	}
	if board == "" {
		b.Board = lane.DefaultBoardName
	}
	for _, l := range set.Columns(statuses) {
		b.Lanes = append(b.Lanes, webLane(l))
		b.Tickets[l.ID] = []map[string]any{}
	}
	epics := w.epicNames()
	for _, t := range mine {
		j := ticketJSONAs(t, set, who)
		j["epics"] = epicsOf(epics, t.ID)
		b.Tickets[t.Status] = append(b.Tickets[t.Status], j)
	}
	if reg, err := tag.Load(w.root); err == nil {
		for _, n := range reg.Names() {
			if c, ok := reg.Colour(n); ok {
				b.Tags[n] = c
			}
		}
	}
	if ms, err := milestone.LoadAll(w.root); err == nil {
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
	t = w.s.Newest(t)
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
	d["epics"] = epicsOf(w.epicNames(), t.ID)
	return d, nil
}

// epicsOf is the list for one ticket, empty and never nil so it reads as [].
func epicsOf(names map[string][]string, id string) []string {
	if n := names[id]; n != nil {
		return n
	}
	return []string{}
}

// epicNames says which epics count each ticket, by ticket id, as 'jaira epic
// show' counts them: members and what follows or hangs under them. Every
// ticket gets a list, empty when no epic counts it, so the page reads one
// field; a board whose epics cannot be read has none. Called with w.mu held.
func (w *webSource) epicNames() map[string][]string {
	names := map[string][]string{}
	ix, _, err := boardIndex(w.s)
	if err != nil {
		return names
	}
	epics, err := epic.LoadAll(w.y)
	if err != nil {
		return names
	}
	for _, e := range epics {
		for _, t := range epic.Count(e, ix).Tickets {
			names[t.ID] = append(names[t.ID], e.Name)
		}
	}
	return names
}

// Scan is the cheap look the rescan takes: how many tickets are open and a
// hash of everything a card shows that a file change would not announce - the
// id, lane, time of change and ref state of every ticket, the writes waiting
// in the outbox, the session files and the tag, milestone and lane files. A
// move on a ref changes it though no file did, and so does an inotify event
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
		fmt.Fprintf(h, "%s|%s|%s|%s|%t|%t\n", t.ID, t.Board, t.Status, ticket.FormatTime(t.UpdatedAt), t.ReadOnly, t.BehindRef)
	}
	if w.y.Usable() == nil {
		if queued, err := w.y.Box.List(); err == nil {
			ids := make([]string, 0, len(queued))
			for _, e := range queued {
				ids = append(ids, e.ID)
			}
			sort.Strings(ids)
			fmt.Fprintf(h, "outbox|%s\n", strings.Join(ids, ","))
		}
	}
	if files, err := filepath.Glob(filepath.Join(w.s.SessionsDir(), "*.json")); err == nil {
		for _, f := range files {
			if fi, err := os.Stat(f); err == nil {
				fmt.Fprintf(h, "%s|%d|%d\n", filepath.Base(f), fi.Size(), fi.ModTime().UnixNano())
			}
		}
	}
	for _, f := range w.boardInputs() {
		if fi, err := os.Stat(f); err == nil {
			fmt.Fprintf(h, "%s|%d|%d\n", f, fi.Size(), fi.ModTime().UnixNano())
		}
	}
	return web.Scanned{Open: len(all), Fingerprint: hex.EncodeToString(h.Sum(nil))[:16], Reopen: w.remoteMoved()}, nil
}
