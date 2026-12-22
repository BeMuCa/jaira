package ticket

import (
	"strings"
	"testing"
	"time"
)

// A view may leave out only what it draws itself: parsed items, the proof kept
// for each, and the Plan placeholder. Everything else a person typed stays.
func TestStripChecklistSectionsKeepsProse(t *testing.T) {
	fresh := NewBody("T", nil, []BodyOption{{Name: "planning"}})
	for name, tc := range map[string]struct {
		body string
		want []string // each exactly once
		gone []string
	}{
		"prose around items in all three sections": {
			body: "## Plan\n\nplan before\n- [ ] item one\n  indented under one\n* [x] item two\nplan after\n\n" +
				"## Definition of Done\n\ndod before\n+ [-] item three\n  proof: proof three\ndod after\n\n" +
				"## After done\n\n- [ ] item four\nafter prose\n",
			want: []string{"## Plan", "plan before", "  indented under one", "plan after",
				"## Definition of Done", "dod before", "dod after", "## After done", "after prose"},
			gone: []string{"item ", "proof three"},
		},
		"the earlier of two proofs stays": {
			body: "## Plan\n\n- [x] item\n  proof: first\n  proof: second\n",
			want: []string{"## Plan", "proof: first"},
			gone: []string{"second"},
		},
		"a proof with no item above it stays": {
			body: "## Plan\n\nproof: orphan\n- [ ] item\n",
			want: []string{"## Plan", "proof: orphan"},
			gone: []string{"item"},
		},
		"code block keeps its lines": {
			body: "## Plan\n\n- [ ] item\n\n```\n\tfirst()\n\n\tsecond()\n```\n",
			want: []string{"```\n\tfirst()\n\n\tsecond()\n```"},
			gone: []string{"item"},
		},
		"two sections of one name": {
			body: "## Plan\n\none\n\n## Options\n\n- [ ] o\n\n## Plan\n\ntwo\n",
			want: []string{"one", "two", "- [ ] o"},
		},
		"headings with their own text stay": {
			body: "### Plan B: after the freeze\n\n- [ ] item\n\n## Progress\n\n#plan the rollout with ops\n",
			want: []string{"### Plan B: after the freeze", "#plan the rollout with ops"},
			gone: []string{"item"},
		},
		"section names in any case, with dash or underscore": {
			body: "## PLAN\n\n## Definition-of-Done\n\n## definition_of_done\n\n## After-Done\n\n- [ ] item\n\n#definition of done\n",
			gone: []string{"#", "item"},
		},
		"empty sections": {
			body: "## Plan\n\n## Definition of Done\n\n\n## After done\n",
			gone: []string{"#"},
		},
		"fresh ticket": {
			body: fresh,
			gone: []string{"## Plan", "## Definition of Done", "<Steps"},
		},
		"fresh ticket with CRLF": {
			body: strings.ReplaceAll(fresh, "\n", "\r\n"),
			gone: []string{"## Plan", "## Definition of Done", "<Steps"},
		},
		"placeholder above real items": {
			body: strings.Replace(fresh, "\n## Progress", "\n- [ ] step\n\n## Progress", 1),
			gone: []string{"## Plan", "<Steps", "step\n"},
		},
		"angle brackets a person typed stay": {
			body: "## Plan\n\n<https://example.org>\n",
			want: []string{"<https://example.org>"},
		},
	} {
		got := StripChecklistSections(tc.body)
		for _, w := range tc.want {
			if n := strings.Count(got, w); n != 1 {
				t.Errorf("%s: %q appears %d times, want 1:\n%q", name, w, n, got)
			}
		}
		for _, g := range tc.gone {
			if strings.Contains(got, g) {
				t.Errorf("%s: %q should be gone:\n%q", name, g, got)
			}
		}
	}
}

func TestStripNotesKeepsProse(t *testing.T) {
	note := "- **" + time.Date(2026, 10, 14, 8, 0, 0, 0, time.UTC).Format("2006-01-02 15:04") + " · me** — a note\n  its second line\n"
	for name, tc := range map[string]struct{ body, want string }{
		"prose with no note":          {"# T\n\n## Progress\n\ntyped here\n", "# T\n\n## Progress\n\ntyped here"},
		"prose before the first note": {"# T\n\n## Progress\n\ntyped here\n\n" + note + note, "# T\n\n## Progress\n\ntyped here"},
		"a section after Progress":    {"## Progress\n\ntyped here\n" + note + "\n## After\n\nx\n", "## Progress\n\ntyped here\n\n## After\n\nx"},
		"empty section":               {"# T\n\n## Progress\n\n", "# T"},
		"empty section with CRLF":     {"# T\r\n\r\n## Progress\r\n\r\n", "# T"},
	} {
		if got := StripNotes(tc.body); got != tc.want {
			t.Errorf("%s: StripNotes = %q, want %q", name, got, tc.want)
		}
	}
}
