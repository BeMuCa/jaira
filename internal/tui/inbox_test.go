package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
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

func TestInboxBannerAndCardMarkerShowWhatWaits(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	if out := stripANSI(m.render()); strings.Contains(out, "new for you") || strings.Contains(out, "✉ new") {
		t.Fatalf("an empty inbox shows a banner or a marker:\n%s", out)
	}

	recordInbox(t, m, assignedEntry(tk, "alex"))
	out := stripANSI(m.render())
	if !strings.Contains(out, "✉ 1 new for you") || !strings.Contains(out, "alex") || !strings.Contains(out, "i open") {
		t.Errorf("banner missing or without the sender and the key:\n%s", out)
	}
	if !strings.Contains(out, "✉ new") {
		t.Errorf("the card of the assigned ticket has no ✉ marker:\n%s", out)
	}
}

func TestIOpensTheInboxAndXAcksTheRow(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"))

	press(m, "i")
	if m.mode != modeInbox {
		t.Fatalf("i left the mode at %v, want the inbox list", m.mode)
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "Rate limit the login endpoint") {
		t.Errorf("the inbox list does not show the ticket:\n%s", out)
	}

	press(m, "x")
	if len(m.inboxRows) != 0 {
		t.Fatalf("x left %d rows waiting", len(m.inboxRows))
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "Nothing waiting for you") {
		t.Errorf("the emptied list does not say so:\n%s", out)
	}
	press(m, "esc")
	if m.mode != modeBoard {
		t.Errorf("esc left the mode at %v, want the board", m.mode)
	}
	if out := stripANSI(m.render()); strings.Contains(out, "new for you") {
		t.Errorf("the banner stays after x acked the only row:\n%s", out)
	}
}

func TestEnterOnATicketRowOpensItAndAcksIt(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"))

	press(m, "i")
	press(m, "enter")
	if m.mode != modeDetail || m.detail == nil || m.detail.ID != tk.ID {
		t.Fatalf("enter on the row: mode %v, detail %v; want the ticket's detail", m.mode, m.detail)
	}
	if len(m.inboxRows) != 0 {
		t.Errorf("opening the ticket from the list left %d rows waiting", len(m.inboxRows))
	}
}

func TestOpeningATicketsDetailAcksItsEntries(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"))

	focusBacklog(t, m, "Rate limit the login endpoint")
	press(m, "enter")
	if m.mode != modeDetail {
		t.Fatalf("enter on the card: mode %v, want the detail", m.mode)
	}
	if len(m.inboxRows) != 0 {
		t.Errorf("the detail is open and %d rows still wait", len(m.inboxRows))
	}
	if out := stripANSI(m.render()); strings.Contains(out, "new for you") {
		t.Errorf("the banner stays after the ticket was opened:\n%s", out)
	}
}

func TestEnterOnAMessageShowsItsTextCleanedAndAcksIt(t *testing.T) {
	m := newTestModel(t, 150, 40)
	recordInbox(t, m, inbox.Entry{
		Key:  "msg:test",
		Kind: inbox.Message,
		From: "alex",
		At:   time.Now().UTC(),
		Text: "look at\x1b[31m this\x07\nnow",
	})

	press(m, "i")
	press(m, "enter")
	if m.mode != modeMessage {
		t.Fatalf("enter on a message: mode %v, want the message shown", m.mode)
	}
	if !strings.Contains(m.message, "look at this now") || strings.ContainsAny(m.message, "\x1b\x07") {
		t.Errorf("message shown as %q, want its text with escapes and control characters cleaned", m.message)
	}
	if len(m.inboxRows) != 0 {
		t.Errorf("reading the message left %d rows waiting", len(m.inboxRows))
	}
}

func TestIOnAnEmptyInboxSaysSo(t *testing.T) {
	m := newTestModel(t, 150, 40)
	press(m, "i")
	if m.mode != modeMessage || !strings.Contains(m.message, "Nothing waiting for you") {
		t.Errorf("i with nothing waiting: mode %v, message %q", m.mode, m.message)
	}
}

func TestHelpListsTheInboxKey(t *testing.T) {
	m := newTestModel(t, 150, 60)
	if out := stripANSI(m.renderHelp()); !strings.Contains(out, "your inbox") {
		t.Errorf("the help screen does not list i for the inbox:\n%s", out)
	}
}

func TestOpeningATicketsDetailLeavesItsMessagesWaiting(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m,
		assignedEntry(tk, "alex"),
		inbox.Entry{Key: "msg:about-it", Kind: inbox.Message, ID: tk.ID, From: "alex", At: time.Now().UTC(), Text: "see the branch"})

	focusBacklog(t, m, "Rate limit the login endpoint")
	press(m, "enter")
	if m.mode != modeDetail {
		t.Fatalf("enter on the card: mode %v, want the detail", m.mode)
	}
	if len(m.inboxRows) != 1 || m.inboxRows[0].Kind != inbox.Message {
		t.Errorf("rows after opening the ticket: %+v, want only the message about it", m.inboxRows)
	}
}
