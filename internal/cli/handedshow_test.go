package cli

import (
	"strings"
	"testing"
)

func TestShowSaysWhoHandedTheTicketOver(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _ := twoBoards(t)
	if out, err := runAndSend(t, ada, "create", "for grace", "--assignee", "grace"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	h := handleFromList(t, ada, "for grace")
	out, err := runCLI(t, ada, "show", h)
	if err != nil {
		t.Fatalf("show: %v\n%s", err, out)
	}
	if !strings.Contains(out, "assignee") || !strings.Contains(out, "ada -> grace") {
		t.Errorf("show %q, want the assignee row as 'ada -> grace'", out)
	}

	// Picked up by its holder who set it themselves: no handover, no arrow.
	if out, err := runAndSend(t, ada, "create", "mine"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	mine := handleFromList(t, ada, "mine")
	if out, err := runAndSend(t, ada, "pull", mine); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	out, err = runCLI(t, ada, "show", mine)
	if err != nil {
		t.Fatalf("show: %v\n%s", err, out)
	}
	if strings.Contains(out, "->") {
		t.Errorf("show %q, want no arrow when the holder set it themselves", out)
	}
}
