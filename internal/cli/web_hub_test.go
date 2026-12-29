package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/web"
)

// soloBoard is one repository with a board and a bare remote of its own,
// its git user called name.
func soloBoard(t *testing.T, base, name string) string {
	t.Helper()
	bare := filepath.Join(base, name+".git")
	gitRun(t, base, "init", "--bare", "--quiet", bare)
	dir := filepath.Join(base, name)
	gitRun(t, base, "clone", "--quiet", bare, dir)
	gitRun(t, dir, "config", "user.name", name)
	gitRun(t, dir, "config", "user.email", name+"@example.test")
	if out, err := runCLI(t, dir, "init"); err != nil {
		t.Fatalf("init %s: %v\n%s", name, err, out)
	}
	return dir
}

func webHubFor(roots ...string) *web.Hub {
	return &web.Hub{
		Roots:  func() []string { return roots },
		Start:  roots[0],
		Open:   openWebRepo,
		Rescan: 0,
	}
}

func hubGet(t *testing.T, h http.Handler, path string, v any) {
	t.Helper()
	webGet(t, h, path, v)
}

// Two repositories answer in one process, each with its own tickets, its own
// people and its own git identity, while the per-command state of the CLI is
// neither read nor written: g.dir points nowhere and refs is nil for the whole
// run, so a web path that reached for either would act as nobody or panic.
// Run with -race, the concurrent requests are what proves there is no shared
// state left.
func TestWebHubServesTwoReposWithoutTouchingTheCLIsGlobals(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	t.Setenv("JAIRA_USER", "")
	base := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(base, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(base, "no-lanes"))
	ada, grace := soloBoard(t, base, "ada"), soloBoard(t, base, "grace")
	adaTicket := createTicket(t, ada, "Ada's ticket")
	graceTicket := createTicket(t, grace, "Grace's ticket")

	g.dir, refs, peopleCache, openedStore = filepath.Join(base, "nowhere"), nil, nil, nil
	hub := webHubFor(ada, grace)
	t.Cleanup(hub.Close)
	hub.Reconcile()
	h := hub.Handler()

	var repos []web.RepoInfo
	hubGet(t, h, "/api/repos", &repos)
	if len(repos) != 2 || repos[0].Error != "" || repos[1].Error != "" || repos[0].Open != 1 || repos[1].Open != 1 {
		t.Fatalf("repos = %+v", repos)
	}
	if repos[0].Key != web.ProjectKey(project.Canonical(ada)) {
		t.Fatalf("key %q is not the key of %s", repos[0].Key, ada)
	}
	keys := map[string]struct{ title, id, who string }{
		repos[0].Key: {"Ada's ticket", adaTicket, "ada"},
		repos[1].Key: {"Grace's ticket", graceTicket, "grace"},
	}

	var wg sync.WaitGroup
	for key, want := range keys {
		for i := range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				var b web.Board
				webGet(t, h, "/api/repos/"+key+"/board", &b)
				found := 0
				for _, ts := range b.Tickets {
					for _, tk := range ts {
						found++
						if tk["title"] != want.title {
							t.Errorf("board of %s carries %v", want.who, tk["title"])
						}
					}
				}
				if found != 1 {
					t.Errorf("board of %s holds %d tickets, want 1", want.who, found)
				}
				var d map[string]any
				webGet(t, h, "/api/repos/"+key+"/tickets/"+want.id, &d)
				if d["title"] != want.title || d["creator"] != want.who {
					t.Errorf("ticket of %s: title %v creator %v", want.who, d["title"], d["creator"])
				}
				var boards []web.BoardLanes
				webGet(t, h, "/api/repos/"+key+"/boards", &boards)
				// a write through the mounted API, one epic per goroutine
				name := fmt.Sprintf("epic-%s-%d", want.who, i)
				if w := webDo(t, h, "POST", "/api/repos/"+key+"/epics", `{"name":"`+name+`"}`); w.Code != 200 {
					t.Errorf("create %s: %d %s", name, w.Code, w.Body)
				}
			}()
		}
	}
	wg.Wait()

	// the other repo's ticket is not reachable under this repo's key
	if w := webDo(t, h, "GET", "/api/repos/"+repos[0].Key+"/tickets/"+graceTicket, ""); w.Code != 404 {
		t.Errorf("grace's ticket under ada's key: %d", w.Code)
	}
	for who, dir := range map[string]string{"ada": ada, "grace": grace} {
		for i := range 4 {
			ref := "refs/jaira/epics/" + fmt.Sprintf("epic-%s-%d", who, i)
			if author := strings.TrimSpace(gitOut(t, dir, "log", "-1", "--format=%an", ref)); author != who {
				t.Errorf("%s's epic %d is authored by %q", who, i, author)
			}
		}
	}
	if g.dir != filepath.Join(base, "nowhere") || refs != nil || peopleCache != nil || openedStore != nil {
		t.Errorf("the web path wrote a CLI global: g.dir=%q refs=%v peopleCache=%v openedStore=%v", g.dir, refs, peopleCache, openedStore)
	}
}

