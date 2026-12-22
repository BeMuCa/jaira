package move

import (
	"errors"
	"os"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Another session moves the ticket after Move has looked and before it writes:
// the write itself refuses, for a move that lands and for one the gate refuses
// after staging, and leaves the other session's file alone.
func TestMoveFromIsCheckedInTheWrite(t *testing.T) {
	for _, force := range []bool{true, false} {
		s, env := fixture(t)
		tk := mk(t, s, nil) // unspecified: the gate refuses todo
		var theirs []byte
		_, err := Move(s, env, tk.ID, Request{
			To: "todo", From: "backlog", Actor: "berk", Force: force, Note: "n",
			Stage: func(x *ticket.Ticket) error {
				if theirs == nil {
					if _, err := s.Mutate(tk.ID, func(o *ticket.Ticket) error {
						return o.Doc().SetScalar(ticket.FieldStatus, "ideas")
					}); err != nil {
						return err
					}
					theirs, _ = os.ReadFile(tk.Path)
				}
				return x.Doc().SetScalar(ticket.FieldQuestion, "staged")
			},
		})
		if !errors.Is(err, ErrElsewhere) {
			t.Fatalf("force %v: err = %v", force, err)
		}
		if after, _ := os.ReadFile(tk.Path); string(after) != string(theirs) {
			t.Fatalf("force %v: wrote over the other session:\n%s", force, after)
		}
	}
}
