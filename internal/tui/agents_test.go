package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
)

func nowStamp() string { return time.Now().UTC().Format(time.RFC3339) }

// The session list is gone from the board; A opens the Active Agents window
// over it and esc closes it again.
func TestAgentsWindowOpensOnAAndClosesOnEsc(t *testing.T) {
	m := newTestModel(t, 150, 32)
	if err := session.Save(m.store, session.Session{ID: "s-1", Focus: "a focus nobody should see on the board", UpdatedAt: nowStamp()}); err != nil {
		t.Fatal(err)
	}
	reloadOrFail(t, m)
	if out := stripANSI(m.render()); strings.Contains(out, "a focus nobody") || strings.Contains(out, "Active Agents") {
		t.Fatalf("the board shows the session list:\n%s", out)
	}
	press(m, "A")
	if m.mode != modeAgents {
		t.Fatalf("A: mode = %v, want modeAgents", m.mode)
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "Active Agents") || !strings.Contains(out, "s-1") {
		t.Fatalf("A did not draw the window with the session:\n%s", out)
	}
	press(m, "esc")
	if m.mode != modeBoard {
		t.Fatalf("esc: mode = %v, want modeBoard", m.mode)
	}
	if out := stripANSI(m.render()); strings.Contains(out, "Active Agents") {
		t.Fatalf("esc left the window open:\n%s", out)
	}
}

// The lane is the one the ticket is in, by the name its own board gives it.
func TestAgentRowShowsTheLane(t *testing.T) {
	m := newTestModel(t, 150, 32)
	tk := m.tickets[1]
	tk.Status = "in-progress"
	l, ok := m.lanes.Get("in-progress")
	if !ok {
		t.Fatal("no in-progress lane on the test board")
	}
	m.workers = []session.Worker{
		{Session: session.Session{ID: "on-it", TicketID: tk.ID, UpdatedAt: nowStamp()}},
		{Session: session.Session{ID: "no-ticket", UpdatedAt: nowStamp()}},
	}
	out := stripANSI(m.renderAgents())
	if line := agentLine(t, out, "on-it"); !strings.Contains(line, l.Name) {
		t.Errorf("row %q lacks the lane %q", line, l.Name)
	}
	if line := agentLine(t, out, "no-ticket"); strings.Count(line, "-") != 4 { // the id's own, then ticket, lane, board
		t.Errorf("row %q: want a dash for ticket, lane and board", line)
	}
	// A lane its board no longer has is named by its id rather than left out.
	tk.Status = "gone-lane"
	if line := agentLine(t, stripANSI(m.renderAgents()), "on-it"); !strings.Contains(line, "gone-lane") {
		t.Errorf("row %q lacks the id of the missing lane", line)
	}
}

// A row names the ticket handle, the session id, the board of the ticket and
// the model.
func TestAgentRowShowsHandleSessionBoardAndModel(t *testing.T) {
	m := newTestModel(t, 150, 32)
	tk := m.tickets[1]
	m.workers = []session.Worker{{Session: session.Session{ID: "worker-7", TicketID: tk.ID, Model: "sonnet", UpdatedAt: nowStamp()}}}
	line := agentLine(t, stripANSI(m.renderAgents()), "worker-7")
	for _, want := range []string{ticket.Handle(tk.ID), "worker-7", "default", "sonnet"} {
		if !strings.Contains(line, want) {
			t.Errorf("row %q lacks %q", line, want)
		}
	}
}

