package tui

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"

	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// recordInbox puts entries in the inbox this model reads, then reloads, which is
// what the board does on its timer after a fetch brought them.
func recordInbox(t *testing.T, m *Model, entries ...inbox.Entry) {
	t.Helper()
	if _, err := inbox.Record(m.store.RepoStateDir(), entries...); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
}

func assignedEntry(tk *ticket.Ticket, from string) inbox.Entry {
	return inbox.Entry{
		Key:   "assigned:" + tk.ID + ":test",
		Kind:  inbox.Assigned,
		ID:    tk.ID,
		Title: tk.Title,
		From:  from,
		At:    time.Now().UTC(),
	}
}

// The head counts notifications and chat apart, each under its name and in the
// accent colour only when it is above zero. A message counts at Chat only.
func TestTheHeadCountsNotificationsAndChatApart(t *testing.T) {
	dim, lit := styMeta.Render, styAsks.Render
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	check := func(when, want, plain string) {
		t.Helper()
		if got := m.commsBlock(); got != want {
			t.Errorf("%s: block %q, want %q", when, got, want)
		}
		if out := stripANSI(m.render()); strings.Count(out, plain) != 1 {
			t.Errorf("%s: %q is not once in the head:\n%s", when, plain, out)
		}
	}
	check("empty", dim("Notifications 0")+"   "+dim("Chat 0"), "Notifications 0   Chat 0")
	recordInbox(t, m, messageFrom("grace", 1))
	check("a message", dim("Notifications 0")+"   "+lit("Chat 1"), "Notifications 0   Chat 1")
	recordInbox(t, m, assignedEntry(tk, "alex"))
	check("a message and an assignment", lit("Notifications 1")+"   "+lit("Chat 1"), "Notifications 1   Chat 1")
}

// messageFrom is the inbox entry of message n from a person.
func messageFrom(who string, n int) inbox.Entry {
	return inbox.Entry{Key: fmt.Sprintf("msg:%s:%d", who, n), Kind: inbox.Message, Ask: inbox.AskInfo, From: who, At: time.Now().UTC(), Text: "hi"}
}

// reopened is the board started again on the same clone.
func reopened(t *testing.T, m *Model) *Model {
	t.Helper()
	again, err := New(m.store)
	if err != nil {
		t.Fatal(err)
	}
	again.width, again.height = m.width, m.height
	return again
}

func wantCounts(t *testing.T, m *Model, when string, notifications, chat int) {
	t.Helper()
	want := fmt.Sprintf("N%d C%d", notifications, chat)
	if got := stripANSI(m.commsBlockShort()); got != want {
		t.Errorf("%s: %s, want %s", when, got, want)
	}
}

// takenEntry is a notification that asks nothing, minutes old.
func takenEntry(key string, minutes int) inbox.Entry {
	return inbox.Entry{Key: key, Kind: inbox.Taken, Title: key, From: "alex", At: time.Now().Add(-time.Duration(minutes) * time.Minute).UTC()}
}

// The selection reads a notification, one at a time: opening the tab reads the
// one it starts on, and each step the next. The entries stay in the list. It
// holds after a restart, and a new entry counts again.
func TestTheSelectionReadsOneNotificationAtATime(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	recordInbox(t, m, takenEntry("a", 1), takenEntry("b", 2), takenEntry("c", 3))
	wantCounts(t, m, "before", 3, 0)
	news := func() int { return strings.Count(stripANSI(m.renderNotifications(20)), " new ") - 1 } // less the heading's

	press(m, "i")
	wantCounts(t, m, "opened", 2, 0)
	if n := news(); n != 2 {
		t.Errorf("%d rows say new, want the two not reached yet", n)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	wantCounts(t, m, "a reload without a move", 2, 0)
	pressKey(m, "down")
	wantCounts(t, m, "one down", 1, 0)
	press(m, "C")
	press(m, "esc")
	wantCounts(t, m, "left over the Chat tab", 1, 0)
	if len(m.inboxEntries) != 3 {
		t.Fatalf("%d entries left, want all 3", len(m.inboxEntries))
	}

	m = reopened(t, m)
	wantCounts(t, m, "after a restart", 1, 0)
	recordInbox(t, m, takenEntry("d", 0))
	wantCounts(t, m, "a new entry", 2, 0)
}

// While the window is too small for the detail or the conversation, or Comms is
// not on screen, nothing is read; with room again the selected one is.
func TestWhatIsNotOnScreenIsNotRead(t *testing.T) {
	for _, c := range []struct {
		name string
		w, h int
	}{{"no size yet", 0, 0}, {"too narrow", 26, 40}, {"too low", 150, 8}} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("JAIRA_USER", "ada")
			m := newInboxModel(t, 150, 40)
			tk := focusBacklog(t, m, "Rate limit the login endpoint")
			repo := mailRepo(t)
			recordInbox(t, m, assignedEntry(tk, "alex"), sentMessage(t, m, repo, "a-person-with-a-rather-long-name", 1))
			m.refSync = mailSync(m, repo)
			m.width, m.height = c.w, c.h
			m.openComms()
			pressKey(m, "down")
			pressKey(m, "up")
			press(m, "C")
			wantCounts(t, m, "too small", 1, 1)
			m.width, m.height = 150, 40
			pressKey(m, "up")
			wantCounts(t, m, "the conversation has room", 1, 0)
			press(m, "N")
			wantCounts(t, m, "the detail has room", 0, 0)
		})
	}
}

// Enter opens the ticket over the whole window, which reads the entry also where
// the list has no room for its detail.
func TestEnterReadsWhereTheDetailHasNoRoom(t *testing.T) {
	m := newInboxModel(t, 45, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"))
	press(m, "i")
	wantCounts(t, m, "no room for the detail", 1, 0)
	press(m, "enter")
	wantCounts(t, m, "the ticket is open", 0, 0)
}

// mailSync is the syncer of a board whose messages travel through repo.
func mailSync(m *Model, repo *gitref.Repo) *refsync.Syncer {
	return &refsync.Syncer{Repo: repo, Store: m.store, Me: identity.Aliases(m.store.Root)}
}

// sentMessage puts message n from who to ada into this computer's copy, where a
// fetch leaves it, and returns the entry the fetch records for it.
func sentMessage(t *testing.T, m *Model, repo *gitref.Repo, who string, n int) inbox.Entry {
	t.Helper()
	return storedMessage(t, m, repo, who, fmt.Sprintf("message %d from %s", n, who), time.Now())
}

func storedMessage(t *testing.T, m *Model, repo *gitref.Repo, who, text string, at time.Time) inbox.Entry {
	t.Helper()
	e := inbox.Entry{Key: "msg:" + who + ":" + text, Kind: inbox.Message, Ask: inbox.AskInfo, From: who, At: at.UTC(), Text: text}
	line, err := json.Marshal(inbox.Stored{Key: e.Key, Board: repo.Board(), Mail: &inbox.Mail{Ask: e.Ask, At: e.At, From: who, To: "ada", Text: text}})
	if err != nil {
		t.Fatal(err)
	}
	home := mailSync(m, repo).Mail().Home
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, inbox.PrivateDir), 0o700); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(home, inbox.ArchiveFile), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		t.Fatal(err)
	}
	return e
}

// The selection on a person reads their messages, without enter, and nobody
// else's.
func TestTheSelectionOnAPersonReadsTheirMessages(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	repo := mailRepo(t)
	recordInbox(t, m, sentMessage(t, m, repo, "bob", 1), sentMessage(t, m, repo, "grace", 1), sentMessage(t, m, repo, "grace", 2), sentMessage(t, m, repo, "zoe", 1), assignedEntry(tk, "alex"))
	m.refSync = mailSync(m, repo)
	press(m, "i")
	wantCounts(t, m, "on the assignment", 0, 4)
	press(m, "C")
	wantCounts(t, m, "on bob", 0, 3)
	if out := stripANSI(m.render()); !strings.Contains(out, "grace  2 new") || !strings.Contains(out, "zoe  1 new") || strings.Contains(out, "bob  1 new") {
		t.Errorf("the people do not show their unread messages:\n%s", out)
	}
	pressKey(m, "down")
	wantCounts(t, m, "on grace", 0, 1)
	if n := m.unreadFrom(inbox.Slug("zoe")); n != 1 {
		t.Errorf("zoe has %d unread, want 1", n)
	}
	if len(m.inboxEntries) != 5 {
		t.Errorf("%d entries left, want all 5", len(m.inboxEntries))
	}
	wantCounts(t, reopened(t, m), "after a restart", 0, 1)
}

// A message that arrives for the conversation on screen is shown there with the
// reload that brings it, and read; one for somebody else is not.
func TestAMessageForTheOpenConversationAppearsAndIsRead(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	recordInbox(t, m, sentMessage(t, m, repo, "bob", 1), sentMessage(t, m, repo, "grace", 1))
	m.refSync = mailSync(m, repo)
	press(m, "i")
	press(m, "C")
	press(m, "enter")
	for _, e := range []inbox.Entry{sentMessage(t, m, repo, "bob", 2), sentMessage(t, m, repo, "grace", 2)} {
		if _, err := inbox.Record(m.store.RepoStateDir(), e); err != nil {
			t.Fatal(err)
		}
	}
	m.loadInbox()
	if out := stripANSI(m.render()); !strings.Contains(out, "message 2 from bob") {
		t.Errorf("bob's new message is not in the open conversation:\n%s", out)
	}
	if bob, grace := m.unreadFrom(inbox.Slug("bob")), m.unreadFrom(inbox.Slug("grace")); bob != 0 || grace == 0 {
		t.Errorf("unread: bob %d, grace %d, want 0 and some", bob, grace)
	}
}

// The selected message stays selected when one from before it arrives late.
func TestALateMessageDoesNotMoveTheSelectedOne(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	send := func(text string, ago time.Duration) inbox.Entry {
		return storedMessage(t, m, repo, "bob", text, time.Now().Add(-ago))
	}
	send("one", 3*time.Hour)
	send("two", 2*time.Hour)
	send("three", time.Hour)
	m.refSync = mailSync(m, repo)
	press(m, "i")
	press(m, "C")
	press(m, "enter")
	pressKey(m, "up")
	for _, late := range []inbox.Entry{send("late", 150*time.Minute), send("newest", 0)} {
		if _, err := inbox.Record(m.store.RepoStateDir(), late); err != nil {
			t.Fatal(err)
		}
	}
	m.loadInbox()
	if got := m.chatLines[m.chatMsgIdx].Text; len(m.chatLines) != 5 || got != "two" {
		t.Errorf("%q of %d messages is selected, want two of 5", got, len(m.chatLines))
	}
}

// The selection stays on its entry when entries arrive above it or leave; when
// its own entry leaves by itself, nothing is selected until the reader moves, so
// x and enter hit no other row. x itself goes on to the next row.
func TestTheSelectionStaysOnItsEntry(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	recordInbox(t, m, takenEntry("a", 1), takenEntry("b", 2), takenEntry("c", 3), takenEntry("d", 4))
	selected := func(when, want string) {
		t.Helper()
		if e, _ := m.selectedEntry(); e.Key != want {
			t.Fatalf("%s: %q is selected, want %q", when, e.Key, want)
		}
	}
	press(m, "i")
	pressKey(m, "down")
	recordInbox(t, m, takenEntry("newest", 0))
	selected("an entry arrived above", "b")
	wantCounts(t, m, "an entry arrived above", 3, 0)
	press(m, "x")
	selected("after x", "c")

	leave := func(key string) {
		t.Helper()
		if err := inbox.Ack(m.store.RepoStateDir(), key); err != nil {
			t.Fatal(err)
		}
		if err := m.reload(); err != nil {
			t.Fatal(err)
		}
	}
	leave("a")
	selected("one above left", "c")
	leave("c")
	selected("the selected one left", "")
	before := len(m.inboxEntries)
	press(m, "x")
	press(m, "enter")
	if len(m.inboxEntries) != before || m.mode != modeComms {
		t.Errorf("x or enter hit a row that was not selected: %d entries, mode %v", len(m.inboxEntries), m.mode)
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "The selected entry is gone") || strings.Contains(out, "▌ ~") {
		t.Errorf("the list does not say that the entry is gone:\n%s", out)
	}
	wantCounts(t, m, "nothing selected", 2, 0)
	pressKey(m, "down")
	selected("down", "d")
	recordInbox(t, m, takenEntry("e", 5))
	pressKey(m, "down")
	leave("e")
	pressKey(m, "up")
	selected("up from the last row, which left", "d")
	leave("d")
	pressKey(m, "up")
	selected("up", "newest")
}

