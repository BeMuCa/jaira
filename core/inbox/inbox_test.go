package inbox

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

func entry(key, id string) Entry {
	return Entry{Key: key, Kind: Assigned, ID: id, From: "alex", At: time.Now()}
}

func keysOf(t *testing.T, dir string) []string {
	t.Helper()
	st, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, e := range st.Entries {
		keys = append(keys, e.Key)
	}
	return keys
}

func TestRecordThenLoadKeepsTheEntry(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := Record(dir, entry("assigned:AAAAAA:1", "AAAAAA")); err != nil {
		t.Fatal(err)
	}
	if got := keysOf(t, dir); len(got) != 1 || got[0] != "assigned:AAAAAA:1" {
		t.Errorf("keys %v, want the one recorded", got)
	}
}

func TestLoadOfAMissingInboxIsEmpty(t *testing.T) {
	t.Parallel()
	if got := keysOf(t, filepath.Join(t.TempDir(), "never")); len(got) != 0 {
		t.Errorf("keys %v in an inbox never written, want none", got)
	}
}

// The same key recorded twice (two fetches see the same change) is one entry.
func TestRecordDoesNotDuplicateAKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for i := 0; i < 2; i++ {
		if _, err := Record(dir, entry("assigned:AAAAAA:1", "AAAAAA")); err != nil {
			t.Fatal(err)
		}
	}
	if got := keysOf(t, dir); len(got) != 1 {
		t.Errorf("keys %v after recording the same key twice, want one", got)
	}
}

// An acked entry must not come back when another worktree fetches the same
// ref again with an older seen-state.
func TestAnAckedKeyDoesNotComeBack(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := Record(dir, entry("assigned:AAAAAA:1", "AAAAAA")); err != nil {
		t.Fatal(err)
	}
	if err := Ack(dir, "assigned:AAAAAA:1"); err != nil {
		t.Fatal(err)
	}
	if _, err := Record(dir, entry("assigned:AAAAAA:1", "AAAAAA")); err != nil {
		t.Fatal(err)
	}
	if got := keysOf(t, dir); len(got) != 0 {
		t.Errorf("keys %v after ack and re-record, want none", got)
	}
}

func TestAckTicketAcksOnlyThatTicket(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := Record(dir, entry("a", "AAAAAA"), entry("b", "BBBBBB")); err != nil {
		t.Fatal(err)
	}
	if err := AckTicket(dir, "AAAAAA"); err != nil {
		t.Fatal(err)
	}
	if got := keysOf(t, dir); len(got) != 1 || got[0] != "b" {
		t.Errorf("keys %v after acking AAAAAA, want only b", got)
	}
}

func TestAckOfAllKeysEmptiesTheInbox(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := Record(dir, entry("a", "AAAAAA"), entry("b", "BBBBBB")); err != nil {
		t.Fatal(err)
	}
	if err := Ack(dir, "a", "b"); err != nil {
		t.Fatal(err)
	}
	if got := keysOf(t, dir); len(got) != 0 {
		t.Errorf("keys %v after acking every key, want none", got)
	}
}

// Two processes recording at once must not lose each other's entries: each
// Record is a read-modify-write under the lock.
func TestConcurrentRecordLosesNothing(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	const writers, each = 3, 5
	var wg sync.WaitGroup
	errs := make(chan error, writers*each)
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < each; i++ {
				key := fmt.Sprintf("assigned:W%d:%d", w, i)
				if _, err := Record(dir, entry(key, "AAAAAA")); err != nil {
					errs <- err
				}
			}
		}(w)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if got := keysOf(t, dir); len(got) != writers*each {
		t.Errorf("%d entries after %d concurrent records, want %d", len(got), writers*each, writers*each)
	}
}

