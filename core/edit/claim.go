package edit

import (
	"fmt"
	"time"

	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
)

// ClaimResult is a claim that landed. Holder, Since and Stale describe the
// expired claim it stepped over, read before the write since claiming
// overwrites the evidence; Stale is false when there was nothing to step over.
type ClaimResult struct {
	Ticket *ticket.Ticket
	Now    time.Time
	Holder string
	Since  time.Duration
	Stale  bool
}

// Claim takes a short-lived claim on a ticket for sessionID. A ticket that was
// rejected is off every board and claiming it would be work nobody can see; one
// another session holds live is refused unless steal is set.
func Claim(s *ticket.Store, id, sessionID string, steal bool, now time.Time) (*ClaimResult, error) {
	t, err := s.Load(id)
	if err != nil {
		return nil, err
	}
	if t.Rejected.Kind != "" {
		// A ticket rejected only on its ref has no file here to delete.
		h := ticket.Handle(t.ID)
		way := "delete its file here and 'jaira pull " + h + "'"
		if t.RefOnly {
			way = "'jaira pull " + h + "'"
		}
		return nil, refuse(Invalid, "rejected",
			"%s is rejected (%s by %s: %s) and off the board; to work it after all, %s",
			h, t.Rejected.Kind, t.Rejected.By, t.Rejected.Why, way)
	}
	if err := claimable(t, sessionID, steal); err != nil {
		return nil, err
	}
	res := &ClaimResult{Now: now}
	claim := ClaimChange(sessionID, steal, now)
	res.Ticket, err = s.Mutate(t.ID, func(t *ticket.Ticket) error {
		// Asked under the lock and before the write, which overwrites it.
		res.Holder, res.Since, res.Stale = session.StaleClaim(t, sessionID)
		return claim(t)
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// claimable refuses a claim over another session's live one.
func claimable(t *ticket.Ticket, sessionID string, steal bool) error {
	if holder, active := session.ClaimActive(t, sessionID); active && !steal {
		return refuse(Invalid, "claimed",
			"%s is claimed by %s (%s ago); pass --steal to take it anyway",
			ticket.Handle(t.ID), holder, Rough(time.Since(t.ClaimedAt)))
	}
	return nil
}

// ClaimChange is a claim as a change a write runs, so that it is judged on the
// ticket that is written (as NoteChange).
func ClaimChange(sessionID string, steal bool, now time.Time) func(*ticket.Ticket) error {
	return func(t *ticket.Ticket) error {
		if err := claimable(t, sessionID, steal); err != nil {
			return err
		}
		if err := t.Doc().SetScalar(ticket.FieldClaimedBy, sessionID); err != nil {
			return err
		}
		return t.Doc().SetRaw(ticket.FieldClaimedAt, ticket.FormatTime(now))
	}
}

// releasable refuses to give up another session's live claim.
func releasable(t *ticket.Ticket, sessionID string) error {
	if holder, active := session.ClaimActive(t, sessionID); active {
		return refuse(Invalid, "claimed",
			"%s is claimed by %s and the claim is still live (renewed %s ago); only an expired claim may be released by someone else",
			ticket.Handle(t.ID), holder, Rough(time.Since(t.ClaimedAt)))
	}
	return nil
}

// ReleaseChange is ClaimChange for giving a claim up.
func ReleaseChange(sessionID string) func(*ticket.Ticket) error {
	return func(t *ticket.Ticket) error {
		if err := releasable(t, sessionID); err != nil {
			return err
		}
		if err := t.Doc().SetScalar(ticket.FieldClaimedBy, ""); err != nil {
			return err
		}
		return t.Doc().SetScalar(ticket.FieldClaimedAt, "")
	}
}

// ReleaseClaim gives a claim up: your own at any time, somebody else's only
// once it has expired. A live claim is another session mid-work — releasing it
// from outside would invite exactly the double-work claims exist to prevent.
func ReleaseClaim(s *ticket.Store, id, sessionID string) (*ticket.Ticket, error) {
	t, err := s.Load(id)
	if err != nil {
		return nil, err
	}
	if err := releasable(t, sessionID); err != nil {
		return nil, err
	}
	return s.Mutate(t.ID, ReleaseChange(sessionID))
}

// Rough is a duration the way a message says it: moments, minutes or hours.
func Rough(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "moments"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh", int(d.Hours()))
}