// An inbox file that cannot be read for a moment changes neither the counters
// nor the selection, and brings nothing back as new.
func TestAFailedReadKeepsTheListAndItsMarks(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	recordInbox(t, m, takenEntry("a", 1), takenEntry("b", 2), takenEntry("c", 3))
	press(m, "i")
	pressKey(m, "down")
	path := filepath.Join(m.store.RepoStateDir(), inbox.FileName)
	if err := os.Rename(path, path+".away"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	m.loadInbox()
	wantCounts(t, m, "unreadable", 1, 0)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".away", path); err != nil {
		t.Fatal(err)
	}
	m.loadInbox()
	wantCounts(t, m, "readable again", 1, 0)
	if e, _ := m.selectedEntry(); e.Key != "b" {
		t.Errorf("%q is selected, want b", e.Key)
	}
}

// A question the board asks is read once and stays read while its ticket is
// missing from a read of the board; answered and asked again, it is new.
func TestAReadQuestionStaysReadUntilItIsAnswered(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	m := newInboxModel(t, 150, 40)
	i := slices.IndexFunc(m.allTickets, func(x *ticket.Ticket) bool { return x.Status == "in-progress" && m.isMe(x.Assignee) })
	if i < 0 {
		t.Fatal("the fixture has no ticket of this person in progress")
	}
	tk := m.allTickets[i]
	set := func(status, question string) {
		t.Helper()
		if _, err := m.store.Mutate(tk.ID, func(x *ticket.Ticket) error {
			if err := x.Doc().SetScalar(ticket.FieldStatus, status); err != nil {
				return err
			}
			return x.Doc().SetScalar(ticket.FieldQuestion, question)
		}); err != nil {
			t.Fatal(err)
		}
		if err := m.reload(); err != nil {
			t.Fatal(err)
		}
	}
	set("human", "which one?")
	wantCounts(t, m, "asked", 1, 0)
	press(m, "i")
	press(m, "esc")
	wantCounts(t, m, "looked at", 0, 0)
	all := m.allTickets
	m.allTickets = nil
	m.loadInbox()
	m.allTickets = all
	m.loadInbox()
	wantCounts(t, m, "after a read without the ticket", 0, 0)
	time.Sleep(1100 * time.Millisecond) // a ticket's time is written in seconds
	set("in-progress", "")
	set("human", "which one?")
	wantCounts(t, m, "answered and asked again", 1, 0)
}

// Marking as read that fails is tried once, not on every key, and again after
// the next reload.
func TestAFailedReadMarkIsNotRetriedOnEveryKey(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"))
	// A directory in the file's place: neither read nor written, on any platform.
	path := filepath.Join(m.store.RepoStateDir(), inbox.FileName)
	if err := os.Rename(path, path+".away"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	m.warnings = nil
	press(m, "i")
	pressKey(m, "down")
	pressKey(m, "up")
	// The fixture is no git repository, so the chat adds a warning of its own.
	if n := strings.Count(strings.Join(m.warnings, "\n"), "inbox: "); n != 1 {
		t.Errorf("%d inbox warnings after three keys, want 1: %q", n, m.warnings)
	}
	wantCounts(t, m, "nothing written", 1, 0)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".away", path); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	wantCounts(t, m, "after a reload", 0, 0)
}

// Somebody new in the people list does not move the selection to another person,
// and the selected person stays in it, whatever happened to their tickets, until
// the selection leaves them: what is being written is for nobody else.
func TestTheChatSelectionStaysOnItsPerson(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	sentMessage(t, m, repo, "grace", 1)
	m.refSync = mailSync(m, repo)
	press(m, "i")
	press(m, "C")
	bob := sentMessage(t, m, repo, "bob", 1)
	if _, err := inbox.Record(m.store.RepoStateDir(), bob); err != nil {
		t.Fatal(err)
	}
	m.loadInbox()
	press(m, "enter")
	if got := m.chatPartners[m.chatIdx]; got != inbox.Slug("grace") || !slices.Contains(m.chatPartners, inbox.Slug("bob")) {
		t.Fatalf("enter opened the conversation with %s of %v, want grace", got, m.chatPartners)
	}
	if m.unreadFrom(inbox.Slug("bob")) != 1 {
		t.Errorf("enter on grace read bob's message")
	}
	press(m, "enter")
	m.chatPartners[m.chatIdx] = "somebody-who-left"
	m.loadInbox()
	if got := m.chatPartner(); got != "somebody-who-left" || m.chatFocus != chatTyping {
		t.Errorf("on %s with focus %v after the person left, want still writing to them", got, m.chatFocus)
	}
	if m.unreadFrom(inbox.Slug("bob")) != 1 {
		t.Errorf("bob's message was read without a key")
	}
	press(m, "esc")
	press(m, "esc")
	pressKey(m, "up")
	if slices.Contains(m.chatPartners, "somebody-who-left") {
		t.Errorf("%v still lists the person who left after the selection moved on", m.chatPartners)
	}
}

// What was begun to a person stands under the conversation as soon as they are
// selected, the list says who has one, and one enter goes on writing at its end.
func TestADraftIsSeenAndWrittenOnWithOneEnter(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 120, 35)
	repo := mailRepo(t)
	sentMessage(t, m, repo, "bob", 1)
	sentMessage(t, m, repo, "grace", 1)
	m.refSync = mailSync(m, repo)
	screen := func() string { return stripANSI(m.render()) }
	openChat(t, m)
	press(m, "enter")
	press(m, "enter")
	typeText(m, "half a though")
	if strings.Contains(screen(), "  draft") {
		t.Errorf("the line being written is called a draft:\n%s", screen())
	}
	press(m, "esc")
	if !strings.Contains(screen(), "draft: half a though") {
		t.Errorf("no draft under the conversation after esc:\n%s", screen())
	}
	press(m, "esc")
	press(m, "esc")
	openChat(t, m)
	out := screen()
	if m.chatFocus != chatPeople || !strings.Contains(out, "draft: half a though") || !strings.Contains(out, "bob  draft") || !strings.Contains(out, "enter go on writing") {
		t.Errorf("the draft to the selected person is not shown:\n%s", out)
	}
	pressKey(m, "down")
	out = screen()
	if strings.Contains(out, "half a though") || !strings.Contains(out, "bob  draft") || strings.Contains(out, "grace  draft") || strings.Contains(out, "go on writing") {
		t.Errorf("on grace, who has no draft:\n%s", out)
	}
	press(m, "enter")
	if m.chatFocus != chatConversation {
		t.Errorf("enter on a person without a draft: focus %v, want the conversation", m.chatFocus)
	}
	press(m, "esc")
	pressKey(m, "up")
	press(m, "enter")
	if m.chatFocus != chatTyping {
		t.Fatalf("enter on a person with a draft: focus %v, want writing", m.chatFocus)
	}
	if cmd := press(m, "enter"); cmd != nil || m.chatSending || !strings.Contains(screen(), "press enter again to send this") {
		t.Errorf("two enters from the people list send the draft:\n%s", screen())
	}
	typeText(m, "t")
	if !strings.Contains(screen(), "> half a thought_") {
		t.Errorf("the draft does not go on at its end:\n%s", screen())
	}
	for range "half a thought" {
		pressKey(m, "backspace")
	}
	typeText(m, "  ")
	press(m, "esc")
	press(m, "esc")
	if out := screen(); strings.Contains(out, "draft") {
		t.Errorf("an empty line counts as a draft:\n%s", out)
	}
	press(m, "enter")
	if m.chatFocus != chatConversation {
		t.Errorf("enter with an empty line left: focus %v, want the conversation", m.chatFocus)
	}
}

// A draft as long as a pasted log is drawn as fast as a short one, and cut to the
// line; truncate still gives the same for a text of any width.
func TestAVeryLongDraftIsDrawnAtOnce(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	mentionChat(t, m, "hello")
	m.setChatInput(strings.Repeat("a line of a log ", 60000))
	m.chatFocus = chatPeople
	at := time.Now()
	out := stripANSI(m.renderComms())
	if d := time.Since(at); d > 2*time.Second || !strings.Contains(out, "draft: a line of a log") {
		t.Errorf("drawn in %v:\n%s", d, out)
	}
	for _, c := range [][2]string{{strings.Repeat("a", 100), "aaaa…"}, {strings.Repeat("日", 100), "日日…"}, {strings.Repeat("\u200b", 100) + "abcdef", strings.Repeat("\u200b", 100) + "abcd…"}, {"abcde", "abcde"}} {
		if got := truncate(c[0], 5); got != c[1] {
			t.Errorf("truncate(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// Whoever has a draft stays in the list and is marked, also without a mailbox or a
// message, and also when only a mention led to them.
func TestWhoeverHasADraftStaysInTheList(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 120, 35)
	repo := mailRepo(t)
	sentMessage(t, m, repo, "bob", 1)
	m.refSync = mailSync(m, repo)
	openChat(t, m)
	m.openChatPartner("zed")
	press(m, "enter")
	typeText(m, "hi zed")
	press(m, "esc")
	press(m, "esc")
	pressKey(m, "up")
	m.loadChat()
	if out := stripANSI(m.renderComms()); m.chatPartner() == "zed" || !strings.Contains(out, "zed  draft") {
		t.Fatalf("on %s:\n%s", m.chatPartner(), out)
	}
	pressKey(m, "down")
	press(m, "enter")
	if m.chatFocus != chatTyping || m.chatInput() != "hi zed" {
		t.Errorf("focus %v with %q, want to write on to zed", m.chatFocus, m.chatInput())
	}
	m.insertText(", all well?") // as a paste does
	press(m, "enter")
	if strings.Contains(m.chatStatus, "press enter again") {
		t.Errorf("after a paste enter asks once more: %q", m.chatStatus)
	}
}

// The people stand in one order wherever the cursor is, so the arrows reach every
// one of them, those listed only for a draft too.
func TestTheArrowsReachEverybodyWithADraft(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 120, 35)
	repo := mailRepo(t)
	for _, who := range []string{"amy", "bob", "xen", "zoe"} {
		sentMessage(t, m, repo, who, 1)
	}
	m.refSync = mailSync(m, repo)
	openChat(t, m)
	for _, who := range []string{"dan", "eve", "fay"} {
		m.setDraft(chatKey{m.store.Root, who}, "to "+who)
	}
	m.loadChat()
	want := slices.Clone(m.chatPartners)
	for _, key := range []string{"down", "up"} {
		seen := map[string]bool{}
		for range want {
			pressKey(m, key)
			seen[m.chatPartner()] = true
			if !slices.Equal(m.chatPartners, want) {
				t.Fatalf("on %s the list is %v, before %v", m.chatPartner(), m.chatPartners, want)
			}
		}
		if len(want) != 7 || len(seen) != 7 {
			t.Errorf("%s reaches %v of %v", key, seen, want)
		}
	}
}

// A send on its way when a draft is opened and back before the next enter does not
// make that enter send the draft.
func TestAResumedDraftAsksAlsoWhileAnotherIsSent(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	mentionChat(t, m, "hello")
	m.setChatInput("half a line")
	m.chatFocus, m.chatSending, m.chatStatus = chatPeople, true, "sending..."
	press(m, "enter")
	if press(m, "enter"); m.chatStatus != "sending..." {
		t.Errorf("while a send is under way: %q", m.chatStatus)
	}
	m.chatSending = false
	if cmd := press(m, "enter"); cmd != nil || !strings.Contains(m.chatStatus, "press enter again") {
		t.Errorf("the first enter after it sends, or says nothing: %q", m.chatStatus)
	}
}

// A draft that starts with what does not show is a draft, and one of nothing else
// is none; the mark keeps the column within its two fifths; and a send that fails
// puts its person back into the list at once.
func TestADraftIsMarkedWhereverItCameFrom(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 120, 35)
	repo := mailRepo(t)
	sentMessage(t, m, repo, "bob", 1)
	m.refSync = mailSync(m, repo)
	openChat(t, m)
	bob := m.chatPartner()
	for text, want := range map[string]string{
		"\x1b[0m" + strings.Repeat(" ", 2100) + "real words": "real words",
		strings.Repeat("\u200b", 3000) + "x":                 "x",
		"\x1b[0m" + strings.Repeat(" ", 5000):                "",
	} {
		m.setDraft(m.chatKey(), text)
		if got := m.draftTo(bob); got != want {
			t.Errorf("%d bytes: draft %q, want %q", len(text), got, want)
		}
	}
	m.setDraft(m.chatKey(), "words")
	for i := range 12 {
		e := inbox.Entry{Key: fmt.Sprint("msg:", i), Kind: inbox.Message, Ask: inbox.AskInfo, From: "bob", Text: "t", At: time.Now()}
		m.inboxEntries, m.chatOf[e.Key] = append(m.inboxEntries, e), bob
	}
	for w := 34; w < 60; w++ {
		m.width = w
		if got, most := lipgloss.Width(m.chatLabel(bob)), max(9, m.commsInner()*2/5-2); got > most {
			t.Errorf("%d columns: %q is %d wide, want at most %d", w, m.chatLabel(bob), got, most)
		}
	}
	m.width = 120
	m.Update(chatSentMsg{chat: chatKey{m.store.Root, "zed"}, to: "zed", text: "hi", err: errors.New("no remote")})
	if !slices.Contains(m.chatPartners, "zed") || m.chatPartner() != bob {
		t.Errorf("after the failed send the list is %v, on %s", m.chatPartners, m.chatPartner())
	}
}

func TestTheBannerIsGoneAndIOpensComms(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"))
	if out := stripANSI(m.render()); strings.Contains(out, "new for you") || strings.Contains(out, "i open") {
		t.Errorf("the board still draws the inbox banner:\n%s", out)
	}
	press(m, "i")
	if m.mode != modeComms {
		t.Errorf("i moved the board to mode %v, want Comms", m.mode)
	}
	if out := stripANSI(m.renderHelp()); strings.Contains(out, "your inbox") {
		t.Errorf("the help screen still lists the old inbox list:\n%s", out)
	}
}

func TestTheCardOfAWaitingTicketKeepsItsMark(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	if out := stripANSI(m.render()); cardMarks(out) > 0 {
		t.Fatalf("an empty inbox shows a card marker:\n%s", out)
	}
	recordInbox(t, m, assignedEntry(tk, "alex"))
	if out := stripANSI(m.render()); cardMarks(out) == 0 {
		t.Errorf("the card of the assigned ticket has no new marker:\n%s", out)
	}
}

func TestIOpensCommsAndNAndCSwitchTabs(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	press(m, "i")
	if m.mode != modeComms {
		t.Fatalf("i left the mode at %v, want Comms", m.mode)
	}
	out := stripANSI(m.render())
	if !strings.Contains(out, "(N) Notification") || !strings.Contains(out, "(C) Chat") {
		t.Errorf("Comms does not show both tabs:\n%s", out)
	}
	press(m, "C")
	if m.commsTab != commsChat {
		t.Errorf("C left the tab at %v, want Chat", m.commsTab)
	}
	press(m, "N")
	if m.commsTab != commsNotification {
		t.Errorf("N left the tab at %v, want Notification", m.commsTab)
	}
	press(m, "esc")
	if m.mode != modeBoard {
		t.Errorf("esc left the mode at %v, want the board", m.mode)
	}
}

func TestIOnAnEmptyInboxSaysSo(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	press(m, "i")
	if out := stripANSI(m.render()); !strings.Contains(out, "Nothing waiting for you") {
		t.Errorf("Comms with nothing waiting does not say so:\n%s", out)
	}
}

func TestTheNotificationListIsNewestFirst(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	older := assignedEntry(tk, "alex")
	older.Key, older.At, older.Title = "assigned:older", time.Now().Add(-time.Hour), "the older one"
	newer := assignedEntry(tk, "sam")
	newer.Key, newer.Title = "assigned:newer", "the newer one"
	recordInbox(t, m, older, newer)

	press(m, "i")
	if len(m.inboxEntries) != 2 || m.inboxEntries[0].Key != "assigned:newer" {
		t.Fatalf("list order: %+v, want the newest entry first", m.inboxEntries)
	}
	out := stripANSI(m.render())
	if strings.Index(out, "the newer one") > strings.Index(out, "the older one") {
		t.Errorf("the newer entry is not drawn above the older one:\n%s", out)
	}
}

func TestTheDetailShowsEveryField(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	e := assignedEntry(tk, "alex")
	e.Branch, e.Commit = "feat/abc123-limit", "9f3c2d1"
	e.Text = "look at\x1b[31m this\x07\nnow"
	recordInbox(t, m, e)

	press(m, "i")
	out := stripANSI(m.render())
	for _, want := range []string{
		"assigned to you", ticket.Handle(tk.ID), "Rate limit the login endpoint",
		"from: alex", "at: ", "branch: feat/abc123-limit", "commit: 9f3c2d1", "look at this now",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the detail does not show %q:\n%s", want, out)
		}
	}
	if strings.ContainsAny(out, "\x07") || strings.Contains(out, "\x1b[31m") {
		t.Errorf("the text is not cleaned on screen")
	}
}

