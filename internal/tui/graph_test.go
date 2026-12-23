package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
)

// graphLinesOf renders the graph view of m without colour, one string per
// terminal line.
func graphLinesOf(m *Model) []string {
	return strings.Split(stripANSI(m.renderPipeline()), "\n")
}

// lineWith is the first line holding s, or "".
func lineWith(lines []string, s string) string {
	for _, l := range lines {
		if strings.Contains(l, s) {
			return l
		}
	}
	return ""
}

// liveWorker puts a live worker on tk.
func liveWorker(m *Model, tk *ticket.Ticket, tree string) {
	m.workers = append(m.workers, session.Worker{
		Session: session.Session{ID: tree, TicketID: tk.ID, UpdatedAt: time.Now().UTC().Format(time.RFC3339)},
		Tree:    "/w/" + tree,
	})
}

// rowLine is the graph's row: the line with the most arrow heads on it.
func rowLine(lines []string) int {
	best, at := 0, -1
	for i, l := range lines {
		if n := strings.Count(l, "▶"); n > best {
			best, at = n, i
		}
	}
	return at
}

// DoD 1: every lane is a box with its name in the top edge and who runs it in
// the bottom edge, an arrow runs between neighbours, and the whole graph
// stands in the middle of the window. HITL, a lane a person answers in, is
// the figure over the arrow (DoD 15), so it has no box and no head.
func TestGraphDrawsLanesAsBoxesWithArrowsCentred(t *testing.T) {
	m := pipelineModel(t, 300, 40)
	m.laneIdx = 0
	lines := graphLinesOf(m)

	top := lineWith(lines, "╭Brainstorm")
	for _, want := range []string{"Backlog", "╭Brainstorm", "Todo", "╭Pre-process", "╭Implementing", "╭Review", "╭Human Review", "Done", "Blocked"} {
		if !strings.Contains(top, want) {
			t.Errorf("the top edges lack %q: %q", want, top)
		}
	}
	bottom := lineWith(lines, "─strong─")
	for _, want := range []string{"─strong─", "cheap", "─Person─"} {
		if !strings.Contains(bottom, want) {
			t.Errorf("the bottom edges lack %q: %q", want, bottom)
		}
	}
	// The row carries an arrow head into every lane but the first and the
	// figure.
	mid := lines[rowLine(lines)]
	if n := strings.Count(mid, "▶"); n != len(m.lanes.Lanes)-2 {
		t.Errorf("%d arrows on the row, want %d: %q", n, len(m.lanes.Lanes)-2, mid)
	}
	if strings.Index(top, "Backlog") > strings.Index(top, "Done") {
		t.Errorf("lanes out of board order: %q", top)
	}

	// Centred across: the space left of the row and right of it differ by
	// one column at most.
	left := len(mid) - len(strings.TrimLeft(mid, " "))
	right := 300 - left - lipgloss.Width(strings.TrimSpace(mid))
	if d := left - right; d < -1 || d > 1 {
		t.Errorf("row is not centred: %d columns left, %d right", left, right)
	}
	// And down: the blank lines over the graph and under it differ by one
	// at most. The figure's head is the graph's first line.
	first := indexOf(lines, lineWith(lines, " O "))
	above := 0
	for i := first - 1; i >= 0 && strings.TrimSpace(lines[i]) == ""; i-- {
		above++
	}
	below := 0
	for i := len(lines) - 2; i >= 0 && strings.TrimSpace(lines[i]) == ""; i-- {
		below++
	}
	if d := above - below; d < -1 || d > 1 {
		t.Errorf("graph is not centred down: %d blank lines above, %d below\n%s", above, below, strings.Join(lines, "\n"))
	}
}

// stubBelow is the line carrying the rail heads: the first line with a ▲
// under the last bottom edge of a box, however tall the boxes are.
func stubBelow(lines []string, _ string) string {
	last := -1
	for i, l := range lines {
		if strings.ContainsAny(l, "╰┗╚") || strings.Contains(l, "└╌") {
			last = i
		}
	}
	for _, l := range lines[last+1:] {
		if strings.Contains(l, "▲") {
			return l
		}
	}
	return ""
}

func indexOf(lines []string, s string) int {
	for i, l := range lines {
		if l == s {
			return i
		}
	}
	return -1
}

