package tui

import (
	"fmt"
	"strings"

	"github.com/BeMuCa/jaira/core/epic"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// loadInbox reads what waits for this person. It is a file read: reload runs it
// on the two-second timer, so it never touches the network. Epics are read only
// while something waits, and they are read from the local refs.
func (m *Model) loadInbox() {
	m.inboxRows, m.inboxMarked = nil, map[string]bool{}
	st, err := inbox.Load(m.store.RepoStateDir())
	if err != nil {
		m.warnings = append(m.warnings, "inbox: "+err.Error())
		return
	}
	if len(st.Entries) == 0 {
		m.inboxIdx = 0
		return
	}
	for _, e := range st.Entries {
		if e.ID != "" {
			m.inboxMarked[e.ID] = true
		}
	}
	var epics []*epic.Epic
	if all, err := epic.LoadAll(m.refSync); err == nil {
		epics = all
	}
	m.inboxRows = inbox.Rows(st.Entries, inbox.Groups(m.milestones, epics))
	if m.inboxIdx >= len(m.inboxRows) {
		m.inboxIdx = max(0, len(m.inboxRows)-1)
	}
}

// inboxLine is one row as one line of text, cut to width. The words are
// inbox.Line's, so the board and jaira inbox read the same.
func (m *Model) inboxLine(r inbox.Row, width int) string {
	return truncate(inbox.Line(r, boardPeople.Load().Canonical(r.From)), width)
}

// inboxBanner is the line above the lanes while something waits: how many rows,
// and the first of them. It is one line, whatever the width.
func (m *Model) inboxBanner() string {
	if len(m.inboxRows) == 0 {
		return ""
	}
	prefix := fmt.Sprintf("✉ %d new for you: ", len(m.inboxRows))
	const suffix = "   i open"
	first := m.inboxLine(m.inboxRows[0], max(10, m.width-len(prefix)-len(suffix)))
	return styAsks.Render(truncate(prefix+first, m.width-len(suffix))) + styMeta.Render(suffix)
}

// inboxMarkFor is the ✉ on a card whose ticket has something waiting.
func (m *Model) inboxMarkFor(id string) string {
	if !m.inboxMarked[id] {
		return ""
	}
	return styAsks.Render("✉ new")
}

// openInbox opens the i list over the board, the cursor on the first row.
func (m *Model) openInbox() {
	if len(m.inboxRows) == 0 {
		m.notify("Nothing waiting for you.", false)
		return
	}
	m.inboxIdx = 0
	m.returnTo = m.mode
	m.mode = modeInbox
}

// keyInbox drives the i list. enter opens the row under the cursor, x acks it,
// and esc closes the list.
func (m *Model) keyInbox(s string) {
	n := len(m.inboxRows)
	switch s {
	case "esc", "q":
		m.mode = m.returnTo
	case "j", "down":
		if n > 0 {
			m.inboxIdx = (m.inboxIdx + 1) % n
		}
	case "k", "up":
		if n > 0 {
			m.inboxIdx = (m.inboxIdx - 1 + n) % n
		}
	case "enter":
		if m.inboxIdx >= 0 && m.inboxIdx < n {
			m.openInboxRow(m.inboxRows[m.inboxIdx])
		}
	case "x":
		if m.inboxIdx >= 0 && m.inboxIdx < n {
			m.ackInboxRow(m.inboxRows[m.inboxIdx])
		}
	}
}

// openInboxRow acts on a row. A ticket opens its detail, which acks it. A message
// shows its text, and enter is what acks it. A bundle is acked whole and lists
// its tickets: no one of them is the one a detail would open.
func (m *Model) openInboxRow(r inbox.Row) {
	switch {
	case r.Kind == inbox.Message:
		e := r.Entries[0]
		m.ackInboxRow(r)
		m.notify(fmt.Sprintf("message from %s:\n%s", inbox.Clean(boardPeople.Load().Canonical(e.From)), inbox.Clean(e.Text)), false)
	case r.Group != "" && len(r.Entries) > 1:
		var b strings.Builder
		fmt.Fprintf(&b, "%d tickets in %s:\n", len(r.Entries), inbox.Clean(r.Group))
		for _, e := range r.Entries {
			fmt.Fprintf(&b, "  %s  %s", inbox.Clean(ticket.Handle(e.ID)), inbox.Clean(e.Title))
			if n := inbox.Note(e); n != "" {
				b.WriteString(" " + n)
			}
			b.WriteString("\n")
		}
		m.ackInboxRow(r)
		m.notify(strings.TrimRight(b.String(), "\n"), false)
	default:
		t, err := m.store.Load(r.Entries[0].ID)
		if err != nil {
			m.notify(err.Error(), true)
			return
		}
		m.showDetail(t)
	}
}

// ackInboxRow acks every entry of a row and takes the row off the list.
func (m *Model) ackInboxRow(r inbox.Row) {
	keys := make([]string, 0, len(r.Entries))
	for _, e := range r.Entries {
		keys = append(keys, e.Key)
	}
	if err := inbox.Ack(m.store.RepoStateDir(), keys...); err != nil {
		m.notify(err.Error(), true)
		return
	}
	m.loadInbox()
}

// ackTicket acks the assignments the inbox holds about one ticket. Looking at a
// ticket is what acks them, so this runs every time a detail opens; it writes
// only when the last reload showed something about that ticket. A message about
// it is not acked here: it waits in the inbox list until it is read there.
func (m *Model) ackTicket(id string) {
	if !m.inboxMarked[id] {
		return
	}
	if err := inbox.AckTicketAssignments(m.store.RepoStateDir(), id); err != nil {
		m.warnings = append(m.warnings, "inbox: "+err.Error())
		return
	}
	m.loadInbox()
}

// renderInbox is the i list, one row per line, the cursor on the row enter opens.
func (m *Model) renderInbox() string {
	var b strings.Builder
	b.WriteString(styLaneTitle.Render("Inbox") + "\n")
	b.WriteString(styBar.Render(strings.Repeat("─", min(m.width, 40))) + "\n\n")
	if len(m.inboxRows) == 0 {
		b.WriteString(styMeta.Render("Nothing waiting for you.") + "\n")
	}
	for i, r := range m.inboxRows {
		marker := "  "
		line := m.inboxLine(r, max(20, m.width-16))
		if i == m.inboxIdx {
			marker = stySelected.Render("▌ ")
			line = stySelected.Render(line)
		}
		b.WriteString(marker + line + "\n")
	}
	for _, l := range wrapHints([]string{"enter open, or read", "x ack", "j k move", "esc close"}, max(1, m.width)) {
		b.WriteString("\n" + styMeta.Render(l))
	}
	return b.String()
}
