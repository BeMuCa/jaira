package move

import (
	"errors"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// The ticket says which lane it asked from until it goes on: parking it in between
// changes nothing, and a ticket that was parked asks from the lane it parked from.
func TestMoveRecordsTheLaneATicketAsksFrom(t *testing.T) {
	s, env := fullBoard(t)
	for name, c := range map[string]struct {
		path []string
		want string
	}{
		"asks":            {[]string{"human"}, "testing"},
		"asks and parked": {[]string{"human", "blocked", "human"}, "testing"},
		"parked and asks": {[]string{"blocked", "human"}, "testing"},
		"went on":         {[]string{"human", "in-progress"}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			tk := mk(t, s, map[string]string{ticket.FieldStatus: "testing", ticket.FieldAssignee: "berk"})
			var got *ticket.Ticket
			for _, to := range c.path {
				res, err := Move(s, env, tk.ID, Request{To: to, Actor: "berk", Force: true})
				if err != nil {
					t.Fatal(err)
				}
				got = res.Ticket
			}
			if got.AskedFrom != c.want {
				t.Errorf("asked from %q, want %q", got.AskedFrom, c.want)
			}
		})
	}
}

// Only a move that carries what the person did takes the question off.
func TestAnAnsweredMoveTakesTheQuestionOff(t *testing.T) {
	s, env := fullBoard(t)
	for _, answers := range []*ticket.Ticket{{Question: "test it", QuestionKind: ticket.KindTask}, nil} {
		tk := mk(t, s, map[string]string{ticket.FieldStatus: "human", ticket.FieldAssignee: "berk", ticket.FieldQuestion: "task: test it"})
		res, err := Move(s, env, tk.ID, Request{To: "in-progress", Actor: "berk", Force: true, Answers: answers, Note: "done"})
		if err != nil {
			t.Fatal(err)
		}
		if gone := res.Ticket.Question == ""; gone != (answers != nil) {
			t.Errorf("answered %v left the question %q", answers != nil, res.Ticket.Question)
		}
	}
}

// A question another session put there meanwhile is neither answered nor lost.
func TestAnAnswerToAnotherQuestionMovesNothing(t *testing.T) {
	s, env := fullBoard(t)
	for now, seen := range map[string]*ticket.Ticket{
		"delete the data?": {Question: "which?", QuestionKind: ticket.KindQuestion},
		"task: test it":    {Question: "test it", QuestionKind: ticket.KindInfo},
	} {
		tk := mk(t, s, map[string]string{ticket.FieldStatus: "human", ticket.FieldAssignee: "berk", ticket.FieldQuestion: now})
		_, err := Move(s, env, tk.ID, Request{To: "in-progress", Actor: "berk", Force: true, Answers: seen, Note: "answer: left"})
		if !errors.Is(err, ErrAsksElse) {
			t.Fatalf("%q: %v", now, err)
		}
		got, err := s.Load(tk.ID)
		if err != nil || got.Status != "human" || ticket.JoinQuestion(got.QuestionKind, got.Question) != now || len(ticket.Notes(got.Body)) != 0 {
			t.Errorf("%q: in %s, asks %q, %v", now, got.Status, got.Question, err)
		}
	}
}
