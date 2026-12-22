package tui

import (
	"os"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/validate"
)

func withChecklists(body string) *ticket.Ticket {
	t := &ticket.Ticket{
		ID:     "01KZTT3XZ2YQBX93TTSR7BVRCT",
		Title:  "Rate limit the login endpoint",
		Status: "in-progress",
		Body:   body,
	}
	t.DoDItems = ticket.ParseDoDItems(body)
	t.PlanItems = ticket.ParsePlanItems(body)
	return t
}

const twoChecklists = `## Plan

- [x] write the spec
- [~] design the interface
- [ ] implement

## Definition of Done

- [x] 429 returned above 100/min
- [ ] documented in README
`

// The counts are the whole point: "designed but not built" has to be legible
// without opening the ticket, because the failure being designed against is
// believing a ticket is finished when only its first step is.
func TestCardShowsChecklistProgress(t *testing.T) {
	m := newTestModel(t, 150, 32)
	out := stripANSI(m.renderCard(withChecklists(twoChecklists), 40, false))
	if !strings.Contains(out, "Plan 1/3") {
		t.Errorf("card does not show plan progress:\n%s", out)
	}
	if !strings.Contains(out, "DoD 1/2") {
		t.Errorf("card does not show definition-of-done progress:\n%s", out)
	}
}

// A ticket with neither checklist must not gain empty counters.
func TestCardWithoutChecklistsIsUnchanged(t *testing.T) {
	m := newTestModel(t, 150, 32)
	out := stripANSI(m.renderCard(withChecklists("no checklists here\n"), 40, false))
	if strings.Contains(out, "Plan ") || strings.Contains(out, "DoD ") {
		t.Errorf("counters appeared on a ticket with no checklists:\n%s", out)
	}
}

// Two different states both mean "this is waiting on you", but they call for
// different actions — answering a question, versus signing off a review — so
// they must be distinguishable rather than sharing one colour.
func TestWaitingStatesAreDistinct(t *testing.T) {
	m := newTestModel(t, 150, 32)

	human := withChecklists(twoChecklists)
	human.Status = "human"
	human.Question = "should this be per-IP or per-account?"
	humanOut := stripANSI(m.renderCard(human, 40, false))

	// The sign-off state is the lane a person has to get the ticket out of, which
	// is signoff — not the model's review lane, which is the agent's.
	signoff := withChecklists(twoChecklists)
	signoff.Status = "signoff"
	signoffOut := stripANSI(m.renderCard(signoff, 40, false))

	if !strings.Contains(humanOut, "asks") {
		t.Errorf("a ticket waiting on an answer is not labelled:\n%s", humanOut)
	}
	if !strings.Contains(signoffOut, "sign off") {
		t.Errorf("a ticket waiting on sign-off is not labelled:\n%s", signoffOut)
	}
	if humanOut == signoffOut {
		t.Error("the two waiting states render identically")
	}
}

