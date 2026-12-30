package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
)

const allowed = "board.example.ts.net"

// testHub serves the projects in *roots; one whose path holds "broken" does
// not open. Each project's source is in the map by its root.
func testHub(t *testing.T, roots *[]string, start string) (*Hub, map[string]*fakeSource) {
	t.Helper()
	sources := map[string]*fakeSource{}
	for _, r := range *roots {
		sources[r] = &fakeSource{}
	}
	h := &Hub{
		Roots: func() []string { return *roots },
		Start: start,
		Open: func(root string) (*Handle, error) {
			if strings.Contains(root, "broken") {
				return nil, errors.New("no lanes there")
			}
			if strings.Contains(root, "panics") {
				panic("boom")
			}
			src := sources[root]
			if src == nil {
				src = &fakeSource{}
			}
			return &Handle{
				Server:  &Server{Source: src, AllowHost: allowed, Phones: &phone.Store{Registry: &phone.Registry{Home: t.TempDir()}, Project: ProjectKey(root)}},
				Waiting: func() (int, string, error) { return len(root), "", nil },
			}, nil
		},
		AllowHost: allowed,
	}
	t.Cleanup(h.Close)
	return h, sources
}

func projectsOf(t *testing.T, h http.Handler) Projects {
	t.Helper()
	w := do(t, h, "GET", "/api/projects", "")
	var got Projects
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != 200 {
		t.Fatalf("projects: %d %s", w.Code, w.Body)
	}
	return got
}

// Every known project once, a broken one with its reason beside the others;
// what is opened or gone meanwhile shows in the next list.
func TestHubListsProjects(t *testing.T) {
	roots := []string{"/a/broken", "/a/app", "/a/panics", "/b/app", "/a/app", "/c/shop"}
	hub, _ := testHub(t, &roots, "")
	h := hub.Handler()
	got := projectsOf(t, h)
	var lines []string
	for _, p := range got.Projects {
		lines = append(lines, p.Name+": "+strings.SplitN(p.Error, "\n", 2)[0])
	}
	if want := "broken: no lanes there|app (/a/app): |panics: panic: boom|app (/b/app): |shop: "; strings.Join(lines, "|") != want {
		t.Fatalf("got  %s\nwant %s", strings.Join(lines, "|"), want)
	}
	if n := got.Projects[4].Waiting; n == nil || *n != len("/c/shop") {
		t.Errorf("shop: %+v", got.Projects[4])
	}
	// The last used one that opens, and the one it was started in before any.
	if got.Start != ProjectKey("/a/app") {
		t.Errorf("start = %q", got.Start)
	}
	hub.Start = "/c/shop"
	if got := projectsOf(t, h); got.Start != ProjectKey("/c/shop") {
		t.Errorf("start in shop = %q", got.Start)
	}
	if w := do(t, h, "GET", "/p/"+ProjectKey("/a/broken")+"/api/waiting", ""); w.Code != 503 || !strings.Contains(w.Body.String(), "no lanes there") {
		t.Errorf("broken: %d %s", w.Code, w.Body)
	}

	key := "/p/" + ProjectKey("/d/new") + "/api/boards"
	if w := do(t, h, "GET", key, ""); w.Code != 404 {
		t.Errorf("unknown project: %d %s", w.Code, w.Body)
	}
	roots = []string{"/a/broken", "/d/new"}
	if w := do(t, h, "GET", key, ""); w.Code != 200 {
		t.Errorf("a board opened meanwhile: %d %s", w.Code, w.Body)
	}
	if got := projectsOf(t, h); len(got.Projects) != 2 || got.Start != ProjectKey("/d/new") {
		t.Errorf("after the change: %+v", got)
	}
	if w := do(t, h, "GET", "/p/"+ProjectKey("/c/shop")+"/api/boards", ""); w.Code != 404 {
		t.Errorf("a project that is gone: %d", w.Code)
	}
}

func TestHubWithoutProjects(t *testing.T) {
	hub, _ := testHub(t, &[]string{}, "")
	if got := strings.TrimSpace(do(t, hub.Handler(), "GET", "/api/projects", "").Body.String()); got != `{"start":"","projects":[]}` {
		t.Errorf("got %s", got)
	}
}

func TestHubSaysThePersonsLanguage(t *testing.T) {
	hub, _ := testHub(t, &[]string{}, "")
	hub.Language = func() string { return "Deutsch" }
	if got := strings.TrimSpace(do(t, hub.Handler(), "GET", "/api/projects", "").Body.String()); got != `{"start":"","projects":[],"language":"Deutsch"}` {
		t.Errorf("got %s", got)
	}
}

