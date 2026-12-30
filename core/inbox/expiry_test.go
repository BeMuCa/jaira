package inbox

import (
	"slices"
	"testing"
	"time"
)

var defaults = Limits{Seen: 3 * 24 * time.Hour, Arrived: 30 * 24 * time.Hour}

const day = 24 * time.Hour

func sortedKeys(entries []Entry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, e.Key)
	}
	slices.Sort(out)
	return out
}

// An entry leaves 3 days after it was looked at or 30 after it came in, whichever
// is first, and with a limit of 0 not for that reason.
func TestCurrentLeavesOutWhatIsOver(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	for _, c := range []struct {
		name         string
		came, looked time.Duration // 0 is not known
		limits       Limits
		stays        bool
	}{
		{"new", time.Hour, 0, defaults, true},
		{"not seen, day 29", 30*day - time.Second, 0, defaults, true},
		{"not seen, day 30", 30 * day, 0, defaults, false},
		{"seen, day 2", 5 * day, 3*day - time.Second, defaults, true},
		{"seen, day 3", 5 * day, 3 * day, defaults, false},
		{"seen just now, day 30", 30 * day, time.Minute, defaults, false},
		{"seen is for ever", 20 * day, 19 * day, Limits{Arrived: 30 * day}, true},
		{"arrived is for ever", 400 * day, 0, Limits{Seen: 3 * day}, true},
		{"both are for ever", 400 * day, 399 * day, Limits{}, true},
		{"came at a time that is ahead", -40 * day, -39 * day, defaults, true},
	} {
		st := State{Entries: []Entry{{Key: "e", Kind: Taken, At: ago(400 * day)}}, Since: map[string]time.Time{"e": ago(c.came)}, Looked: map[string]time.Time{}, Read: map[string]time.Time{}}
		if c.looked != 0 {
			st.Read["e"], st.Looked["e"] = ago(400*day), ago(c.looked)
		}
		got, up := Current(st, nil, c.limits, now)
		if (len(got) == 1) != c.stays || (len(up.Expired) == 0) != c.stays || len(up.New)+len(up.Looked) != 0 {
			t.Errorf("%s: %d entries, upkeep %+v; want it to stay: %v", c.name, len(got), up, c.stays)
		}
	}
}

// What nobody wrote a time down for starts now, however old it says it is: a jaira
// older than this recorded it.
func TestAnEntryWithoutATimeStartsNow(t *testing.T) {
	dir := t.TempDir()
	old := time.Now().Add(-400 * day)
	if err := update(dir, func(st *State, _ time.Time) {
		st.Entries = []Entry{{Key: "a", Kind: Taken, At: old}, {Key: "b", Kind: PRMerged, At: old}}
		st.Read["b"] = old
	}); err != nil {
		t.Fatal(err)
	}
	look := func(now time.Time) ([]string, Upkeep) {
		t.Helper()
		st, err := Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		entries, up := Current(*st, nil, defaults, now)
		return sortedKeys(entries), up
	}
	got, up := look(time.Now())
	if want := []string{"a", "b"}; !slices.Equal(got, want) || len(up.New) != 2 || !slices.Equal(up.Looked, []string{"b"}) {
		t.Fatalf("first look: %v, upkeep %+v; want %v and all of them started", got, up, want)
	}
	if err := Keep(dir, up); err != nil {
		t.Fatal(err)
	}
	if _, up = look(time.Now()); !up.None() {
		t.Errorf("the second look has something to write again: %+v", up)
	}
	if got, _ = look(time.Now().Add(4 * day)); !slices.Equal(got, []string{"a"}) {
		t.Errorf("4 days later: %v, want the seen one gone", got)
	}
	if got, up = look(time.Now().Add(31 * day)); len(got) != 0 {
		t.Errorf("31 days later: %v, want none", got)
	}
	if err := Keep(dir, up); err != nil {
		t.Fatal(err)
	}
	if got, up = look(time.Now()); len(got) != 0 || !up.None() {
		t.Errorf("after it was written: %v, upkeep %+v; want none for good", got, up)
	}
	st, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Entries)+len(st.Since)+len(st.Looked)+len(st.Read)+len(st.Acked) != 0 {
		t.Errorf("an expired entry left something, or counts as acknowledged: %+v", st)
	}
}

// What is open stays whatever its age and leaves no expiry behind, so the same state
// is there when it comes about again, in whichever worktree. That is everything the
// board implies and every fault that lasts. Messages only the reader takes away.
func TestWhatIsOpenDoesNotExpire(t *testing.T) {
	now := time.Now()
	open := []Entry{{Key: "k", Kind: NewKey}, {Key: "k", Kind: OwnLine}, {Key: "k", Kind: Message},
		{Key: "mail:unreadable:1", Kind: Unopened}, {Key: "control:failed:1", Kind: RefusedCommand}, {Key: "control:unreadable:1", Kind: RefusedCommand}}
	for _, prefix := range derivedKeyPrefixes {
		open = append(open, Entry{Key: prefix + "1"})
	}
	for _, e := range open {
		long := map[string]time.Time{e.Key: now.Add(-400 * day)}
		if got, up := Current(State{Read: long, Looked: long, Since: long}, []Entry{e}, defaults, now); len(got) != 1 || !up.None() {
			t.Errorf("%s %s: %d entries, upkeep %+v; want it to stay", e.Key, e.Kind, len(got), up)
		}
	}
}

// A fetch that finds an expired entry again does not bring it back, for as long as
// fetches find it, and does not call it news.
func TestAnExpiredEntryDoesNotComeBack(t *testing.T) {
	dir := t.TempDir()
	e := Entry{Key: "forged:a/b:signature:1", Kind: Forged, At: time.Now()}
	if _, err := Record(dir, e); err != nil {
		t.Fatal(err)
	}
	if err := Keep(dir, Upkeep{Expired: []string{e.Key}}); err != nil {
		t.Fatal(err)
	}
	age := func(d time.Duration) {
		t.Helper()
		if err := update(dir, func(st *State, now time.Time) { st.Expired[e.Key] = now.Add(-d) }); err != nil {
			t.Fatal(err)
		}
	}
	for range 3 {
		age(20 * day)
		added, err := RecordFetch(dir, map[string]string{}, e)
		if err != nil {
			t.Fatal(err)
		}
		st, err := Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(added)+len(st.Entries) != 0 {
			t.Fatalf("the entry is back: added %v, waiting %v", added, st.Entries)
		}
	}
	age(31 * day)
	if st, err := Load(dir); err != nil || len(st.Expired) != 0 {
		t.Errorf("a key no fetch found for 30 days is still remembered: %v, %v", st.Expired, err)
	}
}