func TestWebBoardShapeAndNamedBoards(t *testing.T) {
	ada, _ := twoBoards(t)
	a := createTicket(t, ada, "Login form", "--tag", "web")
	createTicket(t, ada, "Second")
	hub := webHubFor(ada)
	t.Cleanup(hub.Close)
	hub.Reconcile()
	h := hub.Handler()
	key := web.ProjectKey(project.Canonical(ada))

	var b web.Board
	webGet(t, h, "/api/repos/"+key+"/board", &b)
	if b.Board != "default" || len(b.Lanes) == 0 || b.Lanes[0].Kind == "" || b.Boards[0] != "default" || b.Me != "ada" {
		t.Fatalf("board = %+v", b)
	}
	n := 0
	for _, ts := range b.Tickets {
		n += len(ts)
	}
	if n != 2 {
		t.Fatalf("board holds %d tickets, want 2", n)
	}
	for lane, ts := range b.Tickets {
		for i := 1; i < len(ts); i++ {
			// As times: as text 47.001Z sorts before 47Z.
			newer, _ := time.Parse(time.RFC3339, ts[i-1]["updated_at"].(string))
			older, _ := time.Parse(time.RFC3339, ts[i]["updated_at"].(string))
			if newer.Before(older) {
				t.Errorf("lane %s is not newest first", lane)
			}
		}
	}
	// the card is the serializer 'jaira list --json' prints, so the same keys
	want := jsonOf(t, ada, "show", a)
	var d map[string]any
	webGet(t, h, "/api/repos/"+key+"/tickets/"+a, &d)
	for k := range want {
		if _, ok := d[k]; !ok {
			t.Errorf("ticket detail lacks %q that 'jaira show --json' has", k)
		}
	}
	if w := webDo(t, h, "GET", "/api/repos/"+key+"/board?board=nope", ""); w.Code != 404 {
		t.Errorf("unknown board: %d %s", w.Code, w.Body)
	}
	if w := webDo(t, h, "GET", "/api/repos/"+key+"/board?board=Bad%20Name", ""); w.Code != 400 {
		t.Errorf("invalid board name: %d %s", w.Code, w.Body)
	}
}

