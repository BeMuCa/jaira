package refsync_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// me is the IsMine answer for a side whose jaira name is name.
func me(name string) func(string) bool {
	return func(who string) bool { return who == name }
}

// assign makes the store's actor set the assignee of ticket id, as jaira set
// does; the recorder pushes the ref.
func assign(t *testing.T, s side, id, who string) {
	t.Helper()
	if _, err := s.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldAssignee, who)
	}); err != nil {
		t.Fatalf("assign %s to %s: %v", id, who, err)
	}
	flush(t, s)
}

// flush pushes what this side queued, as the CLI does after a write.
func flush(t *testing.T, s side) {
	t.Helper()
	if _, err := s.syncer.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}
}

// sent creates a ticket on this side and pushes it, so the other side can see it.
func sent(t *testing.T, s side, title string) string {
	t.Helper()
	id := create(t, s, title)
	flush(t, s)
	return id
}

func entriesOf(t *testing.T, s side) []inbox.Entry {
	t.Helper()
	st, err := inbox.Load(s.store.RepoStateDir())
	if err != nil {
		t.Fatal(err)
	}
	return st.Entries
}

// A ticket already assigned to someone when a clone first fetches is a
// baseline: nothing was handed over to be told about.
func TestTheFirstFetchIsABaseline(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "already handed over")
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if got := entriesOf(t, grace); len(got) != 0 {
		t.Errorf("first fetch recorded %d entries, want none", len(got))
	}
}

// Someone else assigning a ticket to me, after my first fetch, is an entry from
// them; the entry names the ticket and who did it.
func TestAnAssignmentByAnotherRecordsAnEntry(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "handed over")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got := entriesOf(t, grace)
	if len(got) != 1 || got[0].Kind != inbox.Assigned || got[0].ID != id || got[0].From != "ada" {
		t.Fatalf("entries %+v, want one assignment of %s from ada", got, id)
	}
	// Kept until acked: another session (a new syncer on the same clone) fetches
	// and the entry is still there.
	again := refsync.New(grace.store, "origin", "grace")
	again.IsMine = me("grace")
	if _, err := again.Incoming(); err != nil {
		t.Fatal(err)
	}
	if left := entriesOf(t, grace); len(left) != 1 {
		t.Errorf("entries %+v after another session's fetch, want the assignment kept", left)
	}
}

// Someone else taking a ticket away from me is an entry from them, so I know
// the work moved.
func TestAReassignmentAwayRecordsATakenEntry(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "taken away")
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	assign(t, ada, id, "carol")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	var taken []inbox.Entry
	for _, e := range entriesOf(t, grace) {
		if e.Kind == inbox.Taken {
			taken = append(taken, e)
		}
	}
	if len(taken) != 1 || taken[0].ID != id || taken[0].From != "ada" {
		t.Fatalf("taken entries %+v, want one from ada for %s", taken, id)
	}
}

// A note by a colleague on a ticket already mine, and a ticket I assigned to
// myself, are not handed over: they record nothing.
func TestNotesAndSelfAssignmentsRecordNothing(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	mine := sent(t, grace, "mine already")
	assign(t, grace, mine, "grace")
	handed := sent(t, ada, "handed over")
	assign(t, ada, handed, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	before := len(entriesOf(t, grace))
	if _, err := ada.store.Mutate(handed, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldGoal, "a note on it")
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if got := len(entriesOf(t, grace)); got != before {
		t.Errorf("entries went from %d to %d on a note and a self-assignment, want no change", before, got)
	}
}

// An acked entry stays acked: a clone whose seen-state is lost fetches the same
// ref again and the entry does not come back.
func TestAnAckedAssignmentDoesNotComeBack(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "handed over")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got := entriesOf(t, grace)
	if len(got) != 1 {
		t.Fatalf("entries %+v, want the assignment", got)
	}
	if err := inbox.Ack(grace.store.RepoStateDir(), got[0].Key); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(grace.syncer.SeenPath); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if left := entriesOf(t, grace); len(left) != 0 {
		t.Errorf("acked entry came back after the seen-state was lost: %+v", left)
	}
}

