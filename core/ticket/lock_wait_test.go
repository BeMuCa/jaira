package ticket

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// oldLockFile takes the lock the way jaira up to 0.7.3 does: the same lock file,
// no mark, pauses up to 128ms. It has no deadline.
func oldLockFile(path string) (unlock func(), err error) {
	for backoff := 2 * time.Millisecond; ; {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			f.Close()
			return func() { os.Remove(path) }, nil
		}
		if !os.IsExist(err) && !(runtime.GOOS == "windows" && os.IsPermission(err)) {
			return nil, err
		}
		time.Sleep(backoff)
		if backoff < 100*time.Millisecond {
			backoff *= 2
		}
	}
}

// Holders that take the lock again the moment they release it do not keep a
// waiter out. Before 5NG4KM four of them did, until it timed out. Only the
// waiter is judged: on a slow machine a rival may run into lockMaxWait.
func TestLockFileWaiterIsNotStarved(t *testing.T) {
	for name, rivals := range map[string]int{"one rival": 1, "few": 4} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "x.lock")
			var stop atomic.Bool
			var wg sync.WaitGroup
			for range rivals {
				wg.Go(func() {
					for !stop.Load() {
						unlock, err := lockFile(path)
						if err != nil {
							continue
						}
						time.Sleep(10 * time.Millisecond)
						unlock()
					}
				})
			}
			time.Sleep(50 * time.Millisecond)
			for range 3 {
				unlock, err := lockFile(path)
				if err != nil {
					t.Errorf("waiter: %v", err)
					break
				}
				unlock()
			}
			stop.Store(true)
			wg.Wait()
		})
	}
}

// A long line of holders is not a stuck one: whoever is last waits far longer
// than lockTimeout, forty writers on a busy Windows need over 10s (TJS93Y), and still gets the lock, as long as it keeps changing hands.
func TestLockFileWaitsOnWhileTheLockChangesHands(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "x.lock")
	hold := func() {
		if err := os.WriteFile(path, []byte("1\n"), 0o644); err != nil {
			t.Error(err)
		}
	}
	hold()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for start := time.Now(); time.Since(start) < 2*lockTimeout+time.Second; {
			time.Sleep(200 * time.Millisecond)
			hold() // the next holder, with no gap for the waiter
		}
		os.Remove(path)
	}()
	start := time.Now()
	unlock, err := lockFile(path)
	<-done
	if err != nil {
		t.Fatalf("gave up after %v although the lock changed hands: %v", time.Since(start), err)
	}
	unlock()
}

// A lock whose holder died is still reported after lockTimeout, and the
// waiter leaves no mark behind.
func TestLockFileGivesUpOnADeadHolder(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "x.lock")
	if err := os.WriteFile(path, []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err := lockFile(path)
	if err != errLockTimeout {
		t.Fatalf("got %v, want errLockTimeout", err)
	}
	if d := time.Since(start); d < lockTimeout || d > 2*lockTimeout {
		t.Errorf("gave up after %v, want about %v", d, lockTimeout)
	}
	if exists(path + ".wait") {
		t.Error("the waiter left its mark behind")
	}
}

// The mark of a waiter that died costs whoever comes next one lockYield, not
// the lock, and nothing once it is older than lockMark, whatever time it carries.
func TestLockFileDeadWaiterHoldsNobodyUp(t *testing.T) {
	for name, age := range map[string]time.Duration{"just died": 0, "long dead": time.Hour, "clock set back": -time.Hour} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "x.lock")
			mark := path + ".wait"
			if err := os.WriteFile(mark, []byte("\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			at := time.Now().Add(-age)
			if err := os.Chtimes(mark, at, at); err != nil {
				t.Fatal(err)
			}
			if fresh := markFresh(mark); fresh != (age == 0) {
				t.Errorf("mark counts: %v", fresh)
			}
			start := time.Now()
			unlock, err := lockFile(path)
			if err != nil {
				t.Fatal(err)
			}
			unlock()
			if d := time.Since(start); d > lockTimeout {
				t.Errorf("a dead waiter held the lock up for %v", d)
			}
		})
	}
}

// An older jaira on the same machine knows no mark. Both take the same lock
// file, so there is never more than one holder, and a line of both drains. How
// the turns are shared is not promised: an old waiter can be starved, by old
// holders as well.
func TestLockFileAndAnOlderJairaExcludeEachOther(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	var holders atomic.Int64
	turns := func(lock func() (func(), error)) {
		for range 10 {
			unlock, err := lock()
			if err != nil {
				t.Error(err)
				return
			}
			if holders.Add(1) != 1 {
				t.Error("two holders at once")
			}
			time.Sleep(2 * time.Millisecond)
			holders.Add(-1)
			unlock()
		}
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { turns(func() (func(), error) { return oldLockFile(path) }) })
		wg.Go(func() { turns(func() (func(), error) { return lockFile(path) }) })
	}
	wg.Wait()
}

// A holder that works or waits for long, Mutate waits for two more locks inside
// the ticket's, renews its lock, so that nobody takes it for a dead one's.
func TestLockFileStaysFreshWhileHeld(t *testing.T) {
	t.Parallel()
	if lockTimeout < 3*lockBeat || lockHold < 2*lockMaxWait {
		t.Errorf("beat %v, timeout %v, hold %v, longest wait %v", lockBeat, lockTimeout, lockHold, lockMaxWait)
	}
	path := filepath.Join(t.TempDir(), "x.lock")
	unlock, err := lockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	for start := time.Now(); time.Since(start) < lockTimeout; time.Sleep(50 * time.Millisecond) {
		if fi, err := os.Stat(path); err == nil && time.Since(fi.ModTime()) < lockStale {
			break
		}
	}
	if breakStale(path) {
		t.Error("the lock of a living holder was broken")
	}
	unlock()
	if exists(path) {
		t.Error("lock left behind")
	}
	// A second call does not take the next holder's lock away.
	next, err := lockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer next()
	unlock()
	if !exists(path) {
		t.Error("the second unlock removed somebody else's lock")
	}
}

// A holder that is alive and slow is waited for beyond lockTimeout.
func TestLockFileWaitsForASlowHolder(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "x.lock")
	unlock, err := lockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(lockTimeout+2*time.Second, unlock)
	next, err := lockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	next()
}

// A lock file that cannot be removed at once is removed as soon as it can be.
// On Windows an open handle is the cause: TestUnlockWaitsForAnOpenHandle.
func TestUnlockTriesAgain(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a directory that refuses the removal")
	}
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "x.lock")
	unlock, err := lockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(300*time.Millisecond, func() { os.Chmod(dir, 0o755) })
	unlock()
	if exists(path) {
		os.Chmod(dir, 0o755)
		t.Error("lock left behind")
	}
}

// A mark somebody prepared as a symlink is replaced, never written through.
func TestLockFileDoesNotWriteThroughASymlinkedMark(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.lock")
	target := filepath.Join(dir, "precious")
	old := time.Now().Add(-time.Hour)
	if err := os.WriteFile(target, []byte("precious"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(target, old, old); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path+".wait"); err != nil {
		t.Skip("no symlinks here:", err)
	}
	if err := os.WriteFile(path, []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(300*time.Millisecond, func() { os.Remove(path) })
	unlock, err := lockFile(path)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
	if raw, err := os.ReadFile(target); err != nil || string(raw) != "precious" {
		t.Errorf("the target of the symlink reads %q, %v", raw, err)
	}
}
