package ticket

import "testing"

// A new item goes below all of the last one, however that was written, and
// changes nothing else.
func TestAddItemGoesBelowTheWholeLastItem(t *testing.T) {
	const head = "# x\n\n## Definition of Done\n\n"
	for _, c := range []struct{ name, before, after string }{
		{"one line", head + "- [ ] real\n", "\n## Plan\n"},
		{"several lines", head + "- [ ] The docs say it,\n  in German too\n\n  and in full\n", "\n## Plan\n"},
		{"several without an indent", head + "- [ ] The docs say it,\nin German too\n", "\nProse.\n"},
		{"points of its own", head + "- [ ] real\n  - a detail\n", "\n## Plan\n"},
		{"a proof", head + "- [ ] real\n  proof: x_test.go\n", ""},
		{"a list right behind", head + "- [ ] real\n", "- no box\n"},
		{"a heading right behind", head + "- [ ] real\n", "## Plan\n"},
	} {
		want := c.before + "- [ ] a\n" + c.after
		if got, err := AddItem(c.before+c.after, SectionDoD, "a"); err != nil || got != want {
			t.Errorf("%s: %v\n%s\nwant\n%s", c.name, err, got, want)
		}
	}
}
