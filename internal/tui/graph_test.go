package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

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

// DoD 1: every lane is a box with its name in the top edge and who runs it in
// the bottom edge, an arrow runs between neighbours, and the whole graph
// stands in the middle of the window.
func TestGraphDrawsLanesAsBoxesWithArrowsCentred(t *testing.T) {
	m := pipelineModel(t, 160, 40)
	m.laneIdx = 0
	lines := graphLinesOf(m)

	top := lineWith(lines, "╭Brainstorm")
	for _, want := range []string{"Backlog", "╭Brainstorm", "Todo", "╭Pre-process", "╭Implementing", "╭HITL", "╭Review", "╭Human Review", "Done", "Blocked"} {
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
	// The middle line carries an arrow head into every lane but the first.
	mid := lines[indexOf(lines, top)+1]
	if n := strings.Count(mid, "▶"); n != len(m.lanes.Lanes)-1 {
		t.Errorf("%d arrows on the row, want %d: %q", n, len(m.lanes.Lanes)-1, mid)
	}
	if strings.Index(top, "Backlog") > strings.Index(top, "Done") {
		t.Errorf("lanes out of board order: %q", top)
	}

	// Centred across: the space left of the row and right of it differ by
	// one column at most.
	left := len(mid) - len(strings.TrimLeft(mid, " "))
	right := 160 - left - lipgloss.Width(strings.TrimSpace(mid))
	if d := left - right; d < -1 || d > 1 {
		t.Errorf("row is not centred: %d columns left, %d right", left, right)
	}
	// And down: the blank lines over the graph and under what follows it
	// differ by one at most.
	first := indexOf(lines, top)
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

// stubBelow is the first line under the top edge top that carries a rail
// head: the line just under the boxes, however tall they are.
func stubBelow(lines []string, top string) string {
	for _, l := range lines[indexOf(lines, top)+1:] {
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
// its label says the limit. Loops to one target share a rail; a second target
// gets a second rail; a loop to a lane not on the board keeps its label.
func TestGraphDrawsEveryLoopAsARail(t *testing.T) {
	m := pipelineModel(t, 160, 40)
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

	for _, want := range []string{
		"↺ Pre-process · Review → Implementing, at most 3× in a row",
		"↺ Human Review → Todo, at most 2× in a row",
		"↺ Brainstorm → nowhere, no limit",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no rail label %q:\n%s", want, out)
		}
	}
	// Two targets on the board, two rails, each with its head under its
	// target's box.
	if n := strings.Count(out, "▲"); n != 2 {
		t.Errorf("%d rail heads, want 2:\n%s", n, out)
	}
	top := lineWith(lines, "╭Brainstorm")
	stub := stubBelow(lines, top)
	for _, id := range []string{"Implementing", "Todo"} {
		x := strings.Index(top, id)
		if x < 0 {
			t.Fatalf("no box %s", id)
		}
		if !strings.Contains(string([]rune(stub)[runeCol(top, x)-1:runeCol(top, x)+8]), "▲") {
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

// DoD 3: a lane with agents 2 or 3 is a block per agent, each showing the
// ticket its worker holds or "· free"; from four agents, or where the height
// is short, the agents are rows in one box.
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

	m, handle := setup(160, 40, 3)
	out := strings.Join(graphLinesOf(m), "\n")
	if n := strings.Count(out, "◆ "+handle); n != 1 {
		t.Errorf("%d blocks show the worker's ticket, want 1:\n%s", n, out)
	}
	if n := strings.Count(out, "· free"); n != 2 {
		t.Errorf("%d free blocks, want 2:\n%s", n, out)
	}
	if n := strings.Count(out, "╭Review"); n != 1 {
		t.Errorf("the lane name stands on %d blocks, want the first only", n)
	}
	// Three boxes of the Review lane: three top edges in its column.
	if n := strings.Count(out, "╭────────"); n != 2 {
		t.Errorf("%d unnamed blocks, want 2:\n%s", n, out)
	}
	if !strings.Contains(out, "3×strong") {
		t.Errorf("the last block does not say 3×strong:\n%s", out)
	}

	for _, c := range []struct {
		name         string
		w, h, agents int
	}{{"four agents", 160, 40, 4}, {"short window", 160, 16, 3}} {
		t.Run(c.name, func(t *testing.T) {
			m, handle := setup(c.w, c.h, c.agents)
			out := strings.Join(graphLinesOf(m), "\n")
			if n := strings.Count(out, "· free"); n != c.agents-1 {
				t.Errorf("%d free rows, want %d:\n%s", n, c.agents-1, out)
			}
			if !strings.Contains(out, "◆ "+handle) {
				t.Errorf("the worker's row is missing:\n%s", out)
			}
			if n := strings.Count(out, "╭────────"); n != 0 {
				t.Errorf("blocks drawn where rows belong:\n%s", out)
			}
		})
	}

	// Tickets no agent holds wait above the blocks.
	m, _ = setup(160, 40, 3)
	m.tickets[1].Status = "review"
	if out := strings.Join(graphLinesOf(m), "\n"); !strings.Contains(out, "● waiting") {
		t.Errorf("the ticket no agent holds is not shown waiting:\n%s", out)
	}
}

// DoD 4 and 9: every lane's box carries its full name at any width; where
// the row is wider than the window it scrolls around the focused lane with
// the lanes beyond each edge counted, rather than shrinking names. 80x24
// keeps the focused lane, the rail and the keys on screen.
func TestGraphShowsFullNamesThenScrolls(t *testing.T) {
	for _, c := range []struct {
		w      int
		scroll bool
	}{{250, false}, {200, false}, {120, true}, {80, true}, {50, true}} {
		m := pipelineModel(t, c.w, 30)
		m.laneIdx = 0
		lines := graphLinesOf(m)
		out := strings.Join(lines, "\n")
		if strings.Contains(out, "…╮") || strings.Contains(out, "…┐") || strings.Contains(out, "…┓") {
			t.Errorf("width %d: a lane name is cut:\n%s", c.w, out)
		}
		if got := strings.Contains(out, "▶ "); got != c.scroll {
			t.Errorf("width %d: scrolling %v, want %v:\n%s", c.w, got, c.scroll, out)
		}
		for _, l := range lines {
			if lipgloss.Width(l) > c.w {
				t.Errorf("width %d: line of %d: %q", c.w, lipgloss.Width(l), l)
			}
		}
	}
	// Scrolling brings every lane into view under its full name.
	m := pipelineModel(t, 80, 30)
	for i, l := range m.lanes.Lanes {
		m.laneIdx = i
		if out := strings.Join(graphLinesOf(m), "\n"); !strings.Contains(out, "┏"+l.Name) {
			t.Errorf("focused on %s, its full name is not on screen:\n%s", l.Name, out)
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
	if !strings.Contains(out, "◀") || !strings.Contains(out, "◀ Backlog") {
		t.Errorf("the lanes to the left are not counted:\n%s", out)
	}
	if len(lines) > 24 {
		t.Errorf("80x24 renders %d lines", len(lines))
	}
	// A rail to Backlog, which is left of the window, ends in an arrow at
	// the edge.
	pipelineLane(t, m, "human").RejectsTo = []string{"backlog"}
	lines = graphLinesOf(m)
	if l := lineWith(lines, "─┘"); !strings.HasPrefix(strings.TrimLeft(l, " "), "◀") {
		t.Errorf("the rail leaving the window has no arrow at the edge: %q", l)
	}
	for _, want := range []string{"↺ Review → Implementing", "t tier", "q/esc quit", "Blocked · 0 ticket(s)"} {
		if !strings.Contains(out, want) {
			t.Errorf("80x24 lacks %q:\n%s", want, out)
		}
	}
}

// DoD 5: M, u and / choose the tickets in the graph too, through the board's
// one filter; a worker on a ticket the filter hides is not counted in its
// lane and stands as +n under the workers.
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
	for _, want := range []string{"Showing: id:" + ticket.Handle(shown.ID) + " · 1 of 6 tickets", "jAIra-shown", "+1 on tickets the filter hides", "esc all tickets"} {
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
		"wide runes":   func(t *testing.T, m *Model) { pipelineLane(t, m, "review").Name = "审查审查审查审查" },
		"nine agents":  func(t *testing.T, m *Model) { pipelineLane(t, m, "review").Agents = 9 },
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

// DoD 9: a plain box is tall enough to list its tickets by handle, the ones
// a worker holds first and marked ◆, and counts the rest when they do not fit.
func TestGraphBoxesListTheirTickets(t *testing.T) {
	m := pipelineModel(t, 250, 40)
	m.laneIdx = 0
	for _, tk := range m.tickets {
		tk.Status = "in-progress"
	}
	liveWorker(m, m.tickets[1], "jAIra-one")
	out := strings.Join(graphLinesOf(m), "\n")
	if !strings.Contains(out, "◆ "+ticket.Handle(m.tickets[1].ID)) {
		t.Errorf("the held ticket is not listed with ◆:\n%s", out)
	}
	if !strings.Contains(out, "● "+ticket.Handle(m.tickets[0].ID)) {
		t.Errorf("the first ticket is not listed by handle:\n%s", out)
	}
	if len(m.tickets) > graphRows-1 && !strings.Contains(out, " more") {
		t.Errorf("%d tickets in %d lines, but nothing says more:\n%s", len(m.tickets), graphRows-1, out)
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

// A terminal too short for everything under the graph says how much it cut.
func TestGraphSaysWhatAShortWindowCuts(t *testing.T) {
	m := pipelineModel(t, 120, 16)
	for _, tk := range m.tickets {
		liveWorker(m, tk, "jAIra-"+ticket.Handle(tk.ID))
	}
	out := strings.Join(graphLinesOf(m), "\n")
	if !strings.Contains(out, "more lines in a taller window") {
		t.Errorf("the cut worker list is not marked:\n%s", out)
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
	m := pipelineModel(t, 160, 40)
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
	for x := col; x < col+12 && x < len(stub); x++ {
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
