package cli

import (
	"time"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// claimLive is whether an agent still works t: a lease inside its time, or a
// process still running. Neither changes a file when it ends, so Scan folds it
// into the fingerprint too.
func claimLive(t *ticket.Ticket, now time.Time) bool {
	return t.ClaimedBy != "" && (ticket.ClaimInLeaseAt(t, now) || session.ClaimProcessAlive(t.ID, t.ClaimedBy))
}

// cardFlags is the card's rule-bound part; the rules live in core, the page
// draws the rest from the ticket itself.
func cardFlags(t *ticket.Ticket, set *lane.Set, env gate.Env, isMe func(string) bool, now time.Time) web.Card {
	l, ok := set.Get(t.Status)
	planDone, planTotal := settledCount(t.PlanItems)
	dodDone, dodTotal := settledCount(t.DoDItems)
	live := claimLive(t, now)
	return web.Card{
		Blocked:     len(t.BlockedBy) > 0 && !gate.Actionable(env, t),
		Unworked:    ok && l.Agentic && len(gate.OutputOwed(l, t)) > 0,
		Band:        string(lane.BandOf(l, ok, live)),
		AssigneeMe:  isMe(t.Assignee),
		UpdatedByMe: isMe(t.UpdatedBy),
		PlanDone:    planDone, PlanTotal: planTotal,
		DoDDone: dodDone, DoDTotal: dodTotal,
	}
}
