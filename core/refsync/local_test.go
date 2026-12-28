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
	"github.com/BeMuCa/jaira/core/refsync"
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
		if _, err := wt.store.Delete(id, nil); err != nil {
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
	if !strings.Contains(remoteOf(t, remote, id), "unsent") || remoteOf(t, remote, created) == "" {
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
		for where, b := range map[string]string{"remote": remoteOf(t, remote, id), "file": string(f.Doc().Bytes())} {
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
	now := remoteOf(t, remote, id)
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
	if !strings.Contains(remoteOf(t, remote, id), "unsent") {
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
	if !strings.Contains(remoteOf(t, remote, id), "orphan") {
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
	if got, err := wt.syncer.Flush(); err != nil || len(got) != 1 || got[0].Outcome != outbox.Held {
		t.Fatalf("want it held, got %+v, %v", got, err)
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
		if !strings.Contains(remoteOf(t, remote, id), "never sent") {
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
		if !strings.Contains(remoteOf(t, remote, id), "wanted after all") {
			t.Error("it is not back")
		}
	})
}

// A deletion that waits is the newest state: no other tree writes over it
// unasked, and it is what the remote gets.
func TestADeletionThatWaitsIsNotWrittenOver(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	online := goOffline(t, wt, remote)
	if _, err := wt.store.Delete(id, nil); err != nil {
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
	if !strings.Contains(remoteOf(t, remote, id), "wanted after all") {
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
	for i := range 4 {
		byOther, killed := i&1 != 0, i&2 != 0
		t.Run(fmt.Sprintf("other=%v,killed=%v", byOther, killed), func(t *testing.T) {
			main, wt, _, remote := twoTrees(t)
			online := goOffline(t, wt, remote)
			id := create(t, wt, "made offline")
			if !killed { // as every command ends that lives to its end
				if _, err := wt.syncer.Flush(); err != nil {
					t.Fatal(err)
				}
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
func TestAStateThatLostIsShownOnlyWhereItIsHeld(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	setLane(t, wt, id, "in-progress")
	if _, err := main.syncer.Pull(id, false); err != nil {
		t.Fatal(err)
	}
	elsewhereSets(t, remote, id, map[string]string{ticket.FieldStatus: "blocked"})
	if got, err := wt.syncer.Flush(); err != nil || len(got) != 1 || got[0].Outcome != outbox.Held {
		t.Fatalf("want it held, got %+v, %v", got, err)
	}
	if tk := onBoard(t, main, id); tk.Status != "blocked" {
		t.Errorf("main shows %s", tk.Status)
	}
	// The tree that wrote it keeps its own until it says which one stands.
	has(t, "wt's file", fileOf(t, wt, id), "status: in-progress", "conflict-theirs-status: blocked")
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
			} else if _, err := wt.store.Logbook(id, "bob-20261226", nil); err != nil {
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
			if now := remoteOf(t, remote, id); !strings.Contains(now, value) {
				t.Errorf("her change is gone:\n%s", now)
			}
			lost := main.syncer.LostRaces()
			if len(lost) != 1 {
				t.Fatalf("%d told, want 1", len(lost))
			}
			if !lost[0].Taken && field == ticket.FieldContext {
				t.Error("told as a write the remote refused, and it took it")
			}
			if w := lost[0].Winner; w == nil || w.UpdatedBy != "ada" {
				t.Errorf("not ada who is named: %+v", w)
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
					if !strings.Contains(remoteOf(t, remote, id), "ada's context") {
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
					if now := remoteOf(t, remote, id); !strings.Contains(now, "by hand") || !strings.Contains(now, "after") {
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
	if _, err := wt.store.Logbook(id, "bob-20261226", nil); err != nil {
		t.Fatal(err)
	}
	flushSent(t, main)
	flushSent(t, wt)
	if !strings.Contains(remoteOf(t, remote, id), "status: done") || len(main.syncer.LostRaces()) != 0 {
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
	if now := remoteOf(t, remote, id); strings.Contains(now, "wrong") || !strings.Contains(now, "ada's context") {
		t.Errorf("one of the two changes is gone:\n%s", now)
	}
}

// Whoever wrote last, the one named is the somebody else, with the time of their
// write: the state both were merged into carries the later side's name.
func TestTheOtherWriterIsNamedWhenTheWriteHereIsTheLaterOne(t *testing.T) {
	for name, tell := range map[string]func(s side, id string) error{
		"flush":   func(s side, _ string) error { _, err := s.syncer.Flush(); return err },
		"pull":    func(s side, id string) error { _, err := s.syncer.Pull(id, true); return err },
		"release": func(s side, id string) error { _, err := s.syncer.Release(id, true); return err },
	} {
		t.Run(name, func(t *testing.T) {
			_, wt, id, remote := twoTrees(t)
			elsewhereSets(t, remote, id, map[string]string{ticket.FieldContext: "ada's context"})
			theirs, err := ticket.ParseDoc([]byte(remoteOf(t, remote, id)))
			if err != nil {
				t.Fatal(err)
			}
			at, _, _ := theirs.Scalar(ticket.FieldUpdatedAt)
			online := goOffline(t, wt, remote)
			time.Sleep(1100 * time.Millisecond) // updated-at counts seconds
			setGoal(t, wt, id, "bob's goal")
			if _, err := wt.store.Archive(id); err != nil {
				t.Fatal(err)
			}
			online()
			if err := tell(wt, id); err != nil {
				t.Fatal(err)
			}
			lost := wt.syncer.LostRaces()
			if len(lost) != 1 || !lost[0].Taken || lost[0].Winner == nil {
				t.Fatalf("told: %+v", lost)
			}
			if w := lost[0].Winner; w.UpdatedBy != "ada" || w.UpdatedAt != at {
				t.Errorf("want ada at %s, got %+v", at, w)
			}
		})
	}
}

// The same for a write that is refused: the state that won is a merge made on
// ada's machine, and the later side of that merge was bob's own.
func TestARefusalNamesTheOtherWriterThroughAMerge(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	online := goOffline(t, wt, remote)
	setGoal(t, wt, id, "bob's goal")
	elsewhere(t, remote, id)
	online()
	repo := wt.syncer.Repo
	if err := repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	l := local(t, wt, id)
	d, err := ticket.ParseDoc([]byte(remoteOf(t, remote, id)))
	if err != nil {
		t.Fatal(err)
	}
	if err := ticket.TouchBy(d, "bob"); err != nil {
		t.Fatal(err)
	}
	tree := strings.TrimSpace(run(t, wt.dir, "git", "rev-parse", l.Confirmed+"^{tree}"))
	path := t.TempDir() + "/" + id + ".md"
	if err := os.WriteFile(path, d.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	blob := strings.TrimSpace(run(t, wt.dir, "git", "hash-object", "-w", "--no-filters", path))
	idx := t.TempDir() + "/index"
	run(t, wt.dir, "env", "GIT_INDEX_FILE="+idx, "git", "read-tree", tree)
	run(t, wt.dir, "env", "GIT_INDEX_FILE="+idx, "git", "update-index", "--cacheinfo", "100644,"+blob+","+id+".md")
	tree = strings.TrimSpace(run(t, wt.dir, "env", "GIT_INDEX_FILE="+idx, "git", "write-tree"))
	merge := strings.TrimSpace(run(t, wt.dir, "git", "commit-tree", tree, "-m", "merge", "-p", l.Base, "-p", l.Confirmed))
	run(t, wt.dir, "git", "push", "--quiet", "--force", "origin", merge+":"+gitref.RefName(id))
	got, err := wt.syncer.Flush()
	if err != nil || len(got) != 1 || got[0].Outcome != outbox.Held {
		t.Fatalf("want it held, got %+v, %v", got, err)
	}
	if w := got[0].Winner; w == nil || w.UpdatedBy != "ada" || got[0].Kept == "" {
		t.Errorf("want ada named and the version kept: %+v", got[0])
	}
}

// Every command sends for the whole clone, so several of them meet the same
// write. One tells it, and none calls a refused write sent or failed.
func TestTwoSendsAtOnceTellOnce(t *testing.T) {
	for name, c := range map[string]struct {
		field  string
		filed  bool
		orphan bool
		want   outbox.Outcome
	}{
		"filed, taken":           {ticket.FieldContext, true, false, outbox.Sent},
		"refused":                {ticket.FieldGoal, false, false, outbox.Held},
		"refused, without entry": {ticket.FieldGoal, false, true, outbox.Rejected},
	} {
		t.Run(name, func(t *testing.T) {
			main, wt, id, remote := twoTrees(t)
			for round := range 3 {
				online := goOffline(t, wt, remote)
				setGoal(t, wt, id, fmt.Sprint("bob's goal ", round))
				if c.filed {
					if _, err := wt.store.Archive(id); err != nil {
						t.Fatal(err)
					}
				}
				if c.orphan {
					if err := wt.syncer.Box.Drop(id); err != nil {
						t.Fatal(err)
					}
				}
				elsewhereSets(t, remote, id, map[string]string{c.field: fmt.Sprint("ada's ", round)})
				online()
				var wg sync.WaitGroup
				for range 5 {
					y := refsync.New(wt.store, "origin", "bob")
					wg.Go(func() {
						got, err := y.Flush()
						if err != nil {
							t.Error(err)
						}
						for _, r := range got {
							if r.Outcome != c.want {
								t.Errorf("one send says %s: %v", r.Outcome, r.Err)
							}
						}
					})
				}
				wg.Wait()
				lost := main.syncer.LostRaces()
				if len(lost) != 1 {
					t.Fatalf("told %d times, want once: %+v", len(lost), lost)
				}
				main.syncer.Told(lost)
				if c.filed {
					break // it has no file here any more
				}
				if !c.orphan {
					resolve(t, wt, id)
					if settle(t, wt, id) {
						t.Fatal("still held")
					}
					main.syncer.Told(main.syncer.LostRaces())
				} else if _, err := wt.syncer.Pull(id, true); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

// Several trees have a write on the chain that loses. Each is refused, whichever
// sends first and whatever it does; none goes over the write that won.
func TestEveryWriteOfARefusedChainIsRefused(t *testing.T) {
	for name, second := range map[string]func(t *testing.T, s side, id string){
		"write": func(t *testing.T, s side, id string) { setLane(t, s, id, "in-progress") },
		"file": func(t *testing.T, s side, id string) {
			if _, err := s.store.Archive(id); err != nil {
				t.Fatal(err)
			}
		},
		"delete": func(t *testing.T, s side, id string) {
			if _, err := s.store.Delete(id, nil); err != nil {
				t.Fatal(err)
			}
		},
	} {
		for _, secondSends := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s,second sends=%v", name, secondSends), func(t *testing.T) {
				main, wt, id, remote := twoTrees(t)
				online := goOffline(t, wt, remote)
				setGoal(t, wt, id, "bob's goal")
				elsewhereSets(t, remote, id, map[string]string{ticket.FieldGoal: "ada's goal"})
				online()
				if err := main.syncer.Repo.Fetch(); err != nil {
					t.Fatal(err)
				}
				if _, err := main.syncer.Pull(id, true); err != nil {
					t.Fatal(err)
				}
				second(t, main, id)
				by := wt
				if secondSends {
					by = main
				}
				got, _, err := by.syncer.FlushAll()
				if err != nil {
					t.Fatal(err)
				}
				for _, r := range got {
					if r.Outcome != outbox.Rejected && (r.Op != outbox.OpWrite || r.Outcome != outbox.Held) {
						t.Errorf("%s of %s is %s: %v", r.Op, r.Root, r.Outcome, r.Err)
					}
				}
				if refs := run(t, remote, "git", "for-each-ref", gitref.Prefix); !strings.Contains(refs, id) {
					t.Fatal("the ticket is off the remote")
				}
				if now := remoteOf(t, remote, id); !strings.Contains(now, "ada's goal") {
					t.Errorf("her write is gone:\n%s", now)
				}
				if n := len(main.syncer.LostRaces()); n != 2 {
					t.Errorf("%d told, want each of the two", n)
				}
			})
		}
	}
}

// A refusal is one for every send that met the entry, whatever the ref says by
// then: somebody else's write, or nothing any more.
func TestEverySendThatMetARefusedEntrySaysSo(t *testing.T) {
	for name, c := range map[string]struct{ del, gone, taken bool }{ // a write that somebody wrote over is held
		"delete, written elsewhere":        {del: true},
		"write, written elsewhere":         {},
		"write, taken off the remote":      {gone: true},
		"write, their version taken since": {taken: true},
	} {
		t.Run(name, func(t *testing.T) {
			_, wt, id, remote := twoTrees(t)
			want, lateErr := outbox.Rejected, gitref.ErrRaceLost
			if !c.del && !c.gone {
				want, lateErr = outbox.Held, outbox.ErrSuperseded
			}
			online := goOffline(t, wt, remote)
			if c.del {
				if _, err := wt.store.Delete(id, nil); err != nil {
					t.Fatal(err)
				}
			} else {
				setGoal(t, wt, id, "bob's goal")
			}
			e, ok := wt.syncer.Pending(id)
			if !ok {
				t.Fatal("nothing waits")
			}
			if c.gone {
				run(t, remote, "git", "update-ref", "-d", gitref.RefName(id))
			} else {
				elsewhere(t, remote, id)
			}
			online()
			var wg sync.WaitGroup
			for range 5 {
				y := refsync.New(wt.store, "origin", "bob")
				wg.Go(func() {
					got, err := y.Flush()
					if err != nil {
						t.Error(err)
					}
					for _, r := range got {
						if r.Outcome != want {
							t.Errorf("one send says %s: %v", r.Outcome, r.Err)
						}
					}
				})
			}
			wg.Wait()
			if lost := wt.syncer.LostRaces(); len(lost) != 1 {
				t.Errorf("told %d times, want once", len(lost))
			}
			if c.taken {
				if _, err := wt.syncer.TakeRefused(); err != nil {
					t.Fatal(err)
				}
			}
			late := refsync.New(wt.store, "origin", "bob") // had listed the entry before
			var err error
			if c.del {
				err = refsync.DeleteForTest(late, id, e.Lease)
			} else {
				_, err = refsync.SendForTest(late, id, []byte(e.Content), e.Lease)
			}
			if !errors.Is(err, lateErr) {
				t.Errorf("a late send says %v", err)
			}
		})
	}
}

// The same person has written the ticket again since the delete was listed, and
// that went out: nobody beat the delete.
func TestADeleteReplacedByAWriteOfOnesOwnIsNotLost(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	online := goOffline(t, wt, remote)
	file, err := wt.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(file.Path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wt.store.Delete(id, nil); err != nil {
		t.Fatal(err)
	}
	e, _ := wt.syncer.Pending(id)
	if err := wt.syncer.Record(id, append(b, "again\n"...)); err != nil {
		t.Fatal(err)
	}
	online()
	flushSent(t, wt)
	if err := refsync.DeleteForTest(refsync.New(wt.store, "origin", "bob"), id, e.Lease); !errors.Is(err, outbox.ErrSuperseded) {
		t.Errorf("the send that had listed the delete says %v", err)
	}
	if !strings.Contains(remoteOf(t, remote, id), "again") {
		t.Error("the write is gone")
	}
}

// A command can be killed right after it queued. The other trees find what waits
// all the same, whatever kind it is.
func TestAQueuedWriteIsFoundWithoutItsCommandEnding(t *testing.T) {
	for name, queue := range map[string]func(b *outbox.Box) error{
		"ticket": func(b *outbox.Box) error { return b.Queue("01A", outbox.OpWrite, []byte("x"), "", "bob") },
		"delete": func(b *outbox.Box) error { return b.Queue("01A", outbox.OpDelete, nil, "abc", "bob") },
		"filed":  func(b *outbox.Box) error { return b.QueueBased("01A", []byte("x"), nil, "", "", "bob", true) },
		"milestone": func(b *outbox.Box) error {
			return b.QueueMilestone("m", "m.md", outbox.OpWrite, []byte("x"), "", "bob")
		},
		"epic": func(b *outbox.Box) error { return b.QueueEpic("e", []byte("x"), "", "bob") },
		"road": func(b *outbox.Box) error { return b.QueueRoad("r", []byte("x"), "", "bob") },
	} {
		t.Run(name, func(t *testing.T) {
			main, wt, _, _ := twoTrees(t)
			if main.syncer.Waiting() {
				t.Fatal("something waits before")
			}
			if err := queue(wt.syncer.Box); err != nil {
				t.Fatal(err)
			}
			if !main.syncer.Waiting() {
				t.Error("the other tree does not see it")
			}
		})
	}
}
