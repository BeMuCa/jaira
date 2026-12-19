package cli

import (
	"github.com/BeMuCa/jaira/core/edit"
	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/validate"
	"github.com/BeMuCa/jaira/core/web"
)

// panel is what the page's detail panel shows beyond 'jaira show --json': the
// pieces the terminal detail and sign-off screens work out for themselves,
// through the same core helpers (gate.OwedBy, gate.LaneFields, validate.Missing,
// ticket.MergeCommits, gitrepo.Stat), so the two cannot describe one ticket
// differently. Called with w.mu held.
func (w *webSource) panel(t *ticket.Ticket, set *lane.Set) map[string]any {
	notes := []web.Note{}
	for _, n := range ticket.Notes(t.Body) {
		notes = append(notes, web.Note{At: n.At, Author: n.Author, Text: n.Text})
	}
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
	return map[string]any{
		"notes":       notes,
		"rest":        ticket.DropLeadingTitle(ticket.StripNotes(ticket.StripChecklistSections(t.Body))),
		"waiting":     waiting,
		"owed":        owed,
		"sources":     srcs,
		"lane_fields": fields,
		"missing":     append([]string{}, validate.Missing(t)...),
		"commits":     commits,
		"links":       links,
	}
}