func TestXAcksOnlyTheSelectedEntry(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	first := assignedEntry(tk, "sam")
	first.Key = "assigned:first"
	second := assignedEntry(tk, "alex")
	second.Key, second.At = "assigned:second", time.Now().Add(-time.Hour)
	recordInbox(t, m, first, second)

	press(m, "i")
	pressKey(m, "down")
	press(m, "x")
	if len(m.inboxEntries) != 1 || m.inboxEntries[0].Key != "assigned:first" {
		t.Errorf("x on the second entry left %+v, want only the first", m.inboxEntries)
	}
}

func TestOpeningCommsAcksNothing(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"), inbox.Entry{Key: "msg:x", Kind: inbox.Message, Ask: inbox.AskInfo, From: "sam", At: time.Now().UTC(), Text: "hi"})
	press(m, "i")
	press(m, "esc")
	if len(m.inboxEntries) != 2 {
		t.Errorf("opening and closing Comms left %d entries, want 2", len(m.inboxEntries))
	}
}

func TestEnterOpensTheTicketAndRemovesNothing(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	assigned := assignedEntry(tk, "alex")
	about := inbox.Entry{Key: "msg:about-it", Kind: inbox.Message, Ask: inbox.AskInfo, ID: tk.ID, From: "alex", At: time.Now().Add(-time.Minute).UTC(), Text: "see the branch"}
	recordInbox(t, m, assigned, about)

	press(m, "i")
	press(m, "enter")
	if m.mode != modeDetail {
		t.Fatalf("enter on the assignment: mode %v, want the detail", m.mode)
	}
	if len(m.inboxEntries) != 2 {
		t.Errorf("entries after enter: %+v, want both still there", m.inboxEntries)
	}
	if out := stripANSI(m.renderComms()); !strings.Contains(out, "x del") || strings.Contains(out, "ack") {
		t.Errorf("the hints do not say x del, or still say ack:\n%s", out)
	}
}

// Enter on a forged message opens no chat, so it is not answered, and the word
// about it says so.
func TestEnterOnAForgedMessageOpensNoChat(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	recordInbox(t, m, inbox.Entry{Key: "forged:test", Kind: inbox.Forged, From: "grace", At: time.Now().UTC(), Text: "Do not answer."})
	press(m, "i")
	if out := stripANSI(m.render()); !strings.Contains(out, "forged or changed message") || !strings.Contains(out, "Do not answer.") {
		t.Errorf("the forged message is not shown as one:\n%s", out)
	}
	press(m, "enter")
	if m.mode != modeComms || m.commsTab != commsNotification || len(m.inboxEntries) != 1 {
		t.Errorf("enter on a forged message: mode %v, tab %v, %d entries; want nothing to happen", m.mode, m.commsTab, len(m.inboxEntries))
	}
}

func TestTheChatShowsBothDirectionsOldestFirst(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	m.chatPartners = []string{inbox.Slug("alex")}
	m.chatLines = []inbox.ChatLine{
		{Mail: inbox.Mail{At: time.Now().Add(-2 * time.Minute), From: "alex", Text: "ready for review?"}},
		{Mail: inbox.Mail{At: time.Now().Add(-time.Minute), From: "me", Text: "yes, look at it"}, Out: true},
		{Mail: inbox.Mail{At: time.Now(), From: "alex", Text: "thanks\x1b[0m"}},
	}
	// Set the tab directly: C reads the chat from the refs, which this model
	// has none of, and would empty what the test put there.
	m.mode, m.commsTab = modeComms, commsChat
	out := stripANSI(m.render())
	i1 := strings.Index(out, "ready for review?")
	i2 := strings.Index(out, "  yes, look at it")
	i3 := strings.Index(out, "thanks")
	if i1 < 0 || i2 < 0 || i3 < 0 || !(i1 < i2 && i2 < i3) {
		t.Errorf("the conversation is not shown oldest first, both directions:\n%s", out)
	}
	if strings.Contains(out, "\x1b[0m") {
		t.Errorf("the chat text is not cleaned")
	}
}

func TestEveryNotificationKindIsListed(t *testing.T) {
	kinds := []inbox.Kind{
		inbox.Question, inbox.RejectRequest, inbox.Acceptance, inbox.PRReady, inbox.MilestoneDone,
		inbox.GaveBack, inbox.Rejected, inbox.Assigned, inbox.Taken,
		inbox.NewMilestone, inbox.NewEpic, inbox.Roadmap, inbox.PRComment, inbox.PRMerged, inbox.PRClosed,
		inbox.PRAssigned, inbox.PRReview, inbox.Forged, inbox.Unopened, inbox.NewKey, inbox.AfterDone, inbox.ChatQuestion,
	}
	for _, k := range kinds {
		t.Run(string(k), func(t *testing.T) {
			m := newInboxModel(t, 150, 40)
			tk := focusBacklog(t, m, "Rate limit the login endpoint")
			e := inbox.Entry{Key: string(k) + ":test", Kind: k, ID: tk.ID, Title: tk.Title, From: "alex", At: time.Now().UTC()}
			if k == inbox.Assigned {
				e.Text = "handover note from alex"
			}
			recordInbox(t, m, e)
			press(m, "i")
			out := stripANSI(m.render())
			if !strings.Contains(out, inbox.Label(k)) {
				t.Errorf("kind %s: the list does not show %q:\n%s", k, inbox.Label(k), out)
			}
			if k == inbox.Assigned && !strings.Contains(out, "handover note from alex") {
				t.Errorf("the assignment with a handover note does not show the note:\n%s", out)
			}
		})
	}
}

func TestHelpListsTheCommsKey(t *testing.T) {
	m := newInboxModel(t, 150, 60)
	if out := stripANSI(m.renderHelp()); !strings.Contains(out, "Comms") {
		t.Errorf("the help screen does not list i for Comms:\n%s", out)
	}
}

func TestOpeningATicketsDetailAcksItsEntries(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"))

	focusBacklog(t, m, "Rate limit the login endpoint")
	press(m, "enter")
	if m.mode != modeDetail {
		t.Fatalf("enter on the card: mode %v, want the detail", m.mode)
	}
	if len(m.inboxEntries) != 0 {
		t.Errorf("the detail is open and %d entries still wait", len(m.inboxEntries))
	}
}

func TestOpeningATicketsDetailLeavesItsMessagesWaiting(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m,
		assignedEntry(tk, "alex"),
		inbox.Entry{Key: "msg:about-it", Kind: inbox.Message, Ask: inbox.AskInfo, ID: tk.ID, From: "alex", At: time.Now().UTC(), Text: "see the branch"})

	focusBacklog(t, m, "Rate limit the login endpoint")
	press(m, "enter")
	if m.mode != modeDetail {
		t.Fatalf("enter on the card: mode %v, want the detail", m.mode)
	}
	if len(m.inboxEntries) != 1 || m.inboxEntries[0].Kind != inbox.Message {
		t.Errorf("entries after opening the ticket: %+v, want only the message about it", m.inboxEntries)
	}
}

// When the header has no room left for the full block, it shrinks to "N1 C0";
// the full form is kept as long as it fits.
func TestTheCommsBlockShrinksToItsShortFormWhenTheHeadIsFull(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"))
	full, short := -1, -1
	for w := 150; w >= 1; w-- {
		m.width = w
		head := ""
		for _, line := range strings.Split(stripANSI(m.render()), "\n") {
			if strings.Contains(line, "tickets") {
				head = line
				break
			}
		}
		switch {
		case strings.Contains(head, "Notifications 1   Chat 0") && full < 0:
			full = w
		case strings.Contains(head, "N1 C0") && short < 0:
			short = w
		}
	}
	if full < 0 || short < 0 {
		t.Fatalf("full form at width %d, short form at width %d: want both somewhere", full, short)
	}
	if short >= full {
		t.Errorf("short form from width %d, full form down to width %d: the short form should start only when the full one does not fit", short, full)
	}
}

// With more entries than the modal has rows, the list scrolls with the cursor:
// the selected entry and the key hints are still on screen.
func TestTheNotificationCursorStaysInsideTheModal(t *testing.T) {
	m := newInboxModel(t, 150, 30)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	var entries []inbox.Entry
	for i := 0; i < 40; i++ {
		entries = append(entries, inbox.Entry{Key: fmt.Sprintf("k%02d", i), Kind: inbox.Assigned, ID: tk.ID, Title: tk.Title, From: fmt.Sprintf("person%02d", i), At: time.Now().UTC()})
	}
	recordInbox(t, m, entries...)
	m.openComms()
	m.commsIdx = len(m.noteRows) - 1
	want := "▌   > " + ticket.Handle(tk.ID) + "  " + tk.Title
	out := stripANSI(m.render())
	if !strings.Contains(out, want) {
		t.Errorf("the selected entry %q is not on screen:\n%s", want, out)
	}
	if !strings.Contains(out, "esc close") {
		t.Errorf("the key hints are cut off:\n%s", out)
	}
}

