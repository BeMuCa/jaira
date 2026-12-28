package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/epic"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

func webSrc(t *testing.T, dir string) *webSource {
	t.Helper()
	src, err := newWebSource(dir)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func webGet(t *testing.T, h http.Handler, path string, v any) {
	t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	r.Host = "127.0.0.1:1"
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("GET %s: %d %s", path, w.Code, w.Body)
	}
	if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
		t.Fatal(err)
	}
}

// The page reads the epics the CLI wrote, counts them the way 'jaira epic
// show' does, and a drop on it reaches the other clone on its next fetch —
// written to the epic's ref and pushed, never to the ticket's.
func TestWebShowsEpicsAndADropTravels(t *testing.T) {
	ada, grace := twoBoards(t)
	a := createTicket(t, ada, "Login form")
	createTicket(t, ada, "Fix the form", "--follows", a)
	c := createTicket(t, ada, "Unrelated")
	jsonOf(t, ada, "epic", "create", "magic-login", "--title", "Anmeldung per Link", "--description", "ohne Passwort")
	jsonOf(t, ada, "epic", "add", "magic-login", a)

	src := webSrc(t, ada)
	srv := &web.Server{Source: src, Push: src.push}
	h := srv.Handler()

	var epics []web.Epic
	webGet(t, h, "/api/epics", &epics)
	if len(epics) != 1 || epics[0].Title != "Anmeldung per Link" || epics[0].Description != "ohne Passwort" || epics[0].Total != 2 {
		t.Fatalf("epics = %+v; want one epic of 2 (member and its follow-up)", epics)
	}
	var loose []web.Ticket
	webGet(t, h, "/api/unassigned", &loose)
	if len(loose) != 1 || loose[0].ID != c {
		t.Fatalf("unassigned = %+v; want only %s", loose, c)
	}

	r := httptest.NewRequest("POST", "/api/epics/magic-login/tickets", strings.NewReader(`{"id":"`+c+`"}`))
	r.Host = "127.0.0.1:1"
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || strings.Contains(w.Body.String(), "push_error") {
		t.Fatalf("drop: %d %s", w.Code, w.Body)
	}
	webGet(t, h, "/api/unassigned", &loose)
	if len(loose) != 0 {
		t.Fatalf("after the drop unassigned = %+v", loose)
	}

	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("fetch: %v\n%s", err, out)
	}
	if got := jsonOf(t, grace, "epic", "show", "magic-login"); got["total"].(float64) != 3 {
		t.Fatalf("grace sees %v tickets in the epic; want 3", got["total"])
	}

	r = httptest.NewRequest("POST", "/api/epics/no-such/tickets", strings.NewReader(`{"id":"`+c+`"}`))
	r.Host = "127.0.0.1:1"
	r.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("unknown epic: %d %s", w.Code, w.Body)
	}
}

// A drop that does not reach the remote has to say so: the outbox keeps it,
// Flush reports nothing wrong, and without webPush the page would show the
// change as done while nobody else can see it.
func TestWebPushReportsAQueuedDrop(t *testing.T) {
	ada, _ := twoBoards(t)
	c := createTicket(t, ada, "Loose")
	jsonOf(t, ada, "epic", "create", "auth")
	// Port 1 on loopback refuses at once: unreachable, without DNS or a timeout.
	gitRun(t, ada, "remote", "set-url", "origin", "http://127.0.0.1:1/board.git")

	src := webSrc(t, ada)
	h := (&web.Server{Source: src, Push: src.push}).Handler()
	r := httptest.NewRequest("POST", "/api/epics/auth/tickets", strings.NewReader(`{"id":"`+c+`"}`))
	r.Host = "127.0.0.1:1"
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var st web.Sync
	if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || st.PushError == "" {
		t.Fatalf("drop with the remote down: %d %s; want 200 with a push_error", w.Code, w.Body)
	}
}

