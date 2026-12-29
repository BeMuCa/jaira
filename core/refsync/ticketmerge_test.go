package refsync_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

const sharedBody = "# shared\n\n## Notes\n- one\n"

// bothHold is two clones that both have the ticket as a file, sent and current.
func bothHold(t *testing.T) (ada, grace side, id, remote string) {
	t.Helper()
	ada, grace, remote = twoSides(t)
	id = create(t, ada, "shared")
	write(t, ada, id, func(tk *ticket.Ticket) error {
		tk.Doc().SetBody(sharedBody)
		return nil
	})
	sent(t, ada)
	// A write leaves the file as it is; the next code commit brings it up.
	gitPull(t, ada, id)
	gitPull(t, grace, id)
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	return ada, grace, id, remote
}

// gitPull brings the ref's file into s's working tree without fetching into
// s's refs first, the way 'git pull' of a teammate's branch does.
func gitPull(t *testing.T, s side, id string) {
	t.Helper()
	probe := *s.syncer.Repo
	run(t, s.dir, "git", "fetch", "--quiet", probe.Remote, "refs/jaira/tickets/"+id)
	body := run(t, s.dir, "git", "show", "FETCH_HEAD:"+id+".md")
	if err := os.WriteFile(filepath.Join(s.store.TicketsDir(), id+"-shared.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, s side, id string, fn func(*ticket.Ticket) error) {
	t.Helper()
	if _, err := s.store.Mutate(id, fn); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func setField(t *testing.T, s side, id, key, val string) {
	t.Helper()
	write(t, s, id, func(tk *ticket.Ticket) error { return tk.Doc().SetScalar(key, val) })
}

// offChain takes a queued write off the local ref, as one queued by a jaira from
// before that ref existed: a refusal is then merged in the file instead.
func offChain(t *testing.T, s side, id string) {
	t.Helper()
	l := local(t, s, id)
	if err := s.syncer.Repo.DropLocal(id, l); err != nil {
		t.Fatal(err)
	}
	asOlderBuild(t, s, id)
}

// newestText is the newest state of the ticket in s's clone, sent or not.
func newestText(t *testing.T, s side, id string) string {
	t.Helper()
	b, err := s.syncer.Repo.ReadAt(id, local(t, s, id).Newest())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// asOlderBuild puts the queued write into the ticket file, where a jaira from
// before writes went onto the ref alone left it.
func asOlderBuild(t *testing.T, s side, id string) {
	t.Helper()
	e, ok := s.syncer.Pending(id)
	paths, _ := filepath.Glob(filepath.Join(s.store.TicketsDir(), id+"*.md"))
	if !ok || e.Op != outbox.OpWrite || len(paths) != 1 {
		return
	}
	content := e.Content
	if old, err := os.ReadFile(paths[0]); err != nil {
		t.Fatal(err)
	} else if strings.Contains(string(old), "\r\n") {
		content = strings.ReplaceAll(content, "\n", "\r\n")
	}
	if err := os.WriteFile(paths[0], []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func flush(t *testing.T, s side) []refsync.Report {
	t.Helper()
	r, err := s.syncer.Flush()
	if err != nil {
		t.Fatalf("flush: %v", err)
	}
	return r
}

func one(t *testing.T, s side) refsync.Report {
	t.Helper()
	r := flush(t, s)
	if len(r) != 1 {
		t.Fatalf("want one report, got %+v", r)
	}
	return r[0]
}

func sent(t *testing.T, s side) {
	t.Helper()
	if r := one(t, s); r.Outcome != outbox.Sent {
		t.Fatalf("want sent, got %s %v", r.Outcome, r.Err)
	}
}

func fileOf(t *testing.T, s side, id string) string {
	t.Helper()
	paths, _ := filepath.Glob(filepath.Join(s.store.TicketsDir(), id+"*.md"))
	if len(paths) != 1 {
		t.Fatalf("files for %s: %v", id, paths)
	}
	b, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// remoteOf is what the remote itself holds, not any clone's ref.
func remoteOf(t *testing.T, remote, id string) string {
	t.Helper()
	return run(t, remote, "git", "show", "refs/jaira/tickets/"+id+":"+id+".md")
}

func has(t *testing.T, what, doc string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(doc, w) {
			t.Errorf("%s lacks %q:\n%s", what, w, doc)
		}
	}
}

// The ticket's own three steps.
func TestAWriteAfterARejectedPushKeepsTheTeammatesField(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	setField(t, grace, id, "context", "TEAM")
	sent(t, grace)

	setField(t, ada, id, "goal", "X")
	offChain(t, ada, id)
	r := one(t, ada)
	if !r.Merged || len(r.Fields) != 0 {
		t.Fatalf("want a clean merge, got %+v", r)
	}
	has(t, "ada's file", fileOf(t, ada, id), "context: TEAM", "goal: X")

	setField(t, ada, id, "goal", "Y")
	sent(t, ada)
	has(t, "the remote", remoteOf(t, remote, id), "context: TEAM", "goal: Y")
}

func TestTheMergeBaseIsRightAfterSeveralCommits(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	for _, kv := range [][2]string{{"context", "one"}, {"context", "two"}, {"question", "why"}} {
		setField(t, grace, id, kv[0], kv[1])
		sent(t, grace)
	}
	setField(t, ada, id, "goal", "X")
	offChain(t, ada, id)
	if r := one(t, ada); !r.Merged || len(r.Fields) != 0 {
		t.Fatalf("want a clean merge, got %+v", r)
	}
	sent(t, ada)
	has(t, "the remote", remoteOf(t, remote, id), "context: two", "question: why", "goal: X")
}

func TestAFieldBothChangedIsHeldUntilResolved(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	setField(t, grace, id, "goal", "THEIRS")
	sent(t, grace)

	setField(t, ada, id, "goal", "OURS")
	r := one(t, ada)
	if r.Outcome != outbox.Held || !slices.Equal(r.Fields, []string{"goal"}) {
		t.Fatalf("want held on goal, got %+v", r)
	}
	has(t, "ada's file", fileOf(t, ada, id), "goal: OURS", "conflict-theirs-goal: THEIRS")

	// A later write does not get it out, and the ref moving again does not
	// lock the ticket.
	setField(t, grace, id, "question", "still there?")
	sent(t, grace)
	setField(t, ada, id, "context", "more")
	if r := one(t, ada); r.Outcome != outbox.Held {
		t.Fatalf("want held, got %+v", r)
	}
	has(t, "the remote", remoteOf(t, remote, id), "goal: THEIRS")

	resolve(t, ada, id)
	if r := one(t, ada); !r.Merged || len(r.Fields) != 0 {
		t.Fatalf("want a clean merge, got %+v", r)
	}
	sent(t, ada)
	has(t, "the remote", remoteOf(t, remote, id), "goal: OURS", "context: more", "question:")
	if got := remoteOf(t, remote, id); strings.Contains(got, "conflict") {
		t.Errorf("conflict marks reached the remote:\n%s", got)
	}
}

// resolve takes ours, as 'jaira resolve --take-ours' does.
func resolve(t *testing.T, s side, id string) {
	t.Helper()
	write(t, s, id, func(tk *ticket.Ticket) error {
		fields, _ := tk.Doc().List("merge-conflicts")
		for _, f := range fields {
			if err := tk.Doc().Remove("conflict-theirs-" + f); err != nil {
				return err
			}
		}
		return tk.Doc().Remove("merge-conflicts")
	})
}

func TestABodyBothChangedIsHeldWithBoth(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	body := func(line string) func(*ticket.Ticket) error {
		return func(tk *ticket.Ticket) error {
			tk.Doc().SetBody(sharedBody + line)
			return nil
		}
	}
	write(t, grace, id, body("- grace's note\n"))
	sent(t, grace)
	write(t, ada, id, body("- ada's note\n"))
	r := one(t, ada)
	if r.Outcome != outbox.Held || !slices.Equal(r.Fields, []string{"body"}) {
		t.Fatalf("want held on body, got %+v", r)
	}
	tk, err := ada.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	theirs, _, _ := tk.Doc().Scalar("conflict-theirs-body")
	has(t, "their body", theirs, "- grace's note")
	has(t, "our body", tk.Doc().Body(), "- ada's note")
	has(t, "the remote", remoteOf(t, remote, id), "- grace's note")
}

// A fetch between the file being read and the write being recorded must not
// move the lease onto a state the file never held.
func TestAFetchDuringAWriteDoesNotMoveTheLease(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	write(t, ada, id, func(tk *ticket.Ticket) error {
		setField(t, grace, id, "context", "TEAM")
		sent(t, grace)
		if err := ada.syncer.Repo.Fetch(); err != nil {
			t.Fatal(err)
		}
		return tk.Doc().SetScalar("goal", "X")
	})
	sent(t, ada)
	has(t, "the remote", remoteOf(t, remote, id), "context: TEAM", "goal: X")
}

func TestATeammatesSlowClockDoesNotMakeAnOldFileCurrent(t *testing.T) {
	ada, grace, id, _ := bothHold(t)
	content, lease, err := grace.syncer.Repo.Read(id)
	if err != nil {
		t.Fatal(err)
	}
	slow := strings.ReplaceAll(olderStamp(string(content)), "# shared", "# shared, as grace has it")
	if _, err := grace.syncer.Repo.Write(id, []byte(slow), lease); err != nil {
		t.Fatal(err)
	}
	if err := ada.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	if _, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar("goal", "X")
	}); err != nil {
		t.Fatal(err)
	}
	// Written on the ref's state, not on the file it has moved past.
	has(t, "the ref", newestText(t, ada, id), "goal: X", "# shared, as grace has it")
}

func TestAWriteOnAFileThatCameByGitPullIsSent(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	setField(t, grace, id, "context", "TEAM")
	sent(t, grace)
	gitPull(t, ada, id)
	setField(t, ada, id, "goal", "X")
	sent(t, ada) // written on the very state the ref holds: nothing to merge
	has(t, "the remote", remoteOf(t, remote, id), "context: TEAM", "goal: X")
}

// A board the old build left diverged: the ref is fetched, the file is newer
// and was never on it. No base is known, so differing text is a conflict.
func TestADivergedFileIsNotPushedOverTheRef(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	setField(t, grace, id, "goal", "TEAM")
	sent(t, grace)
	if err := ada.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	diverged := strings.Replace(fileOf(t, ada, id), "updated-at:", "goal: MINE\nupdated-at: 2999-01-01T00:00:00Z\nx-old:", 1)
	paths, _ := filepath.Glob(filepath.Join(ada.store.TicketsDir(), id+"*.md"))
	if err := os.WriteFile(paths[0], []byte(diverged), 0o644); err != nil {
		t.Fatal(err)
	}
	setField(t, ada, id, "context", "more")
	if r := one(t, ada); r.Outcome != outbox.Held || !slices.Contains(r.Fields, "goal") {
		t.Fatalf("want held on goal, got %+v", r)
	}
	has(t, "the remote", remoteOf(t, remote, id), "goal: TEAM")
}

func TestADeleteTheRemoteRefusesLeavesTheTicket(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	setField(t, grace, id, "context", "TEAM")
	sent(t, grace)
	if _, err := ada.store.Delete(id); err != nil {
		t.Fatal(err)
	}
	if r := one(t, ada); r.Outcome != outbox.Rejected {
		t.Fatalf("want rejected, got %+v", r)
	}
	if _, ok := ada.syncer.Pending(id); ok {
		t.Error("the refused delete stayed queued")
	}
	has(t, "the remote", remoteOf(t, remote, id), "context: TEAM")
}

func TestAFiledTicketIsMergedWhereItLies(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	setField(t, grace, id, "goal", "THEIRS")
	sent(t, grace)
	setField(t, ada, id, "goal", "OURS")
	dst, err := ada.store.Logbook(id, "ada")
	if err != nil {
		t.Fatal(err)
	}
	r := one(t, ada)
	if r.Outcome != outbox.Held || r.Filed == "" {
		t.Fatalf("want a held filed ticket, got %+v", r)
	}
	b, _ := os.ReadFile(dst)
	has(t, "the logbook file", string(b), "conflict-theirs-goal: THEIRS")
	has(t, "the remote", remoteOf(t, remote, id), "goal: THEIRS")
}

func TestATicketTakenOffTheBoardIsSaidSo(t *testing.T) {
	ada, grace, id, _ := bothHold(t)
	lease, _ := grace.syncer.Repo.SHA(id)
	if err := grace.syncer.Repo.Delete(id, lease); err != nil {
		t.Fatal(err)
	}
	setField(t, ada, id, "goal", "X")
	r := one(t, ada)
	if !r.OffBoard {
		t.Fatalf("want gone, got %+v", r)
	}
	if _, ok := ada.syncer.Pending(id); ok {
		t.Error("the write stayed queued")
	}
	kept, err := os.ReadFile(r.Kept)
	if err != nil {
		t.Fatal(err)
	}
	has(t, "the kept version", string(kept), "goal: X")
}

func TestARefusalWithoutAMoveKeepsTheWrite(t *testing.T) {
	ada, _, id, remote := bothHold(t)
	hook := filepath.Join(remote, "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	setField(t, ada, id, "goal", "X")
	before := fileOf(t, ada, id)
	if r := one(t, ada); r.Outcome != outbox.Failed {
		t.Fatalf("want failed, got %+v", r)
	}
	if _, ok := ada.syncer.Pending(id); !ok {
		t.Error("the write was dropped")
	}
	if got := fileOf(t, ada, id); got != before {
		t.Errorf("the file changed:\n%s", got)
	}
}

func TestACRLFFileStaysCRLF(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	paths, _ := filepath.Glob(filepath.Join(ada.store.TicketsDir(), id+"*.md"))
	crlf := strings.ReplaceAll(fileOf(t, ada, id), "\n", "\r\n")
	if err := os.WriteFile(paths[0], []byte(crlf), 0o644); err != nil {
		t.Fatal(err)
	}
	setField(t, grace, id, "context", "TEAM")
	sent(t, grace)
	setField(t, ada, id, "goal", "X")
	offChain(t, ada, id)
	if r := one(t, ada); !r.Merged || len(r.Fields) != 0 {
		t.Fatalf("want a clean merge, got %+v", r)
	}
	got := fileOf(t, ada, id)
	if strings.Count(got, "\n") != strings.Count(got, "\r\n") {
		t.Errorf("mixed line endings: %q", got)
	}
	has(t, "ada's file", got, "context: TEAM", "goal: X")
	sent(t, ada)
	has(t, "the remote", remoteOf(t, remote, id), "context: TEAM", "goal: X")
}

func TestAChangedTitleKeepsTheFilesPath(t *testing.T) {
	ada, grace, id, _ := bothHold(t)
	setField(t, grace, id, "title", "renamed")
	sent(t, grace)
	setField(t, ada, id, "goal", "X")
	offChain(t, ada, id)
	one(t, ada)
	paths, _ := filepath.Glob(filepath.Join(ada.store.TicketsDir(), id+"*.md"))
	if len(paths) != 1 || !strings.HasSuffix(paths[0], "-shared.md") {
		t.Fatalf("files: %v", paths)
	}
	has(t, "ada's file", fileOf(t, ada, id), "title: renamed", "goal: X")
}

func TestNoFileOnThisBranch(t *testing.T) {
	for _, field := range []string{"context", "goal"} {
		t.Run(field, func(t *testing.T) {
			ada, grace, id, remote := bothHold(t)
			setField(t, grace, id, "goal", "THEIRS")
			sent(t, grace)
			setField(t, ada, id, field, "OURS")
			paths, _ := filepath.Glob(filepath.Join(ada.store.TicketsDir(), id+"*.md"))
			if err := os.Remove(paths[0]); err != nil {
				t.Fatal(err)
			}
			r := one(t, ada)
			paths, _ = filepath.Glob(filepath.Join(ada.store.TicketsDir(), id+"*.md"))
			if field == "context" {
				if r.Outcome != outbox.Sent || len(paths) != 0 {
					t.Fatalf("want it sent and no file made, got %+v %v", r, paths)
				}
				has(t, "the remote", remoteOf(t, remote, id), "context: OURS", "goal: THEIRS")
				return
			}
			if r.Outcome != outbox.Held || len(paths) != 1 {
				t.Fatalf("want held with a file to resolve, got %+v %v", r, paths)
			}
		})
	}
}

func TestAnUnreadableSideWritesNothing(t *testing.T) {
	ada, grace, id, _ := bothHold(t)
	lease, _ := grace.syncer.Repo.SHA(id)
	if _, err := grace.syncer.Repo.Write(id, []byte("not a ticket\n"), lease); err != nil {
		t.Fatal(err)
	}
	setField(t, ada, id, "goal", "X")
	before := fileOf(t, ada, id)
	e, _ := ada.syncer.Pending(id)
	if r := one(t, ada); r.Outcome != outbox.Failed {
		t.Fatalf("want failed, got %+v", r)
	}
	if now, ok := ada.syncer.Pending(id); !ok || now.Content != e.Content || now.Lease != e.Lease {
		t.Errorf("the entry changed: %+v", now)
	}
	if got := fileOf(t, ada, id); got != before {
		t.Errorf("the file changed:\n%s", got)
	}
}

// A flush killed after the file was written and before the entry was replaced
// merges again to the same result.
func TestAKilledFlushMergesAgainToTheSameFile(t *testing.T) {
	ada, grace, id, _ := bothHold(t)
	setField(t, grace, id, "goal", "THEIRS")
	sent(t, grace)
	setField(t, ada, id, "goal", "OURS")
	old, _ := ada.syncer.Pending(id)
	one(t, ada)
	merged := fileOf(t, ada, id)

	if err := ada.syncer.Box.Drop(id); err != nil {
		t.Fatal(err)
	}
	if err := ada.syncer.Box.QueueBased(id, []byte(old.Content), []byte(old.Base), old.Lease, old.Seen, old.By, false); err != nil {
		t.Fatal(err)
	}
	if r := one(t, ada); r.Outcome != outbox.Held {
		t.Fatalf("want held, got %+v", r)
	}
	if got := fileOf(t, ada, id); got != merged {
		t.Errorf("second merge differs:\n%s\nfirst:\n%s", got, merged)
	}
}

func TestTwoFlushesAtOnce(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	setField(t, grace, id, "context", "TEAM")
	sent(t, grace)
	setField(t, ada, id, "goal", "X")
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			// Two fetches at once can fail on a ref lock; nothing is lost by
			// it, the next flush below runs again.
			if _, err := ada.syncer.Flush(); err != nil {
				t.Logf("flush: %v", err)
			}
		})
	}
	wg.Wait()
	flush(t, ada)
	has(t, "the remote", remoteOf(t, remote, id), "context: TEAM", "goal: X")
}

func TestPullAndReleaseLeaveAQueuedWriteAlone(t *testing.T) {
	ada, _, id, _ := bothHold(t)
	setField(t, ada, id, "goal", "X")
	offChain(t, ada, id)
	if _, err := ada.syncer.Release(id, true); err == nil {
		t.Error("release over an unsent write")
	}
	paths, _ := filepath.Glob(filepath.Join(ada.store.TicketsDir(), id+"*.md"))
	if err := os.Remove(paths[0]); err != nil {
		t.Fatal(err)
	}
	// The unsent write comes back, not the ref's older state.
	if got, err := ada.syncer.Pull(id, true); err != nil || !got.Restored {
		t.Fatalf("pull: %+v %v", got, err)
	}
	has(t, "ada's file", fileOf(t, ada, id), "goal: X")
}

// unwritableOutbox makes the outbox folder sub of s unwritable until the
// returned repair runs; what waits there stays readable.
func unwritableOutbox(t *testing.T, s side, sub string) (repair func()) {
	t.Helper()
	return unwritable(t, filepath.Join(s.syncer.Box.Dir, sub))
}

// unwritable makes the folder q unwritable until the returned repair runs.
func unwritable(t *testing.T, q string) (repair func()) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("chmod does not make a folder unwritable here")
	}
	chmod := func(mode os.FileMode) {
		if err := os.Chmod(q, mode); err != nil {
			t.Fatal(err)
		}
	}
	chmod(0o555)
	t.Cleanup(func() { _ = os.Chmod(q, 0o755) })
	return func() { chmod(0o755) }
}

