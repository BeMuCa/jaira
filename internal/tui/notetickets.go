package tui

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/ticket"
)

// ticketsIn are the tickets a notification is about or names anywhere in it, each
// once: its own first, then in the order of its text. A name is a ticket's handle
// or whole ID in either case, with or without an @ and also inside a branch
// (feat/a3k9qp) or between letters no ID has; only one that exists here counts, on the board or filed away.
func (m *Model) ticketsIn(e inbox.Entry) []inbox.Ref {
	text := []string{e.ID, e.About, e.Title, e.Text, e.Branch}
	if q := e.Chat; q != nil {
		text = append(append(text, q.Ticket, q.Text), q.Options...)
	}
	known := map[string][]string{}
	add := func(id string) {
		if h := ticket.Handle(id); !slices.Contains(known[h], id) {
			known[h] = append(known[h], id)
		}
	}
	for _, t := range m.allTickets {
		add(t.ID)
	}
	for _, t := range m.store.RejectedOffBoard() {
		add(t.ID)
	}
	for id := range m.store.FiledAwayIDs() {
		add(id)
	}
	var out []inbox.Ref
	seen := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.Join(text, "\n"), func(r rune) bool { return r > unicode.MaxASCII || !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		word = strings.ToUpper(word)
		for _, id := range known[ticket.Handle(word)] {
			if seen[id] || word != id && word != ticket.Handle(id) {
				continue
			}
			seen[id] = true
			ref, _ := m.linkIndex().Lookup(id)
			out = append(out, inbox.Ref{Name: word, Ticket: id, Label: ticket.Handle(id) + "  " + inbox.Clean(ref.Title)})
		}
	}
	return out
}

// openNoteTickets is m on a notification: the ticket it names opens, or with more
// than one a list to choose from, as m does in the chat.
func (m *Model) openNoteTickets(e inbox.Entry) {
	switch refs := m.ticketsIn(e); len(refs) {
	case 0:
		m.answerStatus = "this notification names no ticket that is known here"
	case 1:
		m.openChatRef(refs[0])
	default:
		m.chatRefs, m.chatRefIdx = refs, 0
	}
}

// openTicketFromComms opens a ticket, and esc there comes back to where the reader
// was in Comms. One in the logbook opens to be read while the board shows it; of
// one that is filed away further, or rejected, the footer says where it is and
// what reads it.
func (m *Model) openTicketFromComms(id string) {
	// Not Load: beside a filed ticket an old file may still lie on the board, and Load
	// takes that one.
	t, path, err := m.store.LoadAnywhere(id)
	if err != nil && !errors.Is(err, ticket.ErrNotFound) {
		m.notify(err.Error(), true)
		return
	}
	var place link.Place
	if err == nil {
		place = link.PlaceOf(path)
		if t.Rejected.Kind != "" && place != link.PlaceArchive {
			place = link.PlaceRejected
		} else if t.RefOnly || place == link.PlaceBoard {
			m.showDetailWithoutAck(t)
			return
		}
	}
	for _, l := range m.logged {
		if l.Ticket.ID == id {
			m.showDetailWithoutAck(l.Ticket)
			return
		}
	}
	h := ticket.Handle(id)
	said := h + " is not on this board, nor filed away here"
	if place != "" {
		where := map[link.Place]string{link.PlaceLogbook: "in the logbook", link.PlaceArchive: "in the archive", link.PlaceRejected: "rejected and off every board"}[place]
		said = fmt.Sprintf("%s is %s: 'jaira show %s' reads it", h, where, h)
	}
	if m.commsTab == commsChat {
		m.chatStatus = said
	} else {
		m.answerStatus = said
	}
}
