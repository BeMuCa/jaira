package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BeMuCa/jaira/core/epic"
	"github.com/BeMuCa/jaira/core/gitrepo"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// webSource is the page's view of one repository's board, built from the
// same calls 'jaira epic ls' and 'jaira epic add' make, so the page and the
// CLI cannot disagree about what an epic holds or how far it is.
//
// One 'jaira web' process serves several repositories, so a webSource owns
// everything it works with - its store, its ref syncer, its idea of who acts -
// and reads none of the per-command state the CLI keeps in package variables
// (g.dir, refs, peopleCache, openedStore). Requests arrive concurrently and
// the store was written for one command at a time, so every call is
// serialised on mu.
type webSource struct {
	mu sync.Mutex
	// now is the clock card state is judged by; nil is time.Now. A test sets it.
	now  func() time.Time
	root string
	s    *ticket.Store
	y    *refsync.Syncer
	late *lateRecorder // y as the store's recorder and the milestone writes'
	// pushing is held by a push, which runs outside mu, and by actAsNow while
	// it renames who acts: the syncer reads Actor while it flushes.
	pushing sync.Mutex
	// failed is what the last push said of the tickets it could not send.
	failed atomic.Pointer[[]string]
	// cfgPath is the git config every working tree of the clone shares, where
	// 'git remote add' and 'git config jaira.remote' write; cfgSig is its size
	// and mtime as last looked at. reopen is sticky: once the remote changed
	// the handle built for the old one is stale for good, and a later Scan
	// (the watcher also calls it) must not swallow the news.
	cfgPath, cfgSig string
	reopen          bool
	// prFile is the PR cache the cards' pr# flag reads, resolved on first Scan:
	// RepoStateDir asks git, and Scan runs every 2 s.
	prFile string
	// fetching is the branch fetch of the last press, guarded by fetchMu.
	// fetchBranches, fetchWait and fetchDeadline stand in for the fetch, its
	// wait and its end in a test.
	fetchMu       sync.Mutex
	fetching      *branchFetch
	fetchBranches func(ctx context.Context, remote string) error
	fetchWait     time.Duration
	fetchDeadline time.Duration
	// beforeMove runs inside the lock at the start of each move; a test sets it
	// to panic.
	beforeMove func()

	// Of the page Messages: who committed lately, as of authorsAt; whether this
	// computer's message key is being put on the people list, and whether that
	// was done and nobody was told yet.
	authorsMu    sync.Mutex
	authorsAt    time.Time
	recent       []gitrepo.Author
	keyGoing     atomic.Bool
	keyPublished atomic.Bool
}

// newWebSource opens the board at root for the page. The syncer is built as
// the terminal board builds its own (tui.newSyncer): the settings' remote, the
// person's aliases for "mine", and the names a refusal prints looked up afresh
// each time, since the server runs for hours and a push flushes outside mu, so
// a cached list would be read and replaced by two goroutines at once.
func newWebSource(root string) (*webSource, error) {
	s, err := ticket.Discover(root)
	if err != nil {
		return nil, err
	}
	me := coreidentity.Aliases(s.Root)
	s.Actor = me[0]
	// The config is looked at before the syncer reads the remote from it, so a
	// remote added in between still shows as a change.
	gitDir := ticket.CommonGitDir(s.Root)
	if gitDir == "" {
		gitDir = filepath.Join(s.Root, ".git") // not a repository yet: 'git init' creates it
	}
	cfg := filepath.Join(gitDir, "config")
	w := &webSource{root: s.Root, s: s, cfgPath: cfg}
	w.cfgSig = fileSig(cfg)
	w.y = newSyncer(s, me, func(name string) string { return coreidentity.People(s.Root).Canonical(name) })
	w.late = &lateRecorder{Syncer: w.y}
	w.y.Kept = w.late.setAside
	s.Recorder = w.late
	s.EnableCache()
	return w, nil
}

// fileSig is a file's size and mtime, "" when it cannot be read.
func fileSig(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d|%d", fi.Size(), fi.ModTime().UnixNano())
}

// remoteMoved says the git config the remote lives in changed since the
// handle was built, so the handle is reopened. It is one stat per call and no
// git process; the reopen itself resolves the remote afresh. Called with w.mu
// held.
//
// Known limit: a change only to the machine-wide remote in settings.json, with
// remotes already in place, moves no git config and is seen on restart.
func (w *webSource) remoteMoved() bool {
	if sig := fileSig(w.cfgPath); sig != w.cfgSig {
		w.cfgSig, w.reopen = sig, true
	}
	return w.reopen
}

