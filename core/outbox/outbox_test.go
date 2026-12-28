package outbox_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
)

// fakeSender answers per ticket, so a test can stage exactly the case it is
// about — a lost race on one ticket, no network on another — without a remote.
type fakeSender struct {
	err   map[string]error
	wrote []string
	seen  map[string]string // id -> lease it was pushed with
}

func newFake() *fakeSender {
	return &fakeSender{err: map[string]error{}, seen: map[string]string{}}
}

func (f *fakeSender) Write(id string, content []byte, lease string) (string, error) {
	f.seen[id] = lease
	if err := f.err[id]; err != nil {
		return "", err
	}
	f.wrote = append(f.wrote, id+":"+string(content))
	return "sha-" + id, nil
}

func (f *fakeSender) Delete(id, lease string) error {
	f.seen[id] = lease
	if err := f.err[id]; err != nil {
		return err
	}
	f.wrote = append(f.wrote, id+":deleted")
	return nil
}

func (f *fakeSender) WriteMilestone(name, file string, content []byte, lease string) (string, error) {
	f.seen[name] = lease
	if err := f.err[name]; err != nil {
		return "", err
	}
	f.wrote = append(f.wrote, "milestone/"+name+"/"+file+":"+string(content))
	return "sha-" + name, nil
}

func (f *fakeSender) WriteEpic(name string, content []byte, lease string) (string, error) {
	f.seen[name] = lease
	if err := f.err[name]; err != nil {
		return "", err
	}
	f.wrote = append(f.wrote, "epic/"+name+":"+string(content))
	return "sha-" + name, nil
}

func (f *fakeSender) WriteRoad(name string, content []byte, lease string) (string, error) {
	f.seen[name] = lease
	if err := f.err[name]; err != nil {
		return "", err
	}
	f.wrote = append(f.wrote, "road/"+name+":"+string(content))
	return "sha-" + name, nil
}

func box(t *testing.T) *outbox.Box {
	t.Helper()
	return &outbox.Box{Dir: filepath.Join(t.TempDir(), "outbox")}
}

func TestAWriteWaitsUntilItIsSent(t *testing.T) {
	b := box(t)
	if err := b.Queue("01AAA", outbox.OpWrite, []byte("ticket bytes"), "lease-1", "ada"); err != nil {
		t.Fatalf("queue: %v", err)
	}
	e, ok := b.Pending("01AAA")
	if !ok {
		t.Fatal("the queued write is not pending")
	}
	if e.Lease != "lease-1" || e.Content != "ticket bytes" || e.By != "ada" {
		t.Errorf("entry came back changed: %+v", e)
	}
	if e.Ref != "refs/jaira/tickets/01AAA" {
		t.Errorf("ref name is %q", e.Ref)
	}

	f := newFake()
	res, err := b.Flush(f)
	if err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(res) != 1 || res[0].Outcome != outbox.Sent {
		t.Fatalf("want one sent, got %+v", res)
	}
	if _, ok := b.Pending("01AAA"); ok {
		t.Error("a sent write is still queued")
	}
}

// A second local write while the first is unsent must keep the lease the remote
// confirmed. Taking the newer write's lease would compare the remote against a
// SHA it has never seen, and the push would be refused for the wrong reason.
func TestSupersedingAWriteKeepsTheConfirmedLease(t *testing.T) {
	b := box(t)
	if err := b.Queue("01AAA", outbox.OpWrite, []byte("first"), "lease-remote", "ada"); err != nil {
		t.Fatalf("queue: %v", err)
	}
	first, _ := b.Pending("01AAA")
	if err := b.Queue("01AAA", outbox.OpWrite, []byte("second"), "lease-local", "ada"); err != nil {
		t.Fatalf("re-queue: %v", err)
	}
	e, _ := b.Pending("01AAA")
	if e.Lease != "lease-remote" {
		t.Errorf("lease became %q, want the confirmed one", e.Lease)
	}
	if e.Content != "second" {
		t.Errorf("content is %q, want the newer bytes", e.Content)
	}
	if !e.QueuedAt.Equal(first.QueuedAt) {
		t.Error("superseding restarted the wait; the write has been waiting since the first one")
	}

	f := newFake()
	if _, err := b.Flush(f); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if f.seen["01AAA"] != "lease-remote" {
		t.Errorf("pushed with lease %q", f.seen["01AAA"])
	}
	if len(f.wrote) != 1 || !strings.HasSuffix(f.wrote[0], ":second") {
		t.Errorf("sent %v, want only the newer bytes once", f.wrote)
	}
}