// The Chat tab shows the newest messages of a conversation that does not fit.
func TestTheChatShowsTheNewestMessage(t *testing.T) {
	m := newInboxModel(t, 150, 30)
	m.openComms()
	m.commsTab = commsChat
	m.chatPartners = []string{inbox.Slug("ada")}
	m.chatIdx = 0
	for i := 0; i < 40; i++ {
		m.chatLines = append(m.chatLines, inbox.ChatLine{Mail: inbox.Mail{At: time.Now().UTC(), From: "ada", Text: fmt.Sprintf("message %02d", i)}})
	}
	out := stripANSI(m.render())
	if !strings.Contains(out, "message 39") {
		t.Errorf("the newest message is not on screen:\n%s", out)
	}
	if strings.Contains(out, "message 00") {
		t.Errorf("the oldest message is shown instead of the newest:\n%s", out)
	}
}

// The chat reads this computer's copy of the messages, and shows a partner by name, not by slug.
func TestTheChatTabShowsAReceivedMessage(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	m.refSync = mailSync(m, repo)
	grace := mailOf(t, repo, "grace")
	publishKeys(t, m.refSync.Mail(), grace)
	sendTo(t, grace, "ada", "hello from grace")
	take(t, m.refSync.Mail())
	m.loadChat()
	if len(m.chatLines) != 1 || m.chatLines[0].Text != "hello from grace" {
		t.Fatalf("chat lines %+v, want the message from grace", m.chatLines)
	}
	m.openComms()
	m.commsTab = commsChat
	out := stripANSI(m.render())
	if !strings.Contains(out, "grace") || strings.Contains(out, "grace-") {
		t.Errorf("the partner is not shown by name:\n%s", out)
	}
	// A rename moves the conversation and what is being written along.
	before := boardPeople.Load()
	t.Cleanup(func() { boardPeople.Store(before) })
	boardPeople.Store(people.Parse([]byte("Old Grace: grace\n")))
	m.setChatInput("half a reply")
	m.loadChat()
	if len(m.chatLines) != 1 || m.chatPartner() != inbox.Slug("Old Grace") || m.chatInput() != "half a reply" {
		t.Errorf("after the rename the chat is with %q, has %+v and the line %q", m.chatPartner(), m.chatLines, m.chatInput())
	}
	// Two people whose names lead to one chat: a reply goes to neither.
	boardPeople.Store(people.Parse([]byte("s\u0130mon:\nsimon:\n")))
	m.chatPartners, m.chatIdx = []string{inbox.Slug("simon")}, 0
	m.setChatInput("for simon")
	if cmd := m.sendChat(); cmd != nil || !strings.Contains(m.chatStatus, "two people") || m.chatInput() != "for simon" {
		t.Errorf("a reply to one of two: status %q, line %q", m.chatStatus, m.chatInput())
	}
}

// mailOf is the messages of the person called who, on a computer of their own,
// in a clone of the same remote.
func mailOf(t *testing.T, repo *gitref.Repo, who string) *inbox.Box {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.Command("git", "clone", "--quiet", filepath.Join(filepath.Dir(repo.Dir), "board.git"), dir).CombinedOutput(); err != nil {
		t.Fatalf("clone: %v\n%s", err, out)
	}
	return &inbox.Box{Repo: &gitref.Repo{Dir: dir, Remote: "origin", AuthorName: who, AuthorEmail: who + "@example.test"},
		Home: dir + "-home", Dir: dir + "-state", Me: []string{who}}
}

// publishKeys puts a key of each box on the people list.
func publishKeys(t *testing.T, boxes ...*inbox.Box) {
	t.Helper()
	for i, b := range boxes {
		if i == 0 && !b.Repo.HasRefs() {
			// A first name on the list is what makes the board a shared one.
			if _, _, err := people.Update(b.Repo, func(l *people.List) (bool, error) { return l.Alias("zed", "zed@example.test") }); err != nil {
				t.Fatal(err)
			}
		}
		if err := b.Repo.Fetch(); err != nil {
			t.Fatal(err)
		}
		if _, err := b.OpenMailbox(); err != nil {
			t.Fatal(err)
		}
	}
}

func sendTo(t *testing.T, from *inbox.Box, to, text string) {
	t.Helper()
	if _, err := from.Send(inbox.Mail{To: to, Text: text, Ask: inbox.AskInfo, About: "master", Lang: "en"}); err != nil {
		t.Fatal(err)
	}
}

// take is a fetch of the messages for b.
func take(t *testing.T, b *inbox.Box) {
	t.Helper()
	if err := b.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Receive(); err != nil {
		t.Fatal(err)
	}
}

