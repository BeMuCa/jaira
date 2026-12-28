package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
)

type fakeSource struct {
	waiting    *Waiting
	epics      []Epic
	unassigned []Ticket
	assigned   []string
	err        error
	// all is what the last Unassigned call was asked for.
	all bool
}

func (f *fakeSource) Epics() ([]Epic, error) { return f.epics, f.err }
func (f *fakeSource) Unassigned(all bool) ([]Ticket, error) {
	f.all = all
	return f.unassigned, f.err
}
func (f *fakeSource) Assign(epic, from, id string, force bool) error {
	if f.err != nil {
		return f.err
	}
	if epic == "shut" && !force {
		return fmt.Errorf("epic %q is closed: %w", epic, ErrConflict)
	}
	if epic != "login" && epic != "shut" {
		return fmt.Errorf("epic %q: %w", epic, ErrNotFound)
	}
	f.assigned = append(f.assigned, from+">"+epic+"/"+id)
	return nil
}
func (f *fakeSource) SetClosed(epic string, closed, force bool) error {
	if epic == "busy" && closed && !force {
		return fmt.Errorf("epic %q has unfinished tickets: %w", epic, ErrConflict)
	}
	f.assigned = append(f.assigned, fmt.Sprintf("closed=%v,force=%v:%s", closed, force, epic))
	return nil
}
func (f *fakeSource) Unassign(epic, id string) error {
	if id == "F" {
		return fmt.Errorf("a follow-up: %w", ErrConflict)
	}
	f.assigned = append(f.assigned, "-"+epic+"/"+id)
	return nil
}
func (f *fakeSource) CreateEpic(name, title, description string) error {
	if name == "login" {
		return fmt.Errorf("epic login: %w", ErrExists)
	}
	f.assigned = append(f.assigned, "+"+name+"/"+title+"/"+description)
	return nil
}
func (f *fakeSource) SetEpic(name string, edit EpicEdit) error {
	if edit.Base != nil && edit.Base.Title != "Login" {
		return fmt.Errorf("epic %s: %w", name, ErrConflict)
	}
	f.assigned = append(f.assigned, "="+name+"/"+*edit.Title)
	return nil
}
func (f *fakeSource) Unread() (int, error) { return 3, f.err }
func (f *fakeSource) Questions() ([]SummaryQuestion, error) {
	return []SummaryQuestion{{Question: "Which one?"}}, f.err
}
func (f *fakeSource) CloseQuestions(seen []SeenQuestion) ClosedQuestions {
	f.assigned = append(f.assigned, fmt.Sprintf("close:%v", seen))
	return ClosedQuestions{Closed: len(seen), Problems: []string{}}
}
func (f *fakeSource) Messages(with string) (Messages, error) {
	return Messages{Notices: []Notice{{Key: "k", Text: secretText}}, Talk: &Talk{With: with}}, f.err
}
func (f *fakeSource) SendMessage(o Outgoing) (SentMessage, error) {
	f.assigned = append(f.assigned, "message:"+o.To+":"+o.Text)
	return SentMessage{Sent: true}, f.err
}
func (f *fakeSource) MarkNotices(keys []string, done bool) error {
	f.assigned = append(f.assigned, fmt.Sprintf("done=%v:%v", done, keys))
	return f.err
}
func (f *fakeSource) Milestone(id string) (Milestone, error) { return Milestone{ID: id}, f.err }
func (f *fakeSource) SetAssignee(id, assignee, was string) error {
	switch assignee {
	case "taken":
		return fmt.Errorf("%s belongs to grace: %w", id, ErrConflict)
	case "unqueued":
		f.assigned = append(f.assigned, was+">"+assignee+"@"+id)
		return &RecordedError{Recorded{Unqueued: map[string]string{id: "not queued"}, NotQueued: "not queued"}}
	}
	f.assigned = append(f.assigned, was+">"+assignee+"@"+id)
	return f.err
}