// entryIn is bothHold with ada's waiting write merged into grace's or held
// against it.
func entryIn(t *testing.T, state string) (ada, grace side, id string) {
	t.Helper()
	ada, grace, id, _ = bothHold(t)
	setField(t, grace, id, map[string]string{"merged": "context", "held": "goal"}[state], "TEAM")
	sent(t, grace)
	setField(t, ada, id, "goal", "MINE")
	if state == "merged" {
		offChain(t, ada, id)
	}
	if r := one(t, ada); state == "merged" && (!r.Merged || r.Outcome == outbox.Held) || state == "held" && r.Outcome != outbox.Held {
		t.Fatalf("%s: got %+v", state, r)
	}
	return ada, grace, id
}

// unqueued writes and wants the write saved but not queued: the queue's error,
// not a refusal.
func unqueued(t *testing.T, s side, id, val string) {
	t.Helper()
	_, err := s.store.Mutate(id, func(tk *ticket.Ticket) error { return tk.Doc().SetScalar("question", val) })
	var stale *refsync.StaleError
	if err == nil || errors.As(err, &stale) {
		t.Fatalf("write %q = %v; want the queue's error", val, err)
	}
	has(t, "the file", fileOf(t, s, id), "question: "+val)
}

// Our own unqueued write moves the file's stamp past a merged or held entry.
// That is no stranger's file: not to the next write, not to a new process and
// not to 'jaira pull'.
func TestAnUnqueuedWriteIsNotTakenForAStrangers(t *testing.T) {
	for _, state := range []string{"merged", "held"} {
		for _, sub := range []string{"", "tickets"} {
			t.Run(state+"/outbox/"+sub, func(t *testing.T) {
				ada, _, id := entryIn(t, state)
				unwritableOutbox(t, ada, sub)
				unqueued(t, ada, id, "one")
				unqueued(t, ada, id, "two")
				restarted := sideAt(t, ada.dir, "ada")
				unqueued(t, restarted, id, "three")
				if _, err := restarted.syncer.Pull(id, false); err != nil && !errors.Is(err, refsync.ErrUnsent) {
					t.Fatalf("pull: %v", err)
				}
				has(t, "the file after pull", fileOf(t, ada, id), "question: three")
				unqueued(t, ada, id, "four")
			})
		}
	}
}

