package ticket

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// Every body lists the items each checklist must give, in Section order:
// definition of done, plan, options, after done.
var sectionBodies = map[string]struct {
	body string
	want [4]string
}{
	"hash reference between items": {"## Definition of Done\n\n- [ ] a\n#79 is the cause\n- [ ] b\n", [4]string{"a b"}},
	"glued words are text":         {"## Definition of Done\n\n- [ ] a\n#plan\n#plan the rollout\n- [ ] b\n", [4]string{"a b"}},
	"subheading with the word plan": {"## Definition of Done\n\n- [ ] a\n### Plan B: after the freeze\n- [ ] b\n",
		[4]string{"a b"}},
	"subheading naming nothing": {"## Definition of Done\n\n### Backend\n- [ ] a\n#### Frontend\n- [ ] b\n## Other\n- [ ] no\n",
		[4]string{"a b"}},
	"sibling heading ends the section":               {"## Definition of Done\n- [ ] a\n## Backend\n- [ ] no\n", [4]string{"a"}},
	"subheading opens definition of done":            {"## Plan\n- [ ] a\n### Definition of Done of this step\n- [ ] b\n", [4]string{"b", "a"}},
	"subheading opens after done":                    {"## Plan\n- [ ] a\n### After done steps\n- [ ] b\n", [4]string{"", "a", "", "b"}},
	"bare plan below level-one done":                 {"# Definition of Done\n- [ ] a\n## Plan\n- [ ] b\n", [4]string{"a", "b"}},
	"progress below level-one done":                  {"# Definition of Done\n- [ ] a\n## Progress\n- [ ] no\n", [4]string{"a"}},
	"extended":                                       {"## Definition of Done (extended)\n- [ ] a\n", [4]string{"a"}},
	"agreed with":                                    {"## Definition of Done, as agreed with ops\n- [ ] a\n", [4]string{"a"}},
	"dash":                                           {"## Definition-of-Done\n- [ ] a\n## After-Done\n- [ ] b\n", [4]string{"a", "", "", "b"}},
	"underscore":                                     {"## definition_of_done\n- [ ] a\n## after_done\n- [ ] b\n", [4]string{"a", "", "", "b"}},
	"any case":                                       {"## DEFINITION OF DONE\n- [ ] a\n## PLAN\n- [ ] b\n", [4]string{"a", "b"}},
	"indented":                                       {"    ## Definition of Done\n    - [ ] a\n", [4]string{"a"}},
	"crlf":                                           {"## Definition of Done\r\n\r\n- [ ] a\r\n## Plan\r\n- [ ] b\r\n", [4]string{"a", "b"}},
	"german":                                         {"## Akzeptanzkriterien\n- [ ] a\n## Vorgehen\n- [ ] b\n## Optionen\n- [x] c\n## Nach der Abnahme\n- [ ] d\n", [4]string{"a", "b", "c", "d"}},
	"implementation plan":                            {"## Definition of Done\n- [ ] a\n## Implementation plan\n- [ ] b\n## Progress\n", [4]string{"a", "b"}},
	"glued definition of done":                       {"#Definition of Done\n- [ ] a\n#After done\n- [ ] b\n", [4]string{"a b"}},
	"title with plan":                                {"# Explain the plan\n\n## Definition of Done (extended)\n- [ ] a\n", [4]string{"a"}},
	"title with steps":                               {"# Fix the steps\n\n## Definition of Done, agreed\n- [ ] a\n## Backend\n- [ ] no\n", [4]string{"a"}},
	"title with nach der Abnahme":                    {"# Aufraeumen nach der Abnahme\n\n## Definition of Done (extended)\n- [ ] a\n", [4]string{"a"}},
	"items right under a title":                      {"# Explain the plan\n- [ ] a\n", [4]string{"", "a"}},
	"proof stays with its item":                      {"## Definition of Done\n- [ ] a\n  proof: x\n- [ ] b\n### Backend\n  proof: not b\n", [4]string{"a(x) b"}},
	"comment in a backtick fence":                    {"## Definition of Done\n- [ ] a\n```\n# comment\n- [ ] in\n```\n- [ ] b\n", [4]string{"a in b"}},
	"comment in a tilde fence":                       {"## Definition of Done\n~~~\n# comment\n~~~\n- [ ] a\n", [4]string{"a"}},
	"fence with a language":                          {"## Definition of Done\n  ```sh\n  # comment\n  ```\n- [ ] a\n", [4]string{"a"}},
	"longer fence holds a shorter one":               {"## Definition of Done\n````\n```\n# comment\n````\n- [ ] a\n", [4]string{"a"}},
	"unclosed fence":                                 {"## Plan\n- [ ] a\n```\n## Definition of Done\n- [ ] b\n", [4]string{"b", "a"}},
	"stray fence before a fenced block":              {"## Plan\n```\n## Definition of Done\n- [ ] a\n## Progress\n```\ncode\n```\n", [4]string{"a"}},
	"inline backticks are no opening fence":          {"## Plan\n``` x ``` y\n## Options\n- [ ] a\n```\n", [4]string{"", "", "a"}},
	"glued done with a colon":                        {"##Definition of Done:\n- [ ] a\n##After done:\n- [ ] b\n", [4]string{"a b"}},
	"glued done extended":                            {"#Definition of Done (extended)\n- [ ] a\n", [4]string{"a"}},
	"glued german with a colon":                      {"##Akzeptanzkriterien:\n- [ ] a\n", [4]string{"a"}},
	"notes subheading inside done":                   {"## Definition of Done\n- [ ] a\n### Notes\n- [ ] b\n### Progress\n- [ ] c\n", [4]string{"a b c"}},
	"bare names as subheadings of done":              {"## Definition of Done\n- [ ] a\n### Steps\n- [ ] b\n### Plan\n- [ ] c\n### Options\n- [ ] d\n", [4]string{"a b c d"}},
	"fence naming a gate":                            {"## Definition of Done\n```\n# check the definition of done\n# comment\n```\n- [ ] a\n", [4]string{"a"}},
	"fence in a bullet":                              {"## Definition of Done\n- ```sh\n  # comment\n  ```\n- [ ] a\n", [4]string{"a"}},
	"fence in a numbered item":                       {"## Definition of Done\n1. ```\n   # comment\n   ```\n- [ ] a\n", [4]string{"a"}},
	"second level-one heading is no title":           {"# Title\n# Definition of Done (extended)\n- [ ] a\n## Backend\n- [ ] b\n", [4]string{"a b"}},
	"glued plan below the notes":                     {"## Notes\n##Plan\n- [ ] a\n## Definition of Done\n- [ ] b\n", [4]string{"b", "a"}},
	"glued options below done":                       {"## Definition of Done\n- [ ] a\n##Options\n- [ ] o\n", [4]string{"a o"}},
	"glued steps below done":                         {"## Definition of Done\n- [ ] a\n##Steps\n- [ ] b\n", [4]string{"a b"}},
	"glued progress ends nothing":                    {"## Definition of Done\n- [ ] a\n##Progress\n  proof: not a\n- [ ] b\n", [4]string{"a b"}},
	"glued plan at level three in done":              {"## Definition of Done\n- [ ] a\n###Plan\n- [ ] b\n", [4]string{"a b"}},
	"glued plan with a colon is text":                {"## Definition of Done\n- [ ] a\n##Plan:\n- [ ] b\n", [4]string{"a b"}},
	"one glued sign is text":                         {"## Definition of Done\n- [ ] a\n#Plan\n#Options\n- [ ] b\n", [4]string{"a b"}},
	"checkbox before a fence sign":                   {"## Definition of Done\n- [ ] ```\n## Options\n- [ ] o\n## Progress\n```\n", [4]string{"```", "", "o"}},
	"stray fences over the plan":                     {"## Notes\n```\n## Plan\n- [ ] x\n```\n## Definition of Done\n- [ ] a\n", [4]string{"a", "x"}},
	"stray fences over the options":                  {"## Definition of Done\n- [ ] a\n```\n## Options\n- [ ] o\n```\n", [4]string{"a", "", "o"}},
	"fenced comments that only hold plan":            {"## Definition of Done\n```\n### Plan\n## Plan B\n```\n- [ ] a\n", [4]string{"a"}},
	"plan below the options":                         {"## Options\n### Implementation plan\n- [ ] a\n#### Backend\n- [ ] b\n", [4]string{"", "a b"}},
	"glued plan with a colon below notes":            {"## Notes\n##Plan:\n- [ ] a\n", [4]string{"", "a"}},
	"stray fences over a longer plan name":           {"## Notes\n```\n### Plan (revised)\n- [ ] a\n```\n", [4]string{"", "a"}},
	"plan subheading below after done":               {"## After done\n### Migration plan\n- [ ] a\n", [4]string{"", "", "", "a"}},
	"comment in an item":                             {"## Definition of Done\n- [x] a\n  # install\n\n  ## more\n- [ ] b\n", [4]string{"a b"}},
	"comment in a nested item":                       {"## Definition of Done\n  - [x] a\n    # install\n  - [ ] b\n## Else\n- [ ] no\n", [4]string{"a b"}},
	"indented code":                                  {"## Definition of Done\n- [x] a\n\nRun:\n\n    # install\n    ## more\n\n- [ ] b\n", [4]string{"a b"}},
	"comment in an HTML comment":                     {"## Definition of Done\n- [x] a\n<!--\n# install\n## more\n-->\n- [ ] b\n## Else\n- [ ] no\n", [4]string{"a b"}},
	"HTML comment named in an item":                  {"## Definition of Done\n- [ ] drop <!-- jaira\n## Plan\n- [ ] b -->\n", [4]string{"drop <!-- jaira", "b -->"}},
	"HTML comment nobody closes":                     {"## Definition of Done\n- [x] a\n<!-- x\n## Else\n- [ ] no\n", [4]string{"a"}},
	"comment in a fence nobody closes":               {"## Definition of Done\n- [x] a\n```sh\n# install\n- [ ] b\n", [4]string{"a b"}},
	"tab below an indented item":                     {"## Definition of Done\n  - [x] a\n\t# install\n  - [ ] b\n", [4]string{"a b"}},
	"fenced comment naming after done":               {"## Definition of Done\n- [x] a\n```\n# upload after done\n```\n- [ ] b\n", [4]string{"a b"}},
	"item text naming after done":                    {"## Definition of Done\n- [x] a\n  # clean up after done\n  ## After done\n- [ ] b\n", [4]string{"a b"}},
	"fenced comment naming after done in the plan":   {"## Plan\n- [x] a\n```\n# steps after done\n```\n- [ ] b\n", [4]string{"", "a b"}},
	"level one naming after done":                    {"## Definition of Done\n- [x] a\n# clean up after done\n- [ ] b\n", [4]string{"a b"}},
	"options below a line naming the plan":           {"## Options\n#12 see the plan\n```\n# adapt the steps\n```\n- [x] o\n", [4]string{"", "", "o"}},
	"level one below the options":                    {"## Options\n- [x] o\n# After done (release)\n- [ ] a\n## Options\n# Implementation plan\n- [ ] b\n", [4]string{"", "b", "o", "a"}},
	"fence closed in a later section":                {"## Definition of Done\n- [ ] a\n```sh\nmake\n## Options\n- [x] o\n## Plan\n- [ ] p\n```\nx\n```\n", [4]string{"a", "p", "o"}},
	"comment closed in a later section":              {"## Options\n- [x] o\n<!-- todo\n## Plan\n- [ ] p\n<!-- steps -->\n", [4]string{"", "p", "o"}},
	"glued name in a fence":                          {"## Definition of Done\n- [x] a\n```sh\n##notes\n##options\n```\n- [ ] b\n<!--\n##plan\n-->\n- [ ] c\n", [4]string{"a b c"}},
	"longer names in a stray fence":                  {"## Options\n- [x] o\n```\n## Implementation plan\n- [ ] p\n## Options\n```\n## Definition of Done (must)\n- [ ] a\n```sh\nx\n```\n", [4]string{"a", "p", "o"}},
	"glued names below done":                         {"## Definition of Done\n- [x] a\n##Progress\n##Options\n##Notes\n#after done\n##After done\n- [ ] b\n", [4]string{"a b"}},
	"glued names below the plan":                     {"## Plan\n- [x] a\n##Progress\n#Definition of Done\n- [ ] b\n", [4]string{"", "a b"}},
	"glued names below options":                      {"## Options\n- [x] o\n##Notes\n- [x] q\n##Plan\n- [ ] p\n", [4]string{"", "p", "o q"}},
	"glued done below after done":                    {"## After done\n- [ ] x\n##Definition of Done\n- [ ] a\n", [4]string{"a", "", "", "x"}},
	"glued done below a title with plan":             {"# Explain the plan\n##Definition of Done\n- [ ] a\n", [4]string{"a"}},
	"level-one sections":                             {"# Definition of Done\n- [ ] a\n# After done\n- [ ] b\n", [4]string{"a", "", "", "b"}},
	"proof below a remark":                           {"## Definition of Done\n- [ ] a\n  proof: x\n- [ ] b\nremark\nproof: no\n- [ ] c\n\nproof: no\n", [4]string{"a(x) b c"}},
	"second proof":                                   {"## Definition of Done\n- [ ] a\n  proof: x\n  proof: y\n", [4]string{"a(x)"}},
	"fenced level-one plan comment":                  {"## Definition of Done\n```sh\n# plan\n```\n- [ ] a\n", [4]string{"a"}},
	"quoted Plan with a colon below options":         {"## Options\n- [x] o\n  ## Plan:\n- [ ] p\n", [4]string{"", "p", "o"}},
	"quoted Vorgehen with a colon below options":     {"## Options\n- [x] o\n  ## Vorgehen:\n- [ ] p\n", [4]string{"", "p", "o"}},
	"quoted Steps with a colon below options":        {"## Options\n- [x] o\n  ## Steps:\n- [ ] p\n", [4]string{"", "p", "o"}},
	"glued done below a one-sign plan":               {"## After done\n- [ ] tag\n#Plan\n##Definition of Done\n- [ ] crit\n", [4]string{"crit", "", "", "tag"}},
	"glued after done below a one-sign plan":         {"## Options\n- [x] a\n#Plan\n##After done\n- [ ] tag\n", [4]string{"", "", "a", "tag"}},
	"glued done below a first-line plan":             {"#Plan\n##Definition of Done\n- [ ] crit\n", [4]string{"crit"}},
	"quoted plan in an after-done item":              {"## After done\n- [ ] upload\n  ## Plan\n- [ ] tag\n", [4]string{"", "", "", "upload tag"}},
	"quoted plan in a comment below after done":      {"## After done\n- [ ] upload\n<!--\n## Plan:\n-->\n- [ ] tag\n", [4]string{"", "", "", "upload tag"}},
	"quoted done in an after-done item":              {"## After done\n- [ ] upload\n  ## Definition of Done\n- [ ] tag\n", [4]string{"tag", "", "", "upload tag"}},
	"#Plan below options is text":                    {"## Options\n- [x] o\n#Plan\n- [ ] p\n", [4]string{"", "", "o p"}},
	"#plan below options is text":                    {"## Options\n- [x] o\n#plan\n- [ ] p\n", [4]string{"", "", "o p"}},
	"##Plan: below options is text":                  {"## Options\n- [x] o\n##Plan:\n- [ ] p\n", [4]string{"", "", "o p"}},
	"##Vorgehen: below options is text":              {"## Options\n- [x] o\n##Vorgehen:\n- [ ] p\n", [4]string{"", "", "o p"}},
	"#Plan below after done is text":                 {"## After done\n- [ ] x\n#Plan\n- [ ] p\n", [4]string{"", "", "", "x p"}},
	"##Plan: below after done is text":               {"## After done\n- [ ] x\n##Plan:\n- [ ] p\n", [4]string{"", "", "", "x p"}},
	"glued text #12 see the plan below options":      {"## Options\n- [x] o\n#12 see the plan\n- [x] q\n", [4]string{"", "", "o q"}},
	"glued text ##Implementation plan below options": {"## Options\n- [x] o\n##Implementation plan\n- [x] q\n", [4]string{"", "", "o q"}},
	"quoted fence below options":                     {"## Options\n- [x] o\n```\n## Plan the rollout\n```\n- [x] q\n", [4]string{"", "", "o q"}},
	"quoted comment below options":                   {"## Options\n- [x] o\n<!--\n## steps to skip\n-->\n- [x] q\n", [4]string{"", "", "o q"}},
	"quoted item text below options":                 {"## Options\n- [x] o\n  ## why: see the plan\n- [x] q\n", [4]string{"", "", "o q"}},
	"quoted ##Definition of Done below after done":   {"## After done\n- [ ] x\n```\n##Definition of Done\n- [ ] a\n```\n", [4]string{"a", "", "", "x a"}},
	"quoted ##/tDefinition of Done below after done": {"## After done\n- [ ] x\n```\n##\tDefinition of Done\n- [ ] a\n```\n", [4]string{"a", "", "", "x a"}},
	"quoted ##Definition of Done: below after done":  {"## After done\n- [ ] x\n```\n##Definition of Done:\n- [ ] a\n```\n", [4]string{"a", "", "", "x a"}},
	"quoted ##Plan below after done":                 {"## After done\n- [ ] x\n```\n##Plan\n- [ ] a\n```\n", [4]string{"", "", "", "x a"}},
}

