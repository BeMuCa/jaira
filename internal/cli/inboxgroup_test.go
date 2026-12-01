package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/inbox"
)

func TestAGroupedRowTextShowsEachHandoverNote(t *testing.T) {
	entries := []inbox.Entry{
		{Key: "a", Kind: inbox.Assigned, ID: "A1", From: "anna", Batch: "b1", Text: "first step"},
		{Key: "b", Kind: inbox.Assigned, ID: "B2", From: "anna", Batch: "b1", Text: "second step"},
	}
	rows := inbox.Rows(entries, func(string) string { return "pm-web" })
	if len(rows) != 1 {
		t.Fatalf("rows %+v, want the two handovers as one row", rows)
	}
	var buf bytes.Buffer
	printInboxRow(&buf, rows[0])
	out := buf.String()
	for _, want := range []string{"(note: first step)", "(note: second step)"} {
		if !strings.Contains(out, want) {
			t.Errorf("text output %q lacks %q", out, want)
		}
	}
}
