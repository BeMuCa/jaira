package tui

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/people"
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

// chatRef is a ticket or a milestone a message points at with @.
type chatRef struct {
	ticketID    string
	milestoneID string
	label       string
}

// chatKey is a chat: the board it is on and the slug of the other person.
type chatKey struct{ board, slug string }

// chatSentMsg is the end of a send from the Chat tab.
type chatSentMsg struct {
	chat chatKey // where it was written
	to   string
	text string
	sent inbox.Sent
	err  error
}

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
	m.chatFocus, m.chatStatus, m.chatRefs = chatPeople, "", nil
	m.loadChat()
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

// chatWith is the slug of the person the chat is with, "" for nobody.
func (m *Model) chatWith() string {
	if m.chatIdx >= len(m.chatPartners) {
		return ""
	}
	return m.chatPartners[m.chatIdx]
}

// chatInput is what is being written to the person the chat is with.
func (m *Model) chatInput() string { return m.chatDrafts[m.chatKey()] }

func (m *Model) setChatInput(text string) { m.setDraft(m.chatKey(), text) }

// chatKey is the chat the cursor is on.
func (m *Model) chatKey() chatKey { return chatKey{m.store.Root, m.chatWith()} }

func (m *Model) setDraft(k chatKey, text string) {
	if m.chatDrafts == nil {
		m.chatDrafts = map[chatKey]string{}
	}
	m.chatDrafts[k] = text
}

// keyToday is the key the chat k has now: the person may have been renamed since.
// Of another board than the open one nothing is known.
func (m *Model) keyToday(k chatKey) chatKey {
	if p := inbox.BySlug(boardPeople.Load(), k.slug); p != nil && k.board == m.store.Root {
		k.slug = inbox.Slug(p.Name)
	}
	return k
}

