package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// writableLanes is the lanes of t's board, or the refusal of a ticket in a lane
// this installation does not have: that one is read-only for every write.
func writableLanes(s *ticket.Store, t *ticket.Ticket) (*lane.Set, error) {
	lanes, err := boardLanes(s, t.Board)
	if err != nil {
		return nil, err
	}
	if _, known := lanes.Get(t.Status); !known && t.Status != "" {
		return nil, &codedError{
			code:   ExitValidation,
			reason: "unknown_lane",
			message: fmt.Sprintf(
				"%s sits in unrecognized lane %q and is read-only; install that lane file first",
				ticket.Handle(t.ID), t.Status),
		}
	}
	return lanes, nil
}

// refreshReady keeps the derived readiness flag honest after an edit.
func refreshReady(t *ticket.Ticket) error { return ticket.SetReady(t.Doc(), gate.Ready(t)) }

// fieldChange is the change 'jaira set' and 'jaira web' make to a ticket, each
// of assignments a field=value, to be run under the ticket's lock. landed is set
// when a board change put the ticket into another lane.
func fieldChange(s *ticket.Store, who *people.List, assignments []string, appendVal bool, landed *string) func(*ticket.Ticket) error {
	listFields := map[string]bool{ticket.FieldBlockedBy: true, ticket.FieldCommits: true, ticket.FieldTags: true, ticket.FieldRelated: true}
	return func(t *ticket.Ticket) error {
		reviewWritten := false
		for _, a := range assignments {
			k, v, ok := strings.Cut(a, "=")
			if !ok {
				return fail(ExitUsage, "usage", "expected field=value, got %q", a)
			}
			k = strings.TrimSpace(k)
			if k == ticket.FieldID {
				return fail(ExitUsage, "immutable", "id cannot be changed")
			}
			if k == ticket.FieldStatus {
				return fail(ExitUsage, "use_move", "use 'jaira move' to change the lane, so gates are applied")
			}
			// An approval is a person's exit from a lane, written by
			// the move that makes it: one typed here would be no
			// approval at all.
			if k == ticket.FieldApproved {
				return fail(ExitUsage, "approved_by_move",
					"approved is written when a person moves the ticket out of a requires-human-exit lane; it cannot be set")
			}
			if listFields[k] {
				var items []string
				for _, p := range strings.Split(v, ",") {
					if p = strings.TrimSpace(p); p == "" {
						continue
					}
					if k == ticket.FieldBlockedBy {
						full, rerr := resolveBlocker(s, p)
						if rerr != nil {
							return rerr
						}
						p = full
					} else if linkFields[k] {
						full, rerr := resolveRef(s, p)
						if rerr != nil {
							return rerr
						}
						p = full
					}
					items = append(items, p)
				}
				if appendVal {
					if old, err := t.Doc().List(k); err == nil && len(old) > 0 {
						items = append(append([]string{}, old...), items...)
					}
				}
				if err := t.Doc().SetList(k, items); err != nil {
					return err
				}
				continue
			}
			if linkFields[k] && strings.TrimSpace(v) != "" {
				full, rerr := resolveRef(s, v)
				if rerr != nil {
					return rerr
				}
				v = full
			}
			if appendVal {
				if old, _, oldErr := t.Doc().Scalar(k); oldErr == nil && strings.TrimSpace(old) != "" {
					v = old + "\n" + v
				}
			}
			// board is checked against the disk, and a ticket whose
			// lane the new board lacks is put in that board's first
			// lane: a ticket in a lane its board does not have is
			// read-only, and nothing could move it out again.
			if k == ticket.FieldBoard {
				board, err := lane.NormalizeBoard(v)
				if err != nil {
					return fail(ExitUsage, "usage", "%v", err)
				}
				lanes, err := boardLanes(s, board)
				if err != nil {
					return err
				}
				if _, ok := lanes.Get(t.Status); !ok && len(lanes.Lanes) > 0 {
					*landed = lanes.Lanes[0].ID
					if err := t.Doc().SetScalar(ticket.FieldStatus, *landed); err != nil {
						return err
					}
				}
				v = board
			}
			// mode is the one scalar with a closed set of values, and
			// it is checked here — after --append has folded in what
			// was already there — so that no path can store a value
			// the worker will not recognise. A typo stored silently is
			// worse than no mode at all: the person believes a human
			// is asked before each increment while the worker,
			// comparing against exactly one word, commits as usual.
			if k == ticket.FieldMode {
				canon, ok := ticket.CanonicalMode(v)
				if !ok {
					return fail(ExitUsage, "bad_mode",
						"mode is %q or empty, got %q", ticket.ModeConversational, v)
				}
				v = canon
			}
			// stop-after-fix is read as exactly "true"; checked for
			// the same reason as mode above.
			// a person is stored under their jaira name, as create does.
			if k == ticket.FieldAssignee {
				v = who.Canonical(v)
			}
			if k == ticket.FieldStopAfterFix {
				canon, ok := ticket.CanonicalStopAfterFix(v)
				if !ok {
					return fail(ExitUsage, "bad_stop_after_fix",
						"stop-after-fix is true, false or empty, got %q", v)
				}
				v = canon
			}
			if err := t.Doc().SetScalar(k, v); err != nil {
				return err
			}
			// A verdict says which round it judged, so a reader can
			// tell it from one a later round left standing.
			if k == ticket.FieldReviewVerdict && strings.TrimSpace(v) != "" {
				if err := t.Doc().SetRaw(ticket.FieldReviewRound, strconv.Itoa(ticket.CurrentRound(t))); err != nil {
					return err
				}
			}
			if k == ticket.FieldReviewVerdict || k == ticket.FieldReviewGaps {
				reviewWritten = true
			}
		}
		if reviewWritten {
			return keepVerdictGaps(t)
		}
		return nil
	}
}
