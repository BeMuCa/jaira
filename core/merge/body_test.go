package merge

import (
	"slices"
	"strings"
	"testing"
)

func TestBodyDropsNoLineOfEitherSide(t *testing.T) {
	const (
		n1 = "- **2026-01-01 10:00 · ada** — one"
		n2 = "- **2026-01-02 10:00 · ada** — two\n  ## and more of it"
		n3 = "- **2026-01-03 10:00 · bob** — three"
	)
	dod := func(items ...string) string {
		return "\n# T\n\n## Definition of Done\n\n" + strings.Join(items, "\n") + "\n\n## Progress\n\n"
	}
	open := dod("- [ ] a", "- [ ] b", "- [ ] c")
	for _, tt := range []struct {
		name, base, ours, theirs, want string
		lost                           []string
	}{
		{"only theirs", open, open, open + n1 + "\n", open + n1 + "\n", nil},
		{"only ours", open, open + n1 + "\n", open, open + n1 + "\n", nil},
		{"a note each", open + n1 + "\n", open + n1 + "\n" + n2 + "\n", open + n1 + "\n" + n3 + "\n",
			open + n1 + "\n" + n2 + "\n" + n3 + "\n", nil},
		{"the same note", open, open + n1 + "\n", open + n1 + "\n", open + n1 + "\n", nil},
		{"the same note and one more", open, open + n1 + "\n", open + n1 + "\n" + n2 + "\n", open + n1 + "\n" + n2 + "\n", nil},
		{"neighbours ticked", open, dod("- [ ] a", "- [x] b", "  proof: o", "- [ ] c"), dod("- [x] a", "  proof: t", "- [ ] b", "- [x] c"),
			dod("- [x] a", "  proof: t", "- [x] b", "  proof: o", "- [x] c"), nil},
		{"all ticked there, one here", open, dod("- [ ] a", "- [x] b", "  proof: o", "- [ ] c"), dod("- [x] a", "- [x] b", "  proof: t", "- [x] c"),
			dod("- [x] a", "- [x] b", "  proof: o", "- [x] c"), []string{"- [x] b", "  proof: t"}},
		{"an item each", dod("- [ ] a"), dod("- [ ] a", "- [ ] o"), dod("- [ ] a", "- [ ] t"), dod("- [ ] a", "- [ ] o", "- [ ] t"), nil},
		{"a line taken away", open + n1 + "\n" + n2 + "\n", open + n1 + "\n" + n2 + "\n", open + n2 + "\n",
			open + n1 + "\n" + n2 + "\n", []string{"without the line: " + n1}},
		{"a note in place of another", open + n1 + "\n", open + n1 + "\n", open + n3 + "\n",
			open + n1 + "\n" + n3 + "\n", []string{"without the line: " + n1}},
		{"a tick taken away", dod("- [x] a"), dod("- [x] a"), dod("- [ ] a"), dod("- [x] a"), []string{"without the line: - [x] a"}},
		{"both reworded", "x\nold\ny\n", "x\nours\ny\n", "x\ntheirs\ny\n", "x\nours\ny\n", []string{"theirs"}},
		{"no base", "", dod("- [x] a", "- [ ] b") + n1 + "\n", dod("- [ ] a", "- [ ] b") + n1 + "\n" + n3 + "\n",
			dod("- [x] a", "- [ ] b") + n1 + "\n" + n3 + "\n", nil},
		{"empty theirs", open, open, "", open, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, lost := Body(tt.base, tt.ours, tt.theirs)
			if got != tt.want {
				t.Errorf("merged:\n%s\nwant:\n%s", got, tt.want)
			}
			if tt.name == "empty theirs" {
				if len(lost) == 0 {
					t.Error("what theirs took away is not named")
				}
			} else if !slices.Equal(lost, tt.lost) {
				t.Errorf("lost %q, want %q", lost, tt.lost)
			}
		})
	}
}

func TestGone(t *testing.T) {
	body := "text\n\n- [ ] a\n- [x] b\n- [ ] c\n  proof: p\ntext\n"
	merged := "text\n- [x] a\n- [ ] b\n"
	want := []string{"- [x] b", "- [ ] c", "  proof: p", "text"}
	if got := Gone(body, merged); !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
	if got := Gone(body, body+"more\n"); len(got) != 0 {
		t.Errorf("got %q", got)
	}
}

func TestBodyTakesNoBlankLineAlone(t *testing.T) {
	ours := "# T\n\n## Progress\n\n- **2026-11-04 21:29 · a** — n\n"
	for _, base := range []string{"", "# T\n\n## Progress\n"} {
		if got, lost := Body(base, ours, "# T\n\n## Progress\n\n\n"); got != ours || len(lost) != 0 {
			t.Errorf("base %q: %q, lost %q", base, got, lost)
		}
	}
}