// actAsNow settles who a write from the page is made as and who the page says
// you are, again for each one:
// the server runs for hours, and a 'jaira people alias' or 'rename' a fetch
// brought in since it started names the person differently now. The store and
// the ref syncer, the author of its ref commits included, follow, so one
// write never carries two names. Called with w.mu held.
func (w *webSource) actAsNow() {
	me := coreidentity.Aliases(w.root)
	who := me[0]
	if who == w.s.Actor && slices.Equal(me, w.y.Me) {
		return // nobody renamed: no need to wait for a push that may be slow
	}
	w.pushing.Lock()
	defer w.pushing.Unlock()
	w.s.Actor = who
	w.y.Actor, w.y.Me = who, me
	w.y.Repo.AuthorName = who
}

// push is webPush for the page: it holds pushing so actAsNow cannot change
// who acts under a flush that is reading it.
func (w *webSource) push() error {
	w.pushing.Lock()
	defer w.pushing.Unlock()
	failed, err := webPush(w.y)
	w.failed.Store(&failed)
	return err
}

// unsentLines are the ticket writes that need a person, a line each: refused,
// held, or failed at the last push. The page shows them among the warnings of
// the board.
func (w *webSource) unsentLines() []string {
	lines := webRefused(w.y, w.s)
	if f := w.failed.Load(); f != nil {
		lines = append(lines, *f...)
	}
	return lines
}

// signoff is the lane whose tickets the epic's progress counts apart: finished,
// waiting for a person to accept them. A board without it counts none.
const signoff = "signoff"

// board loads the open tickets, the index that says which are finished, and
// the epics, through the same helpers 'jaira epic ls' uses. A board with
// nowhere to keep epics has none, which the page shows as an empty column
// rather than an error.
func (w *webSource) board() ([]*ticket.Ticket, *link.Index, []*epic.Epic, error) {
	ix, all, err := boardIndex(w.s)
	if err != nil {
		return nil, nil, nil, err
	}
	epics, err := epic.LoadAll(w.y)
	if err != nil && !errors.Is(err, epic.ErrNoRefs) {
		return nil, nil, nil, err
	}
	return all, ix, epics, nil
}

func (w *webSource) Epics() ([]web.Epic, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	all, ix, epics, err := w.board()
	if err != nil {
		return nil, err
	}
	cards := w.cards(all, ix)
	out := make([]web.Epic, 0, len(epics))
	for _, e := range epics {
		p := epic.Count(e, ix)
		v := web.Epic{Name: e.Name, Title: e.Title, Description: e.Description, Body: e.Body(), Text: e.Text(), Done: p.Done, Total: p.Total, Closed: e.Closed, External: []web.External{}}
		for _, x := range e.Externals() {
			ext := web.External{Key: x.Key, URL: x.URL}
			if epic.LinkableURL(x.URL) {
				ext.Link = x.URL
			}
			v.External = append(v.External, ext)
		}
		for _, t := range p.Tickets {
			c, ok := cards[t.ID]
			if !ok {
				c = web.Ticket{ID: t.ID, Handle: ticket.Handle(t.ID), Title: t.Title, Lane: t.Lane}
			}
			c.Done, c.Direct, c.Via = t.Done, t.Direct, t.Via
			if c.Lane == signoff {
				v.Signoff++
			}
			v.Tickets = append(v.Tickets, c)
		}
		out = append(out, v)
	}
	return out, nil
}

func (w *webSource) Unassigned(everything bool) ([]web.Ticket, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	all, ix, epics, err := w.board()
	if err != nil {
		return nil, err
	}
	cards := w.cards(all, ix)
	if !everything {
		loose := epic.Unassigned(epics, ix, all)
		out := make([]web.Ticket, 0, len(loose))
		for _, t := range loose {
			out = append(out, cards[t.ID])
		}
		return out, nil
	}
	// Every ticket no epic counts, the board's in its own order and the
	// filed ones after them, most recently filed first.
	var members []string
	for _, e := range epics {
		members = append(members, e.Members()...)
	}
	in := map[string]bool{}
	for _, id := range epic.Covered(members, ix) {
		in[id] = true
	}
	var out, filed []web.Ticket
	for _, t := range all {
		if !in[t.ID] {
			out = append(out, cards[t.ID])
		}
	}
	for _, c := range cards {
		if !in[c.ID] && (c.Place == string(link.PlaceLogbook) || c.Place == string(link.PlaceArchive)) {
			filed = append(filed, c)
		}
	}
	sort.Slice(filed, func(i, j int) bool {
		if !filed[i].FiledAt.Equal(filed[j].FiledAt) {
			return filed[i].FiledAt.After(filed[j].FiledAt)
		}
		return filed[i].ID > filed[j].ID
	})
	return append(out, filed...), nil
}