// DoD 2: every loop is a rail under the row, up into its target with ▲, and
// the rail says its limit. Loops to one target share a rail; a second
// target gets a second rail; a loop to a lane not on the board names it.
func TestGraphDrawsEveryLoopAsARail(t *testing.T) {
	m := pipelineModel(t, 300, 40)
	m.laneIdx = 0
	for _, id := range []string{"review", "pre-process"} {
		l := pipelineLane(t, m, id)
		l.RejectsTo, l.MaxRounds = []string{"in-progress"}, 3
	}
	h := pipelineLane(t, m, "signoff")
	h.RejectsTo, h.MaxRounds = []string{"todo"}, 2
	b := pipelineLane(t, m, "brainstorm")
	b.RejectsTo = []string{"nowhere"}
	lines := graphLinesOf(m)
	out := strings.Join(lines, "\n")

	for _, want := range []string{"↺ ×3", "↺ ×2", "→ nowhere no limit"} {
		if !strings.Contains(out, want) {
			t.Errorf("no rail label %q:\n%s", want, out)
		}
	}
	// Two targets on the board, two rail heads, each under its target's box.
	top := lineWith(lines, "╭Brainstorm")
	stub := stubBelow(lines, top)
	if n := strings.Count(stub, "▲"); n != 2 {
		t.Errorf("%d rail heads, want 2:\n%s", n, out)
	}
	for _, id := range []string{"Implementing", "Todo"} {
		x := strings.Index(top, id)
		if x < 0 {
			t.Fatalf("no box %s", id)
		}
		if !strings.Contains(string([]rune(stub)[runeCol(top, x)-1:runeCol(top, x)+20]), "▲") {
			t.Errorf("no ▲ under %s: %q", id, stub)
		}
	}
	rails := 0
	for _, l := range lines {
		if strings.ContainsAny(l, "└┘") && strings.Contains(l, "─") && !strings.ContainsAny(l, "╰╚") {
			rails++
		}
	}
	if rails != 2 {
		t.Errorf("%d rail lines, want 2:\n%s", rails, out)
	}
}

// runeCol turns a byte offset in s into a rune column.
func runeCol(s string, b int) int { return len([]rune(s[:b])) }

// DoD 3 and 12: a lane with agents 2 or more is a block per agent, however
// many, each showing the ticket its worker holds or "· free"; only where the
// height runs out are the agents rows in one box.
func TestGraphFansOutALaneWithSeveralAgents(t *testing.T) {
	setup := func(w, h, agents int) (*Model, string) {
		m := pipelineModel(t, w, h)
		m.laneIdx = 0
		r := pipelineLane(t, m, "review")
		r.Agents = agents
		tk := m.tickets[0]
		tk.Status = "review"
		liveWorker(m, tk, "jAIra-one")
		return m, ticket.Handle(tk.ID)
	}

	for _, agents := range []int{3, 5, 9} {
		m, handle := setup(300, 60, agents)
		out := strings.Join(graphLinesOf(m), "\n")
		if n := strings.Count(out, "◆ "+handle); n != 1 {
			t.Errorf("%d agents: %d blocks show the worker's ticket, want 1:\n%s", agents, n, out)
		}
		if n := strings.Count(out, "· free"); n != agents-1 {
			t.Errorf("%d agents: %d free blocks, want %d:\n%s", agents, n, agents-1, out)
		}
		if n := strings.Count(out, "╭Review"); n != 1 {
			t.Errorf("%d agents: the lane name stands on %d blocks, want the first only", agents, n)
		}
		// One box per agent: the unnamed top edges in the lane's column.
		if n := strings.Count(out, "╭────────"); n != agents-1 {
			t.Errorf("%d agents: %d unnamed blocks, want %d:\n%s", agents, n, agents-1, out)
		}
		if want := fmt.Sprintf("%d×strong", agents); !strings.Contains(out, want) {
			t.Errorf("the last block does not say %s:\n%s", want, out)
		}
	}

	// A window too short for even the smallest blocks: rows in one box.
	m, handle := setup(300, 12, 3)
	out := strings.Join(graphLinesOf(m), "\n")
	if n := strings.Count(out, "· free"); n != 2 {
		t.Errorf("%d free rows, want 2:\n%s", n, out)
	}
	if !strings.Contains(out, "◆ "+handle) {
		t.Errorf("the worker's row is missing:\n%s", out)
	}
	if n := strings.Count(out, "╭────────"); n != 0 {
		t.Errorf("blocks drawn where rows belong:\n%s", out)
	}

	// Tickets no agent holds wait above the blocks.
	m, _ = setup(300, 40, 3)
	m.tickets[1].Status = "review"
	if out := strings.Join(graphLinesOf(m), "\n"); !strings.Contains(out, "● waiting") {
		t.Errorf("the ticket no agent holds is not shown waiting:\n%s", out)
	}
}

