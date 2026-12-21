package cli

import (
	"github.com/BeMuCa/jaira/core/edit"
	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/validate"
)

// panel is what the page's detail panel shows beyond 'jaira show --json': the
// pieces the terminal detail and sign-off screens work out for themselves,
// through the same core helpers (gate.OwedBy, gate.LaneFields, validate.Missing,
// ticket.MergeCommits, gitrepo.Stat), so the two cannot describe one ticket
// differently. Called with w.mu held.
func (w *webSource) panel(t *ticket.Ticket, set *lane.Set) map[string]any {
	notes := webNotes(t.Body)
	waiting := ""
	if l, ok := set.Get(t.Status); ok {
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
	links := map[string][]map[string]any{}
	if ix, _, err := boardIndex(w.s); err == nil {
		links = linksJSON(t, ix.Relations(t.ID))["links"].(map[string][]map[string]any)
	}
	// Accept and Raise follow-up are the sign-off screen's: only a lane a
	// person has to leave offers them. The terminal lane is the one of the
	// ticket's own board, which may not be the board on screen.
	acceptTo := ""
	var followUp map[string]string
	if l, ok := set.Get(t.Status); ok && l.RequiresHumanExit {
		if term := set.Terminal(); term != nil {
			acceptTo = term.ID
		}
		title, context, assignee := edit.FollowUp(t, "Raised from the review of "+ticket.Handle(t.ID)+".", w.s.Actor)
		followUp = map[string]string{"title": title, "context": context, "assignee": assignee, "board": t.Board}
	}
	// terminal: the lane 'jaira logbook' files from. unknown_lane: this board
	// has no such lane, so the ticket is read-only.
	l, known := set.Get(t.Status)
	terminal := known && l.Terminal
	// live: held by a claim that has not run out, whoever holds it.
	_, live := session.ClaimActive(t, "")
	return map[string]any{
		"accept_to":    acceptTo,
		"terminal":     terminal,
		"unknown_lane": !known && t.Status != "",
		"follow_up":    followUp,
		"claim":        map[string]any{"by": t.ClaimedBy, "live": live, "mine": t.ClaimedBy != "" && t.ClaimedBy == w.session()},
		"notes":        notes,
		"rest":         ticket.DropLeadingTitle(ticket.StripNotes(ticket.StripChecklistSections(t.Body))),
		"waiting":      waiting,
		"owed":         owed,
		"sources":      srcs,
		"lane_fields":  fields,
		"missing":      append([]string{}, validate.Missing(t)...),
		"commits":      commits,
		"links":        links,
	}
}
