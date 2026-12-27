package cli

import (
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// A move names the lane the page showed: a ticket that left it is refused and
// its file stays byte for byte, with force or without.
func TestWebMoveRefusesATicketThatLeftTheLaneShown(t *testing.T) {
	b := newWriteBoard(t)
	gone, stays := b.create("Gone elsewhere"), b.create("Stays")
	for _, id := range []string{gone, stays} {
		b.want(200, "POST", "/"+id+"/move", `{"to":"todo","from":"backlog"}`)
	}
	b.setLane(gone, "in-progress")
	before, _ := os.ReadFile(b.load(gone).Path)

	for _, body := range []string{
		`{"to":"backlog","from":"todo"}`,
		`{"to":"backlog","from":"todo","force":true}`,
		`{"to":"human","from":"todo","question":"lost?","reason":"lost","note":"lost"}`,
		`{"to":"todo","from":"backlog","question":"lost?"}`,
	} {
		ans := b.want(409, "POST", "/"+gone+"/move", body)
		if msg, _ := ans["error"].(string); !strings.Contains(msg, "in-progress") {
			t.Errorf("%s: %q does not name the lane it is in", body, msg)
		}
		if ans["force_allowed"] != nil {
			t.Errorf("%s: offers force: %v", body, ans)
		}
	}

	ans := b.want(200, "POST", "/move", `{"ids":`+quote2([]string{gone, stays})+
		`,"to":"backlog","force":true,"from":{"`+gone+`":"todo","`+stays+`":"todo"}}`)
	res := ans["results"].([]any)
	first, second := res[0].(map[string]any), res[1].(map[string]any)
	if first["moved"] == true || !strings.Contains(first["error"].(string), "in-progress") || second["moved"] != true {
		t.Errorf("bulk = %v", res)
	}
	if after, _ := os.ReadFile(b.load(gone).Path); string(after) != string(before) {
		t.Errorf("a refused ticket was written:\n%s\n---\n%s", before, after)
	}
	b.want(400, "POST", "/move", `{"ids":["`+stays+`"],"to":"todo","from":{"nobody":"todo"}}`)
	// Without the field the request is what it always was.
	b.want(200, "POST", "/"+gone+"/move", `{"to":"todo"}`)
}

// The from lane belongs to the ticket, not to the spelling of its id: no entry
// of from is dropped, however ids and from spell the ticket.
func TestWebBulkMoveFromIsKeyedByTicket(t *testing.T) {
	b := newWriteBoard(t)
	// h is the handle, f the full id, p a prefix, l the handle in lower case;
	// g is in in-progress, so "todo" is the stale claim.
	const stale, right = "todo", "in-progress"
	type from = [][2]string
	for _, c := range []struct {
		name string
		ids  []string
		from from
		code int // of the ticket's result; 0 moves
	}{
		{"handle first, full id keyed", []string{"h", "f"}, from{{"f", stale}}, 409},
		{"full id first, handle keyed", []string{"f", "h"}, from{{"h", stale}}, 409},
		{"first spelling keyed", []string{"h", "f"}, from{{"h", stale}}, 409},
		{"keyed by a spelling ids lacks", []string{"h"}, from{{"f", stale}}, 409},
		{"prefix keyed", []string{"f"}, from{{"p", stale}}, 409},
		{"lower case keyed", []string{"f"}, from{{"l", stale}}, 409},
		{"lower case sent", []string{"l"}, from{{"h", stale}}, 409},
		{"both keyed, equal and stale", []string{"h", "f"}, from{{"h", stale}, {"f", stale}}, 409},
		{"both keyed, equal and right", []string{"h", "f"}, from{{"h", right}, {"f", right}}, 0},
		{"both keyed, different", []string{"h", "f"}, from{{"h", right}, {"f", stale}}, 400},
		{"both keyed, different, other order", []string{"f", "h"}, from{{"h", right}, {"f", stale}}, 400},
		{"both keyed, one empty", []string{"h", "f"}, from{{"h", ""}, {"f", right}}, 400},
	} {
		g, stays := b.create("Gone "+c.name), b.create("Stays "+c.name)
		b.setLane(g, right)
		b.setLane(stays, stale)
		spell := map[string]string{"h": ticket.Handle(g), "f": g, "p": g[:len(g)-2], "l": strings.ToLower(ticket.Handle(g))}
		ids := []string{}
		for _, k := range c.ids {
			ids = append(ids, spell[k])
		}
		entries := []string{quote(stays) + ":" + quote(stale)}
		for _, e := range c.from {
			entries = append(entries, quote(spell[e[0]])+":"+quote(e[1]))
		}
		body := `{"ids":` + quote2(append(ids, stays)) + `,"to":"backlog","force":true,"from":{` + strings.Join(entries, ",") + `}}`
		before, _ := os.ReadFile(b.load(g).Path)
		res := b.want(200, "POST", "/move", body)["results"].([]any)
		if len(res) != 2 || res[1].(map[string]any)["moved"] != true {
			t.Fatalf("%s: results = %v", c.name, res)
		}
		first := res[0].(map[string]any)
		status, _ := first["status"].(float64)
		if int(status) != c.code || (first["moved"] == true) != (c.code == 0) {
			t.Errorf("%s: result = %v; want status %d", c.name, first, c.code)
		}
		if after, _ := os.ReadFile(b.load(g).Path); c.code != 0 && string(after) != string(before) {
			t.Errorf("%s: a refused ticket was written", c.name)
		}
	}

	// A key that resolves to no ticket: named by ids it is that ticket's own
	// result, not named by ids the request is refused and nothing moves.
	stays := b.create("Beside a stranger")
	b.setLane(stays, stale)
	res := b.want(200, "POST", "/move", `{"ids":["nobody",`+quote(stays)+
		`],"to":"backlog","from":{"nobody":"todo",`+quote(stays)+`:"todo"}}`)["results"].([]any)
	if res[0].(map[string]any)["status"] != 404.0 || res[1].(map[string]any)["moved"] != true {
		t.Errorf("unresolvable: %v", res)
	}
	b.setLane(stays, stale)
	for _, key := range []string{"nobody", "", b.create("Not named")} {
		b.want(400, "POST", "/move", `{"ids":[`+quote(stays)+`],"to":"backlog","from":{`+quote(key)+`:"todo"}}`)
	}
	if got := b.load(stays).Status; got != stale {
		t.Errorf("a refused request moved a ticket to %s", got)
	}
}

// Two servers on one board share no mutex, only the ticket's lock file: of two
// moves made from the same lane exactly one lands.
func TestWebMoveTwoWritersFromOneLane(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Fought over")
	for round := range 20 {
		b.setLane(id, "todo")
		var wg sync.WaitGroup
		errs := make([]error, 2)
		start := make(chan struct{})
		for i, to := range []string{"backlog", "in-progress"} {
			src := webSrc(t, b.dir)
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				_, errs[i] = src.Move(id, web.MoveInput{To: to, From: "todo"})
			}()
		}
		close(start)
		wg.Wait()
		if (errs[0] == nil) == (errs[1] == nil) {
			t.Fatalf("round %d: want one move and one refusal, got %v and %v", round, errs[0], errs[1])
		}
	}
}