// A message sent to a person's name reaches their inbox on the next fetch, once.
func TestAMessageArrivesInTheRecipientsInbox(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.Me = []string{"grace"}
	if err := inbox.Send(ada.syncer.Repo, inbox.Slug("grace"), inbox.Slug("ada"), inbox.Mail{From: "ada", Text: "look at this"}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := grace.syncer.Incoming(); err != nil {
			t.Fatal(err)
		}
	}
	got := entriesOf(t, grace)
	if len(got) != 1 || got[0].Kind != inbox.Message || got[0].Text != "look at this" || got[0].From != "ada" {
		t.Fatalf("entries %+v, want one message from ada", got)
	}
}

// A line on an inbox ref that does not parse is shown once as an unreadable
// message: the fetch goes on, the lines around it are recorded, and a ticket
// assigned afterwards is still recorded.
func TestAnUnreadableInboxLineIsShownOnceAndTheFetchGoesOn(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.Me = []string{"grace"}
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "assigned after the bad line")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	to, from := inbox.Slug("grace"), inbox.Slug("ada")
	if err := inbox.Send(ada.syncer.Repo, to, from, inbox.Mail{From: "ada", Text: "look at this"}); err != nil {
		t.Fatal(err)
	}
	content, lease, err := ada.syncer.Repo.ReadInbox(to, from)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ada.syncer.Repo.WriteInbox(to, from, append(content, []byte("not json\n")...), lease); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatalf("fetch over an unreadable inbox line: %v", err)
	}
	got := entriesOf(t, grace)
	unreadable := 0
	for _, e := range got {
		if e.Kind == inbox.Message && e.Text == "unreadable message (not valid JSON)" && e.From == from {
			unreadable++
		}
	}
	if len(got) != 2 || unreadable != 1 {
		t.Fatalf("entries %+v after the fetch, want the message and one unreadable entry", got)
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if n := len(entriesOf(t, grace)); n != 2 {
		t.Errorf("%d entries after a second fetch, want 2: the unreadable line is shown once", n)
	}
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	assigned := false
	for _, e := range entriesOf(t, grace) {
		assigned = assigned || e.ID == id
	}
	if !assigned {
		t.Errorf("assignment of %s after the bad line not recorded: %+v", id, entriesOf(t, grace))
	}
}

// Every entry one fetch records carries that fetch's time as its batch, not the
// time each ticket was last updated: two assignments from one fetch are one
// batch, so the inbox can show them as one row.
func TestOneFetchGivesItsEntriesOneBatch(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	first := sent(t, ada, "first handed over")
	second := sent(t, ada, "second handed over")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	assign(t, ada, first, "grace")
	assign(t, ada, second, "grace")
	before := time.Now().UTC().Truncate(time.Second)
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	after := time.Now().UTC()
	got := entriesOf(t, grace)
	if len(got) != 2 {
		t.Fatalf("entries %+v, want the two assignments", got)
	}
	if got[0].Batch != got[1].Batch {
		t.Fatalf("batches %q and %q differ within one fetch", got[0].Batch, got[1].Batch)
	}
	at, err := time.Parse(time.RFC3339, got[0].Batch)
	if err != nil || at.Before(before) || at.After(after) {
		t.Fatalf("batch %q is not the time of this fetch (%v to %v)", got[0].Batch, before, after)
	}
}

// Only the fetch that records an assignment flags it: a later fetch with nothing
// new says nothing about it again.
func TestOnlyTheFetchThatRecordsAnAssignmentFlagsIt(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "handed over")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	assign(t, ada, id, "grace")
	got, err := grace.syncer.Incoming()
	if err != nil {
		t.Fatal(err)
	}
	if !recorded(got, id) {
		t.Fatalf("the fetch that recorded the assignment did not flag %s: %+v", id, got)
	}
	again, err := grace.syncer.Incoming()
	if err != nil {
		t.Fatal(err)
	}
	if recorded(again, id) {
		t.Errorf("a later fetch with nothing new flagged %s again", id)
	}
}