// No network stops the flush where it stands. Walking the rest of the queue
// would make an unrelated command wait for one timeout per ticket.
func TestNoNetworkStopsTheFlushAndKeepsEverything(t *testing.T) {
	b := box(t)
	for _, id := range []string{"01AAA", "01BBB", "01CCC"} {
		if err := b.Queue(id, outbox.OpWrite, []byte(id), "lease", "ada"); err != nil {
			t.Fatalf("queue %s: %v", id, err)
		}
	}
	f := newFake()
	f.err["01BBB"] = fmt.Errorf("%w: could not resolve host", gitref.ErrOffline)

	res, err := b.Flush(f)
	if err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("flush did not stop at the unreachable remote: %+v", res)
	}
	if res[1].Outcome != outbox.Unsent {
		t.Errorf("second entry is %q, want unsent", res[1].Outcome)
	}
	if _, ok := b.Pending("01BBB"); !ok {
		t.Error("an unsent write was dropped")
	}
	if _, ok := b.Pending("01CCC"); !ok {
		t.Error("a write the flush never reached was dropped")
	}
	if _, ok := b.Pending("01AAA"); ok {
		t.Error("the write that did go through is still queued")
	}
}

// A lost race is about one ticket and stops nothing. A refused write stays
// queued for its caller to merge; a refused delete goes.
func TestALostRaceKeepsTheWriteDropsTheDeleteAndCarriesOn(t *testing.T) {
	b := box(t)
	for _, id := range []string{"01AAA", "01BBB"} {
		if err := b.Queue(id, outbox.OpWrite, []byte(id), "lease", "ada"); err != nil {
			t.Fatalf("queue %s: %v", id, err)
		}
	}
	f := newFake()
	f.err["01AAA"] = fmt.Errorf("%w: stale info", gitref.ErrRaceLost)

	res, err := b.Flush(f)
	if err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("want both entries attempted, got %+v", res)
	}
	if res[0].Outcome != outbox.Rejected || !errors.Is(res[0].Err, gitref.ErrRaceLost) {
		t.Errorf("first entry is %+v, want rejected as a lost race", res[0])
	}
	if _, ok := b.Pending("01AAA"); !ok {
		t.Error("a refused write is gone before anything merged it")
	}
	if res[1].Outcome != outbox.Sent {
		t.Errorf("second entry is %q; one ticket's race must not stop the queue", res[1].Outcome)
	}
}

func TestARefusedDeleteIsDropped(t *testing.T) {
	b := box(t)
	if err := b.Queue("01AAA", outbox.OpDelete, nil, "lease", "ada"); err != nil {
		t.Fatal(err)
	}
	f := newFake()
	f.err["01AAA"] = fmt.Errorf("%w: stale info", gitref.ErrRaceLost)
	if _, err := b.Flush(f); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.Pending("01AAA"); ok {
		t.Error("a refused delete stays queued and would lose again")
	}
}

// An unknown git failure keeps the write. Discarding on an error nobody has
// classified is the only outcome that actually loses work.
func TestAnUnknownFailureKeepsTheWrite(t *testing.T) {
	b := box(t)
	if err := b.Queue("01AAA", outbox.OpWrite, []byte("x"), "lease", "ada"); err != nil {
		t.Fatalf("queue: %v", err)
	}
	f := newFake()
	f.err["01AAA"] = errors.New("git: something nobody classified")

	res, err := b.Flush(f)
	if err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(res) != 1 || res[0].Outcome != outbox.Failed {
		t.Fatalf("want one failed, got %+v", res)
	}
	if _, ok := b.Pending("01AAA"); !ok {
		t.Error("an unclassified failure discarded the write")
	}
}

