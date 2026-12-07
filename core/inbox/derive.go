package inbox

import (
	"crypto/sha1"
	"encoding/hex"
	"sort"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/ticket"
)

// The lanes a derived entry waits in.
const (
	laneHuman   = "human"
	laneSignoff = "signoff"
)

// MilestoneState is what Derive needs to know about one milestone: its tickets
// by ID, and whether it is filed away (a filed milestone is finished and gone
// from the board).
type MilestoneState struct {
	ID      string
	Name    string
	Tickets []string
	Filed   bool
}

// DeriveInput is the board state Derive reads. Mine says whether a name is the
// person reading, aliases included. Terminal says whether a ticket is in the
// terminal lane of its board. Filed says whether a ticket that is not in
// Tickets is filed away in the logbook; a milestone member that is in neither
// is not finished. Now stands in for the time of a milestone none of whose
// tickets is on the board any more. HasPR says whether the poll record knows a
// pull request for a ticket, open, merged or closed; nil knows none.
type DeriveInput struct {
	Tickets    []*ticket.Ticket
	Milestones []MilestoneState
	Mine       func(name string) bool
	Terminal   func(t *ticket.Ticket) bool
	Filed      func(id string) bool
	HasPR      func(id string) bool
	Now        time.Time
}

// Derive returns the entries the board state implies, computed fresh on each
// read so that they vanish when the state goes away: a question answered, a
// ticket accepted or filed. Each carries a key; an acked key stays hidden until
// the key changes (see Visible). Ticket kinds fire only for tickets the reader
// holds; milestone_done is the same for everybody.
func Derive(in DeriveInput) []Entry {
	onBoard := map[string]*ticket.Ticket{}
	for _, t := range in.Tickets {
		onBoard[t.ID] = t
	}
	inOpen := map[string]bool{}
	for _, m := range in.Milestones {
		if m.Filed {
			continue
		}
		for _, id := range m.Tickets {
			inOpen[id] = true
		}
	}

	var out []Entry
	for _, t := range in.Tickets {
		if !mineTicket(t, in.Mine) {
			continue
		}
		if t.Status == laneHuman && t.Question != "" {
			kind := Question
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(t.Question)), "reject?") {
				kind = RejectRequest
			}
			out = append(out, Entry{
				Key:  "question:" + t.ID + ":" + shortHash(t.Question),
				Kind: kind, ID: t.ID, Title: t.Title,
				From: t.UpdatedBy, At: t.UpdatedAt, Text: t.Question,
			})
		}
		if t.Status == laneSignoff {
			out = append(out, Entry{
				Key:  "acceptance:" + t.ID + ":" + shortHash(t.Status+"|"+t.Outcome.What+"|"+t.ReviewSummary),
				Kind: Acceptance, ID: t.ID, Title: t.Title,
				From: t.UpdatedBy, At: t.UpdatedAt,
			})
		}
		if in.Terminal(t) && !inOpen[t.ID] && (in.HasPR == nil || !in.HasPR(t.ID)) {
			out = append(out, Entry{
				Key:  "pr_ready:" + t.ID,
				Kind: PRReady, ID: t.ID, Title: t.Title,
				From: t.UpdatedBy, At: t.UpdatedAt,
			})
		}
	}

	for _, m := range in.Milestones {
		if m.Filed || len(m.Tickets) == 0 {
			continue
		}
		done := true
		var latest time.Time
		for _, id := range m.Tickets {
			t, ok := onBoard[id]
			if !ok {
				if in.Filed != nil && in.Filed(id) {
					continue // filed away: finished
				}
				done = false
				break
			}
			if !in.Terminal(t) {
				done = false
				break
			}
			if t.UpdatedAt.After(latest) {
				latest = t.UpdatedAt
			}
		}
		if !done {
			continue
		}
		at := latest
		if at.IsZero() {
			at = in.Now
		}
		out = append(out, Entry{
			Key:  "milestone_done:" + m.ID,
			Kind: MilestoneDone, Title: m.Name, At: at,
		})
	}
	return out
}

// DeriveBoard is Derive over the whole repository: tickets is every board's
// tickets, each judged by the terminal lane of its own board; ms is every
// milestone; a ticket filed away is read from the store's logbook, only once a
// milestone has a member that is not on the board. mine is the reader's name test;
// hasPR says which tickets the poll record knows a pull request for.
func DeriveBoard(s *ticket.Store, tickets []*ticket.Ticket, ms []*milestone.Milestone, mine func(string) bool, hasPR func(id string) bool, now time.Time) []Entry {
	states := make([]MilestoneState, 0, len(ms))
	for _, m := range ms {
		states = append(states, MilestoneState{ID: m.ID, Name: m.Name, Tickets: m.Members(), Filed: m.Filed()})
	}
	var filedAway map[string]string
	return Derive(DeriveInput{
		Tickets:    tickets,
		Milestones: states,
		Mine:       mine,
		Terminal:   boardTerminal(s.Root),
		HasPR:      hasPR,
		Filed: func(id string) bool {
			if filedAway == nil {
				filedAway = s.FiledAwayIDs()
			}
			_, ok := filedAway[id]
			return ok
		},
		Now: now,
	})
}

// boardTerminal says whether a ticket is in the terminal lane of its own board.
// A board's lanes are read on first use and kept for the rest of the returned
// func's life; a board whose lanes cannot be read has no terminal lane, so
// nothing on it is finished.
func boardTerminal(root string) func(*ticket.Ticket) bool {
	sets := map[string]*lane.Set{}
	return func(t *ticket.Ticket) bool {
		b := lane.BoardOf(t)
		set, ok := sets[b]
		if !ok {
			if loaded, err := lane.LoadBoard(root, b); err == nil {
				set = loaded
			}
			sets[b] = set
		}
		if set == nil {
			return false
		}
		term := set.Terminal()
		return term != nil && t.Status == term.ID
	}
}

// mineTicket says whether the reader holds the ticket: its assignee, or, when
// there is none, its creator.
func mineTicket(t *ticket.Ticket, mine func(string) bool) bool {
	if t.Assignee != "" {
		return mine(t.Assignee)
	}
	return t.Creator != "" && mine(t.Creator)
}

// derivedKeyPrefixes are the key prefixes Derive gives its kinds. An acked
// derived key is kept past pruneAfter: it is what keeps a still-true entry hidden.
var derivedKeyPrefixes = []string{"question:", "acceptance:", "pr_ready:", "milestone_done:"}

func isDerivedKey(k string) bool {
	for _, p := range derivedKeyPrefixes {
		if strings.HasPrefix(k, p) {
			return true
		}
	}
	return false
}

// shortHash is the first eight hex digits of the SHA-1 of s, as slug.go uses.
// It changes whenever s changes, which is what re-notifies a new question or a
// new round of review.
func shortHash(s string) string {
	sum := sha1.Sum([]byte(s))
	return hex.EncodeToString(sum[:])[:8]
}

// Visible is what the reader sees: the recorded entries, and the derived ones
// whose key is not acked, newest first. A derived entry whose key a recorded
// entry already carries is shown once.
func Visible(st State, derived []Entry) []Entry {
	out := make([]Entry, 0, len(st.Entries)+len(derived))
	have := map[string]bool{}
	for _, e := range st.Entries {
		have[e.Key] = true
		out = append(out, e)
	}
	for _, e := range derived {
		if _, acked := st.Acked[e.Key]; acked || have[e.Key] {
			continue
		}
		have[e.Key] = true
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out
}
