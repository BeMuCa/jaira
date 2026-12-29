package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/BeMuCa/jaira/core/filter"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/session"
)

// Board is what the board page needs of one repository's board in one read:
// the lanes in their order, the tickets of each lane as 'jaira list --json'
// prints them, and what a card is coloured and flagged by.
type Board struct {
	// Board is the name this answer is for; Boards are all of them. The
	// default board is "default".
	Board  string   `json:"board"`
	Boards []string `json:"boards"`
	Lanes  []Lane   `json:"lanes"`
	// Me is who writes from this page, the assignee a new ticket is preset to.
	Me string `json:"me"`
	// Tickets are the serialised tickets per lane id, newest change first.
	// The serialiser is the CLI's, so the page and 'jaira list --json' cannot
	// disagree about a field.
	Tickets map[string][]map[string]any `json:"tickets"`
	// Tags is the ANSI-256 colour of every tag the registry or a ticket on
	// this board names.
	Tags       map[string]int    `json:"tags"`
	Milestones []MilestoneInfo   `json:"milestones"`
	Sessions   []session.Session `json:"sessions"`
	// Unsent are the ids of tickets with a write still waiting for the remote.
	Unsent   []string `json:"unsent"`
	Warnings []string `json:"warnings"`
	// StaleAfterMS is how long a session may go without a checkpoint before
	// the page dims it.
	StaleAfterMS int64 `json:"stale_after_ms"`
	// Logbook are the tickets filed in the last logbook-days days, newest
	// first, as the terminal board shows them under its terminal lane; each
	// carries "filed", the day. They are not counted in any lane.
	Logbook []map[string]any `json:"logbook"`
	// ToFile is how many finished tickets wait in the terminal lane, 0 below
	// the number the terminal board starts to mention them at.
	ToFile int `json:"to_file"`
	// Marks is what the filter asked for that a card may highlight.
	Marks []filter.Mark `json:"marks"`
}

// MilestoneInfo is one open milestone: its colour on a card and its tickets.
type MilestoneInfo struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Colour  int      `json:"colour"`
	Status  string   `json:"status,omitzero"`
	Members []string `json:"members"`
}

// Scanned is what a cheap look at a repository says: how many tickets are
// open, and a fingerprint that changes whenever anything the board shows does.
type Scanned struct {
	Open        int
	Fingerprint string
	// Reopen asks the hub to open the repository afresh: something its handle
	// was built from changed in a way the handle cannot follow, as a remote
	// added after it opened.
	Reopen bool
}

// BoardSource is one repository's board data.
type BoardSource interface {
	// Board reads the named board; "" is the default. An unknown name wraps
	// ErrNotFound. q is the board filter: what does not match stays in the
	// answer with card.hidden set.
	Board(name, q string) (*Board, error)
	// Detail is the ticket as 'jaira show --json' prints it.
	Detail(id string) (map[string]any, error)
	// Scan is cheap: the 2 s rescan runs it for every repository.
	Scan() (Scanned, error)
	// Watch names the files of what changed that the page shows live, a burst at
	// a time, until stop is called (see boardwatch.Watch).
	Watch() (changes <-chan []string, stop func(), err error)
}

// Handle is one opened repository.
type Handle struct {
	// Server carries the epic source, fetch and push of this repo.
	Server *Server
	Board  BoardSource
	// Writer takes the ticket writes of /api/repos/{repo}/tickets...; nil
	// answers them 404.
	Writer Writer
	// Roadmap takes the milestone roadmap's reads and writes of
	// /api/repos/{repo}/roadmap and .../milestones...; nil answers them 404.
	Roadmap Roadmap
	// Logbook takes the logbook's read and File away of
	// /api/repos/{repo}/logbook; nil answers them 404.
	Logbook Logbook
	// Config takes the settings and lane editor of /api/repos/{repo}/settings
	// and .../lane-editor...; nil answers them 404.
	Config Config
	// Search is this repository's part of GET /api/search: at most limit hits,
	// newest first, and whether there were more. It gives up once ctx ends.
	// nil is not searched.
	Search func(ctx context.Context, q string, limit int) ([]SearchHit, bool, error)
	// Root is the board root the repository resolved to when it is not the
	// root asked for - Open walks up from a subdirectory. "" means as asked.
	Root string
	// LocalDirs are the directories of this machine its answers may name, which
	// a reader who comes through AllowHost is not told; nil for none.
	LocalDirs func() []string
	// Waiting counts what waits there for the person 'jaira web' runs as.
	// problem says why the count may be short, err why there is none.
	Waiting func() (n int, problem string, err error)
	// StateDir is the working tree's state directory, where the release notes
	// the page and the terminal board have read are recorded. "" records none.
	StateDir string
}

