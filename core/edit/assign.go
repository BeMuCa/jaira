package edit

import (
	"cmp"
	"strings"

	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Assign gives a ticket to name, or to nobody, wherever it lies: in its file,
// or, pulled nowhere here, on its ref alone, which brings no file and sends at
// once; onRef says which. was, when not nil, is who the caller was shown, and
// somebody else by now is refused; ifVersion is Patch's.
func Assign(s *ticket.Store, y *refsync.Syncer, who *people.List, id, name string, was *string, ifVersion string) (t *ticket.Ticket, onRef bool, err error) {
	// Every check is in here, because the ticket this runs on is the one that
	// is written: what the caller read may be from before the last fetch.
	change := func(t *ticket.Ticket) error {
		if t.Rejected.Kind != "" {
			return alreadyRejected(t)
		}
		if err := stale(t, ifVersion); err != nil {
			return err
		}
		if _, err := Writable(s, t); err != nil {
			return err
		}
		if was != nil {
			if now := who.Canonical(t.Assignee); !strings.EqualFold(now, who.Canonical(*was)) {
				return refuse(Invalid, "stale", "%s belongs to %s since you opened it; open it again", ticket.Handle(t.ID), cmp.Or(now, "nobody"))
			}
		}
		v, err := CleanText(ticket.FieldAssignee, name)
		if err != nil {
			return err
		}
		if err := t.Doc().SetScalar(ticket.FieldAssignee, who.Canonical(foldLine(v))); err != nil {
			return err
		}
		return setReady(t)
	}
	cur, err := s.Load(id)
	if err != nil {
		return nil, false, err
	}
	if !cur.ReadOnly {
		t, err = s.Mutate(cur.ID, change)
		return t, false, err
	}
	if t, err = y.Rewrite(cur.ID, change); err != nil {
		return nil, true, refWriteErr(ticket.Handle(cur.ID), "assigned", "open it again", err)
	}
	return t, true, nil
}