// Every board card and the opened ticket say which epics count it, so the
// page can filter and label by epic: a member, and a follow-up that is counted
// through its member, both name the epic; a ticket in none carries an empty
// list, never a missing field.
func TestWebBoardAndDetailNameTheEpicsOfATicket(t *testing.T) {
	ada, _ := twoBoards(t)
	a := createTicket(t, ada, "Login form")
	f := createTicket(t, ada, "Fix the form", "--follows", a)
	c := createTicket(t, ada, "Unrelated")
	if out, err := runCLI(t, ada, "epic", "create", "magic-login", "--title", "Magic login"); err != nil {
		t.Fatalf("epic create: %v\n%s", err, out)
	}
	if out, err := runCLI(t, ada, "epic", "add", "magic-login", a); err != nil {
		t.Fatalf("epic add: %v\n%s", err, out)
	}
	hub := webHubFor(ada)
	t.Cleanup(hub.Close)
	hub.Reconcile()
	h := hub.Handler()
	key := web.ProjectKey(project.Canonical(ada))

	var b web.Board
	webGet(t, h, "/api/repos/"+key+"/board", &b)
	got := map[string]any{}
	for _, ts := range b.Tickets {
		for _, tk := range ts {
			got[tk["id"].(string)] = tk["epics"]
		}
	}
	for id, want := range map[string]string{a: "[magic-login]", f: "[magic-login]", c: "[]"} {
		if fmt.Sprint(got[id]) != want {
			t.Errorf("board card %s epics = %v; want %s", id, got[id], want)
		}
	}
	var d map[string]any
	webGet(t, h, "/api/repos/"+key+"/tickets/"+a, &d)
	if fmt.Sprint(d["epics"]) != "[magic-login]" {
		t.Errorf("detail epics = %v", d["epics"])
	}
	webGet(t, h, "/api/repos/"+key+"/tickets/"+c, &d)
	if fmt.Sprint(d["epics"]) != "[]" {
		t.Errorf("detail of a ticket in no epic: epics = %v; want an empty list", d["epics"])
	}
}

// A repository that cannot be opened is listed with its error and the others
// keep serving; one whose board breaks later shows it on the next rescan.
func TestWebHubListsAnUnopenableRepoAndServesTheOthers(t *testing.T) {
	ada, _ := twoBoards(t)
	gone := filepath.Join(t.TempDir(), "deleted")
	hub := webHubFor(ada, gone)
	hub.Start = ada
	t.Cleanup(hub.Close)
	hub.Reconcile()
	h := hub.Handler()
	var repos []web.RepoInfo
	webGet(t, h, "/api/repos", &repos)
	if len(repos) != 2 || repos[0].Error != "" || repos[1].Error == "" {
		t.Fatalf("repos = %+v", repos)
	}
	if w := webDo(t, h, "GET", "/api/repos/"+repos[0].Key+"/board", ""); w.Code != 200 {
		t.Errorf("the healthy repo: %d", w.Code)
	}
	if w := webDo(t, h, "GET", "/api/repos/"+repos[1].Key+"/board", ""); w.Code != http.StatusServiceUnavailable {
		t.Errorf("the broken repo: %d", w.Code)
	}
	// its tickets directory goes away under the running server
	if err := os.RemoveAll(filepath.Join(ada, ".jaira", "tickets")); err != nil {
		t.Fatal(err)
	}
	hub.Reconcile()
	webGet(t, h, "/api/repos", &repos)
	if repos[0].Error == "" {
		t.Errorf("a repo with no tickets directory shows no error: %+v", repos[0])
	}
}

