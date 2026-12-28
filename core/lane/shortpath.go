package lane

import (
	"fmt"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// BugfixSkipsLane is the bugfix-skips value that leaves the whole lane out.
const BugfixSkipsLane = "lane"

// huntOutput is the output a lane that runs the bug hunt owes.
const huntOutput = "hunt-verdict"

// LeftOut reports a lane the short path t is on walks past.
func (l *Lane) LeftOut(t *ticket.Ticket) bool {
	return t.Bugfix() && slices.Contains(l.BugfixSkips, BugfixSkipsLane)
}

// Owes lists the outputs this lane owes for t: what it declares, less what a
// ticket on the short path leaves out.
func (l *Lane) Owes(t *ticket.Ticket) []string {
	if !t.Bugfix() || len(l.BugfixSkips) == 0 {
		return l.OutputProduces
	}
	if l.LeftOut(t) {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(l.OutputProduces), func(f string) bool {
		return slices.Contains(l.BugfixSkips, f)
	})
}

// chosen reports a lane that needs no option, or whose option t ticked.
func (l *Lane) chosen(t *ticket.Ticket) bool {
	return l.RequiresOption == "" || t.OptionSet(l.RequiresOption)
}

// HasShortPath reports a board whose lane files leave something out for a
// ticket on the short path. One written before the key has none, and there the
// path would change nothing.
func (s *Set) HasShortPath() bool {
	return slices.ContainsFunc(s.Lanes, func(l *Lane) bool { return len(l.BugfixSkips) > 0 })
}

// RunsHunts reports a board on which a lane owes a hunt-verdict for t.
func (s *Set) RunsHunts(t *ticket.Ticket) bool {
	return slices.ContainsFunc(s.Lanes, func(l *Lane) bool { return slices.Contains(l.Owes(t), huntOutput) })
}

// HuntLeftOut reports a ticket whose short path runs no bug hunt.
func (s *Set) HuntLeftOut(t *ticket.Ticket) bool { return t.Bugfix() && !s.RunsHunts(t) }

// NotChecked names what the short path t is on leaves unchecked, in board
// order: the lanes after the work that it walks past, and the bug hunt. Empty
// for a ticket on the full path. A step before the work (a plan) is no check
// and is not listed.
func (s *Set) NotChecked(t *ticket.Ticket) []string {
	out := []string{}
	if !t.Bugfix() {
		return out
	}
	for _, l := range s.Lanes[s.workLane()+1:] {
		if !l.chosen(t) {
			continue
		}
		if l.LeftOut(t) {
			out = append(out, l.ID)
			continue
		}
		for _, f := range l.BugfixSkips {
			if f != huntOutput {
				out = append(out, f)
			}
		}
	}
	if s.HuntLeftOut(t) {
		out = append(out, "bug hunt")
	}
	return out
}

// FullPathFrom is the lane a ticket that leaves the short path goes to: the
// first one after the work that left something out, so that nothing the full
// path checks stays unchecked. nil when the board leaves nothing out there.
// A lane whose option t leaves unticked is not on its full path either.
func (s *Set) FullPathFrom(t *ticket.Ticket) *Lane {
	for _, l := range s.Lanes[s.workLane()+1:] {
		if len(l.BugfixSkips) > 0 && l.chosen(t) {
			return l
		}
	}
	return nil
}

// CameTo is the lane t has come to: the one it is in, or for a parked ticket the
// one it parked from, since the parking lane's place on the board says nothing
// about what t went through. "" when a parked ticket does not say, or names a
// lane this board lacks: the caller then has to take the strict side.
func (s *Set) CameTo(t *ticket.Ticket) string {
	cur, ok := s.Get(t.Status)
	if !ok || !cur.RequiresBlockedReason {
		return t.Status
	}
	if t.Doc() == nil {
		return ""
	}
	from, _, err := t.Doc().Scalar(ticket.FieldParkedFrom)
	from = strings.TrimSpace(from)
	if err != nil || s.Index(from) < 0 {
		return ""
	}
	return from
}

// PastWork reports a lane after the one the work is done in.
func (s *Set) PastWork(id string) bool { return s.Index(id) > s.workLane() }

// workLane is the position of the lane the work is done in, the last that
// produces the outcome, or -1.
func (s *Set) workLane() int {
	at := -1
	for i, l := range s.Lanes {
		if slices.Contains(l.OutputProduces, ticket.FieldOutcomeWhat) {
			at = i
		}
	}
	return at
}

// protectShortPath takes bugfix-skips off a lane the short path must keep: the
// work itself, the review by a fresh agent, a person's lane and the terminal
// one. The key is dropped and said rather than the lane refused, so a mistake
// in it costs a check run too many and never one too few.
func protectShortPath(lanes []*Lane) []string {
	var warnings []string
	for _, l := range lanes {
		keep := l.Context == ContextFresh || l.RequiresHumanExit || l.Terminal || l.RequiresNonModelSignal ||
			slices.Contains(l.OutputProduces, ticket.FieldOutcomeWhat)
		if len(l.BugfixSkips) > 0 && keep {
			l.BugfixSkips = nil
			warnings = append(warnings, fmt.Sprintf(
				"lane %s: bugfix-skips is ignored: the short path keeps the work, the fresh review, a person's lane and the terminal lane", l.ID))
		}
	}
	return warnings
}
