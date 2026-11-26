package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

type inboxRowOut struct {
	Kind    string   `json:"kind"`
	From    string   `json:"from"`
	Keys    []string `json:"keys"`
	Tickets []struct {
		ID string `json:"id"`
	} `json:"tickets"`
}

func inboxRows(t *testing.T, dir string) []inboxRowOut {
	t.Helper()
	out, err := runCLI(t, dir, "inbox", "--json")
	if err != nil {
		t.Fatalf("inbox --json: %v\n%s", err, out)
	}
	var got struct {
		Entries []inboxRowOut `json:"entries"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return got.Entries
}

func TestInboxShowsAnAssignmentUntilItIsAcknowledged(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace := twoBoards(t)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("baseline fetch: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "create", "handed over"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	h := handleFromList(t, ada, "handed over")
	if out, err := runAndSend(t, ada, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "set", h, "assignee=grace"); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}

	rows := inboxRows(t, grace)
	if len(rows) != 1 || rows[0].Kind != "assigned" || rows[0].From != "ada" || len(rows[0].Keys) != 1 {
		t.Fatalf("inbox %+v, want one assignment from ada", rows)
	}
	if out, err := runCLI(t, grace, "inbox", "--ack", h); err != nil {
		t.Fatalf("ack: %v\n%s", err, out)
	} else if !strings.Contains(out, "Acknowledged 1 entry.") {
		t.Fatalf("ack output %q, want one entry acknowledged", out)
	}
	if left := inboxRows(t, grace); len(left) != 0 {
		t.Fatalf("inbox %+v after the ack, want it empty", left)
	}
}

func TestInboxRefusesAckWithAll(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	_, grace := twoBoards(t)
	if out, err := runCLI(t, grace, "inbox", "--ack", "x", "--all"); err == nil {
		t.Fatalf("--ack with --all was accepted:\n%s", out)
	}
}
