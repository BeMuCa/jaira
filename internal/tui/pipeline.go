package tui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// recentMove is how long a lane counts as having just received something.
//
// The arrow into it is lit for that window, which is the whole point of the
// compact view: you are watching several agents at once and want to see work
// move without reading counts.
const recentMove = 20 * time.Second

// pipelineStep is one lane, reduced to what the compact view shows.
type pipelineStep struct {
	id      string
	name    string
	tickets int
	agents  int
	waiting bool     // stopped, needs a person
	asking  bool     // stopped, needs an answer
	fresh   bool     // something arrived here just now
	who     string   // tier of the agent that runs the lane, or "Person"
	loopTo  []string // rejects-to: where a send-back from this lane goes
	loopMax int      // max-rounds: send-backs in a row before a person decides; 0 = no limit
	agentic bool     // the lane has an agent step, so its tier and agent count can be set
	planned int      // agents: how many agents the lane file asks for at once
}

// laneWho says who runs a lane: the model tier for an agentic lane, Person for
// a lane a person leaves, and nothing for a lane with no agent step.
func laneWho(l *lane.Lane) string {
	switch {
	case l.Agentic:
		return l.ModelTier
	case l.RequiresHumanExit, l.RequiresQuestion:
		return "Person"
	}
	return ""
}

// loopLimit is a loop's max-rounds as the compact view writes it, "×3", or ""
// when the lane sets no limit.
func loopLimit(s pipelineStep) string {
	if s.loopMax > 0 {
		return fmt.Sprintf("×%d", s.loopMax)
	}
	return ""
}

// loopTargets are the steps a focused loop lane sends work back to, in board
// order. It is empty when the focused step is no loop or no target is on the
// board.
func loopTargets(steps []pipelineStep, focus int) []int {
	if focus < 0 || focus >= len(steps) {
		return nil
	}
	var out []int
	for i, s := range steps {
		if slices.Contains(steps[focus].loopTo, s.id) {
			out = append(out, i)
		}
	}
	return out
}

func (m *Model) pipelineSteps() []pipelineStep {
	now := time.Now()
	byLane := map[string][]*ticket.Ticket{}
	for _, t := range m.tickets {
		byLane[t.Status] = append(byLane[t.Status], t)
	}
	// Sessions say which ticket each agent is on, which is how a step knows an
	// agent is working in it rather than merely having tickets parked there.
	// Workers are read from every working tree, not only this one.
	agentOn := map[string]int{}
	sess := m.sessions
	if m.graph {
		sess = nil
		for _, w := range m.workers {
			sess = append(sess, w.Session)
		}
	}
	for _, s := range sess {
		if s.Stale() || s.TicketID == "" {
			continue
		}
		for _, t := range m.tickets {
			if t.ID == s.TicketID {
				agentOn[t.Status]++
			}
		}
	}

	var out []pipelineStep
	for _, l := range m.lanes.Lanes {
		ts := byLane[l.ID]
		st := pipelineStep{id: l.ID, name: l.Name, tickets: len(ts), agents: agentOn[l.ID], who: laneWho(l), loopTo: l.RejectsTo, loopMax: l.MaxRounds, agentic: l.Agentic, planned: l.Agents}
		st.waiting = l.RequiresHumanExit && len(ts) > 0
		st.asking = l.RequiresQuestion && len(ts) > 0
		for _, t := range ts {
			if now.Sub(t.UpdatedAt) < recentMove {
				st.fresh = true
			}
		}
		out = append(out, st)
	}
	return out
}

// stepStyle picks the colour. The two states worth distinguishing are the ones
// that ask something of you, and they ask different things: an answer, or a
// decision on finished work.
func stepStyle(s pipelineStep, focused bool) lipgloss.Style {
	switch {
	case s.asking:
		return styAsks
	case s.waiting:
		return styReview
	case s.agents > 0:
		return styOK
	case focused:
		return stySelected
	case s.tickets == 0:
		return styMeta
	}
	return styLaneTitle
}

