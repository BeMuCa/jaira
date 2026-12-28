package move

import (
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/ticket"
)

// asking is a ticket with everything the gates of the default board want, so a
// plain move out of from is refused for nothing this file is about.
func asking(t *testing.T, s *ticket.Store, from, question string) *ticket.Ticket {
	t.Helper()
	tk := mk(t, s, map[string]string{
		ticket.FieldStatus: from, ticket.FieldAssignee: "berk",
		ticket.FieldGoal: "g", ticket.FieldContext: "c", ticket.FieldDoD: "d",
		ticket.FieldOutcomeWhat: "w", ticket.FieldOutcomeWhy: "y", ticket.FieldOutcomeResolves: "r",
	})
	got, err := s.Mutate(tk.ID, func(t *ticket.Ticket) error {
		return t.Doc().SetScalar(ticket.FieldQuestion, question)
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func notes(tk *ticket.Ticket) (all []string) {
	for _, n := range ticket.Notes(tk.Body) {
		all = append(all, n.Text)
	}
	return all
}

func kept(tk *ticket.Ticket) int {
	return strings.Count(strings.Join(notes(tk), "\n"), "Question was: ")
}

func moved(t *testing.T, s *ticket.Store, env gate.Env, id string, req Request) *ticket.Ticket {
	t.Helper()
	req.Actor = "berk"
	res, err := Move(s, env, id, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Refused) > 0 {
		t.Fatalf("refused: %v", res.Refused.Err())
	}
	got, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// The question field says one thing: a question is open now. Leaving the lane
// that asks for one empties it and keeps the text in one note; no other move
// touches it.
func TestMoveEmptiesTheQuestionOnLeavingAQuestionLane(t *testing.T) {
	cases := []struct {
		name, from, to, question string
		// twoQuestionLanes makes signoff ask for a question too.
		twoQuestionLanes bool
		req              Request
		want             string // the field afterwards
		note             string // the one kept line, "" for none
		others           int    // lines like it the move's own note brings
	}{
		{name: "to in-progress", from: "human", to: "in-progress", question: "blue or red?", note: "blue or red?"},
		{name: "to signoff", from: "human", to: "signoff", question: "blue or red?", note: "blue or red?"},
		{name: "parked", from: "human", to: "blocked", question: "blue or red?", req: Request{Reason: "x"}, note: "blue or red?"},
		{name: "to done", from: "human", to: "done", question: "blue or red?", note: "blue or red?"},
		{name: "back to todo", from: "human", to: "todo", question: "blue or red?", note: "blue or red?"},
		{name: "work to work", from: "in-progress", to: "todo", question: "which?", want: "which?"},
		{name: "work to parked", from: "in-progress", to: "blocked", question: "which?", req: Request{Reason: "x"}, want: "which?"},
		{name: "work to done", from: "in-progress", to: "done", question: "which?", want: "which?"},
		{name: "a question given with the move", from: "human", to: "in-progress", question: "old?",
			req: Request{Question: "new?"}, want: "new?", note: "old?"},
		{name: "question lane to question lane", from: "human", to: "signoff", question: "which?", twoQuestionLanes: true, want: "which?"},
		{name: "a newer question than the one answered", from: "human", to: "in-progress", question: "new?",
			req: Request{Answers: "old?"}, want: "new?", note: "old?"},
		{name: "the note holds it already", from: "human", to: "in-progress", question: "blue  or\nred?",
			req: Request{Note: "blue\n\nQuestion was: blue or red?", Answers: "blue  or\nred?"}, note: "blue or red?"},
		{name: "a note that only starts like it", from: "human", to: "in-progress", question: "why",
			req: Request{Note: "Question was: why not"}, note: "why", others: 1},
		{name: "after the move's own note", from: "human", to: "in-progress", question: "why?",
			req: Request{Note: "send back"}, note: "why?"},
		{name: "several lines that read like structure", from: "human", to: "in-progress",
			question: "a?\n## Definition of Done\n- [ ] not an item", note: "a? ## Definition of Done - [ ] not an item"},
		{name: "blank", from: "human", to: "in-progress", question: "  \n "},
		{name: "none", from: "human", to: "in-progress"},
	}
	for _, c := range cases {
		for _, force := range []bool{false, true} {
			name := c.name
			if force {
				name += ", forced"
			}
			t.Run(name, func(t *testing.T) {
				s, env := fixture(t)
				if c.twoQuestionLanes {
					l, _ := env.Lanes.Get("signoff")
					l.RequiresQuestion = true
				}
				tk := asking(t, s, c.from, c.question)
				req := c.req
				req.To, req.Force = c.to, force
				if req.Question != "" {
					q := req.Question
					req.Stage = func(t *ticket.Ticket) error { return t.Doc().SetScalar(ticket.FieldQuestion, q) }
				}
				// The gates on the way into done are not this test's.
				if c.to == "done" {
					req.Force = true
				}
				got := moved(t, s, env, tk.ID, req)
				if got.Question != c.want {
					t.Errorf("question = %q, want %q", got.Question, c.want)
				}
				all := strings.Join(notes(got), "\n")
				n := c.others
				if c.note != "" {
					n++
					if !strings.Contains(all+"\n", "Question was: "+c.note+"\n") {
						t.Errorf("notes %q lack the line for %q", all, c.note)
					}
				}
				if kept(got) != n {
					t.Errorf("%d 'Question was:' lines, want %d: %q", kept(got), n, all)
				}
				if req.Note != "" && len(notes(got)) != 1 {
					t.Errorf("%d notes, want the question inside the move's own: %q", len(notes(got)), notes(got))
				}
				if len(got.DoDItems) != 0 {
					t.Errorf("the note added checklist items: %v", got.DoDItems)
				}
			})
		}
	}
}

// A question another session sets between the read and the write stays, and
// the text that was read is kept beside it.
func TestMoveKeepsAQuestionSetMeanwhile(t *testing.T) {
	s, env := fixture(t)
	tk := asking(t, s, "human", "old?")
	other, err := ticket.At(s.Root)
	if err != nil {
		t.Fatal(err)
	}
	got := moved(t, s, env, tk.ID, Request{
		To: "in-progress", From: "human",
		Stage: func(staged *ticket.Ticket) error {
			// The first call is on the read copy, ahead of the write's lock.
			now, err := other.Load(tk.ID)
			if err != nil || now.Question != "old?" {
				return err
			}
			_, err = other.Mutate(tk.ID, func(t *ticket.Ticket) error {
				return t.Doc().SetScalar(ticket.FieldQuestion, "new?")
			})
			return err
		},
	})
	if got.Question != "new?" {
		t.Fatalf("question = %q, want the newer one", got.Question)
	}
	if all := strings.Join(notes(got), "\n"); kept(got) != 1 || !strings.Contains(all+"\n", "Question was: old?\n") {
		t.Fatalf("notes = %q, want one 'Question was: old?' line", all)
	}
}

// Shown is what the caller's screen showed, "" for none: a question that
// differs was never read and stays, without a note about it.
func TestMoveEmptiesOnlyTheQuestionShown(t *testing.T) {
	s, env := fixture(t)
	for _, c := range []struct {
		field, shown, want string
		notes              int
	}{
		{"new?", "", "new?", 0},
		{"new?", "new?", "", 1},
		{"new?", "old?", "new?", 1}, // the one read is noted, the newer one stays
		{"", "old?", "", 0},
	} {
		tk := asking(t, s, "human", c.field)
		got := moved(t, s, env, tk.ID, Request{To: "in-progress", Shown: &c.shown})
		if got.Question != c.want || kept(got) != c.notes {
			t.Errorf("field %q shown %q: question %q, notes %q", c.field, c.shown, got.Question, notes(got))
		}
		if strings.Contains(strings.Join(notes(got), "\n"), "Question was: new?") != (c.shown == "new?") {
			t.Errorf("field %q shown %q: notes %q", c.field, c.shown, notes(got))
		}
	}
}

// A refused move changes neither the question nor the notes.
func TestRefusedMoveKeepsTheQuestion(t *testing.T) {
	s, env := fixture(t)
	tk := asking(t, s, "human", "which?")
	res, err := Move(s, env, tk.ID, Request{To: "blocked", Actor: "berk"}) // no reason
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Load(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Refused) == 0 || got.Question != "which?" || len(notes(got)) != 0 {
		t.Fatalf("refused=%d question=%q notes=%q", len(res.Refused), got.Question, notes(got))
	}
}

// Two processes moving the same ticket at once keep the question once.
func TestMoveKeepsOneNoteForTwoAtOnce(t *testing.T) {
	s, env := fixture(t)
	for i := range 10 {
		tk := asking(t, s, "human", "which?")
		errs := make(chan error, 2)
		start := make(chan struct{})
		for range 2 {
			own, err := ticket.At(s.Root)
			if err != nil {
				t.Fatal(err)
			}
			go func() {
				<-start
				_, err := Move(own, env, tk.ID, Request{To: "in-progress", Actor: "berk", Force: true})
				errs <- err
			}()
		}
		close(start)
		for range 2 {
			if err := <-errs; err != nil {
				t.Logf("one move refused: %v", err)
			}
		}
		got, err := s.Load(tk.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Question != "" || kept(got) != 1 {
			t.Fatalf("round %d: question %q, notes %q; want empty and one note", i, got.Question, notes(got))
		}
	}
}
