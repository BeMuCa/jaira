package refsync_test

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// wiredTrees is twoTrees with the refs behind the board, as every command sets it.
func wiredTrees(t *testing.T) (main, wt side, id, remote string) {
	t.Helper()
	main, wt, id, remote = twoTrees(t)
	main.store.Source, wt.store.Source = main.syncer, wt.syncer
	return main, wt, id, remote
}

// refOnly is a ticket that is on the remote and has a file in neither tree.
func refOnly(t *testing.T) (main, wt side, id, remote string) {
	t.Helper()
	main, wt, id, remote = wiredTrees(t)
	for _, s := range []side{main, wt} {
		f, err := s.store.LoadFile(id)
		if errors.Is(err, ticket.ErrNotFound) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(f.Path); err != nil {
			t.Fatal(err)
		}
	}
	return main, wt, id, remote
}

func noFile(t *testing.T, s side) {
	t.Helper()
	if ps, err := s.store.Paths(); err != nil || len(ps) != 0 {
		t.Errorf("a ticket file was made: %v, %v", ps, err)
	}
}

func TestAWriteWithoutAFileGoesOntoTheRefAlone(t *testing.T) {
	main, wt, id, remote := refOnly(t)
	online := goOffline(t, wt, remote)
	setGoal(t, wt, id, "without a file")
	if got := onBoard(t, main, id); got.Goal != "without a file" {
		t.Errorf("the other tree shows goal %q", got.Goal)
	}
	online()
	flushSent(t, wt)
	if !strings.Contains(onRemote(t, remote, id), "without a file") {
		t.Error("the write did not reach the remote")
	}
	noFile(t, main)
	noFile(t, wt)
}

// Writers in both trees, none with a file: each reads what the one before wrote.
func TestWritersWithoutAFileLoseNothing(t *testing.T) {
	main, wt, id, remote := refOnly(t)
	const each = 4
	var wg sync.WaitGroup
	for _, s := range []side{main, wt} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range each {
				if _, err := s.store.Mutate(id, func(tk *ticket.Ticket) error {
					return tk.Doc().SetScalar(ticket.FieldGoal, tk.Goal+"x")
				}); err != nil {
					t.Error(err)
				}
				if _, err := s.syncer.Flush(); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	wg.Wait()
	if _, _, err := main.syncer.FlushAll(); err != nil {
		t.Fatal(err)
	}
	if now := onRemote(t, remote, id); !strings.Contains(now, strings.Repeat("x", 2*each)) {
		t.Errorf("a write is gone:\n%s", now)
	}
}

// The ref moved between reading and writing it, as a fetch moves it without the
// ticket's lock: the change is made again, on that state.
func TestAWriteWithoutAFileIsMadeAgainWhenTheRefMoved(t *testing.T) {
	main, wt, id, remote := refOnly(t)
	runs := 0
	if _, err := wt.store.Mutate(id, func(tk *ticket.Ticket) error {
		if runs++; runs == 1 {
			o := tk.Clone()
			if err := o.Doc().SetScalar(ticket.FieldContext, "ada's context"); err != nil {
				t.Fatal(err)
			}
			if err := main.syncer.RecordRef(id, o.Doc().Bytes()); err != nil {
				t.Fatal(err)
			}
		}
		return tk.Doc().SetScalar(ticket.FieldGoal, "on top")
	}); err != nil {
		t.Fatal(err)
	}
	if runs != 2 {
		t.Errorf("the change ran %d times, want 2", runs)
	}
	flushSent(t, wt)
	hasAdas(t, remote, id)
	if !strings.Contains(onRemote(t, remote, id), "on top") {
		t.Error("the write is not on the remote")
	}
}

// A file older than the ref: with bytes the ref once had it is a copy and stays,
// with a line of somebody's own it is kept, told and brought up.
func TestAWriteLeavesACopyAloneAndKeepsWhatOnlyTheFileHas(t *testing.T) {
	for name, byHand := range map[string]string{"an earlier state": "", "changed by hand": "only here\n"} {
		t.Run(name, func(t *testing.T) {
			_, wt, id, remote := wiredTrees(t)
			setGoal(t, wt, id, "before")
			flushSent(t, wt)
			f, err := wt.store.LoadFile(id)
			if err != nil {
				t.Fatal(err)
			}
			old, _, err := wt.syncer.Repo.ReadNewest(id)
			if err != nil {
				t.Fatal(err)
			}
			setGoal(t, wt, id, "newer")
			flushSent(t, wt)
			if byHand != "" {
				old = append(olderFile(old), byHand...)
			}
			if err := os.WriteFile(f.Path, old, 0o644); err != nil {
				t.Fatal(err)
			}
			if got, err := wt.store.Load(id); err != nil || got.Goal != "newer" {
				t.Fatalf("the old file hides the ref: %+v, %v", got, err)
			}
			told := ""
			wt.syncer.Kept = func(_, path string) { told = path }
			if _, err := wt.store.Mutate(id, func(tk *ticket.Ticket) error {
				return tk.Doc().SetScalar(ticket.FieldContext, "added")
			}); err != nil {
				t.Fatal(err)
			}
			flushSent(t, wt)
			now := onRemote(t, remote, id)
			if !strings.Contains(now, "newer") || !strings.Contains(now, "added") || strings.Contains(now, "only here") {
				t.Errorf("the write was not made on the ref's state:\n%s", now)
			}
			want := string(old)
			if byHand != "" {
				want = now
			}
			if have, err := os.ReadFile(f.Path); err != nil || string(have) != want {
				t.Errorf("the file: %v\n%s\nwant:\n%s", err, have, want)
			}
			if (told != "") != (byHand != "") {
				t.Errorf("told %q", told)
			}
			if byHand != "" && !kept(t, wt.syncer.Box, id, "only here") {
				t.Error("the line only the file had is gone")
			}
		})
	}
}

// olderFile is a ticket file with an old stamp, a state the ref never carried.
func olderFile(b []byte) []byte {
	lines := strings.Split(string(b), "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "updated-at:") {
			lines[i] = "updated-at: 2020-01-01T00:00:00Z"
		}
	}
	return []byte(strings.Join(lines, "\n"))
}