// renderStep draws one step as a rounded cell: name, a dot per ticket, and the
// agent count when any are working in it.
func renderStep(s pipelineStep, focused, target, graph bool) string {
	const inner = 13
	sty := stepStyle(s, focused)

	dots := ""
	switch {
	case s.tickets == 0:
		dots = styMeta.Render("·")
	case s.tickets <= 6:
		dots = sty.Render(strings.Repeat("●", s.tickets))
	default:
		// Beyond a handful the dots stop being countable, so the number carries it.
		dots = sty.Render("●●●●●") + styMeta.Render(fmt.Sprintf("+%d", s.tickets-5))
	}

	tail := ""
	if s.agents > 0 {
		tail = styAgentic.Render(fmt.Sprintf("◆%d", s.agents))
	}

	// A loop's target is drawn with a double border, the one mark that stays
	// readable in a monochrome terminal.
	border := lipgloss.RoundedBorder()
	if target {
		border = lipgloss.DoubleBorder()
	}
	box := lipgloss.NewStyle().Border(border).Width(inner).Align(lipgloss.Center)
	if focused || target {
		box = box.BorderForeground(colAccent)
	} else {
		box = box.BorderForeground(colFaint)
	}
	// The name must never wrap: a two-line cell is taller than its neighbours and
	// the whole row stops lining up. Every cell is three lines of content, with
	// an empty third line when the lane carries nothing, so the row stays level.
	body := sty.Render(truncate(s.name, inner-2)) + "\n" + dots
	if tail != "" {
		body += "  " + tail
	}
	if !graph {
		return box.Render(body)
	}
	// The third line says who runs the lane and, for a loop, its limit. The
	// limit is kept whole and the tier gives way first, so a cell is the same
	// height as before loops were drawn and "×12" is never cut to "×…".
	mark := ""
	if len(s.loopTo) > 0 {
		mark = "↺"
		if l := loopLimit(s); l != "" {
			mark += " " + l
		}
	}
	room := inner - 2
	if mark != "" {
		room -= lipgloss.Width(mark) + 1
	}
	// The planned agent count stands in front of the tier and is kept whole
	// too: "2×strong" may lose letters of the tier, never the number.
	count := ""
	if s.agentic && s.planned > 1 {
		count = fmt.Sprintf("%d×", s.planned)
	}
	who := count + truncate(s.who, room-lipgloss.Width(count))
	if who != "" && mark != "" {
		who += " "
	}
	body += "\n" + styMeta.Render(who+mark)
	return box.Render(body)
}

// projectTabs renders each recorded board as "N name", numbered for the 1-9
// switch, marking the open one and any board with a live session. Shared by
// the compact view's banner and the board view's thinner line above the
// columns, so the two agree on what a number means and on what "live" looks
// like without two copies to keep in step.
func (m *Model) projectTabs() []string {
	var tabs []string
	for i, p := range m.projects {
		if i >= 9 {
			break
		}
		sty := styMeta
		label := fmt.Sprintf("%d %s", i+1, p.Name)
		if p.Root == m.projectRoot {
			// The board you are standing in is marked with a glyph, not only with
			// a colour: the same rule the rest of the board follows, and colour
			// alone is easy to miss on a line that also carries the live marker.
			sty = stySelected
			label = "▸ " + label
		}
		tab := sty.Render(label)
		// Liveness is marked with a glyph, not colour alone, matching the rule
		// the rest of the board follows for state.
		if m.liveBoards[p.Root] {
			tab += styAgentic.Render(" ◆")
		}
		tabs = append(tabs, tab)
	}
	return tabs
}

// switchToProject switches the board in place when n (1-based, as a person types it) names a
// recorded board other than the one already open. Both the compact view and
// the board view call this, so a number means the same board everywhere.
// Switching to the board already open, or to a number beyond the list, is a
// no-op rather than a reload.
func (m *Model) switchToProject(n int) tea.Cmd {
	i := n - 1
	if i < 0 || i >= len(m.projects) {
		return nil
	}
	if m.projects[i].Root == m.projectRoot {
		return nil
	}
	return m.switchBoard(m.projects[i].Root)
}

// workerLines names each live worker that holds a ticket on this board: the
// name of its working tree (never the path), the ticket handle, the lane the
// board has the ticket in, and the model when the session names one.
func (m *Model) workerLines() []string {
	byID := make(map[string]*ticket.Ticket, len(m.tickets))
	for _, t := range m.tickets {
		byID[t.ID] = t
	}
	var out []string
	for _, w := range m.workers {
		t, ok := byID[w.TicketID]
		if !ok || w.Stale() {
			continue
		}
		laneName := t.Status
		for _, l := range m.lanes.Lanes {
			if l.ID == t.Status {
				laneName = l.Name
			}
		}
		line := fmt.Sprintf("  %s  %s  %s", filepath.Base(w.Tree), ticket.Handle(t.ID), laneName)
		if w.Model != "" {
			line += "  " + w.Model
		}
		out = append(out, line)
	}
	return out
}