// moveDrafts puts the chats with people renamed meanwhile, and the drafts to them,
// under their new names.
func (m *Model) moveDrafts() {
	for i, slug := range m.chatPartners {
		m.chatPartners[i] = m.keyToday(chatKey{m.store.Root, slug}).slug
	}
	for k, text := range m.chatDrafts {
		if now := m.keyToday(k); now != k {
			delete(m.chatDrafts, k)
			m.setDraft(now, strings.TrimSpace(text+" "+m.chatDrafts[now]))
		}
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
		if r := []rune(m.chatInput()); len(r) > 0 {
			m.setChatInput(string(r[:len(r)-1]))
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
// msg does: inbox.Box.Send, which encrypts and signs it. Its kind and language
// are read off the text, and it is about what is checked out. Nothing is sent
// while the text is empty or a send is still on its way. The send needs the
// remote, so it runs off the key and reports back with chatSentMsg.
func (m *Model) sendChat() tea.Cmd {
	text := strings.TrimSpace(m.chatInput())
	box := m.refSync.Mail()
	switch {
	case m.chatSending:
		return nil
	case text == "":
		m.chatStatus = "type a message first: an empty one is not sent"
		return nil
	case box == nil || m.chatIdx >= len(m.chatPartners):
		m.chatStatus = "not sent: messages travel on a git ref, and this board has no repository"
		return nil
	case inbox.BySlug(boardPeople.Load(), m.chatWith()) == nil:
		m.chatStatus = "not sent: the people list has nobody for this chat, or two people whose names lead to it; see jaira people"
		return nil
	}
	mail := inbox.Mail{To: chatName(m.chatWith()), Text: text, Ask: inbox.GuessAsk(text), Lang: inbox.GuessLang(text)}
	store, chat := m.store, m.chatKey()
	m.chatSending, m.chatStatus = true, "sending..."
	m.setChatInput("")
	return func() tea.Msg {
		mail.About, mail.Ticket = gitrepo.WorkingOn(store)
		sent, err := box.Send(mail)
		return chatSentMsg{chat: chat, to: mail.To, text: text, sent: sent, err: err}
	}
}

// chatSent is a send coming back. A message that arrived shows in the
// conversation; the text of one that did not goes back into the line of the
// person it was for, before whatever was typed to them meanwhile. Where that
// line is not on the screen the message names the person.
func (m *Model) chatSent(msg chatSentMsg) {
	m.chatSending = false
	switch {
	case msg.err != nil:
		m.moveDrafts()
		chat := m.keyToday(msg.chat)
		m.setDraft(chat, strings.TrimSpace(msg.text+" "+m.chatDrafts[chat]))
		m.chatStatus = "not sent: " + inbox.Clean(msg.err.Error())
		away := m.mode != modeComms || m.commsTab != commsChat
		if away || chat != m.chatKey() {
			m.chatStatus = "not sent to " + inbox.Clean(msg.to+": "+msg.err.Error()) + "; the text waits in the chat with them"
		}
		if away {
			m.flash(m.chatStatus)
		}
	case len(msg.sent.Unconfirmed) > 0:
		m.chatStatus = inbox.Clean(fmt.Sprintf("sent, but not to a new key of %s: confirm it with jaira people trust", msg.to))
	default:
		m.chatStatus = "sent"
	}
	if msg.sent.Published {
		m.chatStatus += "; " + inbox.KeyPublished
	}
	if msg.err == nil {
		m.loadChat()
	}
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

// openChatWith switches to the Chat tab inside the conversation with the person
// who goes by name, or onto the people list when the reader has none with them.
func (m *Model) openChatWith(name string) {
	m.showCommsTab(commsChat)
	for i, p := range m.chatPartners {
		if p == inbox.Slug(name) || p == inbox.Slug(boardPeople.Load().Canonical(name)) {
			m.chatIdx = i
			m.loadChat()
			m.chatFocus = chatConversation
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
// conversation with the one the cursor is on, with its newest message selected.
// It reads this computer's copy of the messages and fetches nothing.
func (m *Model) loadChat() {
	box := m.refSync.Mail()
	if box != nil {
		// The partners below are by the names of today, so the rest must be too.
		if l, err := people.Load(box.Repo); err == nil {
			boardPeople.Store(l)
		}
	}
	with := m.keyToday(m.chatKey()).slug
	m.chatPartners, m.chatLines, m.chatMsgIdx = nil, nil, 0
	if box == nil {
		return
	}
	partners, err := box.Partners()
	if err != nil {
		m.warnings = append(m.warnings, "chat: "+err.Error())
		return
	}
	m.moveDrafts()
	m.chatPartners = partners
	// The chat stays with its person when the list around them changes: what is
	// being typed is for them and for nobody else.
	if i := slices.Index(partners, with); i >= 0 {
		m.chatIdx = i
	} else {
		m.chatIdx = min(m.chatIdx, max(0, len(partners)-1))
		if with != "" {
			m.chatFocus = chatPeople
		}
	}
	if len(partners) == 0 {
		return
	}
	lines, err := box.Chat(partners[m.chatIdx])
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
		hints := wrapHints(m.chatHints(), max(1, m.commsInner()))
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
	case e.Kind == inbox.Message:
		return inbox.Clean(boardPeople.Load().Canonical(e.From)) + "  " + inbox.Clean(e.Text)
	case e.ID != "":
		return inbox.Clean(ticket.Handle(e.ID)) + "  " + inbox.Clean(e.Title)
	case inbox.AboutMessages(e.Kind):
		return inbox.Clean(inbox.Label(e.Kind)) + "  " + inbox.Clean(boardPeople.Load().Canonical(e.From))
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
	field("kind", string(e.Ask))
	field("about", e.About)
	field("language", e.Lang)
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

// chatName is the name a chat partner is shown by.
func chatName(slug string) string { return inbox.NameOf(boardPeople.Load(), slug) }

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
	line := "> " + inbox.Clean(m.chatInput()) + "_"
	if over := lipgloss.Width(line) - room; over > 0 {
		r := []rune(inbox.Clean(m.chatInput()))
		line = "> …" + string(r[min(len(r), over+1):]) + "_"
	}
	line = truncate(line, room)
	return stySelected.Render(line) + styMeta.Render(truncate(status, w-lipgloss.Width(line)))
}

// renderChat is the Chat tab: the people on the left, and on the right the
// conversation with the one under the cursor, oldest first. A line the reader
// wrote starts with "> ". In rows lines the people scroll with the cursor and
// the conversation keeps the selected message in view, the newest one until
// the reader moves.
func (m *Model) renderChat(rows int) string {
	if len(m.chatPartners) == 0 {
		return styMeta.Render("No messages yet.") + "\n"
	}
	start, end := fitWindow(m.chatIdx, rowCosts(len(m.chatPartners)), rows)
	people := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		name := inbox.Clean(chatName(m.chatPartners[i]))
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
	peopleW := 0
	for _, p := range m.chatPartners {
		peopleW = max(peopleW, lipgloss.Width(inbox.Clean(chatName(p)))+2)
	}
	convW := max(10, m.commsInner()-peopleW-3-1)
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