// boardName is the board t runs on, "" for today's; a board line no board can
// have is shown as it stands.
func boardName(t *ticket.Ticket) string {
	name, err := lane.NormalizeBoard(t.Board)
	if err != nil {
		return t.Board
	}
	return name
}

// boardPlace is where a ticket the board lists lies.
func boardPlace(t *ticket.Ticket) link.Place {
	if t.RefOnly {
		return link.PlaceRef
	}
	return link.PlaceBoard
}

// cards is every ticket this clone knows as the page lists it, by id: the
// board and the refs from all, the logbook and the archive read here. A filed
// ticket is read for its frontmatter only, as the link index reads it.
func (w *webSource) cards(all []*ticket.Ticket, ix *link.Index) map[string]web.Ticket {
	out := make(map[string]web.Ticket, len(all))
	// Read on every listing, not once: the server runs for hours, and a
	// teammate's 'jaira people rename' arrives with any fetch in between.
	who := coreidentity.People(w.s.Root)
	for _, t := range all {
		c := card(w.s, t, boardPlace(t), who)
		c.Done = ix.Satisfied(t.ID)
		out[t.ID] = c
	}
	for id, path := range w.s.FiledAwayIDs() {
		if _, ok := out[id]; ok {
			continue // on the board and filed at once; the board's copy wins, as 'jaira show' has it
		}
		t, err := ticket.LoadHeader(path)
		if err != nil {
			continue
		}
		place := link.PlaceOf(path)
		c := card(w.s, t, place, who)
		c.Done = ix.Satisfied(id)
		if place == link.PlaceLogbook {
			c.FiledAt, _ = ticket.LogbookFolderDay(filepath.Base(filepath.Dir(path)), time.Local)
		} else if r := rejection(path, who); r != nil {
			c.Rejected, c.RejectedWhy, c.FiledAt = r.Kind, r.Why, r.At
		}
		out[id] = c
	}
	return out
}

// card is one ticket as the page lists it, its people under the jaira names
// who gives them.
func card(s *ticket.Store, t *ticket.Ticket, place link.Place, who *people.List) web.Ticket {
	short, left := shortPathOn(s, t)
	return web.Ticket{
		ShortPath: short, NotChecked: left,
		ID: t.ID, Handle: ticket.Handle(t.ID), Title: t.Title, Lane: t.Status, Direct: true,
		Place: string(place), Goal: t.Goal, Tags: t.Tags,
		Creator: who.Canonical(t.Creator), Assignee: who.Canonical(t.Assignee), UpdatedBy: who.Canonical(t.UpdatedBy),
		CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
		Board:    boardName(t),
		Question: strings.TrimSpace(t.Question) != "",
	}
}

// shortPathOn is the short path t is on and what its board leaves unchecked
// for it. The lanes are read for such a ticket only.
func shortPathOn(s *ticket.Store, t *ticket.Ticket) (string, []string) {
	if !t.Bugfix() {
		return "", nil
	}
	var left []string
	if lanes, err := boardLanes(s, t.Board); err == nil {
		left = lanes.NotChecked(t)
	}
	return ticket.ShortPathBugfix, left
}

// rejection reads what 'jaira reject' wrote onto a ticket, nil when it was
// never rejected. The keys are read straight off the frontmatter rather than
// through ticket.Ticket, so a ticket rejected by a newer build shows its
// reason here too.
func rejection(path string, who *people.List) *web.Rejection {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	d, err := ticket.ParseDoc(raw)
	if err != nil {
		return nil
	}
	f, err := d.Fields()
	if err != nil {
		return nil
	}
	str := func(key string) string {
		v, _, _ := f.Scalar(key)
		return v
	}
	r := &web.Rejection{Kind: str("rejected-kind"), Why: str("rejected-why"), By: who.Canonical(str("rejected-by"))}
	if r.Kind == "" {
		return nil
	}
	r.At, _ = time.Parse(time.RFC3339, str("rejected-at"))
	return r
}