// renderPipeline is the compact overview: the whole flow on one screen.
func (m *Model) renderPipeline() string {
	var b strings.Builder

	// Projects across the top, switchable by number. One keystroke per board is
	// the point — this view exists to be glanced at while several agents run.
	if len(m.projects) > 0 {
		tabs := m.projectTabs()
		b.WriteString(truncate(strings.Join(tabs, styBar.Render("  │  ")), m.width) + "\n")
		b.WriteString(styBar.Render(strings.Repeat("─", m.width)) + "\n\n")
	}

	steps := m.pipelineSteps()
	if len(steps) == 0 {
		return "No lanes are installed."
	}

	// Steps run in a serpentine: left to right, then down and back right to left,
	// so the path stays continuous instead of jumping from the end of one row to
	// the start of the next. A wrapped row reads as a break in the flow; a snake
	// reads as the flow continuing.
	const cellW, arrowW = 15, 5
	perRow := max(1, (m.width+arrowW)/(cellW+arrowW))

	targets := loopTargets(steps, m.laneIdx)

	var rows []string
	for start := 0; start < len(steps); start += perRow {
		end := min(len(steps), start+perRow)
		idx := make([]int, 0, end-start)
		for i := start; i < end; i++ {
			idx = append(idx, i)
		}
		reversed := (start/perRow)%2 == 1
		if reversed {
			for l, r := 0, len(idx)-1; l < r; l, r = l+1, r-1 {
				idx[l], idx[r] = idx[r], idx[l]
			}
		}

		var parts []string
		for n, i := range idx {
			if n > 0 {
				// The arrow points the way the row runs, and lights when the step it
				// leads into has just received work.
				glyph, lit := " ──▶ ", " ━━▶ "
				if reversed {
					glyph, lit = " ◀── ", " ◀━━ "
				}
				arrow := styBar.Render(glyph)
				target := i
				if reversed {
					target = idx[n]
				}
				if steps[target].fresh {
					arrow = styOK.Render(lit)
				}
				parts = append(parts, lipgloss.NewStyle().MarginTop(1).Render(arrow))
			}
			parts = append(parts, renderStep(steps[i], i == m.laneIdx, m.graph && slices.Contains(targets, i), m.graph))
		}
		row := lipgloss.JoinHorizontal(lipgloss.Center, parts...)
		rows = append(rows, row)

		// The connector between rows sits under the end the snake turns at.
		if end < len(steps) {
			pad := 0
			if !reversed {
				pad = max(0, lipgloss.Width(row)-cellW/2-1)
			} else {
				pad = cellW / 2
			}
			rows = append(rows, strings.Repeat(" ", pad)+styBar.Render("▼"))
		}
	}
	b.WriteString(strings.Join(rows, "\n") + "\n")

	// Every loop in one legend under the graph, so a send-back path is visible
	// without focusing its lane. The arrows are not drawn: a line back across the
	// snake would cost more than the graph has room for.
	var loops []string
	for _, s := range steps {
		if !m.graph || len(s.loopTo) == 0 {
			continue
		}
		item := "↺ " + s.name + " → " + strings.Join(s.loopTo, ", ")
		if l := loopLimit(s); l != "" {
			item += " " + l
		}
		// A lane name is the board's own text and can be longer than the terminal.
		loops = append(loops, truncate(item, m.width))
	}
	if len(loops) > 0 {
		for _, l := range wrapHints(loops, max(1, m.width)) {
			b.WriteString(styMeta.Render(l) + "\n")
		}
	}

	if st := m.focusedStep(steps); st != nil {
		b.WriteString("\n" + styLaneTitle.Render(st.name) + " ")
		b.WriteString(styMeta.Render(fmt.Sprintf("· %d ticket(s)", st.tickets)))
		if st.agents > 0 {
			b.WriteString(styAgentic.Render(fmt.Sprintf(" · %d agent(s) working here", st.agents)))
		}
		if st.waiting {
			b.WriteString(styReview.Render(" · waiting on you"))
		}
		if st.asking {
			b.WriteString(styAsks.Render(" · needs an answer"))
		}
		b.WriteString("\n")
		if m.graph && st.agentic {
			line := fmt.Sprintf("runs on tier %s with %d agent(s) at once", st.who, st.planned)
			b.WriteString(styMeta.Render(truncate(line, m.width)) + "\n")
		}
		if m.graph && len(st.loopTo) > 0 {
			limit := "no limit"
			if st.loopMax > 0 {
				limit = fmt.Sprintf("at most %d in a row", st.loopMax)
			}
			line := fmt.Sprintf("%s sends work back to %s, %s", st.name, strings.Join(st.loopTo, ", "), limit)
			b.WriteString(styMeta.Render(truncate(line, m.width)) + "\n")
		}
	}

	if m.graph && m.tuned != "" {
		b.WriteString(styOK.Render(truncate(m.tuned, m.width)) + "\n")
	}

	if lines := m.workerLines(); m.graph && len(lines) > 0 {
		b.WriteString("\n" + styMeta.Render("Workers") + "\n")
		for _, l := range lines {
			b.WriteString(styMeta.Render(truncate(l, m.width)) + "\n")
		}
	}

	body := b.String()
	// Wrapped, never truncated: every key stays visible however narrow the
	// terminal is.
	hints := []string{"enter open step", "1-9 switch project", "v full board", "q/esc quit"}
	if m.graph {
		hints = []string{"enter open step", "t tier", "+/- agents", "1-9 switch project", "v full board", "q/esc quit"}
	}
	lines := wrapHints(hints, max(1, m.width))
	for i, l := range lines {
		lines[i] = styMeta.Render(l)
	}
	footer := strings.Join(lines, "\n")

	// Push the hints to the bottom. Without this they sat directly under the
	// diagram with the rest of the terminal blank beneath them, which reads as
	// the view having failed to fill the screen.
	used := strings.Count(body, "\n") + 1
	if gap := m.height - used - 1 - len(lines); gap > 0 {
		body += strings.Repeat("\n", gap)
	}
	return body + "\n" + footer
}

