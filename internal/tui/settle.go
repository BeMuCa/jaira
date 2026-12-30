package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// settling is the window a opens on a ticket that waits in a lane a person answers
// in: what it asks, what the person says to it (Model.input), and the lane it goes
// on in. It is pinned to the ticket as it was shown, because the board reloads while
// the person types.
type settling struct {
	t     *ticket.Ticket
	lanes []*lane.Lane
	to    int // the chosen one of lanes, -1 for none yet
	back  mode
}

// waitsHere reports whether t waits in a lane for a person to deal with what is in its
// question field. A lane they also sign off in is accepted with the same key instead.
func (m *Model) waitsHere(t *ticket.Ticket) bool {
	if t == nil {
		return false
	}
	l, ok := m.lanesShown(t).Get(t.Status)
	return ok && l.RequiresQuestion && !l.RequiresHumanExit
}

// asksFlag is the mark on the card of a ticket that waits like that, and asksLine the same
// in the words of the open ticket.
func asksFlag(t *ticket.Ticket) string {
	switch t.QuestionKind {
	case ticket.KindTask:
		return styAsks.Render("▲ to do")
	case ticket.KindInfo:
		return styAsks.Render("▲ to note")
	}
	return styAsks.Render("▲ asks")
}

func asksLine(t *ticket.Ticket) string {
	switch t.QuestionKind {
	case ticket.KindTask:
		return styAsks.Render("▲ waiting for you to do it")
	case ticket.KindInfo:
		return styAsks.Render("▲ for your information")
	}
	return styAsks.Render("▲ waiting on your answer")
}

// asksShort says it about a whole lane, in the compact view.
func asksShort(t *ticket.Ticket) string {
	switch t.QuestionKind {
	case ticket.KindTask:
		return "something to do"
	case ticket.KindInfo:
		return "something to note"
	}
	return "needs an answer"
}

// asksLabel names the row the text stands in.
func asksLabel(t *ticket.Ticket) string {
	switch t.QuestionKind {
	case ticket.KindTask:
		return "to do"
	case ticket.KindInfo:
		return "to note"
	}
	return "question"
}

// settleHint is what a does on a ticket that waits like that, for the footer.
func settleHint(t *ticket.Ticket) string {
	switch t.QuestionKind {
	case ticket.KindTask:
		return "a done"
	case ticket.KindInfo:
		return "a confirm"
	}
	return "a answer"
}

// openSettle is a on a ticket that waits like that. An information is confirmed by
// the key itself where the ticket says which lane it came from; everything else opens
// the window.
func (m *Model) openSettle() {
	t := m.detail
	if m.refuseLogged(t) {
		return
	}
	set, err := m.lanesOf(t)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	s := &settling{t: t, to: -1, back: m.mode}
	for _, l := range set.Lanes {
		if l.RequiresQuestion || l.RequiresBlockedReason {
			continue
		}
		if l.ID == t.AskedFrom {
			s.to = len(s.lanes)
		}
		s.lanes = append(s.lanes, l)
	}
	m.settling, m.input = s, ""
	m.mode = modeSettle
	if t.QuestionKind == ticket.KindInfo && s.to >= 0 {
		m.settle()
	}
}

func (m *Model) closeSettle() {
	m.mode, m.returnTo = m.settling.back, m.settling.back
	m.settling, m.input = nil, ""
}

func (m *Model) keySettle(k tea.KeyPressMsg, s string) {
	w := m.settling
	switch s {
	case "esc":
		m.closeSettle()
	case "up":
		if w.to > 0 {
			w.to--
		}
	case "down":
		if w.to < len(w.lanes)-1 {
			w.to++
		}
	case "backspace":
		if r := []rune(m.input); len(r) > 0 {
			m.input = string(r[:len(r)-1])
		}
	case "enter":
		if w.to >= 0 && (w.t.QuestionKind != ticket.KindQuestion || strings.TrimSpace(m.input) != "") {
			m.settle()
		}
	default:
		if w.t.QuestionKind != ticket.KindInfo {
			m.insertText(k.Text)
		}
	}
}