// RepoInfo is a repository as /api/repos lists it. A repository that could
// not be opened is listed with its error, and the others serve on.
type RepoInfo struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Root string `json:"root"`
	// Project is the key /waiting knows it under: a linked worktree's is its
	// main checkout's.
	Project string `json:"project"`
	Open    int    `json:"open"`
	Error   string `json:"error,omitzero"`
	// Start marks the repository 'jaira web' was started in.
	Start bool `json:"start,omitzero"`
	// Hidden marks the start repository when the project list does not hold
	// it: listed so the UI knows it, never shown.
	Hidden bool `json:"hidden,omitzero"`
}

// Hub serves every repository the project list knows from one address.
//
// It holds no data of its own, as Server does not: Open builds a repository's
// sources, Roots says which repositories there are, and a rescan every Rescan
// reconciles the two - a repository added to the list appears, one removed
// goes and its watcher with it. Each repository has its own Server, so a
// write in one never touches another's store, syncer or sync state.
type Hub struct {
	// Roots lists the repositories to serve, in the order they are listed.
	Roots func() []string
	// Start is the repository 'jaira web' was started in; "" means none. It
	// may be a linked worktree that Roots lists as its main checkout.
	Start string
	// Open builds the sources of the repository at root.
	Open func(root string) (*Handle, error)
	// AllowHost is Server.AllowHost for the whole address. What comes through
	// it reads every project the hub serves, their settings and lane editors
	// included, and writes nothing but what a phone signs.
	AllowHost string
	// Version is what /api/hello reports.
	Version string
	// Latest is the newest published release the update check knows, when it
	// knows one; nil says none.
	Latest func() (string, bool)
	// FetchEvery is how often each repository fetches; 0 never.
	FetchEvery time.Duration
	// Rescan is the interval of the reconcile and fingerprint pass; 0 is 2 s.
	Rescan time.Duration
	// NoWatch turns the file watchers off, leaving the rescan alone. For tests.
	NoWatch bool
	Log     *log.Logger
	// SearchTimeout is how long one repository may take to answer a search; 0
	// is 5 s. A test sets it.
	SearchTimeout time.Duration

	late func() <-chan time.Time // answerWithin is over; replaced by tests

	mu    sync.RWMutex
	repos map[string]*repoEntry // by key
	order []string              // listed keys, in Roots order
	start string                // key of the Start repo, "" none

	// rec serialises Reconcile: the loop and an added root both run it, and a
	// second pass in the middle of the first would drop what it had just added.
	rec sync.Mutex
	// addMu guards added: roots Roots does not know, put here by POST
	// /api/repos and kept until the hub stops or their directory is gone.
	addMu sync.Mutex
	added []string

	broker  broker
	done    chan struct{}
	closing sync.Once
}

type repoEntry struct {
	key, name, root string
	hidden          bool // the Start repo when Roots does not list it

	mu     sync.Mutex // guards the fields below
	handle *Handle
	api    http.Handler
	err    string
	// reopenErr is why the last reopen failed, to log it once.
	reopenErr string
	open      int
	fp        string
	seen      bool // fp holds a first scan

	stopFetch chan struct{}
	stopWatch chan struct{}
	ended     chan struct{} // closed when the handle is served no more
	closeFsn  func()

	lookMu  sync.Mutex
	looking *look // the count of what waits under way

	scanning sync.Mutex    // one look at a time, so an older answer never lands last
	again    chan struct{} // closed when lookAgain's look ends; nil with none running
}