// A handover to the person who already holds the ticket is an entry too: the
// branch and commit are new to them, and nothing else tells them.
func TestAHandoverToTheSameHolderRecordsAnEntry(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "handed over again")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if _, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error {
		d := tk.Doc()
		if err := d.SetScalar(ticket.FieldHandoverBranch, "feat/handed"); err != nil {
			return err
		}
		return d.SetScalar(ticket.FieldHandoverCommit, "abc1234")
	}); err != nil {
		t.Fatal(err)
	}
	flush(t, ada)
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got := entriesOf(t, grace)
	if len(got) != 2 || got[1].Kind != inbox.Assigned || got[1].ID != id ||
		got[1].Branch != "feat/handed" || got[1].Commit != "abc1234" {
		t.Fatalf("entries %+v, want the handover to grace recorded with its branch and commit", got)
	}
}

// recorded says whether arrivals flag the ticket as newly recorded for this user.
func recorded(arrivals []refsync.Arrival, id string) bool {
	for _, a := range arrivals {
		if a.ID == id && a.Recorded {
			return true
		}
	}
	return false
}

// handOver is what jaira handover writes on the ticket: the assignee, the branch
// and commit it pushed, and the note the person gave with it.
func handOver(t *testing.T, s side, id, who, branch, commit, note string) {
	t.Helper()
	if _, err := s.store.Mutate(id, func(tk *ticket.Ticket) error {
		d := tk.Doc()
		if err := d.SetScalar(ticket.FieldAssignee, who); err != nil {
			return err
		}
		if err := d.SetScalar(ticket.FieldHandoverBranch, branch); err != nil {
			return err
		}
		if err := d.SetScalar(ticket.FieldHandoverCommit, commit); err != nil {
			return err
		}
		return d.SetScalar(ticket.FieldHandoverMessage, note)
	}); err != nil {
		t.Fatalf("hand over %s to %s: %v", id, who, err)
	}
	flush(t, s)
}

// A second handover to me at the same commit, with a new note, is news: the
// note is what the sender wants me to read first.
func TestASecondHandoverNoteAtTheSameCommitRecordsANewEntry(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "handed over with two notes")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	handOver(t, ada, id, "grace", "feat/handed", "abc1234", "FIRST note")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	handOver(t, ada, id, "grace", "feat/handed", "abc1234", "SECOND note")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got := entriesOf(t, grace)
	if len(got) != 2 || got[0].Text != "FIRST note" || got[1].Kind != inbox.Assigned ||
		got[1].ID != id || got[1].Text != "SECOND note" {
		t.Fatalf("entries %+v, want the first note, then one new entry with the second note", got)
	}
}

// A handover to me that repeats the note and commit of an earlier handover to
// someone else is still a handover: the note reaches me.
func TestAHandoverWithTheSameNoteAtTheSameCommitCarriesItsNote(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "handed to alice, then to grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	handOver(t, ada, id, "alice", "feat/handed", "abc1234", "PLEASE REVIEW")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	handOver(t, ada, id, "grace", "feat/handed", "abc1234", "PLEASE REVIEW")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got := entriesOf(t, grace)
	if len(got) != 1 || got[0].Kind != inbox.Assigned || got[0].ID != id ||
		got[0].Text != "PLEASE REVIEW" {
		t.Fatalf("entries %+v, want one handover entry to grace carrying PLEASE REVIEW", got)
	}
}

// A note from an earlier handover does not ride on a plain assignment: handing
// the ticket to someone else and back with jaira set records the return with no
// text, because nobody handed it over with a note.
func TestAPlainAssignmentDoesNotCarryAnOldHandoverNote(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "handed over then moved")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	handOver(t, ada, id, "grace", "feat/handed", "abc1234", "FIRST note")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	assign(t, ada, id, "alice")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got := entriesOf(t, grace)
	if len(got) != 3 || got[0].Text != "FIRST note" || got[1].Kind != inbox.Taken ||
		got[2].Kind != inbox.Assigned || got[2].Text != "" {
		t.Fatalf("entries %+v, want the handover with its note, the taking, then a plain assignment with no text", got)
	}
}

