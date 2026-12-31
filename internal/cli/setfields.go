package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/shortpath"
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

// checkShortPath refuses a short path that is no value, has no reason, or is
// set on a board whose lanes leave nothing out for it: there it would show a
// ticket as less checked while every lane ran.
func checkShortPath(lanes *lane.Set, path, why string) error {
	if err := ticket.CheckShortPath(path, why); err != nil {
		return fail(ExitUsage, "bad_short_path", "%v", err)
	}
	if path == "" && why != "" {
		return fail(ExitUsage, "bad_short_path", "a reason for the short path without the path: add %s=%s", ticket.FieldShortPath, ticket.ShortPathBugfix)
	}
	if path != "" && !lanes.HasShortPath() {
		return fail(ExitValidation, "no_short_path",
			"no lane file of this board says bugfix-skips, so there is no short path here; 'jaira update --lanes' brings the shipped lanes up to date")
	}
	return nil
}

// settleShortPath checks the short path as the write leaves it: path and
// reason together, whichever of them was written, and a change already
// committed against the board's limit. reason is the one written now; without a
// path it is refused. t still holds the fields as they were before.
//
// Taking the path off takes its reason along.
func settleShortPath(s *ticket.Store, t *ticket.Ticket, reason string) error {
	now, err := ticket.Decode(t.Doc(), t.Path)
	if err != nil {
		return err
	}
	if strings.TrimSpace(now.ShortPath) == "" {
		if err := checkShortPath(nil, "", reason); err != nil {
			return err
		}
		for _, f := range []string{ticket.FieldShortPath, ticket.FieldShortPathWhy} {
			if err := t.Doc().Remove(f); err != nil {
				return err
			}
		}
		return mayLeaveShortPath(s, t)
	}
	lanes, err := boardLanes(s, now.Board)
	if err != nil {
		return err
	}
	if err := checkShortPath(lanes, now.ShortPath, now.ShortPathWhy); err != nil {
		return err
	}
	// Only what is committed: whoever sets this often sits in another checkout,
	// whose uncommitted files say nothing about this ticket.
	why, err := shortpath.Outgrown(s.Root, s.WorkTree(), now, false)
	if err != nil {
		return fail(ExitValidation, "short_path_unmeasured", "whether the change is small enough for the short path cannot be told: %v", err)
	}
	if why != "" {
		return fail(ExitValidation, "outgrew_short_path", "%s cannot take the short path: %s", ticket.Handle(now.ID), why)
	}
	return nil
}

// mayLeaveShortPath refuses to take the short path, or its board, off t, as it was before
// this write, once t went past a lane left out for it: nothing would say any more that
// the lane never ran. Moving it back is 'jaira move's, which counts the round and
// takes back approvals; from there the lane lies ahead and the path may go.
func mayLeaveShortPath(s *ticket.Store, t *ticket.Ticket) error {
	if !t.Bugfix() {
		return nil
	}
	lanes, err := boardLanes(s, t.Board) // the board it walked, not one named in this write
	if err != nil {
		return err
	}
	came := lanes.CameTo(t) // "" may be past it as well
	if skipped := lanes.FullPathFrom(t); skipped != nil && (came == "" || lanes.Index(came) > lanes.Index(skipped.ID)) {
		return fail(ExitValidation, "short_path_walked",
			"%s went past %q on the short path, or does not say where it was parked from, and nothing would say so any more: move it back to a lane before %q first, then change its short path or its board",
			ticket.Handle(t.ID), skipped.ID, skipped.ID)
	}
	return nil
}