// A write reaches the project in its path and no other, and one that names
// none reaches nobody.
func TestHubWritesIntoTheNamedProjectOnly(t *testing.T) {
	roots := []string{"/a/app", "/b/app"}
	hub, src := testHub(t, &roots, "/a/app")
	h := hub.Handler()
	if w := do(t, h, "POST", "/p/"+ProjectKey("/b/app")+"/api/epics/login/tickets", `{"id":"B"}`); w.Code != 200 {
		t.Fatalf("write: %d %s", w.Code, w.Body)
	}
	if w := do(t, h, "POST", "/p/"+ProjectKey("/b/app")+"/api/epics/a%2Fb/tickets", `{"id":"B"}`); w.Code != 404 || !strings.Contains(w.Body.String(), "a/b") {
		t.Errorf("a name with a slash: %d %s", w.Code, w.Body)
	}
	for _, path := range []string{"/api/epics/login/tickets", "/api/decisions", "/api/asks", "/p/", "/p//api/epics/login/tickets"} {
		if w := do(t, h, "POST", path, `{"id":"B"}`); w.Code < 300 {
			t.Errorf("POST %s: %d, want a refusal", path, w.Code)
		}
	}
	if a, b := src["/a/app"].assigned, src["/b/app"].assigned; len(a) != 0 || len(b) != 1 {
		t.Errorf("a got %v, b got %v", a, b)
	}
}

// Both pages, the list and everything under a project answer the same hosts,
// and a foreign one learns nothing, not even which projects there are.
func TestHubGuardsEveryPath(t *testing.T) {
	roots := []string{"/a/app", "/a/broken"}
	hub, src := testHub(t, &roots, "")
	h := hub.Handler()
	app, broken := "/p/"+ProjectKey("/a/app"), "/p/"+ProjectKey("/a/broken")
	origin := []string{"Origin", "https://" + allowed}
	for _, c := range []struct {
		method, path, host string
		hdr                []string
		want               int
	}{
		{"GET", "/", "127.0.0.1:1", nil, 200},
		{"GET", "/waiting", "127.0.0.1:1", nil, 200},
		{"GET", "/", allowed, nil, 200},
		{"GET", "/waiting", allowed, nil, 200},
		{"GET", "/messages", allowed, nil, 200},
		{"GET", "/api/projects", allowed, nil, 200},
		{"GET", app + "/api/waiting", allowed, nil, 200},
		{"GET", broken + "/api/waiting", allowed, nil, 503},
		{"GET", "/p/none/api/waiting", allowed, nil, 404},
		{"GET", "/", "evil.example", nil, 403},
		{"GET", "/waiting", "evil.example", nil, 403},
		{"GET", "/api/projects", "evil.example", nil, 403},
		{"GET", app + "/api/waiting", "evil.example", nil, 403},
		{"GET", broken + "/api/waiting", "evil.example", nil, 403},
		{"GET", "/p/none/api/waiting", "evil.example", nil, 403},
		{"POST", app + "/api/epics/login/tickets", allowed, origin, 403},
		{"POST", app + "/api/epics/login/tickets", "127.0.0.1:1", []string{"Origin", "https://evil.example"}, 403},
		{"POST", app + "/api/decisions", allowed, []string{"Origin", "https://evil.example"}, 403},
		// Through the guard: refused for the missing signature.
		{"POST", app + "/api/decisions", allowed, origin, 409},
		{"POST", "/api/projects", allowed, origin, 403},
		{"POST", "/api/projects", "127.0.0.1:1", nil, 405},
	} {
		r := httptest.NewRequest(c.method, c.path, strings.NewReader(`{"id":"B"}`))
		r.Host = c.host
		for i := 0; i+1 < len(c.hdr); i += 2 {
			r.Header.Set(c.hdr[i], c.hdr[i+1])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s %s as %s: %d %.120s; want %d", c.method, c.path, c.host, w.Code, w.Body, c.want)
		}
		if page := c.path == "/" || c.path == "/waiting" || c.path == "/messages"; page && c.want == 200 && !strings.Contains(w.Body.String(), `<div id="app">`) {
			t.Errorf("%s is not the page: %.120s", c.path, w.Body)
		}
	}
	if got := src["/a/app"].assigned; len(got) != 0 {
		t.Errorf("refused, yet written: %v", got)
	}
}

// A project is fetched as soon as it is opened, and no more once it is gone.
func TestHubFetchesOpenedProjects(t *testing.T) {
	roots := []string{"/a/app"}
	fetched := make(chan struct{}, 1000)
	hub := &Hub{
		Roots:      func() []string { return roots },
		FetchEvery: time.Millisecond,
		Open: func(string) (*Handle, error) {
			return &Handle{
				Server:  &Server{Source: &fakeSource{}, Fetch: func() error { fetched <- struct{}{}; return nil }},
				Waiting: func() (int, string, error) { return 0, "", nil },
			}, nil
		},
	}
	defer hub.Close()
	h := hub.Handler()
	projectsOf(t, h)
	next := func(what string) {
		t.Helper()
		select {
		case <-fetched:
		case <-time.After(5 * time.Second):
			t.Fatal("no fetch " + what)
		}
	}
	next("at the start")
	select {
	case <-fetched:
		t.Fatal("a project nobody looks at is fetched again at once")
	case <-time.After(50 * time.Millisecond):
	}
	do(t, h, "GET", "/p/"+ProjectKey("/a/app")+"/api/boards", "")
	next("while somebody looks")
	roots = nil
	projectsOf(t, h)
	time.Sleep(20 * time.Millisecond)
	for len(fetched) > 0 {
		<-fetched
	}
	select {
	case <-fetched:
		t.Error("still fetched after the project went")
	case <-time.After(50 * time.Millisecond):
	}
}

