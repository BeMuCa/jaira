package inbox

import (
	"crypto/sha1"
	"encoding/hex"
	"slices"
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
	Created time.Time
}

// DeriveInput is the board state Derive reads. Mine says whether a name is the
// person reading, aliases included. Terminal says whether a ticket is in the
// terminal lane of its board. Filed says whether a ticket that is not in
// Tickets is filed away in the logbook, and when it last changed; a milestone member that is in neither
// is not finished. HasPR says whether the poll record knows a
// pull request for a ticket, open, merged or closed; nil knows none.
type DeriveInput struct {
	Tickets    []*ticket.Ticket
	Milestones []MilestoneState
	Mine       func(name string) bool
	Terminal   func(t *ticket.Ticket) bool
	Filed      func(id string) (changed time.Time, ok bool)
	HasPR      func(id string) bool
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
			switch {
			case t.IsRejectRequest():
				kind = RejectRequest
			case t.QuestionKind == ticket.KindTask:
				kind = Task
			case t.QuestionKind == ticket.KindInfo:
				kind = Info
			}
			out = append(out, Entry{
				Key:  "question:" + t.ID + ":" + shortHash(ticket.JoinQuestion(t.QuestionKind, t.Question)),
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
		if owes := t.AfterDoneRefusal(); owes != nil && in.Terminal(t) {
			steps := strings.Join(owes.Open, "; ")
			out = append(out, Entry{
				Key:  "after_done:" + t.ID + ":" + shortHash(steps),
				Kind: AfterDone, ID: t.ID, Title: t.Title,
				From: t.UpdatedBy, At: t.UpdatedAt, Text: steps,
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
				var at time.Time
				if in.Filed != nil {
					at, ok = in.Filed(id)
				}
				if !ok {
					done = false
					break
				}
				if at.After(latest) {
					latest = at
				}
				continue // filed away: finished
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
			at = m.Created // no ticket of it says when it changed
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
func DeriveBoard(s *ticket.Store, tickets []*ticket.Ticket, ms []*milestone.Milestone, mine func(string) bool, hasPR func(id string) bool) []Entry {
	states := make([]MilestoneState, 0, len(ms))
	for _, m := range ms {
		states = append(states, MilestoneState{ID: m.ID, Name: m.Name, Tickets: m.Members(), Filed: m.Filed(), Created: m.CreatedAt})
	}
	var filedAway map[string]string
	return Derive(DeriveInput{
		Tickets:    tickets,
		Milestones: states,
		Mine:       mine,
		Terminal:   boardTerminal(s.Root, false),
		HasPR:      hasPR,
		Filed: func(id string) (time.Time, bool) {
			if filedAway == nil {
				filedAway = s.FiledAwayIDs()
			}
			path, ok := filedAway[id]
			if !ok {
				return time.Time{}, false
			}
			t, err := ticket.LoadHeader(path)
			if err != nil {
				return time.Time{}, true
			}
			return t.UpdatedAt, true
		},
	})
}

// ReadGone picks from the read marks those of derived entries that are gone for
// good, so that the marks stay bounded by what exists. An entry merely missing
// from derived is not gone: the board state may have been read in part, or this
// worktree may hold an older copy than the one the entry was read in. It is gone
// when the board says so: its ticket changed after the mark and implies the entry
// no more, whoever holds it; its milestone has a ticket that is open again; or
// either has been filed away or rejected.
func ReadGone(s *ticket.Store, read map[string]time.Time, derived []Entry, tickets []*ticket.Ticket, ms []*milestone.Milestone) map[string]time.Time {
	left := map[string]time.Time{}
	for k, at := range read {
		if isDerivedKey(k) && !slices.ContainsFunc(derived, func(e Entry) bool { return e.Key == k }) {
			left[k] = at
		}
	}
	if len(left) == 0 {
		return nil
	}
	terminal := boardTerminal(s.Root, true)
	implied := map[string]bool{}
	for _, e := range Derive(DeriveInput{Tickets: tickets, Mine: func(string) bool { return true }, Terminal: terminal}) {
		implied[e.Key] = true
	}
	onBoard := map[string]*ticket.Ticket{}
	for _, t := range tickets {
		onBoard[t.ID] = t
	}
	milestones := map[string]*milestone.Milestone{}
	for _, m := range ms {
		milestones[m.ID] = m
	}
	filed := s.FiledAwayIDs()
	for _, t := range s.RejectedOffBoard() {
		filed[t.ID] = t.Path
	}
	gone := map[string]time.Time{}
	for k, at := range left {
		kind, rest, _ := strings.Cut(k, ":")
		id, _, _ := strings.Cut(rest, ":")
		isGone := false
		if kind == "milestone_done" {
			if m := milestones[id]; m == nil {
				isGone = milestoneFiled(s, id)
			} else {
				isGone = slices.ContainsFunc(m.Members(), func(id string) bool {
					t := onBoard[id]
					return t != nil && !terminal(t) && t.UpdatedAt.After(at)
				})
			}
		} else if t := onBoard[id]; t != nil {
			isGone = !implied[k] && t.UpdatedAt.After(at)
		} else {
			_, isGone = filed[id]
		}
		if isGone {
			gone[k] = at
		}
	}
	return gone
}

// milestoneFiled says whether a milestone that is not on the board is filed away:
// its file is in the logbook, or lies marked beside the board's.
func milestoneFiled(s *ticket.Store, id string) bool {
	_, _, ok := s.FiledMilestone(func(base string) bool {
		_, fileID, _ := milestone.FileIdentity(base)
		return fileID == id
	})
	if ok {
		return true
	}
	m, err := milestone.Load(s.Root, id)
	return err == nil && m.Filed()
}

// boardTerminal says whether a ticket is in the terminal lane of its own board.
// A board's lanes are read on first use and kept for the rest of the returned
// func's life; for a board whose lanes cannot be read the answer is unreadable.
func boardTerminal(root string, unreadable bool) func(*ticket.Ticket) bool {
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
			return unreadable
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

// derivedKeyPrefixes are the key prefixes Derive and WithChat give their kinds. An
// acked derived key is kept past pruneAfter: it is what keeps a still-true entry
// hidden.
var derivedKeyPrefixes = []string{"question:", "acceptance:", "pr_ready:", "milestone_done:", "after_done:", chatPrefix}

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
