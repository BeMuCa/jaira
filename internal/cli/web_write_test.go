package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// writeBoard is a local board with a web hub in front of it: the writes the
// page makes, answered by the handler a browser talks to.
type writeBoard struct {
	t    *testing.T
	dir  string
	h    http.Handler
	base string
}

func newWriteBoard(t *testing.T) *writeBoard {
	t.Helper()
	root := t.TempDir()
	t.Setenv("JAIRA_USER", "ada")
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(root, "no-lanes"))
	dir := filepath.Join(root, "board")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, dir, "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	return hubOver(t, dir)
}

// hubOver serves the board at dir the way 'jaira web' does.
func hubOver(t *testing.T, dir string) *writeBoard {
	t.Helper()
	hub := webHubFor(dir)
	t.Cleanup(hub.Close)
	hub.Reconcile()
	h := hub.Handler()
	var repos []web.RepoInfo
	webGet(t, h, "/api/repos", &repos)
	if len(repos) != 1 || repos[0].Error != "" {
		t.Fatalf("repos = %+v", repos)
	}
	return &writeBoard{t: t, dir: dir, h: h, base: "/api/repos/" + repos[0].Key + "/tickets"}
}

// call makes one write and decodes the answer.
func (b *writeBoard) call(method, path, body string) (int, map[string]any) {
	b.t.Helper()
	w := webDo(b.t, b.h, method, b.base+path, body)
	var got map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	return w.Code, got
}

func (b *writeBoard) want(code int, method, path, body string) map[string]any {
	b.t.Helper()
	got, ans := b.call(method, path, body)
	if got != code {
		b.t.Fatalf("%s %s %s = %d %v; want %d", method, path, body, got, ans, code)
	}
	return ans
}

func quote(s string) string { j, _ := json.Marshal(s); return string(j) }

func (b *writeBoard) create(title string) string {
	b.t.Helper()
	return b.want(200, "POST", "", `{"title":`+quote(title)+`,"goal":"g","context":"c","dod":["first","second"],"assignee":"ada"}`)["id"].(string)
}

