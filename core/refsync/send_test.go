package refsync_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// twoTrees is one clone with a second working tree: two boards, two outboxes,
// one .git and so one set of local refs. Both hold the ticket's file.
func twoTrees(t *testing.T) (main, wt side, id, remote string) {
	t.Helper()
	main, _, remote = twoSides(t)
	run(t, main.dir, "git", "commit", "--quiet", "--allow-empty", "-m", "start")
	dir := filepath.Join(filepath.Dir(main.dir), "wt")
	run(t, main.dir, "git", "worktree", "add", "--quiet", "-b", "feat/x", dir)
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.Actor = "bob"
	y := refsync.New(s, "origin", "bob")
	s.Recorder = y
	wt = side{store: s, syncer: y, dir: dir}

	id = create(t, main, "shared")
	flushSent(t, main)
	file, err := main.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(file.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(wt.store.TicketsDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt.store.TicketsDir(), filepath.Base(file.Path)), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return main, wt, id, remote
}

// elsewhere is a write ada makes on another machine: it is on the remote, and
// this clone knows nothing of it. Like bob in these tests it changes the goal,
// so the two cannot be merged.
func elsewhere(t *testing.T, remote, id string) {
	t.Helper()
	elsewhereSets(t, remote, id, map[string]string{ticket.FieldGoal: "ada's", ticket.FieldContext: "ada's context"})
}

func elsewhereSets(t *testing.T, remote, id string, fields map[string]string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "elsewhere")
	run(t, filepath.Dir(dir), "git", "clone", "--quiet", remote, dir)
	repo := &gitref.Repo{Dir: dir, Remote: "origin", AuthorName: "ada"}
	if err := repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	content, lease, err := repo.Read(id)
	if err != nil {
		t.Fatal(err)
	}
	d, err := ticket.ParseDoc(content)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range fields {
		if err := d.SetScalar(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(ticket.Touch(d, time.Now()), ticket.TouchBy(d, "ada")); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Write(id, d.Bytes(), lease); err != nil {
		t.Fatal(err)
	}
}

func setGoal(t *testing.T, s side, id, goal string) {
	t.Helper()
	if _, err := s.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldGoal, goal)
	}); err != nil {
		t.Fatalf("write %q: %v", goal, err)
	}
}

func flushSent(t *testing.T, s side) {
	t.Helper()
	got, err := s.syncer.Flush()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range got {
		if r.Outcome != outbox.Sent {
			t.Fatalf("not sent: %+v", r)
		}
	}
}

// onRemote is the goal the remote's own ref carries, not a local copy of it.
func onRemote(t *testing.T, remote, id string) string {
	t.Helper()
	return run(t, remote, "git", "show", gitref.RefName(id)+":"+id+".md")
}

func rewindRef(t *testing.T, s side, id, sha string) {
	t.Helper()
	run(t, s.dir, "git", "update-ref", gitref.RefName(id), sha)
}

// The ref already says what the write says — another process of this tree sent
// the same entry — so there is nothing to tell.
func TestAWriteTheRefAlreadyCarriesIsSentSilently(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	setGoal(t, wt, id, "same")
	e, ok := wt.syncer.Pending(id)
	if !ok {
		t.Fatal("nothing queued")
	}
	if _, err := main.syncer.Repo.Write(id, []byte(e.Content), e.Lease); err != nil {
		t.Fatal(err)
	}
	flushSent(t, wt)
	if _, ok := wt.syncer.Pending(id); ok {
		t.Error("the write is still queued")
	}
	if !strings.Contains(onRemote(t, remote, id), "same") {
		t.Error("the remote lost the content")
	}
}

// The local ref fell behind this tree's own last write, so the next one leases
// an old SHA. Nobody else wrote; it has to go out, and quietly.
func TestAWriteOnTopOfThisTreesOwnWriteIsNotAConflict(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	old, err := wt.syncer.Repo.SHA(id)
	if err != nil {
		t.Fatal(err)
	}
	setGoal(t, wt, id, "first")
	flushSent(t, wt)
	rewindRef(t, wt, id, old)
	setGoal(t, wt, id, "second")
	flushSent(t, wt)
	if !strings.Contains(onRemote(t, remote, id), "second") {
		t.Error("the second write did not reach the remote")
	}
}

