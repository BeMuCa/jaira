package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/ticket"
)

// m on a notification opens the ticket it names, whatever section it is in and
// wherever the ticket is named, and esc comes back to the same entry.
func TestMOpensTheTicketANotificationNames(t *testing.T) {
	at := time.Now().UTC()
	for name, entry := range map[string]func(id, h string) inbox.Entry{
		"its own":      func(id, h string) inbox.Entry { return inbox.Entry{Kind: inbox.Taken, ID: id, Title: "t"} },
		"in the text":  func(id, h string) inbox.Entry { return inbox.Entry{Kind: inbox.PRComment, Text: "see " + h + "."} },
		"in the title": func(id, h string) inbox.Entry { return inbox.Entry{Kind: inbox.PRMerged, Title: "fix(" + h + "): t"} },
		"in the branch": func(id, h string) inbox.Entry {
			return inbox.Entry{Kind: inbox.PRClosed, Branch: "feat/" + strings.ToLower(h)}
		},
		"twice, with @": func(id, h string) inbox.Entry { return inbox.Entry{Kind: inbox.Mentioned, Text: "@" + h + " @" + h} },
		"its whole ID":  func(id, h string) inbox.Entry { return inbox.Entry{Kind: inbox.Rejected, Text: id} },
		"by a worker":   func(id, h string) inbox.Entry { return inbox.Entry{Kind: inbox.WorkerNews, ID: h, Text: "done"} },
		"beside kana": func(id, h string) inbox.Entry {
			return inbox.Entry{Kind: inbox.PRComment, Text: "チケット" + h + "を確認"}
		},
		"not proven": func(id, h string) inbox.Entry { return inbox.Entry{Kind: inbox.Forged, Text: "about " + h} },
	} {
		t.Run(name, func(t *testing.T) {
			m := newInboxModel(t, 120, 35)
			id := m.allTickets[0].ID
			e := entry(id, ticket.Handle(id))
			e.Key, e.At = "a", at
			recordInbox(t, m, inbox.Entry{Key: "first", Kind: inbox.NewEpic, Title: "x", At: at.Add(time.Minute)}, e)
			press(m, "i")
			m.commsIdx = m.noteIndex("a")
			press(m, "m")
			if m.mode != modeDetail || m.detail == nil || m.detail.ID != id {
				t.Fatalf("m: mode %v, want the ticket open; %q", m.mode, m.answerStatus)
			}
			press(m, "esc")
			if got, _ := m.selectedEntry(); m.mode != modeComms || got.Key != "a" {
				t.Errorf("esc: mode %v on %q, want the same entry", m.mode, got.Key)
			}
		})
	}
}

// A question from a chat keeps enter for the answer, and m opens the tickets named
// in it or its options, from a list when there are several.
func TestMOnAChatQuestionListsItsTickets(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	a, b := m.allTickets[0], m.allTickets[1]
	q := question.Question{Text: "Which first?\n" + ticket.Handle(a.ID) + " is small", Options: []string{ticket.Handle(b.ID) + " (Recommended)", "NOSUCH"}}
	m.noteOpen, m.noteShown = map[string]bool{}, map[string]bool{}
	m.inboxEntries = []inbox.Entry{{Key: "chat_question:x", Kind: inbox.ChatQuestion, Title: q.Head(), Text: q.Body(), Chat: &q, At: time.Now()}}
	m.mode, m.returnTo = modeComms, modeBoard
	m.layNotes()
	m.commsIdx = 1
	press(m, "m")
	out := stripANSI(m.render())
	if len(m.chatRefs) != 2 || !strings.Contains(out, "open which?") || !strings.Contains(out, ticket.Handle(b.ID)+"  "+b.Title[:10]) || !strings.Contains(out, "enter open") {
		t.Fatalf("%d tickets to choose from, want 2:\n%s", len(m.chatRefs), out)
	}
	press(m, "esc")
	if m.chatRefs != nil || m.mode != modeComms {
		t.Fatalf("esc on the list: %v, mode %v", m.chatRefs, m.mode)
	}
	press(m, "m")
	pressKey(m, "down")
	press(m, "enter")
	if m.mode != modeDetail || m.detail.ID != b.ID {
		t.Fatalf("enter on the second: mode %v", m.mode)
	}
	press(m, "esc")
	if e, _ := m.selectedEntry(); m.mode != modeComms || e.Key != "chat_question:x" {
		t.Errorf("esc: mode %v on %q", m.mode, e.Key)
	}
}

// The list of the tickets scrolls with the choice where it is longer than the window.
func TestTheChosenTicketIsInViewInALowWindow(t *testing.T) {
	m := newInboxModel(t, 100, 14)
	var text []string
	for _, tk := range m.allTickets {
		text = append(text, ticket.Handle(tk.ID))
	}
	recordInbox(t, m, inbox.Entry{Key: "a", Kind: inbox.PRComment, Text: strings.Join(text, " "), At: time.Now()})
	press(m, "i")
	press(m, "m")
	for range m.chatRefs {
		if out, want := stripANSI(m.render()), "▌ "+m.chatRefs[m.chatRefIdx].Label[:12]; !strings.Contains(out, want) {
			t.Errorf("%q is not in view:\n%s", want, out)
		}
		pressKey(m, "down")
	}
	if len(m.chatRefs) != len(text) {
		t.Errorf("%d tickets to choose from, want %d", len(m.chatRefs), len(text))
	}
}