func (m *Model) focusedStep(steps []pipelineStep) *pipelineStep {
	if m.laneIdx < 0 || m.laneIdx >= len(steps) {
		return nil
	}
	return &steps[m.laneIdx]
}

// pipelineKey handles the compact view. Navigation is wasd as well as the arrow
// keys, because this is the view you sit in with one hand.
func (m *Model) pipelineKey(s string) (bool, tea.Cmd) {
	m.tuned = ""
	switch s {
	case "a", "left", "h":
		if m.laneIdx > 0 {
			m.laneIdx--
		}
	case "d", "right", "l":
		if m.laneIdx < len(m.lanes.Lanes)-1 {
			m.laneIdx++
		}
	case "w", "up", "k":
		m.laneIdx = 0
	case "s", "down", "j":
		m.laneIdx = len(m.lanes.Lanes) - 1
	case "enter":
		// Opening a step goes deeper into that one lane, filling the screen — not
		// sideways into the multi-column board, which is a different view of
		// everything rather than more of what you picked.
		m.mode = modeLaneFocus
	case "v":
		m.mode = modeBoard
	case "t":
		if !m.graph {
			return false, nil
		}
		m.tuneLane(func(l *lane.Lane) error {
			return lane.SetTier(l, nextTier(m.lanes.Lanes, l.ModelTier))
		})
	case "+", "=":
		if m.graph {
			m.stepAgents(1)
		}
	case "-":
		if m.graph {
			m.stepAgents(-1)
		}
	default:
		if len(s) == 1 && s[0] >= '1' && s[0] <= '9' {
			return false, m.switchToProject(int(s[0] - '0'))
		}
		return false, nil
	}
	return false, nil
}

// nextTier is the tier t steps to from cur: cheap, strong and every tier a lane
// of this board already names, in alphabetical order, round and round. A tier
// is a local alias with no fixed list, so the board's own files are the list.
func nextTier(lanes []*lane.Lane, cur string) string {
	tiers := []string{"cheap", "strong"}
	for _, l := range lanes {
		if l.ModelTier != "" && !slices.Contains(tiers, l.ModelTier) {
			tiers = append(tiers, l.ModelTier)
		}
	}
	slices.Sort(tiers)
	return tiers[(slices.Index(tiers, cur)+1)%len(tiers)]
}

// stepAgents moves the focused lane's agent count by delta within 1 to 9, the
// range a lane file may name.
func (m *Model) stepAgents(delta int) {
	m.tuneLane(func(l *lane.Lane) error {
		return lane.SetAgents(l, min(max(l.Agents+delta, 1), 9))
	})
}

// tuneLane applies set to the focused lane's file and reads the board again,
// so the graph and the line under it show what the file now says rather than
// what was asked for. A lane file that is also in the catalogue, byte for
// byte, is written through as an E edit in the lane settings is; otherwise
// that screen would call the lane drifted and R would pull the old copy back
// over the setting.
func (m *Model) tuneLane(set func(*lane.Lane) error) {
	if m.laneIdx < 0 || m.laneIdx >= len(m.lanes.Lanes) {
		return
	}
	was := m.lanes.Lanes[m.laneIdx]
	catPath, catBefore := catalogueTwin(was.Source, was.ID)
	err := set(was)
	if err == nil {
		err = m.reload()
	}
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	now, ok := m.lanes.Get(was.ID)
	if !ok || (now.ModelTier == was.ModelTier && now.Agents == was.Agents) {
		return
	}
	file := now.Source
	if rel, err := filepath.Rel(m.store.Root, file); err == nil {
		file = rel
	}
	m.tuned = fmt.Sprintf("%s: tier %s, %d agent(s), written to %s", now.Name, now.ModelTier, now.Agents, file)
	if catPath != "" {
		if msg, isErr := writeThrough(now.Source, catPath, catBefore); isErr {
			m.notify(msg, true)
		} else if msg != "" {
			m.tuned += " and " + catPath
		}
	}
}