const (
	// secondLook is how long the watcher waits to see a failed scan again
	// before it is listed: a git switch away and back takes about a second.
	secondLook = 1500 * time.Millisecond
	// listWait is how long reading the list waits for lookAgain.
	listWait = time.Second
)

func (h *Hub) logf(format string, args ...any) {
	if h.Log != nil {
		h.Log.Printf(format, args...)
	}
}

func (h *Hub) rescanEvery() time.Duration {
	if h.Rescan > 0 {
		return h.Rescan
	}
	return 2 * time.Second
}

// Loop reconciles every rescan interval until stop is closed. It closes the
// hub when it returns.
func (h *Hub) Loop(stop <-chan struct{}) {
	h.init()
	t := time.NewTicker(h.rescanEvery())
	defer t.Stop()
	defer h.Close()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			h.Reconcile()
		}
	}
}

func (h *Hub) init() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.repos == nil {
		h.repos = map[string]*repoEntry{}
		h.done = make(chan struct{})
	}
}

// Close stops every watcher and fetch loop and ends the event streams. It
// returns once no scan runs: one that goes on reads folders its caller may be
// removing, which Windows refuses.
func (h *Hub) Close() {
	h.init()
	h.closing.Do(func() {
		close(h.done)
		h.mu.Lock()
		entries := make([]*repoEntry, 0, len(h.repos))
		for _, e := range h.repos {
			entries = append(entries, e)
		}
		h.repos, h.order, h.start = map[string]*repoEntry{}, nil, ""
		h.mu.Unlock()
		for _, e := range entries {
			e.stop()
		}
		for _, e := range entries {
			e.scanning.Lock() // the scan under way; look starts no other
			e.scanning.Unlock()
		}
	})
}

func (e *repoEntry) stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.detach()
}

// detach stops the fetch loop, the watcher and the open streams of the current handle. Called
// with e.mu held.
func (e *repoEntry) detach() {
	if e.stopFetch != nil {
		close(e.stopFetch)
		e.stopFetch = nil
	}
	if e.ended != nil {
		close(e.ended)
		e.ended = nil
	}
	if e.stopWatch != nil {
		close(e.stopWatch)
		e.stopWatch = nil
	}
	if e.closeFsn != nil {
		e.closeFsn()
		e.closeFsn = nil
	}
}

// attach makes opened the entry's handle and starts its fetch loop and
// watcher. Called with e.mu held.
func (e *repoEntry) attach(h *Hub, opened *Handle) {
	e.handle = opened
	if opened.Server.Log == nil {
		opened.Server.Log = h.Log
	}
	opened.Server.AllowHost = h.AllowHost
	e.ended = make(chan struct{})
	opened.Server.ended = e.ended
	e.api = opened.Server.apiMux()
	e.err = ""
	if h.FetchEvery > 0 && opened.Server.Fetch != nil {
		e.stopFetch = make(chan struct{})
		go opened.Server.Loop(h.FetchEvery, func(time.Time) bool { return true }, e.stopFetch)
	}
	if !h.NoWatch {
		e.watch(h, opened)
	}
}

// Reconcile brings the served repositories in line with Roots, retries the
// ones that could not be opened, and publishes an event for every repository
// whose fingerprint moved since the last look and for a changed list.
func (h *Hub) Reconcile() {
	h.init()
	h.rec.Lock()
	defer h.rec.Unlock()
	select {
	case <-h.done:
		return
	default:
	}
	type want struct {
		root   string
		hidden bool
	}
	var wants []want
	seen := map[string]bool{}
	for _, r := range h.Roots() {
		c := project.Canonical(r)
		if !seen[c] {
			seen[c] = true
			wants = append(wants, want{root: c})
		}
	}
	for _, c := range h.addedRoots() {
		if !seen[c] {
			seen[c] = true
			wants = append(wants, want{root: c})
		}
	}
	startRoot := ""
	if h.Start != "" {
		startRoot = project.Canonical(h.Start)
		if !seen[startRoot] {
			seen[startRoot] = true
			wants = append(wants, want{root: startRoot, hidden: true})
		}
	}

	changed := false
	keep := map[string]bool{}
	var order []string
	for _, w := range wants {
		key := ProjectKey(w.root)
		keep[key] = true
		if !w.hidden {
			order = append(order, key)
		}
		h.mu.RLock()
		e := h.repos[key]
		h.mu.RUnlock()
		if e == nil {
			e = &repoEntry{key: key, name: baseName(w.root), root: w.root, hidden: w.hidden}
			h.mu.Lock()
			h.repos[key] = e
			h.mu.Unlock()
			changed = true
		}
		if h.openEntry(e) {
			changed = true
		}
	}
	h.mu.Lock()
	var dropped []*repoEntry
	for key, e := range h.repos {
		if !keep[key] {
			delete(h.repos, key)
			dropped = append(dropped, e)
		}
	}
	if fmt.Sprint(order) != fmt.Sprint(h.order) {
		changed = true
	}
	h.order = order
	h.start = ""
	if startRoot != "" {
		h.start = ProjectKey(startRoot)
	}
	h.mu.Unlock()
	for _, e := range dropped {
		e.stop()
		changed = true
	}
	if changed {
		h.broker.publish(Event{Kind: "repos"})
	}
}

