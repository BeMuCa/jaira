package edit

import "github.com/BeMuCa/jaira/core/ticket"

// StageMoveFields returns what a move writes before its gate runs, or nil when
// every value is empty: a gate may require the question, the blocked reason or
// the outcome, and making a person run a second command to satisfy one move
// would be a poor contract. One list for the command and the web page, so the
// two cannot stage different fields.
func StageMoveFields(question, reason, what, why, resolves string) func(*ticket.Ticket) error {
	fields := [][2]string{
		{ticket.FieldQuestion, question}, {ticket.FieldBlockedReason, reason},
		{ticket.FieldOutcomeWhat, what}, {ticket.FieldOutcomeWhy, why}, {ticket.FieldOutcomeResolves, resolves},
	}
	anySet := false
	for _, f := range fields {
		anySet = anySet || f[1] != ""
	}
	if !anySet {
		return nil
	}
	return func(t *ticket.Ticket) error {
		for _, f := range fields {
			if f[1] == "" {
				continue
			}
			if err := t.Doc().SetScalar(f[0], f[1]); err != nil {
				return err
			}
		}
		return nil
	}
}