func parseAll(body string) [4][]DoDItem {
	return [4][]DoDItem{
		SectionDoD:       ParseDoDItems(body),
		SectionPlan:      ParsePlanItems(body),
		SectionOptions:   ParseOptions(body),
		SectionAfterDone: ParseAfterDoneItems(body),
	}
}

func TestSectionsOfHeadings(t *testing.T) {
	for name, tc := range sectionBodies {
		var got [4]string
		for sec, items := range parseAll(tc.body) {
			var texts []string
			for _, it := range items {
				if it.Proof != "" {
					it.Text += "(" + it.Proof + ")"
				}
				texts = append(texts, it.Text)
			}
			got[sec] = strings.Join(texts, " ")
		}
		// Section counts DoD, plan, options, after done.
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}

// In every section, whatever a line that is no heading says and whatever a note
// below holds, the boxes behind it stay where they are and get no company.
func TestNoLineThatIsNoHeadingMovesABox(t *testing.T) {
	secs := []Section{SectionDoD, SectionPlan, SectionOptions, SectionAfterDone}
	texts := []string{"# install", "# plan: v0.7.0 build", "# next steps on the server", "# clean up after done",
		"# see the options", "#12 see the plan", "#79 is the cause", "## more", "##Progress", "##Options", "##Notes", "#after done"}
	blocks := map[string]string{
		"fence": "```sh\n%s\n```\n", "tilde fence": "~~~\n%s\n~~~\n", "comment": "<!--\n%s\n-->\n",
		"item text": "  %s\n", "tab in item": "\t%s\n", "indented code": "\nRun:\n\n    %s\n\n",
		"open fence": "```sh\nmake\n", "open comment": "<!-- make\n", "level one": "%s\n",
	}
	for block, form := range blocks {
		for _, text := range texts {
			if block == "level one" && strings.HasPrefix(text, "## ") {
				continue // that is a heading
			}
			var b strings.Builder
			b.WriteString("# T\n\n")
			for _, sec := range secs {
				b.WriteString("## " + sec.headings()[0] + "\n\n- [x] one\n" + strings.Replace(form, "%s", text, 1) + "- [ ] two\n\n")
			}
			b.WriteString("## Progress\n\n- **2026-12-28 10:00 · ada** — a\n```\n-->\n~~~\n- [ ] theirs\n")
			for sec, items := range parseAll(b.String()) {
				if block == "level one" && Section(sec) != SectionDoD && sectionsNamed(text) != 0 {
					continue // below Options it opens what it names
				}
				if len(items) != 2 || items[0].Text != "one" || items[1].Text != "two" {
					t.Errorf("%s, %q, %s: %+v", block, text, Section(sec), items)
				}
			}
		}
	}
}

func TestCheckboxReadersAndWritersAgree(t *testing.T) {
	texts := func(items []DoDItem) (out []string) {
		for _, it := range items {
			out = append(out, it.Text)
		}
		return out
	}
	for name, tc := range sectionBodies {
		stripped := StripChecklistSections(tc.body)
		for sec, items := range parseAll(tc.body) {
			sec := Section(sec)
			for i, it := range items {
				body, err := SetItemState(tc.body, sec, i, StateSuperseded)
				if err == nil {
					body, err = SetItemProof(body, sec, i, "p")
				}
				if err == nil {
					body, err = SetItemText(body, sec, i, "new")
				}
				if err != nil {
					t.Fatalf("%s: %s item %d: %v", name, sec, i, err)
				}
				got := parseAll(body)[sec]
				if len(got) != len(items) || got[i].Text != "new" || got[i].Proof != "p" || got[i].State != StateSuperseded {
					t.Errorf("%s: %s item %d (%s) written elsewhere: %+v", name, sec, i, it.Text, got)
				}
				// The views draw the other three checklists themselves.
				if sec != SectionOptions && strings.Contains(stripped+"\n", "] "+it.Text+"\n") {
					t.Errorf("%s: %s item %q left in the stripped body: %q", name, sec, it.Text, stripped)
				}
			}
			body, err := AddItem(tc.body, sec, "added")
			if err != nil {
				t.Fatalf("%s: add to %s: %v", name, sec, err)
			}
			if got, want := texts(parseAll(body)[sec]), append(texts(items), "added"); !slices.Equal(got, want) {
				t.Errorf("%s: add to %s: got %q, want %q", name, sec, got, want)
			}
		}
	}
}

// An indented heading that keeps the section belongs to the item, so the next
// item goes below all of it.
func TestAddItemKeepsAnItemWithAQuotedHeadingWhole(t *testing.T) {
	item := "- [ ] upload\n  ## Definition of Done\n  section"
	got, err := AddItem("## After done\n"+item+"\n", SectionAfterDone, "tag")
	if err != nil || !strings.Contains(got, item+"\n- [ ] tag") {
		t.Errorf("%v\n%s", err, got)
	}
}

// A walk that searches the rest of the body for every opening fence takes
// minutes on this; a linear one takes well under a second.
func TestManyUnclosedFencesStayLinear(t *testing.T) {
	body := "## Definition of Done\n" + strings.Repeat("```a\n", 200_000) + "- [ ] a\n"
	start := time.Now()
	if got := ParseDoDItems(body); len(got) != 1 {
		t.Fatalf("got %d items, want 1", len(got))
	}
	if took := time.Since(start); took > 30*time.Second {
		t.Errorf("walk took %s", took)
	}
}

// A criterion of several lines, one of them a comment, hides none behind it.
func TestNewBodyKeepsACriterionOfSeveralLinesTogether(t *testing.T) {
	body := NewBody("t", []string{"run it:\r\n# clean up after done", "two"}, nil)
	if items := ParseDoDItems(body); len(items) != 2 || items[1].Text != "two" {
		t.Errorf("items = %+v\n%s", items, body)
	}
}

// The Progress heading is a line, not a text somewhere in the body.
func TestANoteGoesBelowTheProgressHeadingOnly(t *testing.T) {
	d, err := ParseDoc([]byte("---\nid: x\n---\n\n## Definition of Done\n\n- [ ] notes stay below ## Progress\n\n## Progress\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := AppendNote(d, "a\n#79 is the cause", time.Now(), "ada"); err != nil {
		t.Fatal(err)
	}
	if body := d.Body(); !strings.HasSuffix(body, "a\n#79 is the cause\n") || len(Notes(body)) != 1 {
		t.Errorf("the note is not below Progress:\n%s", body)
	}
}
