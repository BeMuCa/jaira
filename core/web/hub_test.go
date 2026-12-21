package web

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/release"
)

// fakeBoard is a repository's board data for the hub tests.
type fakeBoard struct {
	mu   sync.Mutex
	name string
	fp   string
	open int
	err  error
	dirs []string
	// reopen is what Scan asks of the hub.
	reopen bool
}

func (f *fakeBoard) Board(board, _ string) (*Board, error) {
	if board == "nope" {
		return nil, fmt.Errorf("no such board: %w", ErrNotFound)
	}
	return &Board{Board: "default", Lanes: []Lane{{ID: "todo", Name: "todo", Kind: LaneWork}},
		Tickets: map[string][]map[string]any{"todo": {{"id": f.name + "-1", "title": "of " + f.name}}}}, nil
}
func (f *fakeBoard) Detail(id string) (map[string]any, error) {
	if id != f.name+"-1" {
		return nil, fmt.Errorf("ticket %s: %w", id, ErrNotFound)
	}
	return map[string]any{"id": id, "repo": f.name}, nil
}
func (f *fakeBoard) Scan() (Scanned, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return Scanned{Open: f.open, Fingerprint: f.fp, Reopen: f.reopen}, f.err
}
func (f *fakeBoard) set(fp string, open int, err error) {
	f.mu.Lock()
	f.fp, f.open, f.err = fp, open, err
	f.mu.Unlock()
}
func (f *fakeBoard) WatchDirs() []string { return f.dirs }

type fixture struct {
	t      *testing.T
	mu     sync.Mutex
	roots  []string
	boards map[string]*fakeBoard
	failed map[string]error
	opens  map[string]int
	rootOf map[string]string // the board root Open resolves a path to; absent means itself
	hub    *Hub
}

func newFixture(t *testing.T, names ...string) *fixture {
	f := &fixture{t: t, boards: map[string]*fakeBoard{}, failed: map[string]error{}, opens: map[string]int{}, rootOf: map[string]string{}}
	base := t.TempDir()
	for _, n := range names {
		f.add(filepath.Join(base, n))
	}
	f.hub = &Hub{
		Roots: func() []string { f.mu.Lock(); defer f.mu.Unlock(); return append([]string(nil), f.roots...) },
		Open: func(root string) (*Handle, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.opens[root]++
			if err := f.failed[root]; err != nil {
				return nil, err
			}
			name := filepath.Base(root)
			b := &fakeBoard{name: name, fp: "a", open: 1, dirs: []string{root}}
			f.boards[root] = b
			src := &fakeSource{epics: []Epic{{Name: "epic-of-" + name}}}
			return &Handle{Server: &Server{Source: src}, Board: b, Root: f.rootOf[root], StateDir: filepath.Join(root, "state")}, nil
		},
		Rescan: time.Hour, // tests call Reconcile themselves
	}
	t.Cleanup(f.hub.Close)
	return f
}

func (f *fixture) add(root string) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		f.t.Fatal(err)
	}
	f.mu.Lock()
	f.roots = append(f.roots, root)
	f.mu.Unlock()
}

func (f *fixture) remove(root string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, r := range f.roots {
		if r == root {
			f.roots = append(f.roots[:i], f.roots[i+1:]...)
			return
		}
	}
}

func (f *fixture) root(name string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.roots {
		if filepath.Base(r) == name {
			return r
		}
	}
	return ""
}

func (f *fixture) get(path string, v any) int {
	f.t.Helper()
	w := do(f.t, f.hub.Handler(), "GET", path, "")
	if v != nil && w.Code == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
			f.t.Fatalf("%s: %v\n%s", path, err, w.Body)
		}
	}
	return w.Code
}

func (f *fixture) repos() []RepoInfo {
	f.t.Helper()
	var out []RepoInfo
	if code := f.get("/api/repos", &out); code != 200 {
		f.t.Fatalf("/api/repos: %d", code)
	}
	return out
}