// The new ticket's id is N; a title "unqueued" is made and not queued, "full"
// is not made at all.
func (f *fakeSource) CreateTicket(in TicketInput) (string, Written, error) {
	if in.Title == "full" {
		return "", nil, errors.New("disk full")
	}
	f.assigned = append(f.assigned, fmt.Sprintf("ticket:{Title:%s Goal:%s Context:%s DoD:%v Tags:%v Assignee:%s Board:%s}", in.Title, in.Goal, in.Context, in.DoD, in.Tags, in.Assignee, in.Board))
	if in.Title == "unqueued" {
		return "N", nil, &RecordedError{Recorded{Unqueued: map[string]string{"N": "not queued"}, NotQueued: "not queued"}}
	}
	return "N", nil, f.err
}
func (f *fakeSource) Boards() ([]BoardLanes, error) { return nil, f.err }
func (f *fakeSource) Summary() (Summary, error)     { return Summary{}, f.err }
func (f *fakeSource) Waiting() (Waiting, error) {
	if f.waiting != nil {
		return *f.waiting, f.err
	}
	return Waiting{Me: "ada"}, f.err
}

func do(t *testing.T, h http.Handler, method, target, body string, hdr ...string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Host = "127.0.0.1:7420"
	if method != "GET" {
		r.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestEpicsAndUnassigned(t *testing.T) {
	src := &fakeSource{
		epics: []Epic{{Name: "login", Title: "Login", Description: "Sign in.", Done: 1, Total: 2,
			Tickets: []Ticket{{ID: "A", Handle: "AAAAAA", Done: true, Direct: true}}}},
		unassigned: []Ticket{{ID: "B", Handle: "BBBBBB", Title: "loose", Lane: "todo"}},
	}
	h := (&Server{Source: src}).Handler()

	w := do(t, h, "GET", "/api/epics", "")
	if w.Code != 200 {
		t.Fatalf("epics: %d %s", w.Code, w.Body)
	}
	var epics []Epic
	if err := json.Unmarshal(w.Body.Bytes(), &epics); err != nil {
		t.Fatal(err)
	}
	if len(epics) != 1 || epics[0].Done != 1 || epics[0].Total != 2 || epics[0].Description != "Sign in." {
		t.Fatalf("epics = %+v", epics)
	}

	w = do(t, h, "GET", "/api/unassigned", "")
	var loose []Ticket
	if err := json.Unmarshal(w.Body.Bytes(), &loose); err != nil {
		t.Fatal(err)
	}
	if len(loose) != 1 || loose[0].Handle != "BBBBBB" {
		t.Fatalf("unassigned = %+v", loose)
	}
}

// An empty board answers [] rather than null, so the page never has to tell
// "nothing" from "broken".
func TestEmptyListsAreArrays(t *testing.T) {
	h := (&Server{Source: &fakeSource{epics: []Epic{{Name: "x"}}}}).Handler()
	if got := strings.TrimSpace(do(t, h, "GET", "/api/unassigned", "").Body.String()); got != "[]" {
		t.Fatalf("unassigned = %s", got)
	}
	if got := strings.TrimSpace(do(t, h, "GET", "/api/boards", "").Body.String()); got != "[]" {
		t.Fatalf("lanes = %s", got)
	}
	if got := do(t, h, "GET", "/api/epics", "").Body.String(); !strings.Contains(got, `"tickets":[]`) {
		t.Fatalf("epics = %s", got)
	}
}

// all=1 asks the source for every ticket that ever was; anything else, for
// the open ones only.
func TestUnassignedAllReachesTheSource(t *testing.T) {
	src := &fakeSource{}
	h := (&Server{Source: src}).Handler()
	for target, want := range map[string]bool{"/api/unassigned?all=1": true, "/api/unassigned": false, "/api/unassigned?all=yes": false} {
		do(t, h, "GET", target, "")
		if src.all != want {
			t.Errorf("GET %s: all = %v, want %v", target, src.all, want)
		}
	}
}

func TestAssignWritesThenPushes(t *testing.T) {
	src := &fakeSource{}
	var order []string
	pushed := errors.New("remote down")
	s := &Server{Source: src, Push: func() error {
		order = append(order, fmt.Sprint(len(src.assigned)))
		return pushed
	}}
	h := s.Handler()

	w := do(t, h, "POST", "/api/epics/login/tickets", `{"id":"B"}`)
	if w.Code != 200 {
		t.Fatalf("assign: %d %s", w.Code, w.Body)
	}
	if len(src.assigned) != 1 || src.assigned[0] != ">login/B" {
		t.Fatalf("assigned = %v", src.assigned)
	}
	// The push ran after the write, and its failure is reported, not fatal.
	if len(order) != 1 || order[0] != "1" {
		t.Fatalf("push order = %v", order)
	}
	var st Sync
	if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.PushError != "remote down" || st.LastPush.IsZero() {
		t.Fatalf("sync = %+v", st)
	}
}

func TestAssignErrors(t *testing.T) {
	h := (&Server{Source: &fakeSource{}}).Handler()
	if w := do(t, h, "POST", "/api/epics/nope/tickets", `{"id":"B"}`); w.Code != 404 {
		t.Fatalf("unknown epic: %d", w.Code)
	}
	if w := do(t, h, "POST", "/api/epics/login/tickets", `{}`); w.Code != 400 {
		t.Fatalf("no id: %d", w.Code)
	}
}

// A move names the epic the ticket leaves; removing and creating each push,
// and what does not apply answers 409, not 500.
func TestMoveRemoveCreate(t *testing.T) {
	src := &fakeSource{}
	pushes := 0
	h := (&Server{Source: src, Push: func() error { pushes++; return nil }}).Handler()
	for _, c := range []struct {
		method, target, body string
		code                 int
	}{
		{"POST", "/api/epics/login/tickets", `{"id":"B","from":"old"}`, 200},
		{"DELETE", "/api/epics/login/tickets/B", "", 200},
		{"DELETE", "/api/epics/login/tickets/F", "", 409},
		{"POST", "/api/epics", `{"name":"pay","title":"Pay","description":"d"}`, 200},
		{"POST", "/api/epics", `{"name":"login"}`, 409},
		{"POST", "/api/epics", `{"title":"no name"}`, 400},
		{"PATCH", "/api/epics/login", `{"title":"Anmeldung","base":{"title":"Login"}}`, 200},
		{"PATCH", "/api/epics/login", `{"title":"Anmeldung","base":{"title":"Stale"}}`, 409},
		{"PATCH", "/api/epics/login", `{"base":{"title":"Login"}}`, 400},
	} {
		if w := do(t, h, c.method, c.target, c.body); w.Code != c.code {
			t.Errorf("%s %s %s: %d %s; want %d", c.method, c.target, c.body, w.Code, w.Body, c.code)
		}
	}
	want := []string{"old>login/B", "-login/B", "+pay/Pay/d", "=login/Anmeldung"}
	if fmt.Sprint(src.assigned) != fmt.Sprint(want) {
		t.Errorf("writes = %v; want %v", src.assigned, want)
	}
	if pushes != 7 {
		t.Errorf("pushes = %d; want one per write that reached the source", pushes)
	}
}

// A foreign site can reach a loopback port by rebinding its own name to
// 127.0.0.1, or post a form to it; both carry a host that is not loopback.
func TestForeignHostAndOriginRefused(t *testing.T) {
	src := &fakeSource{}
	h := (&Server{Source: src}).Handler()

	r := httptest.NewRequest("GET", "/api/epics", nil)
	r.Host = "evil.example:7420"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("rebinding host: %d", w.Code)
	}

	w = do(t, h, "POST", "/api/epics/login/tickets", `{"id":"B"}`, "Origin", "https://evil.example")
	if w.Code != http.StatusForbidden || len(src.assigned) != 0 {
		t.Fatalf("cross-origin write: %d, assigned %v", w.Code, src.assigned)
	}
	w = do(t, h, "POST", "/api/epics/login/tickets", `{"id":"B"}`, "Origin", "http://127.0.0.1:7420")
	if w.Code != 200 {
		t.Fatalf("same-origin write: %d %s", w.Code, w.Body)
	}
}

// A form post from another site cannot say application/json without a
// preflight, so a write that names another type is refused before any handler.
func TestWritesAcceptOnlyJSON(t *testing.T) {
	src := &fakeSource{}
	h := (&Server{Source: src}).Handler()
	for _, ct := range []string{"text/plain", "application/x-www-form-urlencoded", "multipart/form-data; boundary=x", ""} {
		w := do(t, h, "POST", "/api/epics/login/tickets", `{"id":"B"}`, "Content-Type", ct)
		if w.Code != http.StatusUnsupportedMediaType || len(src.assigned) != 0 {
			t.Errorf("Content-Type %q: %d, assigned %v; want 415 and no write", ct, w.Code, src.assigned)
		}
	}
	if w := do(t, h, "POST", "/api/epics/login/tickets", `{"id":"B"}`, "Content-Type", "application/json; charset=utf-8"); w.Code != 200 {
		t.Errorf("json with a charset: %d %s", w.Code, w.Body)
	}
}

func TestSyncRecordsFetch(t *testing.T) {
	calls := 0
	s := &Server{Source: &fakeSource{}, Fetch: func() error {
		calls++
		if calls == 2 {
			return errors.New("offline")
		}
		return nil
	}}
	h := s.Handler()
	s.FetchNow()
	if st := s.SyncState(); st.LastFetch.IsZero() || st.FetchError != "" {
		t.Fatalf("first fetch: %+v", st)
	}
	s.FetchNow()
	if st := s.SyncState(); st.FetchError != "offline" {
		t.Fatalf("second fetch: %+v", st)
	}
	if got := do(t, h, "GET", "/api/sync", "").Body.String(); !strings.Contains(got, "offline") {
		t.Fatalf("GET /api/sync = %s", got)
	}
}

func TestLoopFetchesAtOnceThenWhenDueAndStops(t *testing.T) {
	fetched := make(chan struct{}, 10)
	s := &Server{Source: &fakeSource{}, Fetch: func() error { fetched <- struct{}{}; return nil }}
	asked := make(chan time.Time, 1000)
	due := func(last time.Time) bool { asked <- last; return len(asked) > 3 }
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() { s.Loop(time.Millisecond, due, stop); close(done) }()
	select {
	case <-fetched:
	case <-time.After(5 * time.Second):
		t.Fatal("no fetch at start")
	}
	select {
	case <-fetched:
	case <-time.After(5 * time.Second):
		t.Fatal("no fetch once one was due")
	}
	if n := len(asked); n < 4 {
		t.Errorf("fetched after %d ticks; not due before the fourth", n)
	}
	if (<-asked).IsZero() {
		t.Error("due was not told when the last fetch was")
	}
	close(stop)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("loop did not stop")
	}
}

