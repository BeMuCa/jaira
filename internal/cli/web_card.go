package cli

import (
	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// cardFlags is the card's rule-bound part; the rules live in core, the page
// draws the rest from the ticket itself.
func cardFlags(t *ticket.Ticket, set *lane.Set, env gate.Env, isMe func(string) bool) web.Card {
	l, ok := set.Get(t.Status)
	planDone, planTotal := settled(t.PlanItems)
	dodDone, dodTotal := settled(t.DoDItems)
	live := t.ClaimedBy != "" && (ticket.ClaimInLease(t) || session.ClaimProcessAlive(t.ID, t.ClaimedBy))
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

func settled(items []ticket.DoDItem) (done, total int) {
	for _, it := range items {
		if it.Settled() {
			done++
		}
	}
	return done, len(items)
}