// What is somebody else's stays refused, whether or not an unqueued write of
// ours is remembered.
func TestAForeignFileStaysRefusedBesideAnUnqueuedWrite(t *testing.T) {
	for _, state := range []string{"merged", "held"} {
		for _, remembered := range []bool{true, false} {
			for name, foreign := range map[string]func(t *testing.T, ada, grace side, id, ours string){
				"a teammate's newer file": func(t *testing.T, ada, grace side, id, ours string) {
					time.Sleep(1100 * time.Millisecond) // the stamp has second resolution
					setField(t, grace, id, "question", "graces")
					put(t, ticketPath(t, ada, id), fileOf(t, grace, id))
				},
				"ours over a changed entry": func(t *testing.T, ada, grace side, id, ours string) {
					e, ok := ada.syncer.Box.Pending(id)
					if !ok {
						t.Fatal("nothing waits")
					}
					if err := ada.syncer.Box.Replace(e, []byte(e.Content+"- more\n"), e.Lease, e.By); err != nil {
						t.Fatal(err)
					}
					put(t, ticketPath(t, ada, id), ours)
				},
			} {
				t.Run(fmt.Sprintf("%s/remembered=%v/%s", state, remembered, name), func(t *testing.T) {
					ada, grace, id := entryIn(t, state)
					if remembered {
						repair := unwritableOutbox(t, ada, "")
						unqueued(t, ada, id, "mine")
						repair()
					} else {
						ada.store.Recorder = nil
						setField(t, ada, id, "question", "mine")
						ada.store.Recorder = ada.syncer
					}
					foreign(t, ada, grace, id, fileOf(t, ada, id))
					_, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error { return tk.Doc().SetScalar("context", "over it") })
					var stale *refsync.StaleError
					if !errors.As(err, &stale) {
						t.Fatalf("write over a foreign file = %v; want StaleError", err)
					}
				})
			}
		}
	}
}