// The page itself is embedded: 'go install' has no Node and must still ship it.
func TestServesEmbeddedPage(t *testing.T) {
	h := (&Server{Source: &fakeSource{}}).Handler()
	w := do(t, h, "GET", "/", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `<div id="app">`) {
		t.Fatalf("index: %d %.200s", w.Code, w.Body)
	}
}

// The page installs as an app: the manifest, a worker and the icons it names
// are served with types a browser accepts. The worker must not intercept
// requests (no fetch handler), or the live stream and every write would go
// through it.
func TestServesInstallFiles(t *testing.T) {
	h := (&Server{Source: &fakeSource{}}).Handler()
	for path, want := range map[string]string{
		"/manifest.json":        "application/json",
		"/sw.js":                "javascript",
		"/icon-192.png":         "image/png",
		"/icon-512.png":         "image/png",
		"/apple-touch-icon.png": "image/png",
	} {
		w := do(t, h, "GET", path, "")
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), want) {
			t.Errorf("%s: %d %q; want 200 %s", path, w.Code, w.Header().Get("Content-Type"), want)
		}
	}
	var m struct {
		Display string `json:"display"`
		Start   string `json:"start_url"`
		Icons   []struct {
			Src, Sizes string
		} `json:"icons"`
	}
	if err := json.Unmarshal(do(t, h, "GET", "/manifest.json", "").Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m.Display != "standalone" || m.Start != "/" || len(m.Icons) < 2 {
		t.Errorf("manifest = %+v", m)
	}
	for _, ic := range m.Icons {
		if w := do(t, h, "GET", "/"+ic.Src, ""); w.Code != 200 {
			t.Errorf("manifest icon %s: %d", ic.Src, w.Code)
		}
	}
	if sw := do(t, h, "GET", "/sw.js", "").Body.String(); strings.Contains(sw, `addEventListener('fetch'`) || strings.Contains(sw, `addEventListener("fetch"`) {
		t.Error("sw.js has a fetch handler")
	}
}

