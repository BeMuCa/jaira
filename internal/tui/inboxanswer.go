package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/settings"
)

// answering is a chat's question open for an answer in Comms. pick is the option
// chosen, the number of options for the reader's own words, -1 for nothing yet:
// a second enter must not answer with what nobody chose. digits are those typed
// to choose it, which begin the reader's own words when more than a number
// follows ("2 days"). top is the first line shown of a question longer than the
// window.
type answering struct {
	key      string
	question question.Question
	pick     int
	words    string
	digits   string
	top      int
}

// typed adds to the reader's own words, which are then what is chosen.
func (a *answering) typed(text string) {
	if text != "" {
		a.words += a.digits + text
		a.digits = ""
		a.pick = len(a.question.Options)
	}
}

// chatQuestions are the questions of the chats of this board's project, without those
// a move of their ticket settled. One whose
// record cannot be read is named in a warning.
func (m *Model) chatQuestions() []question.Question {
	if m.asked == nil || m.askedRoot != m.store.Root {
		m.asked, m.askedRoot = question.NewReader(settings.Home(), m.store.Root), m.store.Root
	}
	asked, err := m.asked.Open()
	if err != nil {
		m.warnings = append(m.warnings, "questions of the chats: "+err.Error())
	}
	return question.Current(m.store, m.allTickets, asked)
}

// checkAnswering closes a question that left the list while it was being
// answered: it was settled in the cockpit, or asked anew.
func (m *Model) checkAnswering() {
	if m.answering == nil {
		return
	}
	for _, e := range m.inboxEntries {
		if e.Key == m.answering.key {
			return
		}
	}
	m.answering = nil
	m.answerStatus = "that question was settled or changed elsewhere; nothing was sent"
}

// keyAnswering is a key while a chat's question is answered: the arrows or an
// option's number pick, typing writes an answer of one's own, enter sends.
func (m *Model) keyAnswering(k tea.KeyPressMsg, s string) {
	a := m.answering
	own := len(a.question.Options)
	switch s {
	case "esc":
		m.answering = nil
	case "enter":
		m.giveAnswer()
	case "down":
		m.pickAnswer(min(a.pick+1, own))
	case "up":
		m.pickAnswer(max(a.pick-1, 0))
	case "pgdown":
		a.top += m.answerRows()
	case "pgup":
		a.top = max(0, a.top-m.answerRows())
	case "backspace":
		if n := len(a.digits); n > 0 {
			// As if the digits left had just been typed.
			left := a.digits[:n-1]
			a.pick, a.digits = -1, ""
			if n > 1 {
				a.digits = left[:n-2]
				m.pickNumber(left[n-2:])
			}
		} else if r := []rune(a.words); a.pick == own && len(r) > 0 {
			a.words = string(r[:len(r)-1])
		}
	default:
		if a.pick != own && m.pickNumber(k.Text) {
			return
		}
		m.insertText(k.Text)
		if a.pick == own {
			m.pickAnswer(own)
		}
	}
}

// pickNumber chooses the option the digits typed so far name, else the one the
// last digit names. It reports whether there is one.
func (m *Model) pickNumber(digit string) bool {
	a := m.answering
	for _, number := range []string{a.digits + digit, digit} {
		if n, err := strconv.Atoi(number); err == nil && n >= 1 && n <= len(a.question.Options) {
			digits := a.digits + digit
			m.pickAnswer(n - 1)
			a.digits = digits
			return true
		}
	}
	return false
}

// giveAnswer keeps what is chosen for the cockpit (question.Give), which passes
// it to the session that asked.
func (m *Model) giveAnswer() {
	a := m.answering
	answer := strings.TrimSpace(a.words)
	switch {
	case a.pick < 0:
		m.answerStatus = "pick an option first, or type an answer of your own"
		return
	case a.pick < len(a.question.Options):
		answer = a.question.Options[a.pick]
	case answer == "":
		m.answerStatus = "type an answer first: an empty one is not sent"
		return
	}
	if err := question.Give(settings.Home(), a.question, answer); err != nil {
		m.answerStatus = "not sent: " + inbox.Clean(err.Error())
		return
	}
	m.answering = nil
	was, i := m.noteRows, m.commsIdx
	m.loadInbox()
	// Its row is gone by the reader's own doing, as after x.
	m.commsGone = ""
	m.commsIdx, _ = m.nearestNote(was, i)
	m.answerStatus = "answered; an open cockpit of this project passes it on within a minute, or else the next one that opens"
}

// pickAnswer chooses line i and scrolls it into view.
func (m *Model) pickAnswer(i int) {
	a := m.answering
	a.pick, a.digits = i, ""
	lines, at := m.answerLines()
	first, end := at[i], len(lines)
	if i+1 < len(at) {
		end = at[i+1]
	}
	a.top = min(max(a.top, end-m.answerRows()), first)
	if i == len(a.question.Options) {
		// What is being typed is at the end of it.
		a.top = max(a.top, end-m.answerRows())
	}
}

func (m *Model) answerRows() int { return m.commsRows(1 + len(m.commsHints())) }

// questionLines is a question in lines of width: its first line, what stands
// under it, and its options, numbered.
func questionLines(q question.Question, width int) []string {
	lines := strings.Split(styLaneTitle.Render(wrap(inbox.Clean(q.Head()), width, 0)), "\n")
	if body := q.Body(); body != "" {
		for _, l := range strings.Split(body, "\n") {
			lines = append(lines, strings.Split(wrap(inbox.Clean(l), width, 0), "\n")...)
		}
	}
	for i, o := range q.Options {
		lines = append(lines, optionLines(i, o, width)...)
	}
	return lines
}

func optionLines(i int, option string, width int) []string {
	n := fmt.Sprintf("%d. ", i+1)
	return strings.Split(n+wrap(inbox.Clean(option), max(1, width-len(n)), len(n)), "\n")
}

// answerLines is the open question as it is drawn, and the line each option and
// the reader's own words start at.
func (m *Model) answerLines() (lines []string, at []int) {
	a, width := m.answering, max(1, m.commsInner()-2)
	add := func(i int, block []string) {
		at = append(at, len(lines))
		for j, l := range block {
			switch {
			case i != a.pick:
				l = "  " + l
			case j == 0:
				l = stySelected.Render("▌ " + l)
			default:
				l = stySelected.Render("  " + l)
			}
			lines = append(lines, l)
		}
	}
	bare := a.question
	bare.Options = nil
	for _, l := range questionLines(bare, width) {
		lines = append(lines, "  "+l)
	}
	lines = append(lines, "")
	for i, o := range a.question.Options {
		add(i, optionLines(i, o, width))
	}
	const label = "your own words: "
	own := inbox.Clean(a.words)
	if a.pick == len(a.question.Options) {
		own += "_"
	}
	add(len(a.question.Options), strings.Split(label+wrap(own, max(1, width-lipgloss.Width(label)), lipgloss.Width(label)), "\n"))
	return lines, at
}

// renderAnswering is the open question in rows lines, in place of the list.
func (m *Model) renderAnswering(rows int) string {
	lines, _ := m.answerLines()
	m.answering.top = min(m.answering.top, max(0, len(lines)-rows))
	shown := lines[m.answering.top:min(len(lines), m.answering.top+rows)]
	return strings.Join(shown, "\n") + strings.Repeat("\n", rows-len(shown)+1)
}

func (m *Model) answerHints() []string {
	pick := "↑ ↓ or number pick"
	if len(m.answering.question.Options) == 0 {
		pick = "type your answer"
	}
	return []string{pick, "enter send", "pgup pgdn scroll", "esc back, nothing sent"}
}
