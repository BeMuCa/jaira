package merge

import (
	"strings"
	"testing"
)

func approvedDoc(status, approved, updated string) string {
	var b strings.Builder
	b.WriteString("---\nid: 01TEST\ntitle: A ticket\nstatus: " + status + "\nassignee: berk\ngoal: g\n")
	if approved != "" {
		b.WriteString("approved: [" + approved + "]\n")
	}
	b.WriteString("updated-at: " + updated + "\n---\n\nbody\n")
	return b.String()
}

// The approval a person gave on the ref survives a merge with a copy that
// never had it, and a send-back that took it off on one side stays taken
// off: approved is a list, merged as one.
func TestApprovedMergesAsAList(t *testing.T) {
	base := approvedDoc("script-approval", "", "2026-12-01T10:00:00Z")
	ours := approvedDoc("script-approval", "", "2026-12-01T10:01:00Z")
	theirs := approvedDoc("build", "script-approval by Alex", "2026-12-01T10:02:00Z")
	if got := string(mergeStr(t, base, ours, theirs).Merged); !strings.Contains(got, "script-approval by Alex") {
		t.Fatalf("the approval was lost:\n%s", got)
	}

	base = approvedDoc("build", "script-approval by Alex", "2026-12-01T10:00:00Z")
	ours = approvedDoc("build", "script-approval by Alex", "2026-12-01T10:01:00Z")
	theirs = approvedDoc("script-approval", "", "2026-12-01T10:02:00Z")
	if got := string(mergeStr(t, base, ours, theirs).Merged); strings.Contains(got, "script-approval by Alex") {
		t.Fatalf("an approval taken back came back:\n%s", got)
	}
}

// Two sides approving the same lane keep one approval, the newer side's.
func TestApprovedKeepsOnePerLane(t *testing.T) {
	base := approvedDoc("script-approval", "", "2026-12-01T10:00:00Z")
	ours := approvedDoc("build", "script-approval by Alex", "2026-12-01T10:01:00Z")
	theirs := approvedDoc("build", "script-approval by Berk", "2026-12-01T10:02:00Z")
	got := string(mergeStr(t, base, ours, theirs).Merged)
	if !strings.Contains(got, "script-approval by Berk") || strings.Contains(got, "script-approval by Alex") {
		t.Fatalf("want only the newer approval:\n%s", got)
	}
}
