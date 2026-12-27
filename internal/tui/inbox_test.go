package tui

import (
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
	"github.com/BeMuCa/jaira/core/gitrepo"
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
	return inbox.Entry{Key: fmt.Sprintf("msg:%s:%d", who, n), Kind: inbox.Message, From: who, At: time.Now().UTC(), Text: "hi"}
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
	news := func() int { return strings.Count(stripANSI(m.renderNotifications(20)), "new ") }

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

// A message under the selection in the Notification tab is read there: its text
// is beside the list. Those below it are not.
func TestTheSelectionReadsAMessageInTheNotifications(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	recordInbox(t, m, messageFrom("grace", 1), messageFrom("grace", 2))
	press(m, "i")
	wantCounts(t, m, "on the first message", 0, 1)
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
			recordInbox(t, m, assignedEntry(tk, "alex"), sentMessage(t, repo, "a-person-with-a-rather-long-name", 1))
			m.refSync = &refsync.Syncer{Repo: repo}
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

// sentMessage sends message n from who to ada and returns the entry a fetch
// records for it.
func sentMessage(t *testing.T, repo *gitref.Repo, who string, n int) inbox.Entry {
	t.Helper()
	e := messageFrom(who, n)
	e.Text = fmt.Sprintf("message %d from %s", n, who)
	if err := inbox.Send(repo, inbox.Slug("ada"), inbox.Slug(who), inbox.Mail{At: e.At, From: e.From, Text: e.Text}); err != nil {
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
	recordInbox(t, m, sentMessage(t, repo, "bob", 1), sentMessage(t, repo, "grace", 1), sentMessage(t, repo, "grace", 2), sentMessage(t, repo, "zoe", 1), assignedEntry(tk, "alex"))
	m.refSync = &refsync.Syncer{Repo: repo}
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
	recordInbox(t, m, sentMessage(t, repo, "bob", 1), sentMessage(t, repo, "grace", 1))
	m.refSync = &refsync.Syncer{Repo: repo}
	press(m, "i")
	press(m, "C")
	press(m, "enter")
	for _, e := range []inbox.Entry{sentMessage(t, repo, "bob", 2), sentMessage(t, repo, "grace", 2)} {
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
		t.Helper()
		e := inbox.Entry{Key: "msg:" + text, Kind: inbox.Message, From: "bob", Text: text, At: time.Now().Add(-ago).UTC()}
		if err := inbox.Send(repo, inbox.Slug("ada"), inbox.Slug("bob"), inbox.Mail{At: e.At, From: e.From, Text: e.Text}); err != nil {
			t.Fatal(err)
		}
		return e
	}
	send("one", 3*time.Hour)
	send("two", 2*time.Hour)
	send("three", time.Hour)
	m.refSync = &refsync.Syncer{Repo: repo}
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
	sentMessage(t, repo, "grace", 1)
	m.refSync = &refsync.Syncer{Repo: repo}
	press(m, "i")
	press(m, "C")
	bob := sentMessage(t, repo, "bob", 1)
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
	recordInbox(t, m, assignedEntry(tk, "alex"), inbox.Entry{Key: "msg:x", Kind: inbox.Message, From: "sam", At: time.Now().UTC(), Text: "hi"})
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
	about := inbox.Entry{Key: "msg:about-it", Kind: inbox.Message, ID: tk.ID, From: "alex", At: time.Now().Add(-time.Minute).UTC(), Text: "see the branch"}
	recordInbox(t, m, assigned, about)

	press(m, "i")
	m.commsIdx = slices.IndexFunc(m.inboxEntries, func(e inbox.Entry) bool { return e.Kind == inbox.Assigned })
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

// Enter on a message opens the chat with its sender and removes nothing. The
// message's text is shown cleaned in the list.
func TestEnterOnAMessageOpensTheChatWithItsSender(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	recordInbox(t, m, inbox.Entry{
		Key:  "msg:test",
		Kind: inbox.Message,
		From: "grace",
		At:   time.Now().UTC(),
		Text: "look at\x1b[31m this\x07\nnow",
	})
	// The refs are set after the reload: this model has no outbox for one.
	repo := mailRepo(t)
	m.refSync = &refsync.Syncer{Repo: repo}
	for _, who := range []string{"bob", "grace"} {
		if err := inbox.Send(repo, inbox.Slug(m.me), inbox.Slug(who), inbox.Mail{At: time.Now().UTC(), From: who, Text: "hi from " + who}); err != nil {
			t.Fatal(err)
		}
	}
	press(m, "i")
	if out := stripANSI(m.render()); !strings.Contains(out, "look at this now") {
		t.Errorf("the message is not shown with its text cleaned:\n%s", out)
	}
	press(m, "enter")
	if len(m.inboxEntries) != 1 {
		t.Errorf("enter on a message left %d entries waiting, want 1", len(m.inboxEntries))
	}
	if m.commsTab != commsChat || m.chatPartners[m.chatIdx] != inbox.Slug("grace") {
		t.Errorf("enter on grace's message: tab %v, partner %d of %q, want the chat with grace", m.commsTab, m.chatIdx, m.chatPartners)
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
	i2 := strings.Index(out, "> yes, look at it")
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
		inbox.Message, inbox.GaveBack, inbox.Rejected, inbox.Assigned, inbox.Taken,
		inbox.NewMilestone, inbox.NewEpic, inbox.Roadmap, inbox.PRComment, inbox.PRMerged, inbox.PRClosed,
		inbox.PRAssigned, inbox.PRReview,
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
		inbox.Entry{Key: "msg:about-it", Kind: inbox.Message, ID: tk.ID, From: "alex", At: time.Now().UTC(), Text: "see the branch"})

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
	m.commsIdx = len(m.inboxEntries) - 1
	want := "▌ > " + ticket.Handle(tk.ID) + "  " + tk.Title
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

// The chat reads the refs under the slug of each of the reader's names, which
// is how jaira msg writes them, and shows a partner by name, not by slug.
func TestTheChatTabReadsTheSlugsTheWriterUses(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	m.refSync = &refsync.Syncer{Repo: repo}
	if err := inbox.Send(repo, inbox.Slug("ada"), inbox.Slug("grace"), inbox.Mail{At: time.Now().UTC(), From: "grace", Text: "hello from grace"}); err != nil {
		t.Fatal(err)
	}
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

// Enter on an entry whose ticket is not on the board shows a message. Dismissing
// it, or pressing esc in Comms, lands on the board, not back in Comms.
func TestEscAfterAMessageRaisedInCommsLandsOnTheBoard(t *testing.T) {
	m := newInboxModel(t, 120, 34)
	recordInbox(t, m, inbox.Entry{Key: "gone", Kind: inbox.Assigned, ID: "01M8MATJVWTNTWS8075FVX6N7V", Title: "Gone", From: "ada", At: time.Now().UTC()})
	m.openComms()
	press(m, "enter")
	if m.mode != modeMessage {
		t.Fatalf("enter on a missing ticket did not show a message: mode = %v", m.mode)
	}
	press(m, "esc")
	if m.mode != modeBoard {
		t.Errorf("esc after the message landed on %v, want the board", m.mode)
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
	if m.commsIdx != 0 {
		t.Errorf("j moved the cursor to %d", m.commsIdx)
	}
	pressKey(m, "down")
	if m.commsIdx != 1 {
		t.Fatalf("down left the cursor at %d, want 1", m.commsIdx)
	}
	press(m, "k")
	if m.commsIdx != 1 {
		t.Errorf("k moved the cursor to %d", m.commsIdx)
	}
	pressKey(m, "up")
	if m.commsIdx != 0 {
		t.Errorf("up left the cursor at %d, want 0", m.commsIdx)
	}
	if out := stripANSI(m.render()); strings.Contains(out, "j k") {
		t.Errorf("the hints still offer j k:\n%s", out)
	}
}

// The list is in sections by kind, each under its heading and count: what asks
// something of the reader first, the rest below it, dimmed. Each row starts with
// its kind's marker, and one not seen before says new.
func TestTheNotificationListIsInSectionsByKind(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	now := time.Now().UTC()
	recordInbox(t, m,
		inbox.Entry{Key: "ms", Kind: inbox.NewMilestone, Title: "q4-release", From: "alex", At: now},
		inbox.Entry{Key: "tk", Kind: inbox.Taken, ID: tk.ID, Title: "taken title", From: "alex", At: now.Add(-time.Minute)},
		inbox.Entry{Key: "gb", Kind: inbox.GaveBack, ID: tk.ID, Title: "given back title", From: "alex", At: now.Add(-2 * time.Hour)},
		inbox.Entry{Key: "as", Kind: inbox.Assigned, ID: tk.ID, Title: "assigned title", From: "alex", At: now.Add(-3 * time.Hour)},
		inbox.Entry{Key: "msg:1", Kind: inbox.Message, From: "alex", Text: "hello there", At: now.Add(-3 * 24 * time.Hour)},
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
		"HANDED TO YOU  2", "< " + h + "  given back title", "2h", "> " + h + "  assigned title", "3h",
		"CHAT MESSAGES  1", "@ alex  hello there", "new 3d",
		"TAKEN OVER  1", "~ " + h + "  taken title", "new 1m",
		"MILESTONES AND EPICS  1", "+ new milestone  q4-release", "new 0m",
	}
	at := -1
	for _, w := range order {
		i := strings.Index(out, w)
		if i <= at {
			t.Fatalf("%q is missing or out of order:\n%s", w, out)
		}
		at = i
	}
	if strings.Contains(out, "new 3h") || strings.Contains(out, "new 2h") {
		t.Errorf("an entry seen before, or the selected one, still says new:\n%s", out)
	}
	dim, _, _ := strings.Cut(styMeta.Render("x"), "x")
	for _, l := range strings.Split(m.renderNotifications(20), "\n") {
		for _, w := range []string{"~ " + h, "TAKEN OVER"} {
			if strings.Contains(l, w) && !strings.HasPrefix(l, dim) {
				t.Errorf("%q asks nothing and is not dimmed: %q", w, l)
			}
		}
		if strings.Contains(l, "hello there") && strings.HasPrefix(l, dim) && dim != "" {
			t.Errorf("a row that asks something is dimmed: %q", l)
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
// writing, and enter sends through inbox.Send, as jaira msg does. An empty line
// is not sent. esc steps back out: writing, the conversation, then Comms.
func TestTheChatSendsAReplyAndEscStepsBackOut(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 120, 35)
	repo := mailRepo(t)
	m.refSync = &refsync.Syncer{Repo: repo}
	if err := inbox.Send(repo, inbox.Slug("ada"), inbox.Slug("grace"), inbox.Mail{At: time.Now().Add(-time.Minute).UTC(), From: "grace", Text: "hello from grace"}); err != nil {
		t.Fatal(err)
	}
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
	if m.chatInput != "thanks, I look at qxmNC now" || m.mode != modeComms || m.commsTab != commsChat {
		t.Fatalf("typed keys were taken as commands: input %q, mode %v, tab %v", m.chatInput, m.mode, m.commsTab)
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "> thanks, I look at qxmNC now_") {
		t.Errorf("the line being written is not shown:\n%s", out)
	}
	cmd := press(m, "enter")
	if cmd == nil {
		t.Fatalf("enter with text sent nothing")
	}
	m.Update(cmd())
	got, err := inbox.Chat(repo, []string{inbox.Slug("grace")}, inbox.Slug("ada"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].Text != "thanks, I look at qxmNC now" || got[1].Out || got[1].From != "ada" {
		t.Fatalf("grace's side of the conversation: %+v, want the reply from ada", got)
	}
	if m.chatInput != "" || len(m.chatLines) != 2 || !m.chatLines[1].Out {
		t.Errorf("after the send: input %q, lines %+v; want an empty line and the reply shown", m.chatInput, m.chatLines)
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
	m.chatPartners, m.chatInput = []string{inbox.Slug("grace")}, "hello"
	m.chatSending = true
	m.Update(chatSentMsg{err: fmt.Errorf("no remote\x1b[31m")})
	if m.chatInput != "hello" || m.chatSending || !strings.Contains(m.chatStatus, "not sent: no remote") || strings.Contains(m.chatStatus, "\x1b") {
		t.Errorf("after a failed send: input %q sending %v status %q", m.chatInput, m.chatSending, m.chatStatus)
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
		m.chatPartners = []string{inbox.Slug("grace")}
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

// withPeople makes content the people list the board shows names by.
func withPeople(t *testing.T, content string) {
	t.Helper()
	before := boardPeople.Load()
	boardPeople.Store(people.Parse([]byte(content)))
	t.Cleanup(func() { boardPeople.Store(before) })
}

// openChat opens the Chat tab with these commits of the last 30 days.
func openChat(t *testing.T, m *Model, authors ...gitrepo.Author) {
	t.Helper()
	press(m, "i")
	press(m, "C")
	m.Update(chatAuthorsMsg{root: m.store.Root, authors: authors})
}

// chatNamesShown is the people of the Chat tab in order.
func chatNamesShown(m *Model) []string {
	var out []string
	for _, p := range m.chatPartners {
		out = append(out, m.chatName(p))
	}
	return out
}

// The Chat tab lists everybody the board has messages with, then everybody
// active, each under their people-list name and once whatever name a ticket, a
// commit or a message carries; the reader and bots are not in it.
func TestTheChatListsEverybodyActiveOnce(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	withPeople(t, "Sascha: alexander, sascha@example.test\nada: ada-laptop\n")
	focusBacklog(t, m, "Rate limit the login endpoint").Assignee = "Alexander"
	repo := mailRepo(t)
	m.refSync = &refsync.Syncer{Repo: repo}
	sentMessage(t, repo, "zoe", 1)
	openChat(t, m,
		gitrepo.Author{Name: "Mia Müller", Email: "mia@example.test"},
		gitrepo.Author{Name: "Alexander", Email: "1+a@users.noreply.github.com"},
		gitrepo.Author{Name: "Alex Web", Email: "1+a@users.noreply.github.com"},
		gitrepo.Author{Name: "ada-laptop", Email: "x@example.test"},
		gitrepo.Author{Name: "github-actions", Email: "41898282+github-actions[bot]@users.noreply.github.com"},
		gitrepo.Author{Name: "ZOE", Email: "zoe@example.test"},
	)
	want := []string{"ZOE", "berk", "Mia Müller", "Sascha"}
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
	recordInbox(t, m, sentMessage(t, repo, "alsa", 1), sentMessage(t, repo, "alexander", 2), sentMessage(t, repo, "aaron", 1))
	m.refSync = &refsync.Syncer{Repo: repo}
	openChat(t, m)
	if out := stripANSI(m.render()); !strings.Contains(out, "Sascha  2 new") {
		t.Errorf("Sascha's two messages are not counted at one name:\n%s", out)
	}
	pressKey(m, "down")
	if m.chatPartner() != inbox.Slug("Sascha") || len(m.chatLines) != 2 || m.chatLines[0].Text != "message 1 from alsa" {
		t.Fatalf("on %s with %+v, want both messages of Sascha in order", m.chatPartner(), m.chatLines)
	}
	wantCounts(t, m, "on Sascha", 0, 0)
	press(m, "enter")
	press(m, "enter")
	typeText(m, "hi")
	m.Update(press(m, "enter")())
	if got, err := inbox.Chat(repo, []string{inbox.Slug("Sascha")}, inbox.Slug("ada")); err != nil || len(got) != 1 {
		t.Errorf("Sascha's inbox: %+v, %v, want the answer", got, err)
	}
	if len(m.chatLines) != 3 {
		t.Errorf("%d messages after the answer, want 3", len(m.chatLines))
	}
}

// A person without any message can be chosen and written to, and the first
// message arrives.
func TestTheFirstMessageGoesOutFromTheChat(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	m.refSync = &refsync.Syncer{Repo: repo}
	openChat(t, m, gitrepo.Author{Name: "Grace Hopper", Email: "grace@example.test"})
	pressKey(m, "down")
	if out := stripANSI(m.render()); !strings.Contains(out, "▌ Grace Hopper") || !strings.Contains(out, "No messages with this person yet.") {
		t.Fatalf("grace cannot be chosen:\n%s", out)
	}
	press(m, "enter")
	press(m, "enter")
	typeText(m, "welcome")
	m.Update(press(m, "enter")())
	got, err := inbox.Chat(repo, []string{inbox.Slug("Grace Hopper")}, inbox.Slug("ada"))
	if err != nil || len(got) != 1 || got[0].Text != "welcome" || got[0].From != "ada" {
		t.Fatalf("grace's inbox: %+v, %v, want the message", got, err)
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
	repo := mailRepo(t)
	m.refSync = &refsync.Syncer{Repo: repo}
	openChat(t, m)
	if _, err := inbox.Record(m.store.RepoStateDir(), sentMessage(t, repo, "aaron", 1)); err != nil {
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
	recordInbox(t, m, sentMessage(t, repo, strings.Repeat("long", 20), 1), sentMessage(t, repo, "bob", 1))
	m.refSync = &refsync.Syncer{Repo: repo}
	openChat(t, m)
	if m.unreadFrom(inbox.Slug("bob")) != 0 {
		t.Error("bob's conversation has no room beside the long name")
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "…  1 new") {
		t.Errorf("the long name lost its count:\n%s", out)
	}
}

// The git history is read when Comms opens, off the key: neither the start of
// the board nor a reload reads it.
func TestTheHistoryIsReadWhenCommsOpens(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	if m.chatAuthors != nil {
		t.Errorf("the board read the authors before Comms opened: %v", m.chatAuthors)
	}
	cmd := press(m, "i")
	if cmd == nil {
		t.Fatal("opening Comms reads nothing")
	}
	if msg, ok := cmd().(chatAuthorsMsg); !ok || msg.root != m.store.Root {
		t.Errorf("opening Comms returned %+v, want the authors of this board", msg)
	}
	m.Update(chatAuthorsMsg{root: "another board", authors: []gitrepo.Author{{Name: "eve"}}})
	if m.chatAuthors != nil {
		t.Errorf("the authors of another board were taken: %v", m.chatAuthors)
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
	m.refSync = &refsync.Syncer{Repo: repo}
	sentMessage(t, repo, "Alex Web", 1)
	openChat(t, m, gitrepo.Author{Name: "alexander", Email: "1+a@users.noreply.github.com"}, gitrepo.Author{Name: "Alex Web", Email: "1+a@users.noreply.github.com"})
	press(m, "enter")
	press(m, "enter")
	typeText(m, "hi")
	m.Update(press(m, "enter")())
	if got, err := inbox.Chat(repo, []string{inbox.Slug("Alex Web")}, inbox.Slug("ada")); err != nil || len(got) != 2 {
		t.Errorf("Alex Web's inbox: %+v, %v, want the answer", got, err)
	}
}

// Under the reader's own git email an unknown name is the reader, and a listed
// person is themselves: a container may give one email to everybody.
func TestTheReadersEmailHidesNoListedPerson(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	withPeople(t, "")
	m.refSync = &refsync.Syncer{Repo: mailRepo(t)}
	m.myAliases = append(m.myAliases, "dev@container.test")
	openChat(t, m, gitrepo.Author{Name: "alexander", Email: "dev@container.test"}, gitrepo.Author{Name: "my old name", Email: "dev@container.test"})
	// The list may learn of them while the tab is open.
	boardPeople.Store(people.Parse([]byte("Sascha: alexander\n")))
	m.loadInbox()
	if got := chatNamesShown(m); !slices.Contains(got, "Sascha") || slices.Contains(got, "my old name") {
		t.Errorf("the chat lists %q, want Sascha and not the reader's other name", got)
	}
}