// Two machines write the ticket from the same state. The second is told once, by
// name; repeating it before the other version is in the file is refused, and
// after TakeRefused it lands on top of that version, not over it.
func TestAConflictWithAnotherMachineIsToldOnceAndRepeatingLosesNothing(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	setGoal(t, wt, id, "bob's")
	elsewhere(t, remote, id)

	got, err := wt.syncer.Flush()
	if err != nil || len(got) != 1 {
		t.Fatalf("flush: %+v, %v", got, err)
	}
	if got[0].Outcome != outbox.Rejected || got[0].Winner == nil || got[0].Winner.UpdatedBy != "ada" {
		t.Fatalf("want a refusal naming ada, got %+v (%+v)", got[0], got[0].Winner)
	}
	if again, err := wt.syncer.Flush(); err != nil || len(again) != 0 {
		t.Fatalf("told twice: %+v, %v", again, err)
	}

	// Bob's file carries the later stamp, which used to be enough to pass.
	if _, err := wt.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldGoal, "bob's")
	}); err == nil {
		t.Fatal("the repeated write went over ada's version")
	}
	taken, err := wt.syncer.TakeRefused()
	if err != nil || len(taken) != 1 {
		t.Fatalf("TakeRefused: %+v, %v", taken, err)
	}
	if kept, err := os.ReadFile(taken[0].Kept); err != nil || !strings.Contains(string(kept), "bob's") {
		t.Errorf("bob's version is not kept: %v\n%s", err, kept)
	}
	setGoal(t, wt, id, "bob's")
	flushSent(t, wt)
	if now := onRemote(t, remote, id); !strings.Contains(now, "ada's context") || !strings.Contains(now, "bob's") {
		t.Errorf("one of the two writes is gone:\n%s", now)
	}
}