// openEntry opens e when it is not open, scans it, and reports whether its
// listing changed: it came up, went down, or its error text changed.
func (h *Hub) openEntry(e *repoEntry) (changed bool) {
	e.mu.Lock()
	hd := e.handle
	e.mu.Unlock()
	if hd == nil {
		// Open runs outside e.mu: a slow repo must not stall the requests for it.
		opened, err := recoverRepo(func() (*Handle, error) { return h.Open(e.root) })
		e.mu.Lock()
		switch {
		case e.handle != nil: // another open won; opened never started anything
		case err != nil:
			msg := err.Error()
			ch := e.err != msg
			e.err = msg
			e.mu.Unlock()
			if ch {
				h.logf("repo %s (%s): %v", e.name, e.root, err)
			}
			return ch
		default:
			e.attach(h, opened)
			changed = true
		}
		hd = e.handle
		e.mu.Unlock()
	}

	sc, listing, moved, _ := h.look(e, hd, false)
	changed = changed || listing
	if moved {
		h.broker.publish(Event{Kind: "change", Repo: e.key})
	}
	if sc.Reopen && h.reopen(e, hd) {
		changed = true
	}
	return changed
}

// look scans e and records what came of it: the error, or the open count and
// the fingerprint. listing reports whether the repository's listing changed,
// moved whether its files did since the last look. With hold, a scan that
// fails on a repository listed without an error is not recorded: held says so.
//
// Reconcile is not the only caller: it scans one repository after the other,
// and on a busy machine this one may be seconds off.
func (h *Hub) look(e *repoEntry, hd *Handle, hold bool) (sc Scanned, listing, moved, held bool) {
	e.scanning.Lock()
	defer e.scanning.Unlock()
	e.mu.Lock()
	stopped := e.ended == nil
	e.mu.Unlock()
	if stopped {
		return Scanned{}, false, false, false
	}
	sc, err := recoverRepo(hd.Board.Scan)
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.handle != hd { // reopened meanwhile: this answer is the old handle's
		return Scanned{}, false, false, false
	}
	if err != nil {
		if hold && e.err == "" {
			return Scanned{}, false, false, true
		}
		if msg := err.Error(); e.err != msg {
			h.logf("repo %s (%s): %v", e.name, e.root, err)
			e.err, listing = msg, true
		}
		return Scanned{}, listing, false, false
	}
	listing = e.err != ""
	moved = e.seen && sc.Fingerprint != e.fp
	e.err, e.open, e.fp, e.seen = "", sc.Open, sc.Fingerprint, true
	return sc, listing, moved, false
}

