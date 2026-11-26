package refsync_test

import "testing"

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
