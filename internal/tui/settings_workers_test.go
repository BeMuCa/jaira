package tui

import (
	"testing"

	"github.com/BeMuCa/jaira/core/settings"
)

func TestSettingsSetsMaxWorkers(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	s := &settingsScreen{open: settingsActionMaxWorkers}
	s.addText("0")
	s.openKey("enter")
	if s.err == "" {
		t.Error("0 workers were accepted")
	}
	s.openKey("backspace")
	s.addText("x3")
	s.openKey("enter")
	if n, why := settings.WorkerLimit(); n != 3 || why != "" || s.open != "" {
		t.Errorf("limit %d %q, open %q; want 3 and closed", n, why, s.open)
	}
}