// scrolled reports whether the row's line counts lanes beyond an edge.
func scrolled(lines []string) bool {
	return regexp.MustCompile(`◀\d|\d▶`).MatchString(strings.Join(lines, "\n"))
}

// DoD 4 and 9: every lane's box carries its full name at any width; where
// the row is wider than the window it scrolls around the focused lane with
// the lanes beyond each edge counted, rather than shrinking names. 80x24
// keeps the focused lane, the rail and the keys on screen.
func TestGraphShowsFullNamesThenScrolls(t *testing.T) {
	for _, c := range []struct {
		w      int
		scroll bool
	}{{300, false}, {182, false}, {181, true}, {120, true}, {80, true}, {50, true}} {
		m := pipelineModel(t, c.w, 30)
		m.laneIdx = 0
		lines := graphLinesOf(m)
		out := strings.Join(lines, "\n")
		if strings.Contains(out, "…╮") || strings.Contains(out, "…┐") || strings.Contains(out, "…┓") {
			t.Errorf("width %d: a lane name is cut:\n%s", c.w, out)
		}
		if got := scrolled(lines); got != c.scroll {
			t.Errorf("width %d: scrolling %v, want %v:\n%s", c.w, got, c.scroll, out)
		}
		for _, l := range lines {
			if lipgloss.Width(l) > c.w {
				t.Errorf("width %d: line of %d: %q", c.w, lipgloss.Width(l), l)
			}
		}
	}
	// Scrolling brings every lane into view under its full name, the figure
	// of a lane a person answers in under "human".
	m := pipelineModel(t, 80, 30)
	for i, l := range m.lanes.Lanes {
		m.laneIdx = i
		want := "┏" + l.Name
		if l.AsksPerson() {
			want = "human"
		}
		if out := strings.Join(graphLinesOf(m), "\n"); !strings.Contains(out, want) {
			t.Errorf("focused on %s, %q is not on screen:\n%s", l.Name, want, out)
		}
	}

	// The window follows the focused lane to the right end.
	m = pipelineModel(t, 80, 24)
	pipelineLane(t, m, "review").RejectsTo = []string{"in-progress"}
	pipelineLane(t, m, "review").MaxRounds = 3
	m.laneIdx = len(m.lanes.Lanes) - 1
	lines := graphLinesOf(m)
	out := strings.Join(lines, "\n")
	if !strings.Contains(out, "┏Blocked") {
		t.Errorf("the focused last lane is off screen:\n%s", out)
	}
	if !regexp.MustCompile(`◀\d`).MatchString(out) {
		t.Errorf("the lanes to the left are not counted:\n%s", out)
	}
	if len(lines) > 24 {
		t.Errorf("80x24 renders %d lines", len(lines))
	}
	for _, want := range []string{"t tier", "q/esc quit"} {
		if !strings.Contains(out, want) {
			t.Errorf("80x24 lacks %q:\n%s", want, out)
		}
	}
	// A rail to Implementing, which is left of the window, ends in an arrow
	// at the edge.
	for i, l := range m.lanes.Lanes {
		if l.ID == "review" {
			m.laneIdx = i
		}
	}
	lines = graphLinesOf(m)
	if l := lineWith(lines, "─┘"); !strings.HasPrefix(strings.TrimLeft(l, " "), "◀") {
		t.Errorf("the rail leaving the window has no arrow at the edge: %q\n%s", l, strings.Join(lines, "\n"))
	}
}

