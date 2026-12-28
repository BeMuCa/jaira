package session

import (
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// ClaimActive reports whether a ticket is claimed by someone other than sessionID.
func ClaimActive(t *ticket.Ticket, sessionID string) (holder string, active bool) {
	if t.ClaimedBy == "" || t.ClaimedBy == sessionID {
		return "", false
	}
	if t.ClaimedAt.IsZero() || time.Since(t.ClaimedAt) > ticket.ClaimTTL || LegacyLocal(t.ClaimedBy) {
		// stale: treat as abandoned. A hostname-based id from this machine is
		// orphaned — this build no longer writes that form, so nobody renews it.
		return t.ClaimedBy, false
	}
	return t.ClaimedBy, true
}

// StaleClaim reports a claim that has expired and is therefore about to be
// stepped over: who held it, and how long ago it was last renewed.
//
// Expiry is deliberate — there is no server to notice a session died, so a lease
// that outlived its holder would wedge the board — but until now it happened in
// silence. Two sessions could work the same ticket with nothing anywhere saying
// the second one walked over the first.
func StaleClaim(t *ticket.Ticket, sessionID string) (holder string, since time.Duration, stale bool) {
	if t.ClaimedBy == "" || t.ClaimedBy == sessionID {
		return "", 0, false
	}
	if t.ClaimedAt.IsZero() {
		// A claim with no timestamp cannot be aged, so it is treated as
		// abandoned by ClaimActive. Report it as such rather than saying "0m".
		return t.ClaimedBy, 0, true
	}
	// LegacyLocal: orphaned by the move to a machine token; see ClaimActive.
	if d := time.Since(t.ClaimedAt); d > ticket.ClaimTTL || LegacyLocal(t.ClaimedBy) {
		return t.ClaimedBy, d, true
	}
	return "", 0, false
}
