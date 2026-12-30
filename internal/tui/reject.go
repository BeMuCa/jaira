package tui

import (
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/ticket"
)

// noRejectReason is what the archive says of a ticket rejected without a reason.
const noRejectReason = "no reason given"

// keyReject drives the window R opens. It has two steps, because y and x are
// letters of a reason too: first the reason is typed and enter goes on to the
// buttons, and only there y rejects and x cancels. enter does nothing on the
// buttons, so pressing it twice rejects nothing. esc cancels in both.
func (m *Model) keyReject(k tea.KeyPressMsg, s string) tea.Cmd {
	if s == "esc" || m.rejectAsk && s == "x" {
		m.input, m.rejecting = "", nil
		m.mode = m.returnTo
		return nil
	}
	if m.rejectAsk {
		switch s {
		case "y":
			return m.confirmReject()
		case "backspace":
			m.rejectAsk = false
		}
		return nil
	}
	switch s {
	case "enter":
		m.rejectAsk = true
	case "backspace":
		if r := []rune(m.input); len(r) > 0 {
			m.input = string(r[:len(r)-1])
		}
	default:
		m.insertText(k.Text)
	}
	return nil
}

// rejectGoes says where a rejected ticket goes and how it comes back, which
// differs for one without a file in this checkout (see rejectOnRef).
func rejectGoes(t *ticket.Ticket) string {
	if t.RefOnly {
		return "It leaves the board for everybody and is marked as rejected on its ref. Nothing is deleted: 'jaira pull " +
			ticket.Handle(t.ID) + "' brings it back."
	}
	return "It leaves the board and moves to " + filepath.ToSlash(filepath.Join(ticket.DirName, ticket.ArchiveSubdir)) +
		"/, with your reason. Nothing is deleted: 'jaira restore <file>' brings it back, and the next message names the file."
}

// rejectWindow asks before a ticket is rejected: which one, what happens to it,
// the reason, and the two buttons. The buttons stay in view whatever is typed: a
// long reason shows its end, and a low window loses the blank lines first, then
// the end of the explanation, then the hint.
func (m *Model) rejectWindow() string {
	t := m.rejecting
	w := max(16, min(76, m.width-12))
	reject, cancel, hint := styMeta.Render("[ y reject ]"), styMeta.Render("[ x cancel ]"), "enter to the buttons · esc cancel"
	cursor := "▏"
	if m.rejectAsk {
		reject, cancel, hint = styErr.Bold(true).Render("[ y reject ]"), stySelected.Render("[ x cancel ]"), "backspace back to the reason · esc cancel"
		cursor = ""
	}
	head := []string{
		styWarn.Bold(true).Render(truncate("Reject "+ticket.Handle(t.ID)+"?", w)),
		styLaneTitle.Render(truncate(oneLine(t.Title), w)),
	}
	goes := strings.Split(wrap(rejectGoes(t), w, 0), "\n")
	why := strings.Split(wrap("reason (may stay empty): "+m.input+cursor, w, 0), "\n")
	foot := []string{reject + "  " + cancel}
	if lipgloss.Width(foot[0]) > w {
		foot = []string{reject, cancel}
	}
	buttons := len(foot)
	for _, l := range strings.Split(wrap(hint, w, 0), "\n") {
		foot = append(foot, styMeta.Render(l))
	}

	gap := []string{""}
	room := m.modalContent() - len(head) - len(foot)
	if room < 1 {
		foot, room = foot[:buttons], m.modalContent()-len(head)-buttons // the buttons name their keys
	}
	if len(goes)+len(why)+3 > room {
		why = why[max(0, len(why)-max(1, room-3-len(goes))):]
	}
	if len(goes)+len(why)+3 > room {
		gap = nil
		goes = goes[:max(0, min(len(goes), room-len(why)))]
	}
	var lines []string
	for i, part := range [][]string{head, goes, why, foot} {
		if i > 0 {
			lines = append(lines, gap...)
		}
		lines = append(lines, part...)
	}
	return strings.Join(lines, "\n")
}
