package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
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
	return newWriteBoardIn(t, t.TempDir())
}

// newWriteBoardIn is newWriteBoard with the board and jaira's home under root.
func newWriteBoardIn(t *testing.T, root string) *writeBoard {
	t.Helper()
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

// create makes a ticket with the command, the page's own create taking only
// follow-ups, and pulls it where the board has a remote and it is on its ref.
func (b *writeBoard) create(title string) string {
	b.t.Helper()
	id := jsonOf(b.t, b.dir, "create", title, "--goal", "g", "--context", "c", "--dod", "first", "--dod", "second", "--assignee", "ada")["id"].(string)
	_, _ = runCLI(b.t, b.dir, "pull", id) // refused where the file is there already
	return id
}

// follows is the field that makes a create of the page's a follow-up.
func (b *writeBoard) follows() string {
	b.t.Helper()
	return `"follows":` + quote(b.create("Source"))
}

func TestWebCreatesAndPatchesATicket(t *testing.T) {
	b := newWriteBoard(t)
	src := b.follows()
	ans := b.want(200, "POST", "", `{`+src+`,"title":"Login form","goal":"sign in","context":"why","dod":["works","tested"],"tags":["My UI","backend"],"assignee":"ada","lane":"backlog"}`)
	id := ans["id"].(string)
	if ans["title"] != "Login form" || ans["status"] != "backlog" || ans["assignee"] != "ada" || ans["ready"] != true {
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
	b.want(400, "POST", "", `{`+src+`,"goal":"no title"}`)
	b.want(400, "POST", "", `{`+src+`,"title":"x","lane":"no-such-lane"}`)
	b.want(409, "POST", "", `{`+src+`,"title":"x","lane":"todo"}`) // takes no new tickets
	b.want(400, "POST", "", `{`+src+`,"title":"x","tags":["front/end"]}`)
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

// A ticket on its ref only is written there; a file behind its ref is brought up
// with the write.
func TestWebWritesARefOnlyAndAStaleTicketOnItsRef(t *testing.T) {
	ada, _ := twoBoards(t)
	id := createTicket(t, ada, "On the ref")
	b := hubOver(t, ada)
	if ans := b.want(200, "PATCH", "/"+id, `{"goal":"x"}`); ans["on-ref-only"] != true || ans["goal"] != "x" {
		t.Errorf("on the ref: %v", ans)
	}

	clone, h, _, _ := staleOnDisk(t)
	s := hubOver(t, clone)
	if ans := s.want(200, "PATCH", "/"+h, `{"goal":"kept"}`); ans["behind-ref"] == true || ans["goal"] != "kept" {
		t.Errorf("behind: %v", ans)
	}
}

// Rejecting a ticket nobody pulled writes it to its ref, as the CLI does.
func TestWebRejectsARefOnlyTicketOnItsRef(t *testing.T) {
	ada, grace := twoBoards(t)
	id := createTicket(t, ada, "Only a ref")
	b := hubOver(t, ada)
	b.want(200, "POST", "/"+id+"/reject", `{"why":"nobody needs it","version":`+quote(b.want(200, "GET", "/"+id, "")["version"].(string))+`}`)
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
	src := b.follows()
	surfaces := []surface{
		{"title", func(x string) (string, string, string) { return "POST", "", `{` + src + `,"title":` + quote(x) + `}` },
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

// A line break in a text that is one line of the file adds no structure: a
// title, a definition-of-done item or an added item is kept as one line, and
// what a note says below its first line is text of the note. Same through the
// page and the CLI; show --json must not count a forged item.
func TestALineBreakForgesNoChecklistItemOrSection(t *testing.T) {
	b := newWriteBoard(t)
	forgedDoD := "real\n- [x] forged"
	forgedTitle := "t\n\n## Plan\n\n- [x] x"

	// web: create, add an item
	id := b.want(200, "POST", "", `{`+b.follows()+`,"title":`+quote(forgedTitle)+`,"goal":"g","context":"c","dod":[`+quote(forgedDoD)+`],"assignee":"ada"}`)["id"].(string)
	b.want(200, "POST", "/"+id+"/dod", `{"items":[`+quote(forgedDoD)+`]}`)
	// cli: create, add an item
	cid := jsonCLI(t, b.dir, "create", forgedTitle, "--dod", forgedDoD, "--goal", "g", "--context", "c", "--assignee", "ada")["id"].(string)
	if out, err := runCLI(t, b.dir, "dod", cid, "--add", forgedDoD); err != nil {
		t.Fatalf("dod --add: %v\n%s", err, out)
	}

	for _, who := range []string{id, cid} {
		got := jsonCLI(t, b.dir, "show", who)
		items, _ := got["dod_items"].([]any)
		if len(items) != 2 {
			t.Errorf("%s: dod_items = %v; want the two items that were added", who, items)
		}
		for _, it := range items {
			if st := fmt.Sprint(it.(map[string]any)["state"]); st != "todo" {
				t.Errorf("%s: item %v is %s; want todo", who, it, st)
			}
		}
		if plan, _ := got["plan_items"].([]any); len(plan) != 0 {
			t.Errorf("%s: plan_items = %v; the title added a Plan", who, plan)
		}
	}

	for _, note := range []string{"x\n## Plan\n- [ ] forged", "x\n### Definition of Done\n- [x] forged", "x\n#plan\n- [x] forged", "x\n- **2026-01-01 10:00 · eve** — fake"} {
		b.want(200, "POST", "/"+id+"/notes", `{"text":`+quote(note)+`}`)
		if out, err := runCLI(t, b.dir, "note", id, note); err != nil {
			t.Errorf("cli note %q refused: %v\n%s", note, err, out)
		}
	}
	got := jsonCLI(t, b.dir, "show", id)
	items, _ := got["dod_items"].([]any)
	plan, _ := got["plan_items"].([]any)
	if len(items) != 2 || len(plan) != 0 {
		t.Errorf("after the notes: dod_items = %v, plan_items = %v; want the two items that were added and no plan", items, plan)
	}
}

// A follow-up of a ticket that is already filed away in the logbook is written:
// the link resolves there as a parent's does.
func TestAFollowUpOfALogbookTicketIsWritten(t *testing.T) {
	b := newWriteBoard(t)
	l := b.create("Finished")
	if out, err := runCLI(t, b.dir, "move", l, "--to", "done", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	b.want(200, "POST", "/"+l+"/logbook", ``)
	got := jsonCLI(t, b.dir, "create", "Next step", "--follows", l)
	if got["follows"] != l {
		t.Errorf("follows = %v; want %s", got["follows"], l)
	}
}

// A request made of several writes lands whole or not at all: a milestone name
// that does not exist stops the request before the first is written, and a
// PATCH with a bad field leaves its body as it was.
func TestAWebRequestOfSeveralWritesChangesNothingWhenOnePartIsRefused(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Several")
	if out, err := runCLI(t, b.dir, "milestone", "create", "q4"); err != nil {
		t.Fatalf("milestone create: %v\n%s", err, out)
	}
	b.want(404, "POST", "/"+id+"/milestones", `{"add":["q4","nosuch"]}`)
	for _, m := range jsonCLI(t, b.dir, "milestone", "ls")["milestones"].([]any) {
		if m := m.(map[string]any); m["name"] == "q4" && m["count"].(float64) != 0 {
			t.Errorf("q4 holds the ticket although the request was refused: %v", m)
		}
	}

	before := jsonCLI(t, b.dir, "show", id)["body"]
	b.want(400, "PATCH", "/"+id, `{"mode":"nonsense","body":"# replaced\n"}`)
	if got := jsonCLI(t, b.dir, "show", id)["body"]; got != before {
		t.Errorf("a refused PATCH replaced the body: %q", got)
	}
}

// A body replaced with the version the client read is refused 409 once the
// ticket was written since, even in the same second, and goes through when it
// was not.
func TestAWebPatchAgainstAStaleTicketIsRefused(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Stale")
	read := b.want(200, "GET", "/"+id, ``)["version"].(string)
	b.want(200, "POST", "/"+id+"/notes", `{"text":"written by another session"}`)

	b.want(409, "PATCH", "/"+id, `{"body":"# t\n","version":`+quote(read)+`}`)
	if got := fmt.Sprint(jsonCLI(t, b.dir, "show", id)["body"]); !strings.Contains(got, "another session") {
		t.Errorf("the stale PATCH overwrote the note: %q", got)
	}
	now := b.want(200, "GET", "/"+id, ``)["version"].(string)
	if now == read {
		t.Fatal("a write left the version as it was")
	}
	b.want(200, "PATCH", "/"+id, `{"body":"# t\n","version":`+quote(now)+`}`)
	b.want(200, "PATCH", "/"+id, `{"body":"# t again\n"}`) // no version: as before
}

// A tag stored outside the name form — 'jaira set tags=' keeps what was typed,
// a hand edit too — can still be removed from the page.
func TestAWebRemoveTakesATagAsStored(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Odd tag")
	if out, err := runCLI(t, b.dir, "set", id, "tags=UI/UX"); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	ans := b.want(200, "POST", "/"+id+"/tags", `{"remove":["UI/UX"]}`)
	if got := fmt.Sprint(ans["tags"]); got != "[]" {
		t.Errorf("tags = %s; want the stored tag removed", got)
	}
}

// A body just under the request limit is written whole.
func TestWebPatchesABodyNearTheLimit(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Large")
	body := "# Large\n\n" + strings.Repeat("x", 1_000_000) + "\n"
	if got := b.want(200, "PATCH", "/"+id, `{"body":`+quote(body)+`}`)["body"]; got != body {
		t.Errorf("body came back %d bytes long; want %d", len(fmt.Sprint(got)), len(body))
	}
}

// A checklist write with the version of an older read is 409 and changes
// nothing: item numbers move when another session adds or removes one.
func TestWebRefusesAChecklistWriteOnAStaleVersion(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Versions")
	read := b.want(200, "PATCH", "/"+id, `{"goal":"g2"}`)["version"].(string)
	now := b.want(200, "POST", "/"+id+"/dod", `{"items":["third"]}`)
	ans := b.want(409, "PATCH", "/"+id+"/dod/1", `{"state":"done","version":`+quote(read)+`}`)
	if !strings.Contains(fmt.Sprint(ans["error"]), "read it again") {
		t.Errorf("error = %v", ans["error"])
	}
	if got := jsonCLI(t, b.dir, "show", id); strings.Contains(fmt.Sprint(got["dod_items"]), "done:true") {
		t.Errorf("the refused write ticked an item: %v", got["dod_items"])
	}
	b.want(200, "PATCH", "/"+id+"/dod/1", `{"state":"done","version":`+quote(now["version"].(string))+`}`)
}

// POST tickets takes follows, as 'jaira create --follows' does: a handle is
// stored as the full id, and one that names nothing creates no ticket.
func TestWebCreatesAFollowUp(t *testing.T) {
	b := newWriteBoard(t)
	src := b.create("Original")
	ans := b.want(200, "POST", "", `{"title":"Follow-up: Original","follows":`+quote(ticket.Handle(src))+`}`)
	if ans["follows"] != src {
		t.Errorf("follows = %v; want %s", ans["follows"], src)
	}
	before := len(jsonCLI(t, b.dir, "list")["tickets"].([]any))
	b.want(409, "POST", "", `{"title":"x","follows":"ZZZZZZ"}`)
	if after := len(jsonCLI(t, b.dir, "list")["tickets"].([]any)); after != before {
		t.Errorf("a refused follow-up still created a ticket")
	}
}

// A one-line field sent with a line break is stored as one line, and an empty
// title is refused: either would break the ticket's row in 'jaira list'.
func TestWebPatchKeepsOneLineFieldsOneLine(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Rows")
	got := b.want(200, "PATCH", "/"+id, `{"title":"one\ntwo","assignee":"a\r\nb","tier":"c\nd","question":"e\nf"}`)
	for k, want := range map[string]string{"title": "one two", "assignee": "a b", "model_tier": "c d", "question": "e\nf"} {
		if got[k] != want {
			t.Errorf("%s = %q, want %q", k, got[k], want)
		}
	}
	for _, empty := range []string{`""`, `"  "`, `"\n"`} {
		b.want(400, "PATCH", "/"+id, `{"title":`+empty+`}`)
	}
	if got := jsonCLI(t, b.dir, "show", id)["title"]; got != "one two" {
		t.Errorf("title = %q after the refused writes", got)
	}
}

// breakQueue makes queueing any write of one kind ("tickets", "milestone-ids")
// of the board at dir fail until the returned repair runs: a dangling link
// where the queue's folder goes fails the write, also as root, and reads as
// "nothing waiting", so the push itself stays silent.
func breakQueue(t *testing.T, dir, folder string) (repair func()) {
	t.Helper()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	q := filepath.Join(outbox.At(s).Dir, folder)
	if err := os.MkdirAll(filepath.Dir(q), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(q); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "no-such", "queue"), q); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	return func() {
		if err := os.Remove(q); err != nil {
			t.Fatal(err)
		}
	}
}

// denyQueue makes the outbox folder sub of the board at dir unwritable until
// the returned repair runs. What waits there stays readable, which breakQueue
// cannot do.
func denyQueue(t *testing.T, dir, sub string) (repair func()) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("chmod does not make a folder unwritable here")
	}
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	q := filepath.Join(outbox.At(s).Dir, sub)
	chmod := func(mode os.FileMode) {
		if err := os.Chmod(q, mode); err != nil {
			t.Fatal(err)
		}
	}
	chmod(0o555)
	t.Cleanup(func() { _ = os.Chmod(q, 0o755) })
	return func() { chmod(0o755) }
}

// Every milestone write of the page that cannot be queued is answered as
// written, with push_error saying which milestone, why, and what to do.
func TestWebReportsAMilestoneThatCouldNotBeQueued(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	b := roadmapBoard{hubOver(t, ada)}
	id := b.writeBoard.create("One")
	b.create("base", "")
	mid := b.create("round", "")
	if ans := b.writeBoard.want(200, "POST", "/"+id+"/milestones", `{"add":["base"]}`); ans["push_error"] != nil {
		t.Fatalf("a queued write says push_error = %v", ans["push_error"])
	}

	breakQueue(t, ada, "milestone-ids")
	for _, c := range []struct {
		what, path, method, body, name string
		landed                         func() bool
	}{
		{"add", "/tickets/" + id + "/milestones", "POST", `{"add":["round"]}`, "round",
			func() bool { return b.ms("round").Total == 1 }},
		{"remove", "/tickets/" + id + "/milestones", "POST", `{"remove":["round"]}`, "round",
			func() bool { return b.ms("round").Total == 0 }},
		{"create", "/milestones", "POST", `{"name":"fresh"}`, "fresh",
			func() bool { return b.ms("fresh").ID != "" }},
		{"edit", "/milestones/" + mid, "PATCH", `{"name":"round","goal":"ship"}`, "round",
			func() bool { return b.ms("round").Goal == "ship" }},
		{"connect", "/milestones/" + mid + "/connect", "POST", `{"after":["base"]}`, "round",
			func() bool { return slices.Equal(b.ms("round").AfterLabels, []string{"base"}) }},
		{"colour", "/milestones/" + mid + "/colour", "POST", "", "round",
			func() bool { return b.ms("round").Colour != b.ms("base").Colour }},
		{"unplace", "/milestones/" + mid + "/unplace", "POST", "", "round",
			func() bool { return !b.ms("round").Placed }},
	} {
		var ans struct {
			ID        string `json:"id"`
			PushError string `json:"push_error"`
			NotQueued string `json:"not_queued"`
		}
		if err := json.Unmarshal([]byte(b.want(200, c.method, c.path, c.body)), &ans); err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{`milestone "` + c.name + `"`, "could not be queued", "milestone-ids", "make it again"} {
			if !strings.Contains(ans.PushError, part) {
				t.Errorf("%s: push_error = %q; want it to hold %q", c.what, ans.PushError, part)
			}
		}
		if ans.NotQueued == "" || !strings.HasPrefix(ans.PushError, ans.NotQueued) {
			t.Errorf("%s: not_queued = %q beside push_error %q", c.what, ans.NotQueued, ans.PushError)
		}
		if !c.landed() {
			t.Errorf("%s: the change is not in the file", c.what)
		}
		if c.what == "create" && ans.ID != b.ms("fresh").ID {
			t.Errorf("create: id = %q", ans.ID)
		}
	}
	// A refusal stays a refusal.
	b.want(404, "POST", "/tickets/"+id+"/milestones", `{"add":["no-such"]}`)
	b.want(409, "POST", "/milestones", `{"name":"round"}`)
}

// A milestone write names what it queued and, of several files, the one it
// could not: a page clears and files its warnings by those IDs.
func TestWebMilestoneAnswerNamesWhatWasQueued(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	b := roadmapBoard{hubOver(t, ada)}
	first := b.create("first", "")
	next := b.create("next", "")
	b.want(200, "POST", "/milestones/"+next+"/connect", `{"after":["first"]}`)
	call := func(method, path, body string) (rec web.Recorded) {
		if err := json.Unmarshal([]byte(b.want(200, method, path, body)), &rec); err != nil {
			t.Fatal(err)
		}
		return rec
	}
	if rec := call("PATCH", "/milestones/"+first, `{"name":"first","goal":"ship"}`); !slices.Equal(rec.Queued, []string{first}) || rec.Unqueued != nil {
		t.Errorf("an edit: %+v", rec)
	}
	if rec := call("PATCH", "/milestones/"+first, `{"name":"first","goal":"ship"}`); rec.Queued != nil || rec.Unqueued != nil {
		t.Errorf("an edit that changes nothing queued nothing: %+v", rec)
	}
	// Taking first off the roadmap saves next too; only next's queueing fails.
	s, err := ticket.At(ada)
	if err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(outbox.At(s).Dir, "milestone-ids", next+".json")
	_ = os.Remove(blocked)
	if err := os.MkdirAll(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := call("POST", "/milestones/"+first+"/unplace", "")
	if !slices.Equal(rec.Queued, []string{first}) || len(rec.Unqueued) != 1 || rec.Unqueued[next] == "" || rec.NotQueued != rec.Unqueued[next] {
		t.Errorf("remove: %+v; want %s queued and %s not", rec, first, next)
	}
	if !strings.Contains(rec.NotQueued, `milestone "next"`) {
		t.Errorf("not_queued = %q; want it to name next", rec.NotQueued)
	}
}

// What the message tells the person to do reaches the other clone.
func TestWebUnqueuedMilestoneWriteReachesTheOtherCloneAsAdvised(t *testing.T) {
	ada, grace := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	b := roadmapBoard{hubOver(t, ada)}
	id := b.writeBoard.create("One")
	b.create("round", "")
	count := func(dir, name string) int {
		for _, m := range jsonCLI(t, dir, "milestone", "ls")["milestones"].([]any) {
			if m := m.(map[string]any); m["name"] == name {
				return int(m["count"].(float64))
			}
		}
		return -1
	}
	fetch := func(dir string) {
		if out, err := runAndSend(t, dir, "fetch"); err != nil {
			t.Fatalf("fetch: %v\n%s", err, out)
		}
	}

	add := func() { b.writeBoard.want(200, "POST", "/"+id+"/milestones", `{"add":["round"]}`) }
	repair := breakQueue(t, ada, "milestone-ids")
	add()
	b.create("fresh", "")
	repair()
	fetch(ada)
	if n := count(ada, "round"); n != 0 {
		t.Fatalf("ada's count after her fetch = %d; the advice assumes the change is gone", n)
	}
	add()
	fetch(grace)
	if n := count(grace, "round"); n != 1 {
		t.Errorf("grace's count of round = %d; want the repeated add", n)
	}
	if n := count(grace, "fresh"); n != 0 {
		t.Errorf("grace's count of fresh = %d; want the new milestone without another write", n)
	}
}

func TestWebRemovalNamesEveryMilestoneNotQueued(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	b := roadmapBoard{hubOver(t, ada)}
	ids := []string{b.create("a", ""), b.create("b", ""), b.create("c", "")}
	for _, id := range ids[1:] {
		b.want(200, "POST", "/milestones/"+id+"/connect", `{"after":["a"]}`)
	}
	breakQueue(t, ada, "milestone-ids")
	var rec web.Recorded
	if err := json.Unmarshal([]byte(b.want(200, "POST", "/milestones/"+ids[0]+"/unplace", "")), &rec); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"a", "b", "c"} {
		if rec.Unqueued[ids[i]] == "" || strings.Count(rec.NotQueued, fmt.Sprintf("milestone %q", name)) != 1 {
			t.Errorf("%s: unqueued = %v, not_queued = %q", name, rec.Unqueued, rec.NotQueued)
		}
	}
}

// A ticket that follows no other one is made only with all it needs to leave
// the backlog.
func TestWebCreateWithoutFollowsNeedsAllFields(t *testing.T) {
	b := newWriteBoard(t)
	full := map[string]any{"title": "t", "goal": "g", "context": "c", "dod": []string{"d"}, "assignee": "ada"}
	with := func(field string, v any) string {
		m := map[string]any{}
		for k, x := range full {
			m[k] = x
		}
		m[field] = v
		if v == nil {
			delete(m, field)
		}
		j, _ := json.Marshal(m)
		return string(j)
	}
	before := len(ticketFiles(t, b.dir))
	for _, field := range []string{"title", "goal", "context", "dod", "assignee"} {
		blank := []any{nil, "", " \n\t\r\n "}
		if field == "dod" {
			blank = []any{nil, []string{}, []string{"", "  ", "\n"}}
		}
		for _, v := range blank {
			ans := b.want(400, "POST", "", with(field, v))
			if got := fmt.Sprint(ans["error"]); !strings.Contains(got, "a new ticket needs "+field+":") {
				t.Errorf("%s = %q: %s", field, v, got)
			}
		}
	}
	if got := fmt.Sprint(b.want(400, "POST", "", `{"title":"x","follows":" "}`)["error"]); !strings.Contains(got, "needs goal, context, dod, assignee:") {
		t.Errorf("all missing: %s", got)
	}
	for _, field := range []string{"title", "goal", "context", "assignee"} {
		b.want(400, "POST", "", with(field, "a\x00b"))
	}
	b.want(400, "POST", "", with("dod", []string{"a\x00b"}))
	if n := len(ticketFiles(t, b.dir)); n != before {
		t.Errorf("a refused create wrote a file: %d -> %d", before, n)
	}

	const context = "Grüße \"quoted\"\r\nsecond line\n\nfourth"
	ans := b.want(200, "POST", "", with("context", context))
	if ans["status"] != "backlog" || ans["ready"] != true || ans["context"] != strings.ReplaceAll(context, "\r\n", "\n") {
		t.Fatalf("created = %v", ans)
	}
	b.want(200, "POST", "/"+ans["id"].(string)+"/move", `{"to":"todo"}`)
	ans = b.want(200, "POST", "", with("dod", []string{"", "one", "  "}))
	if got := jsonOf(t, b.dir, "show", ans["id"].(string)); strings.Count(fmt.Sprint(got["body"]), "- [ ] one") != 1 {
		t.Errorf("body = %v", got["body"])
	}
	// A follow-up is as before: a title is enough.
	b.want(200, "POST", "", `{`+b.follows()+`,"title":"x"}`)
}

// A ticket goes into the first lane of the board the page chose, and one for a
// board that is not there is refused before anything is written.
func TestThePageCreatesOnTheChosenBoard(t *testing.T) {
	b := newWriteBoard(t)
	bugsLanes(t, filepath.Join(b.dir, ".jaira", "boards", "bugs", "lanes"))
	form := func(board string) string {
		return `{"title":"t","goal":"g","context":"c","dod":["d"],"assignee":"ada","board":` + quote(board) + `}`
	}
	for _, c := range []struct{ board, wantBoard, wantLane string }{{"", "", "backlog"}, {"default", "", "backlog"}, {"bugs", "bugs", "found"}} {
		ans := b.want(200, "POST", "", form(c.board))
		got := jsonOf(t, b.dir, "show", ans["id"].(string))
		if board, _ := got["board"].(string); board != c.wantBoard || got["status"] != c.wantLane {
			t.Errorf("board %q: the ticket is in %v on %q; want %s on %q", c.board, got["status"], board, c.wantLane, c.wantBoard)
		}
	}
	files := len(ticketFiles(t, b.dir))
	for _, board := range []string{"gone", "No Board"} {
		if code, ans := b.call("POST", "", form(board)); code < 400 || code >= 500 {
			t.Errorf("ticket on %q: %d %v", board, code, ans)
		}
	}
	if now := len(ticketFiles(t, b.dir)); now != files {
		t.Errorf("%d ticket files, %d before: a refused one was written", now, files)
	}
}

// A board template neither fills a gap nor moves the ticket to another board.
func TestWebCreateIgnoresWhatATemplateNames(t *testing.T) {
	b := newWriteBoard(t)
	if err := os.CopyFS(filepath.Join(b.dir, ".jaira", "boards", "two", "lanes"), os.DirFS(filepath.Join(b.dir, ".jaira", "lanes"))); err != nil {
		t.Fatal(err)
	}
	template := "---\nassignee: bob\nboard: two\ngoal: tg\n---\n# T\n\n## Definition of Done\n\n"
	if err := os.WriteFile(filepath.Join(b.dir, ".jaira", "template.md"), []byte(template), 0o644); err != nil {
		t.Fatal(err)
	}
	b.want(400, "POST", "", `{"title":"t","context":"c","dod":["d"]}`)
	for _, board := range []string{"default", "two"} {
		ans := b.want(200, "POST", "", `{"title":"t","goal":"g","context":"c","dod":["d"],"assignee":"ada","board":"`+board+`"}`)
		want := board
		if board == "default" {
			want = ""
		}
		if got := jsonOf(t, b.dir, "show", ans["id"].(string))["board"]; fmt.Sprint(got) != fmt.Sprint(want) && !(want == "" && got == nil) {
			t.Errorf("board %s: ticket is on %v", board, got)
		}
		if ans["assignee"] != "ada" || ans["status"] != "backlog" {
			t.Errorf("created = %v", ans)
		}
	}
}

// The journal hears of a move made on the page as of one made by 'jaira move'.
func TestAWebMoveReachesTheJournalOnce(t *testing.T) {
	b := newWriteBoard(t)
	id := b.want(200, "POST", "", "{"+b.follows()+`,"title":"T","goal":"g","context":"c","dod":["d"],"assignee":"ada"}`)["id"].(string)
	b.want(200, "POST", "/"+id+"/move", `{"to":"blocked","reason":"r"}`)
	out, err := runCLI(t, b.dir, "journal")
	if err != nil {
		t.Fatalf("journal: %v\n%s", err, out)
	}
	handle := ticket.Handle(id)
	n := 0
	for line := range strings.Lines(out) {
		if strings.Contains(line, handle) && strings.Contains(line, "blocked") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("want one line for the move, got %d:\n%s", n, out)
	}
}

// denyPushes makes the bare remote of clone take no ref any more: it can still
// be fetched, as by somebody with read access only.
func denyPushes(t *testing.T, clone string) (allow func()) {
	t.Helper()
	return refusePushes(t, clone, "you may only read here")
}

func refusePushes(t *testing.T, clone, says string) (allow func()) {
	t.Helper()
	bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	hook := filepath.Join(bare, "hooks", "pre-receive")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho '"+says+"' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Remove(hook); err != nil {
			t.Fatal(err)
		}
	}
}

// The assignee written on a ticket that is only on its ref comes out there as
// in a file: the same input, the same name.
func TestWebSetsTheAssigneeInAFileAndOnARef(t *testing.T) {
	ada, grace := twoBoards(t)
	jsonOf(t, ada, "people", "alias", "Grace Hopper", "grace")
	onRef, pulled := createTicket(t, ada, "on its ref"), createTicket(t, ada, "with a file")
	if out, err := runAndSend(t, ada, "pull", pulled); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	files := ticketFiles(t, ada)
	b := hubOver(t, ada)
	long := strings.Repeat("x", 5000)
	for _, c := range []struct{ name, in, want string }{
		{"an alias", "grace", "Grace Hopper"},
		{"nobody", "", ""},
		{"blank", "   ", ""},
		{"CRLF", "Ada\r\nLovelace", "Ada Lovelace"},
		{"line break", " Ada \n\n Lovelace\n", "Ada Lovelace"},
		{"forged frontmatter", "x\nstatus: done", "x status: done"},
		{"very long", long, long},
		{"quotes", `Jo "JJ" O'Brien: #1`, `Jo "JJ" O'Brien: #1`},
		{"umlauts", "Jürgen Müller-Öz", "Jürgen Müller-Öz"},
		{"yaml null", "null", "null"},
		{"yaml bool", "true", "true"},
		{"yaml flow", "{a: [b]}", "{a: [b]}"},
		{"line separator", "a\u2028b", "a\u2028b"},
	} {
		for place, id := range map[string]string{"ref": onRef, "file": pulled} {
			ans := b.want(200, "PATCH", "/"+id, `{"assignee":`+quote(c.in)+`}`)
			if ans["assignee"] != c.want || ans["status"] != "backlog" || ans["on-ref-only"] != (place == "ref") {
				t.Errorf("%s, %s: assignee %q, status %v, on ref only %v", c.name, place, ans["assignee"], ans["status"], ans["on-ref-only"])
			}
			if got := jsonOf(t, ada, "show", id); got["assignee"] != c.want || got["ready"] != (c.want != "") {
				t.Errorf("%s, %s: show says %q, ready %v", c.name, place, got["assignee"], got["ready"])
			}
		}
	}
	for _, id := range []string{onRef, pulled} {
		b.want(400, "PATCH", "/"+id, `{"assignee":"a\u0000b"}`)
	}
	b.want(404, "PATCH", "/ZZZZZZ", `{"assignee":"ada"}`)
	if now := ticketFiles(t, ada); !slices.Equal(now, files) {
		t.Errorf("files %v; a ticket on its ref gets none by being assigned", now)
	}
	b.want(200, "PATCH", "/"+onRef, `{"assignee":"grace"}`)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := jsonOf(t, grace, "show", onRef); got["assignee"] != "Grace Hopper" || got["goal"] != "g" || got["updated_by"] != "ada" {
		t.Errorf("grace sees %v, goal %v, by %v", got["assignee"], got["goal"], got["updated_by"])
	}
	if out, err := runAndSend(t, ada, "reject", onRef, "--why", "no", "--force"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if ans := b.want(409, "PATCH", "/"+onRef, `{"assignee":"ada"}`); !strings.Contains(fmt.Sprint(ans["error"]), "rejected") {
		t.Errorf("rejected: %v", ans)
	}
}

// Another writer, a press repeated after a lost answer, a remote that takes
// nothing or is away: each says so and leaves the ref as it was.
func TestWebAssigneeThatCannotBeWrittenSaysSo(t *testing.T) {
	ada, grace := twoBoards(t)
	id := createTicket(t, ada, "shared")
	bare := strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
	sha := func() string { return gitOut(t, bare, "rev-parse", gitref.RefName(id)) }
	b := hubOver(t, ada)
	read := func() string { return b.want(200, "GET", "/"+id, ``)["version"].(string) }
	patch := func(version, to string) (int, string) {
		code, ans := b.call("PATCH", "/"+id, `{"assignee":`+quote(to)+`,"version":`+quote(version)+`}`)
		return code, fmt.Sprint(ans["error"])
	}

	// pressed again after an answer that was lost
	v := read()
	if code, why := patch(v, "linus"); code != 200 {
		t.Fatalf("%d %s", code, why)
	}
	once := sha()
	if code, why := patch(v, "linus"); code != 409 || sha() != once {
		t.Errorf("sent twice: %d %s, ref moved %v", code, why, sha() != once)
	}

	// another clone wrote between the read and the write
	v = read()
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if err := webSrc(t, grace).SetAssignee(id, "grace", "linus"); err != nil {
		t.Fatal(err)
	}
	theirs := sha()
	if code, why := patch(v, "ada"); code != 409 || sha() != theirs {
		t.Errorf("stale version: %d %s, ref moved %v", code, why, sha() != theirs)
	}
	// the same for a phone, which names who it was shown
	err := webSrc(t, ada).SetAssignee(id, "ada", "linus")
	if !errors.Is(err, web.ErrConflict) || !strings.Contains(err.Error(), "belongs to grace") || sha() != theirs {
		t.Errorf("shown linus: %v, ref moved %v", err, sha() != theirs)
	}

	v = read()
	allow := denyPushes(t, ada)
	if code, why := patch(v, "ada"); code != 409 || !strings.Contains(why, "you may only read here") || sha() != theirs {
		t.Errorf("push refused: %d %s", code, why)
	}
	if got := b.want(200, "GET", "/"+id, ``); got["assignee"] != "grace" {
		t.Errorf("refused, yet the page shows %q", got["assignee"])
	}
	allow()

	v = read()
	gitRun(t, ada, "remote", "set-url", "origin", bare+"-gone")
	if code, why := patch(v, "ada"); code != 500 || !strings.Contains(why, "nothing was written") || sha() != theirs {
		t.Errorf("remote away: %d %s", code, why)
	}
	if got := b.want(200, "GET", "/"+id, ``); got["assignee"] != "grace" {
		t.Errorf("remote away, yet the page shows %q", got["assignee"])
	}
	if files := ticketFiles(t, ada); len(files) != 0 {
		t.Errorf("files left here: %v", files)
	}
}

// A file behind its ref takes an assignee on the ref's state, a ticket filed away none, and a phone
// that was shown an alias matches the name stored.
func TestWebAssigneeForAPhoneAndAFileThatCannotTakeOne(t *testing.T) {
	ada, _ := twoBoards(t)
	jsonOf(t, ada, "people", "alias", "Grace Hopper", "grace")
	id := createTicket(t, ada, "Phoned", "--assignee", "ada")
	if out, err := runAndSend(t, ada, "pull", id); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	b := hubOver(t, ada)
	src := webSrc(t, ada)
	// A file ticket's write is queued, which is no refusal.
	set := func(to, was string) error {
		err := src.SetAssignee(id, to, was)
		var rec *web.RecordedError
		if errors.As(err, &rec) && rec.NotQueued == "" {
			return nil
		}
		return err
	}
	for _, c := range [][2]string{{"grace", "ada"}, {"ada", "grace"}} {
		if err := set(c[0], c[1]); err != nil {
			t.Fatalf("%v: %v", c, err)
		}
	}
	if err := set("grace", ""); !errors.Is(err, web.ErrConflict) {
		t.Errorf("shown nobody: %v", err)
	}
	if err := set("a\x00b", "ada"); !errors.Is(err, web.ErrInvalid) {
		t.Errorf("NUL: %v", err)
	}
	b.want(200, "POST", "/"+id+"/archive", b.named(id, ``))
	b.want(404, "PATCH", "/"+id, `{"assignee":"ada"}`)

	clone, h, path, _ := staleOnDisk(t)
	hubOver(t, clone).want(200, "PATCH", "/"+h, `{"assignee":"ada"}`)
	if now, _ := os.ReadFile(path); !strings.Contains(string(now), "\nassignee: ada\n") {
		t.Errorf("the file was not brought up:\n%s", now)
	}
}

func TestCreateSaysTheRemoteDeniedIt(t *testing.T) {
	ada, _ := twoBoards(t)
	refusePushes(t, ada, "You are not allowed to push code to this project.")
	if got := jsonOf(t, ada, "create", "x")["file-only-reason"]; got != "the remote does not let you write" {
		t.Errorf("file-only-reason = %v", got)
	}
}

// J1ZPNG: a write the store refuses is an answer for the person on the page, not
// a failure of the server.
func TestThePageHearsEveryRefusalOfAWriteAsAConflict(t *testing.T) {
	for _, refusal := range []error{ticket.ErrStale, ticket.ErrRejected, ticket.ErrMoved, ticket.ErrChanged} {
		if err := webErr(fmt.Errorf("A3K9QP: %w", refusal)); !errors.Is(err, web.ErrConflict) {
			t.Errorf("%v: not a conflict: %v", refusal, err)
		}
	}
}

// A ticket may have been rejected, or moved into a lane this board does not
// have, since the page last fetched.
func TestTheTicketTheRemoteHoldsIsTheOneThatIsChecked(t *testing.T) {
	ada, grace := twoBoards(t)
	rejected, moved := createTicket(t, ada, "rejected"), createTicket(t, ada, "moved")
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runAndSend(t, grace, "reject", rejected, "--force", "--why", "no"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := webSrc(t, grace).y.Rewrite(moved, func(t *ticket.Ticket) error { return t.Doc().SetScalar(ticket.FieldStatus, "elsewhere") }); err != nil {
		t.Fatal(err)
	}
	src := webSrc(t, ada)
	for name, id := range map[string]string{"rejected": rejected, "in an unknown lane": moved} {
		if err := src.SetAssignee(id, "ada", ""); !errors.Is(err, web.ErrConflict) {
			t.Errorf("%s: %v; want a conflict", name, err)
		}
		if raw := gitOut(t, ada, "show", gitref.RefName(id)+":"+id+".md"); strings.Contains(raw, "assignee: ada") {
			t.Errorf("%s, and assigned:\n%s", name, raw)
		}
	}
}
