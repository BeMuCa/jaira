package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/phone/phonetest"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

const phoneHost = "board.example.ts.net"

type phoneBoard struct {
	t    *testing.T
	dir  string
	id   string
	page http.Handler
	// computer is the same page, as this machine reaches it.
	computer http.Handler
	device   *phonetest.Device
	open     phone.Session
	n        int
}

// newPhoneBoard is a board with one ticket in signoff, its page, and a phone
// registered by a code from the command line with its session open.
func newPhoneBoard(t *testing.T) *phoneBoard {
	t.Helper()
	ada, _ := twoBoards(t)
	b := &phoneBoard{t: t, dir: ada, id: createTicket(t, ada, "Mine", "--mine"), device: phonetest.New(t, phoneHost)}
	b.cli("pull", b.id)
	b.cli("move", b.id, "--to", "signoff", "--force")
	g.dir = ada
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	b.device.Project = phonesOf(s).Project
	hub := &web.Hub{Roots: func() []string { return []string{ada} }, Start: ada, Open: openWebRepo, AllowHost: phoneHost, NoWatch: true}
	hub.Reconcile()
	t.Cleanup(hub.Close)
	b.computer = hub.Handler()
	b.page = ofProject(b.device.Project, b.computer)

	if out, err := runCLI(t, ada, "web", "phone", "add", "iPhone"); err == nil {
		t.Fatalf("an agent's shell got a code: %s", out)
	}
	was := atATerminal
	atATerminal = func() bool { return true }
	t.Cleanup(func() { atATerminal = was })
	code := strings.Fields(b.cli("web", "phone", "add", "iPhone"))[1]
	if w := b.post("/api/phone/code", map[string]string{"code": code}); w.Code != 200 {
		t.Fatalf("code: %d %s", w.Code, w.Body)
	}
	if w := b.post("/api/phone", b.device.Registration(code)); w.Code != 200 {
		t.Fatalf("register: %d %s", w.Code, w.Body)
	}
	b.open = b.device.Open(time.Now().Add(phone.SessionFor))
	return b
}

func (b *phoneBoard) cli(args ...string) string {
	b.t.Helper()
	out, err := runAndSend(b.t, b.dir, args...)
	if err != nil {
		b.t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return out
}

func (b *phoneBoard) post(path string, body any) *httptest.ResponseRecorder {
	raw, err := json.Marshal(body)
	if err != nil {
		b.t.Fatal(err)
	}
	r := httptest.NewRequest("POST", path, strings.NewReader(string(raw)))
	r.Host = phoneHost
	r.Header.Set("Origin", "https://"+phoneHost)
	w := httptest.NewRecorder()
	b.page.ServeHTTP(w, r)
	return w
}

// shown is a decision about the ticket as the page shows it now.
func (b *phoneBoard) shown() phone.Decision {
	b.t.Helper()
	var got web.Waiting
	webGet(b.t, b.page, "/api/waiting", &got)
	if len(got.Tickets) != 1 || got.Tickets[0].Stand == "" {
		b.t.Fatalf("waiting = %+v", got)
	}
	b.n++
	return phone.Decision{ID: strings.Repeat(string(rune('a'+b.n)), 32), Ticket: b.id, Commit: got.Tickets[0].Commit, Stand: got.Tickets[0].Stand,
		At: time.Now().Unix(), Choices: []phone.Choice{{Text: "note: edge: x", Choice: "now"}}, Typed: "typed"}
}

func (b *phoneBoard) decide(d phone.Decision) *httptest.ResponseRecorder {
	return b.post("/api/decisions", b.device.Sign(b.open, d))
}

// take is what the cockpit gets, nil when nothing.
func (b *phoneBoard) take() map[string]any {
	b.t.Helper()
	d, _ := jsonOf(b.t, b.dir, "web", "decisions", "take")["decision"].(map[string]any)
	return d
}

func (b *phoneBoard) last() web.PhoneDecision {
	b.t.Helper()
	var got web.Phone
	webGet(b.t, b.page, "/api/phone", &got)
	if len(got.Decisions) == 0 {
		b.t.Fatal("no decision on file")
	}
	return got.Decisions[len(got.Decisions)-1]
}

// ofProject asks h what the page of the project under key asks: its API.
func ofProject(key string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			r.URL.Path = "/p/" + key + r.URL.Path
		}
		h.ServeHTTP(w, r)
	})
}