// Naming the lane changes nothing else: a move the gate refuses still keeps
// what was typed for it.
func TestWebMoveFromKeepsTypedFieldsOfAGateRefusal(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Half answered")
	b.setLane(id, "in-progress")
	b.want(409, "POST", "/"+id+"/move", `{"to":"signoff","from":"in-progress","what":"typed"}`)
	if got := b.load(id); got.Status != "in-progress" || got.Outcome.What != "typed" {
		t.Errorf("status %q, outcome-what %q", got.Status, got.Outcome.What)
	}
}

// elsewhere is the one thing that tells the page a retry of a 409 is pointless:
// it is set for a ticket that left its lane and for no other conflict.
func TestWebBulkMoveNamesElsewhereOnly(t *testing.T) {
	one := func(b *writeBoard, id, body string) map[string]any {
		t.Helper()
		ans := b.want(200, "POST", "/move", `{"ids":[`+quote(id)+`],`+body+`}`)
		return ans["results"].([]any)[0].(map[string]any)
	}
	check := func(name string, got map[string]any, elsewhere bool, says string) {
		t.Helper()
		msg, _ := got["error"].(string)
		if got["status"] != 409.0 || (got["elsewhere"] == true) != elsewhere || !strings.Contains(msg, says) {
			t.Errorf("%s: %v; want 409, elsewhere %v, a message with %q", name, got, elsewhere, says)
		}
	}

	b := newWriteBoard(t)
	gone, typed := b.create("Gone elsewhere"), b.create("Typed once")
	b.setLane(gone, "in-progress")
	b.setLane(typed, "todo")
	check("moved meanwhile", one(b, gone, `"to":"backlog","from":{`+quote(gone)+`:"todo"}`), true, "in-progress")
	// The refused move keeps the typed outcome, so a corrected one is not its.
	one(b, typed, `"to":"done","from":{`+quote(typed)+`:"todo"},"what":"first"`)
	check("outcome not yours", one(b, typed, `"to":"done","force":true,"from":{`+quote(typed)+`:"todo"},"what":"second"`), false, "already holds")

	// A teammate wrote the ticket and this clone fetched: the file is older
	// than its ref.
	t.Setenv("JAIRA_USER", "ada")
	clone := cloneWithRemotes(t, "origin")
	h := ticketIn(t, clone, "noted meanwhile")
	if out, err := runCLI(t, clone, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	if out, err := runCLI(t, clone, "move", h, "--to", "human", "--question", "q", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	flushRefs()
	old := hubOver(t, clone)
	tk := old.load(h)
	fileSays(t, tk.Path, "human", "2000-01-01T00:00:00Z")
	// It moves on its ref (6WAKAA), and the old file stays.
	was, _ := os.ReadFile(tk.Path)
	if got := one(old, tk.ID, `"to":"todo","note":"long","from":{`+quote(tk.ID)+`:"human"}`); got["moved"] != true {
		t.Errorf("file older than its ref: %v", got)
	}
	if now, _ := os.ReadFile(tk.Path); string(now) != string(was) {
		t.Errorf("the old file was written:\n%s", now)
	}
}
