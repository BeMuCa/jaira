package tui

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/gitrepo"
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

// chatAuthorsMsg is who committed lately to the repository of the board at root.
type chatAuthorsMsg struct {
	root    string
	authors []gitrepo.Author
}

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
	derived = m.withChat(derived)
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
	if m.mode == modeComms && m.commsTab == commsChat {
		m.refreshChat()
	}
	m.checkAnswering()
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
		return e.At.IsZero() && m.sentBy(e, partner) || slices.ContainsFunc(m.chatLines, func(l inbox.ChatLine) bool {
			return !l.Out && sameMail(l.Mail, inbox.Mail{From: e.From, Text: e.Text, At: e.At})
		})
	})
}

// sameMail says whether two messages are the same one, by who wrote what when.
func sameMail(a, b inbox.Mail) bool {
	return a.From == b.From && a.Text == b.Text && a.At.Equal(b.At)
}

// sentBy says whether e is a message from this chat partner, under any of their
// names. An entry about a ref that cannot be read names the slug itself.
func (m *Model) sentBy(e inbox.Entry, partner string) bool {
	return e.Kind == inbox.Message && (m.partnerOf(e.From) == partner || m.partnerOf(inbox.Slug(e.From)) == partner)
}

// partnerOf is the chat partner an inbox slug belongs to: the slug itself unless
// it is made from another name of a listed person.
func (m *Model) partnerOf(slug string) string {
	if p, ok := m.chatPerson[slug]; ok {
		return p
	}
	return slug
}