func TestListenIsLoopback(t *testing.T) {
	l, err := Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if !strings.HasPrefix(l.Addr().String(), "127.0.0.1:") {
		t.Fatalf("listening on %s", l.Addr())
	}
}

// Closing, reopening and adding to a closed epic reach the source with the
// force the page sent; a refusal answers 409, which the page turns into a
// confirmation, and nothing is written for it.
func TestCloseReopenAndForce(t *testing.T) {
	src := &fakeSource{}
	h := (&Server{Source: src}).Handler()
	for _, c := range []struct {
		method, target, body string
		code                 int
	}{
		{"POST", "/api/epics/shut/tickets", `{"id":"B"}`, 409},
		{"POST", "/api/epics/shut/tickets", `{"id":"B","force":true}`, 200},
		{"POST", "/api/epics/busy/close", "", 409},
		{"POST", "/api/epics/busy/close", `{"force":true}`, 200},
		{"POST", "/api/epics/login/close", "", 200},
		{"POST", "/api/epics/login/reopen", "", 200},
		{"POST", "/api/epics/login/close", "not json", 400},
	} {
		if w := do(t, h, c.method, c.target, c.body); w.Code != c.code {
			t.Errorf("%s %s %s: %d %s; want %d", c.method, c.target, c.body, w.Code, w.Body, c.code)
		}
	}
	want := []string{">shut/B", "closed=true,force=true:busy", "closed=true,force=false:login", "closed=false,force=false:login"}
	if fmt.Sprint(src.assigned) != fmt.Sprint(want) {
		t.Errorf("writes = %v; want %v", src.assigned, want)
	}
}

