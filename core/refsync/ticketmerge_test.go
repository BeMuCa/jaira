package refsync_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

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
	if r := one(t, ada); !r.Merged {
		t.Fatalf("want a merge, got %+v", r)
	}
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
	}); err == nil {
		t.Fatal("a file the ref has moved past was written")
	}
}

func TestAFileThatCameByGitPullMergesClean(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	setField(t, grace, id, "context", "TEAM")
	sent(t, grace)
	gitPull(t, ada, id)
	setField(t, ada, id, "goal", "X")
	if r := one(t, ada); !r.Merged || len(r.Fields) != 0 {
		t.Fatalf("want a clean merge, got %+v", r)
	}
	sent(t, ada)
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
	if _, err := ada.store.Delete(id, nil); err != nil {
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
	dst, err := ada.store.Logbook(id, "ada", nil)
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
	if r := one(t, ada); !r.Gone {
		t.Fatalf("want gone, got %+v", r)
	}
	if _, ok := ada.syncer.Pending(id); ok {
		t.Error("the write stayed queued")
	}
	has(t, "ada's file", fileOf(t, ada, id), "goal: X")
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
			ada, grace, id, _ := bothHold(t)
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
				if r.Outcome == outbox.Held || len(paths) != 0 {
					t.Fatalf("want only a requeue, got %+v %v", r, paths)
				}
				e, _ := ada.syncer.Pending(id)
				has(t, "the queued write", e.Content, "context: OURS", "goal: THEIRS")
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
	if err := ada.syncer.Box.QueueBased(id, []byte(old.Content), []byte(old.Base), old.Lease, old.By); err != nil {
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
