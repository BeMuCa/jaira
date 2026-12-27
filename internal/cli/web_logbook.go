package cli

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/edit"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// Filed lists the tickets off the board: logged, archived and rejected. A
// ticket the board shows is not among them, and a file that does not parse is
// skipped, as the board and the search skip it.
func (w *webSource) Filed() ([]web.LogbookEntry, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	all, err := w.s.List()
	if _, err := partial(err); err != nil {
		return nil, err
	}
	who := coreidentity.People(w.root)
	listed := map[string]bool{}
	for _, t := range all {
		listed[t.ID] = true
	}
	var out []web.LogbookEntry
	filed := w.s.FiledAwayIDs()
	for id, path := range filed {
		if listed[id] {
			continue
		}
		t, err := ticket.LoadHeader(path)
		if err != nil || listed[t.ID] {
			continue
		}
		// A file under another name, a hand copy, gives way to the properly
		// named one: a row is one ticket, and Restore takes that file.
		if _, ok := filed[t.ID]; ok && id != t.ID {
			continue
		}
		listed[t.ID] = true
		out = append(out, logbookEntry(t, link.PlaceOf(path), who))
	}
	for _, t := range w.s.RejectedOffBoard() {
		if listed[t.ID] {
			continue
		}
		listed[t.ID] = true
		// Read-only is a ticket with no file here; any other still has one
		// among the tickets, left there by a pull.
		place := link.PlaceBoard
		if t.ReadOnly {
			place = link.PlaceRef
		}
		out = append(out, logbookEntry(t, place, who))
	}
	slices.SortFunc(out, func(a, b web.LogbookEntry) int {
		return cmp.Or(strings.Compare(b.Day, a.Day), strings.Compare(b.ID, a.ID))
	})
	return out, nil
}

// logbookEntry is a ticket off the board as the page lists it. An archived
// ticket stores no archive date and no archiver, so its last change stands in;
// a logbook folder holds initials only, so the name is the last writer too.
func logbookEntry(t *ticket.Ticket, place link.Place, who *people.List) web.LogbookEntry {
	e := web.LogbookEntry{
		ID: t.ID, Handle: ticket.Handle(t.ID), Title: t.Title,
		Place: string(place), By: who.Canonical(t.UpdatedBy),
	}
	if r := t.Rejected; r.Kind != "" {
		e.Kind, e.Why, e.By, e.Day = r.Kind, r.Why, who.Canonical(r.By), dayOf(r.At)
	} else if place == link.PlaceLogbook {
		day, _ := ticket.LogbookFolderDay(filepath.Base(filepath.Dir(t.Path)), time.Local)
		e.Day = dayOf(day)
	} else {
		e.Day = dayOf(t.UpdatedAt)
	}
	return e
}

// dayOf is t's day here, "" for no time.
func dayOf(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format("2006-01-02")
}

// FileAway is 'jaira logbook --all' for the tickets the page's question
// counted: those of ids that stand in the last lane of board.
func (w *webSource) FileAway(board string, ids []string) (*web.LaneFiled, error) {
	defer w.begin()()
	board, err := lane.NormalizeBoard(board)
	if err != nil {
		return nil, fmt.Errorf("%v: %w", err, web.ErrInvalid)
	}
	lanes, err := lane.LoadBoard(w.root, board)
	if errors.Is(err, lane.ErrNoSuchBoard) {
		return nil, fmt.Errorf("%v: %w", err, web.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	// A handle means the ticket its id does; one that does not load stays as
	// given and is named below.
	var asked []string
	for _, id := range ids {
		if t, err := w.s.Load(id); err == nil {
			id = t.ID
		}
		if !slices.Contains(asked, id) {
			asked = append(asked, id)
		}
	}
	// What the sweep took up it files or names itself.
	swept := map[string]bool{}
	var behind []string
	res, err := edit.LogbookLane(w.s, lanes, coreidentity.LogbookFolder(w.s.Actor, time.Now()), func(t *ticket.Ticket) bool {
		ok := lane.BoardOf(t) == board && slices.Contains(asked, t.ID)
		if ok {
			swept[t.ID] = true
		}
		// The store refuses a file older than its ref in the command's words;
		// its own panel files such a ticket.
		if ok && t.BehindRef {
			behind = append(behind, ticket.Handle(t.ID)+": its file here is older than its ref; open it and press File away")
			return false
		}
		return ok
	})
	if err != nil {
		return nil, webErr(err)
	}
	ans := &web.LaneFiled{Lane: res.Lane, Filed: []web.FiledTicket{}, Kept: append([]string{}, res.Kept...)}
	ans.Kept = append(ans.Kept, behind...)
	if res.Left != nil {
		ans.Kept = append(ans.Kept, res.Left.Problems...)
	}
	for _, f := range res.Filed {
		ans.Filed = append(ans.Filed, web.FiledTicket{ID: f.ID, Handle: ticket.Handle(f.ID), Title: f.Title})
	}
	// The rest were not in the lane: every asked ticket is filed or named.
	for _, id := range asked {
		if swept[id] {
			continue
		}
		if _, err := w.s.Load(id); err != nil && !errors.Is(err, ticket.ErrNotFound) {
			ans.Kept = append(ans.Kept, fmt.Sprintf("%s: %v", ticket.Handle(id), err))
		} else {
			ans.Kept = append(ans.Kept, fmt.Sprintf("%s is no longer in %s", ticket.Handle(id), res.Lane))
		}
	}
	return ans, w.saved(nil)
}