// From the code on the computer to the answer on the phone, and only once.
func TestAPhonesDecisionReachesTheCockpitAndItsAnswerThePhone(t *testing.T) {
	b := newPhoneBoard(t)
	d := b.shown()
	if w := b.decide(d); w.Code != 200 {
		t.Fatalf("decide: %d %s", w.Code, w.Body)
	}
	if w := b.decide(d); w.Code != 409 {
		t.Fatalf("the same again: %d %s", w.Code, w.Body)
	}
	if got := b.last(); got.State != phone.Waiting {
		t.Fatalf("without a cockpit: %+v", got)
	}
	// The look for asks says that one waits, until it is taken.
	waits := func() any { return jsonOf(t, b.dir, "web", "asks", "take")["decision_waits"] }
	if waits() != true {
		t.Fatal("a waiting decision was not named")
	}
	got := b.take()
	if got == nil || got["ticket"] != ticket.Handle(b.id) || got["typed"] != "typed" {
		t.Fatalf("take = %v", got)
	}
	if waits() != false {
		t.Fatal("a taken decision was named as waiting")
	}
	if again := b.take(); again != nil {
		t.Fatalf("taken twice: %v", again)
	}
	b.cli("web", "decisions", "done", got["id"].(string), "--moved", "--text=gave it back")
	if last := b.last(); last.State != phone.Done || !last.Moved || last.Ended.IsZero() || last.Text != "gave it back" || last.Outcome != nil {
		t.Fatalf("last = %+v", last)
	}
	b.cli("web", "decisions", "done", got["id"].(string), "--moved", "--text=no worker", `--outcome={"kind":"givenBack","from":"signoff","to":"in-progress","round":2,"notes":[{"kind":"noWorker"}]}`)
	want := phone.Outcome{Kind: "givenBack", From: "signoff", To: "in-progress", Round: 2, Notes: []phone.OutcomeNote{{Kind: "noWorker"}}}
	if last := b.last(); last.Outcome == nil || !reflect.DeepEqual(*last.Outcome, want) {
		t.Fatalf("outcome = %+v", last.Outcome)
	}
	for _, bad := range []string{"{", "{}", "[]"} {
		if out, err := runCLI(t, b.dir, "web", "decisions", "done", got["id"].(string), "--moved", "--outcome="+bad); err == nil {
			t.Fatalf("--outcome=%s was taken: %s", bad, out)
		}
	}
}

// Lane, notes and commit: a change to any of them after the ticket was shown
// refuses the decision, before it is filed and after.
func TestATicketThatMovedOnIsNotDecidedAbout(t *testing.T) {
	kinds := map[string]string{"a note": "textChanged", "a review note": "textChanged", "the lane": "decided", "a commit": "textChanged"}
	for name, change := range map[string]func(*phoneBoard){
		"a note":        func(b *phoneBoard) { b.cli("note", b.id, "one more thing") },
		"a review note": func(b *phoneBoard) { b.cli("set", b.id, "review-gaps=blocker: loses data") },
		"the lane":      func(b *phoneBoard) { b.cli("move", b.id, "--to", "in-progress") },
		"a commit": func(b *phoneBoard) {
			if err := os.WriteFile(filepath.Join(b.dir, "x.go"), []byte("package x\n"), 0o644); err != nil {
				b.t.Fatal(err)
			}
			gitRun(b.t, b.dir, "add", "x.go")
			gitRun(b.t, b.dir, "commit", "-qm", "fix("+ticket.Handle(b.id)+"): x")
		},
	} {
		t.Run(name, func(t *testing.T) {
			b := newPhoneBoard(t)
			filed, late := b.shown(), b.shown()
			if w := b.decide(filed); w.Code != 200 {
				t.Fatalf("decide: %d %s", w.Code, w.Body)
			}
			change(b)
			if got := b.take(); got != nil {
				t.Fatalf("handed out: %v", got)
			}
			if last := b.last(); last.State != phone.Done || last.Moved || !strings.Contains(last.Text, "nothing was done") || last.Outcome == nil || last.Outcome.Kind != kinds[name] {
				t.Fatalf("last = %+v", last)
			}
			if w := b.decide(late); w.Code != 409 || !strings.Contains(w.Body.String(), "nothing was done") || !strings.Contains(w.Body.String(), `"kind":"`+kinds[name]+`"`) {
				t.Fatalf("late: %d %s", w.Code, w.Body)
			}
		})
	}
}

