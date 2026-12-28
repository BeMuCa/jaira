package edit

import (
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A claim and a release judge the ticket that is written, not one read before.
func TestClaimIsJudgedInsideTheWrite(t *testing.T) {
	now := time.Now()
	for name, change := range map[string]func(*ticket.Ticket) error{
		"claim":   ClaimChange("mine", false, now),
		"release": ReleaseChange("mine"),
	} {
		for holder, refused := range map[string]bool{"theirs": true, "mine": false, "": false} {
			d, err := ticket.ParseDoc([]byte("---\nid: 01MATF6BMZC5TBZS058R7BHXAN\nstatus: todo\nclaimed-by: \"" + holder + "\"\nclaimed-at: " + ticket.FormatTime(now) + "\n---\n"))
			if err != nil {
				t.Fatal(err)
			}
			tk, err := ticket.Decode(d, "")
			if err != nil {
				t.Fatal(err)
			}
			if err := change(tk); (err != nil) != refused {
				t.Errorf("%s over %q: %v", name, holder, err)
			}
		}
	}
}
