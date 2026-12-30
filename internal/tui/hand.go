package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/ticket"
)

// handing is the window H and T open on a ticket: H gives it to a person, T takes it. Both
// carry a message (Model.input), which may stay empty. It is pinned to the ticket as it was
// shown, because the board reloads while the person types.
type handing struct {
	t *ticket.Ticket
	// people are whom it can go to, nil for taking it; idx is the chosen one, and
	// writing says that they are chosen and the message is being typed.
	people  []string
	idx     int
	writing bool
	back    mode
}

func (m *Model) openHandOver() {
	t := m.subject()
	if t == nil || m.refuseLogged(t) || m.refuseUnshared("Handing a ticket over") {
		return
	}
	list := boardPeople.Load()
	h := &handing{t: t, back: m.mode}
	for _, p := range list.Sorted() {
		if !m.isMe(p.Name) {
			h.people = append(h.people, p.Name)
		}
	}
	for _, name := range identity.Active(m.allTickets, nil, list) { // on a ticket and not on the list
		if list.Find(name) == nil && !m.isMe(name) {
			h.people = append(h.people, name)
		}
	}
	if len(h.people) == 0 {
		m.notify("There is nobody to hand it to: the people list of this board has nobody but you.\n\nWhoever opens the board and gives a name gets on it; 'jaira people' shows it.", false)
		return
	}
	m.handing, m.input = h, ""
	m.mode = modeHand
}

func (m *Model) openTake() {
	t := m.subject()
	if t == nil || m.refuseLogged(t) || m.refuseUnshared("Taking a ticket over") {
		return
	}
	if m.isMe(t.Assignee) {
		m.notify(ticket.Handle(t.ID)+" is yours already.", false)
		return
	}
	m.handing, m.input = &handing{t: t, writing: true, back: m.mode}, ""
	m.mode = modeHand
}

// refuseUnshared says why a ticket cannot go from hand to hand on a board without a remote:
// the other person would never learn of it.
func (m *Model) refuseUnshared(what string) bool {
	err := m.refSync.Usable()
	if err != nil {
		m.notify(what+" goes through the board's remote, and this board has none: "+err.Error()+"\n\ne changes the assignee here.", true)
	}
	return err != nil
}

func (m *Model) closeHand() {
	m.mode, m.returnTo = m.handing.back, m.handing.back
	m.handing, m.input = nil, ""
}

func (m *Model) keyHand(k tea.KeyPressMsg, s string) {
	h := m.handing
	if s == "esc" {
		m.closeHand()
		return
	}
	if !h.writing {
		switch s {
		case "down", "j":
			h.idx = (h.idx + 1) % len(h.people)
		case "up", "k":
			h.idx = (h.idx - 1 + len(h.people)) % len(h.people)
		case "enter":
			h.writing = true
		}
		return
	}
	switch s {
	case "enter":
		m.hand()
	case "backspace":
		if r := []rune(m.input); len(r) > 0 {
			m.input = string(r[:len(r)-1])
		} else if h.people != nil {
			h.writing = false
		}
	default:
		if h.people != nil || h.t.Assignee != "" { // nobody would read it
			m.insertText(k.Text)
		}
	}
}

// hand writes it. A ticket that has gone to somebody else since the window opened is left alone:
// the decision was about the one who held it then.
func (m *Model) hand() {
	h, message := m.handing, strings.TrimSpace(m.input)
	name := boardPeople.Load().Canonical
	handle := ticket.Handle(h.t.ID)
	fail := func(why string) { // the window stays under it, with what was typed
		m.notify(why, true)
		m.returnTo = modeHand
	}
	now, err := m.store.Load(h.t.ID)
	if err != nil {
		fail(err.Error())
		return
	}
	if h.people == nil && m.isMe(now.Assignee) {
		m.closeHand()
		m.notify(handle+" is yours already.", false)
		return
	}
	if !strings.EqualFold(name(now.Assignee), name(h.t.Assignee)) {
		holder := name(now.Assignee)
		if holder == "" {
			holder = "nobody"
		}
		h.t = now
		fail(handle + " has changed hands while you typed: " + holder + " has it now. Nothing was done; enter in the window goes on all the same.")
		return
	}
	said := ""
	if h.people != nil {
		to := h.people[h.idx]
		err = m.store.HandOver(h.t.ID, ticket.Handover{To: to, Message: message})
		said = handle + " handed to " + to
	} else {
		var prev string
		prev, err = m.store.TakeOver(h.t.ID, message, name)
		said = handle + " is yours"
		if prev != "" {
			said += ", taken over from " + name(prev)
		}
	}
	if err != nil {
		fail(err.Error())
		return
	}
	m.closeHand()
	m.finishMove(h.t.ID)
	m.flash(said)
}

func (m *Model) handWindow() string {
	h := m.handing
	w := max(16, min(76, m.width-12))
	handle, title := ticket.Handle(h.t.ID), "  "+oneLine(h.t.Title)
	holder := boardPeople.Load().Canonical(h.t.Assignee)
	if !h.writing {
		n := max(1, m.modalContent()-6)
		from := max(0, min(h.idx-n/2, len(h.people)-n))
		var rows []string
		for i := from; i < min(len(h.people), from+n); i++ {
			row := "  " + truncate(h.people[i], w-2)
			if i == h.idx {
				row = stySelected.Render("▌ " + truncate(h.people[i], w-2))
			}
			if strings.EqualFold(h.people[i], holder) {
				row += styMeta.Render("  has it now")
			}
			rows = append(rows, truncate(row, w))
		}
		return m.askWindow(styLaneTitle.Render(truncate("Hand over "+handle+title, w)), rows, nil,
			hintLines([]string{"↑↓ choose", "enter then write a message", "esc cancel"}, w))
	}
	head, body, enter := "Take over "+handle+title, "Nobody has it.", "enter take it"
	if holder != "" {
		body = holder + " has it and is told that you took it, with your message."
	}
	back := "esc cancel"
	if h.people != nil {
		head, enter = "Hand over "+handle+" to "+h.people[h.idx], "enter hand over"
		body = "They get the ticket and your message. No branch is pushed: 'jaira handover' does that."
		back = "backspace choose another · esc cancel"
	}
	var typed []string
	if h.people != nil || holder != "" {
		typed = strings.Split(wrap("message (may stay empty): "+m.input+"▏", w, 0), "\n")
	}
	return m.askWindow(styLaneTitle.Render(truncate(head, w)), strings.Split(styledWrap(styMeta, body, w, 0), "\n"), typed,
		hintLines(append([]string{enter}, strings.Split(back, " · ")...), w))
}
