package web

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed all:ui/dist
var distFS embed.FS

const (
	// A project somebody looked at this recently is fetched every FetchEvery,
	// any other only every idleFetch: its count in the switcher may lag, and
	// twenty projects do not ask twenty remotes every minute.
	lookedAt  = 2 * time.Minute
	idleFetch = 10 * time.Minute
	// The list waits this long for one project: a git or a disk that hangs
	// must not hold up the others.
	answerWithin = 10 * time.Second
)

// Handle is one opened project.
type Handle struct {
	// Server is the project's own: it holds the store, the sync state and what
	// phones asked for in this project and in no other.
	Server *Server
	// Waiting counts what waits there for the person 'jaira web' runs as.
	// problem says why the count may be short, err why there is none.
	Waiting func() (n int, problem string, err error)
	// Stale says that what Open read has changed since, so the project has to
	// be opened again; nil for never. Asked with every list.
	Stale func() bool
}

// Project is one project as GET /api/projects lists it.
type Project struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Waiting is null while it is not known, never 0.
	Waiting *int `json:"waiting"`
	// Problem is why Waiting may be short, or is not known.
	Problem string `json:"problem,omitzero"`
	// Error is why the project cannot be shown. One that is open and only slow
	// to count has none: its page works.
	Error string `json:"error,omitzero"`
}

// Projects is the answer of GET /api/projects. Start is the key of the one an
// address without a project opens, "" when there is none.
type Projects struct {
	Start    string    `json:"start"`
	Projects []Project `json:"projects"`
	// Language is the person's "language" setting, which the page speaks.
	Language string `json:"language,omitempty"`
}

// Hub serves every project jaira knows from one address: the page, the list of
// projects, and each project's own Server under /p/{key}/. There is no API
// without a project in its path, so nothing can reach one by default.
type Hub struct {
	// Roots lists the projects' canonical roots, the last used first. It is
	// asked again for every list, so a board opened meanwhile appears.
	Roots func() []string
	// Start is the root 'jaira web' was started in, one of Roots; "" outside
	// a board.
	Start string
	// Open builds the project at root.
	Open func(root string) (*Handle, error)
	// FetchEvery is how often the project being looked at is fetched.
	FetchEvery time.Duration
	// Language reads the person's "language" setting; nil: none.
	Language func() string
	// AllowHost and Log are as in Server, for what belongs to no project.
	AllowHost string
	Log       *log.Logger

	late     func() <-chan time.Time // answerWithin is over; replaced by tests
	mu       sync.Mutex
	projects map[string]*hubProject // by key
	closed   bool
}

type hubProject struct {
	key, name, root string
	asked           atomic.Int64 // when somebody last looked, in Unix seconds
	// served ends when the project leaves the list; drop ends it and waits for
	// nothing, as a project that hangs holds mu.
	served context.Context
	drop   context.CancelFunc
	isOpen atomic.Bool // handle is set; read while an Open that hangs holds mu

	mu      sync.Mutex
	handle  *Handle
	handler http.Handler
	end     context.CancelFunc // ends handle's fetch loop and event streams

	lookMu  sync.Mutex
	looking *look // the one under way
}

// look is one count of what waits in a project; the rest is set once done is
// closed.
type look struct {
	done    chan struct{}
	waiting int
	problem string
	err     error
}

// list brings the served projects in line with Roots and returns them in its
// order.
func (h *Hub) list() []*hubProject {
	roots := h.Roots()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil
	}
	was := h.projects
	h.projects = make(map[string]*hubProject, len(roots))
	var out []*hubProject
	for _, root := range roots {
		key := ProjectKey(root)
		if h.projects[key] != nil {
			continue
		}
		p := was[key]
		if p == nil {
			p = &hubProject{key: key, name: baseName(root), root: root}
			p.served, p.drop = context.WithCancel(context.Background())
		}
		delete(was, key)
		h.projects[key] = p
		out = append(out, p)
	}
	for _, p := range was {
		p.drop()
	}
	return out
}

// find is the project under key, looked for again when it is not known yet.
func (h *Hub) find(key string) *hubProject {
	known := func() *hubProject {
		h.mu.Lock()
		defer h.mu.Unlock()
		return h.projects[key]
	}
	if p := known(); p != nil {
		return p
	}
	h.list()
	return known()
}

// open opens p unless it is open. One that failed is tried again each time.
func (h *Hub) open(p *hubProject) (*Handle, http.Handler, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle != nil {
		return p.handle, p.handler, nil
	}
	var opened *Handle
	if err := recovered(func() (err error) { opened, err = h.Open(p.root); return err }); err != nil {
		return nil, nil, err
	}
	p.handle, p.handler = opened, http.StripPrefix("/p/"+p.key, opened.Server.Handler())
	p.isOpen.Store(true)
	var live context.Context
	live, p.end = context.WithCancel(p.served)
	opened.Server.ended = live.Done()
	if opened.Server.Fetch != nil && live.Err() == nil {
		go opened.Server.Loop(h.FetchEvery, func(last time.Time) bool {
			return time.Since(time.Unix(p.asked.Load(), 0)) < lookedAt || time.Since(last) >= idleFetch
		}, live.Done())
	}
	return p.handle, p.handler, nil
}

