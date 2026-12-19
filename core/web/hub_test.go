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
	"testing"
	"time"
)

// fakeBoard is a repository's board data for the hub tests.
type fakeBoard struct {
	mu   sync.Mutex
	name string
	fp   string
	open int
	err  error
	dirs []string
}

func (f *fakeBoard) Board(board string) (*Board, error) {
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
	return Scanned{Open: f.open, Fingerprint: f.fp}, f.err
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
	hub    *Hub
}

func newFixture(t *testing.T, names ...string) *fixture {
	f := &fixture{t: t, boards: map[string]*fakeBoard{}, failed: map[string]error{}, opens: map[string]int{}}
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
			return &Handle{Server: &Server{Source: src}, Board: b}, nil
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
