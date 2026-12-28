package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
)

// agentState is what the ball in front of an agent says. Each state has a
// glyph of its own as well as a colour, so the window reads without colour.
type agentState int

const (
	agentActive  agentState = iota // ● green: working
	agentWaiting                   // ◐ yellow: its ticket waits for a person
	agentDone                      // ○ grey: quiet, or its ticket is finished
)

func (a agentState) ball() string {
	switch a {
	case agentWaiting:
		return styWarn.Render("◐")
	case agentDone:
		return styMeta.Render("○")
	}
	return styOK.Render("●")
}

// agentStateOf reads the state from what the files already say: a session
// quiet for session.StaleAfter is done, as is one whose ticket reached the
// terminal lane or left the board; one whose ticket has an open question or
// sits in a lane where a person acts is waiting; everything else is active.
func (m *Model) agentStateOf(s session.Session) agentState {
	if s.Stale() {
		return agentDone
	}
	if s.TicketID == "" {
		return agentActive
	}
	t := m.ticketByID(s.TicketID)
	if t == nil {
		return agentDone
	}
	if t.Question != "" {
		return agentWaiting
	}
	set := m.lanesOfBoard(lane.BoardOf(t))
	if set == nil {
		return agentActive
	}
	for _, l := range set.Lanes {
		if l.ID != t.Status {
			continue
		}
		switch {
		case l.Terminal:
			return agentDone
		case l.RequiresQuestion || l.RequiresHumanExit:
			return agentWaiting
		}
	}
	return agentActive
}

// lanesOfBoard is the lane set of board, read once per reload: a ticket of
// another board is judged by its own board's lanes, never the open one's. Nil
// when the board cannot be read.
func (m *Model) lanesOfBoard(board string) *lane.Set {
	if set, ok := m.boardLanes[board]; ok {
		return set
	}
	set, err := lane.LoadBoard(m.store.Root, board)
	if err != nil {
		set = nil
	}
	if m.boardLanes == nil {
		m.boardLanes = map[string]*lane.Set{}
	}
	m.boardLanes[board] = set
	return set
}

func (m *Model) ticketByID(id string) *ticket.Ticket {
	for _, t := range m.allTickets {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// agentRow is one line of the window: a worker and how deep it sits under
// the session that started it.
type agentRow struct {
	w     session.Worker
	depth int
}

// agentRows orders the workers as a tree, each under its parent. A worker
// whose parent is not among them — an old session file without the field,
// or a parent that has gone — is a top-level entry, and so is one caught in
// a loop of parents.
func agentRows(ws []session.Worker) []agentRow {
	byID := make(map[string]bool, len(ws))
	for _, w := range ws {
		byID[w.ID] = true
	}
	children := map[string][]session.Worker{}
	var roots []session.Worker
	for _, w := range ws {
		if byID[w.Parent] {
			children[w.Parent] = append(children[w.Parent], w)
		} else {
			roots = append(roots, w)
		}
	}
	var out []agentRow
	placed := map[string]bool{}
	var walk func(w session.Worker, depth int)
	walk = func(w session.Worker, depth int) {
		if placed[w.ID] {
			return
		}
		placed[w.ID] = true
		out = append(out, agentRow{w, depth})
		for _, c := range children[w.ID] {
			walk(c, depth+1)
		}
	}
	for _, r := range roots {
		walk(r, 0)
	}
	// What is left hangs only from itself: a loop of parents.
	for _, w := range ws {
		walk(w, 0)
	}
	return out
}

// renderAgents is the Active Agents window: every session of every working
// tree of this repository, in its hierarchy, with the ticket it is on, its
// session id, the lane and board of that ticket and its model.
func (m *Model) renderAgents() string {
	var b strings.Builder
	b.WriteString(styLaneTitle.Render("Active Agents") + "\n")
	width := max(20, m.width-12)
	b.WriteString(styBar.Render(strings.Repeat("─", min(width, 78))) + "\n")
	b.WriteString(truncate(agentActive.ball()+" active  "+agentWaiting.ball()+" waiting  "+agentDone.ball()+" done", width) + "\n\n")

	rows := agentRows(m.workers)
	if len(rows) == 0 {
		b.WriteString(styMeta.Render("No agent has checkpointed in any working tree of this repository.") + "\n")
	}
	type cells struct{ id, role, handle, lane, board, model string }
	cs := make([]cells, len(rows))
	wID, wRole, wHandle, wLane, wBoard := len("session"), len("role"), len("ticket"), len("lane"), len("board")
	for i, r := range rows {
		c := cells{id: strings.Repeat("  ", r.depth) + r.w.ID, role: r.w.Role, handle: "-", lane: "-", board: "-", model: r.w.Model}
		if r.w.TicketID != "" {
			c.handle = ticket.Handle(r.w.TicketID)
			if t := m.ticketByID(r.w.TicketID); t != nil {
				c.lane = t.Status
				if set := m.lanesOfBoard(lane.BoardOf(t)); set != nil {
					if l, ok := set.Get(t.Status); ok {
						c.lane = l.Name
					}
				}
				c.board = lane.BoardOf(t)
				if c.board == "" {
					c.board = lane.DefaultBoardName
				}
			}
		}
		cs[i] = c
		wID, wRole = max(wID, len(c.id)), max(wRole, len(c.role))
		wHandle, wBoard = max(wHandle, len(c.handle)), max(wBoard, len(c.board))
		wLane = max(wLane, lipgloss.Width(c.lane))
	}
	if len(rows) > 0 {
		head := fmt.Sprintf("  %-*s  %-*s  %-*s  %-*s  %-*s  %s", wID, "session", wRole, "role", wHandle, "ticket", wLane, "lane", wBoard, "board", "model")
		b.WriteString(styMeta.Render(truncate(head, width)) + "\n")
	}
	// The hint line is the last thing a reader may lose: rows past the
	// window's height are counted instead of drawn.
	room := max(1, m.modalContent()-8) // title, rule, legend, blank, header; "more"; blank, hint
	for i, r := range rows {
		if i == room && len(rows) > room {
			b.WriteString(styMeta.Render(fmt.Sprintf("  … %d more", len(rows)-room)) + "\n")
			break
		}
		c := cs[i]
		line := fmt.Sprintf("%s %-*s  %-*s  %s  %s  %-*s  %s", m.agentStateOf(r.w.Session).ball(), wID, c.id, wRole, c.role,
			styHandle.Render(fmt.Sprintf("%-*s", wHandle, c.handle)), c.lane+strings.Repeat(" ", wLane-lipgloss.Width(c.lane)), wBoard, c.board, styAgentic.Render(c.model))
		b.WriteString(truncate(line, width) + "\n")
	}
	for _, l := range wrapHints([]string{"esc close", "A close"}, width) {
		b.WriteString("\n" + styMeta.Render(l))
	}
	return b.String()
}