// shown is t in the state the lists show: of a ticket in two files the one
// written last, and the ref where every file is older.
func (w *webSource) shown(t *ticket.Ticket, path string) (*ticket.Ticket, string, error) {
	all, err := w.s.List()
	var pe *ticket.PartialError
	if err != nil && !errors.As(err, &pe) {
		return nil, "", err
	}
	for _, x := range oncePerTicket(all) {
		if x.ID != t.ID || x.RefOnly || x.BehindRef || x.Path == path {
			continue
		}
		raw, err := os.ReadFile(x.Path)
		if err != nil {
			return nil, "", err
		}
		d, err := ticket.ParseDoc(raw)
		if err != nil {
			return nil, "", err
		}
		if t, err = ticket.Decode(d, x.Path); err != nil {
			return nil, "", err
		}
		path = x.Path
	}
	return t, path, nil
}

// Boards is every board 'jaira boards' lists, each with its lanes in its order
// and the kind the page colours a lane by.
func (w *webSource) Boards() ([]web.BoardLanes, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []web.BoardLanes
	for _, name := range lane.AllBoards(w.s.Root) {
		set, err := lane.LoadBoard(w.s.Root, name)
		if errors.Is(err, lane.ErrNoSuchBoard) {
			continue // gone since it was listed
		}
		if err != nil {
			return nil, err
		}
		out = append(out, web.BoardLanes{Name: cmp.Or(name, lane.DefaultBoardName), Lanes: webLanes(set)})
	}
	return out, nil
}

func webLanes(set *lane.Set) []web.Lane {
	out := []web.Lane{}
	for _, l := range set.Lanes {
		out = append(out, webLane(l))
	}
	return out
}

func laneKind(l *lane.Lane) string {
	switch {
	case l.Terminal:
		return web.LaneTerminal
	case l.RequiresBlockedReason:
		return web.LaneParking
	case l.RequiresHumanExit || l.RequiresQuestion:
		// a person's lane, as the agent block in CLAUDE.md marks it
		return web.LaneHuman
	}
	return web.LaneWork
}

// webLane is a lane as the page lists it, with the kind it is coloured by.
func webLane(l *lane.Lane) web.Lane {
	kind := laneKind(l)
	return web.Lane{
		ID: l.ID, Name: l.Name, Kind: kind,
		RequiresQuestion: l.RequiresQuestion, RequiresHumanExit: l.RequiresHumanExit,
		Unknown: l.Unknown, Agentic: l.Agentic,
	}
}

// CreateEpic starts an empty epic, the name normalised the way 'jaira epic
// create' normalises it.
func (w *webSource) CreateEpic(raw, title, description string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.actAsNow()
	name, _, err := epic.NormalizeName(raw)
	if err != nil {
		return fmt.Errorf("%w: %v", web.ErrInvalid, err)
	}
	_, err = epic.Create(w.s, w.y, name, title, description, nil)
	if errors.Is(err, epic.ErrExists) {
		return fmt.Errorf("epic %s: %w", name, web.ErrExists)
	}
	if errors.Is(err, epic.ErrNoRefs) {
		return fmt.Errorf("%w: %v — 'git remote add origin <url>' adds one, then 'jaira share' shares the board", web.ErrInvalid, err)
	}
	return err
}

// SetEpic rewrites an epic's title, description and text through epic.Set,
// the call 'jaira epic set' makes. The page always sends what it read, so an
// editor left open while somebody else saved answers 409 instead of
// overwriting them.
func (w *webSource) SetEpic(name string, edit web.EpicEdit) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.actAsNow()
	p := epic.Patch{Title: edit.Title, Description: edit.Description, Body: edit.Body, DropExternal: edit.DropExternal}
	for _, raw := range edit.AddExternal {
		x, err := epic.ParseExternal(raw)
		if err != nil {
			return fmt.Errorf("%v: %w", err, web.ErrInvalid)
		}
		p.AddExternal = append(p.AddExternal, x)
	}
	if b := edit.Base; b != nil {
		p.Base = &epic.Fields{Title: b.Title, Description: b.Description, Body: b.Body}
	}
	_, _, err := epic.Set(w.s, w.y, name, p)
	switch {
	case errors.Is(err, epic.ErrNotFound):
		return fmt.Errorf("no epic %s: %w", name, web.ErrNotFound)
	case errors.Is(err, epic.ErrChanged):
		return fmt.Errorf("%s was changed since you opened it; open it again to see what it says now: %w", epic.LabelOf(w.y, name), web.ErrConflict)
	case errors.Is(err, epic.ErrNoTitle):
		return fmt.Errorf("%v: %w", err, web.ErrInvalid)
	}
	return err
}

