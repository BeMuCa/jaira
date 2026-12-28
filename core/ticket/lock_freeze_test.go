//go:build unix

package ticket

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

const freezeEnv = "JAIRA_TEST_WAIT_FOR_LOCK"

// The waiter of the test below, in a process of its own.
func TestLockFileFrozenWaiterProcess(t *testing.T) {
	path := os.Getenv(freezeEnv)
	if path == "" {
		t.Skip("only run by TestLockFileFrozenWaiterSparesALivingHolder")
	}
	lockMaxWait = 2 * lockTimeout // so that the freeze need not take a minute
	unlock, err := lockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
}

// Holder and waiter are stopped together, by Ctrl-Z, a paused container or a
// sleeping laptop, and the clock runs on. The time asleep is not time the waiter
// watched the lock: awake again, it leaves the holder time for a renewal. Nor is
// it time the waiter waited: it goes on, however long it slept.
func TestLockFileFrozenWaiterSparesALivingHolder(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "x.lock")
	if err := os.WriteFile(path, []byte("holder"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Looks dead by the time the waiter wakes, and not before.
	renewed := time.Now().Add(-lockStale + lockGrace)
	if err := os.Chtimes(path, renewed, renewed); err != nil {
		t.Fatal(err)
	}
	waiter := exec.Command(os.Args[0], "-test.run=^TestLockFileFrozenWaiterProcess$")
	waiter.Env = append(os.Environ(), freezeEnv+"="+path)
	if err := waiter.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- waiter.Wait() }()
	defer waiter.Process.Kill()

	// Its mark says that it is waiting.
	for start := time.Now(); !exists(path + ".wait"); time.Sleep(5 * time.Millisecond) {
		if time.Since(start) > lockTimeout {
			t.Fatal("the waiter never waited")
		}
	}
	if err := waiter.Process.Signal(syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2*lockTimeout + lockBeat)
	if err := waiter.Process.Signal(syscall.SIGCONT); err != nil {
		t.Fatal(err)
	}
	time.Sleep(lockBeat)
	if raw, err := os.ReadFile(path); err != nil || string(raw) != "holder" {
		t.Errorf("a living holder lost its lock: %q, %v", raw, err)
	}
	os.Remove(path)
	if err := <-done; err != nil {
		t.Errorf("waiter: %v", err)
	}
}
