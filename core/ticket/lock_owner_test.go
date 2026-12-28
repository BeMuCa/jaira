package ticket

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A holder frozen for longer than lockStale has lost its lock. Once it runs
// again it neither renews nor removes the next holder's, jaira's own or one an
// older jaira wrote, which names only a process.
func TestLockFileLeavesTheNextHoldersLockAlone(t *testing.T) {
	for name, content := range map[string]string{
		"another process": "1\n00000000000000aa\n",
		"an older jaira":  "1\n",
		"not written yet": "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "x.lock")
			unlock, err := lockFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
			at := time.Now().Add(-10 * time.Second).Truncate(time.Second)
			if err := os.Chtimes(path, at, at); err != nil {
				t.Fatal(err)
			}
			time.Sleep(2*lockBeat + lockBeat/2)
			if fi, err := os.Stat(path); err != nil || !fi.ModTime().Equal(at) {
				t.Errorf("somebody else's lock was renewed: %v, %v", fi, err)
			}
			unlock()
			if !exists(path) {
				t.Error("somebody else's lock was removed")
			}
		})
	}
}

// Two holds of one process are told apart as well.
func TestLockFileTokensDiffer(t *testing.T) {
	dir := t.TempDir()
	a, errA := createLock(filepath.Join(dir, "a"))
	b, errB := createLock(filepath.Join(dir, "b"))
	if errA != nil || errB != nil || a == b {
		t.Errorf("%q, %q, %v, %v", a, b, errA, errB)
	}
}

// A dead holder's lock is taken over whichever way the clock went since.
func TestLockFileTakesOverADeadLock(t *testing.T) {
	for name, age := range map[string]time.Duration{"old": time.Hour, "clock set back": -time.Hour} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "x.lock")
			staleFile(t, path)
			at := time.Now().Add(-age)
			if err := os.Chtimes(path, at, at); err != nil {
				t.Fatal(err)
			}
			unlock, err := lockFile(path)
			if err != nil {
				t.Fatal(err)
			}
			unlock()
			if exists(path) || exists(path+".break") {
				t.Error("lock or guard left behind")
			}
		})
	}
}

// After sleep or a clock change a living holder's lock looks dead until its next
// renewal. A waiter gives it the time for that one.
func TestLockFileSparesALivingHolderAfterAClockJump(t *testing.T) {
	for name, age := range map[string]time.Duration{"slept": time.Hour, "clock set back": -time.Hour} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "x.lock")
			unlock, err := lockFile(path)
			if err != nil {
				t.Fatal(err)
			}
			at := time.Now().Add(-age)
			if err := os.Chtimes(path, at, at); err != nil {
				t.Fatal(err)
			}
			const held = 2 * time.Second
			start := time.Now()
			time.AfterFunc(held, unlock)
			next, err := lockFile(path)
			if err != nil {
				t.Fatal(err)
			}
			next()
			if d := time.Since(start); d < held {
				t.Errorf("a living holder lost its lock after %v", d)
			}
		})
	}
}

// Restore waits for whoever is writing the ticket, under the id the file
// declares even where its name says otherwise.
func TestRestoreTakesTheTicketLock(t *testing.T) {
	for name, file := range map[string]string{"usual name": "", "named by hand": "my-ticket.md"} {
		t.Run(name, func(t *testing.T) {
			s, id := syncTestStore(t)
			filed, err := s.Archive(id)
			if err != nil {
				t.Fatal(err)
			}
			if file != "" {
				byHand := filepath.Join(filepath.Dir(filed), file)
				if err := os.Rename(filed, byHand); err != nil {
					t.Fatal(err)
				}
				filed = byHand
			}
			unlock, err := s.LockTicket(id)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				_, err := s.Restore(filepath.Base(filed))
				done <- err
			}()
			select {
			case err := <-done:
				t.Errorf("restored while somebody held the ticket: %v", err)
				unlock()
				return
			case <-time.After(300 * time.Millisecond):
			}
			if !exists(filed) {
				t.Error("moved while somebody held the ticket")
			}
			unlock()
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			// Nothing is left locked.
			if unlock, err = s.LockTicket(id); err != nil {
				t.Fatal(err)
			}
			unlock()
		})
	}
}

// A write locks the ticket under the id its file declares, whatever the file is
// called: that is the name every other tree locks.
func TestMutateLocksTheDeclaredID(t *testing.T) {
	s, id := syncTestStore(t)
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tk.Path, filepath.Join(s.TicketsDir(), "my-ticket.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Mutate(id, func(*Ticket) error {
		if !exists(filepath.Join(s.locksDir(), id+".lock")) {
			t.Error("not locked under its id")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// An id that is no ULID never becomes part of a lock's path.
func TestLockIDFallsBackToTheFileName(t *testing.T) {
	s := &Store{}
	for name, content := range map[string]string{
		"path":   "---\nid: ../../x\n---\n",
		"no id":  "---\ntitle: t\n---\n",
		"broken": "no ticket",
	} {
		path := filepath.Join(t.TempDir(), "my-ticket.md")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := s.lockID(path); got != "my" {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// Both kinds of timeout can be told from other errors, and name what was locked.
func TestLockTimeoutIsRecognisable(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "x.lock")
	if err := os.WriteFile(path, []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LockFile(path); !errors.Is(err, ErrLockTimeout) || !strings.Contains(err.Error(), path) {
		t.Errorf("got %v", err)
	}
}
