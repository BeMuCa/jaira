package web

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/BeMuCa/jaira/core/project"
)

// The list of projects waits this long for one of them: a git or a disk that
// hangs must not hold up the others.
const answerWithin = 10 * time.Second

// Project is one project as GET /api/projects lists it, for the page at
// /waiting. Its own API is under /p/{key}/api/.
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
}

// look is one count of what waits in a project; the rest is set once done is
// closed.
type look struct {
	done    chan struct{}
	waiting int
	problem string
	err     error
}

// look counts what waits in e. One that still runs is joined, so a project
// that hangs costs one goroutine and not one per list.
func (e *repoEntry) look() *look {
	e.lookMu.Lock()
	defer e.lookMu.Unlock()
	if e.looking != nil {
		return e.looking
	}
	l := &look{done: make(chan struct{})}
	e.looking = l
	go func() {
		e.mu.Lock()
		hd, broken := e.handle, e.err
		e.mu.Unlock()
		switch {
		case hd == nil:
			if broken == "" {
				broken = "not opened yet"
			}
			l.err = errors.New(broken)
		case hd.Waiting == nil:
			l.err = errors.New("what waits there cannot be counted")
		default:
			_, l.err = recoverRepo(func() (struct{}, error) {
				var err error
				l.waiting, l.problem, err = hd.Waiting()
				return struct{}{}, err
			})
		}
		e.lookMu.Lock()
		defer e.lookMu.Unlock()
		e.looking = nil
		close(l.done)
	}()
	return l
}

func (e *repoEntry) isOpen() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.handle != nil
}

// projects lists every project with what waits there. Each is read on its own,
// so one that cannot be read, or not in time, says why and holds up nothing of
// the others.
func (h *Hub) projects() Projects {
	h.mu.RLock()
	keys := h.order
	if h.start != "" && !slices.Contains(keys, h.start) {
		keys = append(slices.Clone(keys), h.start)
	}
	var listed []*repoEntry
	for _, k := range keys {
		if e := h.repos[k]; e != nil {
			listed = append(listed, e)
		}
	}
	h.mu.RUnlock()

	// A linked worktree added by POST /api/repos is no project of its own: what
	// a phone signs there names the main checkout.
	found := slices.DeleteFunc(listed, func(e *repoEntry) bool { return project.Board(e.root) != e.root })

	out := Projects{Projects: make([]Project, len(found))}
	names := map[string]int{}
	for _, e := range found {
		names[e.name]++
	}
	looks := make([]*look, len(found))
	for i, e := range found {
		looks[i] = e.look()
		v := &out.Projects[i]
		v.Key, v.Name = e.key, e.name
		if names[e.name] > 1 {
			// Not the directory: the proxy shortens it to the name itself.
			v.Name += " (" + e.key[len(e.key)-6:] + ")"
		}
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
			if found[i].isOpen() {
				v.Problem = fmt.Sprintf("it took longer than %v; it is counted again with the next look", answerWithin)
			} else {
				v.Error = fmt.Sprintf("it did not answer within %v; it is asked again with the next look", answerWithin)
			}
		}
	}
	start := ""
	if h.Start != "" {
		start = ProjectKey(project.Board(h.Start))
	}
	for i, p := range out.Projects {
		if p.Key == start {
			out.Start = start
			return out
		}
		if out.Start == "" && p.Error == "" {
			out.Start = out.Projects[i].Key
		}
	}
	if out.Start == "" && len(out.Projects) > 0 {
		out.Start = out.Projects[0].Key
	}
	return out
}

func (h *Hub) handleProjects(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.projects())
}

// handleProjectAPI hands the rest of the path to the project's own API, as if
// it had been asked under /api/.
func (h *Hub) handleProjectAPI(w http.ResponseWriter, r *http.Request) {
	e, _ := h.repo(w, r.PathValue("key"))
	if e == nil {
		return
	}
	serveAPI(e, w, r, r.PathValue("rest"))
}