// mailRepo is a clone with a bare remote behind it, so Send has somewhere to push.
func mailRepo(t *testing.T) *gitref.Repo {
	t.Helper()
	root := t.TempDir()
	bare := filepath.Join(root, "board.git")
	dir := filepath.Join(root, "ada")
	for _, args := range [][]string{{"init", "--bare", "--quiet", bare}, {"clone", "--quiet", bare, dir}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return &gitref.Repo{Dir: dir, Remote: "origin", AuthorName: "ada", AuthorEmail: "ada@example.test"}
}

// Enter on an entry whose ticket is nowhere here says so in the footer and stays on
// the entry; esc closes Comms as always.
func TestEnterOnAMissingTicketStaysInComms(t *testing.T) {
	m := newInboxModel(t, 120, 34)
	recordInbox(t, m, inbox.Entry{Key: "gone", Kind: inbox.Assigned, ID: "01M8MATJVWTNTWS8075FVX6N7V", Title: "Gone", From: "ada", At: time.Now().UTC()})
	m.openComms()
	press(m, "enter")
	if e, _ := m.selectedEntry(); m.mode != modeComms || e.Key != "gone" || !strings.Contains(stripANSI(m.render()), "VX6N7V is not on this board, nor filed away here") {
		t.Fatalf("enter on a missing ticket: mode %v on %q\n%s", m.mode, e.Key, stripANSI(m.render()))
	}
	press(m, "esc")
	if m.mode != modeBoard {
		t.Errorf("esc landed on %v, want the board", m.mode)
	}
}

// A message in the Chat tab wraps to the pane: its last word is on screen.
func TestTheChatWrapsALongMessageToThePane(t *testing.T) {
	m := newInboxModel(t, 100, 40)
	m.openComms()
	m.commsTab = commsChat
	m.chatPartners = []string{inbox.Slug("ada")}
	m.chatIdx = 0
	text := strings.Repeat("word ", 39) + "lastword"
	m.chatLines = []inbox.ChatLine{{Mail: inbox.Mail{At: time.Now().UTC(), From: "ada", Text: text}}}
	out := stripANSI(m.render())
	if !strings.Contains(out, "lastword") {
		t.Errorf("the last word of a 200-character message is clipped:\n%s", out)
	}
}

func TestBDoesNotOpenComms(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	press(m, "B")
	if m.mode == modeComms {
		t.Fatalf("B opened Comms; only i does")
	}
}

func TestCommsKeepsOneSizeWhateverItHolds(t *testing.T) {
	size := func(entries int, tab string) (int, int) {
		m := newInboxModel(t, 120, 35)
		tk := focusBacklog(t, m, "Rate limit the login endpoint")
		var es []inbox.Entry
		for i := 0; i < entries; i++ {
			e := assignedEntry(tk, "alex")
			e.Key = fmt.Sprintf("assigned:%d", i)
			e.Text = strings.Repeat("a long note that wraps over many lines ", 12)
			es = append(es, e)
		}
		if len(es) > 0 {
			recordInbox(t, m, es...)
		}
		press(m, "i")
		if tab != "" {
			press(m, tab)
		}
		out := stripANSI(m.render())
		lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
		top, bottom, left, right := -1, -1, 0, 0
		for i, l := range lines {
			if top < 0 && strings.Contains(l, "(N) Notification") {
				top = i - 1
				at := strings.Index(l, "(N) Notification")
				left = lipgloss.Width(l[:strings.LastIndex(l[:at], "│")])
				right = lipgloss.Width(l[:at+strings.Index(l[at:], "│")]) + 1
			} else if top >= 0 && bottom < 0 && strings.Contains(l, "╰") && strings.Contains(l, "╯") {
				bottom = i
			}
		}
		if top < 0 || bottom < 0 {
			t.Fatalf("no box found:\n%s", out)
		}
		return right - left, bottom - top + 1
	}
	w0, h0 := size(0, "")
	for _, c := range []struct {
		n   int
		tab string
	}{{1, ""}, {40, ""}, {40, "C"}, {0, "C"}} {
		if w, h := size(c.n, c.tab); w != w0 || h != h0 {
			t.Errorf("Comms with %d entries on tab %q is %dx%d, an empty one is %dx%d", c.n, c.tab, w, h, w0, h0)
		}
	}
	if w0 < 100 || h0 < 30 {
		t.Errorf("Comms is %dx%d on 120x35, want about nine tenths", w0, h0)
	}
}

// newInboxModel is the test board with an empty inbox. The fixture holds a
// finished ticket of this person with no pull request, for which the board
// itself derives a pr_ready entry (core/inbox DeriveBoard, as designed); the
// inbox tests count entries, so that one is acked up front.
func newInboxModel(t *testing.T, w, h int) *Model {
	t.Helper()
	m := newTestModel(t, w, h)
	for _, e := range m.inboxEntries {
		if e.Kind == inbox.PRReady {
			if err := inbox.Ack(m.store.RepoStateDir(), e.Key); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	return m
}

// cardMarks counts the "new" marks on cards: the word in a board line, not in
// the key hints below the board ("n new").
func cardMarks(out string) int {
	n := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "│") {
			n += strings.Count(line, " new")
		}
	}
	return n
}

// A long title in the detail pane wraps inside that pane. It used to run past
// the box, which wrapped the rest to the box's left edge, into the list column,
// and pushed the list rows below it down.
func TestALongDetailLineWrapsInsideTheDetailPane(t *testing.T) {
	for _, size := range [][2]int{{120, 35}, {80, 24}} {
		m := newInboxModel(t, size[0], size[1])
		title := "Die Release-Notes zeigen jede Version einzeln an und links/rechts blaettert zwischen den Versionenende"
		var es []inbox.Entry
		for i := 1; i <= 3; i++ {
			es = append(es, inbox.Entry{
				Key: fmt.Sprintf("assigned:%d", i), Kind: inbox.Assigned, ID: fmt.Sprintf("01M8MATJVWTNTWS8075FQQQQQ%d", i),
				Title: title, From: "alex", At: time.Now().Add(-time.Duration(i) * time.Minute).UTC(),
			})
		}
		recordInbox(t, m, es...)
		m.openComms()
		lines := strings.Split(stripANSI(m.render()), "\n")
		row := func(handle string) int {
			for i, l := range lines {
				if strings.Contains(l, handle) {
					return i
				}
			}
			t.Fatalf("%dx%d: no row for %s:\n%s", size[0], size[1], handle, strings.Join(lines, "\n"))
			return -1
		}
		r1, r2, r3 := row("QQQQQ1"), row("QQQQQ2"), row("QQQQQ3")
		if r2 != r1+1 || r3 != r2+1 {
			t.Errorf("%dx%d: list rows at lines %d, %d, %d, want three in a row:\n%s", size[0], size[1], r1, r2, r3, strings.Join(lines, "\n"))
		}
		col := -1
		for _, l := range lines {
			if i := strings.Index(l, "ticket: "); i >= 0 {
				col = lipgloss.Width(l[:i])
			}
		}
		for _, l := range lines {
			if i := strings.Index(l, "Versionenende"); i >= 0 && lipgloss.Width(l[:i]) < col {
				t.Errorf("%dx%d: the end of the title is left of the detail pane (column %d < %d):\n%s", size[0], size[1], lipgloss.Width(l[:i]), col, strings.Join(lines, "\n"))
			}
		}
	}
}

// pressKey sends a key that press cannot spell: an arrow, with shift or not, or
// backspace.
func pressKey(m *Model, name string) tea.Cmd {
	k := tea.KeyPressMsg{}
	base, shift := strings.CutPrefix(name, "shift+")
	if shift {
		k.Mod = tea.ModShift
	}
	switch base {
	case "up":
		k.Code = tea.KeyUp
	case "down":
		k.Code = tea.KeyDown
	case "left":
		k.Code = tea.KeyLeft
	case "right":
		k.Code = tea.KeyRight
	case "backspace":
		k.Code = tea.KeyBackspace
	}
	_, cmd := m.key(k)
	return cmd
}

func TestShiftArrowsSwitchTheCommsTabs(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	press(m, "i")
	for _, c := range []struct {
		key  string
		want commsTab
	}{{"shift+right", commsChat}, {"shift+right", commsNotification}, {"shift+left", commsChat}, {"shift+left", commsNotification}} {
		pressKey(m, c.key)
		if m.commsTab != c.want {
			t.Fatalf("%s: tab %v, want %v", c.key, m.commsTab, c.want)
		}
	}
	press(m, "C")
	if m.commsTab != commsChat {
		t.Errorf("C no longer switches to Chat")
	}
	press(m, "N")
	if m.commsTab != commsNotification {
		t.Errorf("N no longer switches to Notification")
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "shift+← → tabs") {
		t.Errorf("the hints do not name shift and the arrows:\n%s", out)
	}
}

// The Notification list moves with the arrows only: j and k move nothing, and
// the hints do not offer them.
func TestTheNotificationListMovesWithTheArrowsOnly(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	first := assignedEntry(tk, "sam")
	first.Key = "assigned:first"
	second := assignedEntry(tk, "alex")
	second.Key, second.At = "assigned:second", time.Now().Add(-time.Hour)
	recordInbox(t, m, first, second)
	press(m, "i")
	press(m, "j")
	if m.commsIdx != 1 {
		t.Errorf("j moved the cursor to %d", m.commsIdx)
	}
	pressKey(m, "down")
	if m.commsIdx != 2 {
		t.Fatalf("down left the cursor at %d, want 2", m.commsIdx)
	}
	press(m, "k")
	if m.commsIdx != 2 {
		t.Errorf("k moved the cursor to %d", m.commsIdx)
	}
	pressKey(m, "up")
	if m.commsIdx != 1 {
		t.Errorf("up left the cursor at %d, want 1", m.commsIdx)
	}
	if out := stripANSI(m.render()); strings.Contains(out, "j k") {
		t.Errorf("the hints still offer j k:\n%s", out)
	}
}

// The list is in sections by kind, each under its heading and counts, the one with
// the newest entry first and a blank line before each but the first. Its rows are
// indented under it, start with the kind's marker, and one not seen before says
// new. All are equally bright, but for the line that says how many are hidden. A
// message is not listed.
func TestTheNotificationListIsInSectionsByKind(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	now := time.Now().UTC()
	recordInbox(t, m,
		inbox.Entry{Key: "ms", Kind: inbox.NewMilestone, Title: "q4-release", From: "alex", At: now},
		inbox.Entry{Key: "tk", Kind: inbox.Taken, ID: tk.ID, Title: "taken title", From: "alex", At: now.Add(-time.Minute)},
		inbox.Entry{Key: "gb", Kind: inbox.GaveBack, ID: tk.ID, Title: "given back title", From: "alex", At: now.Add(-2 * time.Hour)},
		inbox.Entry{Key: "as", Kind: inbox.Assigned, ID: tk.ID, Title: "assigned title", From: "alex", At: now.Add(-3 * time.Hour)},
		inbox.Entry{Key: "msg:1", Kind: inbox.Message, Ask: inbox.AskInfo, From: "alex", Text: "hello there", At: now.Add(-3 * 24 * time.Hour)},
	)
	if err := inbox.MarkRead(m.store.RepoStateDir(), inbox.Entry{Key: "as"}); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	press(m, "i")
	out := stripANSI(m.renderNotifications(20))
	h := ticket.Handle(tk.ID)
	order := []string{
		"  ▾ MILESTONES AND EPICS  1", "▌   + new milestone  q4-release", "0m",
		"\n  ▾ TAKEN OVER  1    ", "\n    ~ " + h + "  taken title", "new 1m",
		"\n  ▾ HANDED TO YOU  2    ", "\n    < " + h + "  given back title", "new 2h",
		"\n    1 seen, enter shows ",
	}
	at := -1
	for _, w := range order {
		i := strings.Index(out, w)
		if i <= at {
			t.Fatalf("%q is missing or out of order:\n%s", w, out)
		}
		at = i
	}
	if strings.Count(out, "1 new") != 2 {
		t.Errorf("not each of the two sections with something new says how many:\n%s", out)
	}
	if strings.Contains(out, "assigned title") || strings.Contains(out, "new 0m") {
		t.Errorf("an entry seen before is listed, or the selected one still says new:\n%s", out)
	}
	if strings.Contains(out, "hello there") {
		t.Errorf("a message is listed:\n%s", out)
	}
	dim, _, _ := strings.Cut(styMeta.Render("x"), "x")
	lines := strings.Split(m.renderNotifications(20), "\n")
	for i, l := range lines {
		plain := stripANSI(l)
		if strings.HasPrefix(l, dim) != strings.Contains(plain, "1 seen, enter shows") {
			t.Errorf("dimmed, or the count of the hidden is not: %q", l)
		}
		if listed := plain[:min(len(plain), m.commsListWidth())]; i > 0 && strings.Contains(listed, "▾") {
			if before := stripANSI(lines[i-1]); strings.TrimSpace(before[:min(len(before), m.commsListWidth())]) != "" {
				t.Errorf("no blank line before %q but %q", plain, before)
			}
		}
	}
}

// typeText writes text into whatever field has the keys, one key at a time.
func typeText(m *Model, text string) {
	for _, r := range text {
		press(m, string(r))
	}
}

// The Chat tab answers: enter goes into the conversation, enter again starts
// writing, and enter sends through inbox.Box.Send, as jaira msg does. An empty line
// is not sent. esc steps back out: writing, the conversation, then Comms.
func TestTheChatSendsAReplyAndEscStepsBackOut(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 120, 35)
	// A message is about what is checked out, so the board needs a branch.
	if out, err := exec.Command("git", "init", "--quiet", m.store.Root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	repo := mailRepo(t)
	m.refSync = mailSync(m, repo)
	grace := mailOf(t, repo, "grace")
	publishKeys(t, m.refSync.Mail(), grace)
	sendTo(t, grace, "ada", "hello from grace")
	take(t, m.refSync.Mail())
	press(m, "i")
	press(m, "C")
	if m.chatFocus != chatPeople {
		t.Fatalf("the Chat tab starts on %v, want the people", m.chatFocus)
	}
	press(m, "enter")
	if m.chatFocus != chatConversation {
		t.Fatalf("enter on a person: focus %v, want the conversation", m.chatFocus)
	}
	press(m, "enter")
	if m.chatFocus != chatTyping {
		t.Fatalf("enter in the conversation: focus %v, want writing", m.chatFocus)
	}
	if cmd := press(m, "enter"); cmd != nil {
		t.Fatalf("enter on an empty line started a send")
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "an empty one is not sent") {
		t.Errorf("enter on an empty line says nothing:\n%s", out)
	}
	typeText(m, "thanks, I look at qxmNC nowZ")
	pressKey(m, "backspace")
	if m.chatInput() != "thanks, I look at qxmNC now" || m.mode != modeComms || m.commsTab != commsChat {
		t.Fatalf("typed keys were taken as commands: input %q, mode %v, tab %v", m.chatInput(), m.mode, m.commsTab)
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "> thanks, I look at qxmNC now_") {
		t.Errorf("the line being written is not shown:\n%s", out)
	}
	cmd := press(m, "enter")
	if cmd == nil {
		t.Fatalf("enter with text sent nothing")
	}
	m.Update(cmd())
	take(t, grace)
	got, err := chatOf(grace, "ada")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].Text != "thanks, I look at qxmNC now" || got[1].Out || got[1].From != "ada" {
		t.Fatalf("grace's side of the conversation: %+v, want the reply from ada", got)
	}
	if m.chatInput() != "" || len(m.chatLines) != 2 || !m.chatLines[1].Out {
		t.Errorf("after the send: input %q, lines %+v; want an empty line and the reply shown", m.chatInput(), m.chatLines)
	}
	press(m, "esc")
	if m.chatFocus != chatConversation || m.mode != modeComms {
		t.Fatalf("esc while writing: focus %v mode %v, want the conversation", m.chatFocus, m.mode)
	}
	press(m, "esc")
	if m.chatFocus != chatPeople || m.mode != modeComms {
		t.Fatalf("esc in the conversation: focus %v mode %v, want the people", m.chatFocus, m.mode)
	}
	press(m, "esc")
	if m.mode != modeBoard {
		t.Errorf("esc on the people: mode %v, want the board", m.mode)
	}
}

// A send that fails keeps the line, says why, and the next enter tries again.
func TestAFailedSendKeepsTheLine(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	m.mode, m.commsTab, m.chatFocus = modeComms, commsChat, chatTyping
	m.chatPartners = []string{inbox.Slug("grace")}
	m.chatSending = true
	m.Update(chatSentMsg{chat: m.chatKey(), to: "grace", text: "hello", err: fmt.Errorf("no remote\x1b[31m")})
	if m.chatInput() != "hello" || m.chatSending || !strings.Contains(m.chatStatus, "not sent: no remote") || strings.Contains(m.chatStatus, "\x1b") {
		t.Errorf("after a failed send: input %q sending %v status %q", m.chatInput(), m.chatSending, m.chatStatus)
	}
}

// What is written to a person is theirs: it waits in the chat with them wherever
// the reader is when the send fails, also under a new name, and never shows in
// somebody else's line.
func TestAnUnsentTextStaysWithItsPerson(t *testing.T) {
	bob, grace := inbox.Slug("bob"), inbox.Slug("grace")
	for name, c := range map[string]struct {
		away func(m *Model)
		slug string
	}{
		"in the chat":           {func(m *Model) {}, bob},
		"with another person":   {func(m *Model) { m.chatFocus, m.chatIdx = chatPeople, 1 }, bob},
		"on the other tab":      {func(m *Model) { m.showCommsTab(commsNotification) }, bob},
		"Comms closed":          {func(m *Model) { m.mode = modeBoard }, bob},
		"Comms opened again":    {func(m *Model) { m.mode = modeBoard; m.openComms(); m.commsTab = commsChat }, bob},
		"bob is robert now":     {func(m *Model) { boardPeople.Store(people.Parse([]byte("robert: bob\n"))) }, inbox.Slug("robert")},
		"bob is off the people": {func(m *Model) { boardPeople.Store(&people.List{}) }, bob},
	} {
		t.Run(name, func(t *testing.T) {
			m := newInboxModel(t, 120, 35)
			before := boardPeople.Load()
			t.Cleanup(func() { boardPeople.Store(before) })
			m.mode, m.commsTab, m.chatFocus = modeComms, commsChat, chatTyping
			m.chatPartners = []string{bob, grace}
			m.setChatInput("typed on")
			m.chatSending = true
			from := m.chatKey()
			c.away(m)
			m.chatPartners = []string{c.slug, grace}
			m.Update(chatSentMsg{chat: from, to: "bob", text: "first", err: fmt.Errorf("inbox full")})
			hidden := m.mode != modeComms || m.commsTab != commsChat
			if other := m.chatIdx == 1; (other || hidden) && !strings.Contains(m.chatStatus, "not sent to bob: inbox full") {
				t.Errorf("status %q does not say to whom", m.chatStatus)
			}
			if hidden && !strings.Contains(m.flashLine(), "not sent to bob") {
				t.Errorf("the board says %q", m.flashLine())
			}
			m.chatIdx = 1
			if got := m.chatInput(); got != "" {
				t.Errorf("grace's line is %q", got)
			}
			m.chatIdx = 0
			if got := m.chatInput(); !strings.Contains(got, "first") {
				t.Errorf("bob's line is %q, want the text back", got)
			}
			m.loadChat() // no mail in this fixture: it only renames
			m.chatPartners, m.chatIdx = []string{c.slug, grace}, 0
			if got := m.chatInput(); c.slug == bob && got != "first typed on" {
				t.Errorf("bob's line is %q, want what was typed on as well", got)
			}
		})
	}
}

// A fetch renames the person while a text to them is being typed, and typing goes
// on before the chat is loaded again: the text is theirs under the new name, and
// so is the send.
func TestTypingGoesOnWhileThePersonIsRenamed(t *testing.T) {
	for _, old := range []string{"grace", "Grace Hopper", "Jürgen Groß", "grace@example.test"} {
		t.Run(old, func(t *testing.T) {
			m := newInboxModel(t, 120, 35)
			before := boardPeople.Load()
			t.Cleanup(func() { boardPeople.Store(before) })
			m.mode, m.commsTab, m.chatFocus = modeComms, commsChat, chatTyping
			m.chatPartners = []string{inbox.Slug(old)}
			m.setChatInput("typed")
			boardPeople.Store(people.Parse([]byte("Rear Admiral: " + old + "\n")))
			m.setChatInput(m.chatInput() + " on")
			if got := m.chatName(m.chatPartner()); got != "Rear Admiral" {
				t.Errorf("a send goes to %q", got)
			}
			m.Update(chatSentMsg{chat: m.chatKey(), to: old, text: "first", err: fmt.Errorf("offline")})
			if got := m.chatInput(); m.chatPartner() != inbox.Slug("Rear Admiral") || got != "first typed on" {
				t.Errorf("the line to %s is %q", m.chatPartner(), got)
			}
		})
	}
}

