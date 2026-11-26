package inbox

import "testing"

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