// The page reads whether an epic is closed off the list it already loads.
func TestEpicsCarryClosed(t *testing.T) {
	h := (&Server{Source: &fakeSource{epics: []Epic{{Name: "x", Closed: true}}}}).Handler()
	w := do(t, h, "GET", "/api/epics", "")
	if !strings.Contains(w.Body.String(), `"closed":true`) {
		t.Errorf("epics = %s; want closed:true", w.Body)
	}
}

// --allow-host opens the page for one more name, to read. Everything that
// writes stays with the loopback host, however the request got here.
func TestAllowHostReadsAndNeverWrites(t *testing.T) {
	const phone = "board.example.ts.net"
	forwarded := []string{"X-Forwarded-For", "100.64.0.7"}
	cases := []struct {
		name, allow, method, target, host string
		hdr                               []string
		want                              int
	}{
		{"allowed, api", phone, "GET", "/api/waiting", phone, nil, 200},
		{"allowed, with a port, a dot and other case", phone, "GET", "/api/waiting", "Board.Example.ts.net.:443", nil, 200},
		{"allowed, HEAD", phone, "HEAD", "/api/waiting", phone, nil, 200},
		{"without the flag", "", "GET", "/api/waiting", phone, nil, 403},
		{"without the flag, no host", "", "GET", "/api/waiting", "", nil, 403},
		{"with the flag, no host", phone, "GET", "/api/waiting", "", nil, 403},
		{"another host", phone, "GET", "/api/waiting", "evil.example", nil, 403},
		{"a subdomain", phone, "GET", "/api/waiting", "x." + phone, nil, 403},
		{"a longer name", phone, "GET", "/api/waiting", phone + ".evil.example", nil, 403},
		{"write, own origin", phone, "POST", "/api/epics/login/tickets", phone, []string{"Origin", "https://" + phone}, 403},
		{"write, no origin", phone, "POST", "/api/epics/login/tickets", phone, nil, 403},
		{"write, loopback origin", phone, "POST", "/api/epics/login/tickets", phone, []string{"Origin", "http://127.0.0.1:7420"}, 403},
		{"a decision's move", phone, "POST", "/api/repos/r/tickets/B/move", phone, nil, 403},
		{"a decision's note", phone, "POST", "/api/repos/r/tickets/B/notes", phone, nil, 403},
		{"delete", phone, "DELETE", "/api/epics/login/tickets/B", phone, nil, 403},
		{"create a ticket", phone, "POST", "/api/repos/r/tickets", phone, []string{"Origin", "https://" + phone}, 403},
		{"patch", phone, "PATCH", "/api/epics/login", phone, nil, 403},
		{"write through a proxy that rewrites Host", phone, "POST", "/api/epics/login/tickets", "127.0.0.1:7420", forwarded, 403},
		{"read through such a proxy", phone, "GET", "/api/waiting", "127.0.0.1:7420", forwarded, 200},
		{"local write stays, flag set", phone, "POST", "/api/epics/login/tickets", "127.0.0.1:7420", []string{"Origin", "http://127.0.0.1:7420"}, 200},
		{"without the flag a forwarded write is as before", "", "POST", "/api/epics/login/tickets", "127.0.0.1:7420", forwarded, 200},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := &fakeSource{}
			r := httptest.NewRequest(c.method, c.target, strings.NewReader(`{"id":"B"}`))
			r.Host = c.host
			r.Header.Set("Content-Type", "application/json")
			for i := 0; i+1 < len(c.hdr); i += 2 {
				r.Header.Set(c.hdr[i], c.hdr[i+1])
			}
			w := httptest.NewRecorder()
			(&Server{Source: src, AllowHost: c.allow}).Handler().ServeHTTP(w, r)
			if w.Code != c.want {
				t.Fatalf("%d %s; want %d", w.Code, w.Body, c.want)
			}
			if c.want == 403 && len(src.assigned) != 0 {
				t.Fatalf("refused, yet written: %v", src.assigned)
			}
		})
	}
}