// reopen opens p, and opens it again when what it was opened with has changed.
func (h *Hub) reopen(p *hubProject) (*Handle, error) {
	opened, _, err := h.open(p)
	if err != nil || opened.Stale == nil || !opened.Stale() {
		return opened, err
	}
	p.mu.Lock()
	if p.handle == opened {
		p.handle, p.handler = nil, nil
		p.isOpen.Store(false)
		p.end()
	}
	p.mu.Unlock()
	opened, _, err = h.open(p)
	return opened, err
}

// look counts what waits in p. One that still runs is joined, so a project
// that hangs costs one goroutine and not one per list.
func (h *Hub) look(p *hubProject) *look {
	p.lookMu.Lock()
	defer p.lookMu.Unlock()
	if p.looking != nil {
		return p.looking
	}
	l := &look{done: make(chan struct{})}
	p.looking = l
	go func() {
		l.err = recovered(func() error {
			opened, err := h.reopen(p)
			if err == nil {
				l.waiting, l.problem, err = opened.Waiting()
			}
			return err
		})
		p.lookMu.Lock()
		defer p.lookMu.Unlock()
		p.looking = nil
		close(l.done)
	}()
	return l
}

// Close ends every fetch loop; the hub serves no project after it.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for _, p := range h.projects {
		p.drop()
	}
	h.projects = nil
}

// Projects lists every project with what waits there. Each is read on its own,
// so one that cannot be read, or not in time, says why and holds up nothing of
// the others.
func (h *Hub) Projects() Projects {
	found := h.list()
	out := Projects{Projects: make([]Project, len(found))}
	if h.Language != nil {
		out.Language = h.Language()
	}
	roots := make([]string, len(found))
	for i, p := range found {
		roots[i] = p.root
	}
	names := ProjectNames(roots)
	looks := make([]*look, len(found))
	for i, p := range found {
		looks[i] = h.look(p)
		v := &out.Projects[i]
		v.Key, v.Name = p.key, names[i]
	}
	late := time.After(answerWithin)
	if h.late != nil {
		late = h.late()
	}
wait:
	for _, l := range looks {
		select {
		case <-l.done:
		case <-late:
			break wait
		}
	}
	for i, l := range looks {
		v := &out.Projects[i]
		select {
		case <-l.done:
			v.Problem, v.Error = l.problem, errText(l.err)
			if l.err == nil {
				v.Waiting = &l.waiting
			}
		default:
			if found[i].isOpen.Load() {
				v.Problem = fmt.Sprintf("it took longer than %v; it is counted again with the next look", answerWithin)
			} else {
				v.Error = fmt.Sprintf("it did not answer within %v; it is asked again with the next look", answerWithin)
			}
		}
	}
	for i, p := range found {
		switch {
		case p.root == h.Start:
			out.Start = p.key
			return out
		case out.Start == "" && out.Projects[i].Error == "":
			out.Start = p.key
		}
	}
	if out.Start == "" && len(found) > 0 {
		out.Start = found[0].key
	}
	return out
}

// Handler is the whole address. A project's Server guards what is under its
// path itself, as it knows which writes a phone signs; the rest is guarded here.
func (h *Hub) Handler() http.Handler {
	front := &Server{AllowHost: h.AllowHost, Log: h.Log}
	guarded := func(f http.HandlerFunc) http.Handler { return front.logged(front.guard(f)) }
	dist, err := fs.Sub(distFS, "ui/dist")
	if err != nil {
		panic(err)
	}
	page := http.NewServeMux()
	page.HandleFunc("GET /api/projects", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, h.Projects())
	})
	page.Handle("GET /", http.FileServerFS(dist))
	// One build serves every page; it picks by the path.
	for _, path := range []string{"/waiting", "/messages"} {
		page.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, dist, "index.html")
		})
	}

	mux := http.NewServeMux()
	mux.Handle("/", guarded(page.ServeHTTP))
	mux.HandleFunc("/p/{key}/", func(w http.ResponseWriter, r *http.Request) {
		refuse := func(status int, err error) {
			guarded(func(w http.ResponseWriter, _ *http.Request) { writeError(w, status, err) }).ServeHTTP(w, r)
		}
		p := h.find(r.PathValue("key"))
		if p == nil {
			refuse(http.StatusNotFound, fmt.Errorf("jaira knows no project %q on this computer", r.PathValue("key")))
			return
		}
		_, handler, err := h.open(p)
		if err != nil {
			refuse(http.StatusServiceUnavailable, fmt.Errorf("%s cannot be opened: %w", p.name, err))
			return
		}
		p.asked.Store(time.Now().Unix())
		handler.ServeHTTP(w, r)
	})
	return mux
}
