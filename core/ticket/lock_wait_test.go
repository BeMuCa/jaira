package ticket

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// oldLockFile takes the lock the way jaira up to 0.7.3 does: the same lock file,
// no mark, pauses up to 128ms. It tries until stop is set.
func oldLockFile(path string, stop *atomic.Bool) (unlock func(), ok bool) {
	for backoff := 2 * time.Millisecond; !stop.Load(); {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			f.Close()
			return func() { os.Remove(path) }, true
		}
		time.Sleep(backoff)
		if backoff < 100*time.Millisecond {
			backoff *= 2
		}
	}
	return nil, false
}

// Holders that take the lock again the moment they release it do not keep a
// waiter out. Before 5NG4KM four of them did, until it timed out.
func TestLockFileWaiterIsNotStarved(t *testing.T) {
	for name, rivals := range map[string]int{"one rival": 1, "few": 4, "many": 20} {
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
							t.Errorf("rival: %v", err)
							return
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

// A long line of holders is not a stuck one: whoever is last waits longer than
// lockTimeout and still gets the lock, as long as it keeps changing hands.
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
		for start := time.Now(); time.Since(start) < lockTimeout+time.Second; {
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

// One holder that does not let go is still reported after lockTimeout, and the
// waiter leaves no mark behind.
func TestLockFileGivesUpOnAStuckHolder(t *testing.T) {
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
// the lock, whatever time it carries; it is gone afterwards.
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
			start := time.Now()
			unlock, err := lockFile(path)
			if err != nil {
				t.Fatal(err)
			}
			unlock()
			if d := time.Since(start); d > time.Second {
				t.Errorf("a dead waiter held the lock up for %v", d)
			}
			if age <= 0 && exists(mark) {
				t.Error("the dead waiter's mark is still fresh and still there")
			}
		})
	}
}

// An older jaira on the same machine knows no mark. Both take the same lock
// file, so there is never more than one holder, and both get their turn.
func TestLockFileAndAnOlderJairaExcludeEachOther(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	var holders, oldTurns, newTurns atomic.Int64
	var stop atomic.Bool
	inside := func() {
		if holders.Add(1) != 1 {
			t.Error("two holders at once")
		}
		time.Sleep(2 * time.Millisecond)
		holders.Add(-1)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for !stop.Load() {
				if unlock, ok := oldLockFile(path, &stop); ok {
					inside()
					oldTurns.Add(1)
					unlock()
					time.Sleep(time.Millisecond)
				}
			}
		})
		wg.Go(func() {
			for !stop.Load() {
				unlock, err := lockFile(path)
				if err != nil {
					t.Error(err)
					return
				}
				inside()
				newTurns.Add(1)
				unlock()
			}
		})
	}
	time.Sleep(2 * time.Second)
	stop.Store(true)
	wg.Wait()
	if oldTurns.Load() == 0 || newTurns.Load() == 0 {
		t.Errorf("turns: old %d, new %d, want both above 0", oldTurns.Load(), newTurns.Load())
	}
}