// settle moves the ticket on with what the person said as a note. When the move is
// refused the window stays under the refusal, with what was typed.
func (m *Model) settle() {
	w, said := m.settling, strings.TrimSpace(m.input)
	now, err := m.store.Load(w.t.ID)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	if now.Status != w.t.Status || now.Question != w.t.Question || now.QuestionKind != w.t.QuestionKind {
		m.closeSettle()
		m.detail = now
		why := ticket.Handle(now.ID) + " was changed while you looked at it: it is in " + now.Status + " or asks something else now. Nothing was done; look at it again."
		if said != "" {
			why += "\n\nYou had typed:\n\n  " + said
		}
		m.notify(why, true)
		return
	}
	m.moveTo(w.t.ID, w.lanes[w.to], settledNote(w.t, said))
}

// settledNote is what the ticket keeps, since the question leaves its field: "answer:"
// is what a worker and the teamlead look for.
func settledNote(t *ticket.Ticket, said string) string {
	asked := oneLine(strings.TrimSpace(t.Question))
	switch t.QuestionKind {
	case ticket.KindTask:
		if said != "" {
			return "done: " + said + " (task: " + asked + ")"
		}
		return "done (task: " + asked + ")"
	case ticket.KindInfo:
		return "read and confirmed (information: " + asked + ")"
	}
	if asked == "" {
		return "answer: " + said
	}
	return "answer: " + said + " (question: " + asked + ")"
}

// settleWindow draws it. A long question gives way before what is typed, and both before
// the lane and the keys.
func (m *Model) settleWindow() string {
	s := m.settling
	w := max(16, min(76, m.width-12))
	title, label, enter := "Answer", "answer: ", "enter answer"
	switch s.t.QuestionKind {
	case ticket.KindTask:
		title, label, enter = "Report as done", "how it went (may stay empty): ", "enter done"
	case ticket.KindInfo:
		title, label, enter = "Confirm that you read it", "", "enter confirm"
	}
	head := []string{styLaneTitle.Render(truncate(title+" · "+ticket.Handle(s.t.ID)+"  "+oneLine(s.t.Title), w))}
	asked := strings.Split(wrapLines(s.t.Question, w), "\n")
	var typed []string
	if label != "" {
		typed = strings.Split(wrap(label+m.input+"▏", w, 0), "\n")
	}
	to := styWarn.Render("choose the lane it goes on in with ↑↓")
	if s.to >= 0 {
		to = "goes on in: " + stySelected.Render(s.lanes[s.to].Name)
	}
	foot := []string{truncate(to, w)}
	for _, l := range wrapHints([]string{enter, "↑↓ another lane", "esc cancel"}, w) {
		foot = append(foot, styMeta.Render(l))
	}

	// A low window loses the blank lines first, then the title.
	gap := []string{""}
	gaps, least := 3, 2 // a line of the question and one of what is typed
	if m.modalContent() < len(head)+len(foot)+least+gaps {
		gap, gaps = nil, 0
	}
	if m.modalContent() < len(head)+len(foot)+least {
		head = nil
	}
	room := max(least, m.modalContent()-len(head)-len(foot)-gaps)
	if over := len(asked) + len(typed) - room; over > 0 {
		if keep := max(1, len(asked)-over); keep < len(asked) {
			asked = append(asked[:keep-1:keep-1], truncate(asked[keep-1], w-2)+styMeta.Render(" …"))
		}
	}
	if over := len(asked) + len(typed) - room; over > 0 {
		typed = typed[min(over, len(typed)-1):]
	}
	var lines []string
	for _, part := range [][]string{head, asked, typed, foot} {
		if len(lines) > 0 && len(part) > 0 {
			lines = append(lines, gap...)
		}
		lines = append(lines, part...)
	}
	return strings.Join(lines, "\n")
}
