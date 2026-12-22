package cli

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"github.com/BeMuCa/jaira/core/epic"
	"github.com/BeMuCa/jaira/core/filter"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// Search is the board filter over every ticket this clone knows: every board,
// the refs, the logbook and the archive, newest change first, at most limit.
func (w *webSource) Search(ctx context.Context, q string, limit int) ([]web.SearchHit, bool, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	// Given up while waiting for the lock: the next one in line goes first.
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	all, err := w.s.List()
	if _, err := partial(err); err != nil {
		return nil, false, err
	}
	env := filter.Env{People: coreidentity.People(w.root)}
	// Read only when the query names epic:, and once for all the tickets.
	env.Epics = sync.OnceValue(func() map[string][]string {
		ix, _, err := boardIndex(w.s)
		if err != nil {
			return nil
		}
		return epic.Names(w.y, ix)
	})
	if ms, err := milestone.LoadAll(w.root); err == nil {
		env.Milestones = milestone.Build(ms)
	}
	type found struct {
		t     *ticket.Ticket
		place link.Place
	}
	var hits []found
	seen := map[string]bool{}
	query := filter.Parse(q)
	match := func(t *ticket.Ticket, place link.Place) {
		if query.Match(t, env) {
			hits = append(hits, found{t, place})
		}
	}
	filed := w.s.FiledAwayIDs()
	for _, t := range all {
		place := link.PlaceBoard
		if t.ReadOnly {
			if _, ok := filed[t.ID]; ok {
				continue // filing keeps the ref; the filed copy is the finished one
			}
			place = link.PlaceRef
		}
		seen[t.ID] = true
		match(t, place)
	}
	// Read whole, not by header: a filter word may sit in the body. A file
	// that does not read is left out, as the logbook listing leaves it out.
	for id, path := range filed {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		if seen[id] {
			continue
		}
		if t, err := ticket.LoadFile(path); err == nil {
			match(t, link.PlaceOf(path))
		}
	}
	// A rejected ticket is on no board, and one rejected on its ref has no
	// file to be among the filed ones: List set these aside.
	for _, t := range w.s.RejectedOffBoard() {
		if _, ok := filed[t.ID]; ok || seen[t.ID] {
			continue
		}
		match(t, link.PlaceRejected)
	}
	slices.SortFunc(hits, func(a, b found) int {
		return cmp.Or(b.t.UpdatedAt.Compare(a.t.UpdatedAt), cmp.Compare(a.t.ID, b.t.ID))
	})
	more := len(hits) > limit
	if more {
		hits = hits[:limit]
	}
	out := make([]web.SearchHit, 0, len(hits))
	for _, h := range hits {
		out = append(out, web.SearchHit{
			Board: lane.BoardOf(h.t), ID: h.t.ID, Handle: ticket.Handle(h.t.ID), Title: h.t.Title,
			Lane: h.t.Status, Place: string(h.place), UpdatedAt: h.t.UpdatedAt,
		})
	}
	return out, more, nil
}