// A push that rewrites the file and cannot replace the queue entry is taken
// back: file and entry stay as they were, the next write passes.
func TestAMergeThatCannotReplaceTheEntryDoesNotRefuseTheNextWrite(t *testing.T) {
	ada, grace, id := entryIn(t, "merged")
	setField(t, grace, id, "context", "AGAIN")
	sent(t, grace)
	before := fileOf(t, ada, id)
	repair := unwritableOutbox(t, ada, "tickets")
	if r := one(t, ada); r.Outcome != outbox.Failed {
		t.Fatalf("want failed, got %+v", r)
	}
	if got := fileOf(t, ada, id); got != before {
		t.Errorf("the file was rewritten:\n%s", got)
	}
	unqueued(t, ada, id, "after")
	repair()
	setField(t, ada, id, "goal", "later")
	flush(t, ada)
	flush(t, ada)
	has(t, "ada's file", fileOf(t, ada, id), "context: AGAIN", "goal: later")
}

// The undo writes the old bytes over the merged ones and never takes the file
// away first: a ticket that is a symlink stays one, and its target gets them.
func TestAMergeThatIsTakenBackKeepsTheFileInPlace(t *testing.T) {
	ada, grace, id := entryIn(t, "merged")
	setField(t, grace, id, "context", "AGAIN")
	sent(t, grace)
	path := ticketPath(t, ada, id)
	before := fileOf(t, ada, id)
	target := filepath.Join(t.TempDir(), "real.md")
	put(t, target, before)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	unwritableOutbox(t, ada, "tickets")
	if r := one(t, ada); r.Outcome != outbox.Failed {
		t.Fatalf("want failed, got %+v", r)
	}
	if fi, err := os.Lstat(path); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced: %v %v", fi, err)
	}
	if b, err := os.ReadFile(target); err != nil || string(b) != before {
		t.Errorf("the target keeps the merge that was taken back: %v\n%s", err, b)
	}
}

