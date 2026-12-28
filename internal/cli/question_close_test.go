package cli

import (
	"strconv"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// asks puts a new ticket in lane with an open question.
func (b *writeBoard) asks(lane string) string {
	b.t.Helper()
	id := b.create("Asks")
	b.setLane(id, lane)
	if out, err := runCLI(b.t, b.dir, "set", id, "question=blue or red?"); err != nil {
		b.t.Fatalf("set: %v\n%s", err, out)
	}
	return id
}

// closed wants id's question emptied and its text in exactly one note.
func (b *writeBoard) closed(id string) {
	b.t.Helper()
	tk := b.load(id)
	if tk.Question != "" {
		b.t.Errorf("question = %q, want empty", tk.Question)
	}
	if n := strings.Count(tk.Body, "Question was: blue or red?"); n != 1 {
		b.t.Errorf("%d notes hold the question, want 1:\n%s", n, tk.Body)
	}
}

func TestMoveCommandClosesTheQuestion(t *testing.T) {
	b := newWriteBoard(t)
	id := b.asks("human")
	if out, err := runCLI(t, b.dir, "move", id, "--to", "in-progress"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	if got := jsonCLI(t, b.dir, "show", id); got["question"] != "" {
		t.Errorf("show --json reads question %v", got["question"])
	}
	b.closed(id)

	// A question a worker sets in a work lane stays over a move.
	if out, err := runCLI(t, b.dir, "set", id, "question=still open?"); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	if out, err := runCLI(t, b.dir, "move", id, "--to", "todo"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	if got := b.load(id).Question; got != "still open?" {
		t.Errorf("question after a move between work lanes = %q", got)
	}
}

func TestWebMovesCloseTheQuestion(t *testing.T) {
	b := newWriteBoard(t)

	moved := b.asks("human")
	b.want(200, "POST", "/"+moved+"/move", `{"to":"in-progress","note":"go on"}`)
	b.closed(moved)

	one, two := b.asks("human"), b.asks("human")
	b.want(200, "POST", "/move", `{"ids":`+quote2([]string{one, two})+`,"to":"in-progress","note":"go on"}`)
	b.closed(one)
	b.closed(two)

	answered := b.asks("human")
	b.want(200, "POST", "/"+answered+"/move",
		`{"to":"in-progress","from":"human","note":"blue\n\nQuestion was: blue or red?","answers":"blue or red?"}`)
	b.closed(answered)
	if n := len(ticket.Notes(b.load(answered).Body)); n != 1 {
		t.Errorf("an answer wrote %d notes, want its own only", n)
	}

	givenBack := b.asks("human")
	b.want(200, "POST", "/"+givenBack+"/move", `{"to":"todo","from":"human","note":"not yet"}`)
	b.closed(givenBack)
}

// A page says which question it showed, "" for none. One it did not show stays
// in the field, unnoted; a page that says nothing keeps the read at the move.
func TestWebMoveEmptiesOnlyTheQuestionShown(t *testing.T) {
	b := newWriteBoard(t)
	moves := []struct{ name, path, body string }{
		{"drag, m, Move it", "/move", `{"ids":["@"],"to":"in-progress","from":{"@":"human"},"note":"why","shown":{"@":SHOWN}}`},
		{"forced", "/move", `{"ids":["@"],"to":"done","from":{"@":"human"},"note":"why","force":true,"shown":{"@":SHOWN}}`},
		{"Give back", "/@/move", `{"to":"todo","from":"human","note":"why","shown":SHOWN}`},
		{"Answer", "/@/move", `{"to":"in-progress","from":"human","note":"why","answers":SHOWN,"shown":SHOWN}`},
	}
	for _, m := range moves {
		for _, shown := range []string{"old?", ""} {
			id := b.asks("human") // another session asked since the page was drawn
			fill := strings.NewReplacer("@", id, "SHOWN", strconv.Quote(shown)).Replace
			b.want(200, "POST", fill(m.path), fill(m.body))
			tk := b.load(id)
			if tk.Status == "human" || tk.Question != "blue or red?" || strings.Contains(tk.Body, "Question was: blue or red?") {
				t.Errorf("%s, shown %q: status %q, question %q\n%s", m.name, shown, tk.Status, tk.Question, tk.Body)
			}
		}
		id := b.asks("human")
		fill := strings.NewReplacer("@", id, "SHOWN", strconv.Quote("blue or red?")).Replace
		b.want(200, "POST", fill(m.path), fill(m.body))
		b.closed(id)
	}
}
