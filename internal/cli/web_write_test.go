package cli

import (
	"encoding/json"
	"net/http"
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
	bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	hook := filepath.Join(bare, "hooks", "pre-receive")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'you may only read here' >&2\nexit 1\n"), 0o755); err != nil {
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
	if w := webDo(t, h, "PATCH", "/api/tickets/"+c.ID, `{"assignee":"ada","was":"grace"}`); w.Code != 200 || strings.Contains(w.Body.String(), "push_error") {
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
		if w.Code != c.code || strings.Contains(w.Body.String(), "push_error") {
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
