package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/watch"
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
}

// BoardSource is one repository's board data.
type BoardSource interface {
	// Board reads the named board; "" is the default. An unknown name wraps
	// ErrNotFound.
	Board(name string) (*Board, error)
	// Detail is the ticket as 'jaira show --json' prints it.
	Detail(id string) (map[string]any, error)
	// Scan is cheap: the 2 s rescan runs it for every repository.
	Scan() (Scanned, error)
	// WatchDirs are the directories whose changes the page shows live.
	WatchDirs() []string
}

// Handle is one opened repository.
type Handle struct {
	// Server carries the epic portal's source, fetch and push of this repo.
	Server *Server
	Board  BoardSource
	// Writer takes the ticket writes of /api/repos/{repo}/tickets...; nil
	// answers them 404.
	Writer Writer
}

// RepoInfo is a repository as /api/repos lists it. A repository that could
// not be opened is listed with its error, and the others serve on.
type RepoInfo struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Root  string `json:"root"`
	Open  int    `json:"open"`
	Error string `json:"error,omitzero"`
	// Start marks the repository the epic portal's own /api/ endpoints serve.
	Start bool `json:"start,omitzero"`
	// Hidden marks the start repository when the project list does not hold
	// it: listed so the UI knows what the legacy endpoints serve, never shown.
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
	// Start is the repository 'jaira web' was started in. The epic portal's
	// own endpoints under /api/ serve it; "" means none, and they answer
	// 404. It may be a linked worktree that Roots lists as its main checkout.
	Start string
	// Open builds the sources of the repository at root.
	Open func(root string) (*Handle, error)
	// Version is what /api/hello reports.
	Version string
	// FetchEvery is how often each repository fetches; 0 never.
	FetchEvery time.Duration
	// Rescan is the interval of the reconcile and fingerprint pass; 0 is 2 s.
	Rescan time.Duration
	// NoWatch turns the file watchers off, leaving the rescan alone. For tests.
	NoWatch bool
	Log     *log.Logger

	mu    sync.RWMutex
	repos map[string]*repoEntry // by key
	order []string              // listed keys, in Roots order
	start string                // key of the Start repo, "" none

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
	open   int
	fp     string
	seen   bool // fp holds a first scan

	stopFetch chan struct{}
	stopWatch chan struct{}
	closeFsn  func()
}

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

// Close stops every watcher and fetch loop and ends the event streams.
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
	})
}

func (e *repoEntry) stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.stopFetch != nil {
		close(e.stopFetch)
		e.stopFetch = nil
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

// Reconcile brings the served repositories in line with Roots, retries the
// ones that could not be opened, and publishes an event for every repository
// whose fingerprint moved since the last look and for a changed list.
func (h *Hub) Reconcile() {
	h.init()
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
		key := RepoKey(w.root)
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
		h.start = RepoKey(startRoot)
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
			e.handle = opened
			if opened.Server.Log == nil {
				opened.Server.Log = h.Log
			}
			e.api = opened.Server.apiMux()
			e.err = ""
			changed = true
			if h.FetchEvery > 0 && opened.Server.Fetch != nil {
				e.stopFetch = make(chan struct{})
				go opened.Server.Loop(h.FetchEvery, e.stopFetch)
			}
			if !h.NoWatch {
				e.watch(h, opened)
			}
		}
		hd = e.handle
		e.mu.Unlock()
	}

	sc, err := recoverRepo(hd.Board.Scan)
	e.mu.Lock()
	defer e.mu.Unlock()
	if err != nil {
		msg := err.Error()
		if e.err != msg {
			h.logf("repo %s (%s): %v", e.name, e.root, err)
			changed = true
		}
		e.err = msg
		return changed
	}
	if e.err != "" {
		e.err = ""
		changed = true
	}
	e.open = sc.Open
	if e.seen && sc.Fingerprint != e.fp {
		h.broker.publish(Event{Kind: "change", Repo: e.key})
	}
	e.fp, e.seen = sc.Fingerprint, true
	return changed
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
	ch, closeFn, err := watch.Watch(hd.Board.WatchDirs()...)
	if err != nil {
		h.logf("repo %s: no file watcher (%v); the %s rescan carries it", e.name, err, h.rescanEvery())
	}
	e.closeFsn = closeFn
	e.stopWatch = make(chan struct{})
	stop, key := e.stopWatch, e.key
	go func() {
		for {
			select {
			case <-stop:
				return
			case paths := <-ch:
				sort.Strings(paths)
				// The rescan compares against this fingerprint; moving it
				// here keeps one change from arriving twice.
				if sc, err := recoverRepo(hd.Board.Scan); err == nil {
					e.mu.Lock()
					e.fp, e.seen, e.open = sc.Fingerprint, true, sc.Open
					e.mu.Unlock()
				}
				h.broker.publish(Event{Kind: "change", Repo: key, Paths: paths})
			}
		}
	}()
}

// Handler is the whole address: the hub's own endpoints, the epic portal's
// under /api/ for the Start repository and under /api/repos/{repo}/ for any,
// and the page.
func (h *Hub) Handler() http.Handler {
	h.init()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/hello", h.handleHello)
	mux.HandleFunc("GET /api/repos", h.handleRepos)
	mux.HandleFunc("GET /api/events", h.handleEvents)
	mux.HandleFunc("GET /api/repos/{repo}/board", h.handleBoard)
	mux.HandleFunc("GET /api/repos/{repo}/tickets/{id}", h.handleDetail)
	h.writeRoutes(mux)
	mux.HandleFunc("/api/repos/{repo}/{rest...}", h.handleRepoAPI)
	mux.HandleFunc("/api/{rest...}", h.handleLegacy)
	mux.Handle("/", getOnly(pageHandler()))
	return logRequests(h.Log, guard(mux))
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

func (h *Hub) handleRepos(w http.ResponseWriter, _ *http.Request) {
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
		out = append(out, RepoInfo{Key: e.key, Name: e.name, Root: e.root, Open: e.open, Error: e.err, Start: key == h.start, Hidden: hiddenStart && key == h.start})
		e.mu.Unlock()
	}
	writeJSON(w, http.StatusOK, out)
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
	b, err := hd.Board.Board(r.URL.Query().Get("board"))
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

// handleRepoAPI hands the rest of the path to the repository's epic portal
// API, as if it had been asked under /api/.
func (h *Hub) handleRepoAPI(w http.ResponseWriter, r *http.Request) {
	e, _ := h.repo(w, r.PathValue("repo"))
	if e == nil {
		return
	}
	serveAPI(e, w, r, r.PathValue("rest"))
}

// handleLegacy serves /api/... of the epic portal for the Start repository.
func (h *Hub) handleLegacy(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	key := h.start
	h.mu.RUnlock()
	if key == "" {
		writeError(w, http.StatusNotFound, fmt.Errorf("no board here: jaira web was started outside a jaira board, pick a repository under /api/repos/{repo}/: %w", ErrNotFound))
		return
	}
	e, _ := h.repo(w, key)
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
