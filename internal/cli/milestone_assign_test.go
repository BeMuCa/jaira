package cli

import (
	"encoding/json"
	"testing"
)

// The person gets one inbox row for a whole milestone handed over in one command.
func TestMilestoneAssignGivesTheReceiverOneInboxRow(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace := twoBoards(t)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("baseline fetch: %v\n%s", err, out)
	}
	var handles []string
	for _, title := range []string{"first pm", "second pm", "third pm"} {
		if out, err := runAndSend(t, ada, "create", title); err != nil {
			t.Fatalf("create: %v\n%s", err, out)
		}
		h := handleFromList(t, ada, title)
		if out, err := runAndSend(t, ada, "pull", h); err != nil {
			t.Fatalf("pull: %v\n%s", err, out)
		}
		handles = append(handles, h)
	}
	if out, err := runAndSend(t, ada, append([]string{"milestone", "create", "pm-web"}, handles...)...); err != nil {
		t.Fatalf("milestone create: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "milestone", "assign", "pm-web", "grace"); err != nil {
		t.Fatalf("milestone assign: %v\n%s", err, out)
	}
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("fetch: %v\n%s", err, out)
	}

	// The milestone's own news (new_milestone) is a row of its own; the three
	// tickets stay one assigned row.
	var assigned []inboxRowOut
	for _, r := range inboxRows(t, grace) {
		if r.Kind == "assigned" {
			assigned = append(assigned, r)
		}
	}
	if len(assigned) != 1 {
		t.Fatalf("assigned rows %+v, want ONE row for the milestone", assigned)
	}
	if assigned[0].From != "ada" || len(assigned[0].Tickets) != 3 {
		t.Fatalf("row %+v, want the three tickets assigned by ada", assigned[0])
	}
}

func TestMilestoneAssignSkipsTicketsAlreadyWithThatPerson(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _ := twoBoards(t)
	if out, err := runAndSend(t, ada, "create", "already grace"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	h := handleFromList(t, ada, "already grace")
	if out, err := runAndSend(t, ada, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "set", h, "assignee=grace"); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "milestone", "create", "pm-solo", h); err != nil {
		t.Fatalf("milestone create: %v\n%s", err, out)
	}
	out, err := runAndSend(t, ada, "milestone", "assign", "pm-solo", "grace", "--json")
	if err != nil {
		t.Fatalf("milestone assign: %v\n%s", err, out)
	}
	var got struct {
		Changed []string `json:"changed"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(got.Changed) != 0 {
		t.Fatalf("changed %v, want nothing written for a ticket already with grace", got.Changed)
	}
}
