package tui

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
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

// chatFocus is where the Chat tab's keys go: the people on the left, the
// conversation with the selected one, or the line being written to them.
type chatFocus int

const (
	chatPeople chatFocus = iota
	chatConversation
	chatTyping
)

// The right-hand pane of Comms: its least width in the Notification and in the
// Chat tab, and the least lines that show what it is about.
const (
	commsMinDetail = 20
	commsMinChat   = 10
	commsMinRows   = 3
)

// chatRef is a ticket or a milestone a message points at with @.
type chatRef struct {
	ticketID    string
	milestoneID string
	label       string
}

// chatSentMsg is the end of a send from the Chat tab.
type chatSentMsg struct{ err error }

// loadInbox reads what waits for this person: the recorded entries and the ones
// the board state implies, section by section (see inbox.Section), each newest
// first. It is a file read plus the tickets and milestones the reload already
// loaded, so it never touches the network. The selection stays on its entry
// wherever that is in the new list. A file that cannot be read leaves the list as
// it was.
func (m *Model) loadInbox() {
	m.inboxStuck = false
	st, err := inbox.Load(m.store.RepoStateDir())
	if err != nil {
		m.warnings = append(m.warnings, "inbox: "+err.Error())
		return
	}
	selected := m.commsGone
	if e, ok := m.selectedEntry(); ok {
		selected = e.Key
	}
	m.inboxEntries, m.inboxMarked, m.inboxRead = nil, map[string]bool{}, map[string]bool{}
	derived := inbox.DeriveBoard(m.store, m.allTickets, m.milestones, m.isMe, refsync.PRKnown(m.store.RepoStateDir()), time.Now())
	m.inboxEntries = inbox.Visible(*st, derived)
	sort.SliceStable(m.inboxEntries, func(i, j int) bool {
		a, _ := inbox.Section(m.inboxEntries[i].Kind)
		b, _ := inbox.Section(m.inboxEntries[j].Kind)
		return a < b
	})
	for k := range st.Read {
		m.inboxRead[k] = true
	}
	for _, e := range m.inboxEntries {
		if e.ID != "" {
			m.inboxMarked[e.ID] = true
		}
	}
	m.commsGone = ""
	if i := slices.IndexFunc(m.inboxEntries, func(e inbox.Entry) bool { return e.Key == selected }); i >= 0 {
		m.commsIdx = i
	} else {
		m.commsGone = selected
	}
	last := len(m.inboxEntries) - 1
	if m.commsGone != "" {
		last++ // the place of an entry that left may be below the last row
	}
	m.commsIdx = min(m.commsIdx, max(0, last))
	if gone := inbox.ReadGone(m.store, st.Read, derived, m.allTickets, m.milestones); len(gone) > 0 {
		if err := inbox.ForgetRead(m.store.RepoStateDir(), gone); err != nil {
			m.inboxStuck = true
			m.warnings = append(m.warnings, "inbox: "+err.Error())
		}
	}
	// A message for the conversation on screen belongs into it; the selected
	// message stays selected, or the newest one when that was.
	if m.mode == modeComms && m.commsTab == commsChat && m.chatIdx < len(m.chatPartners) && m.unreadFrom(m.chatPartners[m.chatIdx]) > 0 {
		var selected inbox.ChatLine
		if m.chatMsgIdx < len(m.chatLines)-1 {
			selected = m.chatLines[m.chatMsgIdx]
		}
		m.loadChat()
		if i := slices.IndexFunc(m.chatLines, func(l inbox.ChatLine) bool { return sameMail(l.Mail, selected.Mail) }); i >= 0 {
			m.chatMsgIdx = i
		}
	}
	m.readShown()
}

