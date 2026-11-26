package refsync_test

import (
	"testing"
	"time"
)

// The first fetch is a baseline for the repository, not for a worktree: the
// inbox is shared by every worktree of the clone. A worktree that has never
// fetched must still record what was assigned after the clone's last fetch.
func TestASecondWorktreesFirstFetchRecordsAnAssignmentMadeAfterTheFirst(t *testing.T) {
	ada, grace, _ := twoSides(t)
	run(t, grace.dir, "git", "commit", "--quiet", "--allow-empty", "-m", "start")
	grace.syncer.IsMine = me("grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	id := sent(t, ada, "assigned after grace's first fetch")
	assign(t, ada, id, "grace")

	w := worktreeOf(t, grace, "grace-second")
	w.syncer.IsMine = me("grace")
	if _, err := w.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got := entriesOf(t, w)
	if len(got) != 1 || got[0].ID != id {
		t.Errorf("second worktree's first fetch recorded %+v, want one entry for %s", got, id)
	}
}

// updated-at has one-second precision, so a change made a moment after the last
// fetch can share its second. Waiting past one keeps the order these tests
// depend on.
func pastTheSecond() { time.Sleep(1100 * time.Millisecond) }

// A worktree that has never fetched takes an assignment as news only when the
// ticket changed at or after the clone's last fetch. Here the assignment and a
// later change to the ticket both came before the last fetch, so the first
// worktree has already reported them and a new worktree must not record them
// again.
func TestASecondWorktreesFirstFetchDoesNotReplayAnAssignmentBeforeTheLastFetch(t *testing.T) {
	ada, grace, _ := twoSides(t)
	run(t, grace.dir, "git", "commit", "--quiet", "--allow-empty", "-m", "start")
	grace.syncer.IsMine = me("grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	id := sent(t, ada, "assigned before the last fetch")
	assign(t, ada, id, "grace")
	pastTheSecond()
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	pastTheSecond()
	assign(t, ada, id, "grace")
	pastTheSecond()
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	before := len(entriesOf(t, grace))

	w := worktreeOf(t, grace, "grace-second")
	w.syncer.IsMine = me("grace")
	if _, err := w.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if got := entriesOf(t, w); len(got) != before {
		t.Errorf("second worktree's first fetch recorded %d entries, want %d (nothing new): %+v", len(got), before, got)
	}
}