// sameOnBothSides leaves ada a waiting write whose merge is exactly grace's
// text. Ada writes first, so grace's stamp is never the older one.
func sameOnBothSides(t *testing.T) (ada side, id string) {
	t.Helper()
	ada, grace, id, _ := bothHold(t)
	setField(t, ada, id, "goal", "SAME")
	offChain(t, ada, id)
	setField(t, grace, id, "goal", "SAME")
	setField(t, grace, id, "question", "more")
	sent(t, grace)
	return ada, id
}

// The merge is exactly the teammate's text, so the entry is only settled. A
// Settle that fails leaves file and entry alone: the next write goes through.
func TestAMergeThatCannotSettleTheEntryDoesNotRefuseTheNextWrite(t *testing.T) {
	ada, id := sameOnBothSides(t)
	before := fileOf(t, ada, id)
	repair := unwritableOutbox(t, ada, "tickets")
	if r := one(t, ada); r.Outcome != outbox.Failed {
		t.Fatalf("want failed, got %+v", r)
	}
	if got := fileOf(t, ada, id); got != before {
		t.Errorf("the file was rewritten:\n%s", got)
	}
	unqueued(t, ada, id, "after")
	repair()
	setField(t, ada, id, "context", "later")
}

// A file that cannot be written leaves the entry queued, so the next flush
// finishes the merge.
func TestAMergeThatCannotWriteTheFileIsTriedAgain(t *testing.T) {
	ada, id := sameOnBothSides(t)
	before := fileOf(t, ada, id)
	repair := unwritable(t, ada.store.TicketsDir())
	if r := one(t, ada); r.Outcome != outbox.Failed {
		t.Fatalf("want failed, got %+v", r)
	}
	if got := fileOf(t, ada, id); got != before {
		t.Errorf("the file was rewritten:\n%s", got)
	}
	repair()
	sent(t, ada)
	has(t, "ada's file", fileOf(t, ada, id), "question: more")
	setField(t, ada, id, "context", "later")
}