// Assign puts one ticket into an epic, and with from set takes it out of
// that one: a drag from one epic onto another. The add comes first, so a
// failure in between leaves the ticket in both epics rather than in none, and
// the error says which of the two writes it was. The page sends the full id
// it was given, but a handle is resolved too, the way 'jaira epic add'
// resolves one.
func (w *webSource) Assign(name, from, id string, force bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.actAsNow()
	t, err := w.load(id)
	if err != nil {
		return err
	}
	if err := w.assign(name, t.ID, true, force); err != nil {
		return fmt.Errorf("adding %s to %s: %w", ticket.Handle(t.ID), name, err)
	}
	if from == "" || from == name {
		return nil
	}
	if err := w.assign(from, t.ID, false, false); err != nil {
		return fmt.Errorf("%s is in %s now, but taking it out of %s failed: %w", ticket.Handle(t.ID), name, from, err)
	}
	return nil
}

// Unassign takes a ticket out of an epic. Only a member line can go: a
// follow-up counts through follows: or parent: and has none to remove.
func (w *webSource) Unassign(name, id string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.actAsNow()
	t, err := w.load(id)
	if err != nil {
		return err
	}
	if err := w.assign(name, t.ID, false, false); err != nil {
		return fmt.Errorf("taking %s out of %s: %w", ticket.Handle(t.ID), name, err)
	}
	return nil
}

// load resolves a ticket wherever it lies, filed away included, the way
// 'jaira epic add' and 'jaira epic rm' resolve one: a logbook or archived
// ticket still has its line in an epic, and the page must be able to take it
// out as the command can.
func (w *webSource) load(id string) (*ticket.Ticket, error) {
	t, _, err := w.s.LoadAnywhere(id)
	if errors.Is(err, ticket.ErrNotFound) {
		return nil, fmt.Errorf("ticket %s: %w", id, web.ErrNotFound)
	}
	return t, err
}

// assign is one write of one epic's ref through epic.Assign, the call 'jaira
// epic add' and 'jaira epic rm' make.
func (w *webSource) assign(name, id string, add, force bool) error {
	_, changed, err := epic.Assign(w.s, w.y, name, []string{id}, add, force)
	if errors.Is(err, epic.ErrNotFound) || errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("no epic %s: %w", name, web.ErrNotFound)
	}
	if errors.Is(err, epic.ErrClosed) {
		return fmt.Errorf("%s is closed; confirm to put the ticket in anyway: %w", epic.LabelOf(w.y, name), web.ErrConflict)
	}
	if err == nil && !add && len(changed) == 0 {
		return fmt.Errorf("it is no member of %s, it counts through follows or parent: %w", epic.LabelOf(w.y, name), web.ErrConflict)
	}
	return err
}

// SetClosed closes an epic through epic.Close or opens it through
// epic.Reopen, the calls 'jaira epic close' and 'jaira epic reopen' make.
func (w *webSource) SetClosed(name string, closed, force bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.actAsNow()
	var err error
	if closed {
		var ix *link.Index
		if ix, _, err = boardIndex(w.s); err != nil {
			return err
		}
		_, _, err = epic.Close(w.s, w.y, name, ix, force)
	} else {
		_, _, err = epic.Reopen(w.s, w.y, name)
	}
	switch {
	case errors.Is(err, epic.ErrNotFound):
		return fmt.Errorf("no epic %s: %w", name, web.ErrNotFound)
	case errors.Is(err, epic.ErrUnfinished):
		return fmt.Errorf("%v; confirm to close it anyway: %w", err, web.ErrConflict)
	}
	return err
}

// webNotes is a body's progress notes as the page's wire type.
func webNotes(body string) []web.Note {
	notes := []web.Note{}
	for _, n := range ticket.Notes(body) {
		notes = append(notes, web.Note{At: n.At, Author: n.Author, Text: n.Text})
	}
	return notes
}