// Teamlead above its worker above that worker's subagent, each one level in.
// A session file written before the fields existed is a top-level entry, as
// is one whose parent is not there and two that name each other.
func TestAgentsHierarchyFromTheSessionField(t *testing.T) {
	m := newTestModel(t, 150, 40)
	now := nowStamp()
	for _, s := range []session.Session{
		{ID: "lead", Role: "teamlead", UpdatedAt: now},
		{ID: "work", Parent: "lead", Role: "worker", UpdatedAt: now},
		{ID: "sub", Parent: "work", Role: "subagent", UpdatedAt: now},
		{ID: "orphan", Parent: "gone", Role: "worker", UpdatedAt: now},
		{ID: "loop-a", Parent: "loop-b", UpdatedAt: now},
		{ID: "loop-b", Parent: "loop-a", UpdatedAt: now},
	} {
		if err := session.Save(m.store, s); err != nil {
			t.Fatal(err)
		}
	}
	// An old file: no parent, no role.
	if err := os.WriteFile(session.Path(m.store, "old"), []byte(`{"id":"old","focus":"x","updated_at":"`+now+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	reloadOrFail(t, m)
	depth := map[string]int{}
	order := map[string]int{}
	for i, r := range agentRows(m.workers) {
		depth[r.w.ID], order[r.w.ID] = r.depth, i
	}
	for id, want := range map[string]int{"lead": 0, "work": 1, "sub": 2, "old": 0, "orphan": 0, "loop-a": 0, "loop-b": 1} {
		if got, ok := depth[id]; !ok || got != want {
			t.Errorf("%s: depth %d (listed %v), want %d", id, got, ok, want)
		}
	}
	if !(order["lead"] < order["work"] && order["work"] < order["sub"]) {
		t.Errorf("not teamlead > worker > subagent: %v", order)
	}
	out := stripANSI(m.renderAgents())
	if l := agentLine(t, out, "sub"); !strings.Contains(l, "    sub") || !strings.Contains(l, "subagent") {
		t.Errorf("subagent row not indented two levels with its role: %q", l)
	}
}

// The ball says active, waiting or done in colour and in its glyph, so the
// window reads without colour.
func TestAgentBallActiveWaitingDone(t *testing.T) {
	m := newTestModel(t, 150, 32)
	active, waiting, terminal := m.tickets[0], m.tickets[1], m.tickets[2]
	picked := false
	for _, l := range m.lanes.Lanes {
		switch {
		case l.Terminal:
			terminal.Status = l.ID
		case l.RequiresHumanExit:
			waiting.Status = l.ID
		case !l.RequiresQuestion && !picked:
			active.Status, picked = l.ID, true
		}
	}
	now := nowStamp()
	m.workers = []session.Worker{
		{Session: session.Session{ID: "on-it", TicketID: active.ID, UpdatedAt: now}},
		{Session: session.Session{ID: "asks", TicketID: waiting.ID, UpdatedAt: now}},
		{Session: session.Session{ID: "finished", TicketID: terminal.ID, UpdatedAt: now}},
		{Session: session.Session{ID: "quiet", TicketID: active.ID, UpdatedAt: "2001-01-01T00:00:00Z"}},
	}
	out := stripANSI(m.renderAgents())
	for id, glyph := range map[string]string{"on-it": "●", "asks": "◐", "finished": "○", "quiet": "○"} {
		if l := agentLine(t, out, id); !strings.HasPrefix(l, glyph+" ") {
			t.Errorf("%s: row %q does not start with %s", id, l, glyph)
		}
	}
	if !strings.Contains(out, "● active") || !strings.Contains(out, "◐ waiting") || !strings.Contains(out, "○ done") {
		t.Errorf("no legend for the balls:\n%s", out)
	}
	// An open question waits too, whatever the lane.
	active.Question = "which one?"
	if l := agentLine(t, stripANSI(m.renderAgents()), "on-it"); !strings.HasPrefix(l, "◐ ") {
		t.Errorf("a ticket with a question: row %q is not waiting", l)
	}
	if active.Status == waiting.Status || waiting.Status == terminal.Status {
		t.Fatalf("test lanes not distinct: %s %s %s", active.Status, waiting.Status, terminal.Status)
	}
}

// agentLine is the window row that names the session id.
func agentLine(t *testing.T, out, id string) string {
	t.Helper()
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) > 1 && f[1] == id {
			return strings.TrimLeft(l, " ")
		}
	}
	t.Fatalf("no row for %s:\n%s", id, out)
	return ""
}

// A session that names itself as its parent is a top-level entry, listed once.
func TestAgentRowsSelfParentIsTopLevel(t *testing.T) {
	rows := agentRows([]session.Worker{{Session: session.Session{ID: "me", Parent: "me"}}})
	if len(rows) != 1 || rows[0].depth != 0 {
		t.Fatalf("rows = %+v, want one top-level row", rows)
	}
}

// A ticket of another board is judged by that board's lanes: its terminal
// lane makes the agent done, though the open board has no lane of that id.
func TestAgentBallReadsTheTicketsOwnBoard(t *testing.T) {
	m := newTestModel(t, 150, 32)
	lanes := filepath.Join(m.store.Root, ticket.DirName, "boards", "video", "lanes")
	if err := os.MkdirAll(lanes, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"cut.md":     "---\nid: cut\nname: Cut\nprecedence: 10\n---\n",
		"shipped.md": "---\nid: shipped\nname: Shipped\nafter: cut\nprecedence: 20\nterminal: true\n---\n",
	} {
		if err := os.WriteFile(filepath.Join(lanes, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	reloadOrFail(t, m)
	tk := m.allTickets[0]
	tk.Board, tk.Status = "video", "shipped"
	m.workers = []session.Worker{{Session: session.Session{ID: "film", TicketID: tk.ID, UpdatedAt: nowStamp()}}}
	if l := agentLine(t, stripANSI(m.renderAgents()), "film"); !strings.HasPrefix(l, "○ ") || !strings.Contains(l, "video") {
		t.Errorf("an agent on a finished ticket of board video: row %q, want ○ and the board", l)
	}
}
