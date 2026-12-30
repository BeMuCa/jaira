package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

const noMailbox = "You have no mailbox on this board."

// graceWrites is ada's board, whose people list has grace with a mailbox, as a fetch
// leaves it.
func graceWrites(t *testing.T, w, h int) (*Model, *inbox.Box) {
	t.Helper()
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, w, h)
	withPeople(t, "")
	repo := mailRepo(t)
	m.refSync = mailSync(m, repo)
	grace := mailOf(t, repo, "grace")
	publishKeys(t, grace)
	fetched(t, m)
	return m, grace
}

// fetched is what a fetch of the board brings: messages and the people list.
func fetched(t *testing.T, m *Model) {
	t.Helper()
	box := m.refSync.Mail()
	if err := box.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	if _, err := box.PublishKey(); err != nil {
		t.Fatal(err)
	}
	got, err := box.Receive()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := inbox.Record(m.store.RepoStateDir(), slices.DeleteFunc(got.Entries, func(e inbox.Entry) bool { return e.Kind != inbox.Message })...); err != nil {
		t.Fatal(err)
	}
	l, err := people.Load(box.Repo)
	if err != nil {
		t.Fatal(err)
	}
	boardPeople.Store(l)
	m.loadInbox()
}

func words(s string) string { return strings.Join(strings.Fields(stripANSI(s)), " ") }

// Without a mailbox the Chat tab lists nobody, says what one is and creates it on o.
// No fetch before that creates it. The key is on screen in a small window too.
func TestTheChatTabOffersAMailbox(t *testing.T) {
	for _, size := range [][2]int{{150, 40}, {60, 20}} {
		m, grace := graceWrites(t, size[0], size[1])
		openChat(t, m)
		out := words(m.renderComms())
		for _, want := range []string{noMailbox, "Press o to create it.", "o create my mailbox"} {
			if !strings.Contains(out, want) {
				t.Errorf("%v: %q is not on screen:\n%s", size, want, stripANSI(m.render()))
			}
		}
		if size[1] == 40 && !strings.Contains(out, words(inbox.MailboxUse)) {
			t.Errorf("what a mailbox is good for is not on screen:\n%s", stripANSI(m.render()))
		}
		if len(m.chatPartners) > 0 {
			t.Errorf("%q are listed", chatNamesShown(m))
		}
		cmd := press(m, "o")
		if cmd == nil || press(m, "o") != nil {
			t.Fatal("o must create the mailbox once")
		}
		m.Update(cmd())
		if got := chatNamesShown(m); !slices.Equal(got, []string{"grace"}) || m.chatStatus != "your mailbox is on" {
			t.Fatalf("after o: %q, %q", got, m.chatStatus)
		}
		if press(m, "o") != nil {
			t.Error("o does something with the mailbox on")
		}
		if err := grace.Repo.Fetch(); err != nil {
			t.Fatal(err)
		}
		sendTo(t, grace, "ada", "welcome")
	}
}

// Notifications are listed for a reader without a mailbox.
func TestNotificationsNeedNoMailbox(t *testing.T) {
	m, _ := graceWrites(t, 150, 40)
	if _, err := inbox.Record(m.store.RepoStateDir(), takenEntry("fresh", 9)); err != nil {
		t.Fatal(err)
	}
	m.loadInbox()
	press(m, "i")
	if !strings.Contains(noteIDs(m), "fresh") || m.mailbox != inbox.NoMailbox {
		t.Errorf("listed are %s, mailbox %s", noteIDs(m), m.mailbox)
	}
	if l, _ := people.Load(m.refSync.Repo); l.Find("ada") != nil {
		t.Errorf("a mailbox was made: %+v", l.Find("ada"))
	}
}