// Another ticket's broken file says nothing about this one; its own does.
func TestAnUnreadableFileHidesOnlyItsOwnTicket(t *testing.T) {
	file := func(b *phoneBoard, id string) string {
		b.t.Helper()
		files, err := filepath.Glob(filepath.Join(b.dir, ticket.DirName, "tickets", "*"+id+"*.md"))
		if err != nil || len(files) != 1 {
			b.t.Fatalf("files of %s: %v %v", id, files, err)
		}
		return files[0]
	}
	write := func(b *phoneBoard, path, text string) {
		b.t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			b.t.Fatal(err)
		}
	}
	breaks := func(b *phoneBoard, id string) { b.t.Helper(); write(b, file(b, id), "<<<<<<< ours\n") }
	for name, c := range map[string]struct {
		change func(*phoneBoard)
		want   string
	}{
		"moved on":   {func(b *phoneBoard) { b.cli("move", b.id, "--to", "in-progress") }, "decided"},
		"rejected":   {func(b *phoneBoard) { b.cli("reject", b.id, "--why", "no", "--force") }, "decided"},
		"filed away": {func(b *phoneBoard) { b.cli("archive", b.id) }, "decided"},
		"its own":    {func(b *phoneBoard) { breaks(b, b.id) }, "again"},
		"a file whose name says no ticket": {func(b *phoneBoard) {
			b.cli("move", b.id, "--to", "in-progress")
			write(b, filepath.Join(filepath.Dir(file(b, b.id)), "mine.md"), "<<<<<<< ours\n")
		}, "again"},
		"an unreadable copy named in lower case": {func(b *phoneBoard) {
			b.cli("move", b.id, "--to", "in-progress")
			write(b, filepath.Join(filepath.Dir(file(b, b.id)), strings.ToLower(b.id)+"-copy.md"), "<<<<<<< ours\n")
		}, "again"},
		"rejected, and a copy in no lane": {func(b *phoneBoard) {
			b.cli("pull", b.id)
			path := file(b, b.id)
			raw, err := os.ReadFile(path)
			if err != nil {
				b.t.Fatal(err)
			}
			astray := strings.Replace(string(raw), "status: signoff", "status: nolane", 1)
			rejected := strings.Replace(string(raw), "status: signoff", "status: signoff\nrejected-kind: wontfix", 1)
			if astray == string(raw) {
				b.t.Fatalf("no lane in %s", raw)
			}
			write(b, path, rejected)
			write(b, filepath.Join(filepath.Dir(path), "z-copy.md"), astray)
		}, "again"},
	} {
		t.Run(name, func(t *testing.T) {
			b := newPhoneBoard(t)
			d := b.shown()
			other := createTicket(t, b.dir, "Other", "--mine")
			b.cli("pull", other)
			c.change(b)
			breaks(b, other)
			if w := b.decide(d); w.Code != 409 || !strings.Contains(w.Body.String(), `"kind":"`+c.want+`"`) {
				t.Fatalf("%d %s, want %s", w.Code, w.Body, c.want)
			}
		})
	}
}

