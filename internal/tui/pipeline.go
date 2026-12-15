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
	held    []string // the handle each live worker in this lane holds, sorted
	// asksPerson: a lane a person answers in, which work passes by unless it
	// carries a question; the graph draws it as a way off the arrow.
	asksPerson bool
}

// unheld is how many of the lane's tickets no worker holds: the ones waiting
// for an agent of a fan-out to come free.
func (s pipelineStep) unheld() int {
	return max(0, s.tickets-len(slices.Compact(slices.Clone(s.held))))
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

// shownTickets are the board's tickets the board filter lets through — the
// one filter M, u and / write — so the graph shows what the board shows.
func (m *Model) shownTickets() []*ticket.Ticket {
	if m.filter == "" {
		return m.tickets
	}
	var out []*ticket.Ticket
	for _, t := range m.tickets {
		if matches(t, m.filter, m.mstones) {
			out = append(out, t)
		}
	}
	return out
}

func (m *Model) pipelineSteps() []pipelineStep {
	now := time.Now()
	shown := m.shownTickets()
	byLane := map[string][]*ticket.Ticket{}
	byID := make(map[string]*ticket.Ticket, len(shown))
	for _, t := range shown {
		byLane[t.Status] = append(byLane[t.Status], t)
		byID[t.ID] = t
	}
	// Sessions say which ticket each agent is on, which is how a step knows an
	// agent is working in it rather than merely having tickets parked there.
	// Workers are read from every working tree, not only this one. A worker
	// whose ticket the filter hides is not counted: the graph shows the
	// chosen tickets, and the worker list names the rest as +n.
	agentOn := map[string]int{}
	held := map[string][]string{}
	for _, w := range m.workers {
		if w.Stale() || w.TicketID == "" {
			continue
		}
		if t, ok := byID[w.TicketID]; ok {
			agentOn[t.Status]++
			held[t.Status] = append(held[t.Status], ticket.Handle(t.ID))
		}
	}

	var out []pipelineStep
	for _, l := range m.lanes.Lanes {
		ts := byLane[l.ID]
		hs := held[l.ID]
		slices.Sort(hs)
		st := pipelineStep{id: l.ID, name: l.Name, tickets: len(ts), agents: agentOn[l.ID], who: laneWho(l), loopTo: l.RejectsTo, loopMax: l.MaxRounds, agentic: l.Agentic, planned: l.Agents, held: hs, asksPerson: l.AsksPerson()}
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

// hiddenWorkers counts the live workers on tickets of this board the filter
// hides: the graph draws only the chosen tickets, and says these as +n.
func (m *Model) hiddenWorkers() int {
	all := make(map[string]bool, len(m.tickets))
	for _, t := range m.tickets {
		all[t.ID] = true
	}
	shown := map[string]bool{}
	for _, t := range m.shownTickets() {
		shown[t.ID] = true
	}
	hidden := 0
	for _, w := range m.workers {
		if all[w.TicketID] && !w.Stale() && !shown[w.TicketID] {
			hidden++
		}
	}
	return hidden
}

// showingLine says which tickets the graph is drawn from: all of them, or the
// filter M, u and / wrote and how many of the board's tickets pass it. While
// / is being typed over the graph it is the input line.
func (m *Model) showingLine() string {
	if m.mode == modeFilter {
		return truncate(styHelpKey.Render("/")+m.input+stySelected.Render("▏"), m.width)
	}
	if m.filter == "" {
		return styMeta.Render(truncate(fmt.Sprintf("Showing: all %d tickets", len(m.tickets)), m.width))
	}
	line := fmt.Sprintf("Showing: %s · %d of %d tickets", m.filter, len(m.shownTickets()), len(m.tickets))
	if n := m.hiddenWorkers(); n > 0 {
		line += fmt.Sprintf(" · +%d worker(s) on tickets the filter hides", n)
	}
	return stySelected.Render(truncate(line, m.width))
}

// renderPipeline is the graph view: the whole flow on one screen.
func (m *Model) renderPipeline() string {
	var head []string

	// Projects across the top, switchable by number. One keystroke per board is
	// the point — this view exists to be glanced at while several agents run.
	if len(m.projects) > 0 {
		tabs := m.projectTabs()
		head = append(head, truncate(strings.Join(tabs, styBar.Render("  │  ")), m.width), styBar.Render(strings.Repeat("─", m.width)))
	}

	steps := m.pipelineSteps()
	if len(steps) == 0 {
		return "No lanes are installed."
	}
	head = append(head, m.showingLine(), "")

	// Wrapped, never truncated: every key stays visible however narrow the
	// terminal is.
	leave := "q/esc quit"
	if m.filter != "" {
		leave = "esc all tickets  q quit"
	}
	hints := []string{"enter open step", "t tier", "+/- agents", "M milestone", "u user", "/ filter", "1-9 switch project", "G full board", leave}
	foot := wrapHints(hints, max(1, m.width))
	for i, l := range foot {
		foot[i] = styMeta.Render(l)
	}
	// Nothing stands under the graph but what t, + or - last wrote, just
	// over the keys: the graph itself says the rest.
	if m.tuned != "" {
		foot = append([]string{styOK.Render(truncate(m.tuned, m.width))}, foot...)
	}

	// The graph gets the room between the header and the keys, in the
	// middle of it.
	room := max(0, m.height-len(head)-len(foot))
	graph := m.graphLines(steps, room)
	if len(graph) > room {
		graph = graph[:room]
	}
	free := room - len(graph)
	body := append([]string{}, head...)
	for range free / 2 {
		body = append(body, "")
	}
	body = append(body, graph...)
	for range free - free/2 {
		body = append(body, "")
	}
	return strings.Join(append(body, foot...), "\n")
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
	case "G":
		m.mode = modeBoard
	case "t":
		m.tuneLane(func(l *lane.Lane) error {
			return lane.SetTier(l, nextTier(m.lanes.Lanes, l.ModelTier))
		})
	case "+", "=":
		m.stepAgents(1)
	case "-":
		m.stepAgents(-1)
	case "M":
		// The same pickers and the same one filter as on the board; they
		// close back into the graph, which then shows only what they chose.
		if len(m.milestones) == 0 {
			m.notify("No milestones on this board yet.\n\nCreate one with 'jaira milestone create <name>' and add tickets to it.", false)
		} else {
			m.openTicks(modeMilestones, "milestone")
		}
	case "u":
		m.openUsers()
	case "/":
		m.filterBack = modePipeline
		m.mode = modeFilter
		m.input = m.filter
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
