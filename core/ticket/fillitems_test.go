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
	} {
		if got, err := FillItems(c.body, SectionDoD, c.texts); err != nil || got != c.want {
			t.Errorf("%s: %v\n%s\nwant\n%s", c.name, err, got, c.want)
		}
	}
}
