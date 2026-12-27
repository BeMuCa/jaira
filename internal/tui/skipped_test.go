package tui

import (
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/refsync"
)

// The board fetches every few minutes: what a fetch passed over is said when
// it changes, not at every fetch.
func TestASkippedMilestoneIsToldOnce(t *testing.T) {
	m := &Model{}
	fetched := refsync.MilestonesFetched{Skipped: []string{"K3F9QZ (why)"}}
	m.announceMilestones(fetched, nil)
	if !strings.Contains(m.flashMsg, "K3F9QZ (why)") {
		t.Errorf("not told: %q", m.flashMsg)
	}
	m.flashMsg = ""
	m.announceMilestones(fetched, nil)
	if m.flashMsg != "" {
		t.Errorf("told again: %q", m.flashMsg)
	}
	m.announceMilestones(refsync.MilestonesFetched{Skipped: []string{"M7P2RT (why)"}}, nil)
	if !strings.Contains(m.flashMsg, "M7P2RT") {
		t.Errorf("a new one is not told: %q", m.flashMsg)
	}
}