// Reading, fetching or claiming a ticket is no change to what was shown.
func TestTheStandHoldsWhileNothingIsDecided(t *testing.T) {
	b := newPhoneBoard(t)
	before := b.shown()
	b.cli("show", b.id)
	b.cli("fetch")
	b.cli("claim", b.id)
	if after := b.shown(); after.Stand != before.Stand || after.Commit != before.Commit {
		t.Fatalf("stand %s → %s, commit %q → %q", before.Stand, after.Stand, before.Commit, after.Commit)
	}
}

func TestPhonesAreListedAndRemoved(t *testing.T) {
	b := newPhoneBoard(t)
	if out := b.cli("web", "phone", "ls"); !strings.Contains(out, "iPhone") || !strings.Contains(out, phoneHost) {
		t.Fatalf("ls = %s", out)
	}
	if w := b.decide(b.shown()); w.Code != 200 {
		t.Fatalf("decide: %d %s", w.Code, w.Body)
	}
	if as, was := b.cli("web", "device", "ls"), b.cli("web", "phone", "ls"); as != was {
		t.Fatalf("web device ls = %s, web phone ls = %s", as, was)
	}
	b.cli("web", "phone", "rm", "iPhone")
	if got := b.take(); got != nil {
		t.Fatalf("a removed phone decided: %v", got)
	}
	if last := b.last(); !strings.Contains(last.Text, "not registered") {
		t.Fatalf("last = %+v", last)
	}
	if out, err := runCLI(t, b.dir, "web", "phone", "rm", "iPhone"); err == nil {
		t.Fatalf("removed twice: %s", out)
	}
}

// A press on Translate: from the page to the cockpit and its answer back, and
// nowhere on what anyone at the proxy may read.
func TestAnAskReachesTheCockpitAndItsAnswerOnlyAnUnlockedPage(t *testing.T) {
	b := newPhoneBoard(t)
	id := strings.Repeat("a", 32)
	in := b.device.Ask(b.open, phone.Ask{ID: id, Kind: "translate", Ticket: b.id, At: time.Now().Unix()})
	if w := b.post("/api/asks", in); w.Code != 200 {
		t.Fatalf("ask: %d %s", w.Code, w.Body)
	}
	if w := b.post("/api/asks", in); w.Code != 409 {
		t.Fatalf("the same again: %d %s", w.Code, w.Body)
	}
	look := func() web.PhoneAnswer {
		t.Helper()
		w := b.post("/api/asks/answers", b.device.Look(b.open, phone.Look{IDs: []string{id}, At: time.Now().Unix()}))
		var got struct{ Answers []web.PhoneAnswer }
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != 200 || len(got.Answers) != 1 {
			t.Fatalf("look: %d %s", w.Code, w.Body)
		}
		return got.Answers[0]
	}
	if got := look(); got.State != phone.Waiting {
		t.Fatalf("without a cockpit: %+v", got)
	}

	// The cockpit learns from the decisions' take where to see that a page is open.
	file, _ := jsonOf(t, b.dir, "web", "decisions", "take")["page_open_file"].(string)
	var at time.Time
	if raw, err := os.ReadFile(file); err != nil || json.Unmarshal(raw, &at) != nil || time.Since(at) > time.Minute {
		t.Fatalf("%q: %s, %v", file, raw, err)
	}

	take := func() map[string]any {
		a, _ := jsonOf(t, b.dir, "web", "asks", "take")["ask"].(map[string]any)
		return a
	}
	if got := take(); got["id"] != id || got["kind"] != "translate" || got["ticket"] != ticket.Handle(b.id) || got["text"] != "" {
		t.Fatalf("take = %v", got)
	}
	if again := take(); again != nil {
		t.Fatalf("taken twice: %v", again)
	}
	// By stdin, and longer than one argument may be.
	answer := `{"Mine":"-- Meins"}` + strings.Repeat("x", 200_000)
	if out, err := runCLIStdin(t, b.dir, answer, "web", "asks", "done", id, "--ok", "--answer=-", `--outcome={"kind":"answerSent"}`); err != nil {
		t.Fatalf("done: %v\n%s", err, out)
	}
	if got := look(); got.State != phone.Done || !got.OK || got.Answer != answer || got.Outcome == nil || got.Outcome.Kind != "answerSent" {
		t.Fatalf("answer = %v %v, %d bytes", got.State, got.OK, len(got.Answer))
	}
	r := httptest.NewRequest("GET", "/api/phone", nil)
	r.Host = phoneHost
	w := httptest.NewRecorder()
	b.page.ServeHTTP(w, r)
	if w.Code != 200 || strings.Contains(w.Body.String(), "Meins") {
		t.Fatalf("read while locked: %d %s", w.Code, w.Body)
	}
}

