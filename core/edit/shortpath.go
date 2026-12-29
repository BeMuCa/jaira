package edit

import (
	"strings"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/shortpath"
	"github.com/BeMuCa/jaira/core/ticket"
)

// checkShortPath refuses a short path that is no value, has no reason, or is
// set on a board whose lanes leave nothing out for it: there it would show a
// ticket as less checked while every lane ran.
func checkShortPath(lanes *lane.Set, path, why string) error {
	if err := ticket.CheckShortPath(path, why); err != nil {
		return refuse(Usage, "bad_short_path", "%v", err)
	}
	if path == "" && why != "" {
		return refuse(Usage, "bad_short_path", "a reason for the short path without the path: add %s=%s", ticket.FieldShortPath, ticket.ShortPathBugfix)
	}
	if path != "" && !lanes.HasShortPath() {
		return refuse(Invalid, "no_short_path",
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
	lanes, err := BoardLanes(s, now.Board)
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
		return refuse(Invalid, "short_path_unmeasured", "whether the change is small enough for the short path cannot be told: %v", err)
	}
	if why != "" {
		return refuse(Invalid, "outgrew_short_path", "%s cannot take the short path: %s", ticket.Handle(now.ID), why)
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
	lanes, err := BoardLanes(s, t.Board) // the board it walked, not one named in this write
	if err != nil {
		return err
	}
	came := lanes.CameTo(t) // "" may be past it as well
	if skipped := lanes.FullPathFrom(t); skipped != nil && (came == "" || lanes.Index(came) > lanes.Index(skipped.ID)) {
		return refuse(Invalid, "short_path_walked",
			"%s went past %q on the short path, or does not say where it was parked from, and nothing would say so any more: move it back to a lane before %q first, then change its short path or its board",
			ticket.Handle(t.ID), skipped.ID, skipped.ID)
	}
	return nil
}