// markRead marks the unread entries that match as read, in the file the
// worktrees of this clone share. A write that failed is tried again after the
// next reload, not on every key: it can wait seconds for the file's lock.
func (m *Model) markRead(match func(inbox.Entry) bool) {
	if m.inboxStuck {
		return
	}
	var entries []inbox.Entry
	for _, e := range m.inboxEntries {
		if !m.inboxRead[e.Key] && match(e) {
			entries = append(entries, e)
		}
	}
	if len(entries) == 0 {
		return
	}
	if err := inbox.MarkRead(m.store.RepoStateDir(), entries...); err != nil {
		m.inboxStuck = true
		m.warnings = append(m.warnings, "inbox: "+err.Error())
		return
	}
	for _, e := range entries {
		m.inboxRead[e.Key] = true
	}
}

// readShown marks what the selection has open in Comms as read: the notification
// whose detail is beside the list, or the messages of the selected person whose
// conversation is beside the people. What is not on screen stays unread: the
// other rows, the other tab, and everything while the window is too small for the
// right-hand pane.
func (m *Model) readShown() {
	if m.mode != modeComms {
		return
	}
	if m.commsTab == commsNotification {
		if e, ok := m.selectedEntry(); ok && m.commsRows(1+len(m.commsHints())) >= commsMinRows && m.commsInner()-m.commsListWidth()-3 >= commsMinDetail {
			m.markRead(func(x inbox.Entry) bool { return x.Key == e.Key })
		}
		return
	}
	if m.chatIdx >= len(m.chatPartners) || m.commsRows(2+len(m.commsHints())) < commsMinRows || m.commsInner()-m.chatPeopleWidth()-3-1 < commsMinChat {
		return
	}
	partner := m.chatPartners[m.chatIdx]
	m.markRead(func(e inbox.Entry) bool {
		if e.Kind != inbox.Message {
			return false
		}
		// A message that could not be read has no line and no time.
		return e.At.IsZero() && sentBy(e, partner) || slices.ContainsFunc(m.chatLines, func(l inbox.ChatLine) bool {
			return !l.Out && sameMail(l.Mail, inbox.Mail{From: e.From, Text: e.Text, At: e.At})
		})
	})
}

// sameMail says whether two messages are the same one, by who wrote what when.
func sameMail(a, b inbox.Mail) bool {
	return a.From == b.From && a.Text == b.Text && a.At.Equal(b.At)
}

// sentBy says whether e is a message on the inbox ref of the chat partner with
// this slug. An entry about a ref that cannot be read names the slug itself.
func sentBy(e inbox.Entry, partner string) bool {
	return e.Kind == inbox.Message && (e.From == partner || inbox.Slug(e.From) == partner)
}

// unreadFrom is how many messages from one chat partner are unread.
func (m *Model) unreadFrom(partner string) int {
	n := 0
	for _, e := range m.inboxEntries {
		if !m.inboxRead[e.Key] && sentBy(e, partner) {
			n++
		}
	}
	return n
}

// inboxMarkFor is the mark on a card whose ticket has something waiting.
func (m *Model) inboxMarkFor(id string) string {
	if !m.inboxMarked[id] {
		return ""
	}
	return styAsks.Render("new")
}

// commsBlock is the Comms block in the board's head: the unread notifications
// and the unread chat messages, each under its name. A counter is in the accent
// colour when it is above zero, and dim at none.
func (m *Model) commsBlock() string {
	return m.commsCounters("Notifications ", "Chat ", "   ")
}

// commsBlockShort is the block for a head with no room left ("N3 C1"), under the
// keys of the two tabs.
func (m *Model) commsBlockShort() string {
	return m.commsCounters("N", "C", " ")
}

func (m *Model) commsCounters(notifications, chat, sep string) string {
	nNote, nChat := 0, 0
	for _, e := range m.inboxEntries {
		switch {
		case m.inboxRead[e.Key]:
		case e.Kind == inbox.Message:
			nChat++
		default:
			nNote++
		}
	}
	counter := func(label string, n int) string {
		text := fmt.Sprintf("%s%d", label, n)
		if n == 0 {
			return styMeta.Render(text)
		}
		return styAsks.Render(text)
	}
	return counter(notifications, nNote) + sep + counter(chat, nChat)
}

