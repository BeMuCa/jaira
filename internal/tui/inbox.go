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
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/settings"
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

// noteRow is a line of the Notification tab: the heading of a section, one entry
// under it, or, under the entries of a section that hides some, the line that says
// how many. A heading and that line have all of the section's entries.
type noteRow struct {
	title   string
	heading bool
	all     []inbox.Entry // nil on an entry
	hidden  int           // how many of all are not listed
	entry   inbox.Entry
}

// id names the row across reloads, wherever it is in the list.
func (r noteRow) id() string {
	switch {
	case r.heading:
		return "heading:" + r.title
	case r.all != nil:
		return "hidden:" + r.title
	}
	return r.entry.Key
}

// isEntry says that the row is one notification.
func (r noteRow) isEntry() bool { return r.all == nil }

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

// mailboxMsg is the end of creating the reader's mailbox on the board at root, with
// the people list as it is then.
type mailboxMsg struct {
	root   string
	people *people.List
	stands inbox.Mailbox
	err    error
}

// loadInbox reads what waits for this person: the recorded entries and the ones
// the board state implies, newest first, and lays them out for the Notification
// tab (layNotes). It is a file read plus the tickets and milestones the reload already
// loaded, so it never touches the network. The selection stays on its entry
// wherever that is in the new list. A file that cannot be read leaves the list as
// it was.
func (m *Model) loadInbox() {
	m.inboxStuck = false
	looked, err := inbox.Look(m.store, m.allTickets, m.milestones, m.isMe, refsync.PRKnown(m.store.RepoStateDir()), m.chatQuestions(), settings.Load().NotificationLimits())
	if err != nil {
		m.warnings = append(m.warnings, "inbox: "+err.Error())
		return
	}
	was, selected := m.noteRows, m.commsGone
	if r, ok := m.selectedNote(); ok {
		selected = r.id()
	}
	m.inboxEntries, m.inboxMarked, m.inboxRead = looked.Entries, map[string]bool{}, looked.Read
	for _, e := range m.inboxEntries {
		if e.ID != "" {
			m.inboxMarked[e.ID] = true
		}
	}
	m.layNotes()
	m.commsGone = ""
	if title, ok := strings.CutPrefix(selected, "hidden:"); ok && m.noteIndex(selected) < 0 {
		selected = "heading:" + title // it counts the hidden ones where nothing else is listed
	}
	if i := m.noteIndex(selected); i >= 0 {
		m.commsIdx = i
	} else if selected != "" {
		m.commsGone = selected
		i, below := m.nearestNote(was, m.commsIdx)
		if !below {
			i++ // its place is after the row that is left above it
		}
		m.commsIdx = i
	}
	if !looked.Upkeep.None() {
		if err := inbox.Keep(m.store.RepoStateDir(), looked.Upkeep); err != nil {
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

// layNotes lays the notifications out in sections by kind (inbox.Section), the
// one with the newest entry on top and each newest first. At the same time the
// order of inbox.Section counts. A section is folded up unless the reader opened
// it, and then shows only the entries that were not seen when it was folded up: one
// seen since stays, so that it does not vanish under the selection. Under them a
// row says how many are hidden; a section that shows none has only its heading.
// Messages are left out: they are in the Chat tab.
func (m *Model) layNotes() {
	byTitle, order := map[string][]inbox.Entry{}, map[string]int{}
	var titles []string
	for _, e := range m.inboxEntries {
		if e.Kind == inbox.Message {
			continue
		}
		place, title := inbox.Section(e.Kind)
		if byTitle[title] == nil {
			titles, order[title] = append(titles, title), place
		}
		byTitle[title] = append(byTitle[title], e)
	}
	sort.SliceStable(titles, func(i, j int) bool {
		a, b := byTitle[titles[i]][0].At, byTitle[titles[j]][0].At
		if !a.Equal(b) {
			return a.After(b)
		}
		return order[titles[i]] < order[titles[j]]
	})
	m.noteRows = nil
	for _, title := range titles {
		all := byTitle[title]
		var shown []noteRow
		for _, e := range all {
			if !m.inboxRead[e.Key] {
				m.noteShown[e.Key] = true
			}
			if m.noteOpen[title] || m.noteShown[e.Key] {
				shown = append(shown, noteRow{title: title, entry: e})
			}
		}
		hidden := len(all) - len(shown)
		m.noteRows = append(m.noteRows, noteRow{title: title, heading: true, all: all, hidden: hidden})
		m.noteRows = append(m.noteRows, shown...)
		if hidden > 0 && len(shown) > 0 {
			m.noteRows = append(m.noteRows, noteRow{title: title, all: all, hidden: hidden})
		}
	}
}

// foldNotes is enter on a heading or on the line under its entries: it shows the
// hidden entries of the section, and with none hidden folds it up to the ones not
// seen yet.
func (m *Model) foldNotes(r noteRow) {
	m.noteOpen[r.title] = r.hidden > 0
	if r.hidden == 0 {
		for _, e := range r.all {
			delete(m.noteShown, e.Key)
		}
	}
	m.layNotes()
}

// noteIndex is where the row with this id is, -1 when it is nowhere.
func (m *Model) noteIndex(id string) int {
	return slices.IndexFunc(m.noteRows, func(r noteRow) bool { return r.id() == id })
}

// nearestNote is the row that takes the place of row i of the list as it was: the
// first one still there below it in its section, else above it in its section,
// else below or above it at all. below says which side it was on. A section
// can move when its newest entry leaves, so the place alone does not say it.
func (m *Model) nearestNote(was []noteRow, i int) (at int, below bool) {
	last := len(m.noteRows) - 1
	if i >= len(was) {
		return max(0, last), last < 0
	}
	for _, same := range []bool{true, false} {
		for _, step := range []int{1, -1} {
			for j := i; j >= 0 && j < len(was); j += step {
				if same && was[j].title != was[i].title {
					continue
				}
				if at := m.noteIndex(was[j].id()); at >= 0 {
					return at, step > 0
				}
			}
		}
	}
	return 0, true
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
		if !m.inboxRead[e.Key] && e.Kind != inbox.ChatQuestion && match(e) {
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
	// A message that arrived below the selected one, out of the window, is not seen.
	below := map[string]bool{}
	if len(m.chatLines) > 0 && m.unreadFrom(m.chatPartner()) > 0 {
		_, _, to := m.chatWindow(m.commsRows(2 + len(m.commsHints())))
		for _, l := range m.chatLines[to:] {
			below[l.Key] = true
		}
	}
	m.markRead(func(e inbox.Entry) bool { return m.sentBy(e, m.chatPartners[m.chatIdx]) && !below[e.Key] })
}

// sentBy says whether e is a message shown in the chat with this partner.
func (m *Model) sentBy(e inbox.Entry, partner string) bool {
	return e.Kind == inbox.Message && m.chatOf[e.Key] == partner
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

// openComms opens Comms over the board on the Notification tab, every section
// folded up, with the selection on the first entry not seen yet, which reads
// that one, or else on the first heading, which reads none. Opening it acks nothing: an
// entry is acked only by x on it.
func (m *Model) openComms() {
	m.returnTo = m.mode
	m.mode = modeComms
	m.commsTab = commsNotification
	m.chatFocus, m.chatStatus, m.chatRefs = chatPeople, "", nil
	m.noteOpen, m.noteShown = map[string]bool{}, map[string]bool{}
	m.layNotes()
	m.commsIdx, m.commsGone = max(0, slices.IndexFunc(m.noteRows, noteRow.isEntry)), ""
	m.loadChat()
	m.readShown()
}

// openMailbox is o in the Chat tab of a reader without a mailbox: it creates one, or
// switches on the one that is off. It needs the remote, so it runs off the key and
// reports back with mailboxMsg.
func (m *Model) openMailbox() tea.Cmd {
	box := m.refSync.Mail()
	if box == nil {
		m.chatStatus = "no mailbox created: it travels on a git ref, and this board has no repository"
		return nil
	}
	if m.mailboxBusy {
		return nil
	}
	m.mailboxBusy, m.chatStatus = true, "creating your mailbox..."
	root := m.store.Root
	return func() tea.Msg {
		stands, err := box.OpenMailbox()
		l, lerr := people.Load(box.Repo)
		return mailboxMsg{root: root, people: l, stands: stands, err: cmp.Or(err, lerr)}
	}
}

// mailboxOpened is the answer coming back, with a people list that has the reader now,
// and maybe others who came with the same fetch.
func (m *Model) mailboxOpened(msg mailboxMsg) {
	if msg.root != m.store.Root {
		return // the other board says how it stands once it is open again
	}
	m.mailboxBusy = false
	if msg.people != nil {
		boardPeople.Store(msg.people)
		if m.mode == modeComms && m.commsTab == commsChat {
			m.refreshChat()
			m.readShown()
		}
	}
	switch {
	case msg.err != nil:
		m.chatStatus = "no mailbox created: " + inbox.Clean(msg.err.Error())
	case msg.stands == inbox.MailboxOn:
		m.chatStatus = "your mailbox is on"
	default:
		m.chatStatus = "no mailbox yet: the first fetch that can creates it"
	}
	if m.mode != modeComms || m.commsTab != commsChat {
		m.flash(m.chatStatus)
	}
}

// keyComms drives Comms. N and C switch tabs, and shift with the left or right
// arrow switches to the other one; the up and down arrows move the cursor in the
// tab, enter opens the entry under the cursor or folds the section of a heading,
// x deletes the entry (acks it), m opens a ticket it names, and esc closes. j and k do nothing here: the arrows are the one way to move.
//
// In the Chat tab enter goes one step in: from the people into the
// conversation, from the conversation into writing, and from writing it sends; with
// a draft to the person it goes from the people straight into writing on.
// esc goes one step out the same way, and from the people closes Comms. m in a
// conversation opens what the selected message points at with @, and x
// acknowledges that message. o creates the mailbox of a reader who has none.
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
			m.chatFocus, m.chatStatus, m.chatUp = chatPeople, "", 0 // the newest message is in view again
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
			if r, ok := m.selectedNote(); ok && r.isEntry() {
				m.openCommsEntry(r.entry)
			} else if ok {
				m.foldNotes(r)
			}
		case m.chatFocus == chatPeople && len(m.chatPartners) > 0:
			m.chatFocus = chatConversation
			if m.draftTo(m.chatPartner()) != "" {
				m.chatFocus, m.chatResumed = chatTyping, true
				if !m.chatSending {
					m.chatStatus = ""
				}
			}
			m.loadChat()
		case m.chatFocus == chatConversation:
			m.chatFocus, m.chatStatus = chatTyping, ""
		}
	case "x":
		if chat && m.chatFocus == chatConversation {
			m.ackMessage()
		} else if e, ok := m.selectedEntry(); ok && !chat {
			m.ackEntry(e)
		}
	case "m":
		if chat && m.chatFocus == chatConversation {
			m.openMention()
		} else if e, ok := m.selectedEntry(); ok && !chat {
			m.openNoteTickets(e)
		}
	case "o":
		if chat && m.chatFocus == chatPeople && m.mailbox != inbox.MailboxOn {
			return m.openMailbox()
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

// draftTo is the start of what was begun and not sent to a chat partner, enough for
// any line, and "" without a word in it. Every row of the chat asks, so it does not
// go through all of a long text.
func (m *Model) draftTo(partner string) string {
	text := strings.TrimSpace(m.chatDrafts[chatKey{m.store.Root, partner}])
	for len(text) > 0 {
		n := min(len(text), 2000)
		if start := inbox.Clean(strings.ToValidUTF8(text[:n], "")); start != "" {
			return start
		}
		text = text[n:] // all of it was invisible
	}
	return ""
}

func (m *Model) setChatInput(text string) {
	m.chatResumed = false
	m.setDraft(m.chatKey(), text)
}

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
// writing and keeps what was written, and the rest is text. The enter right after
// the one that opened a draft from the people list does not send yet: two in a row
// lead from there into an empty line, and a message that is out cannot be taken back.
func (m *Model) keyChatTyping(k tea.KeyPressMsg, s string) tea.Cmd {
	if m.keySuggest(s) {
		return nil
	}
	defer m.typedOn()
	resumed := m.chatResumed
	m.chatResumed = false
	if resumed && s == "enter" && m.chatSending {
		m.chatResumed = true // nothing can be sent yet, and this enter asked for nothing
		return nil
	}
	if resumed && s == "enter" {
		m.chatStatus = "press enter again to send this"
		return nil
	}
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
		} else {
			m.refreshChat() // the person may be in the list only for this draft
		}
	case len(msg.sent.Unconfirmed) > 0:
		m.chatStatus = inbox.Clean(fmt.Sprintf("sent, but not to a new key of %s: confirm it with jaira people trust", msg.to))
	default:
		m.chatStatus = "sent"
	}
	if msg.sent.Published {
		m.chatStatus += "; " + inbox.KeyPublished
	}
	if msg.sent.NoCopy != "" {
		m.chatStatus += "; your other computers cannot read it: see 'your name on the people list' in Comms"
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
	text := m.chatLines[m.chatMsgIdx].Text
	refs := onePerPerson(append(inbox.Refs(text, m.allTickets, m.milestones), m.peopleIn(text)...))
	switch len(refs) {
	case 0:
		m.chatStatus = "this message points at no ticket or milestone and at nobody to write to"
	case 1:
		m.openChatRef(refs[0])
	default:
		m.chatRefs, m.chatRefIdx = refs, 0
	}
}

// openChatRef opens a ticket's detail, from which esc comes back to Comms, a
// milestone in the roadmap, or the conversation with a person.
func (m *Model) openChatRef(r inbox.Ref) {
	m.chatRefs = nil
	if r.Person != "" {
		m.openChatPartner(r.Person)
		return
	}
	if r.Milestone != "" {
		m.openLayer()
		m.openMilestoneDetail(r.Milestone)
		return
	}
	m.openTicketFromComms(r.Ticket)
}

// keyChatRefs drives the list m opens on a message or notification that names several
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
		if !m.chatSending {
			m.chatStatus = "" // it was about the row before
		}
		if m.chatFocus == chatConversation {
			m.moveMessage(d)
			return
		}
		if n := len(m.chatPartners); n > 0 {
			m.chatIdx = (m.chatIdx + d + n) % n
			m.loadChat()
		}
		return
	}
	if n := len(m.noteRows); n > 0 {
		if m.commsGone != "" && d > 0 {
			d = 0 // the row after the one that left stands in its place
		}
		m.commsGone = ""
		m.commsIdx = (m.commsIdx + d + n) % n
	}
}

// moveMessage moves through the conversation by d: a message taller than the pane
// a page at a time, and past its start or end on to the next one.
func (m *Model) moveMessage(d int) {
	rows := m.commsRows(2 + len(m.commsHints()))
	hidden := func() int {
		if m.chatMsgIdx >= len(m.chatLines) {
			return 0
		}
		return max(0, len(m.chatMessages(m.chatWidth(), -1)[m.chatMsgIdx])-rows)
	}
	most, page := hidden(), max(1, rows-2)
	at := min(m.chatUp, most)
	if d < 0 && at < most || d > 0 && at > 0 {
		m.chatUp = max(0, min(at-d*page, most))
		return
	}
	next := max(0, min(m.chatMsgIdx+d, len(m.chatLines)-1))
	if next == m.chatMsgIdx {
		return
	}
	m.chatMsgIdx, m.chatUp = next, 0
	if d > 0 {
		m.chatUp = hidden() // from above one comes to its start
	}
}

// selectedNote is the row under the notification cursor; there is none after the
// selected one left the list by itself, until the reader moves.
func (m *Model) selectedNote() (noteRow, bool) {
	if m.commsGone != "" || m.commsIdx < 0 || m.commsIdx >= len(m.noteRows) {
		return noteRow{}, false
	}
	return m.noteRows[m.commsIdx], true
}

// selectedEntry is the entry under the notification cursor; a heading is none, and
// neither is the line that says how many are hidden.
func (m *Model) selectedEntry() (inbox.Entry, bool) {
	r, ok := m.selectedNote()
	return r.entry, ok && r.isEntry()
}

// openCommsEntry is enter on an entry. It removes nothing: only x does. A
// chat's question is answered (keyAnswering); an entry about a ticket opens the
// ticket's detail, without acking the ticket's entries.
func (m *Model) openCommsEntry(e inbox.Entry) {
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
	m.markRead(func(x inbox.Entry) bool { return x.Key == e.Key })
	m.openTicketFromComms(e.ID)
}

// ackEntry acks one entry by its key, and only that one. A derived entry comes
// back only when its key changes.
func (m *Model) ackEntry(e inbox.Entry) bool {
	if err := inbox.Ack(m.store.RepoStateDir(), e.Key); err != nil {
		m.notify(err.Error(), true)
		return false
	}
	was, i := m.noteRows, m.commsIdx
	m.loadInbox()
	m.commsGone = ""
	m.commsIdx, _ = m.nearestNote(was, i)
	return true
}

// ackMessage acks the selected message of the conversation, and only that one:
// reading a message leaves it on the remote. This computer's copy stays.
func (m *Model) ackMessage() {
	if m.chatMsgIdx >= len(m.chatLines) {
		return
	}
	l := m.chatLines[m.chatMsgIdx]
	i := slices.IndexFunc(m.inboxEntries, func(e inbox.Entry) bool { return e.Kind == inbox.Message && e.Key == l.Key })
	switch {
	case i < 0 && l.Out:
		m.chatStatus = "x acknowledges a message you received, not one you wrote"
		return
	case i < 0:
		m.chatStatus = "acknowledged already"
		return
	}
	if err := inbox.Ack(m.store.RepoStateDir(), m.inboxEntries[i].Key); err != nil {
		m.chatStatus = "not acknowledged: " + inbox.Clean(err.Error())
		return
	}
	m.loadInbox()
	m.chatStatus = "acknowledged: it leaves the remote after 7 days"
}

// loadChat reads the people of the Chat tab and the conversation with the one
// the cursor is on, with its newest message selected. It reads this
// computer's copy of the messages and fetches nothing.
func (m *Model) loadChat() {
	m.loadChatPeople()
	m.loadConversation()
}

// refreshChat is loadChat for an open Chat tab no key was pressed in: in the
// conversation the selected message stays selected, also the newest one when
// another arrives, since x acts on it. Elsewhere the newest one is in view.
func (m *Model) refreshChat() {
	var selected string
	if m.chatFocus == chatConversation && m.chatMsgIdx < len(m.chatLines) || m.chatMsgIdx < len(m.chatLines)-1 {
		selected = m.chatLines[m.chatMsgIdx].Key
	}
	up := m.chatUp
	m.loadChat()
	if i := slices.IndexFunc(m.chatLines, func(l inbox.ChatLine) bool { return l.Key == selected }); selected != "" && i >= 0 {
		m.chatMsgIdx, m.chatUp = i, up
	}
}

// chatPartner is the person the cursor is on, "" with nobody in the list.
func (m *Model) chatPartner() string {
	if m.chatIdx >= len(m.chatPartners) {
		return ""
	}
	return m.chatPartners[m.chatIdx]
}

// loadChatPeople reads who the reader can chat with (inbox.CircleOf). The Chat tab
// is the one place that shows a message, so the ones that wait are in it even where
// this computer's copy lacks them: they would be counted for ever. The cursor
// stays on its person, who stays in the list until it leaves them: it never moves
// by itself onto somebody whose messages it would read, or to whom a line is not
// addressed.
func (m *Model) loadChatPeople() {
	current := m.chatPartner()
	box, listed := m.refSync.Mail(), boardPeople.Load()
	in := inbox.Around{List: listed, Me: append(identity.Aliases(m.store.Root), m.myAliases...), Stands: inbox.NoMailbox,
		Waiting: m.inboxEntries, Tickets: m.allTickets, Open: current, Names: m.chatNames}
	if box != nil {
		in.Stands = box.Mailbox(listed)
		var err error
		if in.Talks, err = box.Chats(listed); err != nil {
			m.warnings = append(m.warnings, "chat: "+err.Error())
			in.Talks = m.chatMail // what was read last
		}
	}
	m.moveDrafts()
	for k := range m.chatDrafts {
		if k.board == m.store.Root && m.draftTo(k.slug) != "" {
			in.Kept = append(in.Kept, k.slug)
		}
	}
	c := inbox.CircleOf(in)
	m.mailbox, m.chatOf = in.Stands, c.Of
	m.chatPartners, m.chatNames, m.chatMail, m.chatPerson = c.Partners, c.Names, c.Talks, c.Slugs
	if i := slices.Index(m.chatPartners, c.Slugs.Partner(current)); i >= 0 {
		m.chatIdx = i
	} else {
		m.chatIdx, m.chatFocus = min(m.chatIdx, max(0, len(m.chatPartners)-1)), chatPeople
	}
}

// loadConversation shows the messages between the reader and the person the
// cursor is on, under all of their names, and selects the newest.
func (m *Model) loadConversation() {
	m.chatLines = m.chatMail[m.chatPartner()]
	m.chatMsgIdx, m.chatUp = max(0, len(m.chatLines)-1), 0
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
		} else if list := m.suggestions(); len(list) > 0 {
			chat = m.overSuggestions(chat, rows, list)
		}
		b.WriteString(chat + m.chatBesideLine(m.chatComposer(), 2))
		for _, l := range hints {
			b.WriteString("\n" + styMeta.Render(l))
		}
		return b.String()
	}
	hints := m.commsHints()
	if m.answering != nil {
		b.WriteString(m.renderAnswering(m.commsRows(1 + len(hints))))
	} else {
		rows := m.commsRows(1 + len(hints))
		notes := m.renderNotifications(rows)
		if m.chatRefs != nil {
			notes = m.overChatRefs(notes, rows)
		}
		b.WriteString(notes)
	}
	for _, l := range hints {
		b.WriteString("\n" + styMeta.Render(l))
	}
	return b.String()
}

