package ticket

import "strings"

// approvalSep joins a lane and a person in an approved entry. A lane id holds
// no spaces (core/lane accepts lowercase letters, digits and hyphens), so the
// first " by " always ends the lane, whatever the person's name holds.
const approvalSep = " by "

// ApprovalEntry is the approved entry a person leaves on a ticket when they
// let it out of lane: "script-approval by Alex".
func ApprovalEntry(lane, person string) string {
	return lane + approvalSep + strings.TrimSpace(person)
}

// ApprovalLane is the lane an approved entry names; "" for an entry not in
// the form ApprovalEntry writes.
func ApprovalLane(entry string) string {
	lane, _, ok := strings.Cut(strings.TrimSpace(entry), approvalSep)
	if !ok {
		return ""
	}
	return strings.TrimSpace(lane)
}

// ApprovedIn reports whether a person approved the ticket out of lane.
func (t *Ticket) ApprovedIn(lane string) bool {
	for _, e := range t.Approved {
		if ApprovalLane(e) == lane {
			return true
		}
	}
	return false
}

// WithApproval returns entries with the one for lane replaced by entry, or
// entry appended when lane had none: one approval per lane, the newest.
func WithApproval(entries []string, lane, entry string) []string {
	out := WithoutApprovals(entries, func(l string) bool { return l == lane })
	return append(out, entry)
}

// WithoutApprovals returns entries without those whose lane drop reports.
func WithoutApprovals(entries []string, drop func(lane string) bool) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if l := ApprovalLane(e); l != "" && drop(l) {
			continue
		}
		out = append(out, e)
	}
	return out
}