func TestADeleteIsQueuedLikeAWrite(t *testing.T) {
	b := box(t)
	if err := b.Queue("01AAA", outbox.OpDelete, nil, "lease", "ada"); err != nil {
		t.Fatalf("queue: %v", err)
	}
	f := newFake()
	if _, err := b.Flush(f); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(f.wrote) != 1 || f.wrote[0] != "01AAA:deleted" {
		t.Errorf("sent %v", f.wrote)
	}
}

func TestListIsOldestFirstAndEmptyBoxIsNotAnError(t *testing.T) {
	b := box(t)
	got, err := b.List()
	if err != nil || got != nil {
		t.Fatalf("empty box: %v %v", got, err)
	}
	for _, id := range []string{"01CCC", "01AAA"} {
		if err := b.Queue(id, outbox.OpWrite, []byte(id), "lease", "ada"); err != nil {
			t.Fatalf("queue %s: %v", id, err)
		}
	}
	got, err = b.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 entries, got %d", len(got))
	}
	if got[0].QueuedAt.After(got[1].QueuedAt) {
		t.Errorf("newest first: %s queued %s before %s queued %s",
			got[0].ID, got[0].QueuedAt, got[1].ID, got[1].QueuedAt)
	}
	// Two writes filed in the same instant fall back to the id, so the order
	// is total rather than dependent on clock resolution.
	if got[0].QueuedAt.Equal(got[1].QueuedAt) && got[0].ID > got[1].ID {
		t.Errorf("same instant, ids out of order: %s before %s", got[0].ID, got[1].ID)
	}
}

// The case the decision was made for, end to end against real git: a write made
// while the remote is unreachable waits, and goes through unchanged once there
// is a route again.
func TestAnOfflineWriteArrivesWhenTheNetworkIsBack(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	bare := filepath.Join(root, "board.git")
	run(t, root, "git", "init", "--bare", "--quiet", bare)
	clone := filepath.Join(root, "ada")
	run(t, root, "git", "clone", "--quiet", bare, clone)

	repo := &gitref.Repo{Dir: clone, Remote: "origin", AuthorName: "ada", AuthorEmail: "ada@example.test"}
	b := box(t)

	// Offline: port 1 on the loopback refuses at once, so the test covers the
	// unreachable-remote case without waiting for a real network timeout.
	run(t, clone, "git", "remote", "set-url", "origin", "https://127.0.0.1:1/board.git")
	const content = "---\nid: 01AAA\nassignee: ada\n---\n\n# claimed offline\n"
	if _, err := repo.Write("01AAA", []byte(content), ""); !errors.Is(err, gitref.ErrOffline) {
		t.Fatalf("want ErrOffline while offline, got %v", err)
	}
	if err := b.Queue("01AAA", outbox.OpWrite, []byte(content), "", "ada"); err != nil {
		t.Fatalf("queue: %v", err)
	}
	res, err := b.Flush(repo)
	if err != nil {
		t.Fatalf("flush while offline: %v", err)
	}
	if len(res) != 1 || res[0].Outcome != outbox.Unsent {
		t.Fatalf("want unsent while offline, got %+v", res)
	}

	// The network comes back.
	run(t, clone, "git", "remote", "set-url", "origin", bare)
	res, err = b.Flush(repo)
	if err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(res) != 1 || res[0].Outcome != outbox.Sent {
		t.Fatalf("want sent once the remote is reachable, got %+v", res)
	}
	if _, ok := b.Pending("01AAA"); ok {
		t.Error("the write is still queued after being sent")
	}
	got, _, err := repo.Read("01AAA")
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(got) != content {
		t.Errorf("the ticket arrived changed:\n%q", got)
	}
}

func run(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.test",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.test",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
}