func webDo(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = "127.0.0.1:1"
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// The page creates an epic, moves a ticket from one epic to another, takes
// it out again, and opens a ticket with its notes — each through the calls
// the CLI makes, so the other clone sees the result on its next fetch.
func TestWebCreatesMovesRemovesAndOpens(t *testing.T) {
	ada, grace := twoBoards(t)
	a := createTicket(t, ada, "Login form")
	f := createTicket(t, ada, "Fix the form", "--follows", a)
	jsonOf(t, ada, "epic", "create", "magic-login")
	jsonOf(t, ada, "epic", "add", "magic-login", a)
	if out, err := runAndSend(t, ada, "pull", a); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "note", a, "**bold** and <script>alert(1)</script>"); err != nil {
		t.Fatalf("note: %v\n%s", err, out)
	}

	src := webSrc(t, ada)
	h := (&web.Server{Source: src, Push: src.push}).Handler()

	if w := webDo(t, h, "POST", "/api/epics", `{"name":"Pay Later","title":"Später zahlen","description":"Rechnung"}`); w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if w := webDo(t, h, "POST", "/api/epics", `{"name":"pay-later"}`); w.Code != http.StatusConflict {
		t.Fatalf("create twice: %d %s", w.Code, w.Body)
	}
	if w := webDo(t, h, "POST", "/api/epics/pay-later/tickets", `{"id":"`+a+`","from":"magic-login"}`); w.Code != 200 || strings.Contains(w.Body.String(), "push_error") {
		t.Fatalf("move: %d %s", w.Code, w.Body)
	}
	var epics []web.Epic
	webGet(t, h, "/api/epics", &epics)
	for _, e := range epics {
		for _, c := range e.Tickets {
			if c.ID == f && c.Via != a {
				t.Errorf("follow-up in %s via = %q; want the member %s it is counted through", e.Name, c.Via, a)
			}
			if c.ID == a && c.Via != "" {
				t.Errorf("member via = %q; want none", c.Via)
			}
		}
	}
	if w := webDo(t, h, "DELETE", "/api/epics/pay-later/tickets/"+f, ""); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "follows") {
		t.Fatalf("removing a follow-up: %d %s; want 409 naming follows", w.Code, w.Body)
	}
	if w := webDo(t, h, "POST", "/api/epics/no-such/tickets", `{"id":"`+a+`","from":"pay-later"}`); w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "adding") {
		t.Fatalf("move to a missing epic: %d %s; want 404 naming the add", w.Code, w.Body)
	}

	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("fetch: %v\n%s", err, out)
	}
	if got := jsonOf(t, grace, "epic", "show", "pay-later"); got["total"].(float64) != 2 || got["title"] != "Später zahlen" {
		t.Fatalf("grace sees pay-later as %v", got)
	}
	if got := jsonOf(t, grace, "epic", "show", "magic-login"); got["total"].(float64) != 0 {
		t.Fatalf("magic-login still holds %v after the move", got["total"])
	}

	if w := webDo(t, h, "DELETE", "/api/epics/pay-later/tickets/"+a, ""); w.Code != 200 {
		t.Fatalf("remove: %d %s", w.Code, w.Body)
	}
	var loose []web.Ticket
	webGet(t, h, "/api/unassigned", &loose)
	if len(loose) != 2 {
		t.Fatalf("after the remove unassigned = %+v; want the ticket and its follow-up", loose)
	}

	d, err := src.Detail(a)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if d["title"] != "Login form" || d["goal"] != "g" {
		t.Fatalf("detail = %v", d)
	}
}

