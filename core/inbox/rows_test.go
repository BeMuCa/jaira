package inbox

import (
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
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

// Each kind names itself in the line, and an entry without a ticket shows no
// empty handle in front of it.
func TestEachKindNamesItselfInItsLine(t *testing.T) {
	id := "01M8MATJVWTNTWS8075F4T1WDJ"
	h := ticket.Handle(id)
	cases := []struct {
		name string
		row  Row
		from string
		want string
	}{
		{"question", Row{Kind: Question, Entries: []Entry{{Kind: Question, ID: id, From: "berk", Title: "Fix the thing", Text: "which way?"}}}, "berk",
			h + "  question for you by berk: Fix the thing (note: which way?)"},
		{"gave_back", Row{Kind: GaveBack, Entries: []Entry{{Kind: GaveBack, ID: id, From: "alice", Title: "Fix the thing"}}}, "alice",
			h + "  given back to you by alice: Fix the thing"},
		{"new_milestone", Row{Kind: NewMilestone, Entries: []Entry{{Kind: NewMilestone, From: "alice", Title: "q4"}}}, "alice",
			"new milestone by alice: q4"},
		{"pr_merged", Row{Kind: PRMerged, Entries: []Entry{{Kind: PRMerged, ID: id, Title: "Fix the thing"}}}, "",
			h + "  pull request merged: Fix the thing"},
	}
	for _, c := range cases {
		if got := Line(c.row, c.from); got != c.want {
			t.Errorf("%s: line %q, want %q", c.name, got, c.want)
		}
	}
}

// Only assignments and takes over are bundled by milestone; a question for one
// of the same milestone stays a row of its own.
func TestOnlyAssignmentsAndTakesBundleByGroup(t *testing.T) {
	entries := []Entry{
		{Key: "a", Kind: Question, ID: "A1", From: "anna", Batch: "b1"},
		{Key: "b", Kind: Question, ID: "B2", From: "anna", Batch: "b1"},
	}
	rows := Rows(entries, func(string) string { return "pm-web" })
	if len(rows) != 2 {
		t.Fatalf("rows %+v, want two questions as two rows", rows)
	}
}
