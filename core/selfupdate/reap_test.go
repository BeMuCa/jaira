package selfupdate

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// A long-running parent (the board in a terminal) must not collect a zombie for each
// refresh it spawns. A signal still reaches a zombie; only once it is reaped
// does os.Process say it is done.
func TestStartReapedCollectsItsChild(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no zombie processes")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	if err := startReaped(cmd); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if errors.Is(cmd.Process.Signal(syscall.Signal(0)), os.ErrProcessDone) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("child %d was never reaped", cmd.Process.Pid)
		}
	}
}
