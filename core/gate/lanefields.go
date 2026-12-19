package gate

import (
	"strings"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// LaneField is a field an installed lane declares, with the ticket's value for it.
type LaneField struct{ Field, Value string }

// fieldsWithTheirOwnRow are the fields this pane already has a place for: the
// base rows, the Outcome and Review groups, the checklists, the commit list.
// The catch-all LaneFields skips them rather than printing a second copy.
//
// plan and diff are in here for a different reason than the rest: they are not
// frontmatter values at all — plan is a body checklist and diff is assembled
// from the commit list — so a label-and-value row could only ever be a worse
// version of what the checklist and the Commits block already show.
var fieldsWithTheirOwnRow = map[string]bool{
	ticket.FieldID: true, ticket.FieldTitle: true, ticket.FieldStatus: true,
	ticket.FieldReady: true, ticket.FieldCreator: true, ticket.FieldAssignee: true,
	ticket.FieldExecutedBy: true, ticket.FieldModelTier: true,
	ticket.FieldCreatedAt: true, ticket.FieldUpdatedAt: true, ticket.FieldUpdatedBy: true,
	ticket.FieldClaimedBy: true, ticket.FieldClaimedAt: true,
	ticket.FieldGoal: true, ticket.FieldContext: true, ticket.FieldDoD: true,
	ticket.FieldBlockedBy: true, ticket.FieldBlockedReason: true, ticket.FieldTags: true,
	ticket.FieldFollows: true, ticket.FieldCommits: true, ticket.FieldQuestion: true,
	ticket.FieldMode:        true,
	ticket.FieldExternal:    true,
	ticket.FieldOutcomeWhat: true, ticket.FieldOutcomeWhy: true, ticket.FieldOutcomeResolves: true,
	ticket.FieldReviewSummary: true, ticket.FieldReviewGaps: true,
	ticket.FieldReviewVerdict: true, ticket.FieldReviewCheck: true,
	"plan": true, "diff": true,
}

// LaneFields lists the fields installed lanes declare that no row above
// accounts for — a board that installs a lane producing a field of its own
// (a secrets scan, a changelog writer) would otherwise have a debt the gate
// enforces and no screen shows, which is the whole gap this pane closes.
//
// The order is the board's: lanes in display order, each lane's own
// output-produces order within that, never the owed map's iteration order,
// so the pane does not reshuffle itself between renders. A field is listed
// when the ticket carries a value for it or a lane still owes it; a field
// every declaring lane has been opted out of is listed by neither, the same
// way the gate does not ask for it.
//
// The label is the key itself. Turning keys into prose labels is the schema
// grammar's job, not this pane's, and a wrong guess at a label is worse here
// than a key a reader can grep for.
func LaneFields(set *lane.Set, t *ticket.Ticket, owed map[string]string) []LaneField {
	var out []LaneField
	emitted := map[string]bool{}
	for _, l := range set.Lanes {
		for _, f := range l.OutputProduces {
			if fieldsWithTheirOwnRow[f] || emitted[f] {
				continue
			}
			v := ""
			// An unmodelled field lives only in the document, and a ticket
			// built in memory rather than loaded from disk has none.
			if d := t.Doc(); d != nil {
				if got, _, err := d.Scalar(f); err == nil {
					v = got
				}
			}
			// Empty and owed by a lane further along: leave it to that lane's
			// turn, so the row appears where the board puts the debt.
			if strings.TrimSpace(v) == "" && owed[f] != l.ID {
				continue
			}
			emitted[f] = true
			out = append(out, LaneField{Field: f, Value: v})
		}
	}
	return out
}

// Missing names what a ticket still lacks before it can leave the backlog.
func Missing(t *ticket.Ticket) []string {
	var out []string
	if strings.TrimSpace(t.Goal) == "" {
		out = append(out, "goal")
	}
	// A checklist in the body counts, exactly as it does for the gate. Checking
	// only the scalar told a ticket carrying a full checklist that it still
	// needed a definition of done — the board contradicting the rules it renders.
	if !t.HasDoD() {
		out = append(out, "definition-of-done")
	}
	if strings.TrimSpace(t.Context) == "" {
		out = append(out, "context")
	}
	if strings.TrimSpace(t.Assignee) == "" {
		out = append(out, "assignee")
	}
	return out
}