// Another board has a bob too. What was written to the first one never stands in
// the line to him, and is still there when the reader comes back.
func TestAnUnsentTextStaysOnItsBoard(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	here, there := m.store, *m.store
	there.Root += "-other"
	m.mode, m.commsTab, m.chatFocus = modeComms, commsChat, chatTyping
	m.chatPartners = []string{inbox.Slug("bob")}
	m.setChatInput("typed on")
	from := m.chatKey()
	m.store = &there
	m.Update(chatSentMsg{chat: from, to: "bob", text: "first", err: fmt.Errorf("offline")})
	if got := m.chatInput(); got != "" || !strings.Contains(m.chatStatus, "not sent to bob") {
		t.Errorf("the other board: line %q, status %q", got, m.chatStatus)
	}
	m.store = here
	if got := m.chatInput(); got != "first typed on" {
		t.Errorf("back on the board: line %q", got)
	}
}

// m on a message opens what it points at with @: one ticket opens at once, a
// ticket and a milestone open a list to choose from. Names that are neither
// point at nothing.
func TestMOpensWhatAMessageMentions(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	if len(m.allTickets) < 2 {
		t.Fatalf("the fixture has %d tickets, want two", len(m.allTickets))
	}
	a := m.allTickets[0]
	ms, err := m.createMilestone("q4-release", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	chat := func(text string) {
		m.openComms()
		m.commsTab, m.chatFocus = commsChat, chatConversation
		m.chatPartners, m.chatIdx = []string{inbox.Slug("grace")}, 0
		m.chatLines = []inbox.ChatLine{{Mail: inbox.Mail{At: time.Now().UTC(), From: "grace", Text: text}}}
		m.chatMsgIdx = 0
	}

	chat("see @" + ticket.Handle(a.ID) + ". and @nothing-here")
	press(m, "m")
	if m.mode != modeDetail || m.detail == nil || m.detail.ID != a.ID {
		t.Fatalf("m on one ticket mention: mode %v, want the detail of %s", m.mode, ticket.Handle(a.ID))
	}

	chat("no mention at all")
	press(m, "m")
	if m.mode != modeComms || !strings.Contains(stripANSI(m.render()), "points at no ticket or milestone") {
		t.Errorf("m on a message without a mention: mode %v, no word about it", m.mode)
	}

	chat("@" + strings.ToLower(ticket.Handle(a.ID)) + " belongs to @q4-release")
	press(m, "m")
	if len(m.chatRefs) != 2 {
		t.Fatalf("m on two mentions: %d to choose from, want 2", len(m.chatRefs))
	}
	out := stripANSI(m.render())
	if !strings.Contains(out, "open which?") || !strings.Contains(out, "milestone q4-release") || !strings.Contains(out, ticket.Handle(a.ID)) {
		t.Errorf("the list of mentions is not on screen:\n%s", out)
	}
	pressKey(m, "down")
	press(m, "enter")
	if m.mode != modeLayer || m.layer == nil || m.layer.stage != stageDetail || m.layer.detailID != ms.ID {
		t.Errorf("enter on the milestone: mode %v, want the milestone's detail", m.mode)
	}

	chat("@" + ticket.Handle(a.ID) + " @q4-release")
	press(m, "m")
	press(m, "esc")
	if m.chatRefs != nil || m.mode != modeComms || m.chatFocus != chatConversation {
		t.Errorf("esc in the list: refs %v mode %v focus %v, want back in the conversation", m.chatRefs, m.mode, m.chatFocus)
	}
}

// While a reply is on its way another conversation may move the list. The chat
// stays with its person, and what was typed on meanwhile stays in the line.
func TestTheChatKeepsItsPersonWhileTheListChanges(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	m.refSync = mailSync(m, repo)
	me := m.refSync.Me[0]
	bob, grace := mailOf(t, repo, "bob"), mailOf(t, repo, "grace")
	publishKeys(t, m.refSync.Mail(), bob, grace)
	sendTo(t, grace, me, "hello from grace")
	take(t, m.refSync.Mail())
	press(m, "i")
	press(m, "C")
	m.chatFocus, m.chatSending = chatTyping, true
	m.setChatInput("and more")
	sendTo(t, bob, me, "hello from bob")
	take(t, m.refSync.Mail())
	m.chatSent(chatSentMsg{to: "grace", text: "first"})
	if !slices.Contains(m.chatPartners, inbox.Slug("bob")) || m.chatPartners[m.chatIdx] != inbox.Slug("grace") || m.chatInput() != "and more" {
		t.Errorf("partner %d of %q, line %q; want grace and what was typed on", m.chatIdx, m.chatPartners, m.chatInput())
	}
}

// withPeople makes content the people list the board shows names by.
func withPeople(t *testing.T, content string) {
	t.Helper()
	before := boardPeople.Load()
	boardPeople.Store(people.Parse([]byte(content)))
	t.Cleanup(func() { boardPeople.Store(before) })
}

// aKey is a message key: a person with one on their line has a mailbox.
const aKey = "jaira-key-v1.age1zlj7uzclztxnjl83673sw5y72aavmud4zga6632ncn4nt84u2svq9ck9th.P6jXomPwqbn5aoZqAKOvCirk8uod9nAf70rZE52g684"

// openChat opens the Chat tab.
func openChat(t *testing.T, m *Model) {
	t.Helper()
	press(m, "i")
	press(m, "C")
}

// chatNamesShown is the people of the Chat tab in order.
func chatNamesShown(m *Model) []string {
	var out []string
	for _, p := range m.chatPartners {
		out = append(out, m.chatName(p))
	}
	return out
}

// The Chat tab lists everybody the board has messages with, then everybody who has a
// mailbox, each under their people-list name and once whatever name a message
// carries. Who is only active on the board, or switched their mailbox off, is not in
// it, and neither is the reader.
func TestTheChatListsWhoHasAMailboxOnce(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	withPeople(t, "Sascha: alexander, "+aKey+"\nada: ada-laptop, "+aKey+"\nMia: mia\nbob: "+aKey+", mailbox=off\nZoe: zoe\nUli: "+aKey+"\n")
	focusBacklog(t, m, "Rate limit the login endpoint").Assignee = "Mia"
	repo := mailRepo(t)
	m.refSync = mailSync(m, repo)
	sentMessage(t, m, repo, "zoe", 1)
	openChat(t, m)
	want := []string{"Zoe", "Sascha", "Uli"}
	if got := chatNamesShown(m); !slices.Equal(got, want) {
		t.Fatalf("the chat lists %q, want %q", got, want)
	}
	out := stripANSI(m.render())
	for _, name := range want {
		if !strings.Contains(out, name) {
			t.Errorf("%s is not on screen:\n%s", name, out)
		}
	}
}

// Messages under several names of one person are one conversation, counted
// together, and the answer goes to the name on the people list.
func TestTheNamesOfOnePersonAreOneConversation(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	withPeople(t, "Sascha: alexander, alsa\n")
	repo := mailRepo(t)
	recordInbox(t, m, sentMessage(t, m, repo, "alsa", 1), sentMessage(t, m, repo, "alexander", 2), sentMessage(t, m, repo, "aaron", 1))
	m.refSync = mailSync(m, repo)
	openChat(t, m)
	if out := stripANSI(m.render()); !strings.Contains(out, "Sascha  2 new") {
		t.Errorf("Sascha's two messages are not counted at one name:\n%s", out)
	}
	pressKey(m, "down")
	if m.chatPartner() != inbox.Slug("Sascha") || len(m.chatLines) != 2 || m.chatLines[0].Text != "message 1 from alsa" {
		t.Fatalf("on %s with %+v, want both messages of Sascha in order", m.chatPartner(), m.chatLines)
	}
	wantCounts(t, m, "on Sascha", 0, 0)
	sascha := mailOf(t, repo, "Sascha")
	publishKeys(t, m.refSync.Mail(), sascha)
	for _, alias := range []string{"alexander", "alsa"} {
		if _, _, err := people.Update(repo, func(l *people.List) (bool, error) { return l.Alias("Sascha", alias) }); err != nil {
			t.Fatal(err)
		}
	}
	answer(t, m)
	take(t, sascha)
	if got, err := chatOf(sascha, "ada"); err != nil || len(got) != 1 || got[0].To != "Sascha" {
		t.Errorf("Sascha's inbox: %+v, %v, want the answer", got, err)
	}
	if len(m.chatLines) != 3 {
		t.Errorf("%d messages after the answer, want 3", len(m.chatLines))
	}
}

// answer types a line to the person the cursor is on and sends it.
func answer(t *testing.T, m *Model) {
	t.Helper()
	if out, err := exec.Command("git", "init", "--quiet", m.store.Root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out) // a message is about what is checked out
	}
	press(m, "enter")
	press(m, "enter")
	typeText(m, "welcome")
	cmd := press(m, "enter")
	if cmd == nil {
		t.Fatalf("nothing was sent: %q", m.chatStatus)
	}
	m.Update(cmd())
}

// chatOf is the conversation b has with other.
func chatOf(b *inbox.Box, other string) ([]inbox.ChatLine, error) {
	l, err := people.Load(b.Repo)
	if err != nil {
		return nil, err
	}
	all, err := b.Chats(l)
	return all[inbox.Slug(other)], err
}

// A person without any message can be chosen and written to, and the first
// message arrives.
func TestTheFirstMessageGoesOutFromTheChat(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	m.refSync = mailSync(m, repo)
	grace := mailOf(t, repo, "Grace Hopper")
	publishKeys(t, m.refSync.Mail(), grace)
	fetched(t, m)
	openChat(t, m)
	if out := stripANSI(m.render()); !strings.Contains(out, "▌ Grace Hopper") || !strings.Contains(out, "No messages with this person yet.") {
		t.Fatalf("grace cannot be chosen:\n%s", out)
	}
	answer(t, m)
	take(t, grace)
	got, err := chatOf(grace, "ada")
	if err != nil || len(got) != 1 || got[0].Text != "welcome" || got[0].From != "ada" {
		t.Fatalf("grace's inbox: %+v, %v, want the message (%s)", got, err, m.chatStatus)
	}
	if m.chatPartner() != inbox.Slug("Grace Hopper") || len(m.chatLines) != 1 || m.chatStatus != "sent" {
		t.Errorf("after the send: on %s, %+v, %q", m.chatPartner(), m.chatLines, m.chatStatus)
	}
}

// Somebody new who writes appears in an open Chat tab with the reload that brings
// the message, and it stays unread: the selection did not move.
func TestSomebodyNewAppearsInTheOpenChat(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	withPeople(t, "ada: "+aKey+"\nberk: "+aKey+"\n")
	repo := mailRepo(t)
	m.refSync = mailSync(m, repo)
	openChat(t, m)
	if _, err := inbox.Record(m.store.RepoStateDir(), sentMessage(t, m, repo, "aaron", 1)); err != nil {
		t.Fatal(err)
	}
	m.loadInbox()
	if out := stripANSI(m.render()); !strings.Contains(out, "aaron  1 new") || !strings.Contains(out, "▌ berk") {
		t.Errorf("aaron is not listed with his message below the selection on berk:\n%s", out)
	}
	wantCounts(t, m, "aaron wrote", 0, 1)
}

// A long name leaves the conversation its room, and keeps its count.
func TestALongNameDoesNotPushTheConversationOut(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 60, 30)
	repo := mailRepo(t)
	recordInbox(t, m, sentMessage(t, m, repo, strings.Repeat("long", 20), 1), sentMessage(t, m, repo, "bob", 1))
	m.refSync = mailSync(m, repo)
	openChat(t, m)
	if m.unreadFrom(inbox.Slug("bob")) != 0 {
		t.Error("bob's conversation has no room beside the long name")
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "…  1 new") {
		t.Errorf("the long name lost its count:\n%s", out)
	}
}

// Somebody who writes under a name only their commits tie to a listed person
// stays apart, and the answer goes to the name they wrote under: that is the
// inbox their computer reads.
func TestAnAnswerGoesToTheNameThatWrote(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	withPeople(t, "Sascha: alexander\n")
	repo := mailRepo(t)
	m.refSync = mailSync(m, repo)
	alex := mailOf(t, repo, "Alex Web")
	publishKeys(t, m.refSync.Mail(), alex)
	l, err := people.Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	withPeople(t, string(l.Bytes())) // as the board reads it after a fetch
	sendTo(t, alex, "ada", "hello")
	take(t, m.refSync.Mail())
	openChat(t, m)
	answer(t, m)
	take(t, alex)
	if got, err := chatOf(alex, "ada"); err != nil || len(got) != 2 {
		t.Errorf("Alex Web's inbox: %+v, %v, want the answer (%s)", got, err, m.chatStatus)
	}
}