// A server that refuses the push for its own reasons is not a teammate: the
// write stays queued and the reason is reported.
func TestAPushTheServerRefusesIsNotAConflict(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	hook := filepath.Join(remote, "hooks", "pre-receive")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	setGoal(t, wt, id, "blocked")
	got, err := wt.syncer.Flush()
	if err != nil || len(got) != 1 || got[0].Outcome != outbox.Failed {
		t.Fatalf("want failed, got %+v, %v", got, err)
	}
	if _, ok := wt.syncer.Pending(id); !ok {
		t.Error("the write was dropped")
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	flushSent(t, wt)
}

// A write made without a network says so, and any other tree of the clone
// sends it — also once the tree it was made in is gone.
func TestAnUnsentWriteGoesOutFromAnotherTree(t *testing.T) {
	for _, removed := range []bool{false, true} {
		main, wt, id, remote := twoTrees(t)
		if main.syncer.Waiting() {
			t.Fatal("something waits before anything was written")
		}
		run(t, wt.dir, "git", "remote", "set-url", "origin", "http://127.0.0.1:1/none")
		setGoal(t, wt, id, "offline")
		got, err := wt.syncer.Flush()
		if err != nil || len(got) != 1 || got[0].Outcome != outbox.Unsent {
			t.Fatalf("want one unsent, got %+v, %v", got, err)
		}
		if !main.syncer.Waiting() {
			t.Fatal("the other tree does not know that a write waits")
		}
		if got, _, err := main.syncer.FlushAll(); err != nil || len(got) != 1 || got[0].Outcome != outbox.Unsent {
			t.Fatalf("still offline: %+v, %v", got, err)
		}
		run(t, wt.dir, "git", "remote", "set-url", "origin", remote)
		if removed {
			run(t, main.dir, "git", "worktree", "remove", "--force", wt.dir)
		}
		got, _, err = main.syncer.FlushAll()
		if err != nil || len(got) != 1 || got[0].Outcome != outbox.Sent {
			t.Fatalf("want it sent from the main checkout, got %+v, %v", got, err)
		}
		if !strings.Contains(onRemote(t, remote, id), "offline") {
			t.Error("the write did not reach the remote")
		}
		if main.syncer.Waiting() {
			t.Error("the mark outlived the write")
		}
	}
}

// conflict makes bob's write in wt lose against one of ada's, several writes
// deep, with the later stamp on bob's side.
func conflict(t *testing.T, remote string, wt side, id string) refsync.Report {
	t.Helper()
	setGoal(t, wt, id, "bob's first")
	setGoal(t, wt, id, "bob's second")
	elsewhere(t, remote, id)
	got, err := wt.syncer.Flush()
	if err != nil || len(got) != 1 || got[0].Outcome != outbox.Rejected {
		t.Fatalf("want one refusal, got %+v, %v", got, err)
	}
	return got[0]
}

// The refusal holds for the file, not for the bytes it had when it lost.
func TestARefusedFileStaysRefusedWhateverIsDoneToItsBytes(t *testing.T) {
	for name, change := range map[string]func([]byte) []byte{
		"a line added": func(b []byte) []byte { return append(b, "by hand\n"...) },
		"CRLF":         func(b []byte) []byte { return []byte(strings.ReplaceAll(string(b), "\n", "\r\n")) },
	} {
		t.Run(name, func(t *testing.T) {
			_, wt, id, remote := twoTrees(t)
			conflict(t, remote, wt, id)
			f, err := wt.store.Load(id)
			if err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(f.Path)
			if err != nil {
				t.Fatal(err)
			}
			want := change(b)
			if err := os.WriteFile(f.Path, want, 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := wt.store.Mutate(id, func(tk *ticket.Ticket) error {
				return tk.Doc().SetScalar(ticket.FieldGoal, "over it")
			}); err == nil {
				t.Fatal("the write went over ada's version")
			}
			taken, err := wt.syncer.TakeRefused()
			if err != nil || len(taken) != 1 {
				t.Fatalf("taken: %+v, %v", taken, err)
			}
			if kept, err := os.ReadFile(taken[0].Kept); err != nil || string(kept) != string(want) {
				t.Errorf("what was in the file is not kept: %v", err)
			}
		})
	}
}

// A process that listed the outbox before this tree wrote again must not put
// its older entry over the newer one, sent or still queued.
func TestAnOlderSendDoesNotGoOverANewerWrite(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	setGoal(t, wt, id, "older")
	old, _ := wt.syncer.Pending(id)
	setGoal(t, wt, id, "newer")
	flushSent(t, wt)
	if _, err := refsync.SendForTest(wt.syncer, id, []byte(old.Content), old.Lease); !errors.Is(err, outbox.ErrSuperseded) {
		t.Fatalf("a superseded send is reported: %v", err)
	}
	if now := onRemote(t, remote, id); !strings.Contains(now, "newer") {
		t.Errorf("the older write went over the newer:\n%s", now)
	}
}

// The tree is gone and its write loses: nothing merges it any more, so it is
// kept, and the report says so.
func TestARefusedWriteOfARemovedTreeIsKept(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	run(t, wt.dir, "git", "remote", "set-url", "origin", "http://127.0.0.1:1/none")
	setGoal(t, wt, id, "bob's")
	if _, err := wt.syncer.Flush(); err != nil {
		t.Fatal(err)
	}
	run(t, wt.dir, "git", "remote", "set-url", "origin", remote)
	run(t, main.dir, "git", "worktree", "remove", "--force", wt.dir)
	elsewhere(t, remote, id)
	got, _, err := main.syncer.FlushAll()
	if err != nil || len(got) != 1 || got[0].Outcome != outbox.Rejected || !got[0].Gone {
		t.Fatalf("want bob's refused, got %+v, %v", got, err)
	}
	if kept, err := os.ReadFile(got[0].Kept); err != nil || !strings.Contains(string(kept), "bob's") {
		t.Errorf("bob's version is not kept in %q: %v", got[0].Kept, err)
	}
}

// A mark left by a killed process goes with the next look at the empty queue.
func TestAWaitingMarkOfAnEmptyQueueIsRemoved(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	run(t, wt.dir, "git", "remote", "set-url", "origin", "http://127.0.0.1:1/none")
	setGoal(t, wt, id, "x")
	if _, err := wt.syncer.Flush(); err != nil {
		t.Fatal(err)
	}
	run(t, wt.dir, "git", "remote", "set-url", "origin", remote)
	if err := wt.syncer.Box.Drop(id); err != nil {
		t.Fatal(err)
	}
	if _, others, err := main.syncer.FlushAll(); err != nil || others != nil {
		t.Fatal(err, others)
	}
	if main.syncer.Waiting() {
		t.Error("the mark outlived the queue")
	}
}

// The other side took the ticket off its ref. Repeating the write must not put
// it back unasked: it is refused until a fetch has said so.
func TestARefusedWriteDoesNotBringARemovedTicketBackUnasked(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	lease, err := main.syncer.Repo.SHA(id)
	if err != nil {
		t.Fatal(err)
	}
	setGoal(t, wt, id, "bob's")
	run(t, remote, "git", "update-ref", "-d", gitref.RefName(id), lease)
	if got, err := wt.syncer.Flush(); err != nil || len(got) != 1 || got[0].Outcome != outbox.Rejected {
		t.Fatalf("want a refusal, got %+v, %v", got, err)
	}
	write := func() error {
		_, err := wt.store.Mutate(id, func(tk *ticket.Ticket) error {
			return tk.Doc().SetScalar(ticket.FieldGoal, "again")
		})
		return err
	}
	if err := write(); err == nil || !strings.Contains(err.Error(), "off its ref") {
		t.Fatalf("want a refusal that says the ref is gone, got %v", err)
	}
	if taken, err := wt.syncer.TakeRefused(); err != nil || len(taken) != 1 || !taken[0].RefGone {
		t.Fatalf("taken: %+v, %v", taken, err)
	}
	if err := write(); err != nil {
		t.Fatalf("after the fetch it is the person's choice: %v", err)
	}
}

// A refused file whose stamp is missing cannot be compared by time.
func TestARefusedFileWithoutAStampIsStillRefused(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	conflict(t, remote, wt, id)
	f, err := wt.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(f.Path)
	if err != nil {
		t.Fatal(err)
	}
	var keep []string
	for _, l := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(l, "updated-at:") {
			keep = append(keep, l)
		}
	}
	if err := os.WriteFile(f.Path, []byte(strings.Join(keep, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := wt.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldGoal, "over it")
	}); err == nil {
		t.Fatal("the write went over ada's version")
	}
}

// The refusal ends with the file that lost: once the file holds the ref's
// version, writes pass again, also several without a send between them.
func TestARefusalEndsWhenTheFileIsCurrentAgain(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	conflict(t, remote, wt, id)
	f, err := wt.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(f.Path); err != nil {
		t.Fatal(err)
	}
	wt.syncer.IsMine = func(string) bool { return true }
	if _, err := wt.syncer.Pull(id, false); err != nil {
		t.Fatal(err)
	}
	setGoal(t, wt, id, "one")
	setGoal(t, wt, id, "two")
	flushSent(t, wt)
}

// One refused file nobody can read does not keep the others from theirs.
func TestABrokenRefusedFileDoesNotStopTheOthers(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	conflict(t, remote, wt, id)
	broken := "01AAAAAAAAAAAAAAAAAAAAAAAA"
	if err := os.WriteFile(filepath.Join(wt.store.TicketsDir(), broken+"-x.md"), []byte("<<<<<<< ours\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := wt.syncer.Box.Refuse(broken, []byte("x")); err != nil {
		t.Fatal(err)
	}
	taken, err := wt.syncer.TakeRefused()
	if err == nil || len(taken) != 1 || taken[0].ID != id {
		t.Fatalf("want the readable one taken and the other reported, got %+v, %v", taken, err)
	}
}

// Another process moves the ref while a write is between its freshness check
// and its queueing, or has moved it just before and refuses this tree's waiting
// write in between. The write never saw ada's version, so it must lose to it.
func TestARefThatMovesDuringAWriteIsNotOverwritten(t *testing.T) {
	for name, tc := range map[string]struct{ waiting, movedBefore bool }{
		"a refusal":                    {waiting: true},
		"a refusal, fetched before":    {waiting: true, movedBefore: true},
		"a fetch, with nothing queued": {},
	} {
		t.Run(name, func(t *testing.T) {
			_, wt, id, remote := twoTrees(t)
			if tc.waiting {
				setGoal(t, wt, id, "bob's first")
			}
			if tc.movedBefore {
				elsewhere(t, remote, id)
				if err := wt.syncer.Repo.Fetch(); err != nil {
					t.Fatal(err)
				}
			}
			other := refsync.New(wt.store, "origin", "bob")
			if _, err := wt.store.Mutate(id, func(tk *ticket.Ticket) error {
				if !tc.movedBefore {
					elsewhere(t, remote, id)
				}
				if !tc.waiting {
					if err := other.Repo.Fetch(); err != nil {
						t.Fatal(err)
					}
				}
				got, err := other.Flush()
				if err != nil || (len(got) == 1) != tc.waiting {
					t.Fatalf("the send beside the write: %+v, %v", got, err)
				}
				return tk.Doc().SetScalar(ticket.FieldGoal, "bob's second")
			}); err != nil {
				t.Fatal(err)
			}
			got, err := wt.syncer.Flush()
			if err != nil || len(got) != 1 || got[0].Outcome != outbox.Rejected {
				t.Fatalf("want the write refused, got %+v, %v", got, err)
			}
			if now := onRemote(t, remote, id); !strings.Contains(now, "ada's context") {
				t.Errorf("ada's change is gone:\n%s", now)
			}
			if wt.syncer.Box.Refused(id) == "" {
				t.Error("the refusal is not on record")
			}
		})
	}
}

// The ref holds an earlier write of this tree, so the entry is pushed a second
// time, and that push is refused as well. By a teammate who wrote in between it is
// on file; by the server it stays queued and goes out once the server lets it.
func TestAnEntryRefusedAtItsSecondPushIsJudgedAgain(t *testing.T) {
	for _, op := range []outbox.Op{outbox.OpWrite, outbox.OpDelete} {
		for _, by := range []string{"a teammate", "the server"} {
			t.Run(string(op)+" "+by, func(t *testing.T) {
				main, wt, id, remote := twoTrees(t)
				ref := gitref.RefName(id)
				old, err := wt.syncer.Repo.SHA(id)
				if err != nil {
					t.Fatal(err)
				}
				// ada's commit is on the remote, and not on the ref yet.
				setGoal(t, main, id, "ada's")
				flushSent(t, main)
				adas, err := main.syncer.Repo.SHA(id)
				if err != nil {
					t.Fatal(err)
				}
				run(t, remote, "git", "update-ref", ref, old)
				rewindRef(t, wt, id, old)

				setGoal(t, wt, id, "bob's first")
				flushSent(t, wt)
				rewindRef(t, wt, id, old) // the lease of what follows is stale
				if op == outbox.OpWrite {
					setGoal(t, wt, id, "bob's second")
				} else if err := wt.syncer.RecordDelete(id); err != nil {
					t.Fatal(err)
				}
				// A stale lease never reaches the server, so the hook sees the
				// second push only.
				script := "#!/bin/sh\nexit 1\n"
				if by == "a teammate" {
					script = "#!/bin/sh\nunset GIT_QUARANTINE_PATH\ngit update-ref " + ref + " " + adas + "\n"
				}
				hook := filepath.Join(remote, "hooks", "pre-receive")
				if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(hook, []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
				got, err := wt.syncer.Flush()
				if by == "a teammate" {
					// Judged at once: what the teammate put there is read again.
					if err != nil || len(got) != 1 || got[0].Outcome != outbox.Rejected || len(wt.syncer.LostRaces()) != 1 {
						t.Fatalf("want it refused and on file, got %+v, %v", got, err)
					}
					return
				}
				if err != nil || len(got) != 1 || got[0].Outcome != outbox.Failed {
					t.Fatalf("want it reported as not sent, got %+v, %v", got, err)
				}
				if !strings.Contains(got[0].Err.Error(), "hook declined") {
					t.Errorf("the reason is not told: %v", got[0].Err)
				}
				if _, ok := wt.syncer.Pending(id); !ok {
					t.Fatal("it left the queue")
				}

				if err := os.Remove(hook); err != nil {
					t.Fatal(err)
				}
				flushSent(t, wt)
				if n := len(wt.syncer.LostRaces()); n != 0 {
					t.Errorf("%d on file, want none", n)
				}
			})
		}
	}
}

// A delete that a newer write replaced leaves that write as it is queued, lease
// included: nothing was deleted, so "no ref" is not what it builds on.
func TestASupersededDeleteLeavesTheNewerWriteAlone(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	old, err := wt.syncer.Repo.SHA(id)
	if err != nil {
		t.Fatal(err)
	}
	setGoal(t, wt, id, "first")
	flushSent(t, wt)
	rewindRef(t, wt, id, old)
	if err := wt.syncer.RecordDelete(id); err != nil {
		t.Fatal(err)
	}
	setGoal(t, wt, id, "newer")
	if err := refsync.DeleteForTest(wt.syncer, id, old); !errors.Is(err, outbox.ErrSuperseded) {
		t.Fatalf("want superseded, got %v", err)
	}
	if e, ok := wt.syncer.Pending(id); !ok || e.Lease != old || !strings.Contains(e.Content, "newer") {
		t.Fatalf("the newer write changed: %+v", e)
	}
	flushSent(t, wt)
	if !strings.Contains(onRemote(t, remote, id), "newer") {
		t.Error("the newer write did not arrive")
	}
}