// fieldChange is the change 'jaira set' and 'jaira web' make to a ticket, each
// of assignments a field=value, to be run under the ticket's lock. landed is set
// when a board change put the ticket into another lane.
func fieldChange(s *ticket.Store, who *people.List, assignments []string, appendVal bool, landed *string) func(*ticket.Ticket) error {
	listFields := map[string]bool{ticket.FieldBlockedBy: true, ticket.FieldCommits: true, ticket.FieldTags: true, ticket.FieldRelated: true}
	return func(t *ticket.Ticket) error {
		reviewWritten, pathWritten, pathWhy := false, false, ""
		for _, a := range assignments {
			k, v, ok := strings.Cut(a, "=")
			if !ok {
				return fail(ExitUsage, "usage", "expected field=value, got %q", a)
			}
			k = strings.TrimSpace(k)
			// The checks below compare the name asked for, so it has to be
			// the name that gets written. A key the file holds already is one.
			if !ticket.IsFieldName(k) && !t.Doc().Has(k) {
				return fail(ExitUsage, "usage", "%q is no field name: letters, digits, spaces, '_', '-', '.' and '/'", k)
			}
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
			// Where a parked ticket came from decides which checkpoints are
			// still ahead of it, so only the move that parks it says so.
			if k == ticket.FieldParkedFrom {
				return fail(ExitUsage, "use_move", "%s is written by the move that parks a ticket; it cannot be set", k)
			}
			if k == ticket.FieldAcceptedAway {
				return fail(ExitUsage, "accepted_by_move",
					"%s is written when the teamlead accepts a ticket under the person's mandate; it cannot be set", k)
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
			// suggest is a switch: there is nothing to append to.
			if appendVal && k != ticket.FieldSuggest {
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
				// A lane this board ends in finishes the ticket like a
				// move does: the mark goes.
				status, _, _ := t.Doc().Scalar(ticket.FieldStatus)
				if l, ok := lanes.Get(status); ok && l.Terminal {
					if err := t.Doc().Remove(ticket.FieldSuggest); err != nil {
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
			// The model goes onto a command line, so only what reads as one
			// is stored, in one spelling.
			if k == ticket.FieldModel {
				m, err := settings.ParseModel(v)
				if err != nil {
					return fail(ExitUsage, "bad_model", "%v", err)
				}
				v = strings.TrimSpace(m.Model + " " + m.Effort)
			}
			// A shipment name is a tag's: typed two ways it is two shipments.
			if k == ticket.FieldShipsWith && strings.TrimSpace(v) != "" {
				name, err := shipName(v)
				if err != nil {
					return err
				}
				v = name
			}
			// A person is stored under their jaira name, as create does.
			if k == ticket.FieldAssignee {
				v = who.Canonical(v)
			}
			// stop-after-fix is read as exactly "true"; checked for
			// the same reason as mode above.
			if k == ticket.FieldStopAfterFix {
				canon, ok := ticket.CanonicalStopAfterFix(v)
				if !ok {
					return fail(ExitUsage, "bad_stop_after_fix",
						"stop-after-fix is true, false or empty, got %q", v)
				}
				v = canon
			}
			// suggest is limited, and taken off by removing the field.
			if k == ticket.FieldSuggest {
				canon, ok := ticket.CanonicalSuggest(v)
				if !ok {
					return fail(ExitUsage, "bad_suggest",
						"%s is true, false or empty, got %q", k, v)
				}
				if canon == "" {
					if err := t.Doc().Remove(k); err != nil {
						return err
					}
					continue
				}
				// The document as it stands now: an earlier assignment of
				// this call may have moved the ticket or taken the mark off.
				now, err := ticket.Decode(t.Doc(), t.Path)
				if err != nil {
					return err
				}
				if !now.Suggest {
					if err := checkSuggestRoom(s, now); err != nil {
						return err
					}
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
			if k == ticket.FieldBoard && t.Bugfix() {
				// The new board may leave out less, or have no short path.
				if err := mayLeaveShortPath(s, t); err != nil {
					return err
				}
				pathWritten = true
			}
			if k == ticket.FieldShortPath || k == ticket.FieldShortPathWhy {
				pathWritten = true
				if k == ticket.FieldShortPathWhy {
					pathWhy = strings.TrimSpace(v)
				}
			}
			if k == ticket.FieldReviewVerdict || k == ticket.FieldReviewGaps {
				reviewWritten = true
			}
		}
		if pathWritten {
			if err := settleShortPath(s, t, pathWhy); err != nil {
				return err
			}
		}
		if reviewWritten {
			return keepVerdictGaps(t)
		}
		return nil
	}
}