// An ack older than thirty days no longer needs to block a re-record, so the
// acked list is pruned on the next write.
func TestAckedKeysOlderThanThirtyDaysArePruned(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	old := time.Now().Add(-31 * 24 * time.Hour)
	raw, _ := json.Marshal(State{Acked: map[string]time.Time{"stale": old, "fresh": time.Now()}})
	if err := os.WriteFile(filepath.Join(dir, FileName), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Record(dir, entry("x", "AAAAAA")); err != nil {
		t.Fatal(err)
	}
	st, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := st.Acked["stale"]; ok {
		t.Errorf("acked key older than 30 days was kept")
	}
	if _, ok := st.Acked["fresh"]; !ok {
		t.Errorf("acked key from today was pruned")
	}
}

// Text from a person reaches the terminal, so control characters and ANSI
// escapes are removed and line breaks become spaces.
func TestCleanStripsControlsAndANSI(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"plain text", "plain text"},
		{"line one\nline two", "line one line two"},
		{"tab\there", "tab here"},
		{"\x1b[31mred\x1b[0m", "red"},
		{"bell\x07and\x00nul", "bellandnul"},
		{"  spaced  ", "spaced"},
		{"ümlaut ok", "ümlaut ok"},
		{"right\u202eto left", "rightto left"},
		{"zero\u200bwidth", "zerowidth"},
		{"bom\ufeffmark", "bommark"},
	} {
		if got := Clean(tc.in); got != tc.want {
			t.Errorf("Clean(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// A fetch writes its entries and the commits it read in one go, and a fetch
// with nothing new still writes the file: its Seen is the baseline the next
// worktree reads, and a ref the fetch no longer listed leaves it.
func TestRecordFetchWritesEntriesAndSeenTogether(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	added, err := RecordFetch(dir, map[string]string{"AAAAAA": "sha1"}, entry("a", "AAAAAA"))
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 1 {
		t.Fatalf("added %d entries, want 1", len(added))
	}
	if _, err := RecordFetch(dir, map[string]string{"BBBBBB": "sha2"}); err != nil {
		t.Fatal(err)
	}
	st, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Entries) != 1 || len(st.Seen) != 1 || st.Seen["BBBBBB"] != "sha2" {
		t.Errorf("state after two fetches: entries %d, seen %v; want one entry, only the ref the last fetch listed", len(st.Entries), st.Seen)
	}
	if err := NoteSeen(dir, "CCCCCC", "sha3"); err != nil {
		t.Fatal(err)
	}
	if st, err = Load(dir); err != nil {
		t.Fatal(err)
	}
	if len(st.Seen) != 2 || st.Seen["BBBBBB"] != "sha2" || st.Seen["CCCCCC"] != "sha3" {
		t.Errorf("seen after NoteSeen: %v; want both commits", st.Seen)
	}
}

// An inbox that holds only acks has not been fetched, and NoteSeen keeps it so.
func TestNoteSeenOnAnAckOnlyInboxKeepsSeenNil(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := Ack(dir, "some-key"); err != nil {
		t.Fatal(err)
	}
	if err := NoteSeen(dir, "AAAAAA", "sha1"); err != nil {
		t.Fatal(err)
	}
	st, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Seen != nil {
		t.Errorf("seen after NoteSeen on an ack-only inbox: %v; want nil", st.Seen)
	}
}

// A garbage inbox.json is moved to inbox.json.corrupt, replacing an older one,
// and Load reads it as an empty inbox instead of failing.
func TestALoadOfAnUnreadableInboxMovesItAsideAndReplacesAnOlderOne(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, FileName)
	if err := os.WriteFile(path+".corrupt", []byte("older"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := Load(dir)
	if err != nil {
		t.Fatalf("Load over an unreadable inbox: %v", err)
	}
	if len(st.Entries) != 0 || len(st.Seen) != 0 {
		t.Errorf("Load returned %+v, want an empty inbox", st)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("unreadable inbox.json still in place: %v", err)
	}
	moved, err := os.ReadFile(path + ".corrupt")
	if err != nil || string(moved) != "{not json" {
		t.Errorf("inbox.json.corrupt holds %q, %v; want the garbage", moved, err)
	}
}

// Opening a ticket acks its assignments and takeovers, but a message about the
// ticket waits until it is acked in the inbox list.
func TestAckTicketAssignmentsLeavesMessagesAboutTheTicket(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	msg := Entry{Key: "msg:about-a", Kind: Message, ID: "AAAAAA", From: "alex", At: time.Now(), Text: "look"}
	if _, err := Record(dir, entry("assigned:a", "AAAAAA"), msg); err != nil {
		t.Fatal(err)
	}
	if err := AckTicketAssignments(dir, "AAAAAA"); err != nil {
		t.Fatal(err)
	}
	if got := keysOf(t, dir); len(got) != 1 || got[0] != "msg:about-a" {
		t.Errorf("keys %v after AckTicketAssignments, want only the message about AAAAAA", got)
	}
}

// Only assignments and takeovers are acked: a give-back, a comment on a pull
// request and a message about the ticket all stay until they are read.
func TestAckTicketAssignmentsAcksOnlyAssignedAndTaken(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	about := func(key string, kind Kind) Entry {
		return Entry{Key: key, Kind: kind, ID: "AAAAAA", From: "alex", At: time.Now()}
	}
	if _, err := Record(dir,
		about("assigned:a", Assigned), about("taken:a", Taken),
		about("gave:a", GaveBack), about("comment:a", PRComment), about("msg:a", Message),
	); err != nil {
		t.Fatal(err)
	}
	if err := AckTicketAssignments(dir, "AAAAAA"); err != nil {
		t.Fatal(err)
	}
	got := keysOf(t, dir)
	slices.Sort(got)
	if want := []string{"comment:a", "gave:a", "msg:a"}; !slices.Equal(got, want) {
		t.Errorf("keys %v after AckTicketAssignments, want %v", got, want)
	}
	st, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"assigned:a", "taken:a"} {
		if _, ok := st.Acked[k]; !ok {
			t.Errorf("%s was not acked by AckTicketAssignments", k)
		}
	}
}

// A derived kind's acked key stays for good: it is what keeps a still-true
// question or pull-request-ready hidden, so pruneAfter must not drop it.
func TestAckedDerivedKeysAreNotPruned(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	old := time.Now().Add(-31 * 24 * time.Hour)
	raw, _ := json.Marshal(State{Acked: map[string]time.Time{"pr_ready:AAAAAA": old, ChatQuestionKey + "1": old}})
	if err := os.WriteFile(filepath.Join(dir, FileName), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Record(dir, entry("x", "BBBBBB")); err != nil {
		t.Fatal(err)
	}
	st, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"pr_ready:AAAAAA", ChatQuestionKey + "1"} {
		if _, ok := st.Acked[k]; !ok {
			t.Errorf("acked %s aged 31 days was pruned; it would come back", k)
		}
	}
}

func TestEveryKindHasAMarkerAndABlock(t *testing.T) {
	yours := map[Kind]bool{Question: true, RejectRequest: true, Acceptance: true, Assigned: true, GaveBack: true,
		Rejected: true, Message: true, PRReady: true, PRComment: true, PRAssigned: true, PRReview: true}
	for _, k := range []Kind{Assigned, Taken, Message, Question, RejectRequest, Acceptance, PRReady, MilestoneDone,
		GaveBack, Rejected, NewMilestone, NewEpic, Roadmap, PRComment, PRMerged, PRClosed, PRAssigned, PRReview} {
		if mk := Marker(k); len(mk) != 1 || mk == " " || mk[0] > 0x7e {
			t.Errorf("Marker(%s) = %q, want one printable ASCII character", k, mk)
		}
		if YourMove(k) != yours[k] {
			t.Errorf("YourMove(%s) = %v, want %v", k, YourMove(k), yours[k])
		}
	}
}

// Two processes at once, a fetch recording and a board marking: neither loses
// what the other wrote.
func TestMarkReadBesideARecordLosesNothing(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	const n = 20
	var first []Entry
	for i := range n {
		first = append(first, entry(fmt.Sprintf("old%d", i), "AAAAAA"))
	}
	if _, err := Record(dir, first...); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if err := MarkRead(dir, first[i]); err != nil {
				t.Error(err)
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := Record(dir, entry(fmt.Sprintf("new%d", i), "BBBBBB")); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	st, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Entries) != 2*n || len(st.Read) != n {
		t.Errorf("%d entries and %d read keys, want %d and %d", len(st.Entries), len(st.Read), 2*n, n)
	}
}

// A read mark goes when its entry does. A derived entry is not in the file, so
// its mark stays, however old, until it is acked or found gone (ForgetRead); one
// set again since is left.
func TestReadMarksGoWithTheirEntry(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	old := time.Now().Add(-10 * pruneAfter)
	a, b := entry("a", "AAAAAA"), entry("b", "BBBBBB")
	derived := func(key string) Entry { return Entry{Key: key, At: old} }
	if _, err := Record(dir, a, b); err != nil {
		t.Fatal(err)
	}
	want := func(when string, keys ...string) {
		t.Helper()
		st, err := Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if got := slices.Sorted(maps.Keys(st.Read)); !slices.Equal(got, keys) {
			t.Errorf("%s: read marks %v, want %v", when, got, keys)
		}
	}
	if err := MarkRead(dir, a, b, derived("gone"), derived("pr_ready:AAAAAA"), derived("question:AAAAAA:1"), derived("question:AAAAAA:2")); err != nil {
		t.Fatal(err)
	}
	want("marked", "a", "b", "pr_ready:AAAAAA", "question:AAAAAA:1", "question:AAAAAA:2")
	if err := Ack(dir, "a", "pr_ready:AAAAAA"); err != nil {
		t.Fatal(err)
	}
	want("two acked", "b", "question:AAAAAA:1", "question:AAAAAA:2")
	if err := ForgetRead(dir, map[string]time.Time{"question:AAAAAA:1": old, "question:AAAAAA:2": old.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	want("one gone, one marked again", "b", "question:AAAAAA:2")
}

// Every kind is in one section, the sections that ask something of the reader
// come first, and a kind this version does not know comes last.
func TestEveryKindHasOneSection(t *testing.T) {
	all := []Kind{Assigned, Taken, Message, Question, RejectRequest, Acceptance, PRReady, MilestoneDone, GaveBack,
		Rejected, NewMilestone, NewEpic, Roadmap, PRComment, PRMerged, PRClosed, PRAssigned, PRReview}
	in := map[Kind]int{}
	fyi := false
	for _, s := range sections {
		for _, k := range s.kinds {
			in[k]++
			if !YourMove(k) {
				fyi = true
			} else if fyi {
				t.Errorf("%s asks something and is listed under %s, below what does not", k, s.title)
			}
		}
	}
	for _, k := range all {
		if in[k] != 1 {
			t.Errorf("%s is in %d sections, want 1", k, in[k])
		}
	}
	if order, title := Section("from_a_newer_jaira"); order != len(sections) || title != "OTHER" {
		t.Errorf("an unknown kind is under %q at %d, want OTHER at the end", title, order)
	}
}