// A ticket in two files is one card on the board, and it is opened in the
// state that card shows.
func TestWebShowsATicketInTwoFilesOnce(t *testing.T) {
	dir := emptyStore(t)
	id := createTicket(t, dir, "In two files")
	g.dir = dir
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(tk.Path)
	if err != nil {
		t.Fatal(err)
	}
	second := strings.TrimSuffix(tk.Path, ".md") + "-again.md"
	if err := os.WriteFile(second, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, newer := range []string{tk.Path, second} {
		older := map[string]string{tk.Path: second, second: tk.Path}[newer]
		fileSays(t, older, "todo", "2098-01-01T00:00:00Z")
		fileSays(t, newer, "in-progress", "2099-01-01T00:00:00Z")
		w, err := newWebSource(dir)
		if err != nil {
			t.Fatal(err)
		}
		b, err := w.Board("", "")
		if err != nil {
			t.Fatal(err)
		}
		if len(b.Tickets["in-progress"]) != 1 || len(b.Tickets["todo"]) != 0 {
			t.Errorf("newer %s: in-progress %d, todo %d; want the one card", filepath.Base(newer), len(b.Tickets["in-progress"]), len(b.Tickets["todo"]))
		}
		d, err := w.Detail(id)
		if err != nil {
			t.Fatal(err)
		}
		if d["status"] != "in-progress" {
			t.Errorf("newer %s: opened it says %v", filepath.Base(newer), d["status"])
		}
		// A write goes to the first file by name; it is refused when that is
		// not the one shown.
		first := min(tk.Path, second)
		_, err = w.AddNote(id, web.NoteInput{Text: "seen"})
		if refused := errors.Is(err, web.ErrConflict); refused != (newer != first) {
			t.Errorf("newer %s: note: %v", filepath.Base(newer), err)
		}
	}
}

// fileAway moves a board ticket's file to dir under .jaira, as filing it
// does, with extra frontmatter lines put in before the closing delimiter.
func fileAway(t *testing.T, s *ticket.Store, id, dir, extra string) {
	t.Helper()
	var from string
	entries, err := os.ReadDir(s.TicketsDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if ticket.IDFromFilename(e.Name()) == id {
			from = filepath.Join(s.TicketsDir(), e.Name())
		}
	}
	raw, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	src := strings.Replace(string(raw), "\n---\n", "\n"+extra+"---\n", 1)
	to := filepath.Join(s.Root, ticket.DirName, dir, filepath.Base(from))
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(from); err != nil {
		t.Fatal(err)
	}
}

// all=1 lists every ticket that ever was: the logbook and the archive beside
// the board, each saying where it lies, the logbook's with the day it was
// filed and a rejected one with its kind and reason; each of them opens, and the opened
// archive ticket says why it was rejected.
func TestWebListsFiledTicketsAndOpensThem(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_USER", "Ada Lovelace")
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	if out, err := runCLI(t, dir, "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	open := createTicket(t, dir, "Still open", "--tag", "web")
	logged := createTicket(t, dir, "Long done")
	rejected := createTicket(t, dir, "Never")

	src := webSrc(t, dir)
	fileAway(t, src.s, logged, filepath.Join(ticket.LogbookSubdir, "al-20261001"), "")
	fileAway(t, src.s, rejected, ticket.ArchiveSubdir,
		"rejected-kind: wontfix\nrejected-why: nobody needs it\nrejected-by: Ada Lovelace\nrejected-at: 2026-10-02T09:00:00Z\n")
	h := (&web.Server{Source: src}).Handler()

	var loose []web.Ticket
	webGet(t, h, "/api/unassigned", &loose)
	if len(loose) != 1 || loose[0].ID != open || loose[0].Place != "board" || loose[0].Creator != "Ada Lovelace" || loose[0].Goal != "g" || len(loose[0].Tags) != 1 {
		t.Fatalf("unassigned = %+v; want only %s, on the board, with its creator and tag", loose, open)
	}

	webGet(t, h, "/api/unassigned?all=1", &loose)
	got := map[string]web.Ticket{}
	for _, c := range loose {
		got[c.ID] = c
	}
	if len(loose) != 3 {
		t.Fatalf("all = %+v; want 3 tickets", loose)
	}
	if c := got[logged]; c.Place != "logbook" || c.FiledAt.Format("2006-01-02") != "2026-10-01" {
		t.Errorf("logged = %+v; want place logbook, filed 2026-10-01", c)
	}
	if c := got[rejected]; c.Place != "archive" || c.Rejected != "wontfix" || c.RejectedWhy != "nobody needs it" || c.FiledAt.Format("2006-01-02") != "2026-10-02" {
		t.Errorf("rejected = %+v; want place archive, rejected wontfix for nobody needs it, filed 2026-10-02", c)
	}

	for id, want := range map[string]bool{logged: true, rejected: true, open: false} {
		d, err := src.Detail(id)
		if err != nil {
			t.Fatalf("detail %s: %v", id, err)
		}
		if filed := d["filed_away"] != ""; filed != want {
			t.Errorf("detail of %s: filed_away = %v; want filed %v", id, d["filed_away"], want)
		}
	}
}

// A filed ticket keeps its line in an epic, and the page takes it out the
// way 'jaira epic rm' does: the ticket is found in the logbook or the
// archive, not answered with "not found".
func TestWebRemovesAFiledTicketFromAnEpic(t *testing.T) {
	ada, _ := twoBoards(t)
	logged := createTicket(t, ada, "Long done")
	rejected := createTicket(t, ada, "Never")
	jsonOf(t, ada, "epic", "create", "old-work")
	jsonOf(t, ada, "epic", "add", "old-work", logged, rejected)
	for _, id := range []string{logged, rejected} {
		if out, err := runAndSend(t, ada, "pull", id); err != nil {
			t.Fatalf("pull: %v\n%s", err, out)
		}
	}

	src := webSrc(t, ada)
	fileAway(t, src.s, logged, filepath.Join(ticket.LogbookSubdir, "al-20261001"), "")
	fileAway(t, src.s, rejected, ticket.ArchiveSubdir, "rejected-kind: wontfix\nrejected-why: nobody needs it\n")
	h := (&web.Server{Source: src, Push: src.push}).Handler()

	for _, id := range []string{logged, rejected} {
		if w := webDo(t, h, "DELETE", "/api/epics/old-work/tickets/"+id, ""); w.Code != 200 {
			t.Fatalf("removing filed %s: %d %s", id, w.Code, w.Body)
		}
	}
	if got := jsonOf(t, ada, "epic", "show", "old-work"); got["total"].(float64) != 0 {
		t.Fatalf("old-work still holds %v after removing both", got["total"])
	}
}

// The page colours lanes by the board's order and their kind, so the lanes
// come in that order with the kind of each.
func TestWebListsLanesInBoardOrderWithKind(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	if out, err := runCLI(t, dir, "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	src := webSrc(t, dir)
	bugsLanes(t, filepath.Join(dir, ticket.DirName, "boards", "bugs", "lanes"))
	if err := os.MkdirAll(filepath.Join(dir, ticket.DirName, "boards", "empty", "lanes"), 0o755); err != nil {
		t.Fatal(err)
	}
	var boards []web.BoardLanes
	webGet(t, (&web.Server{Source: src}).Handler(), "/api/boards", &boards)
	bugs := []web.Lane{{ID: "found", Name: "Found", Kind: "work"}, {ID: "done", Name: "Checking", Kind: "work"}, {ID: "fixed", Name: "Fixed", Kind: "terminal"}}
	if len(boards) != 2 || boards[0].Name != "default" || boards[1].Name != "bugs" || !slices.Equal(boards[1].Lanes, bugs) {
		t.Fatalf("boards = %+v; want today's, then bugs with %+v", boards, bugs)
	}
	lanes := boards[0].Lanes
	kind := map[string]string{}
	agentic := map[string]bool{}
	var order []string
	for _, l := range lanes {
		kind[l.ID] = l.Kind
		agentic[l.ID] = l.Agentic
		order = append(order, l.ID)
	}
	if len(order) == 0 || order[0] != "backlog" {
		t.Fatalf("lanes = %v; want the board's order, backlog first", order)
	}
	for id, want := range map[string]string{"backlog": "work", "human": "human", "signoff": "human", "done": "terminal", "blocked": "parking"} {
		if kind[id] != want {
			t.Errorf("%s is %q, want %q", id, kind[id], want)
		}
	}
	// The page draws agent and manual lanes with different icons, on the board
	// answer too.
	board, err := src.Board("", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range board.Lanes {
		agentic["board:"+l.ID] = l.Agentic
	}
	for id, want := range map[string]bool{"in-progress": true, "backlog": false, "todo": false, "human": false, "done": false, "blocked": false} {
		if agentic[id] != want || agentic["board:"+id] != want {
			t.Errorf("%s agentic = %v, on the board %v, want %v", id, agentic[id], agentic["board:"+id], want)
		}
	}
}

// The page rewrites an epic through the same call 'jaira epic set' makes and
// reads the new state straight back. An editor that sat open while the CLI
// changed the same epic is refused with 409 and writes nothing, so neither
// change is lost; the members are untouched by either.
func TestWebRewritesAnEpicAndRefusesAStaleEditor(t *testing.T) {
	ada, grace := twoBoards(t)
	a := createTicket(t, ada, "Login form")
	jsonOf(t, ada, "epic", "create", "magic-login", a, "--title", "Login")

	src := webSrc(t, ada)
	h := (&web.Server{Source: src, Push: src.push}).Handler()
	var epics []web.Epic
	webGet(t, h, "/api/epics", &epics)
	read, _ := json.Marshal(web.EpicFields{Title: epics[0].Title, Description: epics[0].Description, Body: epics[0].Body})

	edit := `{"title":"Anmeldung","description":"per Link","body":"# Login\n\n## Ziel\n\nkein Passwort","base":` + string(read) + `}`
	if w := webDo(t, h, "PATCH", "/api/epics/magic-login", edit); w.Code != 200 {
		t.Fatalf("edit: %d %s", w.Code, w.Body)
	}
	webGet(t, h, "/api/epics", &epics)
	if e := epics[0]; e.Title != "Anmeldung" || e.Description != "per Link" || e.Body != "# Anmeldung\n\n## Ziel\n\nkein Passwort" || e.Text != "## Ziel\n\nkein Passwort" || len(e.Tickets) != 1 {
		t.Fatalf("after the edit: %+v", e)
	}

	if out, err := runAndSend(t, ada, "epic", "set", "magic-login", "--body", "from the CLI"); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	stale := `{"body":"from a stale editor","base":` + string(read) + `}`
	if w := webDo(t, h, "PATCH", "/api/epics/magic-login", stale); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "open it again") {
		t.Fatalf("stale editor: %d %s; want 409 saying to open it again", w.Code, w.Body)
	}
	if w := webDo(t, h, "PATCH", "/api/epics/no-such", `{"title":"x"}`); w.Code != http.StatusNotFound {
		t.Fatalf("unknown epic: %d %s", w.Code, w.Body)
	}
	if w := webDo(t, h, "PATCH", "/api/epics/magic-login", `{"title":"  "}`); w.Code != http.StatusBadRequest {
		t.Fatalf("empty title: %d %s", w.Code, w.Body)
	}

	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("fetch: %v\n%s", err, out)
	}
	got := jsonOf(t, grace, "epic", "show", "magic-login")
	if got["body"] != "from the CLI" || got["title"] != "Anmeldung" || len(got["members"].([]any)) != 1 {
		t.Fatalf("grace sees %v", got)
	}
}

// fileSays rewrites the ticket file's lane and updated-at by hand, the state a
// checkout is left in when later lanes wrote only the ref.
func fileSays(t *testing.T, path, lane, updated string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(string(b), "\n") {
		switch {
		case strings.HasPrefix(line, "status:"):
			line = "status: " + lane
		case strings.HasPrefix(line, "updated-at:"):
			line = "updated-at: " + updated
		}
		lines = append(lines, line)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A file older than its ref shows the ref's lane, on the card and when the
// ticket is opened; a file newer than its ref shows its own. Every card
// carries the ticket's created and updated stamps.
func TestWebShowsTheNewerOfFileAndRef(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	clone := cloneWithRemotes(t, "origin")
	h := ticketIn(t, clone, "stale card")
	if out, err := runCLI(t, clone, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	if out, err := runCLI(t, clone, "move", h, "--to", "signoff", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	flushRefs()

	src := webSrc(t, clone)
	tk, err := src.s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	h2 := (&web.Server{Source: src}).Handler()
	lanes := func() (string, string, web.Ticket) {
		var loose []web.Ticket
		webGet(t, h2, "/api/unassigned", &loose)
		if len(loose) != 1 {
			t.Fatalf("unassigned = %+v; want the one ticket", loose)
		}
		d, err := src.Detail(tk.ID)
		if err != nil {
			t.Fatal(err)
		}
		if behind, _ := d["behind-ref"].(bool); loose[0].BehindRef != behind {
			t.Errorf("behind_ref: card %v, detail %v; want the same", loose[0].BehindRef, behind)
		}
		return loose[0].Lane, fmt.Sprint(d["status"]), loose[0]
	}

	fileSays(t, tk.Path, "in-progress", "2026-09-10T08:00:00Z")
	if c, d, card := lanes(); c != "signoff" || d != "signoff" || !card.BehindRef {
		t.Errorf("file older than its ref: card %q, detail %q, behind_ref %v; want signoff from the ref, marked", c, d, card.BehindRef)
	}

	fileSays(t, tk.Path, "in-progress", "2099-01-01T00:00:00Z")
	c, d, card := lanes()
	if c != "in-progress" || d != "in-progress" || card.BehindRef {
		t.Errorf("file newer than its ref: card %q, detail %q, behind_ref %v; want in-progress from the file, unmarked", c, d, card.BehindRef)
	}
	if card.CreatedAt.IsZero() || !card.CreatedAt.Equal(tk.CreatedAt) {
		t.Errorf("card created_at = %v; want %v", card.CreatedAt, tk.CreatedAt)
	}
	if want := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC); !card.UpdatedAt.Equal(want) {
		t.Errorf("card updated_at = %v; want %v", card.UpdatedAt, want)
	}
}

// An epic counts the tickets waiting in signoff apart from the ones done: a
// person still has to accept them.
func TestWebCountsSignoffApartFromDone(t *testing.T) {
	ada, _ := twoBoards(t)
	a := createTicket(t, ada, "Waiting for acceptance")
	b := createTicket(t, ada, "Not started")
	jsonOf(t, ada, "epic", "create", "checkout")
	jsonOf(t, ada, "epic", "add", "checkout", a, b)
	if out, err := runAndSend(t, ada, "pull", a); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "move", a, "--to", "signoff", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}

	src := webSrc(t, ada)
	var epics []web.Epic
	webGet(t, (&web.Server{Source: src}).Handler(), "/api/epics", &epics)
	if len(epics) != 1 || epics[0].Signoff != 1 || epics[0].Done != 0 || epics[0].Total != 2 {
		t.Fatalf("epics = %+v; want 1 in signoff, 0 done, of 2", epics)
	}
}

// The page closes and reopens an epic through the calls 'jaira epic close'
// and 'jaira epic reopen' make: a close with an unfinished ticket and a drop
// into a closed epic each answer 409 until the page sends force, and the
// forced drop leaves the epic closed.
func TestWebClosesReopensAndForcesIntoAClosedEpic(t *testing.T) {
	ada, _ := twoBoards(t)
	a := createTicket(t, ada, "Login form")
	b := createTicket(t, ada, "Straggler")
	jsonOf(t, ada, "epic", "create", "magic-login", a)

	src := webSrc(t, ada)
	h := (&web.Server{Source: src, Push: src.push}).Handler()
	if w := webDo(t, h, "POST", "/api/epics/magic-login/close", ""); w.Code != http.StatusConflict {
		t.Fatalf("close with an open ticket: %d %s; want 409", w.Code, w.Body)
	}
	if w := webDo(t, h, "POST", "/api/epics/magic-login/close", `{"force":true}`); w.Code != 200 {
		t.Fatalf("forced close: %d %s", w.Code, w.Body)
	}
	var epics []web.Epic
	webGet(t, h, "/api/epics", &epics)
	if len(epics) != 1 || !epics[0].Closed {
		t.Fatalf("after close: %+v; want the epic, closed", epics)
	}

	if w := webDo(t, h, "POST", "/api/epics/magic-login/tickets", `{"id":"`+b+`"}`); w.Code != http.StatusConflict {
		t.Fatalf("drop into a closed epic: %d %s; want 409", w.Code, w.Body)
	}
	if w := webDo(t, h, "POST", "/api/epics/magic-login/tickets", `{"id":"`+b+`","force":true}`); w.Code != 200 {
		t.Fatalf("confirmed drop: %d %s", w.Code, w.Body)
	}
	webGet(t, h, "/api/epics", &epics)
	if !epics[0].Closed || len(epics[0].Tickets) != 2 {
		t.Fatalf("after the confirmed drop: %+v; want two tickets and still closed", epics[0])
	}

	if w := webDo(t, h, "POST", "/api/epics/magic-login/reopen", ""); w.Code != 200 {
		t.Fatalf("reopen: %d %s", w.Code, w.Body)
	}
	webGet(t, h, "/api/epics", &epics)
	if epics[0].Closed {
		t.Fatal("still closed after reopen")
	}
	if got := jsonOf(t, ada, "epic", "show", "magic-login"); got["closed"] != false {
		t.Errorf("the CLI reads %v; want it open", got["closed"])
	}
	if w := webDo(t, h, "POST", "/api/epics/no-such/close", ""); w.Code != http.StatusNotFound {
		t.Errorf("unknown epic: %d %s", w.Code, w.Body)
	}
}

// The page reads an epic's keys with the link it may open, puts a key on and
// takes one off through the edit the CLI makes, and refuses a link that is no
// http one. A URL a person wrote by hand that is no link stays text.
func TestWebEditsAnEpicsExternalKeys(t *testing.T) {
	ada, _ := twoBoards(t)
	a := createTicket(t, ada, "Login form")
	jsonOf(t, ada, "epic", "create", "login", a, "--external", "OLD-1")

	src := webSrc(t, ada)
	h := (&web.Server{Source: src, Push: src.push}).Handler()
	edit := `{"add_external":["JIRA-1 https://jira.example/browse/JIRA-1"],"drop_external":["old-1"]}`
	if w := webDo(t, h, "PATCH", "/api/epics/login", edit); w.Code != 200 {
		t.Fatalf("edit: %d %s", w.Code, w.Body)
	}
	var epics []web.Epic
	webGet(t, h, "/api/epics", &epics)
	want := web.External{Key: "JIRA-1", URL: "https://jira.example/browse/JIRA-1", Link: "https://jira.example/browse/JIRA-1"}
	if x := epics[0].External; len(x) != 1 || x[0] != want {
		t.Fatalf("external after the edit = %+v; want %+v", x, want)
	}
	if w := webDo(t, h, "PATCH", "/api/epics/login", `{"add_external":["X-1 javascript:alert(1)"]}`); w.Code != http.StatusBadRequest {
		t.Fatalf("a javascript: link: %d %s; want 400", w.Code, w.Body)
	}

	// A hand-written line whose URL is no link reaches the page without one.
	e, err := epic.Load(epicRefs(), "login")
	if err != nil {
		t.Fatal(err)
	}
	hand := strings.Replace(string(e.Bytes()), "  - JIRA-1 https://jira.example/browse/JIRA-1", "  - JIRA-1 javascript:alert(1)", 1)
	if err := epicRefs().RecordEpic("login", []byte(hand)); err != nil {
		t.Fatal(err)
	}
	epics = nil
	webGet(t, h, "/api/epics", &epics)
	if x := epics[0].External; len(x) != 1 || x[0].Link != "" || x[0].URL != "javascript:alert(1)" {
		t.Fatalf("a hand-written non-link = %+v; want it as text without a link", x)
	}
}

// A page left open for hours writes as the person the board names now: an
// alias that arrived after the server started is what its next write uses,
// in the store and in the ref syncer alike.
func TestWebWritesUnderTheNameThePeopleListGivesNow(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _ := twoBoards(t)
	src := webSrc(t, ada)
	h := (&web.Server{Source: src, Push: src.push}).Handler()
	if src.s.Actor != "ada" {
		t.Fatalf("before the alias the page acts as %q, want ada", src.s.Actor)
	}

	if out, err := runCLI(t, ada, "people", "alias", "Ada Lovelace", "ada"); err != nil {
		t.Fatalf("alias: %v\n%s", err, out)
	}
	if w := webDo(t, h, "POST", "/api/epics", `{"name":"later"}`); w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if src.s.Actor != "Ada Lovelace" || src.y.Actor != "Ada Lovelace" {
		t.Errorf("after the alias the page writes as store %q, syncer %q; want Ada Lovelace for both", src.s.Actor, src.y.Actor)
	}
	if author := gitOut(t, ada, "log", "-1", "--format=%an", "refs/jaira/epics/later"); strings.TrimSpace(author) != "Ada Lovelace" {
		t.Errorf("the epic's ref commit is authored by %q, want Ada Lovelace", author)
	}
}

// A card without a current file carries the version a move of it names.
func TestWebCardOnARefCarriesItsVersion(t *testing.T) {
	for _, place := range []string{"ref", "behind", "file"} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "in-progress", "ada", false)
			var board web.Board
			webGet(t, d.b.h, strings.TrimSuffix(d.b.base, "/tickets")+"/board", &board)
			want := any(nil)
			if place != "file" {
				want = d.shown()["version"]
			}
			if cards := board.Tickets["in-progress"]; len(cards) != 1 || cards[0]["version"] != want {
				t.Errorf("cards %v; want version %v", cards, want)
			}
		})
	}
}

// A hand edit somebody sent changes the ref under the updated-at it had.
func TestWebScanSeesAHandEditOnARef(t *testing.T) {
	d := newDecidable(t, "ref", "in-progress", "ada", false)
	w := webSrc(t, d.ada)
	before, err := w.Scan()
	if err != nil {
		t.Fatal(err)
	}
	raw, lease, err := w.y.Repo.Read(d.id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.y.Repo.Write(d.id, append(raw, "by hand\n"...), lease); err != nil {
		t.Fatal(err)
	}
	after, err := w.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if after.Fingerprint == before.Fingerprint {
		t.Error("the edit went unseen")
	}
}

// bugsLanes fills dir with the lanes of a second board: found, done (which is
// not its terminal lane) and fixed.
func bugsLanes(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"found.md": "---\nid: found\nname: Found\n---\n",
		"done.md":  "---\nid: done\nname: Checking\n---\n",
		"fixed.md": "---\nid: fixed\nname: Fixed\nterminal: true\n---\n",
		"order":    "found\ndone\nfixed\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
