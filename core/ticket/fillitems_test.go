package ticket

import "testing"

func TestFillItems(t *testing.T) {
	const head = "# x\n\n## Definition of Done\n\n"
	for _, c := range []struct {
		name, body string
		texts      []string
		want       string
	}{
		{"nothing to put", head + "- [ ] <criterion>\n", nil, head + "- [ ] <criterion>\n"},
		{"every placeholder goes", head + "- [ ] <one>\n- [ ] real\n- [ ] <two>\n", []string{"a", "b"}, head + "- [ ] a\n- [ ] b\n- [ ] real\n"},
		{"behind real items", head + "- [ ] real\n\n## Plan\n", []string{"a", "b"}, head + "- [ ] real\n- [ ] a\n- [ ] b\n\n## Plan\n"},
		{"no such section", "# x\n", []string{"a", "b"}, "# x\n\n## Definition of Done\n\n- [ ] a\n- [ ] b\n"},
		{"another section's placeholder stays", "## Plan\n\n- [ ] <step>\n\n" + "## Definition of Done\n\n- [ ] <c>\n", []string{"a"}, "## Plan\n\n- [ ] <step>\n\n## Definition of Done\n\n- [ ] a\n"},
		{"an item over several lines stays whole", head + "- [ ] The docs say it,\n  in German too\n\n  and in full\n\n## Plan\n", []string{"a", "b"}, head + "- [ ] The docs say it,\n  in German too\n\n  and in full\n- [ ] a\n- [ ] b\n\n## Plan\n"},
		{"one that goes on without an indent", head + "- [ ] The docs say it,\nin German too\n\nProse.\n", []string{"a"}, head + "- [ ] The docs say it,\nin German too\n- [ ] a\n\nProse.\n"},
		{"a placeholder over several lines goes whole", head + "- [ ] <A checkable statement,\n  readable by anyone>\n- [ ] real,\n  too\n", []string{"a"}, head + "- [ ] a\n- [ ] real,\n  too\n"},
		{"a proof stays with its item", head + "- [ ] real\n  proof: x_test.go\n", []string{"a"}, head + "- [ ] real\n  proof: x_test.go\n- [ ] a\n"},
	} {
		if got, err := FillItems(c.body, SectionDoD, c.texts); err != nil || got != c.want {
			t.Errorf("%s: %v\n%s\nwant\n%s", c.name, err, got, c.want)
		}
	}
}