// unreadFrom is how many messages from one chat partner are unread.
func (m *Model) unreadFrom(partner string) int {
	n := 0
	for _, e := range m.inboxEntries {
		if !m.inboxRead[e.Key] && m.sentBy(e, partner) {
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
// entry is acked only by x on it. The command it returns reads who committed
// lately, for the Chat tab: the git history of a big repository takes a while.
func (m *Model) openComms() tea.Cmd {
	m.returnTo = m.mode
	m.mode = modeComms
	m.commsTab = commsNotification
	m.chatFocus, m.chatStatus, m.chatRefs = chatPeople, "", nil
	m.commsIdx, m.commsGone = 0, ""
	m.loadChat()
	m.readShown()
	root := m.store.Root
	return func() tea.Msg { return chatAuthorsMsg{root: root, authors: identity.RecentAuthors(root)} }
}

// chatAuthorsRead is the recent authors coming in: they join the people of an
// open Chat tab.
func (m *Model) chatAuthorsRead(msg chatAuthorsMsg) {
	if msg.root != m.store.Root {
		return
	}
	m.chatAuthors = msg.authors
	if m.mode == modeComms && m.commsTab == commsChat {
		m.refreshChat()
		m.readShown()
	}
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
	m.answerStatus = ""
	if m.answering != nil {
		m.keyAnswering(k, s)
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

// chatInput is what is being written to the person the chat is with.
func (m *Model) chatInput() string { return m.chatDrafts[m.chatKey()] }

func (m *Model) setChatInput(text string) { m.setDraft(m.chatKey(), text) }

// chatKey is the chat the cursor is on.
func (m *Model) chatKey() chatKey { return chatKey{m.store.Root, m.chatPartner()} }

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
	case inbox.BySlug(boardPeople.Load(), m.chatPartner()) == nil && boardPeople.Load().Find(m.chatName(m.chatPartner())) != nil:
		m.chatStatus = "not sent: the people list has two people whose names lead to this chat; see jaira people"
		return nil
	}
	mail := inbox.Mail{To: m.chatName(m.chatPartner()), Text: text, Ask: inbox.GuessAsk(text), Lang: inbox.GuessLang(text)}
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
// message opens the chat with the person who wrote it; a chat's question is
// answered (keyAnswering); an entry about a ticket opens the ticket's detail,
// without acking the ticket's entries.
func (m *Model) openCommsEntry(e inbox.Entry) {
	if e.Kind == inbox.Message {
		m.openChatWith(e.From)
		return
	}
	if e.Chat != nil {
		m.answering = &answering{key: e.Key, question: *e.Chat, pick: -1}
		if len(e.Chat.Options) == 0 {
			m.answering.pick = 0
		}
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
// who goes by name, or onto the people list when they are not in it.
func (m *Model) openChatWith(name string) {
	m.showCommsTab(commsChat)
	for _, slug := range []string{name, inbox.Slug(name)} {
		if i := slices.Index(m.chatPartners, m.partnerOf(slug)); i >= 0 {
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

// loadChat reads the people of the Chat tab and the conversation with the one
// the cursor is on, with its newest message selected. It reads this
// computer's copy of the messages and fetches nothing.
func (m *Model) loadChat() {
	m.loadChatPeople()
	m.loadConversation()
}

// refreshChat is loadChat for an open Chat tab no key was pressed in: the
// selected message stays selected, or the newest one when that was.
func (m *Model) refreshChat() {
	var selected inbox.ChatLine
	if m.chatMsgIdx < len(m.chatLines)-1 {
		selected = m.chatLines[m.chatMsgIdx]
	}
	m.loadChat()
	if i := slices.IndexFunc(m.chatLines, func(l inbox.ChatLine) bool { return sameMail(l.Mail, selected.Mail) }); i >= 0 {
		m.chatMsgIdx = i
	}
}

// chatPartner is the person the cursor is on, "" with nobody in the list.
func (m *Model) chatPartner() string {
	if m.chatIdx >= len(m.chatPartners) {
		return ""
	}
	return m.chatPartners[m.chatIdx]
}

// loadChatPeople reads who the reader can chat with: everybody they have
// messages with, then everybody else active here (identity.Active), each group by
// name. A person is there once, whichever of their names on the people list the
// messages are under, and the reader is not. Nothing but that list joins two
// names: the other side reads its inboxes by it, and an answer to a name it does
// not have would be lost. The cursor stays on its person, who stays in the list
// until it leaves them: it never moves by itself onto somebody whose messages it
// would read, or to whom a line is not addressed.
func (m *Model) loadChatPeople() {
	current := m.chatPartner()
	box, listed := m.refSync.Mail(), boardPeople.Load()
	if box == nil {
		m.moveDrafts()
		m.chatPartners, m.chatFocus = nil, chatPeople
		return
	}
	chats, err := box.Chats(listed)
	if err != nil {
		m.warnings = append(m.warnings, "chat: "+err.Error())
		return
	}
	var mine []string
	for _, a := range identity.Aliases(m.store.Root) {
		mine = append(mine, inbox.Slug(a))
	}
	m.moveDrafts()
	names := map[string]string{}
	m.chatMail, m.chatPerson = chats, map[string]string{}
	for _, p := range listed.Sorted() {
		for _, n := range listed.Names(p.Name) {
			slug, partner := inbox.Slug(n), inbox.Slug(listed.Canonical(n))
			if was, ok := m.chatPerson[slug]; ok && was != partner {
				partner = slug // a name of two people with one slug is neither's
			}
			m.chatPerson[slug] = partner
		}
		names[inbox.Slug(p.Name)] = p.Name
	}
	current = m.partnerOf(current)
	var partners []string
	add := func(partner string) {
		if partner != "" && !slices.Contains(mine, partner) && !slices.Contains(partners, partner) {
			partners = append(partners, partner)
		}
	}
	for partner := range chats {
		add(partner)
	}
	// A name the people list does not know under an email of the reader is the
	// reader, on another computer; a listed one is who the list says, whichever
	// email a shared computer commits with.
	others := slices.DeleteFunc(slices.Clone(m.chatAuthors), func(a gitrepo.Author) bool { return m.isMe(a.Email) && listed.Find(a.Name) == nil })
	for _, name := range identity.Active(m.allTickets, others, listed) {
		partner := inbox.Slug(name)
		names[partner] = name
		add(partner)
	}
	if name, ok := m.chatNames[current]; ok && names[current] == "" {
		names[current] = name
	}
	add(current)
	m.chatNames = names
	sort.SliceStable(partners, func(i, j int) bool {
		a, b := partners[i], partners[j]
		if talkedA, talkedB := len(chats[a]) > 0, len(chats[b]) > 0; talkedA != talkedB {
			return talkedA
		}
		if nameA, nameB := strings.ToLower(m.chatName(a)), strings.ToLower(m.chatName(b)); nameA != nameB {
			return nameA < nameB
		}
		return a < b
	})
	m.chatPartners = partners
	if i := slices.Index(partners, current); i >= 0 {
		m.chatIdx = i
	} else {
		m.chatIdx, m.chatFocus = min(m.chatIdx, max(0, len(partners)-1)), chatPeople
	}
}

// loadConversation shows the messages between the reader and the person the
// cursor is on, under all of their names, and selects the newest.
func (m *Model) loadConversation() {
	m.chatLines = m.chatMail[m.chatPartner()]
	m.chatMsgIdx = max(0, len(m.chatLines)-1)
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
	if m.answering != nil {
		b.WriteString(m.renderAnswering(m.commsRows(1 + len(hints))))
	} else {
		b.WriteString(m.renderNotifications(m.commsRows(1 + len(hints))))
	}
	for _, l := range hints {
		b.WriteString("\n" + styMeta.Render(l))
	}
	return b.String()
}

// commsHints are the footer lines of the tab shown.
func (m *Model) commsHints() []string {
	hints := []string{"enter open", "x del", "↑ ↓ move", "N C or shift+← → tabs", "esc close"}
	switch {
	case m.commsTab == commsChat:
		hints = m.chatHints()
	case m.answering != nil:
		hints = m.answerHints()
	}
	lines := wrapHints(hints, max(1, m.commsInner()))
	if m.commsTab == commsNotification && m.answerStatus != "" {
		lines = append(strings.Split(wrap(m.answerStatus, max(1, m.commsInner()), 0), "\n"), lines...)
	}
	return lines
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
	case e.Kind == inbox.Message:
		return inbox.Clean(boardPeople.Load().Canonical(e.From)) + "  " + inbox.Clean(e.Text)
	case e.Kind == inbox.WorkerNews:
		return inbox.Clean(cmp.Or(ticket.Handle(e.ID), "workers")) + "  " + inbox.Clean(e.Text)
	case e.Chat != nil:
		return strings.TrimSpace(inbox.Clean(e.About) + "  " + inbox.Clean(e.Title))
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
	if e.Chat != nil {
		field("about", e.About)
		if !e.At.IsZero() {
			field("at", e.At.Local().Format("2006-01-02 15:04"))
		}
		b.WriteString("\n" + strings.Join(questionLines(*e.Chat, width), "\n") + "\n")
		return b.String()
	}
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

// chatName is the name a chat partner is shown by: the one the people list has
// now, else their tickets and commits, else the slug without the hash inbox.Slug
// adds.
func (m *Model) chatName(partner string) string {
	if p := inbox.BySlug(boardPeople.Load(), partner); p != nil {
		return p.Name
	}
	if name := m.chatNames[partner]; name != "" {
		return name
	}
	return inbox.Unslug(partner)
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
	line := "> " + inbox.Clean(m.chatInput()) + "_"
	if over := lipgloss.Width(line) - room; over > 0 {
		r := []rune(inbox.Clean(m.chatInput()))
		line = "> …" + string(r[min(len(r), over+1):]) + "_"
	}
	line = truncate(line, room)
	return stySelected.Render(line) + styMeta.Render(truncate(status, w-lipgloss.Width(line)))
}

// chatLabel is a chat partner's name with the number of unread messages from
// them, and chatPeopleWidth the width of the column of these. A long name is cut:
// the column takes no more than two fifths of the box.
func (m *Model) chatLabel(partner string) string {
	unread := ""
	if n := m.unreadFrom(partner); n > 0 {
		unread = fmt.Sprintf("  %d new", n)
	}
	return truncate(inbox.Clean(m.chatName(partner)), max(1, m.commsInner()*2/5-2-lipgloss.Width(unread))) + unread
}

func (m *Model) chatPeopleWidth() int {
	w := 0
	for _, p := range m.chatPartners {
		w = max(w, lipgloss.Width(m.chatLabel(p))+2)
	}
	return w
}

// renderChat is the Chat tab: the people on the left, each with the number of
// unread messages from them and dimmed when there are no messages with them, and
// on the right the conversation with the one under the cursor, oldest first. A
// line the reader wrote starts with "> ". In rows lines the people scroll with the cursor and
// the conversation keeps the selected message in view, the newest one until
// the reader moves.
func (m *Model) renderChat(rows int) string {
	if len(m.chatPartners) == 0 {
		return styMeta.Render("Nobody else is active in this repository yet.") + "\n"
	}
	start, end := fitWindow(m.chatIdx, rowCosts(len(m.chatPartners)), rows)
	people := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		name := m.chatLabel(m.chatPartners[i])
		switch {
		case i != m.chatIdx && len(m.chatMail[m.chatPartners[i]]) == 0:
			people = append(people, styMeta.Render("  "+name))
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
