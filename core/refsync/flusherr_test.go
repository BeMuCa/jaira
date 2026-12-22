package refsync_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BeMuCa/jaira/core/outbox"
)

// What a flush collected before it failed comes back with the error: the
// refused delete has left the outbox, so this is its only mention.
func TestAFlushThatFailsStillReports(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	setField(t, grace, id, "context", "TEAM")
	sent(t, grace)
	if _, err := ada.store.Delete(id, nil); err != nil {
		t.Fatal(err)
	}
	create(t, ada, "second")
	// The remote takes the second write and leaves ada's outbox unlockable.
	lock := filepath.Join(ada.syncer.Box.Dir, ".lock")
	hook := "#!/bin/sh\nrm -f '" + lock + "'\nmkdir '" + lock + "'\n"
	if err := os.WriteFile(filepath.Join(remote, "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	reports, err := ada.syncer.Flush()
	if err == nil {
		t.Fatal("the lock failure is not returned")
	}
	if len(reports) != 2 || reports[0].Outcome != outbox.Rejected || reports[0].TicketLine() == "" {
		t.Errorf("reports with the error: %+v", reports)
	}
}
