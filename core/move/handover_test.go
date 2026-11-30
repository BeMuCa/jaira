package move

import (
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Only a move whose caller shows the new handovers stamps handovers-seen.
// The board's moves pass nothing: a stamp written there would take the
// "new" mark off a handover the ticket's worker never saw.
func TestMoveStampsHandoversSeenOnlyWhereTheyAreShown(t *testing.T) {
	s, env := fixture(t)
	sender := mk(t, s, nil)
	rx := mk(t, s, map[string]string{
		ticket.FieldID:   ticket.NewID(time.Date(2026, 9, 6, 8, 1, 0, 0, time.UTC)),
		ticket.FieldGoal: "g", ticket.FieldContext: "c", ticket.FieldDoD: "d", ticket.FieldAssignee: "berk",
	})
	if _, err := s.Mutate(rx.ID, func(t *ticket.Ticket) error {
		return ticket.AppendNote(t.Doc(), ticket.HandoverText(sender.ID, "POST /api/import"), time.Now(), "alex")
	}); err != nil {
		t.Fatal(err)
	}

	res, err := Move(s, env, rx.ID, Request{To: "todo", Actor: "berk"})
	if err != nil || len(res.Refused) > 0 {
		t.Fatalf("move: %v %v", err, res.Refused)
	}
	if len(res.NewHandovers) != 0 || res.Ticket.Doc().Has(ticket.FieldHandoversSeen) {
		t.Fatalf("a move nobody is shown the handovers of stamped them: %+v", res.NewHandovers)
	}

	res, err = Move(s, env, rx.ID, Request{To: "backlog", Actor: "berk", ShowHandovers: true})
	if err != nil || len(res.Refused) > 0 {
		t.Fatalf("move: %v %v", err, res.Refused)
	}
	if len(res.NewHandovers) != 1 || res.NewHandovers[0].From != ticket.Handle(sender.ID) || !res.Ticket.Doc().Has(ticket.FieldHandoversSeen) {
		t.Fatalf("the shown move did not name and stamp the handover: %+v", res.NewHandovers)
	}
}
