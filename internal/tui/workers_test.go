package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
)

// A worker in another working tree counts toward its ticket's lane, as one
// running here would.
func TestPipelineCountsWorkersOfEveryWorkingTree(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	tk := m.tickets[0]
	m.sessions = nil
	m.workers = []session.Worker{{
		Session: session.Session{ID: "other-1", TicketID: tk.ID, UpdatedAt: time.Now().UTC().Format(time.RFC3339)},
		Tree:    "/somewhere/jAIra-3adc5s",
	}}
	agents := map[string]int{}
	for _, s := range m.pipelineSteps() {
		agents[s.id] = s.agents
	}
	if agents[tk.Status] != 1 {
		t.Errorf("lane %q agents = %d, want 1 (the worker of another tree)", tk.Status, agents[tk.Status])
	}
}

// Each live worker with a ticket on this board is named under the graph, by
// its tree's directory name, the ticket handle, its lane and its model.
func TestPipelineListsWorkersUnderTheGraph(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	tk := m.tickets[0]
	laneName := tk.Status
	for _, l := range m.lanes.Lanes {
		if l.ID == tk.Status {
			laneName = l.Name
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	m.workers = []session.Worker{
		{Session: session.Session{ID: "live", TicketID: tk.ID, Model: "opus", UpdatedAt: now}, Tree: "/home/someone/git/.worktrees/jAIra-3adc5s"},
		{Session: session.Session{ID: "gone", TicketID: tk.ID, UpdatedAt: "2001-01-01T00:00:00Z"}, Tree: "/home/someone/git/.worktrees/jAIra-old"},
	}
	out := stripANSI(m.renderPipeline())
	if !strings.Contains(out, "Workers") {
		t.Fatalf("no Workers list:\n%s", out)
	}
	line := ""
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "jAIra-3adc5s") {
			line = l
		}
	}
	for _, want := range []string{ticket.Handle(tk.ID), laneName, "opus"} {
		if !strings.Contains(line, want) {
			t.Errorf("worker line %q lacks %q", line, want)
		}
	}
	if strings.Contains(out, "/home/someone") {
		t.Errorf("a full path is shown:\n%s", out)
	}
	if strings.Contains(out, "jAIra-old") {
		t.Errorf("a stale worker is listed:\n%s", out)
	}
}

// Without a live worker holding a ticket there is no Workers list at all.
func TestPipelineHasNoWorkersListWithoutWorkers(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	m.workers = nil
	if out := stripANSI(m.renderPipeline()); strings.Contains(out, "Workers") {
		t.Errorf("Workers list shown with no workers:\n%s", out)
	}
}

// A worker line is cut to the terminal width like every other line.
func TestPipelineWorkerLineFitsTheWidth(t *testing.T) {
	m := pipelineModel(t, 60, 34)
	tk := m.tickets[0]
	m.workers = []session.Worker{{
		Session: session.Session{ID: "live", TicketID: tk.ID, Model: "a-very-long-model-name-that-goes-on", UpdatedAt: time.Now().UTC().Format(time.RFC3339)},
		Tree:    "/home/someone/git/.worktrees/jAIra-3adc5s-with-a-very-long-directory-name",
	}}
	for _, l := range strings.Split(stripANSI(m.renderPipeline()), "\n") {
		if strings.Contains(l, "jAIra-3adc5s") && len([]rune(l)) > 60 {
			t.Errorf("worker line is %d columns wide, terminal is 60: %q", len([]rune(l)), l)
		}
	}
}
