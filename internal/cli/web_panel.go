package cli

import (
	"github.com/BeMuCa/jaira/core/edit"
	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/validate"
)

// panel is what the page's detail panel shows beyond 'jaira show --json': the
// pieces the terminal detail and sign-off screens work out for themselves,
// through the same core helpers (gate.OwedBy, gate.LaneFields, validate.Missing,
// ticket.MergeCommits, gitrepo.Stat), so the two cannot describe one ticket
// differently. Called with w.mu held.
func (w *webSource) panel(t *ticket.Ticket, set *lane.Set, ix *link.Index) map[string]any {
	notes := webNotes(t.Body)
	// l is the ticket's lane on its own board; known is false when that board
	// has no file for it, and the ticket is read-only.
	l, known := set.Get(t.Status)
	waiting := ""
	if known {
		switch {
		case l.RequiresQuestion:
			waiting = "answer"
		case l.RequiresHumanExit:
			waiting = "sign-off"
		}
	}
	owed := gate.OwedBy(set, t)
	if owed == nil {
		owed = map[string]string{}
	}
	srcs := gate.DeclaredBy(set)
	if srcs == nil {
		srcs = map[string][]string{}
	}
	fields := []map[string]string{}
	for _, f := range gate.LaneFields(set, t, owed) {
		fields = append(fields, map[string]string{"field": f.Field, "value": f.Value})
	}
	derived := edit.DeriveCommits(w.s)(t)
	shas := ticket.MergeCommits(derived, t.Commits)
	commits := map[string]any{"shas": append([]string{}, shas...), "source": ticket.CommitsSource(derived, shas), "stat": ""}
	if len(shas) > 0 {
		// An error leaves the stat empty: the page falls back to the sha list.
		if stat, err := gitrepo.Stat(w.root, shas); err == nil {
			commits["stat"] = stat
		}
	}
	// A nil index has no relations, so the links come out empty.
	links := linksJSON(t, ix.Relations(t.ID))["links"].(map[string][]map[string]any)
	// Accept and Raise follow-up are the sign-off screen's: only a lane a
	// person has to leave offers them. The terminal lane is the one of the
	// ticket's own board, which may not be the board on screen.
	// acceptConfirms says Accept moves into a lane that asks for the definition
	// of done, so the page lets the person tick the open criteria on the way.
	acceptTo, acceptConfirms := "", false
	var followUp map[string]string
	if known && l.RequiresHumanExit {
		if term := set.Terminal(); term != nil {
			acceptTo, acceptConfirms = term.ID, term.RequiresNonModelSignal
		}
		title, context, assignee := edit.FollowUp(t, "Raised from the review of "+ticket.Handle(t.ID)+".", w.s.Actor)
		followUp = map[string]string{"title": title, "context": context, "assignee": assignee}
	}
	// The lane 'jaira logbook' files from.
	terminal := known && l.Terminal
	// live: held by a claim that has not run out, whoever holds it.
	_, live := session.ClaimActive(t, "")
	return map[string]any{
		// The ticket's own board's, for Give back and Answer.
		"lanes":           webLanes(set),
		"accept_to":       acceptTo,
		"accept_confirms": acceptConfirms,
		"terminal":        terminal,
		"unknown_lane":    !known && t.Status != "",
		"follow_up":       followUp,
		"claim":           map[string]any{"by": t.ClaimedBy, "live": live, "mine": t.ClaimedBy != "" && t.ClaimedBy == w.session()},
		"notes":           notes,
		"rest":            ticket.DropLeadingTitle(ticket.StripChecklistSections(ticket.StripNotes(t.Body))),
		"waiting":         waiting,
		"owed":            owed,
		"sources":         srcs,
		"lane_fields":     fields,
		"missing":         append([]string{}, validate.Missing(t)...),
		"commits":         commits,
		"links":           links,
	}
}
