package web

import (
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
)

// Handle is one opened project.
type Handle struct {
	// Server is the project's own: it holds the store, the sync state and the
	// phones of this project and of no other.
	Server *Server
	// Waiting counts what waits there for the person 'jaira web' runs as.
	// problem says why the count may be short, err why there is none.
	Waiting func() (n int, problem string, err error)
}

// Project is one project as GET /api/projects lists it.
type Project struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Waiting int    `json:"waiting"`
	// Problem is why Waiting may be short.
	Problem string `json:"problem,omitzero"`
	// Error is why the project cannot be shown.
	Error string `json:"error,omitzero"`
}

// Projects is the answer of GET /api/projects. Start is the key of the one an
// address without a project opens, "" when there is none.
type Projects struct {
	Start    string    `json:"start"`
	Projects []Project `json:"projects"`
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
	// AllowHost and Log are as in Server, for what belongs to no project.
	AllowHost string
	Log       *log.Logger

	mu       sync.Mutex
	projects map[string]*hubProject // by key
	closed   bool
}

type hubProject struct {
	key, name, root string
	asked           atomic.Int64 // when somebody last looked, in Unix seconds

	mu      sync.Mutex
	handle  *Handle
	handler http.Handler
	stop    chan struct{}
	gone    bool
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
	if opened.Server.Fetch != nil && !p.gone {
		p.stop = make(chan struct{})
		go opened.Server.Loop(h.FetchEvery, func(last time.Time) bool {
			return time.Since(time.Unix(p.asked.Load(), 0)) < lookedAt || time.Since(last) >= idleFetch
		}, p.stop)
	}
	return p.handle, p.handler, nil
}

func (p *hubProject) drop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.gone = true
	if p.stop != nil {
		close(p.stop)
		p.stop = nil
	}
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
// so one that cannot be read says why and holds up nothing of the others.
func (h *Hub) Projects() Projects {
	found := h.list()
	out := Projects{Projects: make([]Project, len(found))}
	names := map[string]int{}
	for _, p := range found {
		names[p.name]++
	}
	var wg sync.WaitGroup
	for i, p := range found {
		v := &out.Projects[i]
		v.Key, v.Name = p.key, p.name
		if names[p.name] > 1 {
			v.Name += " (" + p.root + ")"
		}
		wg.Go(func() {
			err := recovered(func() error {
				opened, _, err := h.open(p)
				if err == nil {
					v.Waiting, v.Problem, err = opened.Waiting()
				}
				return err
			})
			if err != nil {
				v.Error = err.Error()
			}
		})
	}
	wg.Wait()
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
	// One build serves both pages; it picks by the path.
	page.HandleFunc("GET /waiting", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, dist, "index.html")
	})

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
