package edit

import (
	"cmp"
	"strings"

	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Assign gives a ticket to name, or to nobody, wherever it lies (see Write).
// was is who the caller was shown; somebody else by now is refused.
func Assign(s *ticket.Store, y *refsync.Syncer, who *people.List, id, name, was string) error {
	_, _, err := Write(s, y, id, "", "assigned", "open it again", func(t *ticket.Ticket) error {
		if _, err := Writable(s, t); err != nil {
			return err
		}
		if now := who.Canonical(t.Assignee); !strings.EqualFold(now, who.Canonical(was)) {
			return refuse(Invalid, "stale", "%s belongs to %s since you opened it; open it again", ticket.Handle(t.ID), cmp.Or(now, "nobody"))
		}
		v, err := CleanLine(ticket.FieldAssignee, name)
		if err != nil {
			return err
		}
		if err := t.Doc().SetScalar(ticket.FieldAssignee, who.Canonical(v)); err != nil {
			return err
		}
		return setReady(t)
	})
	return err
}
