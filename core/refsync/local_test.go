package refsync_test

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/snapshot"
	"github.com/BeMuCa/jaira/core/ticket"
)

// goOffline points the clone at a remote that does not answer, and returns the
// way back.
func goOffline(t *testing.T, s side, remote string) (online func()) {
	t.Helper()
	run(t, s.dir, "git", "remote", "set-url", "origin", "http://127.0.0.1:1/none")
	return func() { run(t, s.dir, "git", "remote", "set-url", "origin", remote) }
}

// olderFetch is the fetch every jaira up to 0.7.2 makes, by hand, from the
// background of a list, and before a snapshot.
func olderFetch(t *testing.T, s side) {
	t.Helper()
	run(t, s.dir, "git", "fetch", "--quiet", "--prune", "origin", "+refs/jaira/*:refs/jaira/*")
}

func onBoard(t *testing.T, s side, id string) *ticket.Ticket {
	t.Helper()
	s.store.Source = s.syncer // as every command sets it
	all, err := s.store.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, tk := range all {
		if tk.ID == id {
			return tk
		}
	}
	return nil
}

func local(t *testing.T, s side, id string) gitref.Local {
	t.Helper()
	l, err := s.syncer.Repo.Local(id)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// A move in a worktree shows on the main checkout's board at once, with no
// network, whether that checkout has the ticket's file or not.
func TestAMoveMadeOfflineShowsInEveryTreeAtOnce(t *testing.T) {
	for _, file := range []bool{true, false} {
		main, wt, id, remote := twoTrees(t)
		if !file {
			f, err := main.store.Load(id)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(f.Path); err != nil {
				t.Fatal(err)
			}
		}
		online := goOffline(t, wt, remote)
		setLane(t, wt, id, "in-progress")
		tk := onBoard(t, main, id)
		if tk == nil {
			t.Fatalf("file %v: the ticket is off the main board", file)
		}
		if ahead := main.syncer.Ahead([]*ticket.Ticket{tk})[id]; ahead != nil {
			tk = ahead
		}
		if tk.Status != "in-progress" {
			t.Errorf("file %v: the main board shows it in %s", file, tk.Status)
		}
		if got := main.syncer.Unsent(); len(got) != 1 || got[0] != id {
			t.Errorf("file %v: not marked as unsent: %v", file, got)
		}

		created := create(t, wt, "made offline")
		if onBoard(t, main, created) == nil {
			t.Errorf("file %v: a ticket created offline does not show", file)
		}
		if _, err := wt.store.Delete(id); err != nil {
			t.Fatal(err)
		}
		if !file && onBoard(t, main, id) != nil {
			t.Error("a ticket deleted offline still shows")
		}
		online()
		flushSent(t, wt)
		if got := main.syncer.Unsent(); len(got) != 0 {
			t.Errorf("file %v: still unsent: %v", file, got)
		}
		if refs := run(t, remote, "git", "for-each-ref", gitref.Prefix); strings.Contains(refs, id) || !strings.Contains(refs, created) {
			t.Errorf("file %v: want the one deleted and the other there:\n%s", file, refs)
		}
	}
}

func TestAnOlderFetchLosesNothingUnsent(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	setGoal(t, wt, id, "unsent")
	created := create(t, wt, "never sent")
	olderFetch(t, main)
	run(t, main.dir, "git", "gc", "--quiet", "--prune=now")
	if tk := onBoard(t, main, created); tk == nil {
		t.Error("the new ticket is gone")
	}
	if b, _, err := main.syncer.Repo.ReadNewest(id); err != nil || !strings.Contains(string(b), "unsent") {
		t.Errorf("the change is gone: %v\n%s", err, b)
	}
	flushSent(t, wt)
	if !strings.Contains(onRemote(t, remote, id), "unsent") || onRemote(t, remote, created) == "" {
		t.Error("not everything reached the remote")
	}
}

// Another machine changed another field. Both changes are on the remote
// afterwards and in the file here, also when an older jaira has put the ticket's
// ref on the other machine's state already: leased on that, the push would go
// over it.
func TestChangesToDifferentFieldsAreBroughtTogether(t *testing.T) {
	for _, fetched := range []bool{false, true} {
		_, wt, id, remote := twoTrees(t)
		setGoal(t, wt, id, "first")
		setGoal(t, wt, id, "bob's")
		elsewhereSets(t, remote, id, map[string]string{ticket.FieldContext: "ada's context"})
		if fetched {
			olderFetch(t, wt)
		}
		flushSent(t, wt)
		f, err := wt.store.Load(id)
		if err != nil {
			t.Fatal(err)
		}
		for where, b := range map[string]string{"remote": onRemote(t, remote, id), "file": string(f.Doc().Bytes())} {
			if !strings.Contains(b, "ada's context") || !strings.Contains(b, "bob's") {
				t.Errorf("fetched %v: a change is missing on the %s:\n%s", fetched, where, b)
			}
		}
		if l := local(t, wt, id); l.Tip != "" || l.Base != "" {
			t.Errorf("fetched %v: the local ref outlived the send: %+v", fetched, l)
		}
		setGoal(t, wt, id, "goes on")
		flushSent(t, wt)
	}
}

// Whoever writes while the other does is refused at most, never overwritten:
// every note a write was accepted for is there in the end. Two trees, two
// processes in each, and a send in the middle of it.
func TestWritersInTwoTreesLoseNothing(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	const each = 6
	var wg sync.WaitGroup
	fail := make(chan error, 8)
	for i, dir := range []string{main.dir, main.dir, wt.dir, wt.dir} {
		s := at(t, dir)
		s.syncer.IsMine = func(string) bool { return true }
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range each {
				for {
					_, err := s.store.Mutate(id, func(tk *ticket.Ticket) error {
						return ticket.AppendNote(tk.Doc(), fmt.Sprintf("note %d-%d.", i, n), time.Now(), "bob")
					})
					if errors.Is(err, ticket.ErrStale) {
						_, err = s.syncer.Pull(id, false)
						if err == nil {
							continue
						}
					}
					if err != nil {
						fail <- err
						return
					}
					break
				}
				if n == each/2 && i%2 == 0 {
					if _, err := s.syncer.Flush(); err != nil {
						fail <- err
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	close(fail)
	for err := range fail {
		t.Error(err)
	}
	for _, s := range []side{main, wt} {
		if _, _, err := s.syncer.FlushAll(); err != nil {
			t.Fatal(err)
		}
	}
	now := onRemote(t, remote, id)
	for i := range 4 {
		for n := range each {
			if note := fmt.Sprintf("note %d-%d.", i, n); !strings.Contains(now, note) {
				t.Errorf("%s is gone", note)
			}
		}
	}
	if lost := main.syncer.LostRaces(); len(lost) != 0 {
		t.Errorf("reported as lost: %+v", lost)
	}
}

// The process died after the push, before it put its refs in order. The next one
// finds the state on the remote and sends nothing again.
func TestASendKilledAfterThePushIsNotRepeated(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	setGoal(t, wt, id, "arrived")
	tip := local(t, wt, id).Tip
	run(t, wt.dir, "git", "push", "--quiet", "origin", tip+":"+gitref.RefName(id))
	flushSent(t, wt)
	if now := strings.TrimSpace(run(t, remote, "git", "rev-parse", gitref.RefName(id))); now != tip {
		t.Errorf("sent again: %s, want %s", now, tip)
	}
	if l := local(t, wt, id); l.Tip != "" {
		t.Errorf("the local ref is still there: %+v", l)
	}
}

// A release goes straight to the remote. What waits for the ticket goes first,
// and nothing is left waiting after it.
func TestAReleaseTakesTheUnsentWriteAlong(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	setGoal(t, wt, id, "unsent")
	if _, err := wt.syncer.Release(id, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(onRemote(t, remote, id), "unsent") {
		t.Error("the write is not on the remote")
	}
	if _, ok := wt.syncer.Pending(id); ok || wt.syncer.Waiting() {
		t.Error("something still waits")
	}
}

// An older jaira took the entry off its queue and knows nothing of the ref.
func TestALocalRefWithoutAnOutboxEntryIsSent(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	setGoal(t, wt, id, "orphan")
	if err := wt.syncer.Box.Drop(id); err != nil {
		t.Fatal(err)
	}
	flushSent(t, main)
	if !strings.Contains(onRemote(t, remote, id), "orphan") {
		t.Error("it did not go out")
	}
}

func TestALocalRefWithoutAnOutboxEntryThatLosesIsKept(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	setGoal(t, wt, id, "orphan")
	if err := wt.syncer.Box.Drop(id); err != nil {
		t.Fatal(err)
	}
	elsewhere(t, remote, id)
	got, err := main.syncer.Flush()
	if err != nil || len(got) != 1 || got[0].Outcome != outbox.Rejected {
		t.Fatalf("want one refusal, got %+v, %v", got, err)
	}
	hasAdas(t, remote, id)
	if b, err := os.ReadFile(got[0].Kept); err != nil || !strings.Contains(string(b), "orphan") {
		t.Errorf("the version that lost is not kept: %v", err)
	}
	if n := len(main.syncer.LostRaces()); n != 1 {
		t.Errorf("%d on file, want 1", n)
	}
}

// A second tree took over the unsent state before it lost. Its file has the later
// stamp, and no outbox entry says anything about it.
func TestAStateThatLostIsRefusedInEveryTreeThatHasIt(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	setGoal(t, wt, id, "bob's")
	if _, err := main.syncer.Pull(id, false); err != nil {
		t.Fatal(err)
	}
	elsewhere(t, remote, id)
	if got, err := wt.syncer.Flush(); err != nil || len(got) != 1 || got[0].Outcome != outbox.Rejected {
		t.Fatalf("want one refusal, got %+v, %v", got, err)
	}
	if _, err := main.store.Mutate(id, func(*ticket.Ticket) error { return nil }); !errors.Is(err, ticket.ErrStale) {
		t.Fatalf("want the write refused, got %v", err)
	}
	p, err := main.syncer.Pull(id, false)
	if err != nil || p.Kept == "" {
		t.Fatalf("want ada's version taken and bob's kept: %+v, %v", p, err)
	}
	setGoal(t, main, id, "after")
	flushSent(t, main)
	hasAdas(t, remote, id)
}

// The ticket went from the remote. What the remote had goes here too; what it
// never had stays, is told, and is not put back unasked.
func TestALocalRefWhoseTicketIsGoneFromTheRemote(t *testing.T) {
	gone := func(t *testing.T, remote, id string) {
		t.Helper()
		run(t, remote, "git", "update-ref", "-d", gitref.RefName(id))
	}
	onIt := func(t *testing.T, remote string) string {
		t.Helper()
		return run(t, remote, "git", "for-each-ref", gitref.Prefix)
	}
	t.Run("everything sent", func(t *testing.T) {
		main, wt, id, remote := twoTrees(t)
		setGoal(t, wt, id, "sent")
		run(t, wt.dir, "git", "push", "--quiet", "origin", local(t, wt, id).Tip+":"+gitref.RefName(id))
		olderFetch(t, wt)
		gone(t, remote, id)
		if err := main.syncer.Repo.Fetch(); err != nil {
			t.Fatal(err)
		}
		if l := local(t, main, id); l != (gitref.Local{}) {
			t.Errorf("something is left: %+v", l)
		}
	})
	unsent := func(t *testing.T) (main, wt side, id, remote string) {
		t.Helper()
		main, wt, id, remote = twoTrees(t)
		setGoal(t, wt, id, "never sent")
		gone(t, remote, id)
		if got, err := wt.syncer.Flush(); err != nil || len(got) != 1 || got[0].Outcome != outbox.Rejected {
			t.Fatalf("want it told, got %+v, %v", got, err)
		}
		for _, s := range []side{main, wt} { // each time it is looked at
			if _, err := s.syncer.Flush(); err != nil {
				t.Fatal(err)
			}
			got, err := s.syncer.Departed()
			if err != nil || len(got) != 1 || got[0].ID != id || !got[0].Unsent {
				t.Fatalf("want it reported, got %+v, %v", got, err)
			}
		}
		if refs := onIt(t, remote); refs != "" {
			t.Fatalf("it came back unasked:\n%s", refs)
		}
		return main, wt, id, remote
	}
	t.Run("dropped", func(t *testing.T) {
		main, _, id, remote := unsent(t)
		if err := (&snapshot.Runner{Repo: main.syncer.Repo}).Drop(id); err != nil {
			t.Fatal(err)
		}
		if got, err := main.syncer.Departed(); err != nil || len(got) != 0 {
			t.Errorf("still reported: %+v, %v", got, err)
		}
		if refs := onIt(t, remote); refs != "" {
			t.Errorf("it is on the remote:\n%s", refs)
		}
	})
	t.Run("pulled back", func(t *testing.T) {
		main, _, id, remote := unsent(t)
		f, err := main.store.Load(id)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(f.Path); err != nil {
			t.Fatal(err)
		}
		main.syncer.IsMine = func(string) bool { return true }
		if _, err := main.syncer.Pull(id, false); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(onRemote(t, remote, id), "never sent") {
			t.Error("the change did not come along")
		}
	})
	t.Run("written on", func(t *testing.T) {
		_, wt, id, remote := unsent(t)
		if _, err := wt.syncer.TakeRefused(); err != nil {
			t.Fatal(err)
		}
		setGoal(t, wt, id, "wanted after all")
		flushSent(t, wt)
		if !strings.Contains(onRemote(t, remote, id), "wanted after all") {
			t.Error("it is not back")
		}
	})
}

// A deletion that waits is the newest state: no other tree writes over it
// unasked, and it is what the remote gets.
func TestADeletionThatWaitsIsNotWrittenOver(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	online := goOffline(t, wt, remote)
	if _, err := wt.store.Delete(id); err != nil {
		t.Fatal(err)
	}
	_, err := main.store.Mutate(id, func(tk *ticket.Ticket) error { return tk.Doc().SetScalar(ticket.FieldGoal, "over it") })
	if !errors.Is(err, ticket.ErrStale) || !strings.Contains(err.Error(), "deleted in another worktree") {
		t.Fatalf("want the write refused, got %v", err)
	}
	online()
	flushSent(t, wt)
	if refs := run(t, remote, "git", "for-each-ref", gitref.Prefix); strings.Contains(refs, id) {
		t.Errorf("still on the remote:\n%s", refs)
	}
	setGoal(t, main, id, "wanted after all")
	flushSent(t, main)
	if !strings.Contains(onRemote(t, remote, id), "wanted after all") {
		t.Error("the write after that does not put it back")
	}
}

// An older jaira queues a deletion without the local ref. The state this tree
// had goes with it; one another tree wrote on top stays and is told.
func TestADeletionAnOlderBuildQueued(t *testing.T) {
	for _, other := range []bool{false, true} {
		main, wt, id, remote := twoTrees(t)
		setGoal(t, wt, id, "unsent")
		if other {
			if _, err := main.syncer.Pull(id, false); err != nil {
				t.Fatal(err)
			}
			setGoal(t, main, id, "main's")
			if err := main.syncer.Box.Drop(id); err != nil {
				t.Fatal(err)
			}
		}
		if err := wt.syncer.Box.Queue(id, outbox.OpDelete, nil, local(t, wt, id).Confirmed, "bob"); err != nil {
			t.Fatal(err)
		}
		if _, err := wt.syncer.Flush(); err != nil {
			t.Fatal(err)
		}
		if refs := run(t, remote, "git", "for-each-ref", gitref.Prefix); strings.Contains(refs, id) {
			t.Errorf("other %v: still on the remote:\n%s", other, refs)
		}
		if l := local(t, wt, id); (l.Tip != "") != other {
			t.Errorf("other %v: local state %+v", other, l)
		}
		gone, err := main.syncer.Departed()
		if told := len(gone) == 1 && gone[0].Unsent; err != nil || told != other {
			t.Errorf("other %v: told %+v, %v", other, gone, err)
		}
	}
}

// Dropped means dropped, whichever tree has the write in its queue.
func TestADroppedTicketIsNotSentLater(t *testing.T) {
	main, wt, _, remote := twoTrees(t)
	online := goOffline(t, wt, remote)
	id := create(t, wt, "made offline")
	if _, err := wt.syncer.Flush(); err != nil { // as every command ends
		t.Fatal(err)
	}
	if err := (&snapshot.Runner{Repo: main.syncer.Repo}).Drop(id); err != nil {
		t.Fatal(err)
	}
	if err := main.syncer.DropUnsent(id); err != nil {
		t.Fatal(err)
	}
	online()
	for _, s := range []side{main, wt} {
		if _, _, err := s.syncer.FlushAll(); err != nil {
			t.Fatal(err)
		}
	}
	if refs := run(t, remote, "git", "for-each-ref", gitref.Prefix); strings.Contains(refs, id) {
		t.Errorf("it came to the remote:\n%s", refs)
	}
	if wt.syncer.Waiting() {
		t.Error("something still waits")
	}
}

// Deleted before anything of it was sent, a ticket stays off the remote whichever
// tree made it and whichever deletes it.
func TestADeletedTicketNeverSentStaysOffTheRemote(t *testing.T) {
	for name, byOther := range map[string]bool{"the tree that made it": false, "another tree": true} {
		t.Run(name, func(t *testing.T) {
			main, wt, _, remote := twoTrees(t)
			online := goOffline(t, wt, remote)
			id := create(t, wt, "made offline")
			if _, err := wt.syncer.Flush(); err != nil { // as every command ends
				t.Fatal(err)
			}
			by := wt
			if byOther {
				by = main
			}
			if err := by.syncer.RecordDelete(id); err != nil {
				t.Fatal(err)
			}
			online()
			for _, s := range []side{main, wt} {
				if _, _, err := s.syncer.FlushAll(); err != nil {
					t.Fatal(err)
				}
			}
			if refs := run(t, remote, "git", "for-each-ref", gitref.Prefix); strings.Contains(refs, id) {
				t.Errorf("it came to the remote:\n%s", refs)
			}
			if wt.syncer.Waiting() || main.syncer.Waiting() {
				t.Error("something still waits")
			}
		})
	}
}

// The board of a tree that took over a state before it lost shows what won.
func TestAStateThatLostIsShownNowhere(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	setLane(t, wt, id, "in-progress")
	if _, err := main.syncer.Pull(id, false); err != nil {
		t.Fatal(err)
	}
	elsewhereSets(t, remote, id, map[string]string{ticket.FieldStatus: "blocked"})
	if got, err := wt.syncer.Flush(); err != nil || len(got) != 1 || got[0].Outcome != outbox.Rejected {
		t.Fatalf("want one refusal, got %+v, %v", got, err)
	}
	for name, s := range map[string]side{"main": main, "wt": wt} {
		if tk := onBoard(t, s, id); tk.Status != "blocked" {
			t.Errorf("%s shows %s", name, tk.Status)
		}
	}
}

// The filed file lands in a branch as it is and has no next write. What somebody
// else changed meanwhile is told, whichever tree sends, whether the filing tree
// said that something waits, and whether filing changed the text; and it stands
// on the remote.
func TestAFiledTicketIsToldWhatItLacks(t *testing.T) {
	for i := range 16 {
		byOther, marked, sameText := i&1 != 0, i&2 != 0, i&4 != 0
		field, value := ticket.FieldContext, "ada's context"
		if i&8 != 0 {
			field, value = ticket.FieldStatus, "in-progress"
		}
		t.Run(fmt.Sprintf("other=%v,marked=%v,same=%v,%s", byOther, marked, sameText, field), func(t *testing.T) {
			main, wt, id, remote := twoTrees(t)
			setLane(t, wt, id, "done")
			flushSent(t, wt)
			online := goOffline(t, wt, remote)
			if sameText {
				tk, err := wt.store.Load(id)
				if err != nil {
					t.Fatal(err)
				}
				b, err := os.ReadFile(tk.Path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Remove(tk.Path); err != nil {
					t.Fatal(err)
				}
				if err := wt.syncer.RecordFiled(id, b); err != nil {
					t.Fatal(err)
				}
			} else if _, err := wt.store.Logbook(id, "bob-20261226"); err != nil {
				t.Fatal(err)
			}
			if marked {
				if _, err := wt.syncer.Flush(); err != nil {
					t.Fatal(err)
				}
			}
			elsewhereSets(t, remote, id, map[string]string{field: value})
			online()
			senders := []side{wt}
			if byOther {
				senders = []side{main, wt}
			}
			for _, s := range senders {
				if _, _, err := s.syncer.FlushAll(); err != nil {
					t.Fatal(err)
				}
			}
			if now := onRemote(t, remote, id); !strings.Contains(now, value) {
				t.Errorf("her change is gone:\n%s", now)
			}
			if n := len(main.syncer.LostRaces()); n != 1 {
				t.Errorf("%d told, want 1", n)
			}
		})
	}
}

// A pull or a release of a filed ticket sends what waits by itself and then
// writes the ref. What the filed file lacks is told before that, with the name of
// who wrote it, and leaves no mark on the file the pull puts on the board.
func TestAFiledTicketIsToldByAPullOrARelease(t *testing.T) {
	for name, act := range map[string]func(s side, id string) error{
		"pull":    func(s side, id string) error { _, err := s.syncer.Pull(id, true); return err },
		"release": func(s side, id string) error { _, err := s.syncer.Release(id, true); return err },
	} {
		for _, changed := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s,changed=%v", name, changed), func(t *testing.T) {
				_, wt, id, remote := twoTrees(t)
				online := goOffline(t, wt, remote)
				if _, err := wt.store.Archive(id); err != nil {
					t.Fatal(err)
				}
				if changed {
					elsewhereSets(t, remote, id, map[string]string{ticket.FieldContext: "ada's context"})
				}
				online()
				if err := act(wt, id); err != nil {
					t.Fatal(err)
				}
				lost := wt.syncer.LostRaces()
				if (len(lost) == 1) != changed || len(lost) > 1 {
					t.Fatalf("told: %+v", lost)
				}
				if changed {
					if lost[0].Winner == nil || !strings.Contains(lost[0].Winner.Describe(), "ada") {
						t.Errorf("not ada who is named: %+v", lost[0].Winner)
					}
					if b, err := os.ReadFile(lost[0].Kept); err != nil || strings.Contains(string(b), "ada's context") {
						t.Errorf("the filed version is not kept: %v\n%s", err, b)
					}
					if !strings.Contains(onRemote(t, remote, id), "ada's context") {
						t.Error("her change is gone")
					}
				}
				if _, ok := wt.syncer.Pending(id); ok || wt.syncer.Waiting() {
					t.Error("something still waits")
				}
				if name == "pull" {
					tk, err := wt.store.Load(id)
					if err != nil {
						t.Fatal(err)
					}
					b, err := os.ReadFile(tk.Path)
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(tk.Path, append(b, "\nby hand\n"...), 0o644); err != nil {
						t.Fatal(err)
					}
					setGoal(t, wt, id, "after")
					flushSent(t, wt)
					if now := onRemote(t, remote, id); !strings.Contains(now, "by hand") || !strings.Contains(now, "after") {
						t.Errorf("a later change did not go out:\n%s", now)
					}
				}
			})
		}
	}
}

// Nobody else wrote: filing is sent like any other write, without a word.
func TestAFiledTicketNobodyElseWroteIsSentSilently(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	setLane(t, wt, id, "done")
	if _, err := wt.store.Logbook(id, "bob-20261226"); err != nil {
		t.Fatal(err)
	}
	flushSent(t, main)
	flushSent(t, wt)
	if !strings.Contains(onRemote(t, remote, id), "status: done") || len(main.syncer.LostRaces()) != 0 {
		t.Errorf("want it there and nothing told: %+v", main.syncer.LostRaces())
	}
}

// A removal is a change like any other, on either side of the merge.
func TestARemovedTagStaysRemoved(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	tags := func(v ...string) {
		t.Helper()
		if _, err := wt.store.Mutate(id, func(tk *ticket.Ticket) error { return tk.Doc().SetList(ticket.FieldTags, v) }); err != nil {
			t.Fatal(err)
		}
	}
	tags("right", "wrong")
	flushSent(t, wt)
	tags("right")
	elsewhereSets(t, remote, id, map[string]string{ticket.FieldContext: "ada's context"})
	flushSent(t, wt)
	if now := onRemote(t, remote, id); strings.Contains(now, "wrong") || !strings.Contains(now, "ada's context") {
		t.Errorf("one of the two changes is gone:\n%s", now)
	}
}
