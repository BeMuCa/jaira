//go:build unix

package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A plugin subscribed to moves hears of one from the page, with the lane the
// ticket left, as it does of one from the CLI.
func TestWebMoveTellsASubscribedPlugin(t *testing.T) {
	b := newWriteBoard(t)
	t.Setenv("JAIRA_IN_EVENT", "")
	stop := queueEvents()
	log := filepath.Join(t.TempDir(), "plugin.log")
	installPlugin(t, "rec", `{ echo "== $1 $2"; cat; echo; } >> `+log, "move")
	id := b.create("Plugged")
	b.want(200, "POST", "/"+id+"/move", `{"to":"todo"}`)
	stop() // drains the queue: the event has been delivered
	raw, _ := os.ReadFile(log)
	if got := string(raw); !strings.Contains(got, "== event move") || !strings.Contains(got, `"from_lane":"backlog"`) || !strings.Contains(got, `"status":"todo"`) {
		t.Errorf("plugin log:\n%s", raw)
	}
}