// oldAndNew is a board with a seen and an unseen entry in one section and a seen
// one in another.
func oldAndNew(t *testing.T) *Model {
	t.Helper()
	m := newInboxModel(t, 150, 40)
	seen := takenEntry("seen", 5)
	merged := inbox.Entry{Key: "merged", Kind: inbox.PRMerged, Title: "merged", From: "alex", At: time.Now().Add(-time.Hour).UTC()}
	if _, err := inbox.Record(m.store.RepoStateDir(), seen, merged); err != nil {
		t.Fatal(err)
	}
	if err := inbox.MarkRead(m.store.RepoStateDir(), seen, merged); err != nil {
		t.Fatal(err)
	}
	recordInbox(t, m, takenEntry("fresh", 9))
	return m
}

func noteIDs(m *Model) string {
	var ids []string
	for _, r := range m.noteRows {
		id := strings.TrimPrefix(r.id(), "heading:")
		if strings.HasPrefix(id, "hidden:") {
			id = fmt.Sprintf("+%d", r.hidden)
		}
		ids = append(ids, id)
	}
	return strings.Join(ids, ", ")
}

func wantNotes(t *testing.T, m *Model, when, want string) {
	t.Helper()
	if got := noteIDs(m); got != want {
		t.Errorf("%s the rows are %q, want %q", when, got, want)
	}
}

// A section is folded up when Comms opens: its heading with both counts and only
// what is not seen yet, which can be selected at once. What the selection has just
// read stays until the section is folded up or Comms opens again.
func TestSectionsOpenFoldedUpWithOnlyTheNew(t *testing.T) {
	m := oldAndNew(t)
	press(m, "i")
	wantNotes(t, m, "opened,", "TAKEN OVER, fresh, +1, PR CLOSED")
	if e, _ := m.selectedEntry(); e.Key != "fresh" {
		t.Errorf("%q is selected, want the new entry", e.Key)
	}
	pressKey(m, "down")
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	wantCounts(t, m, "read by the selection", 0, 0)
	wantNotes(t, m, "read and left,", "TAKEN OVER, fresh, +1, PR CLOSED")
	press(m, "esc")
	press(m, "i")
	wantNotes(t, m, "opened again,", "TAKEN OVER, PR CLOSED")
	if m.commsIdx != 0 {
		t.Errorf("the cursor is at %d, want the first heading", m.commsIdx)
	}
}

// Enter on a heading opens the section and folds it up again, and says which. A
// heading marks nothing as seen, and x on it deletes nothing.
func TestEnterFoldsASection(t *testing.T) {
	m := oldAndNew(t)
	recordInbox(t, m, takenEntry("newer", 1))
	press(m, "i")
	pressKey(m, "up")
	wantCounts(t, m, "on the heading", 1, 0)
	if out := stripANSI(m.render()); !strings.Contains(out, "▌ ▾ TAKEN OVER  3") || !strings.Contains(out, "    1 seen, enter shows") || !strings.Contains(out, "▸ PR CLOSED  1") || !strings.Contains(out, "enter shows all of them") {
		t.Errorf("the folded section does not say so:\n%s", out)
	}
	press(m, "x")
	if len(m.inboxEntries) != 4 {
		t.Errorf("x on a heading left %d entries, want 4", len(m.inboxEntries))
	}
	press(m, "enter")
	wantNotes(t, m, "unfolded,", "TAKEN OVER, newer, seen, fresh, PR CLOSED")
	if out := stripANSI(m.render()); !strings.Contains(out, "▌ ▾ TAKEN OVER  3") || strings.Contains(out, "enter shows") {
		t.Errorf("the open section does not say so:\n%s", out)
	}
	wantCounts(t, m, "unfolded", 1, 0)
	press(m, "enter")
	wantNotes(t, m, "folded up,", "TAKEN OVER, fresh, +2, PR CLOSED")
	wantCounts(t, m, "folded up", 1, 0)
}

// Enter on the line under the entries shows the hidden ones as well. A section
// with nothing hidden and nothing seen has nothing to fold up.
func TestEnterOnTheHiddenCountShowsThem(t *testing.T) {
	m := oldAndNew(t)
	press(m, "i")
	pressKey(m, "down")
	if _, ok := m.selectedEntry(); ok || m.noteRows[m.commsIdx].hidden != 1 {
		t.Fatalf("the cursor is not on the count of the hidden: row %d of %s", m.commsIdx, noteIDs(m))
	}
	press(m, "x")
	press(m, "enter")
	wantNotes(t, m, "shown,", "TAKEN OVER, seen, fresh, PR CLOSED")

	m = newInboxModel(t, 150, 40)
	recordInbox(t, m, takenEntry("a", 1), takenEntry("b", 2))
	press(m, "i")
	pressKey(m, "up")
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	m.inboxRead = map[string]bool{}
	m.layNotes()
	if out := stripANSI(m.render()); !strings.Contains(out, "none folds up") {
		t.Errorf("a section with only new entries offers to fold up:\n%s", out)
	}
}

// When the last entry above the count of the hidden leaves by itself, the count goes
// with it, and the selection onto the heading, where enter shows them just as well.
func TestTheSelectionGoesFromTheHiddenCountToTheHeading(t *testing.T) {
	m := oldAndNew(t)
	press(m, "i")
	pressKey(m, "down")
	if err := inbox.Ack(m.store.RepoStateDir(), "fresh"); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	if r, ok := m.selectedNote(); !ok || r.id() != "heading:TAKEN OVER" {
		t.Fatalf("the selection is on %q (%v)", r.id(), ok)
	}
	press(m, "enter")
	if m.noteIndex("seen") < 0 {
		t.Errorf("enter shows nothing: %s", noteIDs(m))
	}
}

// In a window with few lines the blank lines and the line about the hidden ones
// take none from the selected row: it is on the screen wherever the cursor is.
func TestTheSelectedNotificationIsInALowWindow(t *testing.T) {
	m := oldAndNew(t)
	recordInbox(t, m,
		inbox.Entry{Key: "ms", Kind: inbox.NewMilestone, Title: "q4", At: time.Now().UTC()},
		inbox.Entry{Key: "ep", Kind: inbox.PRComment, Title: "c", At: time.Now().UTC()})
	press(m, "i")
	m.commsIdx = m.noteIndex("ep")
	detail := strings.TrimRight(stripANSI(m.commsDetail(m.noteRows[m.commsIdx].entry, 40)), "\n")
	if out := stripANSI(m.renderNotifications(lipgloss.Height(detail))); strings.Contains(out, "…") {
		t.Errorf("a detail that just fits loses its end:\n%s", out)
	}
	for rows := 1; rows < 14; rows++ {
		for i := range m.noteRows {
			m.commsIdx = i
			out := strings.TrimSuffix(stripANSI(m.renderNotifications(rows)), "\n")
			if !strings.Contains(out, "▌ ") || strings.Count(out, "\n") >= rows {
				t.Errorf("%d rows, cursor on %d:\n%s", rows, i, out)
			}
		}
	}
}

// The section with the newest entry is on top; at the same time the fixed order
// counts. The selection moves along with its entry.
func TestSectionsAreRankedByTheirNewestEntry(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	var same []inbox.Entry
	for _, k := range []inbox.Kind{inbox.NewEpic, inbox.Rejected, inbox.Taken, inbox.PRClosed, inbox.PRComment, inbox.Assigned, inbox.Acceptance, inbox.Question} {
		same = append(same, inbox.Entry{Key: "k:" + string(k), Kind: k, Title: "t", At: at})
	}
	recordInbox(t, m, same...)
	titles := func() string {
		var out []string
		for _, r := range m.noteRows {
			if r.heading {
				out = append(out, r.title)
			}
		}
		return strings.Join(out, ", ")
	}
	want := "QUESTIONS, ACCEPTANCE, HANDED TO YOU, PR, PR CLOSED, TAKEN OVER, REJECTED, MILESTONES AND EPICS"
	if got := titles(); got != want {
		t.Errorf("at the same time: %s\nwant %s", got, want)
	}
	press(m, "i")
	recordInbox(t, m, inbox.Entry{Key: "k:late", Kind: inbox.Rejected, Title: "t", At: at.Add(time.Minute)})
	if got := titles(); !strings.HasPrefix(got, "REJECTED, QUESTIONS, ") {
		t.Errorf("after a later rejection: %s", got)
	}
	if e, _ := m.selectedEntry(); e.Key != "k:question" {
		t.Errorf("%q is selected, want the question still", e.Key)
	}
}

// x on the newest entry of a section can move the section down; the selection goes
// along to its next entry, never to one of another section that took the place.
func TestXStaysInItsSection(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	pr := inbox.Entry{Key: "pr", Kind: inbox.PRClosed, Title: "t", At: time.Now().Add(-5 * time.Minute).UTC()}
	recordInbox(t, m, takenEntry("a", 1), takenEntry("b", 9), pr)
	press(m, "i")
	press(m, "x")
	wantNotes(t, m, "after x,", "PR CLOSED, pr, TAKEN OVER, b")
	if e, _ := m.selectedEntry(); e.Key != "b" {
		t.Errorf("%q is selected after x, want b", e.Key)
	}
	press(m, "x")
	if e, _ := m.selectedEntry(); e.Key != "pr" {
		t.Errorf("%q is selected after the section is empty, want pr", e.Key)
	}
}

// A message is counted until it is seen in the chat, so whoever it is from is
// there, also when this computer's copy lacks it or the sender is on no list.
// x on it acknowledges it alone; reading does not.
func TestEveryWaitingMessageIsInTheChat(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	first, second := sentMessage(t, m, repo, "bob", 1), sentMessage(t, m, repo, "bob", 2)
	stranger := inbox.Entry{Key: "msg:stranger", Kind: inbox.Message, From: "stranger", At: time.Now().UTC(), Text: "not in the copy", About: "feat/x", Ask: inbox.AskQuestion}
	own := inbox.Entry{Key: "msg:own", Kind: inbox.Message, Ask: inbox.AskInfo, From: "ada", At: time.Now().UTC(), Text: "from my other computer"}
	recordInbox(t, m, first, second, stranger, own)
	m.refSync = mailSync(m, repo)
	press(m, "i")
	wantCounts(t, m, "opened", 0, 4)
	wantNotes(t, m, "with messages alone", "")
	press(m, "C")
	for range m.chatPartners {
		pressKey(m, "down")
	}
	wantCounts(t, m, "every chat seen", 0, 0)
	if len(m.inboxEntries) != 4 {
		t.Fatalf("reading left %d entries, want all 4", len(m.inboxEntries))
	}

	m.chatIdx = slices.Index(m.chatPartners, inbox.Slug("stranger"))
	m.loadChat()
	if out := stripANSI(m.render()); !strings.Contains(out, "not in the copy") {
		t.Errorf("the message is not shown:\n%s", out)
	}
	press(m, "enter")
	if out := stripANSI(m.render()); !strings.Contains(out, "question, about feat/x") {
		t.Errorf("what the message is about is not shown:\n%s", out)
	}
	press(m, "esc")
	m.chatIdx = slices.Index(m.chatPartners, inbox.Slug("bob"))
	m.loadChat()
	press(m, "x")
	if len(m.inboxEntries) != 4 {
		t.Error("x on a person acknowledged something")
	}
	press(m, "enter")
	press(m, "x")
	st, err := inbox.Load(m.store.RepoStateDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := st.Acked[second.Key]; !ok || len(m.inboxEntries) != 3 {
		t.Errorf("x acknowledged %v, want only the newest message", st.Acked)
	}
	if len(m.chatLines) != 2 || !strings.Contains(m.chatStatus, "acknowledged: it leaves the remote after 7 days") {
		t.Errorf("after x: %d lines, status %q", len(m.chatLines), m.chatStatus)
	}
	press(m, "x")
	if m.chatStatus != "acknowledged already" {
		t.Errorf("x again: %q", m.chatStatus)
	}
}

// chatRows is the lines of the Chat tab from the first one with the dividing line
// on, each cut at it into the people's side and the conversation's.
func chatRows(m *Model) (left, right []string) {
	for _, l := range strings.Split(stripANSI(m.renderComms()), "\n") {
		if a, b, ok := strings.Cut(l, "│"); ok {
			left, right = append(left, a), append(right, strings.TrimPrefix(b, " "))
		}
	}
	return left, right
}

// The line divides the people from the conversation from top to bottom, and what
// is written starts under the conversation, as does the word about it; a long
// text shows its end. Nothing is wider than the box, in a small window neither.
func TestTheComposerIsUnderTheConversation(t *testing.T) {
	for _, w := range []int{150, 60, 45} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			m := newInboxModel(t, w, 30)
			m.mode, m.commsTab, m.chatFocus = modeComms, commsChat, chatTyping
			m.chatPartners = []string{inbox.Slug("grace"), inbox.Slug("a-person-with-a-rather-long-name")}
			now := time.Now()
			m.chatLines = []inbox.ChatLine{
				{Mail: inbox.Mail{At: now.AddDate(-1, 0, 0), From: "a-person-with-a-rather-long-name", Text: strings.Repeat("review the login change ", 9)}},
				{Mail: inbox.Mail{At: now, From: "me", Text: strings.Repeat("日本語 ", 30) + "https://example.test/" + strings.Repeat("x", 90)}, Out: true},
			}
			m.chatMsgIdx = 1
			m.chatStatus = "not sent: " + strings.Repeat("no way ", 40)
			m.setChatInput(strings.Repeat("some text ", 30) + "日本語 end")
			left, right := chatRows(m)
			if want := m.commsRows(2+len(m.commsHints())) + 2; len(right) != want {
				t.Fatalf("the line is %d high, want %d:\n%s", len(right), want, stripANSI(m.renderComms()))
			}
			for i := range left {
				if lipgloss.Width(left[i]) != lipgloss.Width(left[0]) {
					t.Errorf("the line is crooked in row %d", i)
				}
			}
			if l := right[len(right)-1]; !strings.HasPrefix(l, "> …") || !strings.HasSuffix(l, "日本語 end_") {
				t.Errorf("the line written is %q", l)
			}
			if l := right[len(right)-2]; !strings.HasPrefix(l, "not sent: no way") {
				t.Errorf("the status is %q", l)
			}
			for _, l := range strings.Split(m.renderComms(), "\n") {
				if lipgloss.Width(l) > m.commsInner() {
					t.Errorf("%d wide in a box of %d: %q", lipgloss.Width(l), m.commsInner(), stripANSI(l))
				}
			}
		})
	}
}