// An older build filed a ticket's pending write flat in the outbox directory,
// without a kind. That entry is still read, so upgrading does not strand it —
// but once this build queues the same ticket again, the flat file has to go.
// Left behind, List hands the flush two entries for one ticket: the stale
// content goes out first, and the newer write then carries a lease the remote
// no longer has.
func TestQueueSupersedesTheEntryAnOlderBuildLeft(t *testing.T) {
	b := box(t)
	id := "01HQ0000000000000000000001"
	legacy := filepath.Join(b.Dir, id+".json")
	if err := os.MkdirAll(b.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	old := fmt.Sprintf(`{"id":%q,"op":"write","ref":%q,"lease":"old-sha","content":"stale","queued-at":"2020-01-01T00:00:00Z","updated-at":"2020-01-01T00:00:00Z"}`,
		id, gitref.RefName(id))
	if err := os.WriteFile(legacy, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := b.Queue(id, outbox.OpWrite, []byte("fresh"), "ignored", "tester"); err != nil {
		t.Fatal(err)
	}

	list, err := b.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("want one pending entry for %s, got %d: %+v", id, len(list), list)
	}
	if list[0].Content != "fresh" {
		t.Errorf("pending content = %q, want the newer bytes", list[0].Content)
	}
	// The lease is the remote's, not ours, so it survives being superseded.
	if list[0].Lease != "old-sha" {
		t.Errorf("lease = %q, want the one the older entry carried", list[0].Lease)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Errorf("flat entry still on disk at %s", legacy)
	}
}

// A milestone entry names the file its ref carries; one an older build queued
// has none, and goes out under <key>.md as it always did.
func TestAMilestoneIsSentUnderItsFileName(t *testing.T) {
	b := box(t)
	if err := b.QueueMilestone("ABC123", "backend-ABC123.md", outbox.OpWrite, []byte("new"), "", "ada"); err != nil {
		t.Fatalf("queue: %v", err)
	}
	old := filepath.Join(b.Dir, "milestones", "q4.json")
	if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte(`{"id":"q4","op":"write","ref":"refs/jaira/milestones/q4","kind":"milestones","lease":"","content":"old"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	f := newFake()
	if _, err := b.Flush(f); err != nil {
		t.Fatalf("flush: %v", err)
	}
	sort.Strings(f.wrote)
	want := []string{"milestone/ABC123/backend-ABC123.md:new", "milestone/q4/q4.md:old"}
	if !slices.Equal(f.wrote, want) {
		t.Errorf("sent %v, want %v", f.wrote, want)
	}
}

// An older build lists the flat level and the tickets/ and milestones/
// folders and nothing else, and files what it finds under <key>.md. A write
// this build queued under a milestone's ID must be in none of them, or that
// build flushes it as a ghost milestone named after the ID.
func TestAnIDKeyedMilestoneIsOutOfSightOfAnOlderBuild(t *testing.T) {
	b := box(t)
	if err := b.QueueMilestone("ABC123", "backend-ABC123.md", outbox.OpWrite, []byte("new"), "", "ada"); err != nil {
		t.Fatalf("queue: %v", err)
	}
	for _, dir := range []string{b.Dir, filepath.Join(b.Dir, "tickets"), filepath.Join(b.Dir, "milestones")} {
		des, _ := os.ReadDir(dir)
		for _, de := range des {
			if !de.IsDir() {
				t.Errorf("older build would list %s", filepath.Join(dir, de.Name()))
			}
		}
	}
	if e := mustList(t, b); len(e) != 1 || e[0].ID != "ABC123" {
		t.Errorf("this build lists %v, want the one ABC123 entry", e)
	}
}

func mustList(t *testing.T, b *outbox.Box) []outbox.Entry {
	t.Helper()
	l, err := b.List()
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// A road is queued and sent like an epic: it has no file on disk, so the
// queue is the only copy of an edit made offline, and a lost race keeps it.
func TestARoadIsQueuedSentAndKeptOnARace(t *testing.T) {
	b := box(t)
	if err := b.QueueRoad("auth-rollout", []byte("new"), "", "ada"); err != nil {
		t.Fatalf("queue: %v", err)
	}
	if e, ok := b.PendingRoad("auth-rollout"); !ok || e.Ref != "refs/jaira/roads/auth-rollout" {
		t.Fatalf("PendingRoad = %+v, %v; want the queued road on its ref", e, ok)
	}
	f := newFake()
	f.err["auth-rollout"] = gitref.ErrRaceLost
	res, err := b.Flush(f)
	if err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(res) != 1 || res[0].Outcome != outbox.Rejected {
		t.Fatalf("flush results = %+v; want one Rejected", res)
	}
	if _, ok := b.PendingRoad("auth-rollout"); !ok {
		t.Fatal("a lost race dropped the road; it must stay queued until it is merged")
	}
	delete(f.err, "auth-rollout")
	if _, err := b.Flush(f); err != nil {
		t.Fatalf("second flush: %v", err)
	}
	if !slices.Equal(f.wrote, []string{"road/auth-rollout:new"}) {
		t.Errorf("sent %v; want the road once", f.wrote)
	}
	if _, ok := b.PendingRoad("auth-rollout"); ok {
		t.Error("a sent road is still queued")
	}
}

// The case the ticket was filed for, end to end: a ref lock another git process
// holds for a moment — longer than git's own 100 ms — while a flush pushes. The
// write is sent and leaves the queue, and the next write, leased on the local
// ref, goes through instead of losing against the first one. Before, the flush
// reported Failed, kept the entry, and its next round lost against itself.
func TestABrieflyLockedLocalRefNeitherFailsTheFlushNorTheNextWrite(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	bare := filepath.Join(root, "board.git")
	run(t, root, "git", "init", "--bare", "--quiet", bare)
	clone := filepath.Join(root, "ada")
	run(t, root, "git", "clone", "--quiet", bare, clone)
	repo := &gitref.Repo{Dir: clone, Remote: "origin", AuthorName: "ada", AuthorEmail: "ada@example.test"}
	b := box(t)
	ref := gitref.RefName("01AAA")

	lock := filepath.Join(clone, ".git", filepath.FromSlash(ref)+".lock")
	if err := os.MkdirAll(filepath.Dir(lock), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	released := make(chan struct{})
	go func() {
		defer close(released)
		for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(2 * time.Millisecond) {
			if _, err := os.Stat(filepath.Join(bare, filepath.FromSlash(ref))); err == nil {
				break
			}
		}
		time.Sleep(300 * time.Millisecond)
		_ = os.Remove(lock)
	}()

	if err := b.Queue("01AAA", outbox.OpWrite, []byte("---\nid: 01AAA\n---\n\n# v1\n"), "", "ada"); err != nil {
		t.Fatal(err)
	}
	res, err := b.Flush(repo)
	<-released
	if err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(res) != 1 || res[0].Outcome != outbox.Sent {
		t.Fatalf("want one sent, got %+v", res)
	}
	if left := mustList(t, b); len(left) != 0 {
		t.Fatalf("a sent write is still queued: %+v", left)
	}

	lease, err := repo.SHA("01AAA")
	if err != nil {
		t.Fatalf("local ref: %v", err)
	}
	if err := b.Queue("01AAA", outbox.OpWrite, []byte("---\nid: 01AAA\n---\n\n# v2\n"), lease, "ada"); err != nil {
		t.Fatal(err)
	}
	res, err = b.Flush(repo)
	if err != nil {
		t.Fatalf("second flush: %v", err)
	}
	if len(res) != 1 || res[0].Outcome != outbox.Sent {
		t.Fatalf("the next write lost against the first: %+v", res)
	}
}

// The states a ticket file has been in move with a taken-over outbox: without
// them a write from before the takeover would count as somebody else's.
func TestAdoptTakesThePastStatesOver(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	old, box := &outbox.Box{Dir: filepath.Join(from, "outbox")}, &outbox.Box{Dir: filepath.Join(to, "outbox")}
	if err := old.Remember("A", []byte("two"), []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := box.Remember("A", []byte("four"), []byte("three")); err != nil {
		t.Fatal(err)
	}
	if !old.Past("A", []byte("one")) {
		t.Fatal("the old outbox does not know its own state")
	}
	if err := outbox.Adopt(from, to, nil); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"one", "three"} {
		if !box.Past("A", []byte(s)) {
			t.Errorf("state %q is forgotten", s)
		}
	}
}
