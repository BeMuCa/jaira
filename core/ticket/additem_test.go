package ticket

import (
	"strings"
	"testing"
)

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

// Items given one after the other stand in that order, each whole, and behind
// the hint of an empty section.
func TestAddItemKeepsOrderAndHint(t *testing.T) {
	const head, end = "## Definition of Done\n\n", "\n## Plan\n\n- [ ] step\n"
	for _, c := range []struct{ name, hint, first, want string }{
		{"no hint", "", "a", "- [ ] a\n"},
		{"a hint on one line", "<One per line.>\n", "a", "- [ ] a\n"},
		{"a hint over lines", "<One per line,\nreadable by all.>\n", "a", "- [ ] a\n"},
		{"a comment over lines", "<!-- One <b>per line</b>\n\nfor all. -->\n", "a", "- [ ] a\n"},
		{"a comment on one line", "<!-- One -->\n", "a", "- [ ] a\n"},
		{"paragraphs", "", "a\n\nmore on a\n- point", "- [ ] a\n\n  more on a\n  - point\n"},
	} {
		body := head + c.hint + end
		for _, item := range []string{c.first, "b"} {
			var err error
			if body, err = AddItem(body, SectionDoD, item); err != nil {
				t.Fatal(err)
			}
		}
		at, items := strings.Index(body, c.hint), strings.Index(body, c.want+"- [ ] b\n")
		if at < 0 || items < at+len(c.hint) || !strings.HasSuffix(body, "## Plan\n\n- [ ] step\n") {
			t.Errorf("%s:\n%s", c.name, body)
		}
	}
	// Never closed: the hint ends with its line, not with a > of another section.
	got, err := AddItem(head+"<open\n\n## Plan\n\n<Steps>\n", SectionDoD, "a")
	if err != nil || got != head+"<open\n\n- [ ] a\n\n## Plan\n\n<Steps>\n" {
		t.Errorf("%v\n%s", err, got)
	}
}
