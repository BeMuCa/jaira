package gitrepo

import (
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// BranchTicket is the ticket the checked-out branch is named after, and the
// branch: work runs on one branch per ticket (feat/f914qh), so a ticket filed
// there without --follows was found while working that one. Agents filed such
// tickets without the link and they dropped out of every epic; reading it off
// the branch makes the link the default rather than a discipline.
//
// A segment of the branch name counts when it resolves to exactly one ticket
// on the board by its handle. On master, or on a branch naming no ticket,
// nothing is set.
func BranchTicket(s *ticket.Store) (id, branch string) {
	branch = (&Repo{Dir: s.WorkTree()}).Branch()
	if branch == "" {
		return "", ""
	}
	for _, seg := range strings.FieldsFunc(branch, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
	}) {
		if len(seg) != 6 { // a handle's length; anything else is a word
			continue
		}
		if t, err := s.Load(seg); err == nil && ticket.Handle(t.ID) == strings.ToUpper(seg) {
			return t.ID, branch
		}
	}
	return "", ""
}

// WorkingOn names what the checked-out branch is about: its ticket's handle and
// id, else the branch, else the commit of a detached HEAD.
func WorkingOn(s *ticket.Store) (about, ticketID string) {
	if id, _ := BranchTicket(s); id != "" {
		return ticket.Handle(id), id
	}
	r := &Repo{Dir: s.WorkTree()}
	if b := r.Branch(); b != "" {
		return b, ""
	}
	if sha, err := r.HeadSHA(); err == nil && len(sha) > 9 {
		return "commit " + sha[:9], ""
	}
	return "", ""
}