// lookAgain scans the open repositories that are listed with an error. No
// watcher sees a board come back, and the page asks for the list on 'Try again'.
// It waits listWait at most: a scan that hangs goes on alone, and a later call
// waits for that one instead of starting another.
func (h *Hub) lookAgain() {
	h.mu.RLock()
	all := slices.Collect(maps.Values(h.repos))
	h.mu.RUnlock()
	var running []chan struct{}
	for _, e := range all {
		e.mu.Lock()
		hd := e.handle
		if hd != nil && e.err != "" {
			if e.again == nil {
				done := make(chan struct{})
				e.again = done
				go func() {
					_, listing, moved, _ := h.look(e, hd, false)
					if moved {
						h.broker.publish(Event{Kind: "change", Repo: e.key})
					}
					if listing {
						h.broker.publish(Event{Kind: "repos"})
					}
					e.mu.Lock()
					e.again = nil
					e.mu.Unlock()
					close(done)
				}()
			}
			running = append(running, e.again)
		}
		e.mu.Unlock()
	}
	late := time.After(listWait)
	for _, done := range running {
		select {
		case <-done:
		case <-late:
			return
		}
	}
}

// reopen replaces e's handle with a fresh one. The new handle is opened first
// and swapped in under e.mu, so a request never finds the repository without
// one; only then do the old handle's fetch loop and watcher stop. An Open that
// fails keeps the old handle, and the next rescan tries again.
func (h *Hub) reopen(e *repoEntry, old *Handle) bool {
	opened, err := recoverRepo(func() (*Handle, error) { return h.Open(e.root) })
	e.mu.Lock()
	defer e.mu.Unlock()
	if err != nil {
		if msg := err.Error(); e.reopenErr != msg {
			e.reopenErr = msg
			h.logf("repo %s (%s): reopen: %v", e.name, e.root, err)
		}
		return false
	}
	if e.handle != old { // dropped or replaced meanwhile
		return false
	}
	e.reopenErr = ""
	e.detach()
	e.attach(h, opened)
	h.logf("repo %s (%s): reopened", e.name, e.root)
	return true
}

// recoverRepo runs one repository's Open or Scan with a panic turned into its
// error: one broken repository must not take the rescan, and with it every
// other repository, down.
func recoverRepo[T any](f func() (T, error)) (v T, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return f()
}

// watch forwards the file watcher's bursts as events. Called with e.mu held.
func (e *repoEntry) watch(h *Hub, hd *Handle) {
	ch, closeFn, err := hd.Board.Watch()
	if err != nil {
		h.logf("repo %s: no file watcher (%v); the %s rescan carries it", e.name, err, h.rescanEvery())
	}
	e.closeFsn = closeFn
	e.stopWatch = make(chan struct{})
	stop, key := e.stopWatch, e.key
	go func() {
		// The second look at a failed scan; nil with none due. It comes without
		// a further file event: a folder that is back may send none.
		var again <-chan time.Time
		look := func(paths []string, hold bool) {
			// The rescan compares against the fingerprint; look moving it
			// here keeps one change from arriving twice.
			_, listing, _, held := h.look(e, hd, hold)
			h.broker.publish(Event{Kind: "change", Repo: key, Paths: paths})
			if listing {
				h.broker.publish(Event{Kind: "repos"})
			}
			if !held {
				again = nil
			} else if again == nil { // never pushed back by further events
				again = time.After(secondLook)
			}
		}
		for {
			select {
			case <-stop:
				return
			case paths, ok := <-ch:
				if !ok {
					ch = nil // stopped: stop is closed too, or about to be
					continue
				}
				sort.Strings(paths)
				look(paths, true)
			case <-again:
				look(nil, false)
			}
		}
	}()
}

// Handler is the whole address: the hub's own endpoints, the epic API under
// /api/repos/{repo}/ for every repository, and the page.
func (h *Hub) Handler() http.Handler {
	h.init()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/hello", h.handleHello)
	mux.HandleFunc("GET /api/repos", h.handleRepos)
	mux.HandleFunc("POST /api/repos", h.handleAddRepo)
	mux.HandleFunc("GET /api/events", h.handleEvents)
	mux.HandleFunc("GET /api/search", h.handleSearch)
	mux.HandleFunc("GET /api/repos/{repo}/board", h.handleBoard)
	mux.HandleFunc("GET /api/repos/{repo}/tickets/{id}", h.handleDetail)
	mux.HandleFunc("GET /api/repos/{repo}/release", h.handleRelease)
	mux.HandleFunc("POST /api/repos/{repo}/release/seen", h.handleReleaseSeen)
	h.writeRoutes(mux)
	h.roadmapRoutes(mux)
	h.logbookRoutes(mux)
	h.configRoutes(mux)
	mux.HandleFunc("/api/repos/{repo}/{rest...}", h.handleRepoAPI)
	mux.HandleFunc("GET /api/projects", h.handleProjects)
	mux.HandleFunc("/p/{key}/api/{rest...}", h.handleProjectAPI)
	mux.Handle("/", getOnly(pageHandler()))
	return logRequests(h.Log, guard(h.AllowHost, h.hidePaths(mux)))
}