func TestHubServesEachRepoUnderItsKey(t *testing.T) {
	f := newFixture(t, "alpha", "beta")
	f.hub.Start = f.root("beta")
	f.hub.Reconcile()

	repos := f.repos()
	if len(repos) != 2 || repos[0].Name != "alpha" || repos[1].Name != "beta" || repos[0].Open != 1 {
		t.Fatalf("repos = %+v", repos)
	}
	if repos[0].Start || !repos[1].Start {
		t.Fatalf("start flags = %v %v, want only beta", repos[0].Start, repos[1].Start)
	}
	if repos[0].Key == repos[1].Key || repos[0].Key != RepoKey(repos[0].Root) {
		t.Fatalf("keys = %q %q", repos[0].Key, repos[1].Key)
	}
	for _, r := range repos {
		var b Board
		if code := f.get("/api/repos/"+r.Key+"/board", &b); code != 200 {
			t.Fatalf("board of %s: %d", r.Name, code)
		}
		if got := b.Tickets["todo"][0]["title"]; got != "of "+r.Name {
			t.Errorf("board of %s carries %v", r.Name, got)
		}
		var d map[string]any
		if code := f.get("/api/repos/"+r.Key+"/tickets/"+r.Name+"-1", &d); code != 200 || d["repo"] != r.Name {
			t.Errorf("ticket of %s: %d %v", r.Name, code, d)
		}
		var epics []Epic
		if code := f.get("/api/repos/"+r.Key+"/epics", &epics); code != 200 || epics[0].Name != "epic-of-"+r.Name {
			t.Errorf("epics of %s: %d %v", r.Name, code, epics)
		}
	}
	// the legacy endpoints answer for the repo jaira web was started in
	var epics []Epic
	if code := f.get("/api/epics", &epics); code != 200 || epics[0].Name != "epic-of-beta" {
		t.Errorf("legacy epics: %d %v", code, epics)
	}
	if code := f.get("/api/repos/"+repos[0].Key+"/board?board=nope", nil); code != 404 {
		t.Errorf("unknown board: %d, want 404", code)
	}
	if code := f.get("/api/repos/"+repos[0].Key+"/tickets/zzz", nil); code != 404 {
		t.Errorf("unknown ticket: %d, want 404", code)
	}
	if code := f.get("/api/repos/no-such-000000/board", nil); code != 404 {
		t.Errorf("unknown repo: %d, want 404", code)
	}
}

func TestHubReposSaysAHiddenStartRepo(t *testing.T) {
	f := newFixture(t, "alpha", "beta")
	f.hub.Start = f.root("beta")
	f.remove(f.hub.Start)
	f.hub.Reconcile()
	got := f.repos()
	if len(got) != 2 || got[0].Start || got[0].Hidden || !got[1].Start || !got[1].Hidden || got[1].Name != "beta" {
		t.Fatalf("repos = %+v, want alpha plus beta as the hidden start", got)
	}
}

func TestHubWithoutAStartRepoAnswersNoBoardHere(t *testing.T) {
	f := newFixture(t, "alpha")
	f.hub.Reconcile()
	w := do(t, f.hub.Handler(), "GET", "/api/epics", "")
	if w.Code != 404 || !strings.Contains(w.Body.String(), "no board here") {
		t.Fatalf("legacy without a start repo: %d %s", w.Code, w.Body)
	}
	if got := f.repos(); len(got) != 1 {
		t.Fatalf("repos = %+v; the others still serve", got)
	}
}

