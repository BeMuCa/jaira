package move

import (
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
	for _, answered := range []bool{true, false} {
		tk := mk(t, s, map[string]string{ticket.FieldStatus: "human", ticket.FieldAssignee: "berk", ticket.FieldQuestion: "task: test it"})
		res, err := Move(s, env, tk.ID, Request{To: "in-progress", Actor: "berk", Force: true, Answered: answered, Note: "done"})
		if err != nil {
			t.Fatal(err)
		}
		if gone := res.Ticket.Question == ""; gone != answered {
			t.Errorf("answered %v left the question %q", answered, res.Ticket.Question)
		}
	}
}
