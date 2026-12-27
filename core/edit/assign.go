package edit

import (
	"cmp"
	"strings"

	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Assign gives a ticket to name, or to nobody, wherever it lies (see Write);
// onRef says that was on its ref alone. was, when not nil, is who the caller was shown, and
// somebody else by now is refused; ifVersion is Patch's.
func Assign(s *ticket.Store, y *refsync.Syncer, who *people.List, id, name string, was *string, ifVersion string) (t *ticket.Ticket, onRef bool, err error) {
	return Write(s, y, id, ifVersion, "assigned", "open it again", func(t *ticket.Ticket) error {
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
	})
}