func TestHubLegacyWriteGoesToTheStartRepoOnly(t *testing.T) {
	f := newFixture(t, "alpha", "beta")
	f.hub.Start = f.root("alpha")
	f.hub.Reconcile()
	h := f.hub.Handler()
	other := f.repos()[1].Key
	if w := do(t, h, "POST", "/api/epics/login/tickets", `{"id":"B"}`); w.Code != 200 {
		t.Fatalf("legacy write: %d %s", w.Code, w.Body)
	}
	if w := do(t, h, "POST", "/api/repos/"+other+"/epics/login/tickets", `{"id":"C"}`); w.Code != 200 {
		t.Fatalf("write under a repo: %d %s", w.Code, w.Body)
	}
	srcOf := func(name string) *fakeSource {
		for _, e := range f.hub.repos {
			if e.name == name {
				return e.handle.Server.Source.(*fakeSource)
			}
		}
		return nil
	}
	if got := srcOf("alpha").assigned; len(got) != 1 || got[0] != ">login/B" {
		t.Errorf("alpha got %v", got)
	}
	if got := srcOf("beta").assigned; len(got) != 1 || got[0] != ">login/C" {
		t.Errorf("beta got %v", got)
	}
	// the guard covers the mounted routes too
	if w := do(t, h, "POST", "/api/repos/"+other+"/epics/login/tickets", `{"id":"C"}`, "Origin", "https://evil.example"); w.Code != 403 {
		t.Errorf("cross-origin write under a repo: %d", w.Code)
	}
	if w := do(t, h, "POST", "/api/repos/"+other+"/epics/login/tickets", `{"id":"C"}`, "Content-Type", "text/plain"); w.Code != 415 {
		t.Errorf("text/plain write under a repo: %d", w.Code)
	}
}

func TestHubListsABrokenRepoWithItsErrorAndServesTheRest(t *testing.T) {
	f := newFixture(t, "alpha", "broken", "gamma")
	f.failed[f.root("broken")] = errors.New("lanes: broken lane file")
	f.hub.Reconcile()
	repos := f.repos()
	if len(repos) != 3 || repos[1].Error != "lanes: broken lane file" || repos[0].Error != "" || repos[2].Error != "" {
		t.Fatalf("repos = %+v", repos)
	}
	if code := f.get("/api/repos/"+repos[1].Key+"/board", nil); code != http.StatusServiceUnavailable {
		t.Errorf("board of the broken repo: %d, want 503", code)
	}
	for _, i := range []int{0, 2} {
		if code := f.get("/api/repos/"+repos[i].Key+"/board", nil); code != 200 {
			t.Errorf("board of %s: %d", repos[i].Name, code)
		}
	}
	// it comes back as soon as it can be opened
	broken := f.root("broken")
	f.mu.Lock()
	delete(f.failed, broken)
	f.mu.Unlock()
	f.hub.Reconcile()
	if got := f.repos()[1]; got.Error != "" {
		t.Errorf("after the fix the repo still says %q", got.Error)
	}
	// and one that breaks while open shows it on the next rescan
	f.boards[f.root("gamma")].set("a", 0, errors.New("the board is not readable"))
	f.hub.Reconcile()
	if got := f.repos()[2]; got.Error == "" {
		t.Errorf("a repo whose scan fails shows no error: %+v", got)
	}
}

func TestHubFollowsTheProjectList(t *testing.T) {
	f := newFixture(t, "alpha")
	f.hub.Reconcile()
	if len(f.repos()) != 1 {
		t.Fatal("want one repo")
	}
	f.add(filepath.Join(filepath.Dir(f.root("alpha")), "delta"))
	f.hub.Reconcile()
	repos := f.repos()
	if len(repos) != 2 || repos[1].Name != "delta" {
		t.Fatalf("after adding: %+v", repos)
	}
	key := repos[1].Key
	f.remove(f.root("delta"))
	f.hub.Reconcile()
	if len(f.repos()) != 1 || f.get("/api/repos/"+key+"/board", nil) != 404 {
		t.Fatalf("after removing: %+v", f.repos())
	}
	if f.hub.repos[key] != nil {
		t.Error("the dropped repo is still held")
	}
}