func TestParseAllowHost(t *testing.T) {
	for raw, want := range map[string]string{
		"board.example.ts.net": "board.example.ts.net", "Board.": "Board", "server": "server", "100.64.0.7": "100.64.0.7",
		"": "", ".": "", "*": "", "*.ts.net": "", "https://a.b": "", "a.b:443": "", "a.b/x": "", "a b": "", "a,b": "", "a..b": "", "-a": "", "::1": "", "a\n": "",
	} {
		got, err := ParseAllowHost(raw)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("ParseAllowHost(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
}

// An empty answer is arrays, as everywhere.
func TestWaitingEmptyAnswer(t *testing.T) {
	h := (&Server{Source: &fakeSource{}}).Handler()
	want := `{"me":"ada","lanes":{},"tickets":[],"problems":[]}`
	if got := strings.TrimSpace(do(t, h, "GET", "/api/waiting", "").Body.String()); got != want {
		t.Fatalf("got %s; want %s", got, want)
	}
	for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		if w := do(t, h, m, "/api/waiting", "{}"); w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s /api/waiting: %d; want 405, the page only reads", m, w.Code)
		}
	}
	if w := do(t, (&Server{Source: &fakeSource{err: errors.New("no board")}}).Handler(), "GET", "/api/waiting", ""); w.Code != 500 {
		t.Fatalf("broken board: %d", w.Code)
	}
}

