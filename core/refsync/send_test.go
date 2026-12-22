package refsync_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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

// Two trees write the ticket from the same state. The second is told once, by
// name; repeating it before the other version is in the file is refused, and
// after TakeRefused it lands on top of that version, not over it.
func TestAConflictBetweenTwoTreesIsToldOnceAndRepeatingLosesNothing(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	setGoal(t, wt, id, "bob's")
	if _, err := main.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldContext, "ada's context")
	}); err != nil {
		t.Fatal(err)
	}
	flushSent(t, main)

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
		if got, err := main.syncer.FlushAll(); err != nil || len(got) != 1 || got[0].Outcome != outbox.Unsent {
			t.Fatalf("still offline: %+v, %v", got, err)
		}
		run(t, wt.dir, "git", "remote", "set-url", "origin", remote)
		if removed {
			run(t, main.dir, "git", "worktree", "remove", "--force", wt.dir)
		}
		got, err = main.syncer.FlushAll()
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