// A project that hangs is named after a while and holds up nothing: not the
// list, not the others, and not the list again once it has left it. One that
// does not open is no start and has an error; one that is open and only not
// counted has none, its page works, and its count is unknown and not 0.
func TestHubOutlivesAProjectThatHangs(t *testing.T) {
	for _, where := range []string{"open", "count", "stale"} {
		t.Run(where, func(t *testing.T) {
			roots := []string{"/a/hangs", "/a/app"}
			free, hanging := make(chan struct{}), make(chan struct{})
			defer close(free)
			var hangs atomic.Int32
			hub := &Hub{
				Roots: func() []string { return roots },
				Open: func(root string) (*Handle, error) {
					hang := func(at string) {
						if at == where && root == "/a/hangs" {
							if hangs.Add(1) == 1 {
								close(hanging)
							}
							<-free
						}
					}
					hang("open")
					return &Handle{
						Server:  &Server{Source: &fakeSource{}},
						Waiting: func() (int, string, error) { hang("count"); return 3, "", nil },
						Stale:   func() bool { hang("stale"); return false },
					}, nil
				},
			}
			// The time is over once the one hangs and the other has answered,
			// however fast the machine is.
			hub.late = func() <-chan time.Time {
				over := make(chan time.Time)
				hub.mu.Lock()
				app := hub.projects[ProjectKey("/a/app")]
				hub.mu.Unlock()
				go func() {
					defer close(over)
					<-hanging
					for isLooking := true; isLooking; time.Sleep(time.Millisecond) {
						app.lookMu.Lock()
						isLooking = app.looking != nil
						app.lookMu.Unlock()
					}
				}()
				return over
			}
			defer hub.Close()
			h := hub.Handler()
			start := "/a/hangs"
			if where == "open" {
				start = "/a/app"
			}
			for range 3 {
				got := projectsOf(t, h)
				bad, app := got.Projects[0], got.Projects[1]
				if bad.Waiting != nil || (bad.Error != "") != (where == "open") || (bad.Problem != "") == (where == "open") {
					t.Fatalf("%+v", bad)
				}
				if app.Waiting == nil || *app.Waiting != 3 || app.Error != "" || got.Start != ProjectKey(start) {
					t.Fatalf("%+v, start %s", app, got.Start)
				}
			}
			if n := hangs.Load(); n != 1 {
				t.Errorf("%d looks hang in one project", n)
			}
			if where != "open" {
				if w := do(t, h, "GET", "/p/"+ProjectKey("/a/hangs")+"/api/boards", ""); w.Code != 200 {
					t.Errorf("its own page: %d %s", w.Code, w.Body)
				}
			}
			roots = roots[1:]
			if got := projectsOf(t, h); len(got.Projects) != 1 || got.Projects[0].Error != "" {
				t.Errorf("after it left: %+v", got)
			}
			if w := do(t, h, "GET", "/p/"+ProjectKey("/a/app")+"/api/boards", ""); w.Code != 200 {
				t.Errorf("the other project: %d %s", w.Code, w.Body)
			}
		})
	}
}

// What a project was opened with may change: then it is opened again, and what
// was opened before is fetched no more.
func TestHubOpensAChangedProjectAgain(t *testing.T) {
	var opens, stale atomic.Int32
	var fetches [2]atomic.Int32
	hub := &Hub{
		Roots:      func() []string { return []string{"/a/app"} },
		FetchEvery: time.Millisecond,
		Open: func(string) (*Handle, error) {
			n := opens.Add(1)
			return &Handle{
				Server:  &Server{Source: &fakeSource{}, Fetch: func() error { fetches[n-1].Add(1); return nil }},
				Waiting: func() (int, string, error) { return int(n), "", nil },
				Stale:   func() bool { return stale.Load() == n },
			}, nil
		},
	}
	defer hub.Close()
	h := hub.Handler()
	look := func(want int) {
		t.Helper()
		if got := projectsOf(t, h).Projects[0]; got.Waiting == nil || *got.Waiting != want {
			t.Fatalf("%+v, want what opening %d says", got, want)
		}
		do(t, h, "GET", "/p/"+ProjectKey("/a/app")+"/api/boards", "")
	}
	look(1)
	look(1)
	stale.Store(1)
	look(2)
	look(2)
	for end := time.Now().Add(5 * time.Second); fetches[1].Load() < 3; time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the project opened again is not fetched")
		}
	}
	time.Sleep(20 * time.Millisecond)
	was := fetches[0].Load()
	time.Sleep(50 * time.Millisecond)
	if fetches[0].Load() != was {
		t.Error("what was opened before is still fetched")
	}
}
