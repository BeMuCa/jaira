package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// commsTab is the tab the Comms view shows.
type commsTab int

const (
	commsNotification commsTab = iota
	commsChat
)

// loadInbox reads what waits for this person: the recorded entries and the ones
// the board state implies, newest first. It is a file read plus the tickets and
// milestones the reload already loaded, so it never touches the network.
func (m *Model) loadInbox() {
	m.inboxEntries, m.inboxMarked = nil, map[string]bool{}
	st, err := inbox.Load(m.store.RepoStateDir())
	if err != nil {
		m.warnings = append(m.warnings, "inbox: "+err.Error())
		return
	}
	derived := inbox.DeriveBoard(m.tickets, m.milestones, m.isTerminal, m.isMe, time.Now())
	m.inboxEntries = inbox.Visible(*st, derived)
	for _, e := range m.inboxEntries {
		if e.ID != "" {
			m.inboxMarked[e.ID] = true
		}
	}
	m.commsIdx = min(m.commsIdx, max(0, len(m.inboxEntries)-1))
}

// isTerminal says whether a ticket is in the terminal lane of this board.
func (m *Model) isTerminal(t *ticket.Ticket) bool {
	if m.lanes == nil {
		return false
	}
	term := m.lanes.Terminal()
	return term != nil && t.Status == term.ID
}

// inboxMarkFor is the ✉ on a card whose ticket has something waiting.
func (m *Model) inboxMarkFor(id string) string {
	if !m.inboxMarked[id] {
		return ""
	}
	return styAsks.Render("✉ new")
}

// commsBlock is the Comms block in the board's head: how many entries wait
// unseen. It is in the accent colour when there is one, and dim at none.
func (m *Model) commsBlock() string {
	n := len(m.inboxEntries)
	if n == 0 {
		return styMeta.Render("✉ 0")
	}
	return styAsks.Render(fmt.Sprintf("✉ %d", n))
}

// openComms opens Comms over the board on the Notification tab. Opening it acks
// nothing: an entry is acked only by enter or x on it.
func (m *Model) openComms() {
	m.returnTo = m.mode
	m.mode = modeComms
	m.commsTab = commsNotification
	m.loadChat()
}

// keyComms drives Comms. N and C switch tabs, j and k move the cursor in the
// tab, enter opens the entry under the cursor and acks it, x acks it, and esc
// closes.
func (m *Model) keyComms(s string) {
	switch s {
	case "esc", "q":
		m.mode = m.returnTo
	case "N":
		m.commsTab = commsNotification
	case "C":
		m.commsTab = commsChat
		m.loadChat()
	case "j", "down":
		m.moveComms(1)
	case "k", "up":
		m.moveComms(-1)
	case "enter":
		if e, ok := m.selectedEntry(); ok && m.commsTab == commsNotification {
			m.openCommsEntry(e)
		}
	case "x":
		if e, ok := m.selectedEntry(); ok && m.commsTab == commsNotification {
			m.ackEntry(e)
		}
	}
}

// moveComms moves the cursor by d in the list of the tab shown, wrapping at
// both ends.
func (m *Model) moveComms(d int) {
	if m.commsTab == commsChat {
		if n := len(m.chatPartners); n > 0 {
			m.chatIdx = (m.chatIdx + d + n) % n
			m.loadChat()
		}
		return
	}
	if n := len(m.inboxEntries); n > 0 {
		m.commsIdx = (m.commsIdx + d + n) % n
	}
}

// selectedEntry is the entry under the notification cursor.
func (m *Model) selectedEntry() (inbox.Entry, bool) {
	if m.commsIdx < 0 || m.commsIdx >= len(m.inboxEntries) {
		return inbox.Entry{}, false
	}
	return m.inboxEntries[m.commsIdx], true
}

// openCommsEntry is enter on an entry. It acks that entry and nothing else; when
// the entry is about a ticket, the ticket's detail opens without acking the
// ticket's other entries.
func (m *Model) openCommsEntry(e inbox.Entry) {
	if !m.ackEntry(e) || e.ID == "" {
		return
	}
	t, err := m.store.Load(e.ID)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	m.showDetailWithoutAck(t)
}

// ackEntry acks one entry by its key, and only that one. A derived entry comes
// back only when its key changes.
func (m *Model) ackEntry(e inbox.Entry) bool {
	if err := inbox.Ack(m.store.RepoStateDir(), e.Key); err != nil {
		m.notify(err.Error(), true)
		return false
	}
	m.loadInbox()
	return true
}

// loadChat reads the people the reader has a conversation with and the
// conversation with the one the cursor is on. It reads the refs this clone has
// and fetches nothing.
func (m *Model) loadChat() {
	m.chatPartners, m.chatLines = nil, nil
	if m.refSync == nil || m.refSync.Repo == nil {
		return
	}
	mine := identity.Aliases(m.store.Root)
	partners, err := inbox.Partners(m.refSync.Repo, mine)
	if err != nil {
		m.warnings = append(m.warnings, "chat: "+err.Error())
		return
	}
	m.chatPartners = partners
	m.chatIdx = min(m.chatIdx, max(0, len(partners)-1))
	if len(partners) == 0 {
		return
	}
	lines, err := inbox.Chat(m.refSync.Repo, mine, partners[m.chatIdx])
	if err != nil {
		m.warnings = append(m.warnings, "chat: "+err.Error())
		return
	}
	m.chatLines = lines
}

