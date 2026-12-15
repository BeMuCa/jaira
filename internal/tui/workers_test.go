package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/session"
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

// Without a live worker holding a ticket there is no Workers list at all.
func TestPipelineHasNoWorkersListWithoutWorkers(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	m.workers = nil
	if out := stripANSI(m.renderPipeline()); strings.Contains(out, "Workers") {
		t.Errorf("Workers list shown with no workers:\n%s", out)
	}
}
