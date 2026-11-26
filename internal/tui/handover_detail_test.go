package tui

import (
	"strings"
	"testing"
)

func TestDetailShowsWhoHandedTheTicketOver(t *testing.T) {
	m := newTestModel(t, 120, 40)
	tk := unworkedInReview()
	tk.Assignee = "berkc"
	tk.AssignedBy = "alex"

	out := stripANSI(m.detailBody(tk, 120))
	if !strings.Contains(out, "assignee") || !strings.Contains(out, "alex -> berkc") {
		t.Errorf("detail does not show the handover as 'alex -> berkc':\n%s", out)
	}

	// Set by the holder themselves: no handover, so the plain name.
	tk.AssignedBy = "berkc"
	out = stripANSI(m.detailBody(tk, 120))
	if strings.Contains(out, "berkc -> berkc") || strings.Contains(out, "alex -> berkc") {
		t.Errorf("detail shows an arrow for a ticket nobody handed over:\n%s", out)
	}
}