// Filing takes the ref's state, with no file here and over an old one.
func TestFilingATicketTakesTheRefsState(t *testing.T) {
	for name, file := range map[string]bool{"no file": false, "an old file": true} {
		t.Run(name, func(t *testing.T) {
			_, wt, id, remote := wiredTrees(t)
			setGoal(t, wt, id, "final")
			flushSent(t, wt)
			f, err := wt.store.LoadFile(id)
			if err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(f.Path)
			if err != nil {
				t.Fatal(err)
			}
			if file {
				err = os.WriteFile(f.Path, []byte(strings.Replace(string(olderFile(b)), "final", "old", 1)), 0o644)
			} else {
				err = os.Remove(f.Path)
			}
			if err != nil {
				t.Fatal(err)
			}
			dst, err := wt.store.Archive(id)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(dst); err != nil || !strings.Contains(string(got), "final") {
				t.Errorf("filed: %v\n%s", err, got)
			}
			noFile(t, wt)
			if _, err := wt.syncer.Flush(); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(onRemote(t, remote, id), "final") {
				t.Error("the ref lost its state")
			}
		})
	}
}

// Filing and a write at the same moment: the write is in the filed copy, or it
// is refused, never told as done and gone.
func TestAWriteBesideAFilingIsNeverLost(t *testing.T) {
	file := map[string]func(s *ticket.Store, id string) (string, error){
		"archive": (*ticket.Store).Archive,
		"logbook": func(s *ticket.Store, id string) (string, error) { return s.Logbook(id, "x-20261228") },
	}
	for name, away := range file {
		for _, withFile := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, file %v", name, withFile), func(t *testing.T) {
				for range 5 {
					trees := refOnly
					if withFile {
						trees = wiredTrees
					}
					main, wt, id, remote := trees(t)
					var wrote, filed error
					var dst string
					var wg sync.WaitGroup
					wg.Add(2)
					go func() {
						defer wg.Done()
						_, wrote = main.store.Mutate(id, func(tk *ticket.Ticket) error {
							return tk.Doc().SetScalar(ticket.FieldGoal, "beside")
						})
					}()
					go func() { defer wg.Done(); dst, filed = away(wt.store, id) }()
					wg.Wait()
					if filed != nil {
						t.Fatal(filed)
					}
					if _, _, err := wt.syncer.FlushAll(); err != nil {
						t.Fatal(err)
					}
					b, err := os.ReadFile(dst)
					if err != nil {
						t.Fatal(err)
					}
					// Written after the filing, from the other tree, it is on the ref.
					if wrote == nil && !strings.Contains(string(b), "beside") && !strings.Contains(onRemote(t, remote, id), "beside") {
						t.Fatal("the write is gone")
					}
				}
			})
		}
	}
}

// The other tree wrote on top of a write waiting here and sent both. The entry
// here still waits, so the board shows the file; what is filed, deleted or judged
// is the ref's state all the same.
func TestAFileWithASentWriteIsNotFiledOverTheRef(t *testing.T) {
	for name, away := range map[string]func(s *ticket.Store, id string) (string, error){
		"archive": (*ticket.Store).Archive,
		"logbook": func(s *ticket.Store, id string) (string, error) { return s.Logbook(id, "x-20261228") },
	} {
		t.Run(name, func(t *testing.T) {
			main, wt, id, remote := wiredTrees(t)
			online := goOffline(t, wt, remote)
			setGoal(t, wt, id, "waits here")
			online()
			if _, err := main.store.Mutate(id, func(tk *ticket.Ticket) error {
				return tk.Doc().SetScalar(ticket.FieldContext, "on top")
			}); err != nil {
				t.Fatal(err)
			}
			flushSent(t, main)
			if got, err := wt.store.Writable(id); err != nil || got.Context != "on top" {
				t.Fatalf("a move would be judged by the old file: %+v, %v", got, err)
			}
			dst, err := away(wt.store, id)
			if err != nil {
				t.Fatal(err)
			}
			if b, err := os.ReadFile(dst); err != nil || !strings.Contains(string(b), "on top") {
				t.Errorf("the old file was filed: %v\n%s", err, b)
			}
			if _, err := wt.syncer.Flush(); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(onRemote(t, remote, id), "on top") {
				t.Error("the other tree's write is gone from the remote")
			}
		})
	}
}