// What the Overview showed last is there for a page opened later without a
// cockpit, and for nobody while it is locked.
func TestTheLastOverviewGoesOnlyToAnUnlockedPage(t *testing.T) {
	b := newPhoneBoard(t)
	id := strings.Repeat("a", 32)
	if w := b.post("/api/asks", b.device.Ask(b.open, phone.Ask{ID: id, Kind: "overview-workers", Keep: true, At: time.Now().Unix()})); w.Code != 200 {
		t.Fatalf("ask: %d %s", w.Code, w.Body)
	}
	jsonOf(t, b.dir, "web", "asks", "take")
	b.cli("web", "asks", "done", id, "--ok", `--answer={"data":"secret worker"}`)

	look := phone.Look{Last: []string{"overview-workers", "overview-prs"}, At: time.Now().Unix()}
	w := b.post("/api/asks/answers", b.device.Look(b.open, look))
	var got struct{ Answers []web.PhoneAnswer }
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || len(got.Answers) != 1 || got.Answers[0].Kind != "overview-workers" || got.Answers[0].Answer != `{"data":"secret worker"}` {
		t.Fatalf("last: %d %s", w.Code, w.Body)
	}

	// Signed by a phone nobody registered, in a session that is over, or not at all.
	stranger := phonetest.New(t, phoneHost)
	for name, in := range map[string]any{
		"another phone": stranger.Look(stranger.Open(time.Now().Add(time.Hour)), look),
		"session over":  b.device.Look(b.device.Open(time.Now().Add(-time.Minute)), look),
		"unsigned":      look,
	} {
		if w := b.post("/api/asks/answers", in); w.Code < 400 || strings.Contains(w.Body.String(), "secret") {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	for _, path := range []string{"/api/phone", "/api/waiting", "/api/asks", "/api/asks/answers", "/api/epics"} {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = phoneHost
		w := httptest.NewRecorder()
		b.page.ServeHTTP(w, r)
		if strings.Contains(w.Body.String(), "secret") {
			t.Fatalf("%s while locked: %d %s", path, w.Code, w.Body)
		}
	}
}

// An ask is handed out once: a decision on file that cannot be read must not
// cost it, and is left for the look at the decisions to report.
func TestAnAskIsHandedOutBesideADecisionThatCannotBeRead(t *testing.T) {
	b := newPhoneBoard(t)
	if w := b.decide(b.shown()); w.Code != 200 {
		t.Fatalf("decide: %d %s", w.Code, w.Body)
	}
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	st := phonesOf(s)
	files, err := filepath.Glob(filepath.Join(st.Home, "phone", "projects", st.Project, "decisions", "*.json"))
	if err != nil || len(files) != 1 {
		t.Fatalf("decisions on file: %v, %v", files, err)
	}
	if err := os.WriteFile(files[0], []byte(`{"id":`), 0o600); err != nil {
		t.Fatal(err)
	}
	id := strings.Repeat("a", 32)
	if w := b.post("/api/asks", b.device.Ask(b.open, phone.Ask{ID: id, Kind: "translate", Ticket: b.id, At: time.Now().Unix()})); w.Code != 200 {
		t.Fatalf("ask: %d %s", w.Code, w.Body)
	}
	got := jsonOf(t, b.dir, "web", "asks", "take")
	if a, _ := got["ask"].(map[string]any); a["id"] != id || got["decision_waits"] != true {
		t.Fatalf("take = %v", got)
	}
	if out, err := runCLI(t, b.dir, "web", "decisions", "take"); err == nil {
		t.Fatalf("the unreadable decision was not reported: %s", out)
	}
}

// The same form, sent by the computer and signed by the phone: one set of rules
// and one ticket each.
func TestAPhoneCreatesATicketAsTheComputerDoes(t *testing.T) {
	b := newPhoneBoard(t)
	b.cli("epic", "create", "login", "--description", "d")
	const form = `{"title":"%s","goal":"Grüße","context":"why\nsecond line","dod":["one",""],"tags":["My UI"],"assignee":"grace","board":"default"%s}`
	computer := func(title string) (int, map[string]any) {
		w := webDo(t, b.computer, "POST", "/api/repos/"+b.device.Project+"/tickets", fmt.Sprintf(form, title, ""))
		var got map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &got)
		return w.Code, got
	}
	signed := func(id, title, more string) (int, map[string]any) {
		w := b.post("/api/changes", b.device.Change(b.open, phone.Change{ID: strings.Repeat(id, 32), Kind: "create", Body: json.RawMessage(fmt.Sprintf(form, title, more)), At: time.Now().Unix()}))
		var got map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &got)
		return w.Code, got
	}
	code, c := computer("From the computer")
	if code != 200 {
		t.Fatalf("computer: %d %v", code, c)
	}
	code, p := signed("a", "From the phone", `,"epic":"login"`)
	if code != 200 || p["epic_error"] != nil || p["not_queued"] != nil {
		t.Fatalf("phone: %d %v", code, p)
	}
	shown := func(id any) map[string]any { return jsonOf(t, b.dir, "show", id.(string)) }
	one, two := shown(c["id"]), shown(p["id"])
	for _, k := range []string{"status", "board", "tags", "creator", "assignee", "ready", "goal", "context", "definition_of_done"} {
		if !reflect.DeepEqual(one[k], two[k]) {
			t.Errorf("%s: computer %v, phone %v", k, one[k], two[k])
		}
	}
	if two["assignee"] != "grace" || two["creator"] == "grace" || two["creator"] == nil || two["ready"] != true {
		t.Errorf("the phone's ticket = %v", two)
	}
	if epics := b.cli("epic", "show", "login"); !strings.Contains(epics, p["handle"].(string)) {
		t.Errorf("not in the epic:\n%s", epics)
	}
	if code, again := signed("a", "From the phone", `,"epic":"login"`); code != 409 || again["made"] == nil {
		t.Fatalf("sent twice: %d %v", code, again)
	}
	if n := strings.Count(b.cli("list"), "From the phone"); n != 1 {
		t.Fatalf("%d tickets of the phone's", n)
	}
	// One line each, by edit.Create for both: nothing of a second line reaches
	// the frontmatter.
	cc, c2 := computer(`T\nstatus: done`)
	pc, p2 := signed("b", `P\nstatus: done`, "")
	if cc != 200 || pc != 200 {
		t.Fatalf("a line break: computer %d %v, phone %d %v", cc, c2, pc, p2)
	}
	one, two = shown(c2["id"]), shown(p2["id"])
	if one["title"] != "T status: done" || two["title"] != "P status: done" || one["status"] != two["status"] || two["status"] == "done" {
		t.Fatalf("a line break: computer %v in %v, phone %v in %v", one["title"], one["status"], two["title"], two["status"])
	}
}
