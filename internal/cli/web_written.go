package cli

import (
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// written is the answer of a write, built from the ticket the write itself
// returned: its fields and its version belong together, whatever another
// process writes afterwards. A state that cannot be shown answers nil, and the
// ticket is read instead. w.mu is held.
func (w *webSource) written(t *ticket.Ticket) web.Written {
	d, err := w.detailOf(t, t.Path)
	if err != nil {
		return nil
	}
	return d
}