// A ticket off the board opens to be read or the footer says where it is, and a
// notification that names none says so.
func TestMOnTicketsOffTheBoard(t *testing.T) {
	m := newInboxModel(t, 150, 35)
	at := time.Now().UTC()
	archived, rejected := m.allTickets[0], m.allTickets[1]
	logged := fileIntoLogbook(t, m.store, "Filed yesterday", 1)
	old := fileIntoLogbook(t, m.store, "Filed long ago", 60)
	if _, err := m.store.Archive(archived.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := m.store.Reject(rejected.ID, ticket.RejectWontfix, "no", "", at); err != nil {
		t.Fatal(err)
	}
	entry := func(id string) inbox.Entry {
		return inbox.Entry{Key: id, Kind: inbox.PRComment, Title: "t", Text: ticket.Handle(id), At: at}
	}
	recordInbox(t, m, entry(archived.ID), entry(rejected.ID), entry(logged), entry(old), inbox.Entry{Key: "none", Kind: inbox.PRComment, Title: "nothing here", At: at})
	press(m, "i")
	on := func(key string) string {
		t.Helper()
		m.commsIdx = m.noteIndex(key)
		press(m, "m")
		return stripANSI(m.render())
	}
	for id, where := range map[string]string{archived.ID: "in the archive", rejected.ID: "in the archive", old: "in the logbook"} {
		h := ticket.Handle(id)
		if out := on(id); m.mode != modeComms || !strings.Contains(out, h+" is "+where+": 'jaira show "+h+"' reads it") {
			t.Errorf("a ticket %s: mode %v\n%s", where, m.mode, out)
		}
	}
	if out := on("none"); !strings.Contains(out, "names no ticket") {
		t.Errorf("a notification without a ticket says nothing:\n%s", out)
	}
	on(logged)
	if m.mode != modeDetail || !m.isLogged(m.detail) {
		t.Fatalf("a ticket in the logbook: mode %v, want it open to be read", m.mode)
	}
	press(m, "e")
	if m.mode == modeEdit {
		t.Error("a ticket in the logbook can be edited")
	}
}

// Beside a filed ticket an old file of it may still lie on the board. The filed one
// is the ticket: m and enter never open the old one, which could be edited.
func TestMDoesNotOpenAFileLeftBehind(t *testing.T) {
	for _, ago := range []int{1, 60} {
		for _, key := range []string{"m", "enter"} {
			m := newInboxModel(t, 150, 35)
			id := fileIntoLogbook(t, m.store, "Filed", ago)
			_, filed, err := m.store.LoadAnywhere(id)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filed)
			if err != nil {
				t.Fatal(err)
			}
			stamped := func(status, at string) []byte {
				return []byte(strings.Replace(string(raw), "status: done", "status: "+status+"\nupdated-at: "+at, 1))
			}
			if err := os.WriteFile(filed, stamped("done", "2026-02-01T10:00:00Z"), 0o644); err != nil {
				t.Fatal(err)
			}
			old := stamped("review", "2026-01-01T10:00:00Z")
			if err := os.WriteFile(filepath.Join(m.store.TicketsDir(), filepath.Base(filed)), old, 0o644); err != nil {
				t.Fatal(err)
			}
			recordInbox(t, m, inbox.Entry{Key: "a", Kind: inbox.PRComment, ID: id, Title: "t", At: time.Now()})
			press(m, "i")
			m.commsIdx = m.noteIndex("a")
			press(m, key)
			if m.mode == modeDetail && (!m.isLogged(m.detail) || m.detail.Status != "done") {
				t.Errorf("%s, filed %d days ago: the file left behind is open, in %s", key, ago, m.detail.Status)
			}
			if ago == 60 && !strings.Contains(m.answerStatus, "in the logbook") || ago == 1 && m.mode != modeDetail {
				t.Errorf("%s, filed %d days ago: mode %v, %q", key, ago, m.mode, m.answerStatus)
			}
		}
	}
}

// The footer says where the ticket is now, not where the last reload saw it.
func TestMSaysWhereATicketIsNow(t *testing.T) {
	for _, key := range []string{"m", "enter"} {
		m := newInboxModel(t, 150, 35)
		tk := m.allTickets[0]
		recordInbox(t, m, inbox.Entry{Key: "a", Kind: inbox.PRComment, ID: tk.ID, Title: "t", At: time.Now()})
		press(m, "i")
		m.commsIdx = m.noteIndex("a")
		m.linkIndex()
		if _, err := m.store.Archive(tk.ID); err != nil {
			t.Fatal(err)
		}
		press(m, key)
		if m.mode != modeComms || !strings.Contains(m.answerStatus, "is in the archive") {
			t.Errorf("%s: mode %v, %q", key, m.mode, m.answerStatus)
		}
	}
}

// A ticket nobody pulled here has no file, only its ref: it opens all the same.
func TestMOpensATicketThatIsOnlyOnItsRef(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	bare := filepath.Join(root, "board.git")
	run(t, root, "git", "init", "--bare", "--quiet", bare)
	ada, adaSync := refClone(t, root, bare, "ada")
	id := createTicket(t, ada, "far away", "backlog", "")
	if _, err := adaSync.Flush(); err != nil {
		t.Fatal(err)
	}
	bob, bobSync := refClone(t, root, bare, "bob")
	if _, err := bobSync.Incoming(); err != nil {
		t.Fatal(err)
	}
	m, err := New(bob)
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 120, 35
	recordInbox(t, m, inbox.Entry{Key: "a", Kind: inbox.PRComment, Title: "t", Text: "see " + ticket.Handle(id), At: time.Now()})
	press(m, "i")
	m.commsIdx = m.noteIndex("a")
	press(m, "m")
	if m.mode != modeDetail || m.detail.ID != id || !m.detail.RefOnly {
		t.Fatalf("mode %v, %q", m.mode, m.answerStatus)
	}
	press(m, "esc")
	if e, _ := m.selectedEntry(); m.mode != modeComms || e.Key != "a" {
		t.Errorf("esc: mode %v on %q", m.mode, e.Key)
	}
}