// The reader's messages end at one column on the right, line by line, the other
// person's start on the left, and the times stand at the far right.
func TestOwnMessagesAreOnTheRightWithTheirTimes(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	m.mode, m.commsTab = modeComms, commsChat
	m.chatPartners = []string{inbox.Slug("grace")}
	now := time.Now()
	noon := time.Date(now.Year()-1, 3, 4, 12, 5, 0, 0, time.Local)
	m.chatLines = []inbox.ChatLine{
		{Mail: inbox.Mail{At: noon, From: "grace", Text: strings.Repeat("review the login change ", 9)}},
		{Mail: inbox.Mail{At: now, From: "me", Text: strings.Repeat("yes I look at it now ", 9) + "ok"}, Out: true},
		{Mail: inbox.Mail{At: now, From: "me", Text: "done"}, Out: true},
	}
	_, right := chatRows(m)
	stamp := now.Format("15:04")
	textEnd := m.chatWidth() - len("04.03.25 12:05") - 2
	var theirs, own int
	for _, l := range right {
		body := strings.TrimRight(strings.TrimSuffix(strings.TrimSuffix(l, stamp), noon.Format("02.01.06 15:04")), " ")
		switch {
		case strings.Contains(l, "review"):
			theirs++
			if !strings.HasPrefix(l, " grace: review") && !strings.HasPrefix(l, strings.Repeat(" ", 8)) {
				t.Errorf("their line starts elsewhere: %q", l)
			}
		case strings.Contains(l, "look") || strings.Contains(l, "ok") || strings.Contains(l, "done"):
			own++
			if lipgloss.Width(body) != textEnd {
				t.Errorf("own line ends at %d, want %d: %q", lipgloss.Width(body), textEnd, l)
			}
		}
		if strings.HasSuffix(l, stamp) && lipgloss.Width(l) != m.chatWidth() {
			t.Errorf("the time is not at the far right: %q", l)
		}
	}
	out := strings.Join(right, "\n")
	if theirs < 2 || own < 3 || strings.Count(out, stamp) != 2 || strings.Count(out, noon.Format("02.01.06 15:04")) != 1 {
		t.Errorf("%d of their and %d own lines:\n%s", theirs, own, out)
	}
}

func TestChatStampNamesTheDayWhenItIsNotToday(t *testing.T) {
	now := time.Date(2026, 12, 28, 9, 0, 0, 0, time.Local)
	for want, at := range map[string]time.Time{
		"08:59":          now.Add(-time.Minute),
		"27.12. 23:10":   time.Date(2026, 12, 27, 23, 10, 0, 0, time.Local),
		"28.12.25 09:00": now.AddDate(-1, 0, 0),
		"":               {},
	} {
		if got := chatStamp(at, now); got != want {
			t.Errorf("chatStamp(%v) = %q, want %q", at, got, want)
		}
	}
}

// Each person has their own line: what is typed to bob does not show with grace and
// is there again with bob, and a send to bob that comes back while grace is written
// to empties nobody's line.
func TestEachConversationKeepsItsOwnDraft(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 120, 35)
	repo := mailRepo(t)
	recordInbox(t, m, sentMessage(t, m, repo, "bob", 1), sentMessage(t, m, repo, "grace", 1))
	m.refSync = mailSync(m, repo)
	press(m, "i")
	press(m, "C")
	line := func(when, want string) {
		t.Helper()
		if out := stripANSI(m.renderComms()); m.chatInput() != want || !strings.Contains(out, "> "+want+"_") {
			t.Errorf("%s the line is %q, want %q:\n%s", when, m.chatInput(), want, out)
		}
	}
	write := func() { press(m, "enter"); press(m, "enter") }
	leave := func(to string) { press(m, "esc"); press(m, "esc"); pressKey(m, to) }

	write()
	typeText(m, "for bob")
	leave("down")
	write()
	line("with grace", "")
	typeText(m, "for grace")
	leave("up")
	write()
	line("back with bob", "for bob")

	bob := m.chatKey()
	press(m, "enter") // the send is on its way: its command is not run here
	line("sending to bob", "")
	typeText(m, "more")
	leave("down")
	write()
	m.Update(chatSentMsg{chat: bob, to: "bob", text: "for bob"})
	line("sent to bob, with grace", "for grace")
	leave("up")
	write()
	line("with bob after the send", "more")
}

// One step of up or down reads a message taller than the pane page by page, so
// every line of it can be seen, and goes on to the next one after it.
func TestATallMessageCanBeReadWhole(t *testing.T) {
	m := newInboxModel(t, 80, 24)
	m.mode, m.commsTab, m.chatFocus = modeComms, commsChat, chatConversation
	m.chatPartners = []string{inbox.Slug("grace")}
	var words []string
	for i := range 300 {
		words = append(words, fmt.Sprintf("word%03d", i))
	}
	now := time.Now()
	m.chatLines = []inbox.ChatLine{
		{Mail: inbox.Mail{At: now, From: "grace", Text: "before"}, Key: "1"},
		{Mail: inbox.Mail{At: now, From: "grace", Text: strings.Join(words, " ")}, Key: "2"},
		{Mail: inbox.Mail{At: now, From: "grace", Text: "after"}, Key: "3"},
	}
	m.chatMsgIdx = 2
	for _, c := range []struct{ key, first, last string }{{"up", "word299", "word000"}, {"down", "word000", "word299"}} {
		seen := ""
		pressKey(m, c.key)
		for i := 0; m.chatMsgIdx == 1; i++ {
			out := stripANSI(m.renderComms())
			if i == 0 && !strings.Contains(out, c.first) {
				t.Errorf("%s: it does not start at %s:\n%s", c.key, c.first, out)
			}
			if !strings.Contains(out, c.last) && c.key == "up" && !strings.Contains(out, "↑ shows more") {
				t.Errorf("nothing says that there is more above:\n%s", out)
			}
			seen += out
			if pressKey(m, c.key); i > 100 {
				t.Fatal("it never ends")
			}
		}
		for _, w := range words {
			if !strings.Contains(seen, w) {
				t.Fatalf("%s: %s is never on screen", c.key, w)
			}
		}
	}
}

// What came in beside the signed messages does not stand in a chat: an unsigned
// message recorded by an older jaira is a notification that says so.
func TestAnUnprovenMessageIsANotification(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	recordInbox(t, m, inbox.Entry{Key: "msg:old", Kind: inbox.Message, ID: "01MAS4JM1N0HVYHB4WJKSA3BER", From: "bob", At: time.Now().UTC(), Text: "plain text"})
	m.refSync = mailSync(m, repo)
	wantCounts(t, m, "recorded", 1, 0)
	press(m, "i")
	if out := stripANSI(m.render()); !strings.Contains(out, "without encryption or signature") || !strings.Contains(out, "plain text") {
		t.Errorf("it is not shown as unproven:\n%s", out)
	}
	if row := commsRowText(m.inboxEntries[0]); !strings.Contains(row, "bob") {
		t.Errorf("the row %q does not say who it is from", row)
	}
	press(m, "C")
	if slices.Contains(m.chatPartners, inbox.Slug("bob")) {
		t.Errorf("the chat lists %q", m.chatPartners)
	}
}

// x acts on the message that was selected, not on one that arrived since; what it
// said goes with the selection, and the cursor stays on its person.
func TestXAcknowledgesTheMessageThatWasSelected(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	first := sentMessage(t, m, repo, "bob", 1)
	renamed := first
	renamed.From = "New Bob" // recorded by another clone, after bob got a new name
	own := inbox.Entry{Key: "msg:own", Kind: inbox.Message, Ask: inbox.AskInfo, From: "ada", At: time.Now().UTC(), Text: "to myself"}
	recordInbox(t, m, renamed, own, sentMessage(t, m, repo, "zoe", 1))
	m.refSync = mailSync(m, repo)
	press(m, "i")
	press(m, "C")
	m.chatIdx = slices.Index(m.chatPartners, inbox.Slug("bob"))
	m.loadChat()
	press(m, "enter")
	if _, err := inbox.Record(m.store.RepoStateDir(), sentMessage(t, m, repo, "bob", 2)); err != nil {
		t.Fatal(err)
	}
	m.loadInbox()
	if len(m.chatLines) != 2 {
		t.Fatalf("%d messages with bob, want 2", len(m.chatLines))
	}
	press(m, "x")
	st, err := inbox.Load(m.store.RepoStateDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := st.Acked[first.Key]; !ok || len(st.Entries) != 3 {
		t.Errorf("x acknowledged %v, want the first message", st.Acked)
	}
	pressKey(m, "down")
	if m.chatStatus != "" {
		t.Errorf("on another message it still says %q", m.chatStatus)
	}

	m.chatFocus, m.chatIdx = chatPeople, slices.Index(m.chatPartners, inbox.Slug("ada"))
	m.loadChat()
	press(m, "enter")
	press(m, "x")
	if m.chatPartner() != inbox.Slug("ada") || m.unreadFrom(inbox.Slug("zoe")) != 1 {
		t.Errorf("after x on the only message the cursor is on %q, zoe has %d unread", m.chatPartner(), m.unreadFrom(inbox.Slug("zoe")))
	}
}

// Where this computer's copy cannot be read, a waiting message is shown from its
// entry.
func TestAWaitingMessageIsShownWithoutTheCopy(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	recordInbox(t, m, sentMessage(t, m, repo, "bob", 1))
	m.refSync = mailSync(m, repo)
	file := filepath.Join(m.refSync.Mail().Home, inbox.ArchiveFile)
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(file, 0o755); err != nil {
		t.Fatal(err)
	}
	press(m, "i")
	press(m, "C")
	if out := stripANSI(m.render()); !strings.Contains(out, "message 1 from bob") {
		t.Errorf("the message is nowhere:\n%s", out)
	}
}

// A message that arrives below a tall selected one is not on screen: it stays unread
// until the reader gets to it. Back among the people the newest one is in view,
// from its end.
func TestAMessageBelowTheWindowStaysUnread(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 80, 24)
	repo := mailRepo(t)
	tall := strings.Repeat("word ", 300) + "theend"
	recordInbox(t, m, storedMessage(t, m, repo, "bob", tall, time.Now().Add(-time.Minute)))
	m.refSync = mailSync(m, repo)
	press(m, "i")
	press(m, "C")
	m.chatIdx = slices.Index(m.chatPartners, inbox.Slug("bob"))
	m.loadChat()
	press(m, "enter")
	pressKey(m, "up")
	press(m, "esc")
	if out := stripANSI(m.render()); !strings.Contains(out, "theend") {
		t.Errorf("among the people the end of the newest message is not shown:\n%s", out)
	}
	press(m, "enter")
	if _, err := inbox.Record(m.store.RepoStateDir(), storedMessage(t, m, repo, "bob", "short", time.Now())); err != nil {
		t.Fatal(err)
	}
	m.loadInbox()
	wantCounts(t, m, "arrived below", 0, 1)
	pressKey(m, "down")
	wantCounts(t, m, "reached", 0, 0)
}