// Our own push that lands and cannot be settled leaves a sent entry behind. A
// change saved after it is not undone by merging against that entry.
func TestASentButUnsettledWriteUndoesNothing(t *testing.T) {
	set := func(t *testing.T, s side, id, goal, status string, tags []string) error {
		t.Helper()
		_, err := s.store.Mutate(id, func(tk *ticket.Ticket) error {
			return errors.Join(tk.Doc().SetScalar("goal", goal),
				tk.Doc().SetScalar("status", status), tk.Doc().SetList("tags", tags))
		})
		return err
	}
	for _, plain := range []bool{false, true} {
		for _, after := range []bool{false, true} {
			for _, team := range []bool{false, true} {
				t.Run(fmt.Sprintf("plain=%v/after=%v/team=%v", plain, after, team), func(t *testing.T) {
					ada, grace, id, remote := bothHold(t)
					pull := func() {
						if err := grace.syncer.Repo.Fetch(); err != nil {
							t.Fatal(err)
						}
						gitPull(t, grace, id)
					}
					if err := set(t, ada, id, "ORIG", "todo", nil); err != nil {
						t.Fatal(err)
					}
					sent(t, ada)
					if err := set(t, ada, id, "MINE", "in-progress", []string{"zzt"}); err != nil {
						t.Fatal(err)
					}
					if !plain {
						pull()
						setField(t, grace, id, "context", "TEAM")
						sent(t, grace)
						offChain(t, ada, id)
						if r := one(t, ada); !r.Merged {
							t.Fatalf("want merged, got %+v", r)
						}
					}
					repair := unwritableOutbox(t, ada, "tickets")
					back := func() error { return set(t, ada, id, "ORIG", "todo", nil) }
					if !after {
						if err := back(); err == nil {
							t.Fatal("want the queue's error")
						}
					}
					// The push lands, the entry cannot be settled.
					_, _ = ada.syncer.Flush()
					// A write the queue did not take is on the ref all the same, and
					// goes out with it.
					if after || !plain {
						has(t, "the remote", remoteOf(t, remote, id), "goal: MINE")
					}
					if team {
						pull()
						setField(t, grace, id, "question", "graces")
						sent(t, grace)
					}
					repair()
					if after {
						if err := back(); err != nil {
							t.Fatal(err)
						}
					}
					setField(t, ada, id, "title", "one more")
					flush(t, ada)
					flush(t, ada)
					for what, doc := range map[string]string{"the clone": newestText(t, ada, id), "the remote": remoteOf(t, remote, id)} {
						has(t, what, doc, "goal: ORIG", "status: todo", "one more")
						if team {
							has(t, what, doc, "question: graces")
						} else if strings.Contains(doc, "zzt") {
							// With a teammate on top core/merge keeps a removed
							// tag, healthy outbox or not.
							t.Errorf("%s has the removed tag again:\n%s", what, doc)
						}
						if !plain {
							has(t, what, doc, "context: TEAM")
						}
					}
				})
			}
		}
	}
}

