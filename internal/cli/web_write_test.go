package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

const wholeTicket = `{"title":"Pay later","goal":"A customer pays in 30 days","context":"Today only cards work.\nAsked for by the shop.","dod":["the option is there","an invoice goes out"],"tags":["shop"],"assignee":"grace"}`

func pageOn(t *testing.T, dir string) (*webSource, http.Handler) {
	t.Helper()
	g.dir = dir
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	src := newWebSource(s, refs)
	return src, (&web.Server{Source: src, Push: src.push, Refused: src.refused}).Handler()
}

func createOn(t *testing.T, h http.Handler, body string) web.Created {
	t.Helper()
	w := webDo(t, h, "POST", "/api/tickets", body)
	var c web.Created
	if err := json.Unmarshal(w.Body.Bytes(), &c); err != nil || w.Code != 200 {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	return c
}

func syncOn(t *testing.T, h http.Handler) (st web.Sync) {
	t.Helper()
	webGet(t, h, "/api/sync", &st)
	return st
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

// The page and 'jaira create' write one and the same file: only the id and the
// two times differ.
func TestATicketFromThePageIsTheOneTheCommandWrites(t *testing.T) {
	ada, grace := twoBoards(t)
	args := []string{"create", "Pay later", "--goal", "A customer pays in 30 days", "--context", "Today only cards work.\nAsked for by the shop.",
		"--dod", "the option is there", "--dod", "an invoice goes out", "--tag", "shop", "--assignee", "grace"}
	id := jsonOf(t, ada, args...)["id"].(string)
	tags, err := os.ReadFile(filepath.Join(ada, ".jaira", "tags"))
	if err != nil {
		t.Fatal(err)
	}

	_, h := pageOn(t, ada)
	c := createOn(t, h, wholeTicket)
	if c.Unsent != "" || c.Local || c.Warning != "" || c.Handle != ticket.Handle(c.ID) {
		t.Fatalf("%+v; want it sent", c)
	}
	times := regexp.MustCompile(`(?m)^(created-at|updated-at): .*$`)
	plain := func(id string) string {
		raw := gitOut(t, ada, "show", gitref.RefName(id)+":"+id+".md")
		return times.ReplaceAllString(strings.ReplaceAll(raw, id, "ID"), "$1: T")
	}
	if want, got := plain(id), plain(c.ID); got != want {
		t.Errorf("from the page:\n%s\nfrom the command:\n%s", got, want)
	}
	if now, _ := os.ReadFile(filepath.Join(ada, ".jaira", "tags")); string(now) != string(tags) {
		t.Errorf(".jaira/tags differs:\n%s\n%s", now, tags)
	}
	if files := ticketFiles(t, ada); len(files) != 0 {
		t.Errorf("files left here, though the remote took both: %v", files)
	}
	if st := syncOn(t, h); st.PushError != "" || st.LastPush.IsZero() {
		t.Errorf("sync = %+v", st)
	}
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := jsonOf(t, grace, "show", c.Handle); got["assignee"] != "grace" || got["ready"] != true {
		t.Errorf("grace sees assignee %v, ready %v", got["assignee"], got["ready"])
	}
}

func TestARefusedPushKeepsTheNewTicket(t *testing.T) {
	ada, grace := twoBoards(t)
	allow := denyPushes(t, ada)
	_, h := pageOn(t, ada)
	c := createOn(t, h, wholeTicket)
	if !strings.Contains(c.Unsent, "you may only read here") || strings.Contains(c.Unsent, "gitref") {
		t.Fatalf("unsent = %q; want the server's own words", c.Unsent)
	}
	if st := syncOn(t, h); st.PushError == "" {
		t.Error("the sync record says nothing of it")
	}
	if len(ticketFiles(t, ada)) != 1 {
		t.Fatal("the ticket has no file here: it is lost")
	}
	var open web.OpenTickets
	webGet(t, h, "/api/tickets", &open)
	if len(open.Tickets) != 1 || open.Tickets[0].ID != c.ID {
		t.Fatalf("the page lists %+v", open)
	}

	// The next change takes it along once the remote lets it.
	allow()
	if w := webDo(t, h, "PATCH", "/api/tickets/"+c.ID, `{"assignee":"ada","was":"grace"}`); w.Code != 200 || strings.Contains(w.Body.String(), "unsent") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := jsonOf(t, grace, "show", c.Handle); got["assignee"] != "ada" {
		t.Errorf("grace sees %v", got["assignee"])
	}
}

// A board without a remote keeps its tickets as files, and nothing failed.
func TestANewTicketOnABoardWithoutARemote(t *testing.T) {
	ada, _ := twoBoards(t)
	gitRun(t, ada, "remote", "remove", "origin")
	src, _ := pageOn(t, ada)
	h := (&web.Server{Source: src}).Handler()
	if c := createOn(t, h, wholeTicket); !c.Local || c.Unsent != "" {
		t.Errorf("%+v; want local", c)
	}
	if st := syncOn(t, h); st.PushError != "" || len(ticketFiles(t, ada)) != 1 {
		t.Errorf("sync = %+v, files %v", st, ticketFiles(t, ada))
	}
}

// Where a ticket may be created is the board's rule, for the page as for the
// command.
func TestThePageKeepsTheRuleForNewTickets(t *testing.T) {
	ada, _ := twoBoards(t)
	rule := filepath.Join(ada, ".jaira", "lanes", "new-tickets")
	if err := os.WriteFile(rule, []byte("todo: goal, assignee\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, h := pageOn(t, ada)
	var f web.Form
	webGet(t, h, "/api/form", &f)
	c := createOn(t, h, wholeTicket)
	var d web.TicketDetail
	webGet(t, h, "/api/tickets/"+c.ID, &d)
	if f.Lane != "todo" || d.Lane != "todo" {
		t.Errorf("the form says %q, the ticket is in %q; the board takes new ones in todo only", f.Lane, d.Lane)
	}
}

// The form names the lane of the board it is asked for, and the ticket goes
// there; with none named, where the board's template says.
func TestThePageCreatesOnTheChosenBoard(t *testing.T) {
	ada, _ := twoBoards(t)
	bugsLanes(t, filepath.Join(ada, ".jaira", "boards", "bugs", "lanes"))
	_, h := pageOn(t, ada)
	template := filepath.Join(ada, ".jaira", "template.md")
	for _, c := range []struct{ template, board, wantBoard, wantLane string }{
		{"", "", "", "backlog"},
		{"", "default", "", "backlog"},
		{"", "bugs", "bugs", "found"},
		{"bugs", "", "bugs", "found"},
		{"bugs", "default", "", "backlog"},
	} {
		if c.template != "" {
			if err := os.WriteFile(template, []byte("---\nboard: "+c.template+"\n---\n\n## Definition of Done\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		var f web.Form
		webGet(t, h, "/api/form?board="+c.board, &f)
		made := createOn(t, h, strings.TrimSuffix(wholeTicket, "}")+`,"board":"`+c.board+`"}`)
		var open web.OpenTickets
		webGet(t, h, "/api/tickets", &open)
		i := slices.IndexFunc(open.Tickets, func(x web.Ticket) bool { return x.ID == made.ID })
		if i < 0 {
			t.Fatalf("%+v: not on the page", c)
		}
		if got := open.Tickets[i]; f.Lane != c.wantLane || got.Lane != c.wantLane || got.Board != c.wantBoard {
			t.Errorf("%+v: the form says %q, the ticket is in %q on %q", c, f.Lane, got.Lane, got.Board)
		}
	}

	files := len(ticketFiles(t, ada))
	for _, board := range []string{"gone", "No Board"} {
		if w := webDo(t, h, "GET", "/api/form?board="+url.QueryEscape(board), ""); w.Code != 400 {
			t.Errorf("form of %q: %d %s", board, w.Code, w.Body)
		}
		if w := webDo(t, h, "POST", "/api/tickets", strings.TrimSuffix(wholeTicket, "}")+`,"board":"`+board+`"}`); w.Code != 400 {
			t.Errorf("ticket on %q: %d %s", board, w.Code, w.Body)
		}
	}
	if now := len(ticketFiles(t, ada)); now != files {
		t.Errorf("%d ticket files, %d before: a refused one was written", now, files)
	}
}

func TestTheFormOffersEachPersonAndTagOnce(t *testing.T) {
	ada, _ := twoBoards(t)
	jsonOf(t, ada, "people", "alias", "Grace Hopper", "grace")
	createTicket(t, ada, "a", "--assignee", "grace", "--tag", "shop")
	createTicket(t, ada, "b", "--assignee", "Linus", "--tag", "shop", "--tag", "api")
	_, h := pageOn(t, ada)
	var f web.Form
	webGet(t, h, "/api/form", &f)
	if want := []string{"ada", "Grace Hopper", "Linus"}; !slices.Equal(f.People, want) {
		t.Errorf("people = %q; want %q", f.People, want)
	}
	if want := []string{"api", "shop"}; !slices.Equal(f.Tags, want) {
		t.Errorf("tags = %q; want %q", f.Tags, want)
	}
}

// Every place a ticket can lie, given to somebody from the page: what is
// written is what 'jaira set' writes.
func TestThePageSetsTheAssignee(t *testing.T) {
	ada, grace := twoBoards(t)
	jsonOf(t, ada, "people", "alias", "Grace Hopper", "grace")
	onRef, pulled := createTicket(t, ada, "on its ref"), createTicket(t, ada, "with a file")
	filed := createTicket(t, ada, "filed")
	for _, id := range []string{pulled, filed} {
		if out, err := runAndSend(t, ada, "pull", id); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	if out, err := runAndSend(t, ada, "archive", filed); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	_, h := pageOn(t, ada)
	for _, c := range []struct {
		name, id, was, to string
		code              int
		want              string
	}{
		{"on its ref", onRef, "", "grace", 200, "Grace Hopper"},
		{"on its ref, meanwhile somebody else's", onRef, "", "ada", 409, "Grace Hopper"},
		{"on its ref, given back by an alias", onRef, "grace", "", 200, ""},
		{"with a file", pulled, "ada", "grace", 200, "Grace Hopper"},
		{"with a file, meanwhile somebody else's", pulled, "ada", "Linus", 409, "Grace Hopper"},
		{"filed away", filed, "ada", "grace", 404, "ada"},
		{"no such ticket", "01ZZZZZZZZZZZZZZZZZZZZZZZZ", "", "grace", 404, ""},
	} {
		w := webDo(t, h, "PATCH", "/api/tickets/"+c.id, `{"assignee":"`+c.to+`","was":"`+c.was+`"}`)
		if w.Code != c.code || strings.Contains(w.Body.String(), "unsent") {
			t.Errorf("%s: %d %s; want %d", c.name, w.Code, w.Body, c.code)
		}
		if strings.HasPrefix(c.id, "01Z") {
			continue
		}
		var d web.TicketDetail
		webGet(t, h, "/api/tickets/"+c.id, &d)
		if d.Assignee != c.want {
			t.Errorf("%s: the page shows %q; want %q", c.name, d.Assignee, c.want)
		}
	}
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := jsonOf(t, grace, "show", pulled); got["assignee"] != "Grace Hopper" || got["updated_by"] != "ada" {
		t.Errorf("grace sees %v by %v", got["assignee"], got["updated_by"])
	}
	if got := jsonOf(t, grace, "show", onRef); got["assignee"] != "" || got["ready"] != false {
		t.Errorf("grace sees %v, ready %v; want nobody's, not ready", got["assignee"], got["ready"])
	}
	if len(ticketFiles(t, ada)) != 1 {
		t.Errorf("files %v; a ticket on its ref gets none by being assigned", ticketFiles(t, ada))
	}
}

// Two clones, one behind: the page does not write an old state over a new one,
// and a remote that takes nothing changes nothing.
func TestAnAssigneeThatCannotBeWrittenSaysSo(t *testing.T) {
	ada, grace := twoBoards(t)
	id := createTicket(t, ada, "shared")
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runAndSend(t, grace, "pull", id); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	_, h := pageOn(t, ada) // ada has not fetched: her page shows nobody
	w := webDo(t, h, "PATCH", "/api/tickets/"+id, `{"assignee":"ada","was":""}`)
	if w.Code != 409 || !strings.Contains(w.Body.String(), "grace") {
		t.Errorf("taken meanwhile: %d %s", w.Code, w.Body)
	}
	denyPushes(t, ada)
	w = webDo(t, h, "PATCH", "/api/tickets/"+id, `{"assignee":"ada","was":"grace"}`)
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "you may only read here") {
		t.Errorf("push refused: %d %s", w.Code, w.Body)
	}
	var d web.TicketDetail
	if webGet(t, h, "/api/tickets/"+id, &d); d.Assignee != "grace" {
		t.Errorf("refused, yet the page shows %q", d.Assignee)
	}
}

// Tickets created at the same moment go out with one push, whoever makes it:
// each is answered as sent, and none leaves a file behind.
func TestTicketsCreatedAtOnceAreAllSent(t *testing.T) {
	ada, _ := twoBoards(t)
	_, h := pageOn(t, ada)
	const n = 6
	got := make(chan string, n)
	for range n {
		go func() { got <- webDo(t, h, "POST", "/api/tickets", wholeTicket).Body.String() }()
	}
	for range n {
		if body := <-got; !strings.Contains(body, `"handle"`) || strings.Contains(body, "unsent") || strings.Contains(body, "warning") {
			t.Errorf("answered %s", body)
		}
	}
	if files := ticketFiles(t, ada); len(files) != 0 {
		t.Errorf("files left here: %v", files)
	}
	if ids, err := (&gitref.Repo{Dir: ada}).List(); err != nil || len(ids) != n {
		t.Errorf("%d tickets on refs, %v; want %d", len(ids), err, n)
	}
}

// A board's template brings a checklist of its own. Every item the form or
// --dod gives goes into it.
func TestATemplateKeepsEveryItemOfTheDefinitionOfDone(t *testing.T) {
	ada, _ := twoBoards(t)
	tpl := "# x\n\n## Definition of Done\n\n- [ ] the docs say it,\n  in German too\n- [ ] <https://ci.example/job>\n\n## Plan\n"
	if err := os.WriteFile(filepath.Join(ada, ".jaira", "template.md"), []byte(tpl), 0o644); err != nil {
		t.Fatal(err)
	}
	_, h := pageOn(t, ada)
	byCommand := jsonOf(t, ada, "create", "Pay later", "--dod", "the option is there", "--dod", "an invoice goes out")["id"].(string)
	for name, id := range map[string]string{"page": createOn(t, h, wholeTicket).ID, "command": byCommand} {
		var d web.TicketDetail
		webGet(t, h, "/api/tickets/"+id, &d)
		var got []string
		for _, c := range d.DoD {
			got = append(got, c.Text)
		}
		if want := []string{"the docs say it,", "<https://ci.example/job>", "the option is there", "an invoice goes out"}; !slices.Equal(got, want) {
			t.Errorf("%s: %q; want %q", name, got, want)
		}
	}
}

// The queue stops at the first write a host denies. A ticket behind it is
// told that reason too, a new one and one given to somebody.
func TestEveryDeniedWriteSaysWhy(t *testing.T) {
	const denial = "You are not allowed to push code to this project."
	ada, _ := twoBoards(t)
	pulled := createTicket(t, ada, "with a file")
	if out, err := runAndSend(t, ada, "pull", pulled); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	allow := refusePushes(t, ada, denial)
	_, h := pageOn(t, ada)
	for i := range 3 {
		if c := createOn(t, h, wholeTicket); !strings.Contains(c.Unsent, denial) || strings.Contains(c.Unsent, "gitref") {
			t.Errorf("ticket %d: unsent = %q; want the host's words", i+1, c.Unsent)
		}
	}
	w := webDo(t, h, "PATCH", "/api/tickets/"+pulled, `{"assignee":"grace","was":"ada"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), denial) {
		t.Errorf("assignee: %d %s", w.Code, w.Body)
	}
	if st := syncOn(t, h); !strings.Contains(st.PushError, denial) {
		t.Errorf("sync record: %q", st.PushError)
	}
	allow()
	w = webDo(t, h, "PATCH", "/api/tickets/"+pulled, `{"assignee":"ada","was":"grace"}`)
	if ids, err := (&gitref.Repo{Dir: ada}).List(); w.Code != 200 || strings.Contains(w.Body.String(), "unsent") || err != nil || len(ids) != 4 {
		t.Errorf("allowed again: %d %s, %d tickets on refs, %v", w.Code, w.Body, len(ids), err)
	}
}

// What is answered is what became of this ticket, not of the queue.
func TestTheAnswerToAnAssigneeIsAboutThatTicket(t *testing.T) {
	ada, grace := twoBoards(t)
	shared, onRef := createTicket(t, ada, "shared"), createTicket(t, ada, "on its ref")
	if out, err := runAndSend(t, ada, "pull", shared); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	_, theirs := pageOn(t, grace)
	src, h := pageOn(t, ada)
	if w := webDo(t, theirs, "PATCH", "/api/tickets/"+shared, `{"assignee":"grace","was":"ada"}`); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := webDo(t, h, "PATCH", "/api/tickets/"+shared, `{"assignee":"Linus","was":"ada"}`); w.Code != 409 {
		t.Errorf("grace wrote it first: %d %s; want 409", w.Code, w.Body)
	}

	// A write of another ticket nothing can send: this one went out.
	if err := src.refs.Record("01ZZZZZZZZZZZZZZZZZZZZZZZZ", []byte("x")); err != nil {
		t.Fatal(err)
	}
	refuseOnly(t, ada, "01ZZZZZZZZZZZZZZZZZZZZZZZZ")
	w := webDo(t, h, "PATCH", "/api/tickets/"+onRef, `{"assignee":"grace","was":""}`)
	if w.Code != 200 || strings.Contains(w.Body.String(), "unsent") {
		t.Errorf("on its ref: %d %s; want it sent", w.Code, w.Body)
	}
	if st := syncOn(t, h); st.PushError == "" {
		t.Error("the sync record hides the write that is stuck")
	}
}

// Another push of the page may send the write between its being queued and its
// own push. Sent or lost, the answer is about this write.
func TestAWriteAnotherFlushTookAlong(t *testing.T) {
	ada, grace := twoBoards(t)
	id := createTicket(t, ada, "shared")
	if out, err := runAndSend(t, ada, "pull", id); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	_, theirs := pageOn(t, grace)
	src, _ := pageOn(t, ada)
	write := func(who string) error {
		tk, err := src.s.Mutate(id, func(t *ticket.Ticket) error { return t.Doc().SetScalar(ticket.FieldAssignee, who) })
		if err != nil {
			t.Fatal(err)
		}
		_ = src.push()
		return sendFile(src.refs, tk)
	}
	if err := write("Linus"); err != nil {
		t.Errorf("sent by the other push: %v", err)
	}
	if w := webDo(t, theirs, "PATCH", "/api/tickets/"+id, `{"assignee":"grace","was":"Linus"}`); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if err := write("ada"); !errors.Is(err, gitref.ErrRaceLost) {
		t.Errorf("lost in the other push: %v; want a lost race", err)
	}
}

// The stamp has seconds: a write that takes the one before it back at once is a
// state the ref has had, and lost all the same when somebody else wrote first.
func TestALostWriteThatSaysWhatTheRefOnceSaidIsLost(t *testing.T) {
	ada, grace := twoBoards(t)
	id := createTicket(t, ada, "shared")
	if out, err := runAndSend(t, ada, "pull", id); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	src, _ := pageOn(t, ada)
	first, err := src.s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := src.s.Mutate(id, func(t *ticket.Ticket) error { return t.Doc().SetScalar(ticket.FieldAssignee, "Linus") }); err != nil {
		t.Fatal(err)
	}
	if err := src.push(); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	_, theirs := pageOn(t, grace)
	if w := webDo(t, theirs, "PATCH", "/api/tickets/"+id, `{"assignee":"grace","was":"Linus"}`); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if err := src.refs.Record(id, first.Doc().Bytes()); err != nil {
		t.Fatal(err)
	}
	if !src.refs.Repo.Had(id, first.Doc().Bytes()) {
		t.Fatal("the ref never had this state, so the test shows nothing")
	}
	_ = src.push()
	if err := sendFile(src.refs, first); !errors.Is(err, gitref.ErrRaceLost) {
		t.Errorf("lost in the other push: %v; want a lost race", err)
	}
}

// refuseOnly makes the bare remote of clone refuse one ticket's ref.
func refuseOnly(t *testing.T, clone, id string) {
	t.Helper()
	bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	hook := filepath.Join(bare, "hooks", "update")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\ncase $1 in *"+id+") exit 1;; esac\n"), 0o755); err != nil {
		t.Fatal(err)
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
	src, _ := pageOn(t, grace)
	if _, err := src.refs.Rewrite(moved, func(t *ticket.Ticket) error { return t.Doc().SetScalar(ticket.FieldStatus, "elsewhere") }); err != nil {
		t.Fatal(err)
	}
	_, h := pageOn(t, ada)
	for name, id := range map[string]string{"rejected": rejected, "in an unknown lane": moved} {
		if w := webDo(t, h, "PATCH", "/api/tickets/"+id, `{"assignee":"ada","was":""}`); w.Code != 409 {
			t.Errorf("%s: %d %s; want 409", name, w.Code, w.Body)
		}
		if raw := gitOut(t, ada, "show", gitref.RefName(id)+":"+id+".md"); strings.Contains(raw, "assignee: ada") {
			t.Errorf("%s, and assigned:\n%s", name, raw)
		}
	}
}

// The form names the lane the ticket really lands in: a template may put it on
// another board.
func TestTheFormNamesTheLaneOfTheTemplatesBoard(t *testing.T) {
	ada, _ := twoBoards(t)
	video := filepath.Join(ada, ".jaira", "boards", "video", "lanes")
	if err := os.MkdirAll(video, 0o755); err != nil {
		t.Fatal(err)
	}
	for p, body := range map[string]string{
		filepath.Join(video, "script.md"):           "---\nid: script\n---\n",
		filepath.Join(ada, ".jaira", "template.md"): "---\nboard: video\n---\n# x\n",
	} {
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, h := pageOn(t, ada)
	var f web.Form
	webGet(t, h, "/api/form", &f)
	var d web.TicketDetail
	webGet(t, h, "/api/tickets/"+createOn(t, h, wholeTicket).ID, &d)
	if f.Lane != "script" || d.Lane != "script" {
		t.Errorf("the form says %q, the ticket is in %q; want script", f.Lane, d.Lane)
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
		if err := webRefusal(fmt.Errorf("A3K9QP: %w", refusal)); !errors.Is(err, web.ErrConflict) {
			t.Errorf("%v: not a conflict: %v", refusal, err)
		}
	}
}