// A handover whose receiver never fetched before the ticket was reassigned
// must not carry its note to the next assignee: the note is gone from the
// ticket itself, not only from what this clone last saw.
func TestAnAssignmentAfterAHandoverDoesNotCarryItsNoteWhenNoFetchCameBetween(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "handed over, then reassigned unseen")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	handOver(t, ada, id, "carol", "feat/handed", "abc1234", "FOR CAROL")
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got := entriesOf(t, grace)
	if len(got) != 1 || got[0].Kind != inbox.Assigned || got[0].Text != "" {
		t.Fatalf("entries %+v, want one plain assignment with no text", got)
	}
}

// A take is not a handover: the taker is not the person the holder handed the
// ticket to, so the note the holder was handed with does not come along.
func TestATakeDoesNotCarryTheHandoverNoteOfTheHolder(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := sent(t, ada, "taken over from carol")
	handOver(t, ada, id, "carol", "feat/handed", "abc1234", "FOR CAROL")
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatalf("grace fetch: %v", err)
	}
	if _, err := grace.syncer.Pull(id, true); err != nil {
		t.Fatalf("grace could not take the ticket: %v", err)
	}
	tk, err := grace.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if tk.Assignee != "grace" || tk.HandoverMessage != "" {
		t.Errorf("after grace's take: assignee %q handover-message %q, want grace and no note", tk.Assignee, tk.HandoverMessage)
	}
}

// An acked message does not come back once its acked key is pruned: the inbox
// has not moved since this clone last fetched, so none of its lines is new.
func TestAnAckedMessageDoesNotComeBackAfterPrune(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.Me = []string{"grace"}
	if err := inbox.Send(ada.syncer.Repo, inbox.Slug("grace"), inbox.Slug("ada"), inbox.Mail{From: "ada", Text: "look at this"}); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	dir := grace.store.RepoStateDir()
	got := entriesOf(t, grace)
	if len(got) != 1 {
		t.Fatalf("entries %+v, want the message", got)
	}
	if err := inbox.Ack(dir, got[0].Key); err != nil {
		t.Fatal(err)
	}
	// Age the ack past the thirty days it is kept for, then let a write prune it.
	st, err := inbox.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for k := range st.Acked {
		st.Acked[k] = time.Now().Add(-31 * 24 * time.Hour)
	}
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, inbox.FileName), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := inbox.Ack(dir); err != nil {
		t.Fatal(err)
	}
	if st, err = inbox.Load(dir); err != nil {
		t.Fatal(err)
	} else if _, pruned := st.Acked[got[0].Key]; pruned {
		t.Fatal("the acked key was not pruned, so the test proves nothing")
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if left := entriesOf(t, grace); len(left) != 0 {
		t.Errorf("acked message came back after its key was pruned: %+v", left)
	}
}

// removeInbox deletes the clone's inbox.json, the state a build leaves when the
// inbox never got written.
func removeInbox(t *testing.T, s side) {
	t.Helper()
	if err := os.Remove(filepath.Join(s.store.RepoStateDir(), inbox.FileName)); err != nil {
		t.Fatal(err)
	}
}

// A refs-seen record without an inbox.json means the clone has fetched before:
// an assignment made since that fetch is news, not a baseline.
func TestARefsSeenWithoutAnInboxStillRecordsWhatChangedSinceIt(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "known before grace's first fetch")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	removeInbox(t, grace)
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got := entriesOf(t, grace)
	if len(got) != 1 || got[0].ID != id || got[0].Kind != inbox.Assigned || got[0].From != "ada" {
		t.Fatalf("entries %+v, want one assignment of %s from ada", got, id)
	}
}