// A second 'jaira web' on a live jaira server only opens the browser at it;
// on anything else it fails, names the port and --port, and opens nothing.
func TestSecondWebOpensTheRunningBoardOrRefusesAForeignPort(t *testing.T) {
	var opened []string
	old := openBrowser
	openBrowser = func(u string) error { opened = append(opened, u); return nil }
	defer func() { openBrowser = old }()

	run := func(handler http.Handler) (string, error) {
		srv := httptest.NewServer(handler)
		defer srv.Close()
		port := srv.Listener.Addr().(*net.TCPAddr).Port
		_, listenErr := web.Listen(port)
		if listenErr == nil {
			t.Fatal("the port should be taken")
		}
		cmd := newWebCmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		err := reuseOrFail(cmd, port, false, "", "?repo=x-123456", listenErr)
		return out.String() + fmt.Sprint(err), err
	}

	hub := &web.Hub{Roots: func() []string { return nil }, Version: "1"}
	t.Cleanup(hub.Close)
	out, err := run(hub.Handler())
	if err != nil || len(opened) != 1 || !strings.HasSuffix(opened[0], "/?repo=x-123456") || !strings.Contains(out, "already running") {
		t.Fatalf("on a jaira server: err %v, opened %v, out %q", err, opened, out)
	}
	for name, h := range map[string]http.Handler{
		"a plain web server":           http.NotFoundHandler(),
		"a server that says hello too": http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"app":"other"}`)) }),
		"a server with json elsewhere": http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]string{"x": "y"})
		}),
	} {
		opened = nil
		out, err := run(h)
		if err == nil || len(opened) != 0 || !strings.Contains(out, "not jaira web") || !strings.Contains(out, "--port") {
			t.Errorf("%s: err %v, opened %v, out %q; want a refusal naming --port and no browser", name, err, opened, out)
		}
	}

	// a listener that never answers HTTP is no jaira server either
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	port := l.Addr().(*net.TCPAddr).Port
	_, listenErr := web.Listen(port)
	opened = nil
	if err := reuseOrFail(newWebCmd(), port, false, "", "", listenErr); err == nil || len(opened) != 0 {
		t.Errorf("a raw listener: err %v, opened %v", err, opened)
	}
	// a listen failure that is not 'in use' is reported as it is
	if err := reuseOrFail(newWebCmd(), 4747, false, "", "", fmt.Errorf("permission denied")); err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("other listen error: %v", err)
	}
}

// A ticket file changed by the CLI in another terminal reaches an open event
// stream within a second: the watcher, not the 2 s rescan, which is what the
// default interval would make it.
func TestWebEventsCarryACLIWriteWithinASecond(t *testing.T) {
	ada, _ := twoBoards(t)
	a := createTicket(t, ada, "Login form")
	if out, err := runAndSend(t, ada, "pull", a); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	hub := webHubFor(ada)
	hub.Rescan = time.Hour
	t.Cleanup(hub.Close)
	hub.Reconcile()
	srv := httptest.NewServer(hub.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	lines := make(chan string, 16)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	wait := func(prefix string, d time.Duration) string {
		t.Helper()
		deadline := time.After(d)
		for {
			select {
			case l, ok := <-lines:
				if !ok {
					t.Fatalf("stream closed waiting for %q", prefix)
				}
				if strings.HasPrefix(l, prefix) {
					return l
				}
			case <-deadline:
				t.Fatalf("no %q within %v", prefix, d)
			}
		}
	}
	wait(": connected", 2*time.Second)
	if out, err := runCLI(t, ada, "note", a, "written from another terminal"); err != nil {
		t.Fatalf("note: %v\n%s", err, out)
	}
	got := strings.ReplaceAll(wait("data: ", time.Second), `\\`, "/") // JSON doubles the one Windows has
	if !strings.Contains(got, web.ProjectKey(project.Canonical(ada))) || !strings.Contains(got, "refs/jaira") {
		t.Errorf("event %s does not name the repo and its ticket refs", got)
	}
}

// The board answer reads the tag registry, the milestones and the lane files
// besides the tickets, so each of them has to move the fingerprint and sit in
// a watched directory - or an open page keeps showing the old board.
func TestWebScanSeesEveryInputTheBoardReads(t *testing.T) {
	dir, _ := twoBoards(t)
	id := createTicket(t, dir, "Login form")
	src := webSrc(t, dir)
	fp := func() string {
		t.Helper()
		sc, err := src.Scan()
		if err != nil {
			t.Fatal(err)
		}
		return sc.Fingerprint
	}
	watched := map[string]bool{}
	for _, d := range src.WatchDirs() {
		watched[d] = true
	}
	steps := []struct {
		name   string
		change func()
	}{
		{"milestone create", func() { cliOK(t, dir, "milestone", "create", "q1") }},
		{"milestone add", func() { cliOK(t, dir, "milestone", "add", "q1", id) }},
		{"tag registry", func() {
			reg, err := tag.Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			reg.Assign("brand-new-tag")
			if err := reg.Save(dir); err != nil {
				t.Fatal(err)
			}
		}},
		{"lane file", func() {
			p := filepath.Join(dir, ".jaira", "lanes", "todo.md")
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, append(b, "\nmore\n"...), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"lane order", func() {
			set, err := lane.Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			ids := set.IDs()
			ids[0], ids[1] = ids[1], ids[0]
			if err := lane.SaveOrder(dir, ids); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, st := range steps {
		before := fp()
		st.change()
		if fp() == before {
			t.Errorf("%s: the fingerprint did not move", st.name)
		}
	}
	for _, input := range src.boardInputs() {
		if !watched[filepath.Dir(input)] {
			t.Errorf("%s is read by the board but its directory is not watched", input)
		}
	}
}

// The outbox also queues epics and milestones; unsent lists tickets only.
func TestWebBoardUnsentListsTicketsOnly(t *testing.T) {
	dir, _ := twoBoards(t)
	id := createTicket(t, dir, "Login form")
	src := webSrc(t, dir)
	if src.y.Usable() != nil {
		t.Skip("no ref sync here")
	}
	box := src.y.Box
	for _, q := range []error{
		box.Queue(id, outbox.OpWrite, []byte("x"), "", "t"),
		box.QueueMilestone("q1", "q1-ID.md", outbox.OpWrite, []byte("x"), "", "t"),
		box.QueueEpic("auth", []byte("x"), "", "t"),
	} {
		if q != nil {
			t.Fatal(q)
		}
	}
	b, err := src.Board("", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Unsent) != 1 || b.Unsent[0] != id {
		t.Fatalf("unsent = %v, want only [%s]", b.Unsent, id)
	}
}

func cliOK(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := runCLI(t, dir, args...); err != nil {
		t.Fatalf("jaira %v: %v\n%s", args, err, out)
	}
}

// A second 'jaira web' started in a board the project list cannot carry - one
// in the temporary directory, one in a linked worktree - while a first one
// runs asks it to serve that exact root, and the running one then lists it and
// serves its board. A running one from before the endpoint existed answers 404
// and the browser is opened all the same.
func TestSecondWebAddsItsOwnRootToTheRunningHub(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	t.Setenv("JAIRA_USER", "")
	base := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(base, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(base, "no-lanes"))
	tmpBoard := soloBoard(t, base, "tmp")
	title := "ticket of tmp"
	createTicket(t, tmpBoard, title)
	main := soloBoard(t, base, "main")
	gitRun(t, main, "commit", "--allow-empty", "-m", "first")
	wt := filepath.Join(base, "linked")
	gitRun(t, main, "worktree", "add", "-b", "linked", wt)
	cliOK(t, wt, "init")
	createTicket(t, wt, "ticket of linked")
	if got := project.Board(wt); got == project.Canonical(wt) {
		t.Fatalf("setup: %s is not mapped to its main checkout (%s)", wt, got)
	}

	var opened []string
	old := openBrowser
	openBrowser = func(u string) error { opened = append(opened, u); return nil }
	defer func() { openBrowser = old }()
	second := func(srv *httptest.Server, root string) (string, error) {
		port := srv.Listener.Addr().(*net.TCPAddr).Port
		_, listenErr := web.Listen(port)
		cmd := newWebCmd()
		var out strings.Builder
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		err := reuseOrFail(cmd, port, false, root, "?repo=x", listenErr)
		return out.String(), err
	}

	hub := &web.Hub{Roots: func() []string { return nil }, Open: openWebRepo, Version: "1", Rescan: time.Hour}
	t.Cleanup(hub.Close)
	srv := httptest.NewServer(hub.Handler())
	defer srv.Close()
	for _, c := range []struct{ name, root, title string }{{"temp-dir board", tmpBoard, title}, {"linked worktree", wt, "ticket of linked"}} {
		opened = nil
		out, err := second(srv, c.root)
		if err != nil || len(opened) != 1 || strings.Contains(out, "restart") {
			t.Fatalf("%s: err %v, opened %v, out %q", c.name, err, opened, out)
		}
		key := web.ProjectKey(project.Canonical(c.root))
		var repos []web.RepoInfo
		hubGet(t, hub.Handler(), "/api/repos", &repos)
		found := false
		for _, r := range repos {
			found = found || (r.Key == key && r.Root == project.Canonical(c.root) && r.Error == "" && r.Open == 1)
		}
		if !found {
			t.Fatalf("%s: /api/repos = %+v, want %s", c.name, repos, key)
		}
		var b web.Board
		hubGet(t, hub.Handler(), "/api/repos/"+key+"/board", &b)
		got := ""
		for _, ts := range b.Tickets {
			for _, tk := range ts {
				got, _ = tk["title"].(string)
			}
		}
		if got != c.title {
			t.Errorf("%s: board shows %q, want %q", c.name, got, c.title)
		}
	}

	// the hub before this endpoint: hello answers, everything else is 404
	oldHub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/hello" {
			_, _ = w.Write([]byte(`{"app":"jaira-web"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer oldHub.Close()
	opened = nil
	out, err := second(oldHub, tmpBoard)
	if err != nil || len(opened) != 1 || !strings.Contains(out, "restart") || !strings.Contains(out, tmpBoard) {
		t.Errorf("old hub: err %v, opened %v, out %q; want a restart hint, exit 0, browser open", err, opened, out)
	}

	// a hub that refuses the root is a warning, not a failure
	opened = nil
	out, err = second(srv, filepath.Join(base, "not-a-board"))
	if err != nil || len(opened) != 1 || !strings.Contains(out, "did not take") {
		t.Errorf("refused root: err %v, opened %v, out %q", err, opened, out)
	}
}

// A remote added to a repository the hub already serves - git remote add, as
// the CLI sees it at once - is picked up by the next rescan, with no restart:
// epic writes from the page work, the fetch loop runs; and when the remote is
// taken away again the writes refuse and the loop stops.
func TestWebHubPicksUpARemoteAddedAndRemovedWhileRunning(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	t.Setenv("JAIRA_USER", "")
	base := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(base, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(base, "no-lanes"))
	dir := filepath.Join(base, "solo")
	gitRun(t, base, "init", "--quiet", dir)
	gitRun(t, dir, "config", "user.name", "solo")
	gitRun(t, dir, "config", "user.email", "solo@example.test")
	cliOK(t, dir, "init")

	hub := webHubFor(dir)
	hub.FetchEvery = 30 * time.Millisecond
	t.Cleanup(hub.Close)
	hub.Reconcile()
	h := hub.Handler()
	key := web.ProjectKey(project.Canonical(dir))
	create := func(name string) *httptest.ResponseRecorder {
		return webDo(t, h, "POST", "/api/repos/"+key+"/epics", `{"name":"`+name+`"}`)
	}
	lastFetch := func() time.Time {
		var s web.Sync
		webGet(t, h, "/api/repos/"+key+"/sync", &s)
		return s.LastFetch
	}

	if w := create("before"); w.Code != 400 || !strings.Contains(w.Body.String(), "epics live on git refs") || !strings.Contains(w.Body.String(), "git remote add") || !strings.Contains(w.Body.String(), "jaira share") {
		t.Fatalf("no remote yet: %d %s", w.Code, w.Body)
	}
	if !lastFetch().IsZero() {
		t.Fatal("a repository with no remote fetches")
	}

	bare := filepath.Join(base, "solo.git")
	gitRun(t, base, "init", "--bare", "--quiet", bare)
	gitRun(t, dir, "remote", "add", "origin", bare)
	hub.Reconcile()
	if w := create("after"); w.Code != 200 {
		t.Fatalf("after git remote add and one rescan: %d %s", w.Code, w.Body)
	}
	deadline := time.Now().Add(5 * time.Second)
	for lastFetch().IsZero() {
		if time.Now().After(deadline) {
			t.Fatal("the fetch loop did not start for the new remote")
		}
		time.Sleep(20 * time.Millisecond)
	}

	gitRun(t, dir, "remote", "remove", "origin")
	hub.Reconcile()
	if w := create("again"); w.Code != 400 || !strings.Contains(w.Body.String(), "epics live on git refs") {
		t.Fatalf("after git remote remove and one rescan: %d %s", w.Code, w.Body)
	}
	if !lastFetch().IsZero() {
		t.Error("the fetch loop of the removed remote runs on in the new handle")
	}
}
