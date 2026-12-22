package edit

import (
	"strconv"
	"strings"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Assignment is one field=value of a set. Malformed marks an argument that had
// no "=", which is refused as usage when the write reaches it.
type Assignment struct {
	Key, Value string
	Malformed  bool
	raw        string
}

// ParseAssignments reads "field=value" arguments.
func ParseAssignments(args []string) []Assignment {
	out := make([]Assignment, 0, len(args))
	for _, a := range args {
		k, v, ok := strings.Cut(a, "=")
		out = append(out, Assignment{Key: strings.TrimSpace(k), Value: v, Malformed: !ok, raw: a})
	}
	return out
}

// listFields take a comma-separated value.
var listFields = map[string]bool{ticket.FieldBlockedBy: true, ticket.FieldCommits: true, ticket.FieldTags: true, ticket.FieldRelated: true}

// oneLineFields are read as part of a row, so a line break in one is folded to
// a space: goal, context, question, blocked-reason, definition-of-done and the
// outcome and review texts are prose and keep theirs.
var oneLineFields = map[string]bool{
	ticket.FieldTitle: true, ticket.FieldAssignee: true, ticket.FieldCreator: true,
	ticket.FieldModelTier: true, ticket.FieldExecutedBy: true, ticket.FieldExternal: true,
}

// linkFields are the fields whose value is another ticket. What is typed is a
// handle — that is what every other command prints — but what has to be stored
// is the full id, because that is what the other end of the link is matched on.
// Storing the handle wrote a link that looked right in the file and resolved to
// nothing forever after.
var linkFields = map[string]bool{
	ticket.FieldBlockedBy: true,
	ticket.FieldParent:    true,
	ticket.FieldRelated:   true,
	ticket.FieldFollows:   true,
}

// SetResult is a set that landed. Before is the ticket as it stood, Landed the
// lane a board change put a ticket whose lane the new board lacks in, empty
// when its lane came along.
type SetResult struct {
	Ticket *ticket.Ticket
	Before *ticket.Ticket
	Landed string
}

// Set writes fields onto a ticket: the forbidden ones (id, status, approved)
// refused, links resolved to full ids, board, mode, stop-after-fix and
// assignee in their one stored form, the derived readiness recomputed. append
// keeps what is there: a scalar gains the new value on its own line, a list
// gains the new items at its end.
func Set(s *ticket.Store, who *people.List, id string, as []Assignment, appendVal bool) (*SetResult, error) {
	return Patch(s, who, id, as, nil, "", appendVal)
}

// Patch is Set that can replace the body in the same write: fields and body
// land together or not at all. A non-empty ifVersion is the ticket's Version
// the caller read; a ticket written since is refused as stale instead of
// overwritten, checked under the same lock as the write.
func Patch(s *ticket.Store, who *people.List, id string, as []Assignment, body *string, ifVersion string, appendVal bool) (*SetResult, error) {
	if body != nil {
		clean, err := CleanText("body", *body)
		if err != nil {
			return nil, err
		}
		body = &clean
	}
	cur, err := s.Load(id)
	if err != nil {
		return nil, err
	}
	// A board change is exempt: it is how a ticket whose board went away, or
	// whose lane its board lacks, gets back onto a board.
	changesBoard := false
	for _, a := range as {
		if a.Key == ticket.FieldBoard {
			changesBoard = true
		}
	}
	if !changesBoard {
		if _, err := Writable(s, cur); err != nil {
			return nil, err
		}
	}

	landed := ""
	reviewWritten := false
	t, err := s.Mutate(id, func(t *ticket.Ticket) error {
		if err := stale(t, ifVersion); err != nil {
			return err
		}
		if body != nil {
			t.Doc().SetBody(*body)
		}
		for _, a := range as {
			if a.Malformed {
				return refuse(Usage, "usage", "expected field=value, got %q", a.raw)
			}
			k, v := a.Key, a.Value
			if k == ticket.FieldID {
				return refuse(Usage, "immutable", "id cannot be changed")
			}
			if k == ticket.FieldStatus {
				return refuse(Usage, "use_move", "use 'jaira move' to change the lane, so gates are applied")
			}
			// An approval is a person's exit from a lane, written by the move
			// that makes it: one typed here would be no approval at all.
			if k == ticket.FieldApproved {
				return refuse(Usage, "approved_by_move",
					"approved is written when a person moves the ticket out of a requires-human-exit lane; it cannot be set")
			}
			v, err := CleanText(k, v)
			if err != nil {
				return err
			}
			if listFields[k] {
				var items []string
				for _, p := range strings.Split(v, ",") {
					if p = foldLine(p); p == "" {
						continue
					}
					if k == ticket.FieldBlockedBy {
						full, rerr := ResolveBlocker(s, p)
						if rerr != nil {
							return rerr
						}
						p = full
					} else if linkFields[k] {
						full, rerr := ResolveRef(s, p)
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
				full, rerr := ResolveRef(s, v)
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
			// After append, which joins with a newline.
			if oneLineFields[k] {
				v = foldLine(v)
			}
			if k == ticket.FieldTitle && v == "" {
				return refuse(Usage, "usage", "a ticket needs a title")
			}
			// board is checked against the disk, and a ticket whose lane the
			// new board lacks is put in that board's first lane: a ticket in a
			// lane its board does not have is read-only, and nothing could move
			// it out again.
			if k == ticket.FieldBoard {
				board, err := lane.NormalizeBoard(v)
				if err != nil {
					return refuse(Usage, "usage", "%v", err)
				}
				lanes, err := BoardLanes(s, board)
				if err != nil {
					return err
				}
				if _, ok := lanes.Get(t.Status); !ok && len(lanes.Lanes) > 0 {
					landed = lanes.Lanes[0].ID
					if err := t.Doc().SetScalar(ticket.FieldStatus, landed); err != nil {
						return err
					}
				}
				v = board
			}
			// mode is the one scalar with a closed set of values, and it is
			// checked here — after append has folded in what was already there
			// — so that no path can store a value the worker will not
			// recognise. A typo stored silently is worse than no mode at all:
			// the person believes a human is asked before each increment while
			// the worker, comparing against exactly one word, commits as usual.
			if k == ticket.FieldMode {
				canon, err := CheckMode(v)
				if err != nil {
					return err
				}
				v = canon
			}
			// a person is stored under their jaira name, as create does.
			if k == ticket.FieldAssignee {
				v = who.Canonical(v)
			}
			// stop-after-fix is read as exactly "true"; checked for the same
			// reason as mode above.
			if k == ticket.FieldStopAfterFix {
				canon, ok := ticket.CanonicalStopAfterFix(v)
				if !ok {
					return refuse(Usage, "bad_stop_after_fix", "stop-after-fix is true, false or empty, got %q", v)
				}
				v = canon
			}
			if err := t.Doc().SetScalar(k, v); err != nil {
				return err
			}
			// A verdict says which round it judged, so a reader can tell it
			// from one a later round left standing.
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
	})
	if err != nil {
		return nil, err
	}
	if t, err = refreshOwn(s, t); err != nil {
		return nil, err
	}
	return &SetResult{Ticket: t, Before: cur, Landed: landed}, nil
}

// stale refuses a write made against an older read of t: ifVersion is the
// Version the caller read, empty for a caller that does not guard.
func stale(t *ticket.Ticket, ifVersion string) error {
	if ifVersion == "" || ifVersion == t.Version() {
		return nil
	}
	return refuse(Invalid, "stale", "%s was written (last at %s) after the version this change was made against; read it again",
		ticket.Handle(t.ID), ticket.FormatStamp(t.UpdatedAt))
}

// refreshReady keeps the derived readiness flag honest after any edit: the
// gate is its one authority, and a field, a checklist item or a link feeds it.
func refreshReady(s *ticket.Store, id string) (*ticket.Ticket, error) {
	return s.Mutate(id, func(t *ticket.Ticket) error {
		return ticket.SetReady(t.Doc(), gate.Ready(t))
	})
}

// refreshOwn is refreshReady for a caller that answers with the ticket: the
// result is the state wrote left. Where another writer got in between the write
// and the flag, that is wrote itself, as it was before them.
func refreshOwn(s *ticket.Store, wrote *ticket.Ticket) (*ticket.Ticket, error) {
	alone := false
	t, err := s.Mutate(wrote.ID, func(t *ticket.Ticket) error {
		alone = t.Version() == wrote.Version()
		return ticket.SetReady(t.Doc(), gate.Ready(t))
	})
	if err != nil || alone {
		return t, err
	}
	return wrote, nil
}

// SetBody replaces a ticket's body, the checklists with it.
func SetBody(s *ticket.Store, id, body string) (*ticket.Ticket, error) {
	body, err := CleanText("body", body)
	if err != nil {
		return nil, err
	}
	cur, err := s.Load(id)
	if err != nil {
		return nil, err
	}
	if _, err := Writable(s, cur); err != nil {
		return nil, err
	}
	if _, err := s.Mutate(id, func(t *ticket.Ticket) error {
		t.Doc().SetBody(body)
		return nil
	}); err != nil {
		return nil, err
	}
	return refreshReady(s, cur.ID)
}

// keepVerdictGaps copies review-gaps beside the verdict while both belong to
// the verdict's round: written in either order, in one call or two, the copy
// is the review's own findings. From the next round on a loop lane rewrites
// review-gaps and the copy stays as the review left it.
func keepVerdictGaps(t *ticket.Ticket) error {
	d := t.Doc()
	verdict, _, _ := d.Scalar(ticket.FieldReviewVerdict)
	round, _, _ := d.Scalar(ticket.FieldReviewRound)
	if strings.TrimSpace(verdict) == "" || strings.TrimSpace(round) != strconv.Itoa(ticket.CurrentRound(t)) {
		return nil
	}
	gaps, _, _ := d.Scalar(ticket.FieldReviewGaps)
	return d.SetScalar(ticket.FieldReviewVerdictGaps, gaps)
}