// While the merge waits for the queue's lock neither file nor entry has
// changed. A text somebody saves meanwhile stays, and the next flush merges it;
// a lock that never comes free leaves both as they were, so a teammate's later
// change is not written over.
func TestAMergeWaitsForTheQueueBeforeItWritesTheFile(t *testing.T) {
	for _, name := range []string{"replace", "settle"} {
		for _, timeout := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/timeout=%v", name, timeout), func(t *testing.T) {
				ada, grace, id, remote := bothHold(t)
				setField(t, ada, id, "question", "MINE")
				offChain(t, ada, id)
				if name == "settle" { // grace's text says it already
					setField(t, grace, id, "question", "MINE")
				}
				setField(t, grace, id, "context", "TEAM")
				setField(t, grace, id, "status", "in-progress")
				sent(t, grace)
				lock := filepath.Join(ada.syncer.Box.Dir, ".lock")
				put(t, lock, "1\n")
				before := fileOf(t, ada, id)
				waiting, _ := ada.syncer.Box.Pending(id)
				reports := make(chan []refsync.Report, 1)
				go func() {
					r, _ := ada.syncer.Flush()
					reports <- r
				}()
				// The merge holds the ticket's lock from just before it reads the
				// file; half a second later it waits for the queue's.
				held := filepath.Join(ada.store.StateDir(), "locks", id+".lock")
				for range 2000 {
					if _, err := os.Stat(held); err == nil {
						break
					}
					time.Sleep(2 * time.Millisecond)
				}
				time.Sleep(500 * time.Millisecond)
				if got := fileOf(t, ada, id); got != before {
					t.Errorf("the file was written before the queue's lock was held:\n%s", got)
				}
				put(t, ticketPath(t, ada, id), before+"- HAND EDIT\n")
				if !timeout {
					if err := os.Remove(lock); err != nil {
						t.Fatal(err)
					}
				}
				if r := <-reports; len(r) != 1 || (r[0].Outcome == outbox.Failed) != timeout {
					t.Fatalf("got %+v", r)
				}
				has(t, "the file", fileOf(t, ada, id), "- HAND EDIT")
				if timeout {
					if now, ok := ada.syncer.Box.Pending(id); !ok || !reflect.DeepEqual(now, waiting) {
						t.Errorf("the entry changed: %+v", now)
					}
					if err := os.Remove(lock); err != nil {
						t.Fatal(err)
					}
				}
				setField(t, grace, id, "status", "todo")
				sent(t, grace)
				setField(t, ada, id, "goal", "later")
				flush(t, ada)
				flush(t, ada)
				has(t, "the clone", newestText(t, ada, id), "- HAND EDIT", "status: todo", "context: TEAM", "goal: later")
				has(t, "the remote", remoteOf(t, remote, id), "- HAND EDIT", "status: todo", "context: TEAM", "goal: later")
			})
		}
	}
}

