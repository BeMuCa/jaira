package web

import (
	"testing"

	"github.com/BeMuCa/jaira/core/phone"
)

// A ticket off the list is decided only where the whole list could be read.
func TestATicketOffAnIncompleteListIsNotSaidToBeDecided(t *testing.T) {
	d := phone.Decision{Ticket: "01A", Commit: "c", Stand: "s"}
	listed := []WaitingTicket{{Commit: "c", Stand: "s", Ticket: map[string]any{"id": "01A"}}}
	unread := []string{"01A.md: conflict markers"}
	for name, c := range map[string]struct {
		w    Waiting
		want string
	}{
		"listed":                       {Waiting{Tickets: listed}, ""},
		"listed, another one unread":   {Waiting{Tickets: listed, Problems: unread}, ""},
		"not listed":                   {Waiting{}, "decided"},
		"not listed, a file is unread": {Waiting{Problems: unread}, "again"},
		"known gone, another unread":   {Waiting{Problems: unread, Gone: map[string]bool{"01A": true}}, "decided"},
	} {
		if got := phone.KindOf(c.w.Holds(d)); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
