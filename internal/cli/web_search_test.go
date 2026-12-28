package cli

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"testing"

	"github.com/BeMuCa/jaira/core/web"
)

// board?q= hides, never drops; the marks and the default lane ride along.
func TestWebBoardFilterHidesAndKeepsEveryTicket(t *testing.T) {
	b := newWriteBoard(t)
	hit := b.create("Fix the <b> login 🎉")
	other := b.create("Something else")
	for q, want := range map[string][]string{
		"":              nil,
		"login":         {other},
		"title:<b>":     {other},
		"nothing-at-al": {hit, other},
		`user:"`:        nil,
	} {
		src := webSrc(t, b.dir)
		board, err := src.Board("", q)
		if err != nil {
			t.Fatal(err)
		}
		hidden := map[string]bool{}
		n := 0
		for _, ts := range board.Tickets {
			for _, tk := range ts {
				n++
				hidden[tk["id"].(string)] = tk["card"].(web.Card).Hidden
			}
		}
		if n != 2 {
			t.Errorf("%q: the answer holds %d tickets, want both", q, n)
		}
		for _, id := range []string{hit, other} {
			if hidden[id] != slices.Contains(want, id) {
				t.Errorf("%q: hidden[%s] = %v", q, id, hidden[id])
			}
		}
	}
	board, err := webSrc(t, b.dir).Board("", "title:login")
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Marks) != 1 || board.Marks[0].Field != "title" || board.Marks[0].Text != "login" {
		t.Errorf("marks = %v", board.Marks)
	}
}

// Search finds a filed ticket by a word of its body, on the board's filter.
func TestWebSearchFindsFiledTickets(t *testing.T) {
	b := newWriteBoard(t)
	filed := b.create("Old work")
	b.want(200, "POST", "/"+filed+"/dod", `{"items":["zebracrossing painted"]}`)
	b.want(200, "POST", "/"+filed+"/archive", "")
	logged := b.create("Finished zebracrossing")
	b.want(200, "POST", "/"+logged+"/move", `{"to":"done","force":true}`)
	b.want(200, "POST", "/"+logged+"/logbook", "")
	open := b.create("Open zebracrossing")
	src := webSrc(t, b.dir)
	hits, more, err := src.Search(context.Background(), "zebracrossing", 50)
	if err != nil {
		t.Fatal(err)
	}
	place := map[string]string{}
	for _, h := range hits {
		place[h.ID] = h.Place
	}
	if len(hits) != 3 || more || place[logged] != "logbook" || place[filed] != "archive" || place[open] == "" {
		t.Errorf("hits = %+v", hits)
	}
	if hits, more, _ := src.Search(context.Background(), "zebracrossing", 1); len(hits) != 1 || !more {
		t.Errorf("limit 1: %d hits, more %v", len(hits), more)
	}
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := src.Search(gone, "zebracrossing", 50); !errors.Is(err, context.Canceled) {
		t.Errorf("a search nobody waits for: %v", err)
	}
	var res web.SearchResult
	hubGet(t, b.h, "/api/search?q="+url.QueryEscape("zebracrossing"), &res)
	if len(res.Results) != 3 || res.Results[0].Repo == "" || len(res.Errors) != 0 {
		t.Errorf("api = %+v", res)
	}
}

// A ticket rejected on its ref has no file in any clone, and search still
// finds it, as show does.
func TestWebSearchFindsATicketRejectedOnlyOnItsRef(t *testing.T) {
	ada, grace := twoBoards(t)
	id := createTicket(t, ada, "Rejected zebracrossing")
	b := hubOver(t, ada)
	b.want(200, "POST", "/"+id+"/reject", `{"why":"nobody needs it","version":`+quote(b.want(200, "GET", "/"+id, "")["version"].(string))+`}`)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("fetch: %v\n%s", err, out)
	}
	for _, dir := range []string{ada, grace} {
		hits, _, err := webSrc(t, dir).Search(context.Background(), "zebracrossing", 50)
		if err != nil {
			t.Fatal(err)
		}
		if len(hits) != 1 || hits[0].ID != id || hits[0].Place != "rejected" {
			t.Errorf("hits = %+v, want the ticket, marked rejected", hits)
		}
	}
}

// epic:<name> narrows the board and the search alike, to the members and what
// follows them.
func TestWebBoardAndSearchFilterByEpic(t *testing.T) {
	dir, _ := twoBoards(t)
	member := createTicket(t, dir, "Login form")
	follow := createTicket(t, dir, "Login errors")
	other := createTicket(t, dir, "Export")
	for _, args := range [][]string{
		{"pull", follow},
		{"set", follow, "follows=" + member},
		{"epic", "create", "magic-login", "--title", "Magic login"},
		{"epic", "add", "magic-login", member},
	} {
		if out, err := runCLI(t, dir, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	src := webSrc(t, dir)
	board, err := src.Board("", "epic:Magic-Login")
	if err != nil {
		t.Fatal(err)
	}
	shown := []string{}
	for _, ts := range board.Tickets {
		for _, tk := range ts {
			if !tk["card"].(web.Card).Hidden {
				shown = append(shown, tk["id"].(string))
			}
		}
	}
	want := []string{member, follow}
	slices.Sort(shown)
	slices.Sort(want)
	if !slices.Equal(shown, want) {
		t.Errorf("board shows %v, want %v (not %s)", shown, want, other)
	}
	for q, want := range map[string][]string{"epic:magic-login": want, `epic:"magic login"`: {}} {
		hits, _, err := src.Search(context.Background(), q, 50)
		if err != nil {
			t.Fatal(err)
		}
		got := []string{}
		for _, h := range hits {
			got = append(got, h.ID)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("search %q = %v, want %v", q, got, want)
		}
	}
}