func TestWebCreatesAndPatchesATicket(t *testing.T) {
	b := newWriteBoard(t)
	ans := b.want(200, "POST", "", `{"title":"Login form","goal":"sign in","context":"why","dod":["works","tested"],"tags":["My UI","backend"],"assignee":"ada","lane":"todo"}`)
	id := ans["id"].(string)
	if ans["title"] != "Login form" || ans["status"] != "todo" || ans["assignee"] != "ada" || ans["ready"] != true {
		t.Fatalf("created = %v", ans)
	}
	if tags := fmt.Sprint(ans["tags"]); tags != "[my-ui backend]" {
		t.Errorf("tags = %s; want them normalised", tags)
	}
	// A new tag name gets a colour line in .jaira/tags, as 'jaira tag' gives.
	reg, err := tag.Load(b.dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := reg.Colour("my-ui"); !ok {
		t.Error("the new tag has no colour in .jaira/tags")
	}
	if got := jsonCLI(t, b.dir, "show", id); got["title"] != "Login form" {
		t.Errorf("the CLI reads %v", got["title"])
	}

	ans = b.want(200, "PATCH", "/"+id, `{"goal":"new goal","waiting_on":"the vendor","tier":"strong","mode":"conversational","assignee":"ada"}`)
	if ans["goal"] != "new goal" || ans["blocked_reason"] != "the vendor" || ans["model_tier"] != "strong" || ans["mode"] != "conversational" {
		t.Errorf("patched = %v", ans)
	}
	ans = b.want(200, "PATCH", "/"+id, `{"body":"# Login form\n\nfree text\n"}`)
	if !strings.Contains(fmt.Sprint(ans["body"]), "free text") {
		t.Errorf("body = %v", ans["body"])
	}

	// Refused: the lane, the id, an approval; an unknown field; a mode out of
	// the closed set; nothing to change; a missing title on create.
	for _, body := range []string{`{"status":"done"}`, `{"id":"x"}`, `{"approved":"me"}`, `{"nope":1}`, `{"mode":"loud"}`, `{}`, `[]`} {
		b.want(400, "PATCH", "/"+id, body)
	}
	b.want(400, "POST", "", `{"goal":"no title"}`)
	b.want(400, "POST", "", `{"title":"x","lane":"no-such-lane"}`)
	b.want(400, "POST", "", `{"title":"x","tags":["front/end"]}`)
	b.want(404, "PATCH", "/ZZZZZZ", `{"goal":"x"}`)
	b.want(400, "POST", "", ``)
	if w := webDo(t, b.h, "PATCH", b.base+"/"+id, strings.Repeat("x", 2<<20)); w.Code != 400 {
		t.Errorf("a 2 MiB body = %d; want 400", w.Code)
	}
}

func TestWebNotesChecklistsAndTags(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Checklists")

	ans := b.want(200, "POST", "/"+id+"/notes", `{"text":"  tried X, it failed  "}`)
	if !strings.Contains(fmt.Sprint(ans["body"]), "tried X, it failed") {
		t.Errorf("body = %v", ans["body"])
	}
	b.want(400, "POST", "/"+id+"/notes", `{"text":"   "}`)

	ans = b.want(200, "PATCH", "/"+id+"/dod/1", `{"state":"done","proof":"web_write_test.go:1"}`)
	if got := fmt.Sprint(ans["dod_items"]); !strings.Contains(got, "web_write_test.go:1") {
		t.Errorf("dod_items = %s", got)
	}
	b.want(200, "PATCH", "/"+id+"/dod/2", `{"state":"doing","text":"second, reworded"}`)
	b.want(200, "PATCH", "/"+id+"/dod/2", `{"state":"superseded"}`)
	b.want(409, "PATCH", "/"+id+"/dod/9", `{"state":"done"}`)
	b.want(400, "PATCH", "/"+id+"/dod/0", `{"state":"done"}`)
	b.want(400, "PATCH", "/"+id+"/dod/x", `{"state":"done"}`)
	b.want(400, "PATCH", "/"+id+"/dod/1", `{"state":"finished"}`)
	b.want(400, "PATCH", "/"+id+"/dod/1", `{"section":"later","state":"done"}`)
	b.want(400, "PATCH", "/"+id+"/dod/1", `{}`)

	ans = b.want(200, "POST", "/"+id+"/dod", `{"section":"plan","items":["read it","write it"]}`)
	if got := fmt.Sprint(ans["plan_items"]); !strings.Contains(got, "write it") {
		t.Errorf("plan_items = %s", got)
	}
	b.want(200, "POST", "/"+id+"/dod", `{"section":"after-done","items":["upload it"]}`)
	b.want(200, "PATCH", "/"+id+"/dod/1", `{"section":"plan","state":"done"}`)
	b.want(400, "POST", "/"+id+"/dod", `{"items":["  "]}`)
	b.want(400, "POST", "/"+id+"/dod", `{"items":[]}`)

	ans = b.want(200, "POST", "/"+id+"/tags", `{"add":["ui","UI Kit"]}`)
	if got := fmt.Sprint(ans["tags"]); got != "[ui ui-kit]" {
		t.Errorf("tags = %s", got)
	}
	ans = b.want(200, "POST", "/"+id+"/tags", `{"remove":["ui"]}`)
	if got := fmt.Sprint(ans["tags"]); got != "[ui-kit]" {
		t.Errorf("tags after remove = %s", got)
	}
	b.want(400, "POST", "/"+id+"/tags", `{"add":["front/end"]}`)
	b.want(400, "POST", "/"+id+"/tags", `{}`)
}

// A ticket in several milestones keeps the others when one is named, and a
// milestone nobody made is a 404.
func TestWebPutsATicketIntoMilestones(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Milestoned")
	for _, name := range []string{"round-one", "round-two"} {
		if out, err := runCLI(t, b.dir, "milestone", "create", name); err != nil {
			t.Fatalf("milestone create: %v\n%s", err, out)
		}
	}
	b.want(200, "POST", "/"+id+"/milestones", `{"add":["round-one","round-two"]}`)
	b.want(200, "POST", "/"+id+"/milestones", `{"remove":["round-one"]}`)
	ls := jsonCLI(t, b.dir, "milestone", "ls")
	got := map[string]int{}
	for _, m := range ls["milestones"].([]any) {
		m := m.(map[string]any)
		got[m["name"].(string)] = int(m["count"].(float64))
	}
	if got["round-one"] != 0 || got["round-two"] != 1 {
		t.Errorf("milestone counts = %v; want round-two to keep the ticket", got)
	}
	b.want(404, "POST", "/"+id+"/milestones", `{"add":["no-such"]}`)
	b.want(400, "POST", "/"+id+"/milestones", `{"add":["no/such"]}`)
	b.want(400, "POST", "/"+id+"/milestones", `{}`)
}

func TestWebClaimsAndReleases(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Claimed")
	claimedBy := func() string {
		s, _ := ticket.At(b.dir)
		tk, err := s.Load(id)
		if err != nil {
			t.Fatal(err)
		}
		return tk.ClaimedBy
	}
	b.want(200, "POST", "/"+id+"/claim", ``)
	if got := claimedBy(); got != "web:ada" {
		t.Errorf("claimed_by = %q", got)
	}
	// Someone else holds it live: the page does not steal it, and cannot
	// release it.
	if out, err := runCLI(t, b.dir, "claim", id, "--session", "agent-7", "--steal"); err != nil {
		t.Fatalf("claim: %v\n%s", err, out)
	}
	b.want(409, "POST", "/"+id+"/claim", ``)
	b.want(409, "POST", "/"+id+"/release", ``)
	if out, err := runCLI(t, b.dir, "claim", id, "--release", "--session", "agent-7"); err != nil {
		t.Fatalf("release: %v\n%s", err, out)
	}
	b.want(200, "POST", "/"+id+"/claim", ``)
	b.want(200, "POST", "/"+id+"/release", ``)
	if got := claimedBy(); got != "" {
		t.Errorf("claimed_by after release = %q", got)
	}
}

// Rejecting, archiving, restoring, filing in the logbook and deleting: each
// refusal is the CLI's, as 409 or 400.
func TestWebFilesAndRemovesATicket(t *testing.T) {
	b := newWriteBoard(t)
	a, r, l, d := b.create("Archived"), b.create("Rejected"), b.create("Logged"), b.create("Deleted")

	b.want(400, "POST", "/"+r+"/reject", `{}`)
	b.want(400, "POST", "/"+r+"/reject", `{"why":"  "}`)
	b.want(400, "POST", "/"+r+"/reject", `{"why":"no","kind":"later"}`)
	b.want(400, "POST", "/"+r+"/reject", `{"why":"no","kind":"obsolete","duplicate_of":"`+a+`"}`)
	b.want(404, "POST", "/"+r+"/reject", `{"why":"dup","duplicate_of":"ZZZZZZ"}`)
	b.want(400, "POST", "/"+r+"/reject", `{"why":"dup","duplicate_of":"`+r+`"}`)
	ans := b.want(200, "POST", "/"+r+"/reject", `{"why":"  not  needed\n "}`)
	if rej, _ := ans["rejected"].(map[string]any); rej["kind"] != "wontfix" || rej["why"] != "not needed" {
		t.Errorf("rejected = %v", ans["rejected"])
	}
	b.want(409, "POST", "/"+r+"/reject", `{"why":"again"}`)

	b.want(200, "POST", "/"+a+"/archive", ``)
	if out, err := runCLI(t, b.dir, "archive"); err != nil || !strings.Contains(out, ticket.Handle(a)) && !strings.Contains(out, "2 archived") {
		t.Errorf("archive listing: %v\n%s", err, out)
	}
	b.want(404, "POST", "/ZZZZZZ/restore", ``)
	b.want(409, "POST", "/"+l+"/restore", ``)
	b.want(200, "POST", "/"+a+"/restore", ``)
	b.want(200, "POST", "/"+r+"/restore", ``)

	// not in the terminal lane
	b.want(409, "POST", "/"+l+"/logbook", ``)
	if out, err := runCLI(t, b.dir, "move", l, "--to", "done", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	b.want(200, "POST", "/"+l+"/logbook", ``)

	b.want(409, "DELETE", "/"+d, `{"confirm":"nope"}`)
	b.want(400, "DELETE", "/"+d, ``)
	ans = b.want(200, "DELETE", "/"+d, `{"confirm":"`+strings.ToLower(ticket.Handle(d))+`"}`)
	if ans["deleted"] != true {
		t.Errorf("delete answered %v", ans)
	}
	b.want(404, "DELETE", "/"+d, `{"confirm":"`+ticket.Handle(d)+`"}`)

	// a ticket another one waits on is not deleted without force
	blocker := b.create("Blocker")
	waiter := b.create("Waiter")
	if out, err := runCLI(t, b.dir, "set", waiter, "blocked-by="+blocker); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	b.want(409, "DELETE", "/"+blocker, `{"confirm":"`+ticket.Handle(blocker)+`"}`)
}

// A ticket whose lane this installation lacks is read-only, on the page as in
// the CLI.
func TestWebRefusesWritesToAnUnknownLane(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Lost lane")
	s, err := ticket.At(b.dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Mutate(id, func(t *ticket.Ticket) error { return t.Doc().SetScalar(ticket.FieldStatus, "gone") }); err != nil {
		t.Fatal(err)
	}
	b.want(409, "PATCH", "/"+id, `{"goal":"x"}`)
	b.want(409, "PATCH", "/"+id+"/dod/1", `{"state":"done"}`)
	b.want(409, "POST", "/"+id+"/tags", `{"add":["x"]}`)
	if out, err := runCLI(t, b.dir, "set", id, "goal=x"); err == nil {
		t.Errorf("the CLI wrote it:\n%s", out)
	}
}

// A ticket on its ref only has no file to write, and a file behind its ref
// would overwrite it: both are 409.
func TestWebRefusesARefOnlyAndAStaleTicket(t *testing.T) {
	ada, _ := twoBoards(t)
	id := createTicket(t, ada, "On the ref")
	b := hubOver(t, ada)
	b.want(409, "PATCH", "/"+id, `{"goal":"x"}`)
	b.want(409, "POST", "/"+id+"/notes", `{"text":"x"}`)
	b.want(409, "POST", "/"+id+"/archive", ``)

	clone, h, _, _ := staleOnDisk(t)
	s := hubOver(t, clone)
	s.want(409, "POST", "/"+h+"/notes", `{"text":"lost"}`)
	s.want(409, "PATCH", "/"+h, `{"goal":"lost"}`)
}

// Rejecting a ticket nobody pulled writes it to its ref, as the CLI does.
func TestWebRejectsARefOnlyTicketOnItsRef(t *testing.T) {
	ada, grace := twoBoards(t)
	id := createTicket(t, ada, "Only a ref")
	b := hubOver(t, ada)
	b.want(200, "POST", "/"+id+"/reject", `{"why":"nobody needs it"}`)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("fetch: %v\n%s", err, out)
	}
	if got := jsonCLI(t, grace, "show", id); got["rejected"] == nil {
		t.Errorf("grace sees %v; want it rejected", got)
	}
}

// What a ticket file cannot hold is refused by one check, whichever way the
// text arrives: the same texts through the CLI and through the page, for every
// text a write takes.
func TestEveryWriteRefusesWhatATicketFileCannotHold(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Texts")
	bad := []string{"a\x00b", "a\x01b", "a\x07b", "a\x1bb", "a\x7fb", "a\u0085b"}
	good := []string{"plain", "tab\there", "two\nlines", "crlf\r\nline", "umlaut äöü ß", "quote \" ' #"}

	type surface struct {
		name string
		web  func(text string) (method, path, body string)
		cli  func(text string) []string
	}
	surfaces := []surface{
		{"title", func(x string) (string, string, string) { return "POST", "", `{"title":` + quote(x) + `}` },
			func(x string) []string { return []string{"create", x} }},
		{"goal", func(x string) (string, string, string) { return "PATCH", "/" + id, `{"goal":` + quote(x) + `}` },
			func(x string) []string { return []string{"set", id, "goal=" + x} }},
		{"context", func(x string) (string, string, string) { return "PATCH", "/" + id, `{"context":` + quote(x) + `}` },
			func(x string) []string { return []string{"set", id, "context=" + x} }},
		{"body", func(x string) (string, string, string) {
			return "PATCH", "/" + id, `{"body":` + quote("# t\n"+x+"\n") + `}`
		},
			nil},
		{"note", func(x string) (string, string, string) {
			return "POST", "/" + id + "/notes", `{"text":` + quote(x) + `}`
		},
			func(x string) []string { return []string{"note", id, x} }},
		{"dod text", func(x string) (string, string, string) {
			return "POST", "/" + id + "/dod", `{"items":[` + quote(x) + `]}`
		},
			func(x string) []string { return []string{"dod", id, "--add", x} }},
		{"item reword", func(x string) (string, string, string) {
			return "PATCH", "/" + id + "/dod/1", `{"text":` + quote(x) + `}`
		},
			func(x string) []string { return []string{"dod", id, "1", "--text", x} }},
		{"proof", func(x string) (string, string, string) {
			return "PATCH", "/" + id + "/dod/1", `{"proof":` + quote(x) + `}`
		},
			func(x string) []string { return []string{"dod", id, "1", "--proof", x} }},
		{"reject why", func(x string) (string, string, string) {
			return "POST", "/" + id + "/reject", `{"why":` + quote(x) + `}`
		},
			func(x string) []string { return []string{"reject", id, "--why", x, "--force"} }},
	}
	for _, sf := range surfaces {
		for _, text := range bad {
			m, p, body := sf.web(text)
			if code, ans := b.call(m, p, body); code != 400 || !strings.Contains(fmt.Sprint(ans["error"]), "cannot hold") {
				t.Errorf("web %s %q = %d %v; want 400 naming what a ticket file cannot hold", sf.name, text, code, ans)
			}
			if sf.cli == nil {
				continue
			}
			out, err := runCLI(t, b.dir, sf.cli(text)...)
			if err == nil || !strings.Contains(err.Error(), "cannot hold") {
				t.Errorf("cli %s %q = %v\n%s; want the same refusal", sf.name, text, err, out)
			}
		}
	}
	// nothing was written by any of them, and the texts a file can hold go in
	// (reject last: it takes the ticket off the board)
	for _, sf := range surfaces[:len(surfaces)-1] {
		for _, text := range good {
			m, p, body := sf.web(text)
			if code, ans := b.call(m, p, body); code != 200 {
				t.Errorf("web %s %q = %d %v; want it written", sf.name, text, code, ans)
			}
		}
	}
	if got := jsonCLI(t, b.dir, "show", id); got["context"] != "quote \" ' #" {
		t.Errorf("context = %q", got["context"])
	}
}

// A page write and a command write to one ticket at the same moment both land:
// the store lock orders them. Run under -race.
func TestAWebWriteAndACLIWriteToOneTicketBothLand(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Contended")
	s, err := ticket.At(b.dir)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	const n = 8
	for i := range n {
		wg.Add(2)
		go func() {
			defer wg.Done()
			w := webDo(t, b.h, "POST", b.base+"/"+id+"/notes", fmt.Sprintf(`{"text":"web %d"}`, i))
			if w.Code != 200 {
				t.Errorf("web note %d: %d %s", i, w.Code, w.Body)
			}
		}()
		go func() {
			defer wg.Done()
			// a store of its own, as a command in another process has
			other, err := ticket.At(b.dir)
			if err != nil {
				t.Error(err)
				return
			}
			if _, err := other.Mutate(id, func(tk *ticket.Ticket) error {
				return ticket.AppendNote(tk.Doc(), fmt.Sprintf("direct %d", i), tk.UpdatedAt, "bot")
			}); err != nil {
				t.Errorf("direct note %d: %v", i, err)
			}
		}()
	}
	wg.Wait()
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	notes := ticket.Notes(tk.Body)
	if len(notes) != 2*n {
		t.Fatalf("%d notes landed, want %d", len(notes), 2*n)
	}
}

func TestWriteEndpointsAnswer404WithoutAWriter(t *testing.T) {
	hub := &web.Hub{Roots: func() []string { return nil }, Version: "1"}
	h := hub.Handler()
	r := httptest.NewRequest("POST", "/api/repos/none/tickets", strings.NewReader(`{"title":"x"}`))
	r.Host = "127.0.0.1:1"
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 404 {
		t.Errorf("POST to an unknown repository = %d", w.Code)
	}
}