// openComms opens Comms over the board on the Notification tab, with the
// selection on its first entry, which reads that one. Opening it acks nothing: an
// entry is acked only by x on it.
func (m *Model) openComms() {
	m.returnTo = m.mode
	m.mode = modeComms
	m.commsTab = commsNotification
	m.chatFocus, m.chatInput, m.chatStatus, m.chatRefs = chatPeople, "", "", nil
	m.commsIdx, m.commsGone = 0, ""
	m.loadChat()
	m.readShown()
}

// keyComms drives Comms. N and C switch tabs, and shift with the left or right
// arrow switches to the other one; the up and down arrows move the cursor in the
// tab, enter opens the entry under the cursor, x deletes it (acks it), and esc
// closes. j and k do nothing here: the arrows are the one way to move.
//
// In the Chat tab enter goes one step in: from the people into the
// conversation, from the conversation into writing, and from writing it sends.
// esc goes one step out the same way, and from the people closes Comms. m in a
// conversation opens what the selected message points at with @.
func (m *Model) keyComms(k tea.KeyPressMsg) tea.Cmd {
	// What was on screen when the key came has been seen, whatever way the reader
	// came to it, and so has what the key brings there.
	m.readShown()
	defer m.readShown()
	s := cmdKey(k)
	if m.chatRefs != nil {
		m.keyChatRefs(s)
		return nil
	}
	chat := m.commsTab == commsChat
	if chat && m.chatFocus == chatTyping {
		return m.keyChatTyping(k, s)
	}
	switch s {
	case "esc", "q":
		if chat && m.chatFocus == chatConversation {
			m.chatFocus, m.chatStatus = chatPeople, ""
			return nil
		}
		m.mode = m.returnTo
	case "N":
		m.showCommsTab(commsNotification)
	case "C":
		m.showCommsTab(commsChat)
	case "shift+left", "shift+right":
		if chat {
			m.showCommsTab(commsNotification)
		} else {
			m.showCommsTab(commsChat)
		}
	case "down":
		m.moveComms(1)
	case "up":
		m.moveComms(-1)
	case "enter":
		switch {
		case !chat:
			if e, ok := m.selectedEntry(); ok {
				m.openCommsEntry(e)
			}
		case m.chatFocus == chatPeople && len(m.chatPartners) > 0:
			m.chatFocus = chatConversation
			m.loadChat()
		case m.chatFocus == chatConversation:
			m.chatFocus, m.chatStatus = chatTyping, ""
		}
	case "x":
		if e, ok := m.selectedEntry(); ok && !chat {
			m.ackEntry(e)
		}
	case "m":
		if chat && m.chatFocus == chatConversation {
			m.openMention()
		}
	}
	return nil
}

// showCommsTab switches to tab; the Chat tab starts on its people list.
func (m *Model) showCommsTab(tab commsTab) {
	m.commsTab = tab
	if tab == commsChat {
		m.chatFocus, m.chatStatus = chatPeople, ""
		m.loadChat()
	}
}

// keyChatTyping is a key while writing a message: enter sends, esc stops
// writing and keeps what was written, and the rest is text.
func (m *Model) keyChatTyping(k tea.KeyPressMsg, s string) tea.Cmd {
	switch s {
	case "esc":
		m.chatFocus, m.chatStatus = chatConversation, ""
	case "enter":
		return m.sendChat()
	case "backspace":
		if r := []rune(m.chatInput); len(r) > 0 {
			m.chatInput = string(r[:len(r)-1])
		}
	default:
		m.insertText(k.Text)
	}
	if !m.chatSending && s != "enter" {
		m.chatStatus = ""
	}
	return nil
}

