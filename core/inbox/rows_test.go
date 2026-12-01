package inbox

import (
	"strings"
	"testing"
)

func TestAFetchsAssignmentsInOneMilestoneAreOneRow(t *testing.T) {
	entries := []Entry{
		{Key: "a", Kind: Assigned, ID: "A1", From: "anna", Batch: "b1"},
		{Key: "b", Kind: Assigned, ID: "B2", From: "anna", Batch: "b1"},
		{Key: "c", Kind: Assigned, ID: "C3", From: "anna", Batch: "b1"},
		{Key: "d", Kind: Assigned, ID: "D4", From: "anna", Batch: "b1"},
	}
	group := func(id string) string {
		if id == "D4" {
			return ""
		}
		return "pm-web"
	}
	rows := Rows(entries, group)
	if len(rows) != 2 {
		t.Fatalf("rows %+v, want the milestone as one row and D4 alone", rows)
	}
	if rows[0].Group != "pm-web" || len(rows[0].Entries) != 3 {
		t.Errorf("first row %+v, want three tickets of pm-web", rows[0])
	}
	if rows[1].Group != "" || len(rows[1].Entries) != 1 || rows[1].Entries[0].ID != "D4" {
		t.Errorf("second row %+v, want D4 on its own", rows[1])
	}
}

func TestBundlesSplitByFetchSenderAndKind(t *testing.T) {
	entries := []Entry{
		{Key: "a", Kind: Assigned, ID: "A1", From: "anna", Batch: "b1"},
		{Key: "b", Kind: Assigned, ID: "B2", From: "anna", Batch: "b2"},
		{Key: "c", Kind: Assigned, ID: "C3", From: "ben", Batch: "b1"},
		{Key: "d", Kind: Taken, ID: "D4", From: "anna", Batch: "b1"},
	}
	rows := Rows(entries, func(string) string { return "pm-web" })
	if len(rows) != 4 {
		t.Fatalf("rows %+v, want four: another fetch, sender, or kind does not bundle", rows)
	}
}

func TestAGroupedRowShowsEachHandoverNote(t *testing.T) {
	entries := []Entry{
		{Key: "a", Kind: Assigned, ID: "A1", From: "anna", Batch: "b1", Text: "first\nstep"},
		{Key: "b", Kind: Assigned, ID: "B2", From: "anna", Batch: "b1", Text: "second\x07 step"},
		{Key: "c", Kind: Assigned, ID: "C3", From: "anna", Batch: "b1"},
	}
	rows := Rows(entries, func(string) string { return "pm-web" })
	if len(rows) != 1 {
		t.Fatalf("rows %+v, want the three handovers as one row", rows)
	}
	line := Line(rows[0], "anna")
	for _, want := range []string{"(note: first step)", "(note: second step)"} {
		if !strings.Contains(line, want) {
			t.Errorf("line %q lacks %q", line, want)
		}
	}
	if strings.Count(line, "(note:") != 2 {
		t.Errorf("line %q, want exactly the two notes", line)
	}
}

func TestMessagesAreNeverBundled(t *testing.T) {
	entries := []Entry{
		{Key: "m1", Kind: Message, From: "anna", Batch: "b1", Text: "one"},
		{Key: "m2", Kind: Message, From: "anna", Batch: "b1", Text: "two"},
	}
	rows := Rows(entries, func(string) string { return "pm-web" })
	if len(rows) != 2 {
		t.Fatalf("rows %+v, want each message on its own row", rows)
	}
}

// A message's ticket handle is cleaned like its text: the id came from another
// person's ref, so an escape in it must not reach the terminal.
func TestAMessageAboutATicketWithAnEscapeShowsNoEscape(t *testing.T) {
	line := Line(Row{Kind: Message, Entries: []Entry{{Key: "m", Kind: Message, ID: "\x1b[2J", From: "alex", Text: "look"}}}, "alex")
	if strings.Contains(line, "\x1b") {
		t.Errorf("message row %q carries an escape", line)
	}
}