// An inbox.json without a refs-seen record classifies against the inbox's own
// Seen map, as it always has.
func TestAnInboxWithoutARefsSeenRecordClassifiesFromItsSeen(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "known before grace's first fetch")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(grace.syncer.SeenPath); err != nil {
		t.Fatal(err)
	}
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got := entriesOf(t, grace)
	if len(got) != 1 || got[0].ID != id || got[0].Kind != inbox.Assigned {
		t.Fatalf("entries %+v, want one assignment of %s", got, id)
	}
}

// With neither file the clone has nothing recorded, so the fetch is a baseline:
// a ticket changed since then records no assignment entry.
func TestWithNeitherFileTheFetchIsABaseline(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "known before grace's first fetch")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	removeInbox(t, grace)
	if err := os.Remove(grace.syncer.SeenPath); err != nil {
		t.Fatal(err)
	}
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if got := entriesOf(t, grace); len(got) != 0 {
		t.Errorf("baseline fetch recorded %+v, want no entries", got)
	}
}

// An inbox.json that does not parse is moved aside and the fetch goes on from the
// refs-seen record, so the assignment is still recorded.
func TestAnUnreadableInboxIsMovedAsideAndTheFetchStillRecords(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "known before grace's first fetch")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	inboxPath := filepath.Join(grace.store.RepoStateDir(), inbox.FileName)
	if err := os.WriteFile(inboxPath, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatalf("fetch over an unreadable inbox: %v", err)
	}
	got := entriesOf(t, grace)
	if len(got) != 1 || got[0].ID != id {
		t.Errorf("entries %+v after the fetch, want one for %s", got, id)
	}
	moved, err := os.ReadFile(inboxPath + ".corrupt")
	if err != nil || string(moved) != "{not json" {
		t.Errorf("unreadable inbox not moved aside: %q, %v", moved, err)
	}
}

// An inbox ref with no messages file is shown once as an unreadable entry: the
// fetch goes on, and a ticket assigned afterwards is still recorded.
func TestAnInboxRefWithoutMessagesIsShownOnceAndTheFetchGoesOn(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.Me = []string{"grace"}
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "assigned after the broken ref")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	to, from := inbox.Slug("grace"), inbox.Slug("ada")
	// A commit with the empty tree: the ref exists, its tip is a commit, and it
	// carries no messages file.
	sha := run(t, ada.dir, "git", "commit-tree", "4b825dc642cb6eb9a060e54bf8d69288fbee4904", "-m", "no messages file")
	run(t, ada.dir, "git", "push", "--quiet", "origin", strings.TrimSpace(sha)+":"+gitref.InboxRefName(to, from))
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatalf("fetch over an inbox ref with no messages file: %v", err)
	}
	unreadable := func() int {
		n := 0
		for _, e := range entriesOf(t, grace) {
			if e.Kind == inbox.Message && e.From == from && strings.HasPrefix(e.Key, "unreadable-ref:") {
				n++
			}
		}
		return n
	}
	if n := unreadable(); n != 1 {
		t.Fatalf("%d unreadable entries after the fetch, want 1: %+v", n, entriesOf(t, grace))
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if n := len(entriesOf(t, grace)); n != 1 {
		t.Errorf("%d entries after a second fetch, want 1: the unreadable ref is shown once", n)
	}
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	assigned := false
	for _, e := range entriesOf(t, grace) {
		if e.ID == id && e.Kind != inbox.Message {
			assigned = true
		}
	}
	if !assigned {
		t.Errorf("assignment after the unreadable ref not recorded: %+v", entriesOf(t, grace))
	}
}

// An ack before the clone's first fetch writes an inbox.json with no Seen map.
// That is not a fetch, so the first fetch is still a baseline: what is already
// assigned to the clone records no entry.
func TestAnAckBeforeTheFirstFetchLeavesItABaseline(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := sent(t, ada, "assigned before grace's first fetch")
	assign(t, ada, id, "grace")
	if err := inbox.Ack(grace.store.RepoStateDir(), "some-key"); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if got := entriesOf(t, grace); len(got) != 0 {
		t.Errorf("first fetch after an ack recorded %+v, want no entries", got)
	}
}
