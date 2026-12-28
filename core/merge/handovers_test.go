package merge

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

func seenDoc(status, value, at string) string {
	return fmt.Sprintf("---\nid: 01J5QK\ntitle: t\nstatus: %s\nupdated-at: %q\n%s---\n", status, at, value)
}

// Two clones that each moved the receiver keep every id either one saw. A
// time, which an earlier build wrote there, says nothing about ids: it takes
// none away and makes no conflict.
func TestHandoversSeenUnites(t *testing.T) {
	list := func(ids ...string) string {
		return "handovers-seen:\n  - " + strings.Join(ids, "\n  - ") + "\n"
	}
	when := "handovers-seen: 2026-12-01T10:00:00Z\n"
	later := "handovers-seen: 2026-12-01T10:02:00Z\n"
	for _, c := range []struct {
		name, base, ours, theirs string
		want                     []string
	}{
		{"both new", "", list("a1", "b1"), list("a1", "c1"), []string{"a1", "b1", "c1"}},
		{"both added", list("a1"), list("a1", "b1"), list("a1", "c1"), []string{"a1", "b1", "c1"}},
		{"time in the base", when, list("a1"), list("b1"), []string{"a1", "b1"}},
		{"time in ours", when, when, list("b1"), []string{"b1"}},
		{"later time in theirs", when, list("a1"), later, []string{"a1"}},
		{"later time in ours", "", later, list("b1"), []string{"b1"}},
	} {
		r := mergeStr(t, seenDoc("todo", c.base, "2026-12-01T10:00:00Z"),
			seenDoc("review", c.ours, "2026-12-01T10:01:00Z"), seenDoc("in-progress", c.theirs, "2026-12-01T10:02:00Z"))
		d, err := ticket.ParseDoc(r.Merged)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := d.List(ticket.FieldHandoversSeen)
		slices.Sort(got)
		if !r.Clean() || !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, conflicts %+v, want %v", c.name, got, r.Conflicts, c.want)
		}
	}
}