// Who had a key on the list before mailboxes were asked for goes on as before: their
// people and their unread message are there, and nothing is asked.
func TestAnOldKeyIsAMailbox(t *testing.T) {
	m, grace := graceWrites(t, 150, 40)
	publishKeys(t, m.refSync.Mail())
	if err := grace.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	sendTo(t, grace, "ada", "sent before the update")
	fetched(t, m)
	press(m, "i")
	wantCounts(t, m, "before the chat is open", 0, 1)
	press(m, "C")
	if out := words(m.renderComms()); !strings.Contains(out, "sent before the update") || strings.Contains(out, noMailbox) {
		t.Errorf("the chat:\n%s", stripANSI(m.render()))
	}
}

// With the mailbox off the conversations stay readable and nobody new is listed. A
// line that is typed all the same is not sent and not lost, and o switches it on.
func TestTheChatWithTheMailboxOff(t *testing.T) {
	m, grace := graceWrites(t, 150, 40)
	publishKeys(t, m.refSync.Mail(), mailOf(t, m.refSync.Repo, "bob"))
	if err := grace.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	sendTo(t, grace, "ada", "an old message")
	if err := m.refSync.Mail().CloseMailbox(); err != nil {
		t.Fatal(err)
	}
	fetched(t, m)
	openChat(t, m)
	if got := chatNamesShown(m); !slices.Equal(got, []string{"grace"}) {
		t.Errorf("listed are %q, want only who there are messages with", got)
	}
	if out := words(m.renderComms()); !strings.Contains(out, "an old message") || !strings.Contains(out, "your mailbox is off") || !strings.Contains(out, "o switch my mailbox on") {
		t.Errorf("the chat:\n%s", stripANSI(m.render()))
	}
	answer(t, m)
	if !strings.HasPrefix(m.chatStatus, "not sent: ") || m.chatInput() != "welcome" {
		t.Errorf("%q, and the line is %q", m.chatStatus, m.chatInput())
	}
	press(m, "esc")
	press(m, "esc")
	cmd := press(m, "o")
	if cmd == nil {
		t.Fatal("o does nothing")
	}
	m.Update(cmd())
	if got := chatNamesShown(m); !slices.Equal(got, []string{"grace", "bob"}) {
		t.Errorf("listed are %q", got)
	}
}

// What stops the mailbox is said, on the board too when Comms was closed meanwhile,
// and without a remote the yes waits.
func TestAMailboxThatCannotBeCreatedNow(t *testing.T) {
	m, _ := graceWrites(t, 150, 40)
	bare := filepath.Join(filepath.Dir(m.refSync.Repo.Dir), "board.git")
	if err := os.WriteFile(filepath.Join(bare, "hooks", "pre-receive"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	openChat(t, m)
	cmd := press(m, "o")
	press(m, "esc")
	m.Update(cmd())
	if !strings.Contains(m.flashMsg, "no mailbox created: ") {
		t.Errorf("the board says %q", m.flashMsg)
	}
	if err := os.Rename(bare, bare+".away"); err != nil {
		t.Fatal(err)
	}
	openChat(t, m)
	m.Update(press(m, "o")())
	if out := words(m.renderComms()); m.mailbox != inbox.MailboxWanted || !strings.Contains(out, "is created with the first fetch that can") || strings.Contains(out, "o create") {
		t.Errorf("mailbox %s:\n%s", m.mailbox, stripANSI(m.render()))
	}
}

// A mailbox being created on one board does not keep o from working on another, and its
// answer changes nothing there.
func TestCreatingAMailboxIsPerBoard(t *testing.T) {
	m, _ := graceWrites(t, 150, 40)
	openChat(t, m)
	cmd := press(m, "o")
	if cmd == nil || !m.mailboxBusy {
		t.Fatal("o does nothing")
	}
	other, err := ticket.At(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Init(); err != nil {
		t.Fatal(err)
	}
	m.switchBoard(other.Root)
	if m.mailboxBusy {
		t.Error("the new board waits for the mailbox of the old one")
	}
	m.mailboxBusy = true
	m.Update(cmd())
	if !m.mailboxBusy || m.mailbox == inbox.MailboxOn {
		t.Error("the answer of the old board was taken for the new one")
	}
}
