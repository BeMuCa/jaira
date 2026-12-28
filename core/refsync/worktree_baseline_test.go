package refsync_test

import (
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/ticket"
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
	id := createSent(t, ada, "assigned after grace's first fetch")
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

// The clone's view of each ticket ref is shared by every worktree, so a new
// worktree's first fetch classifies against it: the assignment and a later
// change both came before the last fetch, the first worktree has already
// reported them, and the new one must not record them again.
func TestASecondWorktreesFirstFetchDoesNotReplayAnAssignmentBeforeTheLastFetch(t *testing.T) {
	ada, grace, _ := twoSides(t)
	run(t, grace.dir, "git", "commit", "--quiet", "--allow-empty", "-m", "start")
	grace.syncer.IsMine = me("grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	id := createSent(t, ada, "assigned before the last fetch")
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

// A worktree that already saw an assignment must not hand it over again to a
// new worktree: the new one's first fetch only sees a later change, which is
// no assignment of its own.
func TestASecondWorktreesFirstFetchReplaysNothingAnEarlierWorktreeSaw(t *testing.T) {
	ada, grace, _ := twoSides(t)
	run(t, grace.dir, "git", "commit", "--quiet", "--allow-empty", "-m", "start")
	grace.syncer.IsMine = me("grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	id := createSent(t, ada, "assigned, then renamed")
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if got := entriesOf(t, grace); len(got) != 1 {
		t.Fatalf("first worktree recorded %d entries, want 1: %+v", len(got), got)
	}
	pastTheSecond()
	if _, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldTitle, "renamed")
	}); err != nil {
		t.Fatal(err)
	}
	flush(t, ada)

	w := worktreeOf(t, grace, "grace-second")
	w.syncer.IsMine = me("grace")
	if _, err := w.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if got := entriesOf(t, w); len(got) != 1 {
		t.Errorf("second worktree's first fetch recorded %d entries, want 1 (the assignment already seen): %+v", len(got), got)
	}
}

// updated-at can be older than the clone's last fetch: a ticket created and
// assigned offline is pushed only later, and a teammate's clock may run behind.
// A worktree that already fetched must still record the assignment when its
// ref arrives, because nothing has reported it yet.
func TestAnAssignmentWhoseTicketArrivesAfterTheLastFetchIsRecorded(t *testing.T) {
	ada, grace, _ := twoSides(t)
	run(t, grace.dir, "git", "commit", "--quiet", "--allow-empty", "-m", "start")
	grace.syncer.IsMine = me("grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	id := create(t, ada, "assigned offline, pushed later")
	if _, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldAssignee, "grace")
	}); err != nil {
		t.Fatal(err)
	}
	pastTheSecond()
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	flush(t, ada)

	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got := entriesOf(t, grace)
	if len(got) != 1 || got[0].ID != id || got[0].Kind != inbox.Assigned {
		t.Errorf("assignment that arrived after the last fetch: recorded %+v, want one assigned entry for %s", got, id)
	}
}
