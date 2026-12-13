package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// commsTab is the tab the Comms view shows.
type commsTab int

const (
	commsNotification commsTab = iota
	commsChat
)

// loadInbox reads what waits for this person: the recorded entries and the ones
// the board state implies, those that ask something of the reader first (see
// inbox.YourMove) and the rest after them, each part newest first. It is a file
// read plus the tickets and milestones the reload already loaded, so it never
// touches the network.
func (m *Model) loadInbox() {
	m.inboxEntries, m.inboxMarked = nil, map[string]bool{}
	st, err := inbox.Load(m.store.RepoStateDir())
	if err != nil {
		m.warnings = append(m.warnings, "inbox: "+err.Error())
		return
	}
	derived := inbox.DeriveBoard(m.store, m.allTickets, m.milestones, m.isMe, refsync.PRKnown(m.store.RepoStateDir()), time.Now())
	m.inboxEntries = inbox.Visible(*st, derived)
	sort.SliceStable(m.inboxEntries, func(i, j int) bool {
		return inbox.YourMove(m.inboxEntries[i].Kind) && !inbox.YourMove(m.inboxEntries[j].Kind)
	})
	for _, e := range m.inboxEntries {
		if e.ID != "" {
			m.inboxMarked[e.ID] = true
		}
	}
	m.commsIdx = min(m.commsIdx, max(0, len(m.inboxEntries)-1))
}

// inboxMarkFor is the mark on a card whose ticket has something waiting.
func (m *Model) inboxMarkFor(id string) string {
	if !m.inboxMarked[id] {
		return ""
	}
	return styAsks.Render("new")
}

// commsBlock is the Comms block in the board's head: how many entries wait
// unseen. It is in the accent colour when there is one, and dim at none.
func (m *Model) commsBlock() string {
	return m.commsBlockAt(" ")
}

// commsBlockAt is the block with sep between the mark and the count. A header
// with no room left shows the short form, sep "" ("@3").
func (m *Model) commsBlockAt(sep string) string {
	n := len(m.inboxEntries)
	text := fmt.Sprintf("@%s%d", sep, n)
	if n == 0 {
		return styMeta.Render(text)
	}
	return styAsks.Render(text)
}

// openComms opens Comms over the board on the Notification tab. Opening it acks
// nothing: an entry is acked only by x on it.
func (m *Model) openComms() {
	m.returnTo = m.mode
	m.mode = modeComms
	m.commsTab = commsNotification
	m.loadChat()
}