func TestHubDroppedRepoClosesItsWatcherAndFetchLoop(t *testing.T) {
	f := newFixture(t, "alpha", "beta")
	fetches := make(chan string, 8)
	f.hub.FetchEvery = time.Hour
	open := f.hub.Open
	f.hub.Open = func(root string) (*Handle, error) {
		h, err := open(root)
		if err == nil {
			h.Server.Fetch = func() error { fetches <- filepath.Base(root); return nil }
		}
		return h, err
	}
	f.hub.Reconcile()
	for range 2 {
		select {
		case <-fetches:
		case <-time.After(3 * time.Second):
			t.Fatal("a repo did not fetch at start")
		}
	}
	var e *repoEntry
	for _, r := range f.hub.repos {
		if r.name == "beta" {
			e = r
		}
	}
	f.remove(f.root("beta"))
	f.hub.Reconcile()
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.stopFetch != nil || e.stopWatch != nil || e.closeFsn != nil {
		t.Errorf("a dropped repo keeps its loops: %v %v", e.stopFetch != nil, e.stopWatch != nil)
	}
}

// readEvents collects the "event:" names and data of an SSE body into a channel.
func readEvents(t *testing.T, body io.Reader) <-chan string {
	ch := make(chan string, 64)
	go func() {
		sc := bufio.NewScanner(body)
		var name string
		for sc.Scan() {
			switch line := sc.Text(); {
			case strings.HasPrefix(line, "event: "):
				name = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				ch <- name + " " + strings.TrimPrefix(line, "data: ")
			case strings.HasPrefix(line, ": "):
				ch <- line
			}
		}
		close(ch)
	}()
	return ch
}

func expect(t *testing.T, ch <-chan string, within time.Duration, want func(string) bool, what string) string {
	t.Helper()
	deadline := time.After(within)
	for {
		select {
		case s, ok := <-ch:
			if !ok {
				t.Fatalf("stream ended while waiting for %s", what)
			}
			if want(s) {
				return s
			}
		case <-deadline:
			t.Fatalf("no %s within %v", what, within)
		}
	}
}

func TestEventsRescanFindsAChangeTheWatcherMissed(t *testing.T) {
	f := newFixture(t, "alpha")
	f.hub.NoWatch = true
	f.hub.Reconcile()
	srv := httptest.NewServer(f.hub.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type %q", ct)
	}
	ev := readEvents(t, resp.Body)
	expect(t, ev, 2*time.Second, func(s string) bool { return strings.HasPrefix(s, ": connected") }, "the connected comment")

	f.boards[f.root("alpha")].set("b", 2, nil) // a ref move: no file, no inotify event
	f.hub.Reconcile()
	got := expect(t, ev, 2*time.Second, func(s string) bool { return strings.HasPrefix(s, "change ") }, "a change event")
	if !strings.Contains(got, `"repo":"`+RepoKey(f.root("alpha"))+`"`) {
		t.Errorf("event %s does not name the repo", got)
	}
	if f.repos()[0].Open != 2 {
		t.Errorf("the rescan did not update the open count: %+v", f.repos())
	}
	f.hub.Reconcile() // nothing moved: nothing is sent
	select {
	case s := <-ev:
		t.Errorf("unchanged repo produced %q", s)
	case <-time.After(150 * time.Millisecond):
	}
	// a repo that appears is announced as a changed list
	f.add(filepath.Join(filepath.Dir(f.root("alpha")), "new"))
	f.hub.Reconcile()
	expect(t, ev, 2*time.Second, func(s string) bool { return strings.HasPrefix(s, "repos ") }, "a repos event")
}

