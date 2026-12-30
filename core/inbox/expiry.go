package inbox

import (
	"slices"
	"strings"
	"time"
)

// Limits are how long an entry stays by itself: Seen after it was looked at, and
// Arrived after it came in, whichever is over first. 0 is for ever.
type Limits struct{ Seen, Arrived time.Duration }

// lasting are the prefixes of the keys of faults that a fetch reports again for as
// long as they last.
var lasting = []string{"mail:unreadable:", "control:unreadable:", "control:failed:"}

// stays says that an entry is never taken away for its age. What the board implies
// (Derive, WithChat) is open until it is settled and then leaves by itself; its key
// does not tell one time from the next, so an expiry would hide the next one too. So
// are a key nobody confirmed, a line under the reader's name and a lasting fault. A
// message is not deleted here: it has its own times on the remote, and acknowledging
// it is the reader's.
func stays(e Entry) bool {
	return e.Kind == NewKey || e.Kind == OwnLine || e.Kind == Message || isDerivedKey(e.Key) ||
		slices.ContainsFunc(lasting, func(prefix string) bool { return strings.HasPrefix(e.Key, prefix) })
}

// Upkeep is what a look at the entries found to write down with Keep.
type Upkeep struct {
	// Expired are the keys of the entries whose time is over, New and Looked those
	// whose time starts now: a jaira older than this recorded them or marked them read
	// without it.
	Expired, New, Looked []string
	// Gone are the read marks of derived entries that are gone, see ReadGone.
	Gone map[string]time.Time
}

// None says that there is nothing to write.
func (u Upkeep) None() bool { return len(u.Expired)+len(u.New)+len(u.Looked)+len(u.Gone) == 0 }

// Current is what the reader sees of st and the entries derived from the board
// (Visible), without what is over by l at now. It is the one place that decides
// this, for the board, 'jaira inbox' and the page alike.
func Current(st State, derived []Entry, l Limits, now time.Time) ([]Entry, Upkeep) {
	var up Upkeep
	over := func(at time.Time, after time.Duration) bool { return after > 0 && now.Sub(at) >= after }
	out := slices.DeleteFunc(Visible(st, derived), func(e Entry) bool {
		if stays(e) {
			return false
		}
		came, hasCome := st.Since[e.Key]
		if !hasCome {
			up.New = append(up.New, e.Key)
		}
		looked, hasLooked := st.Looked[e.Key]
		if _, read := st.Read[e.Key]; read && !hasLooked {
			up.Looked = append(up.Looked, e.Key)
		}
		if hasCome && over(came, l.Arrived) || hasLooked && over(looked, l.Seen) {
			up.Expired = append(up.Expired, e.Key)
			return true
		}
		return false
	})
	return out, up
}

// Keep writes down what Current found. An expired entry leaves the inbox and its
// key is remembered, so that no fetch brings it back. It is not acknowledged: that
// would take the message it may be about off the remote. A read mark set again since
// it was found gone is left.
func Keep(dir string, up Upkeep) error {
	return update(dir, func(st *State, now time.Time) {
		for k, at := range up.Gone {
			if st.Read[k].Equal(at) {
				delete(st.Read, k)
			}
		}
		start := func(of map[string]time.Time, keys []string) {
			for _, k := range keys {
				if _, ok := of[k]; !ok {
					of[k] = now
				}
			}
		}
		start(st.Since, up.New)
		start(st.Looked, up.Looked)
		start(st.Expired, up.Expired)
		st.Entries = slices.DeleteFunc(st.Entries, func(e Entry) bool { return slices.Contains(up.Expired, e.Key) })
	})
}