// keyComms drives Comms. N and C switch tabs, and shift with the left or right
// arrow switches to the other one; the up and down arrows move the cursor in the
// tab, enter opens the entry under the cursor, x deletes it (acks it), and esc
// closes. j and k do nothing here: the arrows are the one way to move.
func (m *Model) keyComms(s string) {
	switch s {
	case "esc", "q":
		m.mode = m.returnTo
	case "N":
		m.commsTab = commsNotification
	case "C":
		m.commsTab = commsChat
		m.loadChat()
	case "shift+left", "shift+right":
		if m.commsTab == commsChat {
			m.commsTab = commsNotification
		} else {
			m.commsTab = commsChat
			m.loadChat()
		}
	case "down":
		m.moveComms(1)
	case "up":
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

// openCommsEntry is enter on an entry. It removes nothing: only x does. A
// message opens the chat with the person who wrote it; an entry about a ticket
// opens the ticket's detail, without acking the ticket's entries.
func (m *Model) openCommsEntry(e inbox.Entry) {
	if e.Kind == inbox.Message {
		m.openChatWith(e.From)
		return
	}
	if e.ID == "" {
		return
	}
	t, err := m.store.Load(e.ID)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	m.showDetailWithoutAck(t)
}

// openChatWith switches to the Chat tab with the cursor on the person who goes
// by name, when the reader has a conversation with them.
func (m *Model) openChatWith(name string) {
	m.commsTab = commsChat
	m.loadChat()
	for i, p := range m.chatPartners {
		if p == inbox.Slug(name) || p == inbox.Slug(boardPeople.Load().Canonical(name)) {
			m.chatIdx = i
			m.loadChat()
			return
		}
	}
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
	var mine []string
	for _, a := range identity.Aliases(m.store.Root) {
		mine = append(mine, inbox.Slug(a))
	}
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
	b.WriteString(styBar.Render(strings.Repeat("─", min(m.commsInner(), 40))) + "\n\n")
	if m.commsTab == commsChat {
		hints := wrapHints([]string{"↑ ↓ move", "N C or shift+← → tabs", "esc close"}, max(1, m.commsInner()))
		rows := m.commsRows(2 + len(hints))
		chat := m.renderChat(rows)
		b.WriteString(chat + strings.Repeat("\n", max(0, rows-strings.Count(chat, "\n"))))
		b.WriteString("\n" + styMeta.Render(truncate("answer with: jaira msg <person> <text>", m.commsInner())))
		for _, l := range hints {
			b.WriteString("\n" + styMeta.Render(l))
		}
		return b.String()
	}
	hints := wrapHints([]string{"enter open", "x del", "↑ ↓ move", "N C or shift+← → tabs", "esc close"}, max(1, m.commsInner()))
	b.WriteString(m.renderNotifications(m.commsRows(1 + len(hints))))
	for _, l := range hints {
		b.WriteString("\n" + styMeta.Render(l))
	}
	return b.String()
}

// commsRows is how many lines of the Comms body fit in the modal: its content
// less the tabs, the rule and the blank line under it, and the footer lines.
func (m *Model) commsRows(footer int) int {
	return max(1, m.modalContent()-3-footer)
}

// rowCosts is one row per item, for fitWindow.
func rowCosts(n int) []int {
	costs := make([]int, n)
	for i := range costs {
		costs[i] = 1
	}
	return costs
}

// renderNotifications is the Notification tab: the entries on the left, one
// line each, in two blocks, "your move" over a dimmed "FYI", and the selected
// one on the right with every field. A row is the kind's marker, the ticket's
// handle and title (a message: its sender and text; anything else: its kind and
// name), and its age. The list scrolls to keep the cursor in rows lines; a
// block's heading costs the line above its first row.
func (m *Model) renderNotifications(rows int) string {
	if len(m.inboxEntries) == 0 {
		return styMeta.Render("Nothing waiting for you.") + "\n"
	}
	listW := min(max(24, m.commsInner()*2/5), 56)
	yours := 0
	for _, e := range m.inboxEntries {
		if inbox.YourMove(e.Kind) {
			yours++
		}
	}
	costs := rowCosts(len(m.inboxEntries))
	if yours > 0 {
		costs[0]++
	}
	if yours < len(costs) {
		costs[yours]++
	}
	start, end := fitWindow(m.commsIdx, costs, rows)
	now := time.Now()
	var list []string
	for i := start; i < end; i++ {
		switch {
		case i == 0 && yours > 0:
			list = append(list, styLaneTitle.Render(truncate(fmt.Sprintf("YOUR MOVE  %d", yours), listW)))
		case i == yours:
			list = append(list, styMeta.Render(truncate(fmt.Sprintf("FYI  %d", len(m.inboxEntries)-yours), listW)))
		}
		e := m.inboxEntries[i]
		age := commsAge(e.At, now)
		room := listW - 2 - lipgloss.Width(age) - 1
		line := inbox.Marker(e.Kind) + " " + truncate(commsRowText(e), room-2)
		line += strings.Repeat(" ", max(1, listW-2-lipgloss.Width(line)-lipgloss.Width(age))) + age
		switch {
		case i == m.commsIdx:
			list = append(list, stySelected.Render("▌ "+line))
		case inbox.YourMove(e.Kind):
			list = append(list, "  "+line)
		default:
			list = append(list, styMeta.Render("  "+line))
		}
	}
	e, _ := m.selectedEntry()
	body := lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(list, "\n"), "   ", m.commsDetail(e, max(20, m.commsInner()-listW-3)))
	return clipHeight(body, rows) + "\n"
}

// commsRowText is what a list row says after its marker: a ticket's handle and
// title, a message's sender and text, or else the kind and the name it is about.
func commsRowText(e inbox.Entry) string {
	switch {
	case e.ID != "":
		return inbox.Clean(ticket.Handle(e.ID)) + "  " + inbox.Clean(e.Title)
	case e.Kind == inbox.Message:
		return inbox.Clean(boardPeople.Load().Canonical(e.From)) + "  " + inbox.Clean(e.Text)
	}
	return strings.TrimSpace(inbox.Clean(inbox.Label(e.Kind)) + "  " + inbox.Clean(e.Title))
}

// commsAge is how long ago at was, short: 5m, 2h, 3d, and the date after a week.
func commsAge(at, now time.Time) string {
	if at.IsZero() {
		return ""
	}
	switch d := now.Sub(at); {
	case d < time.Hour:
		return fmt.Sprintf("%dm", max(0, int(d.Minutes())))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
	return at.Local().Format("02.01.")
}

// commsDetail is one entry with every field it has: its kind, the ticket and its
// title (or the name of the milestone or epic), who sent it, when, the branch and
// commit it names, and its text. Everything is cleaned for the screen, and every
// line wraps inside width: a line wider than the pane would run past the box,
// which wraps it onto the box's left edge, into the list.
func (m *Model) commsDetail(e inbox.Entry, width int) string {
	var b strings.Builder
	field := func(label, v string) {
		if v = inbox.Clean(v); v != "" {
			lw := lipgloss.Width(label + ": ")
			b.WriteString(styMeta.Render(label+": ") + wrap(v, max(1, width-lw), lw) + "\n")
		}
	}
	b.WriteString(styLaneTitle.Render(truncate(inbox.Clean(inbox.Label(e.Kind)), width)) + "\n")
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

// chatName is the name a chat partner is shown by: the people-list name whose
// slug it is, else the slug without the hash inbox.Slug adds.
func chatName(slug string) string {
	for _, p := range boardPeople.Load().Sorted() {
		if inbox.Slug(p.Name) == slug {
			return p.Name
		}
	}
	return inbox.Unslug(slug)
}

// renderChat is the Chat tab: the people on the left, and on the right the
// conversation with the one under the cursor, oldest first. A line the reader
// wrote starts with "> ". In rows lines the people scroll with the cursor and
// the conversation shows its newest lines.
func (m *Model) renderChat(rows int) string {
	if len(m.chatPartners) == 0 {
		return styMeta.Render("No messages yet.") + "\n"
	}
	start, end := fitWindow(m.chatIdx, rowCosts(len(m.chatPartners)), rows)
	people := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		name := inbox.Clean(chatName(m.chatPartners[i]))
		if i == m.chatIdx {
			people = append(people, stySelected.Render("▌ "+name))
		} else {
			people = append(people, "  "+name)
		}
	}
	// The people column and its gap take their share of the box's text width. A
	// message wraps to what is left, with continuation lines under its text.
	peopleW := 0
	for _, p := range m.chatPartners {
		peopleW = max(peopleW, lipgloss.Width(inbox.Clean(chatName(p)))+2)
	}
	convW := max(10, m.commsInner()-peopleW-3)
	var conv []string
	for _, l := range m.chatLines {
		prefix := "> "
		if !l.Out {
			prefix = "  " + inbox.Clean(boardPeople.Load().Canonical(l.From)) + ": "
		}
		lines := strings.Split(wrap(inbox.Clean(l.Text), max(10, convW-lipgloss.Width(prefix)), lipgloss.Width(prefix)), "\n")
		lines[0] = prefix + lines[0]
		conv = append(conv, lines...)
	}
	if len(conv) == 0 {
		conv = []string{styMeta.Render("No messages with this person yet.")}
	}
	if len(conv) > rows {
		conv = conv[len(conv)-rows:]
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