func TestEventsCarryAFileChangeWithinASecond(t *testing.T) {
	f := newFixture(t, "alpha")
	f.hub.Reconcile()
	srv := httptest.NewServer(f.hub.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	ev := readEvents(t, resp.Body)
	expect(t, ev, 2*time.Second, func(s string) bool { return strings.HasPrefix(s, ": connected") }, "the connected comment")
	file := filepath.Join(f.root("alpha"), "A.md")
	start := time.Now()
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := expect(t, ev, time.Second, func(s string) bool { return strings.HasPrefix(s, "change ") }, "the watcher's change event")
	if !strings.Contains(got, filepath.Base(file)) {
		t.Errorf("event %s does not name %s", got, file)
	}
	t.Logf("event after %v", time.Since(start))
}

func TestEventsKeepaliveAndDisconnect(t *testing.T) {
	old := keepalive
	keepalive = 50 * time.Millisecond
	defer func() { keepalive = old }()
	f := newFixture(t)
	f.hub.NoWatch = true
	f.hub.Reconcile()
	srv := httptest.NewServer(f.hub.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	ev := readEvents(t, resp.Body)
	expect(t, ev, 2*time.Second, func(s string) bool { return s == ": keepalive" }, "a keepalive comment")
	if n := f.hub.broker.clientCount(); n != 1 {
		t.Fatalf("clients = %d, want 1", n)
	}
	resp.Body.Close()
	deadline := time.Now().Add(3 * time.Second)
	for f.hub.broker.clientCount() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("the stream's goroutine outlived its client")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A client that stopped reading must not slow the publisher: its events pile
// into one pending set per repo instead of a queue.
func TestSlowClientNeverBlocksAndEventsCoalesce(t *testing.T) {
	var b broker
	slow := b.subscribe()
	fast := b.subscribe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 20000 {
			b.publish(Event{Kind: "change", Repo: "r", Paths: []string{fmt.Sprintf("p%d", i%50)}})
			select {
			case <-fast.wake:
				fast.take()
			default:
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("publishing blocked on a client that does not read")
	}
	evs := slow.take()
	if len(evs) != 1 || len(evs[0].Paths) != 50 {
		t.Fatalf("slow client holds %d events with %d paths; want one event of the 50 distinct paths", len(evs), len(evs[0].Paths))
	}
}

func TestHelloIdentifiesAJairaServer(t *testing.T) {
	f := newFixture(t)
	f.hub.Version = "9.9.9"
	w := do(t, f.hub.Handler(), "GET", "/api/hello", "")
	if w.Code != 200 || !IsHello(w.Body.Bytes()) || !strings.Contains(w.Body.String(), "9.9.9") {
		t.Fatalf("hello: %d %s", w.Code, w.Body)
	}
	if IsHello([]byte(`{"app":"something-else"}`)) || IsHello([]byte(`<html>`)) {
		t.Error("a foreign answer counts as jaira web")
	}
}

// One repository whose Open panics is listed with the error; the rescan and
// the other repositories go on.
func TestHubSurvivesAPanickingOpen(t *testing.T) {
	f := newFixture(t, "alpha", "boom")
	open := f.hub.Open
	f.hub.Open = func(root string) (*Handle, error) {
		if filepath.Base(root) == "boom" {
			panic("bad lanes")
		}
		return open(root)
	}
	f.hub.Reconcile()
	repos := f.repos()
	if len(repos) != 2 || repos[0].Error != "" || !strings.Contains(repos[1].Error, "bad lanes") {
		t.Fatalf("repos = %+v", repos)
	}
}

// postRepo is a POST /api/repos as a loopback client sends it.
func postRepo(t *testing.T, h http.Handler, body string, hdr ...string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", "/api/repos", strings.NewReader(body))
	r.Host, r.RemoteAddr = "127.0.0.1:4747", "127.0.0.1:50000"
	r.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(hdr); i += 2 {
		if hdr[i] == "Host" {
			r.Host = hdr[i+1]
		}
		r.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func rootBody(root string) string { b, _ := json.Marshal(AddRoot{Root: root}); return string(b) }

func TestHubAddsARootTheProjectListDoesNotKnow(t *testing.T) {
	f := newFixture(t, "alpha")
	f.hub.Reconcile()
	srv := httptest.NewServer(f.hub.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	events := readEvents(t, resp.Body)
	expect(t, events, 3*time.Second, func(s string) bool { return strings.HasPrefix(s, ": ") }, "the stream's greeting")

	extra := filepath.Join(t.TempDir(), "extra")
	if err := os.MkdirAll(extra, 0o755); err != nil {
		t.Fatal(err)
	}
	post := func() RepoInfo {
		t.Helper()
		resp, err := http.Post(srv.URL+"/api/repos", "application/json", strings.NewReader(rootBody(extra)))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var info RepoInfo
		if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&info) != nil {
			t.Fatalf("POST /api/repos: %d", resp.StatusCode)
		}
		return info
	}
	info := post()
	expect(t, events, 3*time.Second, func(s string) bool { return strings.HasPrefix(s, "repos") }, "a repos event")
	if info.Name != "extra" || info.Root != extra || info.Error != "" {
		t.Errorf("answer %+v", info)
	}
	if repos := f.repos(); len(repos) != 2 || repos[1].Key != info.Key {
		t.Fatalf("listed %+v", repos)
	}
	if f.get("/api/repos/"+info.Key+"/board", nil) != 200 {
		t.Error("the added repo is not served")
	}
	// repeating it, or adding a root the list has, opens nothing and lists nothing twice
	post()
	post()
	body := rootBody(f.root("alpha"))
	if w := postRepo(t, f.hub.Handler(), body); w.Code != 200 {
		t.Errorf("a listed root: %d %s", w.Code, w.Body)
	}
	if len(f.repos()) != 2 || f.opens[extra] != 1 || f.opens[f.root("alpha")] != 1 {
		t.Errorf("repeats opened again or listed twice: %+v %v", f.repos(), f.opens)
	}
	if len(f.hub.added) != 1 {
		t.Errorf("added %v", f.hub.added)
	}
}

func TestHubAddRefusesWhatTheGuardOrTheBodyForbids(t *testing.T) {
	f := newFixture(t, "alpha")
	f.hub.Reconcile()
	h := f.hub.Handler()
	dir := t.TempDir()
	notBoard := filepath.Join(dir, "plain")
	if err := os.MkdirAll(notBoard, 0o755); err != nil {
		t.Fatal(err)
	}
	f.failed[notBoard] = errors.New("no jaira board here")
	for _, c := range []struct {
		name string
		body string
		hdr  []string
		want int
	}{
		{"text/plain", rootBody(dir), []string{"Content-Type", "text/plain"}, 415},
		{"form body", "root=" + dir, []string{"Content-Type", "application/x-www-form-urlencoded"}, 415},
		{"foreign origin", rootBody(dir), []string{"Origin", "https://evil.example"}, 403},
		{"foreign host", rootBody(dir), []string{"Host", "evil.example:4747"}, 403},
		{"relative path", rootBody("some/where"), nil, 400},
		{"empty root", `{"root":""}`, nil, 400},
		{"malformed body", `{"root":`, nil, 400},
		{"wrong type", `{"root":5}`, nil, 400},
		{"over 64 KiB", rootBody("/" + strings.Repeat("a", 70<<10)), nil, 413},
		{"missing directory", rootBody(filepath.Join(dir, "gone")), nil, 422},
		{"a file", rootBody(filepath.Join(dir, "file")), nil, 422},
		{"not a board", rootBody(notBoard), nil, 422},
	} {
		if c.name == "a file" {
			if err := os.WriteFile(filepath.Join(dir, "file"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if w := postRepo(t, h, c.body, c.hdr...); w.Code != c.want {
			t.Errorf("%s: %d %s, want %d", c.name, w.Code, w.Body, c.want)
		}
	}
	// a peer that is not on loopback, whatever Host it names
	r := httptest.NewRequest("POST", "/api/repos", strings.NewReader(rootBody(dir)))
	r.Host, r.RemoteAddr = "127.0.0.1:4747", "192.0.2.7:4000"
	r.Header.Set("Content-Type", "application/json")
	if w := httptest.NewRecorder(); func() int { h.ServeHTTP(w, r); return w.Code }() != 403 {
		t.Error("a non-loopback peer was served")
	}
	if len(f.repos()) != 1 || len(f.hub.added) != 0 {
		t.Errorf("a refused root stayed: %+v %v", f.repos(), f.hub.added)
	}
	f.hub.Reconcile()
	if len(f.repos()) != 1 {
		t.Errorf("a refused root is listed after a rescan: %+v", f.repos())
	}
}

func TestHubDropsAnAddedRootWhoseDirectoryIsGone(t *testing.T) {
	f := newFixture(t, "alpha")
	f.hub.Reconcile()
	extra := filepath.Join(t.TempDir(), "extra")
	if err := os.MkdirAll(extra, 0o755); err != nil {
		t.Fatal(err)
	}
	if w := postRepo(t, f.hub.Handler(), rootBody(extra)); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if err := os.RemoveAll(extra); err != nil {
		t.Fatal(err)
	}
	f.hub.Reconcile()
	if len(f.repos()) != 1 || len(f.hub.added) != 0 {
		t.Errorf("after the directory went: %+v %v", f.repos(), f.hub.added)
	}
}

// Adds beside the rescan loop and beside each other, under -race: every root
// ends up listed once, none lost to a reconcile that ran in between.
func TestHubConcurrentAddsBesideTheRescanKeepEveryRoot(t *testing.T) {
	f := newFixture(t, "alpha")
	f.hub.Reconcile()
	h := f.hub.Handler()
	base := t.TempDir()
	const n = 12
	var roots []string
	for i := range n {
		r := filepath.Join(base, fmt.Sprintf("r%02d", i))
		if err := os.MkdirAll(r, 0o755); err != nil {
			t.Fatal(err)
		}
		roots = append(roots, r)
	}
	stop := make(chan struct{})
	var loop sync.WaitGroup
	loop.Add(1)
	go func() {
		defer loop.Done()
		for {
			select {
			case <-stop:
				return
			default:
				f.hub.Reconcile()
			}
		}
	}()
	var wg sync.WaitGroup
	for i := range 3 * n { // every root three times, at once
		wg.Add(1)
		go func() {
			defer wg.Done()
			if w := postRepo(t, h, rootBody(roots[i%n])); w.Code != 200 {
				t.Errorf("add %d: %d %s", i, w.Code, w.Body)
			}
		}()
	}
	wg.Wait()
	close(stop)
	loop.Wait()
	f.hub.Reconcile()
	repos := f.repos()
	seen := map[string]int{}
	for _, r := range repos {
		seen[r.Root]++
	}
	if len(repos) != n+1 {
		t.Fatalf("%d repos listed, want %d: %+v", len(repos), n+1, repos)
	}
	for _, r := range roots {
		if seen[r] != 1 {
			t.Errorf("%s listed %d times", r, seen[r])
		}
	}
}

// A board that asks to be reopened gets a fresh handle - new loops, the old
// ones stopped - and one that cannot be reopened keeps serving on the old.
func TestHubReopensARepoWhoseScanAsksForIt(t *testing.T) {
	f := newFixture(t, "alpha")
	fetches := make(chan string, 16)
	f.hub.FetchEvery = 20 * time.Millisecond
	open := f.hub.Open
	f.hub.Open = func(root string) (*Handle, error) {
		h, err := open(root)
		if err == nil {
			n := f.opens[root]
			h.Server.Fetch = func() error { fetches <- fmt.Sprintf("%s#%d", filepath.Base(root), n); return nil }
		}
		return h, err
	}
	f.hub.Reconcile()
	root := f.root("alpha")
	var e *repoEntry
	for _, r := range f.hub.repos {
		e = r
	}
	e.mu.Lock()
	first, firstStop := e.handle, e.stopFetch
	e.mu.Unlock()

	f.boards[root].set("a", 1, nil)
	f.mu.Lock()
	f.boards[root].reopen = true
	f.mu.Unlock()
	// the swap must not show a repository without a handle
	var stop atomic.Bool
	done := make(chan struct{})
	go func() {
		defer close(done)
		for !stop.Load() {
			if c := f.get("/api/repos/"+e.key+"/board", nil); c != 200 {
				t.Errorf("board answered %d during the swap", c)
				return
			}
		}
	}()
	f.hub.Reconcile()
	stop.Store(true)
	<-done
	e.mu.Lock()
	second := e.handle
	e.mu.Unlock()
	if f.opens[root] != 2 || second == first {
		t.Fatalf("opens %d, handle replaced %v", f.opens[root], second != first)
	}
	select {
	case <-firstStop:
	default:
		t.Error("the old fetch loop still runs")
	}
	deadline := time.After(3 * time.Second)
	for got := ""; got != "alpha#2"; {
		select {
		case got = <-fetches:
		case <-deadline:
			t.Fatal("the new handle never fetched")
		}
	}

	// a reopen that fails keeps the old handle
	f.mu.Lock()
	f.boards[root].reopen = true
	f.failed[root] = errors.New("cannot open now")
	f.mu.Unlock()
	f.hub.Reconcile()
	e.mu.Lock()
	kept := e.handle == second && e.err == ""
	e.mu.Unlock()
	if !kept || f.get("/api/repos/"+e.key+"/board", nil) != 200 {
		t.Error("a failed reopen dropped the working handle")
	}
}

// A path inside a board opens that board, so adding it would list one board
// twice: it is refused, naming the root to add.
func TestHubAddRefusesAPathInsideAServedBoard(t *testing.T) {
	f := newFixture(t, "alpha")
	f.hub.Reconcile()
	inside := filepath.Join(f.root("alpha"), ".jaira")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	f.rootOf[inside] = f.root("alpha")
	w := postRepo(t, f.hub.Handler(), rootBody(inside))
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), f.root("alpha")) {
		t.Fatalf("POST %s: %d %s", inside, w.Code, w.Body)
	}
	if repos := f.repos(); len(repos) != 1 || len(f.hub.added) != 0 {
		t.Errorf("listed %+v, added %v", repos, f.hub.added)
	}
}

func TestReleaseNotesUnreadOnceThenSeen(t *testing.T) {
	old := release.Current
	release.Current = "0.5.1"
	t.Cleanup(func() { release.Current = old })
	f := newFixture(t, "a")
	f.hub.Latest = func() (string, bool) { return "9.0.0", true }
	f.hub.Reconcile()
	if err := release.Stamp(filepath.Join(f.root("a"), "state")); err != nil { // stamp = 0.5.1, so no popup
		t.Fatal(err)
	}
	var info ReleaseInfo
	key := f.repos()[0].Key
	if code := f.get("/api/repos/"+key+"/release", &info); code != 200 {
		t.Fatalf("release: %d", code)
	}
	if info.Current != "0.5.1" || info.Latest != "9.0.0" || info.Unread != 0 || len(info.Notes) == 0 {
		t.Fatalf("up to date board: %+v", info)
	}
	// An older stamp makes the notes since it unread, with '- !' lines marked.
	if err := os.WriteFile(filepath.Join(f.root("a"), "state", "version"), []byte("0.4.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(filepath.Join(f.root("a"), "state", "notes-seen"))
	f.get("/api/repos/"+key+"/release", &info)
	if info.Since != "0.4.0" || info.Unread == 0 {
		t.Fatalf("after an upgrade: %+v", info)
	}
	important := false
	for _, v := range info.Notes {
		for _, c := range v.Changes {
			important = important || c.Important
			if strings.HasPrefix(c.Text, "! ") {
				t.Fatalf("marker left in text: %q", c.Text)
			}
		}
	}
	if !important {
		t.Fatal("no important change carried the flag")
	}
	// Reading it here is reading it in the terminal board: the same record.
	w := do(t, f.hub.Handler(), "POST", "/api/repos/"+key+"/release/seen", "{}")
	if w.Code != 200 || release.NotesSeen(filepath.Join(f.root("a"), "state")) != "0.5.1" {
		t.Fatalf("seen: %d %q", w.Code, release.NotesSeen(filepath.Join(f.root("a"), "state")))
	}
	f.get("/api/repos/"+key+"/release", &info)
	if info.Unread != 0 {
		t.Fatalf("still unread after seen: %+v", info)
	}
	// A dev build never claims a newer release.
	release.Current, info = "dev", ReleaseInfo{}
	f.get("/api/repos/"+key+"/release", &info)
	if info.Latest != "" {
		t.Fatalf("dev build got latest %q", info.Latest)
	}
}
