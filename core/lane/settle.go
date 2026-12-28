package lane

import "github.com/BeMuCa/jaira/core/ticket"

// Settle applies a lane's file rules after a move landed a ticket there — the
// one place that knows which rule wins. A doorway (logbook-on-entry) files the
// whole lane into the logbook folder, prepare running on each ticket first
// (the callers stamp commits there); a capped lane (holds) trims the oldest
// beyond the newest Holds, never the just-moved ticket. filed reports which
// rule ran, so a caller can word its message; kept names the tickets a rule
// left in the lane on purpose (still owing an after-done step), which is
// news for the caller and never part of err. Both UIs call this instead of
// carrying the switch themselves — four status write-sites were one too many
// places for the same decision.
func Settle(s *ticket.Store, l *Lane, folder, moved string, prepare func(*ticket.Ticket) error) (trimmed []ticket.Trimmed, kept []string, filed bool, err error) {
	switch {
	case l == nil:
		return nil, nil, false, nil
	case l.LogbookOnEntry:
		out, kept, err := s.FileLane(l.ID, folder, moved, prepare, nil)
		return out, kept, true, err
	case l.Holds > 0:
		out, kept, err := s.TrimLane(l.ID, l.Holds, folder, moved)
		return out, kept, false, err
	}
	return nil, nil, false, nil
}