// renderComms is the Comms view: the two tabs, the active tab's panes and its
// footer.
func (m *Model) renderComms() string {
	var tabs []string
	for i, label := range []string{"(N) Notification", "(C) Chat"} {
		if commsTab(i) == m.commsTab {
			tabs = append(tabs, stySelected.Render(label))
		} else {
			tabs = append(tabs, styMeta.Render(label))
		}
	}
	var b strings.Builder
	b.WriteString(strings.Join(tabs, "   ") + "\n")
	b.WriteString(styBar.Render(strings.Repeat("─", min(m.width, 40))) + "\n\n")
	if m.commsTab == commsChat {
		b.WriteString(m.renderChat())
		b.WriteString("\n" + styMeta.Render(truncate("answer with: jaira msg <person> <text>", m.width)))
		for _, l := range wrapHints([]string{"j k move", "N C tabs", "esc close"}, max(1, m.width)) {
			b.WriteString("\n" + styMeta.Render(l))
		}
		return b.String()
	}
	b.WriteString(m.renderNotifications())
	for _, l := range wrapHints([]string{"enter open and ack", "x ack", "j k move", "N C tabs", "esc close"}, max(1, m.width)) {
		b.WriteString("\n" + styMeta.Render(l))
	}
	return b.String()
}

// renderNotifications is the Notification tab: the entries on the left, newest
// first, one line each, and the selected one on the right with every field.
func (m *Model) renderNotifications() string {
	if len(m.inboxEntries) == 0 {
		return styMeta.Render("Nothing waiting for you.") + "\n"
	}
	listW := min(max(24, m.width/3), 48)
	var list []string
	for i, e := range m.inboxEntries {
		parts := []string{inbox.Clean(inbox.Label(e.Kind))}
		if e.ID != "" {
			parts = append(parts, inbox.Clean(ticket.Handle(e.ID)))
		}
		parts = append(parts, inbox.Clean(boardPeople.Load().Canonical(e.From)))
		line := truncate(strings.Join(parts, "  "), listW-2)
		marker := "  "
		if i == m.commsIdx {
			marker = stySelected.Render("▌ ")
			line = stySelected.Render(line)
		}
		list = append(list, marker+line)
	}
	e, _ := m.selectedEntry()
	return lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(list, "\n"), "   ", m.commsDetail(e, max(20, m.width-listW-8))) + "\n"
}

// commsDetail is one entry with every field it has: its kind, the ticket and its
// title (or the name of the milestone or epic), who sent it, when, the branch and
// commit it names, and its text. Everything is cleaned for the screen.
func (m *Model) commsDetail(e inbox.Entry, width int) string {
	var b strings.Builder
	field := func(label, v string) {
		if v = inbox.Clean(v); v != "" {
			b.WriteString(styMeta.Render(label+": ") + v + "\n")
		}
	}
	b.WriteString(styLaneTitle.Render(inbox.Clean(inbox.Label(e.Kind))) + "\n")
	if e.ID != "" {
		field("ticket", ticket.Handle(e.ID)+"  "+e.Title)
	} else {
		field("name", e.Title)
	}
	field("from", boardPeople.Load().Canonical(e.From))
	if !e.At.IsZero() {
		field("at", e.At.Local().Format("2006-01-02 15:04"))
	}
	field("branch", e.Branch)
	field("commit", e.Commit)
	if text := inbox.Clean(e.Text); text != "" {
		b.WriteString("\n" + wrap(text, width, 0) + "\n")
	}
	return b.String()
}

// renderChat is the Chat tab: the people on the left, and on the right the
// conversation with the one under the cursor, oldest first. A line the reader
// wrote starts with "> ".
func (m *Model) renderChat() string {
	if len(m.chatPartners) == 0 {
		return styMeta.Render("No messages yet.") + "\n"
	}
	people := make([]string, 0, len(m.chatPartners))
	for i, p := range m.chatPartners {
		name := inbox.Clean(boardPeople.Load().Canonical(p))
		if i == m.chatIdx {
			people = append(people, stySelected.Render("▌ "+name))
		} else {
			people = append(people, "  "+name)
		}
	}
	var conv []string
	for _, l := range m.chatLines {
		if l.Out {
			conv = append(conv, "> "+inbox.Clean(l.Text))
			continue
		}
		conv = append(conv, "  "+inbox.Clean(boardPeople.Load().Canonical(l.From))+": "+inbox.Clean(l.Text))
	}
	if len(conv) == 0 {
		conv = []string{styMeta.Render("No messages with this person yet.")}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(people, "\n"), "   ", strings.Join(conv, "\n")) + "\n"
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