// sendChat sends what was written to the person the chat is with, the way jaira
// msg does: inbox.Send, from the reader's people-list name. Nothing is sent
// while the text is empty or a send is still on its way. The send needs the
// remote, so it runs off the key and reports back with chatSentMsg.
func (m *Model) sendChat() tea.Cmd {
	text := strings.TrimSpace(m.chatInput)
	switch {
	case m.chatSending:
		return nil
	case text == "":
		m.chatStatus = "type a message first: an empty one is not sent"
		return nil
	case m.refSync == nil || m.refSync.Repo == nil || m.chatIdx >= len(m.chatPartners):
		m.chatStatus = "not sent: messages travel on a git ref, and this board has no repository"
		return nil
	}
	repo, to := m.refSync.Repo, m.chatPartners[m.chatIdx]
	from := boardPeople.Load().Canonical(m.me)
	mail := inbox.Mail{At: time.Now().UTC(), From: from, Text: text}
	m.chatSending, m.chatStatus = true, "sending..."
	return func() tea.Msg {
		return chatSentMsg{err: inbox.Send(repo, to, inbox.Slug(from), mail)}
	}
}

// chatSent is a send coming back. A message that arrived empties the line and
// shows in the conversation; one that did not keeps the line, to send again.
func (m *Model) chatSent(msg chatSentMsg) {
	m.chatSending = false
	if msg.err != nil {
		m.chatStatus = "not sent: " + inbox.Clean(msg.err.Error())
		return
	}
	m.chatInput, m.chatStatus = "", "sent"
	m.loadChat()
}

// openMention is m on a message: what it points at with @ opens, or with more
// than one a list to choose from.
func (m *Model) openMention() {
	if m.chatMsgIdx < 0 || m.chatMsgIdx >= len(m.chatLines) {
		return
	}
	refs := m.chatMentions(m.chatLines[m.chatMsgIdx].Text)
	switch len(refs) {
	case 0:
		m.chatStatus = "this message points at no ticket or milestone"
	case 1:
		m.openChatRef(refs[0])
	default:
		m.chatRefs, m.chatRefIdx = refs, 0
	}
}

// chatMentions are the tickets and milestones a message names with @: a
// ticket by its handle, a milestone by its name or ID. A name that is neither
// points at nothing. The text is someone else's, so only what it names that
// exists on this board comes back, labelled from the board, cleaned.
func (m *Model) chatMentions(text string) []chatRef {
	var out []chatRef
	for _, name := range inbox.Mentions(text) {
		if i := slices.IndexFunc(m.allTickets, func(t *ticket.Ticket) bool { return strings.EqualFold(ticket.Handle(t.ID), name) }); i >= 0 {
			t := m.allTickets[i]
			out = append(out, chatRef{ticketID: t.ID, label: ticket.Handle(t.ID) + "  " + inbox.Clean(t.Title)})
			continue
		}
		for _, ms := range m.milestones {
			if ms.Name == name || strings.EqualFold(ms.ID, name) {
				out = append(out, chatRef{milestoneID: ms.ID, label: "milestone " + inbox.Clean(ms.Name)})
				break
			}
		}
	}
	return out
}

// openChatRef opens a ticket's detail, from which esc comes back to Comms, or a
// milestone in the roadmap.
func (m *Model) openChatRef(r chatRef) {
	m.chatRefs = nil
	if r.milestoneID != "" {
		m.openLayer()
		m.openMilestoneDetail(r.milestoneID)
		return
	}
	t, err := m.store.Load(r.ticketID)
	if err != nil {
		m.notify(err.Error(), true)
		return
	}
	m.showDetailWithoutAck(t)
}

// keyChatRefs drives the list m opens on a message that points at several
// things: the arrows pick, enter opens, esc closes the list.
func (m *Model) keyChatRefs(s string) {
	switch s {
	case "esc", "q":
		m.chatRefs = nil
	case "down":
		m.chatRefIdx = min(m.chatRefIdx+1, len(m.chatRefs)-1)
	case "up":
		m.chatRefIdx = max(m.chatRefIdx-1, 0)
	case "enter":
		m.openChatRef(m.chatRefs[m.chatRefIdx])
	}
}