// A phone's paths take a POST through the proxy, and nothing but them: only
// from a page of the allowed name over HTTPS, and only with a proof.
func TestThePhonesPathsAnswerToAProofOnly(t *testing.T) {
	const name = "board.example.ts.net"
	origin := []string{"Origin", "https://" + name}
	cases := []struct {
		name, allow, target, host string
		hdr                       []string
		want                      int
	}{
		{"no signature", name, "/api/decisions", name, origin, 409},
		{"an ask without signature", name, "/api/asks", name, origin, 409},
		{"a look without signature", name, "/api/asks/answers", name, origin, 409},
		{"the Summary without signature", name, "/api/summary", name, origin, 409},
		{"a change without signature", name, "/api/changes", name, origin, 409},
		{"a change from the page on loopback", name, "/api/changes", "127.0.0.1:7420", []string{"Origin", "http://127.0.0.1:7420"}, 403},
		{"a change from another origin", name, "/api/changes", name, []string{"Origin", "https://evil.example"}, 403},
		{"the Summary from the page on loopback", name, "/api/summary", "127.0.0.1:7420", []string{"Origin", "http://127.0.0.1:7420"}, 403},
		{"the workers without signature", name, "/api/workers", name, origin, 409},
		{"the workers from the page on loopback", name, "/api/workers", "127.0.0.1:7420", []string{"Origin", "http://127.0.0.1:7420"}, 403},
		{"the messages without signature", name, "/api/messages", name, origin, 409},
		{"a message past the signature", name, "/api/messages/send", name, origin, 403},
		{"an ask from another origin", name, "/api/asks", name, []string{"Origin", "https://evil.example"}, 403},
		{"a look from the page on loopback", name, "/api/asks/answers", "127.0.0.1:7420", []string{"Origin", "http://127.0.0.1:7420"}, 403},
		{"no code", name, "/api/phone/code", name, origin, 409},
		{"no code to register with", name, "/api/phone", name, origin, 409},
		{"a proxy that rewrites Host", name, "/api/decisions", "127.0.0.1:7420", append([]string{"X-Forwarded-For", "100.64.0.7"}, origin...), 409},
		{"on another port", name, "/api/decisions", name + ":8443", []string{"Origin", "https://" + name + ":8443"}, 409},
		{"without the flag", "", "/api/decisions", "127.0.0.1:7420", []string{"Origin", "http://127.0.0.1:7420"}, 403},
		{"from the page on loopback", name, "/api/decisions", "127.0.0.1:7420", []string{"Origin", "http://127.0.0.1:7420"}, 403},
		{"another host", name, "/api/decisions", "evil.example", origin, 403},
		{"another origin", name, "/api/decisions", name, []string{"Origin", "https://evil.example"}, 403},
		{"no origin", name, "/api/decisions", name, nil, 403},
		{"no https", name, "/api/decisions", name, []string{"Origin", "http://" + name}, 403},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", c.target, strings.NewReader(`{}`))
			r.Host = c.host
			for i := 0; i+1 < len(c.hdr); i += 2 {
				r.Header.Set(c.hdr[i], c.hdr[i+1])
			}
			w := httptest.NewRecorder()
			(&Server{Source: &fakeSource{}, AllowHost: c.allow, Phones: &phone.Store{Registry: &phone.Registry{Home: t.TempDir()}, Project: "p"}}).Handler().ServeHTTP(w, r)
			if w.Code != c.want {
				t.Fatalf("%d %s; want %d", w.Code, w.Body, c.want)
			}
		})
	}
}

// Without --allow-host nothing says a phone could decide, whatever is on file.
func TestWithoutAllowHostThereIsNoPhone(t *testing.T) {
	st := &phone.Store{Registry: &phone.Registry{Home: t.TempDir()}, Project: "p"}
	if _, err := st.NewCode("iPhone"); err != nil {
		t.Fatal(err)
	}
	for allow, want := range map[string]bool{"": false, "Board.Example.ts.net": true} {
		var got Phone
		w := do(t, (&Server{Source: &fakeSource{}, AllowHost: allow, Phones: st}).Handler(), "GET", "/api/phone", "")
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		if got.Host != strings.ToLower(allow) || got.Enrolling != want {
			t.Errorf("allow %q: %+v", allow, got)
		}
	}
}
