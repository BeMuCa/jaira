package refsync_test

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/ticket"
)

var ticketNow = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

func setLane(t *testing.T, s side, id, to string) {
	t.Helper()
	if _, err := s.store.Mutate(id, func(tk *ticket.Ticket) error { return tk.Doc().SetRaw(ticket.FieldStatus, to) }); err != nil {
		t.Fatal(err)
	}
}

func lanesIn(t *testing.T, s side) string {
	t.Helper()
	j, err := journal.Of(s.store)
	if err != nil {
		t.Fatal(err)
	}
	es, err := j.All()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, fmt.Sprintf("%s>%s by %s", e.From, e.To, e.By))
	}
	return strings.Join(out, ", ")
}

func fetchAndSend(t *testing.T, s side) {
	t.Helper()
	if _, err := s.syncer.Flush(); err != nil {
		t.Fatal(err)
	}
	if !s.syncer.FetchRefs() {
		t.Fatal("fetch failed")
	}
}

// Every lane change of every machine is in the journal once, whoever made it
// and however many were made between two fetches.
func TestJournalHoldsLaneChangesOfAllMachines(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := create(t, ada, "shared")
	fetchAndSend(t, ada)
	fetchAndSend(t, grace)
	if got := lanesIn(t, grace); got != "" {
		t.Fatalf("a first look is no news: %s", got)
	}

	setLane(t, ada, id, "todo")
	fetchAndSend(t, ada)
	setLane(t, ada, id, "in-progress")
	fetchAndSend(t, ada)
	if _, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error { return tk.Doc().SetRaw(ticket.FieldTitle, "renamed") }); err != nil {
		t.Fatal(err)
	}
	fetchAndSend(t, ada)
	want := "backlog>todo by ada, todo>in-progress by ada"
	if got := lanesIn(t, ada); got != want {
		t.Errorf("own journal: %q, want %q", got, want)
	}
	fetchAndSend(t, grace)
	fetchAndSend(t, grace)
	if got := lanesIn(t, grace); got != want {
		t.Errorf("the other machine's journal: %q, want %q", got, want)
	}

	// A ticket that is new here brings its later changes, not its creation.
	id = create(t, ada, "second")
	fetchAndSend(t, ada)
	setLane(t, ada, id, "todo")
	fetchAndSend(t, ada)
	fetchAndSend(t, grace)
	if got := lanesIn(t, grace); got != want+", backlog>todo by ada" {
		t.Errorf("after a new ticket: %q", got)
	}
}

// A clone that opens its journal before it has any ref does not take the
// board's past for news when the refs arrive.
func TestJournalStartsNowInAFreshClone(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := create(t, ada, "old")
	fetchAndSend(t, ada)
	setLane(t, ada, id, "todo")
	fetchAndSend(t, ada)
	time.Sleep(1100 * time.Millisecond) // a ticket's times are whole seconds
	if err := grace.syncer.ReadJournal(); err != nil {
		t.Fatal(err)
	}
	fetchAndSend(t, grace)
	if got := lanesIn(t, grace); got != "" {
		t.Errorf("history taken for news: %s", got)
	}
	setLane(t, ada, id, "in-progress")
	fetchAndSend(t, ada)
	fetchAndSend(t, grace)
	if got := lanesIn(t, grace); got != "todo>in-progress by ada" {
		t.Errorf("after a change: %q", got)
	}
}

// Whoever fetches, the journal reads what arrived before the ref can go: a
// snapshot fetches a landed ticket's ref and deletes it in the same run.
// Where the ref went before this clone fetched it, the journal says so, but
// not of a ticket it saw finished.
func TestJournalWhenARefGoesAway(t *testing.T) {
	ada, grace, _ := twoSides(t)
	ids := []string{create(t, ada, "seen"), create(t, ada, "missed"), create(t, ada, "finished")}
	fetchAndSend(t, ada)
	setLane(t, ada, ids[2], "done")
	fetchAndSend(t, ada)
	fetchAndSend(t, grace)

	setLane(t, ada, ids[0], "done")
	fetchAndSend(t, ada)
	repo := grace.syncer.Repo
	if err := repo.Fetch(); err != nil { // as core/snapshot does
		t.Fatal(err)
	}
	sha, err := repo.SHA(ids[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ids[0], sha); err != nil {
		t.Fatal(err)
	}
	if got := lanesIn(t, grace); got != "backlog>done by ada" {
		t.Errorf("fetched and deleted in one run: %q", got)
	}

	setLane(t, ada, ids[1], "done")
	fetchAndSend(t, ada)
	for _, id := range ids[1:] {
		sha, err := ada.syncer.Repo.SHA(id)
		if err != nil {
			t.Fatal(err)
		}
		if err := ada.syncer.Repo.Delete(id, sha); err != nil {
			t.Fatal(err)
		}
	}
	fetchAndSend(t, grace)
	fetchAndSend(t, grace)
	if got := lanesIn(t, grace); got != "backlog>done by ada, backlog>off the board by " {
		t.Errorf("gone before the fetch: %q", got)
	}
}

// Without a remote there is no ref to read, so the write itself is recorded.
func TestJournalOnABoardWithoutRemote(t *testing.T) {
	ada, _, _ := twoSides(t)
	run(t, ada.dir, "git", "remote", "remove", "origin")
	id := create(t, ada, "alone")
	setLane(t, ada, id, "todo")
	if _, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error { return tk.Doc().SetRaw(ticket.FieldTitle, "x") }); err != nil {
		t.Fatal(err)
	}
	if got := lanesIn(t, ada); got != "backlog>todo by ada" {
		t.Errorf("journal: %q", got)
	}
}

// The journal is private: nothing of it reaches the repository or a ref.
func TestJournalLeavesGitAlone(t *testing.T) {
	ada, _, bare := twoSides(t)
	refs := func() string {
		return run(t, ada.dir, "git", "for-each-ref") + run(t, bare, "git", "for-each-ref")
	}
	before, status := refs(), run(t, ada.dir, "git", "status", "--porcelain", "--ignored")
	j, err := journal.Of(ada.store)
	if err != nil {
		t.Fatal(err)
	}
	if err := j.Add(journal.Entry{Kind: journal.Done, Text: "private-word"}); err != nil {
		t.Fatal(err)
	}
	if err := j.WriteSummary(journal.Summary{State: journal.Working, Line: "a", Next: "b"}, journal.Mark{Lines: 1}, "", ticketNow); err != nil {
		t.Fatal(err)
	}
	fetchAndSend(t, ada)
	if refs() != before {
		t.Error("a ref changed")
	}
	if got := run(t, ada.dir, "git", "status", "--porcelain", "--ignored"); got != status {
		t.Errorf("the working tree changed: %s", got)
	}
	if !strings.HasPrefix(j.Dir, os.Getenv("JAIRA_HOME")) {
		t.Errorf("the journal lies in %s, outside JAIRA_HOME", j.Dir)
	}

	// No home directory: refused, never put into the repository instead.
	for _, k := range []string{"JAIRA_HOME", "HOME", "USERPROFILE"} {
		t.Setenv(k, "")
	}
	if _, err := journal.Of(ada.store); err != journal.ErrNoHome {
		t.Errorf("without a home: %v, want ErrNoHome", err)
	}
}