// Once the entry is settled or replaced the merge stands: failing to record the
// old file as past is said beside the outcome and does not stand in for it.
func TestAMergeWhoseOldFileCannotBeRecordedSaysWhatHappened(t *testing.T) {
	for name, field := range map[string]string{"sent": "", "merged": "context", "held": "goal"} {
		t.Run(name, func(t *testing.T) {
			ada, grace, id, _ := bothHold(t)
			setField(t, ada, id, "goal", "SAME")
			offChain(t, ada, id)
			if field == "" {
				setField(t, grace, id, "goal", "SAME")
				setField(t, grace, id, "question", "more")
			} else {
				setField(t, grace, id, field, "TEAM")
			}
			sent(t, grace)
			if err := os.MkdirAll(filepath.Join(ada.syncer.Box.Dir, "past"), 0o755); err != nil {
				t.Fatal(err)
			}
			unwritableOutbox(t, ada, "past")
			r := one(t, ada)
			ok := map[string]bool{
				"sent":   r.Outcome == outbox.Sent && !r.Merged,
				"merged": r.Outcome != outbox.Failed && r.Outcome != outbox.Held && r.Merged,
				"held":   r.Outcome == outbox.Held && slices.Contains(r.Fields, "goal"),
			}[name]
			if !ok {
				t.Fatalf("got %+v", r)
			}
			has(t, "the report", r.TicketLine(), "could not be recorded")
		})
	}
}

// A refused write that merges without a conflict shows here at once, and the
// next write is made on it: the file, a copy, is brought up to the merge.
func TestAMergeWithoutAConflictShowsInACopy(t *testing.T) {
	ada, grace, id, _ := bothHold(t)
	ada.store.Source = ada.syncer
	tags := func(s side, v ...string) {
		t.Helper()
		write(t, s, id, func(tk *ticket.Ticket) error { return tk.Doc().SetList(ticket.FieldTags, v) })
	}
	tags(ada, "x")
	sent(t, ada)
	gitPull(t, ada, id)
	fetch(t, grace)
	gitPull(t, grace, id)
	tags(grace, "x", "y")
	sent(t, grace)
	setField(t, ada, id, "goal", "MINE")
	tags(ada, "z")
	one(t, ada)
	got, err := ada.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Goal != "MINE" || !slices.Contains(got.Tags, "y") {
		t.Errorf("shown: goal %q, tags %v", got.Goal, got.Tags)
	}
	setField(t, ada, id, "context", "next")
}