// The detail pane must show the step being worked on, marked distinctly from the
// rest, since "which one is the agent on" is the question it exists to answer.
func TestDetailRendersChecklists(t *testing.T) {
	m := newTestModel(t, 150, 32)
	m.detail = withChecklists(twoChecklists)
	out := stripANSI(m.renderDetail())

	for _, want := range []string{
		"plan", "write the spec", "design the interface", "implement",
		"done when", "documented in README",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("detail pane is missing %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "→") {
		t.Errorf("the in-progress step is not marked:\n%s", out)
	}
	// The raw markdown must not also be dumped underneath the rendered lists.
	if strings.Contains(out, "- [x] write the spec") {
		t.Errorf("raw checklist markdown was printed as well as the rendered list:\n%s", out)
	}
}

// A ticked box without its evidence is a claim nobody can check, so a proof
// must render under its item in the detail pane, for both checklists.
func TestDetailRendersProofUnderItsItem(t *testing.T) {
	m := newTestModel(t, 150, 32)
	body := `## Plan

- [x] write the spec
  proof: docs/spec.md

## Definition of Done

- [x] 429 returned above 100/min
  proof: internal/x.go:12; TestRateLimit
- [ ] documented in README
`
	m.detail = withChecklists(body)
	out := stripANSI(m.renderDetail())

	if !strings.Contains(out, "proof: docs/spec.md") {
		t.Errorf("plan item's proof did not render:\n%s", out)
	}
	if !strings.Contains(out, "proof: internal/x.go:12; TestRateLimit") {
		t.Errorf("definition-of-done item's proof did not render:\n%s", out)
	}
}

// A narrow terminal must not be able to push a checklist line past the edge of
// the pane. Measured with lipgloss.Width rather than len, because display width
// is what actually wraps a terminal.
//
// Note: other parts of the detail pane still overflow at narrow widths — that is
// a known, separate bug. This test guards the checklist rendering only.
func TestChecklistLinesDoNotOverflow(t *testing.T) {
	m := newTestModel(t, 90, 32)
	m.detail = withChecklists(twoChecklists)
	for _, w := range []int{20, 24, 40, 80, 120} {
		m.width = w
		for _, line := range strings.Split(stripANSI(m.renderDetail()), "\n") {
			isChecklistLine := strings.Contains(line, "[x]") ||
				strings.Contains(line, "[~]") ||
				strings.Contains(line, "[ ]") ||
				strings.HasPrefix(strings.TrimSpace(line), "Plan ") ||
				strings.HasPrefix(strings.TrimSpace(line), "Definition of Done")
			if isChecklistLine && lipgloss.Width(line) > w {
				t.Errorf("width %d: checklist line is %d cols: %q", w, lipgloss.Width(line), line)
			}
		}
	}
}

// The board must not contradict the gate. A ticket whose definition of done is a
// checklist in the body satisfies the promotion rule, so the detail pane must not
// claim it is still missing one.
func TestChecklistCountsAsADefinitionOfDone(t *testing.T) {
	tk := withChecklists(twoChecklists)
	tk.Goal, tk.Context, tk.Assignee = "g", "c", "berk"
	if got := validate.Missing(tk); len(got) != 0 {
		t.Errorf("detail pane reports missing fields %v for a ticket with a DoD checklist", got)
	}
}

// Archiving from the board must move the file, not delete it, and the ticket
// must leave the board.
func TestArchiveFromTheBoard(t *testing.T) {
	m := newTestModel(t, 120, 32)
	m.laneIdx, m.cardIdx = 0, 0
	before := len(m.tickets)
	id := m.selected().ID

	m.archiveSelected()

	if len(m.tickets) != before-1 {
		t.Errorf("board still has %d tickets, want %d", len(m.tickets), before-1)
	}
	if _, err := m.store.Load(id); err == nil {
		t.Error("the ticket is still loadable from the board")
	}
	names, err := os.ReadDir(m.store.ArchiveDir())
	if err != nil || len(names) != 1 {
		t.Fatalf("archive holds %v (err %v), want one file", names, err)
	}
}

// K6BGB0: a card whose file is older than its ref shows the ref's state and
// says so, or the person reads a lane this checkout has not caught up with as
// where the ticket stands.
func TestCardMarksAFileBehindItsRef(t *testing.T) {
	m := newTestModel(t, 150, 32)
	tk := withChecklists("no checklists here\n")
	if out := stripANSI(m.renderCard(tk, 40, false)); strings.Contains(out, "⇣") {
		t.Errorf("a current card is marked behind:\n%s", out)
	}
	tk.BehindRef = true
	// 24 is a narrow column; the mark has to survive it whole.
	for _, w := range []int{40, 24} {
		if out := stripANSI(m.renderCard(tk, w, false)); !strings.Contains(out, "⇣ pull") {
			t.Errorf("a card behind its ref is not marked at width %d:\n%s", w, out)
		}
	}
}

// Prose typed between checklist items shows in the detail view, items once and
// the Plan placeholder never.
func TestDetailKeepsChecklistProse(t *testing.T) {
	m := newTestModel(t, 150, 80)
	m.detail = withChecklists("## Plan\n\n<Steps, in order — filled in by the pre-process step, or by you.>\nplan prose\n- [ ] plan item\n\n" +
		"## Definition of Done\n\n- [ ] dod item\n  dod prose\n\n## After done\n\n- [ ] after item\nafter prose\n")
	m.detail.AfterDoneItems = ticket.ParseAfterDoneItems(m.detail.Body)
	out := stripANSI(m.renderDetail())
	for _, w := range []string{"plan prose", "plan item", "dod prose", "dod item", "after prose", "after item"} {
		if n := strings.Count(out, w); n != 1 {
			t.Errorf("%q appears %d times, want 1:\n%s", w, n, out)
		}
	}
	if strings.Contains(out, "<Steps") {
		t.Errorf("placeholder shown:\n%s", out)
	}
}

// A label wider than the label column must not push its first line past the pane.
func TestDetailProseUnderLongLabelFits(t *testing.T) {
	m := newTestModel(t, 150, 80)
	prose := strings.Repeat("prose ", 40)
	m.detail = withChecklists("## Definition of Done\n\n" + prose + "\n- [ ] dod item\n\n" +
		"## Definition of Done, as agreed with the operations team before the release freeze began\n\n" + prose + "\n")
	for _, w := range []int{60, 80, 100} {
		out := stripANSI(m.detailBody(m.detail, w))
		if n := strings.Count(out, "prose"); n != 80 {
			t.Errorf("width %d: %d words of prose, want 80:\n%s", w, n, out)
		}
		for _, line := range strings.Split(out, "\n") {
			if (strings.Contains(line, "prose") || strings.Contains(line, "freeze")) && lipgloss.Width(line) > w {
				t.Errorf("width %d: line is %d cols: %q", w, lipgloss.Width(line), line)
			}
		}
	}
}

// Only '#' signs followed by a space are a heading. '#79 ...' is a line a person
// typed, and a heading with text of its own keeps its label with nothing below.
func TestBodySectionsKeepHashLines(t *testing.T) {
	render := func(body string, width int) string {
		var b strings.Builder
		renderBodySections(&b, ticket.DropLeadingTitle(ticket.StripChecklistSections(body)), width)
		return strings.Join(strings.Fields(stripANSI(b.String())), " ")
	}
	for name, tc := range map[string]struct{ body, want string }{
		"reference under Progress":     {"## Progress\n\n#79 is the cause\n", "progress #79 is the cause"},
		"glued word under Progress":    {"## Progress\n\n#plan the rollout with ops\n", "progress #plan the rollout with ops"},
		"heading above items":          {"### Plan B: after the freeze\n\n- [ ] item\n", "plan b: after the freeze"},
		"reference between Plan items": {"## Plan\n\n- [ ] one\n#42 blocks this\n- [ ] two\n", "plan #42 blocks this [ ] two"},
		"empty sections":               {"## Plan\n\n## Progress\n\n## Options\n\n##\n", ""},
		"fresh ticket":                 {ticket.NewBody("T", nil, nil), ""},
		"fresh ticket with CRLF":       {strings.ReplaceAll(ticket.NewBody("T", nil, nil), "\n", "\r\n"), ""},
	} {
		for _, width := range []int{80, 24} {
			if got := render(tc.body, width); got != tc.want {
				t.Errorf("%s at %d: %q, want %q", name, width, got, tc.want)
			}
		}
	}
}