// commsHints are the footer lines of the tab shown.
func (m *Model) commsHints() []string {
	hints := []string{"enter open or unfold", "m named ticket", "x del", "↑ ↓ move", "N C or shift+← → tabs", "esc close"}
	switch {
	case m.commsTab == commsChat || m.chatRefs != nil:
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

// renderNotifications is the Notification tab: on the left the sections (see
// layNotes), a blank line between two, each a heading with its count and how many
// are not seen yet, and indented under it its entries, one line each; on the right
// the selected one with every field. The arrow of a heading points down when there
// is anything under it. All sections are equally bright, whether they ask something
// of the reader or not. An entry's row is the kind's marker, the ticket's handle
// and title (or its kind and name), "new" on one not looked at yet, and its age.
// The list scrolls to keep the cursor in rows lines.
func (m *Model) renderNotifications(rows int) string {
	if len(m.noteRows) == 0 {
		return styMeta.Render("Nothing waiting for you.") + "\n"
	}
	listW := m.commsListWidth()
	costs := rowCosts(len(m.noteRows))
	for i, r := range m.noteRows {
		if i > 0 && r.heading {
			costs[i]++ // the blank line before it
		}
	}
	start, end := fitWindow(min(m.commsIdx, len(m.noteRows)-1), costs, rows)
	now := time.Now()
	var list []string
	for i := start; i < end; i++ {
		r := m.noteRows[i]
		var line, isNew, age string
		sty, fresh := lipgloss.NewStyle(), styAsks
		switch {
		case r.heading:
			if i > start {
				list = append(list, "")
			}
			sty = styLaneTitle
			mark, count := "▸ ", fmt.Sprintf("  %d", len(r.all))
			if r.hidden < len(r.all) {
				mark = "▾ "
			}
			if n := m.unseenIn(r.all); n > 0 {
				isNew = fmt.Sprintf("%d new", n)
			}
			line = mark + truncate(r.title, listW-2-2-len(count)-len(isNew)-1) + count
		case !r.isEntry():
			sty = styMeta
			line = "  " + truncate(fmt.Sprintf("%d seen, enter shows", r.hidden), listW-4)
		default:
			age = commsAge(r.entry.At, now)
			if !m.inboxRead[r.entry.Key] {
				isNew = "new "
			}
			line = "  " + inbox.Marker(r.entry.Kind) + " " + truncate(commsRowText(r.entry), listW-4-len(isNew+age)-1-2)
		}
		gutter := "  "
		if i == m.commsIdx && m.commsGone == "" {
			gutter, sty, fresh = "▌ ", stySelected, stySelected
		}
		line += strings.Repeat(" ", max(1, listW-2-lipgloss.Width(line)-len(isNew+age)))
		list = append(list, sty.Render(gutter+line)+fresh.Render(isNew)+sty.Render(age))
	}
	width := max(commsMinDetail, m.commsInner()-listW-3)
	detail := styMeta.Render("The selected entry is gone.")
	if r, ok := m.selectedNote(); ok && r.isEntry() {
		detail = m.commsDetail(r.entry, width)
	} else if ok {
		does, unseen := "enter shows all of them", m.unseenIn(r.all)
		switch {
		case r.hidden > 0:
		case unseen == len(r.all):
			does = "all of them are new, so none folds up"
		default:
			does = "enter folds them up, only the new ones stay"
		}
		detail = styLaneTitle.Render(truncate(r.title, width)) + "\n" +
			wrap(fmt.Sprintf("%d in this section, %d new", len(r.all), unseen), width, 0) + "\n" +
			styMeta.Render(wrap(does, width, 0))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(list, "\n"), "   ", clipHeight(strings.TrimRight(detail, "\n"), rows)) + "\n"
}

// unseenIn is how many of these entries are not looked at yet.
func (m *Model) unseenIn(entries []inbox.Entry) int {
	n := 0
	for _, e := range entries {
		if !m.inboxRead[e.Key] {
			n++
		}
	}
	return n
}

// commsRowText is what a list row says after its marker: a ticket's handle and
// title, or else the kind and the name it is about.
func commsRowText(e inbox.Entry) string {
	switch {
	case inbox.AboutMessages(e.Kind):
		return inbox.Clean(inbox.Label(e.Kind)) + "  " + inbox.Clean(boardPeople.Load().Canonical(e.From))
	case e.Kind == inbox.WorkerNews:
		return inbox.Clean(cmp.Or(ticket.Handle(e.ID), "workers")) + "  " + inbox.Clean(e.Text)
	case e.Chat != nil:
		return strings.TrimSpace(inbox.Clean(e.About) + "  " + inbox.Clean(e.Title))
	case e.ID != "":
		return inbox.Clean(ticket.Handle(e.ID)) + "  " + inbox.Clean(e.Title)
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

// chatName is the name a chat partner is shown by.
func (m *Model) chatName(partner string) string {
	return inbox.Circle{Names: m.chatNames}.Name(boardPeople.Load(), partner)
}

// chatHints are the Chat tab's keys where its focus is.
func (m *Model) chatHints() []string {
	switch {
	case m.chatRefs != nil:
		return []string{"↑ ↓ pick", "enter open", "esc back"}
	case len(m.suggestions()) > 0:
		return []string{"↑ ↓ pick", "enter take", "esc close the list"}
	case m.chatFocus == chatTyping:
		return []string{"enter send", "@ person, ticket or milestone", "esc stop writing"}
	case m.chatFocus == chatConversation:
		return []string{"enter write", "x acknowledge", "m open @ mention", "↑ ↓ message", "esc back"}
	}
	hints := []string{"enter open", "↑ ↓ move", "N C or shift+← → tabs", "esc close"}
	if m.draftTo(m.chatPartner()) != "" {
		hints[0] = "enter go on writing"
	}
	if m.mailbox == inbox.MailboxOn {
		return hints
	}
	if len(m.chatPartners) == 0 {
		hints = hints[2:]
	}
	switch m.mailbox {
	case inbox.MailboxWanted:
		return append([]string{"o try now"}, hints...)
	case inbox.MailboxOff:
		return append([]string{"o switch my mailbox on"}, hints...)
	}
	return append([]string{"o create my mailbox"}, hints...)
}

// chatComposer is the two lines under the conversation, as wide as it: the word
// about the last send or key, or what the selected message is about, and what is
// being written, with its end in view, or dimmed what was begun and not sent.
func (m *Model) chatComposer() string {
	w := m.chatWidth()
	off := ""
	if m.mailbox == inbox.MailboxOff && m.chatFocus == chatPeople && len(m.chatPartners) > 0 {
		off = "your mailbox is off, nobody can write to you: o switches it on"
	}
	status := styMeta.Render(truncate(cmp.Or(m.chatStatus, m.messageFacts(), off), w)) + "\n"
	if m.chatFocus != chatTyping {
		if draft := m.draftTo(m.chatPartner()); draft != "" {
			status += styMeta.Render(truncate("draft: "+draft, w))
		}
		return status
	}
	line := "> " + inbox.Clean(m.chatInput()) + "_"
	r := []rune(inbox.Clean(m.chatInput()))
	if lipgloss.Width(line) > w {
		r = r[max(0, len(r)-w):]
	}
	for len(r) > 0 && lipgloss.Width(line) > w {
		r = r[1:]
		line = "> …" + string(r) + "_"
	}
	return status + stySelected.Render(truncate(line, w))
}

// messageFacts is what the selected message wants, what it is about and its
// language.
func (m *Model) messageFacts() string {
	if m.chatFocus != chatConversation || m.chatMsgIdx >= len(m.chatLines) {
		return ""
	}
	l := m.chatLines[m.chatMsgIdx]
	facts := []string{string(l.Ask), "about " + l.About, l.Lang}
	if l.About == "" {
		facts[1] = ""
	}
	return inbox.Clean(strings.Join(slices.DeleteFunc(facts, func(f string) bool { return f == "" }), ", "))
}

// chatLabel is a chat partner's name with the number of unread messages from
// them and a word on a draft to them, and chatPeopleWidth the width of the column of these. A long name is cut:
// the column takes no more than two fifths of the box.
func (m *Model) chatLabel(partner string) string {
	unread := ""
	if n := m.unreadFrom(partner); n > 0 {
		unread = fmt.Sprintf("  %d new", n)
	}
	most := m.commsInner()*2/5 - 2
	// Not for the line being written: the column would change its width under it.
	writing := m.chatFocus == chatTyping && partner == m.chatPartner()
	if draft := "  draft"; !writing && m.draftTo(partner) != "" && lipgloss.Width(unread+draft) < most {
		unread += draft
	}
	return truncate(inbox.Clean(m.chatName(partner)), max(1, most-lipgloss.Width(unread))) + unread
}

func (m *Model) chatPeopleWidth() int {
	w := 0
	for _, p := range m.chatPartners {
		w = max(w, lipgloss.Width(m.chatLabel(p))+2)
	}
	return w
}

// chatWidth is the width of the conversation's column: what the people and the
// line beside them leave.
func (m *Model) chatWidth() int {
	if len(m.chatPartners) == 0 {
		return m.commsInner()
	}
	return max(commsMinChat+1, m.commsInner()-m.chatPeopleWidth()-3)
}

// chatBesideLine puts text into the conversation's column, rows lines high, with
// the line that divides it from the people on its left.
func (m *Model) chatBesideLine(text string, rows int, people ...string) string {
	lines := strings.Split(text, "\n")
	var b strings.Builder
	for i := range rows {
		name, line := "", ""
		if i < len(people) {
			name = people[i]
		}
		if i < len(lines) {
			line = lines[i]
		}
		if len(m.chatPartners) > 0 {
			name += strings.Repeat(" ", max(0, m.chatPeopleWidth()-lipgloss.Width(name))) + " " + styBar.Render("│") + " "
		}
		b.WriteString(strings.TrimRight(name+line, " "))
		if i < rows-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// chatStamp is when a message was written: the time today, else with its date.
func chatStamp(at, now time.Time) string {
	at, now = at.Local(), now.Local()
	switch {
	case at.IsZero():
		return ""
	case at.Year() != now.Year():
		return at.Format("02.01.06 15:04")
	case at.YearDay() != now.YearDay():
		return at.Format("02.01. 15:04")
	}
	return at.Format("15:04")
}

// chatMessages is the lines of each message of the conversation, width wide: the
// reader's own at the right, the other person's at the left, and at the far right
// a column with the time of each, which a pane too narrow for it goes without. A
// long message leaves a fifth of the room free where there is enough, so that it
// shows its side too. The mark of the selected one has a column before the text.
func (m *Model) chatMessages(width, selected int) [][]string {
	now, stampW := time.Now(), 0
	for _, l := range m.chatLines {
		stampW = max(stampW, len(chatStamp(l.At, now)))
	}
	room := width - 1 - stampW - 2
	if room < commsMinChat {
		room, stampW = width-1, 0
	}
	textW := room
	if room >= 40 {
		textW = room * 4 / 5
	}
	var msgs [][]string
	for i, l := range m.chatLines {
		from := ""
		if !l.Out {
			from = truncate(inbox.Clean(boardPeople.Load().Canonical(l.From)), room/3) + ": "
		}
		indent := lipgloss.Width(from)
		text := cmp.Or(inbox.Clean(l.Text), "(this message has no text)")
		lines := strings.Split(wrap(text, max(1, textW-indent), indent), "\n")
		markPeople(lines, text, m.peopleIn(l.Text))
		lines[0] = from + lines[0]
		block := 0
		for _, line := range lines {
			block = max(block, lipgloss.Width(line))
		}
		for j, line := range lines {
			mark, before := " ", 0
			if i == selected {
				mark = stySelected.Render("▌")
			}
			if l.Out {
				before = max(0, room-block)
				line = strings.Repeat(" ", block-lipgloss.Width(line)) + line
			}
			line = strings.Repeat(" ", before) + mark + line
			if j == 0 && stampW > 0 {
				stamp := chatStamp(l.At, now)
				line += strings.Repeat(" ", max(1, width-lipgloss.Width(line)-len(stamp))) + styMeta.Render(stamp)
			}
			lines[j] = line
		}
		msgs = append(msgs, lines)
	}
	return msgs
}

// chatWindow is the messages of the conversation (chatMessages) and which of them
// are in view in rows lines: around the selected one, or the newest while the
// reader is among the people.
func (m *Model) chatWindow(rows int) (msgs [][]string, from, to int) {
	sel, marked := len(m.chatLines)-1, -1
	if m.chatFocus != chatPeople {
		sel = min(m.chatMsgIdx, sel)
		marked = sel
	}
	msgs = m.chatMessages(m.chatWidth(), marked)
	costs := make([]int, len(msgs))
	for i, l := range msgs {
		costs[i] = len(l)
	}
	from, to = fitWindow(sel, costs, rows)
	return msgs, from, to
}

// mailboxText is what the Chat tab says while it has nobody to list, a paragraph
// each: what a mailbox is and the key that creates it, for a reader who has none.
func (m *Model) mailboxText() []string {
	var first string
	switch m.mailbox {
	case inbox.MailboxOn:
		return []string{"Nobody else has a mailbox on this board yet. Each person creates their own, in their Chat tab or with 'jaira mailbox on'."}
	case inbox.MailboxWanted:
		return []string{inbox.MailboxLater}
	case inbox.MailboxUnsure:
		return []string{"You have no mailbox here yet: " + inbox.ErrOtherLine.Error() + "."}
	case inbox.MailboxOff:
		first = "Your mailbox on this board is off. Press o to switch it on again."
	default:
		first = "You have no mailbox on this board. Press o to create it."
	}
	return []string{first, inbox.MailboxUse,
		"Messages are encrypted: only you and the person you write to can read them. This computer's public key goes next to your name on the board's people list, for all to see.",
		"Notifications work without a mailbox. 'jaira mailbox off' switches it off."}
}

// renderChat is the Chat tab: the people on the left, each with the number of
// unread messages from them and dimmed when there are no messages with them, and
// on the right of a line the conversation with the one under the cursor, oldest
// first (chatMessages). In rows lines the people scroll with the cursor and
// the conversation keeps the selected message in view, the newest one until
// the reader moves.
func (m *Model) renderChat(rows int) string {
	if len(m.chatPartners) == 0 {
		var text []string
		for _, p := range m.mailboxText() {
			text = append(text, wrap(p, min(m.commsInner(), 80), 0))
		}
		pane := clipHeight(strings.Join(text, "\n\n"), rows)
		return pane + strings.Repeat("\n", rows-lipgloss.Height(pane)+1)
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
	conv := []string{styMeta.Render(truncate(" No messages with this person yet.", m.chatWidth()))}
	if len(m.chatLines) > 0 {
		msgs, from, to := m.chatWindow(rows)
		conv = slices.Concat(msgs[from:to]...)
		if len(conv) > rows {
			end := len(conv) - min(m.chatUp, len(conv)-rows)
			conv = slices.Clone(conv[end-rows : end])
			if end > rows {
				conv[0] = styMeta.Render(truncate(" … ↑ shows more of this message", m.chatWidth()))
			}
		}
	}
	return m.chatBesideLine(strings.Join(conv, "\n"), rows, people...) + "\n"
}

// overChatRefs draws the list m opens over the tab's body: one line per ticket or
// milestone the message or notification names, the chosen one marked.
func (m *Model) overChatRefs(chat string, rows int) string {
	start, end := fitWindow(m.chatRefIdx, rowCosts(len(m.chatRefs)), max(1, rows-3))
	var labels []string
	for _, r := range m.chatRefs[start:end] {
		labels = append(labels, r.Label)
	}
	return m.overChatList(chat, rows, rows/2, "open which?", labels, m.chatRefIdx-start)
}

// overChatList draws a list over the chat, the chosen line marked: around the row
// mid where it fits, else as near to it as it does.
func (m *Model) overChatList(chat string, rows, mid int, title string, labels []string, chosen int) string {
	w := min(m.commsInner()-4, 60)
	lines := []string{styLaneTitle.Render(title)}
	for i, label := range labels {
		if i == chosen {
			lines = append(lines, stySelected.Render("▌ "+truncate(label, w-2)))
		} else {
			lines = append(lines, "  "+truncate(label, w-2))
		}
	}
	box := styModal.Render(strings.Join(lines, "\n"))
	x := max(0, (m.commsInner()-lipgloss.Width(box))/2)
	y := max(0, min(mid-lipgloss.Height(box)/2, rows-lipgloss.Height(box)))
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