// DoD 5: M, u and / choose the tickets in the graph too, through the board's
// one filter; a worker on a ticket the filter hides is not counted in its
// lane and stands as +n on the line that says what is shown.
func TestGraphFollowsTheBoardFilter(t *testing.T) {
	m := pipelineModel(t, 160, 40)
	shown, hidden := m.tickets[0], m.tickets[1]
	liveWorker(m, shown, "jAIra-shown")
	liveWorker(m, hidden, "jAIra-hidden")
	m.filter = "id:" + ticket.Handle(shown.ID)

	total := 0
	for _, s := range m.pipelineSteps() {
		total += s.tickets
		if s.id == hidden.Status && s.id != shown.Status && s.agents != 0 {
			t.Errorf("lane %s counts the hidden ticket's worker", s.id)
		}
	}
	if total != 1 {
		t.Errorf("the graph counts %d tickets, want the 1 the filter lets through", total)
	}
	out := strings.Join(graphLinesOf(m), "\n")
	for _, want := range []string{"Showing: id:" + ticket.Handle(shown.ID) + " · 1 of 6 tickets", "+1 worker(s) on tickets the filter hides", "esc all tickets"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing:\n%s", want, out)
		}
	}
	if strings.Contains(out, "jAIra-hidden") {
		t.Errorf("the hidden ticket's worker is named:\n%s", out)
	}

	// esc first gives back every ticket and stays in the graph.
	m.key(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.filter != "" || m.mode != modePipeline {
		t.Fatalf("esc: filter %q, mode %v", m.filter, m.mode)
	}

	// u and M open the board's pickers and close back into the graph.
	for _, k := range []struct {
		key string
		in  mode
	}{{"u", modeUsers}, {"M", modeMilestones}} {
		if k.key == "M" && len(m.milestones) == 0 {
			m.pipelineKey("M")
			if m.mode != modeMessage || !strings.Contains(m.message, "No milestones") {
				t.Errorf("M without milestones: mode %v, %q", m.mode, m.message)
			}
			m.mode = modePipeline
			continue
		}
		m.key(tea.KeyPressMsg{Code: rune(k.key[0]), Text: k.key})
		if m.mode != k.in {
			t.Fatalf("%s: mode %v", k.key, m.mode)
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		if m.mode != modePipeline {
			t.Errorf("%s then enter: mode %v, want the graph", k.key, m.mode)
		}
	}

	// / is typed over the graph and returns to it with the filter set.
	m.key(tea.KeyPressMsg{Code: '/', Text: "/"})
	if m.mode != modeFilter {
		t.Fatalf("/: mode %v", m.mode)
	}
	for _, r := range "zzz-none" {
		m.key(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "/zzz-none") || !strings.Contains(out, "t tier") {
		t.Errorf("the filter is not typed over the graph:\n%s", out)
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.mode != modePipeline || m.filter != "zzz-none" {
		t.Errorf("enter: mode %v, filter %q", m.mode, m.filter)
	}
	if out := strings.Join(graphLinesOf(m), "\n"); !strings.Contains(out, "0 of 6 tickets") {
		t.Errorf("the typed filter does not narrow the graph:\n%s", out)
	}

	// / on the board still returns to the board.
	m.mode = modeBoard
	m.key(tea.KeyPressMsg{Code: '/', Text: "/"})
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.mode != modeBoard {
		t.Errorf("/ on the board returns to mode %v", m.mode)
	}
}

// The edges: no window size, lane name, agent count or loop makes a line
// wider than the terminal or the view taller than it.
func TestGraphNeverOverflowsTheTerminal(t *testing.T) {
	variants := map[string]func(t *testing.T, m *Model){
		"plain":      func(t *testing.T, m *Model) {},
		"no tickets": func(t *testing.T, m *Model) { m.tickets = nil },
		"no lanes":   func(t *testing.T, m *Model) { m.lanes.Lanes = nil },
		"long name": func(t *testing.T, m *Model) {
			pipelineLane(t, m, "review").Name = "A very long review lane name indeed"
		},
		"wide runes": func(t *testing.T, m *Model) { pipelineLane(t, m, "review").Name = "审查审查审查审查" },
		"wide runes in a rail label": func(t *testing.T, m *Model) {
			r, p := pipelineLane(t, m, "review"), pipelineLane(t, m, "pre-process")
			r.Name, r.RejectsTo, r.MaxRounds = "日本語日本語", []string{"in-progress"}, 2
			p.RejectsTo, p.MaxRounds = []string{"in-progress"}, 3
		},
		"nine agents": func(t *testing.T, m *Model) { pipelineLane(t, m, "review").Agents = 9 },
		"ideas over backlog": func(t *testing.T, m *Model) {
			m.lanes.Lanes = append([]*lane.Lane{{ID: "ideas", Name: "Ideas"}}, m.lanes.Lanes...)
		},
		"person lane first": func(t *testing.T, m *Model) {
			h := pipelineLane(t, m, "human")
			m.lanes.Lanes = append([]*lane.Lane{h}, m.lanes.Lanes...)
		},
		"missing loop": func(t *testing.T, m *Model) { pipelineLane(t, m, "review").RejectsTo = []string{"nowhere"} },
		"many workers": func(t *testing.T, m *Model) {
			pipelineLane(t, m, "review").Agents = 2
			for _, tk := range m.tickets {
				tk.Status = "review"
				liveWorker(m, tk, "jAIra-"+ticket.Handle(tk.ID))
			}
		},
		"every loop": func(t *testing.T, m *Model) {
			for _, l := range m.lanes.Lanes {
				l.RejectsTo, l.MaxRounds = []string{"backlog"}, 3
			}
		},
	}
	for name, set := range variants {
		for _, w := range []int{30, 60, 80, 120, 250} {
			for _, h := range []int{16, 24, 60} {
				m := pipelineModel(t, w, h)
				set(t, m)
				for focus := range len(m.lanes.Lanes) {
					m.laneIdx = focus
					lines := graphLinesOf(m)
					if len(lines) > h {
						t.Errorf("%s %dx%d focus %d: %d lines", name, w, h, focus, len(lines))
					}
					for _, l := range lines {
						if lipgloss.Width(l) > w {
							t.Errorf("%s %dx%d focus %d: line of %d: %q", name, w, h, focus, lipgloss.Width(l), l)
						}
					}
				}
			}
		}
	}
}

// DoD 17: a box says how many tickets it holds and how many agents work
// there, and lists no ticket: a handle does not say whether it is running.
func TestGraphBoxesShowOnlyCountAndAgents(t *testing.T) {
	m := pipelineModel(t, 300, 40)
	m.laneIdx = 0
	for _, tk := range m.tickets {
		tk.Status = "in-progress"
	}
	liveWorker(m, m.tickets[1], "jAIra-one")
	out := strings.Join(graphLinesOf(m), "\n")
	if want := strings.Repeat("●", len(m.tickets)) + " ◆1"; !strings.Contains(out, want) {
		t.Errorf("the box does not say %q:\n%s", want, out)
	}
	for _, tk := range m.tickets {
		if strings.Contains(out, ticket.Handle(tk.ID)) {
			t.Errorf("a plain box lists ticket %s:\n%s", ticket.Handle(tk.ID), out)
		}
	}
}

// A count never loses digits to a narrow box: the dot goes first, then the
// agents, never the number.
func TestGraphBoxCountIsNeverCut(t *testing.T) {
	for _, c := range []struct {
		w, tickets, agents int
		want, not          string
	}{
		{6, 1234, 0, "1234", ""},
		{8, 100, 2, "100 ◆2", ""},
		{8, 3, 2, "●●● ◆2", ""},
		{6, 9999, 3, "9999", "◆"},
		{6, 10000, 0, "10k", ""},
		{6, 123456, 1, "123k", "◆"},
	} {
		cv := newLayerCanvas(c.w, 1)
		boxContent(cv, graphNode{w: c.w}, 0, pipelineStep{tickets: c.tickets, agents: c.agents}, 0, 0, 0)
		got := stripANSI(cv.line(0, 0, c.w))
		if !strings.Contains(got, c.want) || (c.not != "" && strings.Contains(got, c.not)) {
			t.Errorf("%d tickets, %d agents in %d: %q, want %q", c.tickets, c.agents, c.w, got, c.want)
		}
	}
}

// A fan-out's trunk past the window's edge is no rail: no edge arrow for it.
func TestGraphEdgeArrowOnlyForRails(t *testing.T) {
	m := pipelineModel(t, 80, 40)
	for _, l := range m.lanes.Lanes {
		l.Agents, l.RejectsTo = 2, nil
	}
	for focus := range 2 {
		m.laneIdx = focus
		for _, l := range graphLinesOf(m) {
			if strings.HasSuffix(l, " ▶") || strings.HasPrefix(l, "  ◀") {
				t.Errorf("focus %d: an edge arrow without a rail: %q", focus, l)
			}
		}
	}
}

// DoD 13: nothing stands under the graph — no loop line, no lanes beyond the
// edges, no lane info, no workers — but the line t, + or - last wrote, right
// over the keys.
func TestGraphNothingStandsUnderTheGraph(t *testing.T) {
	for _, w := range []int{300, 120, 80} {
		m := pipelineModel(t, w, 40)
		pipelineLane(t, m, "review").RejectsTo = []string{"in-progress"}
		pipelineLane(t, m, "review").MaxRounds = 3
		for _, tk := range m.tickets {
			liveWorker(m, tk, "jAIra-"+ticket.Handle(tk.ID))
		}
		focusLane(t, m, "review")
		lines := graphLinesOf(m)
		out := strings.Join(lines, "\n")
		for _, not := range []string{"Workers", "jAIra-", "ticket(s)", "sends work back", "runs on tier", "at most 3× in a row", "▶ Human", "◀ Backlog"} {
			if strings.Contains(out, not) {
				t.Errorf("width %d: %q stands on the page:\n%s", w, not, out)
			}
		}
		// The last line drawn by the graph is followed only by blank lines
		// and the keys.
		keys := lineWith(lines, "enter open step")
		k := indexOf(lines, keys)
		last := -1
		for i, l := range lines[:k] {
			if strings.ContainsAny(l, "┘└╯╰▲") {
				last = i
			}
		}
		for _, l := range lines[last+1 : k] {
			if strings.TrimSpace(l) != "" {
				t.Errorf("width %d: %q stands between the graph and the keys:\n%s", w, l, out)
			}
		}

		m.tuned = "Review: tier cheap, 1 agent(s), written to .jaira/lanes/review.md"
		lines = graphLinesOf(m)
		k = indexOf(lines, lineWith(lines, "enter open step"))
		if k < 1 || !strings.HasPrefix(lines[k-1], "Review: tier cheap") {
			t.Errorf("width %d: the setting is not right over the keys:\n%s", w, strings.Join(lines, "\n"))
		}
	}
}

// The count of tickets waiting above a fan-out keeps its digits the same way.
func TestGraphWaitingCountIsNeverCut(t *testing.T) {
	for n, want := range map[int]string{2: "●●", 99999: "●99999", 100000: "100000", 1234567: "1234k"} {
		if got := waitingText(n, 6); got != want {
			t.Errorf("waitingText(%d, 6) = %q, want %q", n, got, want)
		}
	}
}

// A lane that sends work back and receives it keeps both: its own rail drops
// beside the ▲ of the rail coming in, and no rail covers another's head.
func TestGraphRailsOfALaneThatSendsAndReceives(t *testing.T) {
	m := pipelineModel(t, 300, 40)
	m.laneIdx = 0
	pipelineLane(t, m, "in-progress").RejectsTo = []string{"todo"}
	pipelineLane(t, m, "review").RejectsTo = []string{"in-progress"}
	lines := graphLinesOf(m)
	top := lineWith(lines, "╭Brainstorm")
	stub := []rune(stubBelow(lines, top))
	if n := strings.Count(string(stub), "▲"); n != 2 {
		t.Fatalf("%d heads, want 2: %q", n, string(stub))
	}
	col := runeCol(top, strings.Index(top, "Implementing"))
	for x := col; x < col+24 && x < len(stub); x++ {
		if stub[x] == '▲' {
			if x+1 >= len(stub) || stub[x+1] != '│' {
				t.Errorf("Implementing's own rail does not drop beside its ▲: %q", string(stub))
			}
			return
		}
	}
	t.Errorf("no ▲ under Implementing: %q", string(stub))
}

// A message raised while / is typed over the graph goes back to the graph.
func TestGraphMessageOverTheFilterReturnsToTheGraph(t *testing.T) {
	m := pipelineModel(t, 160, 40)
	m.key(tea.KeyPressMsg{Code: '/', Text: "/"})
	m.notify("something failed", true)
	m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.mode != modePipeline {
		t.Errorf("dismissed to mode %v, want the graph", m.mode)
	}
}

// boxAt measures the box whose top-left corner and name are edge: its width,
// its height and the columns between its right edge and the next box.
func boxAt(t *testing.T, lines []string, edge string) (w, h, gap int) {
	t.Helper()
	for i, l := range lines {
		r := []rune(l)
		b := strings.Index(l, edge)
		if b < 0 {
			continue
		}
		x := runeCol(l, b)
		right := x + 1
		for right < len(r) && !strings.ContainsRune("╮┐┓╗", r[right]) {
			right++
		}
		bottom := i + 1
		for bottom < len(lines) && (len([]rune(lines[bottom])) <= x || !strings.ContainsRune("╰└┗╚", []rune(lines[bottom])[x])) {
			bottom++
		}
		mid := []rune(lines[(i+bottom)/2])
		next := right + 1
		for next < len(mid) && !strings.ContainsRune("│╎┃║", mid[next]) {
			next++
		}
		return right - x + 1, bottom - i + 1, next - right - 1
	}
	t.Fatalf("no box %q", edge)
	return
}

// DoD 18: every box is as wide as the longest lane name in a box plus the
// frame, whatever its own name. Only a foot, an agent's row or a count longer
// than every name widens them, all alike; the figure's name does not count.
func TestGraphBoxesAreAsWideAsTheLongestName(t *testing.T) {
	widths := func(m *Model) map[int]bool {
		steps := m.pipelineSteps()
		got := map[int]bool{}
		for _, n := range layoutGraph(steps, graphSizes[0], true).nodes {
			if !n.detour {
				got[n.w] = true
			}
		}
		return got
	}
	only := func(what string, got map[int]bool, inner int) {
		t.Helper()
		if len(got) != 1 || !got[inner+2] {
			t.Errorf("%s: box widths %v, want only %d", what, got, inner+2)
		}
	}

	m := pipelineModel(t, 300, 60)
	m.laneIdx = 0
	pipelineLane(t, m, "review").Agents = 5
	pipelineLane(t, m, "human").Name = "A person lane with a long name"
	only("default lanes", widths(m), len("Human Review"))
	lines := graphLinesOf(m)
	for _, edge := range []string{"┏Backlog", "╭Implementing", "╭Review", "╭Human Review"} {
		if w, _, _ := boxAt(t, lines, edge); w != len("Human Review")+2 {
			t.Errorf("%s is drawn %d wide, want %d:\n%s", edge, w, len("Human Review")+2, strings.Join(lines, "\n"))
		}
	}

	pipelineLane(t, m, "todo").Name = "A lane with a longer name"
	only("one longer name", widths(m), len("A lane with a longer name"))

	// Names shorter than what stands in the boxes.
	for _, l := range m.lanes.Lanes {
		l.Name = "X"
	}
	only("foot 5×strong", widths(m), len([]rune("5×strong")))
	pipelineLane(t, m, "review").Agents = 1
	only("foot Person", widths(m), len("Person"))
	steps := []pipelineStep{{name: "X", tickets: 1234, agents: 12}, {name: "Y"}}
	if w := boxWidth(steps, []bool{false, false}); w != len([]rune("●1234 ◆12"))+2 {
		t.Errorf("a count longer than the names: width %d", w)
	}
	steps = []pipelineStep{{name: "X", who: "s", agentic: true, planned: 2}}
	if w := boxWidth(steps, []bool{false}); w != len([]rune("· free"))+2 {
		t.Errorf("a free agent longer than the names: width %d", w)
	}
}

// DoD 19: a plain box is 7 lines and an agent's block 3, half of b6550b33's
// 13 and 5; the arrow between two boxes keeps its 5 columns.
func TestGraphBoxesAreHalfAsTall(t *testing.T) {
	m := pipelineModel(t, 300, 60)
	m.laneIdx = 0
	pipelineLane(t, m, "review").Agents = 2
	lines := graphLinesOf(m)
	if _, h, gap := boxAt(t, lines, "┏Backlog"); h != 7 || gap != 5 {
		t.Errorf("Backlog box is %d lines with a %d-column arrow, want 7 and 5:\n%s", h, gap, strings.Join(lines, "\n"))
	}
	if _, h, _ := boxAt(t, lines, "╭Review"); h != 3 {
		t.Errorf("an agent's block is %d lines, want 3", h)
	}
}

// DoD 11: every arrow head meets its box on the box's middle line — a plain
// box, every block of a fan-out and the rows of one — at every height.
func TestGraphArrowsMeetBoxesInTheMiddle(t *testing.T) {
	for _, h := range []int{60, 40, 30, 24, 16, 12} {
		for _, agents := range []int{2, 3, 5} {
			m := pipelineModel(t, 300, h)
			pipelineLane(t, m, "review").Agents = agents
			pipelineLane(t, m, "pre-process").Agents = 2
			m.tickets[1].Status = "review"
			lines := graphLinesOf(m)
			heads := 0
			for j, l := range lines {
				r := []rune(l)
				for x, c := range r {
					if c != '▶' || x+1 >= len(r) || !strings.ContainsRune("│╎┃║", r[x+1]) {
						continue
					}
					heads++
					up, down := j, j
					for up > 0 && !strings.ContainsRune("╭┌┏╔", []rune(lines[up])[x+1]) {
						up--
					}
					for down < len(lines)-1 && !strings.ContainsRune("╰└┗╚", []rune(lines[down])[x+1]) {
						down++
					}
					if j-up != down-j {
						t.Errorf("height %d, %d agents: the arrow on line %d meets a box from %d to %d:\n%s", h, agents, j, up, down, strings.Join(lines, "\n"))
					}
				}
			}
			if heads == 0 {
				t.Errorf("height %d: no arrow head found:\n%s", h, strings.Join(lines, "\n"))
			}
		}
	}
}

// DoD 15: a lane a person answers in is a way off the arrow above the row,
// up to a stick figure with "human" under it, and back onto the arrow; the
// arrow itself runs on to the next lane.
func TestGraphPersonLaneIsAFigureAboveTheRow(t *testing.T) {
	m := pipelineModel(t, 300, 40)
	m.laneIdx = 0
	lines := graphLinesOf(m)
	row := rowLine(lines)
	fig := indexOf(lines, lineWith(lines, " O "))
	if fig < 0 || fig >= row {
		t.Fatalf("no figure above the row:\n%s", strings.Join(lines, "\n"))
	}
	for k, want := range []string{"O", "/|\\", "/ \\", "human", "┌", "┴"} {
		if !strings.Contains(lines[fig+k], want) {
			t.Errorf("line %d under the figure lacks %q: %q", k, want, lines[fig+k])
		}
	}
	if !strings.Contains(lines[row-1], "▲") || !strings.Contains(lines[row-1], "┐") {
		t.Errorf("the way up to the figure is not drawn: %q", lines[row-1])
	}
	if strings.Contains(strings.Join(lines, "\n"), "HITL") {
		t.Errorf("the person's lane is still a box:\n%s", strings.Join(lines, "\n"))
	}
	// Its ticket count stands under the figure; focusing it is possible.
	pipelineLane(t, m, "human")
	for i, l := range m.lanes.Lanes {
		if l.ID == "human" {
			m.laneIdx = i
		}
	}
	if out := strings.Join(graphLinesOf(m), "\n"); !strings.Contains(out, "human") {
		t.Errorf("focused, the figure is gone:\n%s", out)
	}
	// At either end of the board there is no arrow to leave: a box again.
	m.lanes.Lanes = append(m.lanes.Lanes[:0:0], m.lanes.Lanes...)
	for i, l := range m.lanes.Lanes {
		if l.ID == "human" {
			m.lanes.Lanes = append(append(m.lanes.Lanes[:i:i], m.lanes.Lanes[i+1:]...), l)
			break
		}
	}
	m.laneIdx = len(m.lanes.Lanes) - 1
	if out := strings.Join(graphLinesOf(m), "\n"); !strings.Contains(out, "┏HITL") {
		t.Errorf("the person's lane at the end is not a box:\n%s", out)
	}
}

// DoD 16: Ideas stands over Backlog with an arrow down into it, both in one
// column, and the row runs on from Backlog.
func TestGraphStacksIdeasOverBacklog(t *testing.T) {
	m := pipelineModel(t, 300, 40)
	m.lanes.Lanes = append([]*lane.Lane{{ID: "ideas", Name: "Ideas"}}, m.lanes.Lanes...)
	m.laneIdx = 2
	lines := graphLinesOf(m)
	out := strings.Join(lines, "\n")
	ideas := lineWith(lines, "┌Ideas")
	backlog := lineWith(lines, "┌Backlog")
	if ideas == "" || backlog == "" {
		t.Fatalf("no Ideas or Backlog box:\n%s", out)
	}
	ix, bx := runeCol(ideas, strings.Index(ideas, "Ideas")), runeCol(backlog, strings.Index(backlog, "Backlog"))
	if ix != bx {
		t.Errorf("Ideas at column %d, Backlog at %d: not one column", ix, bx)
	}
	i, b := indexOf(lines, ideas), indexOf(lines, backlog)
	if i >= b || !strings.Contains(lines[b-1], "▼") {
		t.Errorf("Ideas is not over Backlog with an arrow down:\n%s", out)
	}
	// Into every lane but Ideas, Backlog (fed from above) and the figure.
	if strings.Count(lines[rowLine(lines)], "▶") != len(m.lanes.Lanes)-3 {
		t.Errorf("the row has an arrow from Ideas:\n%s", out)
	}
	// Ideas running agents of its own is a box in the row.
	m.lanes.Lanes[0].Agentic, m.lanes.Lanes[0].Agents = true, 2
	if out := strings.Join(graphLinesOf(m), "\n"); strings.Contains(out, "▼") {
		t.Errorf("an Ideas lane with agents is stacked:\n%s", out)
	}
	m.lanes.Lanes[0].Agentic, m.lanes.Lanes[0].Agents = false, 0
	// Without a Backlog right after it, Ideas is a box in the row.
	m.lanes.Lanes[0].ID = "notes"
	if out := strings.Join(graphLinesOf(m), "\n"); strings.Contains(out, "▼") {
		t.Errorf("a lane other than Ideas is stacked:\n%s", out)
	}
}

// A rail label names lanes when their limits differ, and a target not on
// the board by its id; a wide rune in either becomes '?' as in a box's edge,
// so the label is as wide as its runes.
func TestGraphRailLabelKeepsOneCellPerRune(t *testing.T) {
	steps := []pipelineStep{{id: "a", name: "日本語", loopMax: 2}, {id: "b", name: "B", loopMax: 3}, {id: "t", name: "T"}}
	for _, r := range []graphRail{{to: 2, from: []int{0, 1}}, {to: -1, toID: "審查", from: []int{1}}} {
		l := railLabel(steps, r)
		if lipgloss.Width(l) != len([]rune(l)) {
			t.Errorf("rail label %q is %d cells for %d runes", l, lipgloss.Width(l), len([]rune(l)))
		}
	}
}
