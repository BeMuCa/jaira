package inbox

import (
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Limits are how long an entry stays by itself: Seen after it was looked at, and
// Arrived after it came in, whichever is over first. 0 is for ever.
type Limits struct{ Seen, Arrived time.Duration }

// stays says that an entry is never taken away for its age. A question, an
// acceptance, a step still owed, a key nobody confirmed, a line under the reader's
// name and mail that cannot be read at all are open until they are settled, and then
// leave by themselves. A message is not deleted here: it has its own times on the
// remote, and acknowledging it is the reader's.
func stays(e Entry) bool {
	switch e.Kind {
	case Question, RejectRequest, Acceptance, AfterDone, ChatQuestion, NewKey, OwnLine, Message:
		return true
	}
	return strings.HasPrefix(e.Key, "mail:unreadable:")
}

// Upkeep is what a look at the entries found to write down with Keep.
type Upkeep struct {
	// Expired are the keys of the entries whose time is over, New and Looked those
	// whose time starts now: nobody wrote down when they came or were looked at,
	// because they are derived or a jaira older than this did it.
	Expired, New, Looked []string
	// Gone are the marks of derived entries that are gone, see ReadGone.
	Gone map[string]time.Time
}

// None says that there is nothing to write.
func (u Upkeep) None() bool { return len(u.Expired)+len(u.New)+len(u.Looked)+len(u.Gone) == 0 }

// Current is what the reader sees of st and the entries derived from the board
// (Visible), without what is over by l at now. It is the one place that decides
// this, for the board, 'jaira inbox' and the page alike. tickets and ms are what
// the entries were derived from.
func Current(s *ticket.Store, st State, derived []Entry, tickets []*ticket.Ticket, ms []*milestone.Milestone, l Limits, now time.Time) ([]Entry, Upkeep) {
	up := Upkeep{Gone: st.gone(s, derived, tickets, ms)}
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

// gone are the marks and times in st of derived entries that are gone for good.
// With them goes that one expired: when the same comes about again it is news.
func (st *State) gone(s *ticket.Store, derived []Entry, tickets []*ticket.Ticket, ms []*milestone.Milestone) map[string]time.Time {
	marks := map[string]time.Time{}
	for _, of := range []map[string]time.Time{st.Since, st.Read, st.Expired} {
		maps.Copy(marks, of)
	}
	return ReadGone(s, marks, derived, tickets, ms)
}

// Keep writes down what Current found. An expired entry leaves the inbox and its
// key is remembered, so that no fetch brings it back. It is not acknowledged: that
// would take the message it may be about off the remote.
func Keep(dir string, up Upkeep) error {
	return update(dir, func(st *State, now time.Time) {
		marks := []map[string]time.Time{st.Read, st.Since, st.Looked, st.Expired}
		for k, at := range up.Gone {
			// One set again since is left, and all that belongs to it.
			if slices.ContainsFunc(marks, func(of map[string]time.Time) bool { return of[k].Equal(at) }) {
				for _, of := range marks {
					delete(of, k)
				}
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
