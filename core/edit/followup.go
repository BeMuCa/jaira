package edit

import (
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// FollowUp is what a follow-up of src starts with, before anything is written:
// the sign-off screen, the split writer and the web panel all draft from it, so
// they cannot drift apart. lead is the first sentence of the context: only a
// sign-off may claim a review happened. me is who it goes to when src has no
// assignee.
func FollowUp(src *ticket.Ticket, lead, me string) (title, context, assignee string) {
	assignee = src.Assignee
	if strings.TrimSpace(assignee) == "" {
		assignee = me
	}
	return "Follow-up: " + src.Title, FollowUpContext(src, lead), assignee
}

// FollowUpContext builds the new ticket's "why", replacing the previous body
// text with a pointer and the reason the previous work existed.
func FollowUpContext(src *ticket.Ticket, lead string) string {
	parts := []string{lead}
	// The commits are written into the prose as well as being reachable through
	// follows:, because the context has to still answer "what was already done"
	// after the predecessor has been archived off the board.
	if len(src.Commits) > 0 {
		parts = append(parts, "That work shipped in "+strings.Join(src.Commits, ", ")+".")
	}
	why := src.Context
	if strings.TrimSpace(why) == "" {
		why = src.Goal
	}
	if strings.TrimSpace(why) != "" {
		parts = append(parts, why)
	}
	if strings.TrimSpace(src.ReviewVerdict) != "" {
		parts = append(parts, "The reviewer said:\n\n> "+strings.ReplaceAll(src.ReviewVerdict, "\n", "\n> "))
	}
	return strings.Join(parts, "\n\n")
}