// moveComms moves the cursor by d in the list of the tab shown, wrapping at
// both ends.
func (m *Model) moveComms(d int) {
	if m.commsTab == commsChat {
		if m.chatFocus == chatConversation {
			m.chatMsgIdx = max(0, min(m.chatMsgIdx+d, len(m.chatLines)-1))
			return
		}
		if n := len(m.chatPartners); n > 0 {
			m.chatIdx = (m.chatIdx + d + n) % n
			m.loadChat()
		}
		return
	}
	if n := len(m.inboxEntries); n > 0 {
		if m.commsGone != "" && d > 0 {
			d = 0 // the row after the one that left stands in its place
		}
		m.commsGone = ""
		m.commsIdx = (m.commsIdx + d + n) % n
	}
}

// selectedEntry is the entry under the notification cursor; there is none after
// the selected one left the list by itself, until the reader moves.
func (m *Model) selectedEntry() (inbox.Entry, bool) {
	if m.commsGone != "" || m.commsIdx < 0 || m.commsIdx >= len(m.inboxEntries) {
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
	m.markRead(func(x inbox.Entry) bool { return x.Key == e.Key })
	m.showDetailWithoutAck(t)
}

// openChatWith switches to the Chat tab inside the conversation with the person
// who goes by name, or onto the people list when the reader has none with them.
func (m *Model) openChatWith(name string) {
	m.showCommsTab(commsChat)
	for _, slug := range []string{name, inbox.Slug(name), inbox.Slug(boardPeople.Load().Canonical(name))} {
		if i := slices.Index(m.chatPartners, slug); i >= 0 {
			m.chatIdx, m.chatFocus = i, chatConversation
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
	m.commsGone = ""
	m.commsIdx = min(m.commsIdx, max(0, len(m.inboxEntries)-1))
	return true
}

// loadChat reads the people the reader has a conversation with and the
// conversation with the one the cursor is on, with its newest message selected.
// The cursor stays on its person when the list changes; when that person left it,
// the keys go back to the people, so nothing is written to somebody else. It reads
// the refs this clone has and fetches nothing.
func (m *Model) loadChat() {
	current := ""
	if m.chatIdx < len(m.chatPartners) {
		current = m.chatPartners[m.chatIdx]
	}
	m.chatLines, m.chatMsgIdx = nil, 0
	if m.refSync == nil || m.refSync.Repo == nil {
		m.chatPartners = nil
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
	if i := slices.Index(partners, current); i >= 0 {
		m.chatIdx = i
	} else {
		m.chatFocus = chatPeople
	}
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
	m.chatMsgIdx = max(0, len(lines)-1)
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
		hints := m.commsHints()
		rows := m.commsRows(2 + len(hints))
		chat := m.renderChat(rows)
		if m.chatRefs != nil {
			chat = m.overChatRefs(chat, rows)
		}
		b.WriteString(chat + strings.Repeat("\n", max(0, rows-strings.Count(chat, "\n"))))
		b.WriteString("\n" + m.chatComposer())
		for _, l := range hints {
			b.WriteString("\n" + styMeta.Render(l))
		}
		return b.String()
	}
	hints := m.commsHints()
	b.WriteString(m.renderNotifications(m.commsRows(1 + len(hints))))
	for _, l := range hints {
		b.WriteString("\n" + styMeta.Render(l))
	}
	return b.String()
}

// commsHints are the footer lines of the tab shown.
func (m *Model) commsHints() []string {
	hints := []string{"enter open", "x del", "↑ ↓ move", "N C or shift+← → tabs", "esc close"}
	if m.commsTab == commsChat {
		hints = m.chatHints()
	}
	return wrapHints(hints, max(1, m.commsInner()))
}

// commsListWidth is the width of the notification list, left of the detail.
func (m *Model) commsListWidth() int { return min(max(24, m.commsInner()*2/5), 56) }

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
// line each, in sections by kind (inbox.Section), each under a heading with its
// count, and the selected one on the right with every field. The sections that
// ask nothing of the reader are dimmed. A row is the kind's marker, the ticket's
// handle and title (a message: its sender and text; anything else: its kind and
// name), "new" on one not looked at yet, and its age. The list scrolls to keep the
// cursor in rows lines; a section's heading costs the line above its first row.
func (m *Model) renderNotifications(rows int) string {
	if len(m.inboxEntries) == 0 {
		return styMeta.Render("Nothing waiting for you.") + "\n"
	}
	listW := m.commsListWidth()
	costs := rowCosts(len(m.inboxEntries))
	headings, counts := make([]string, len(costs)), map[string]int{}
	for i, e := range m.inboxEntries {
		_, title := inbox.Section(e.Kind)
		if counts[title]++; counts[title] == 1 {
			headings[i] = title
			costs[i]++
		}
	}
	start, end := fitWindow(min(m.commsIdx, len(costs)-1), costs, rows)
	now := time.Now()
	var list []string
	for i := start; i < end; i++ {
		e := m.inboxEntries[i]
		heading, row, fresh := styLaneTitle, lipgloss.NewStyle(), styAsks
		if !inbox.YourMove(e.Kind) {
			heading, row = styMeta, styMeta
		}
		if headings[i] != "" {
			list = append(list, heading.Render(truncate(fmt.Sprintf("%s  %d", headings[i], counts[headings[i]]), listW)))
		}
		gutter, isNew, age := "  ", "", commsAge(e.At, now)
		if !m.inboxRead[e.Key] {
			isNew = "new "
		}
		if i == m.commsIdx && m.commsGone == "" {
			gutter, row, fresh = "▌ ", stySelected, stySelected
		}
		right := lipgloss.Width(isNew + age)
		line := inbox.Marker(e.Kind) + " " + truncate(commsRowText(e), listW-2-right-1-2)
		line += strings.Repeat(" ", max(1, listW-2-lipgloss.Width(line)-right))
		list = append(list, row.Render(gutter+line)+fresh.Render(isNew)+row.Render(age))
	}
	detail := styMeta.Render("The selected entry is gone.")
	if e, ok := m.selectedEntry(); ok {
		detail = m.commsDetail(e, max(commsMinDetail, m.commsInner()-listW-3))
	}
	body := lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(list, "\n"), "   ", detail)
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

// chatHints are the Chat tab's keys where its focus is.
func (m *Model) chatHints() []string {
	switch {
	case m.chatRefs != nil:
		return []string{"↑ ↓ pick", "enter open", "esc back"}
	case m.chatFocus == chatTyping:
		return []string{"enter send", "esc stop writing"}
	case m.chatFocus == chatConversation:
		return []string{"enter write", "m open @ mention", "↑ ↓ message", "esc back"}
	}
	return []string{"enter open", "↑ ↓ move", "N C or shift+← → tabs", "esc close"}
}

// chatComposer is the line under the conversation: what is being written, with
// its end in view, and the last send's or key's word after it.
func (m *Model) chatComposer() string {
	w := m.commsInner()
	if m.chatFocus != chatTyping {
		return styMeta.Render(truncate(m.chatStatus, w))
	}
	status := ""
	if m.chatStatus != "" {
		status = "   " + m.chatStatus
	}
	room := max(4, w-min(lipgloss.Width(status), w/2))
	line := "> " + inbox.Clean(m.chatInput) + "_"
	if over := lipgloss.Width(line) - room; over > 0 {
		r := []rune(inbox.Clean(m.chatInput))
		line = "> …" + string(r[min(len(r), over+1):]) + "_"
	}
	line = truncate(line, room)
	return stySelected.Render(line) + styMeta.Render(truncate(status, w-lipgloss.Width(line)))
}

// chatLabel is a chat partner's name with the number of unread messages from
// them, and chatPeopleWidth the width of the column of these.
func (m *Model) chatLabel(partner string) string {
	name := inbox.Clean(chatName(partner))
	if n := m.unreadFrom(partner); n > 0 {
		name += fmt.Sprintf("  %d new", n)
	}
	return name
}

func (m *Model) chatPeopleWidth() int {
	w := 0
	for _, p := range m.chatPartners {
		w = max(w, lipgloss.Width(m.chatLabel(p))+2)
	}
	return w
}

// renderChat is the Chat tab: the people on the left, each with the number of
// unread messages from them, and on the right the conversation with the one
// under the cursor, oldest first. A line the reader wrote starts with "> ". In rows lines the people scroll with the cursor and
// the conversation keeps the selected message in view, the newest one until
// the reader moves.
func (m *Model) renderChat(rows int) string {
	if len(m.chatPartners) == 0 {
		return styMeta.Render("No messages yet.") + "\n"
	}
	start, end := fitWindow(m.chatIdx, rowCosts(len(m.chatPartners)), rows)
	people := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		name := m.chatLabel(m.chatPartners[i])
		switch {
		case i != m.chatIdx:
			people = append(people, "  "+name)
		case m.chatFocus == chatPeople:
			people = append(people, stySelected.Render("▌ "+name))
		default:
			people = append(people, styLaneTitle.Render("  "+name))
		}
	}
	// The people column and its gap take their share of the box's text width. A
	// message wraps to what is left, with continuation lines under its text, and
	// a gutter of one column that marks the selected message.
	convW := max(commsMinChat, m.commsInner()-m.chatPeopleWidth()-3-1)
	var msgs [][]string
	for _, l := range m.chatLines {
		prefix := "> "
		if !l.Out {
			prefix = "  " + inbox.Clean(boardPeople.Load().Canonical(l.From)) + ": "
		}
		lines := strings.Split(wrap(inbox.Clean(l.Text), max(10, convW-lipgloss.Width(prefix)), lipgloss.Width(prefix)), "\n")
		lines[0] = prefix + lines[0]
		msgs = append(msgs, lines)
	}
	var conv []string
	if len(msgs) == 0 {
		conv = []string{styMeta.Render(" No messages with this person yet.")}
	} else {
		costs := make([]int, len(msgs))
		for i, l := range msgs {
			costs[i] = len(l)
		}
		sel := len(msgs) - 1
		if m.chatFocus != chatPeople {
			sel = min(m.chatMsgIdx, sel)
		}
		from, to := fitWindow(sel, costs, rows)
		for i := from; i < to; i++ {
			for _, l := range msgs[i] {
				if i == sel && m.chatFocus != chatPeople {
					conv = append(conv, stySelected.Render("▌")+l)
				} else {
					conv = append(conv, " "+l)
				}
			}
		}
		if len(conv) > rows {
			conv = conv[len(conv)-rows:]
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(people, "\n"), "   ", strings.Join(conv, "\n")) + "\n"
}

// overChatRefs draws the list m opens over the chat: one line per ticket or
// milestone the message points at, the chosen one marked.
func (m *Model) overChatRefs(chat string, rows int) string {
	w := min(m.commsInner()-4, 60)
	lines := []string{styLaneTitle.Render("open which?")}
	for i, r := range m.chatRefs {
		if i == m.chatRefIdx {
			lines = append(lines, stySelected.Render("▌ "+truncate(r.label, w-2)))
		} else {
			lines = append(lines, "  "+truncate(r.label, w-2))
		}
	}
	box := styModal.Render(strings.Join(lines, "\n"))
	x := max(0, (m.commsInner()-lipgloss.Width(box))/2)
	y := max(0, (rows-lipgloss.Height(box))/2)
	return lipgloss.NewCanvas(m.commsInner(), rows).Compose(
		lipgloss.NewCompositor(
			lipgloss.NewLayer(fitCanvas(chat, m.commsInner(), rows)),
			lipgloss.NewLayer(box).X(x).Y(y).Z(1),
		),
	).Render() + "\n"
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