// helloApp is what /api/hello names itself, so a second 'jaira web' can tell
// a jaira server on its port from whatever else holds it.
const helloApp = "jaira-web"

// Hello is the answer of /api/hello.
type Hello struct {
	App     string `json:"app"`
	Version string `json:"version,omitzero"`
	PID     int    `json:"pid"`
}

func (h *Hub) handleHello(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, Hello{App: helloApp, Version: h.Version, PID: os.Getpid()})
}

// IsHello reports whether body is the answer of a jaira web server's
// /api/hello.
func IsHello(body []byte) bool {
	var v Hello
	return json.Unmarshal(body, &v) == nil && v.App == helloApp
}

func (h *Hub) handleRepos(w http.ResponseWriter, r *http.Request) {
	h.lookAgain()
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]RepoInfo, 0, len(h.order)+1)
	keys := h.order
	hiddenStart := h.start != "" && !slices.Contains(h.order, h.start)
	if hiddenStart {
		keys = append(slices.Clone(keys), h.start)
	}
	for _, key := range keys {
		e := h.repos[key]
		e.mu.Lock()
		info := e.info()
		info.Start, info.Hidden = key == h.start, hiddenStart && key == h.start
		e.mu.Unlock()
		if fromOutside(h.AllowHost, r) {
			info.Root = "" // where it lies is nobody's business
		}
		out = append(out, info)
	}
	writeJSON(w, http.StatusOK, out)
}

// addRepoLimit caps the body of POST /api/repos; a root is one path.
const addRepoLimit = 64 << 10

// AddRoot is the body of POST /api/repos.
type AddRoot struct {
	Root string `json:"root"`
}

// addedRoots are the roots put here by POST /api/repos whose directory still
// exists; one that is gone is forgotten.
func (h *Hub) addedRoots() []string {
	h.addMu.Lock()
	defer h.addMu.Unlock()
	kept := h.added[:0]
	for _, r := range h.added {
		if fi, err := os.Stat(r); err == nil && fi.IsDir() {
			kept = append(kept, r)
		}
	}
	h.added = kept
	return append([]string(nil), kept...)
}

// forget takes root back out of the added list.
func (h *Hub) forget(root string) {
	h.addMu.Lock()
	defer h.addMu.Unlock()
	for i, r := range h.added {
		if r == root {
			h.added = append(h.added[:i], h.added[i+1:]...)
			return
		}
	}
}

