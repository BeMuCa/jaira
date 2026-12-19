package cli

import (
	"time"

	"github.com/BeMuCa/jaira/core/gate"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
)

// fileReminder and the logbook window below mirror the terminal board's
// (tui fileReminder): finished tickets pile up in the terminal lane, and past
// this many the board says so.
const fileReminder = 10

// The kinds of animated band a card carries, as the terminal board's snake.
const (
	bandNone   = ""
	bandAgent  = "agent"
	bandReview = "review"
	bandHuman  = "human"
)

// cardFlags is what a card says that needs a rule the page must not repeat:
// the gate's, the lane's, the claim's and the identity's. The page draws the
// rest from the ticket itself.
func cardFlags(t *ticket.Ticket, set *lane.Set, env gate.Env, isMe func(string) bool) map[string]any {
	l, ok := set.Get(t.Status)
	planDone, planTotal := settled(t.PlanItems)
	dodDone, dodTotal := settled(t.DoDItems)
	c := map[string]any{
		"blocked":       len(t.BlockedBy) > 0 && !gate.Actionable(env, t),
		"unworked":      ok && l.Agentic && len(gate.OutputOwed(l, t)) > 0,
		"band":          bandOf(l, ok, t),
		"assignee_me":   isMe(t.Assignee),
		"updated_by_me": isMe(t.UpdatedBy),
		"plan_done":     planDone, "plan_total": planTotal,
		"dod_done": dodDone, "dod_total": dodTotal,
	}
	return c
}

func settled(items []ticket.DoDItem) (done, total int) {
	for _, it := range items {
		if it.Settled() {
			done++
		}
	}
	return done, len(items)
}

// bandOf is the terminal board's snakeOf: a ticket in a lane that waits on a
// person carries a band whoever holds it, otherwise only a live claim does,
// in review's colour when the lane runs in a fresh context. A finished ticket
// never does.
func bandOf(l *lane.Lane, known bool, t *ticket.Ticket) string {
	if !known || l.Terminal {
		return bandNone
	}
	if l.RequiresQuestion || l.RequiresHumanExit {
		return bandHuman
	}
	if t.ClaimedBy == "" {
		return bandNone
	}
	inLease := !t.ClaimedAt.IsZero() && time.Since(t.ClaimedAt) <= ticket.ClaimTTL
	if !inLease && !session.ClaimProcessAlive(t.ID, t.ClaimedBy) {
		return bandNone
	}
	if l.Context == lane.ContextFresh {
		return bandReview
	}
	return bandAgent
}

// meMatcher says whether a name is this person under any of their aliases.
func meMatcher(root string) func(string) bool {
	aliases := coreidentity.Aliases(root)
	return func(who string) bool {
		for _, a := range aliases {
			if coreidentity.Same(a, who) {
				return true
			}
		}
		return false
	}
}
