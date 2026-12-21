package cli

import (
	"os"
	"strings"
	"sync"
	"testing"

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