// handleAddRepo serves one more repository that Roots does not name, as a
// second 'jaira web' started in a temporary directory or a linked worktree
// asks: the project list skips the first and maps the second to its main
// checkout, so the rescan alone never learns either. The root lives as long as
// this hub does. The guard has already required a loopback Host, no foreign
// Origin and application/json; the peer address is checked on top, since this
// is the one write that reaches outside the repositories already served.
func (h *Hub) handleAddRepo(w http.ResponseWriter, r *http.Request) {
	if !loopbackHost(r.RemoteAddr) {
		writeError(w, http.StatusForbidden, errors.New("jaira web adds a repository only for a loopback peer"))
		return
	}
	var body AddRoot
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, addRepoLimit)).Decode(&body); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, fmt.Errorf("the body is over %d bytes", addRepoLimit))
			return
		}
		writeError(w, http.StatusBadRequest, fmt.Errorf("body is not {\"root\": path}: %v", err))
		return
	}
	if !filepath.IsAbs(body.Root) {
		writeError(w, http.StatusBadRequest, fmt.Errorf("root %q is not an absolute path", body.Root))
		return
	}
	root := project.Canonical(body.Root)
	if fi, err := os.Stat(root); err != nil || !fi.IsDir() {
		writeError(w, http.StatusUnprocessableEntity, fmt.Errorf("%s is not a directory", root))
		return
	}
	// A root already listed - by Roots, or added before - needs no entry of
	// its own.
	h.mu.RLock()
	listed := slices.Contains(h.order, ProjectKey(root))
	h.mu.RUnlock()
	fresh := false
	if !listed {
		h.addMu.Lock()
		if fresh = !slices.Contains(h.added, root); fresh {
			h.added = append(h.added, root)
		}
		h.addMu.Unlock()
	}
	h.Reconcile()

	h.mu.RLock()
	e := h.repos[ProjectKey(root)]
	h.mu.RUnlock()
	var info RepoInfo
	resolved := ""
	if e != nil {
		e.mu.Lock()
		info = e.info()
		if e.handle != nil && e.handle.Root != "" {
			resolved = project.Canonical(e.handle.Root)
		}
		if e.handle == nil && info.Error == "" {
			info.Error = "not opened"
		}
		e.mu.Unlock()
	}
	if resolved == root {
		resolved = ""
	}
	if e == nil || info.Error != "" || resolved != "" {
		if fresh {
			h.forget(root)
			h.Reconcile()
		}
		msg := info.Error
		if resolved != "" {
			// Keyed on the posted path the one board would be served twice.
			writeError(w, http.StatusUnprocessableEntity, fmt.Errorf("%s is inside the board at %s: add that root", root, resolved))
			return
		}
		if msg == "" {
			msg = "not served"
		}
		writeError(w, http.StatusUnprocessableEntity, fmt.Errorf("%s is not a jaira board: %s", root, msg))
		return
	}
	writeJSON(w, http.StatusOK, info)
}

// info is the repository as the list shows it; e.mu must be held.
func (e *repoEntry) info() RepoInfo {
	return RepoInfo{Key: e.key, Name: e.name, Root: e.root, Project: ProjectKey(project.Board(e.root)), Open: e.open, Error: e.err}
}

// repo finds the repository of a request and its handle; it answers the
// request itself when there is none to use.
func (h *Hub) repo(w http.ResponseWriter, key string) (*repoEntry, *Handle) {
	h.mu.RLock()
	e := h.repos[key]
	h.mu.RUnlock()
	if e == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("no repository %q: %w", key, ErrNotFound))
		return nil, nil
	}
	e.mu.Lock()
	hd, msg := e.handle, e.err
	e.mu.Unlock()
	if hd == nil {
		writeError(w, http.StatusServiceUnavailable, fmt.Errorf("%s cannot be opened: %s", e.name, msg))
		return nil, nil
	}
	return e, hd
}

func (h *Hub) handleBoard(w http.ResponseWriter, r *http.Request) {
	_, hd := h.repo(w, r.PathValue("repo"))
	if hd == nil {
		return
	}
	b, err := hd.Board.Board(r.URL.Query().Get("board"), r.URL.Query().Get("q"))
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (h *Hub) handleDetail(w http.ResponseWriter, r *http.Request) {
	_, hd := h.repo(w, r.PathValue("repo"))
	if hd == nil {
		return
	}
	d, err := hd.Board.Detail(r.PathValue("id"))
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// handleRepoAPI hands the rest of the path to the repository's epic API, as
// if it had been asked under /api/.
func (h *Hub) handleRepoAPI(w http.ResponseWriter, r *http.Request) {
	e, _ := h.repo(w, r.PathValue("repo"))
	if e == nil {
		return
	}
	serveAPI(e, w, r, r.PathValue("rest"))
}

func serveAPI(e *repoEntry, w http.ResponseWriter, r *http.Request, rest string) {
	e.mu.Lock()
	api := e.api
	e.mu.Unlock()
	r2 := r.Clone(r.Context())
	r2.URL.Path, r2.URL.RawPath = "/api/"+rest, ""
	api.ServeHTTP(w, r2)
}

// getOnly answers anything but a read with 405: the patterns above take every
// method under /api/, so the page's own pattern has to as well, and a file
// server would otherwise answer a POST.
func getOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
