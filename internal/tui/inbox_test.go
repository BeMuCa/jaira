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

func TestTheCommsBlockCountsUnseenAndTurnsAccentWhenThereIsOne(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	if out := stripANSI(m.render()); !strings.Contains(out, "✉ 0") {
		t.Fatalf("an empty inbox: no dim ✉ 0 block in the head:\n%s", out)
	}
	if m.commsBlock() != styMeta.Render("✉ 0") {
		t.Errorf("an empty inbox: the block is not dim")
	}

	recordInbox(t, m, assignedEntry(tk, "alex"))
	out := stripANSI(m.render())
	if !strings.Contains(out, "✉ 1") {
		t.Errorf("one unseen entry: no ✉ 1 block in the head:\n%s", out)
	}
	if m.commsBlock() != styAsks.Render("✉ 1") {
		t.Errorf("one unseen entry: the block is not in the accent colour")
	}
}

func TestTheBannerAndTheIKeyAreGone(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"))
	if out := stripANSI(m.render()); strings.Contains(out, "new for you") || strings.Contains(out, "i open") {
		t.Errorf("the board still draws the inbox banner:\n%s", out)
	}
	press(m, "i")
	if m.mode != modeBoard {
		t.Errorf("i moved the board to mode %v, want it to do nothing", m.mode)
	}
	if out := stripANSI(m.renderHelp()); strings.Contains(out, "your inbox") {
		t.Errorf("the help screen still lists the i key:\n%s", out)
	}
}

func TestTheCardOfAWaitingTicketKeepsItsMark(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	if out := stripANSI(m.render()); strings.Contains(out, "✉ new") {
		t.Fatalf("an empty inbox shows a card marker:\n%s", out)
	}
	recordInbox(t, m, assignedEntry(tk, "alex"))
	if out := stripANSI(m.render()); !strings.Contains(out, "✉ new") {
		t.Errorf("the card of the assigned ticket has no ✉ marker:\n%s", out)
	}
}

func TestBOpensCommsAndNAndCSwitchTabs(t *testing.T) {
	m := newTestModel(t, 150, 40)
	press(m, "B")
	if m.mode != modeComms {
		t.Fatalf("B left the mode at %v, want Comms", m.mode)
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

func TestBOnAnEmptyInboxSaysSo(t *testing.T) {
	m := newTestModel(t, 150, 40)
	press(m, "B")
	if out := stripANSI(m.render()); !strings.Contains(out, "Nothing waiting for you") {
		t.Errorf("Comms with nothing waiting does not say so:\n%s", out)
	}
}

func TestTheNotificationListIsNewestFirst(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	older := assignedEntry(tk, "alex")
	older.Key, older.At = "assigned:older", time.Now().Add(-time.Hour)
	newer := assignedEntry(tk, "sam")
	newer.Key = "assigned:newer"
	recordInbox(t, m, older, newer)

	press(m, "B")
	if len(m.inboxEntries) != 2 || m.inboxEntries[0].Key != "assigned:newer" {
		t.Fatalf("list order: %+v, want the newest entry first", m.inboxEntries)
	}
	out := stripANSI(m.render())
	if strings.Index(out, "sam") > strings.Index(out, "alex") {
		t.Errorf("the newer entry is not drawn above the older one:\n%s", out)
	}
}

func TestTheDetailShowsEveryField(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	e := assignedEntry(tk, "alex")
	e.Branch, e.Commit = "feat/abc123-limit", "9f3c2d1"
	e.Text = "look at\x1b[31m this\x07\nnow"
	recordInbox(t, m, e)

	press(m, "B")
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
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	first := assignedEntry(tk, "sam")
	first.Key = "assigned:first"
	second := assignedEntry(tk, "alex")
	second.Key, second.At = "assigned:second", time.Now().Add(-time.Hour)
	recordInbox(t, m, first, second)

	press(m, "B")
	press(m, "j")
	press(m, "x")
	if len(m.inboxEntries) != 1 || m.inboxEntries[0].Key != "assigned:first" {
		t.Errorf("x on the second entry left %+v, want only the first", m.inboxEntries)
	}
}

func TestOpeningCommsAcksNothing(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"), inbox.Entry{Key: "msg:x", Kind: inbox.Message, From: "sam", At: time.Now().UTC(), Text: "hi"})
	press(m, "B")
	press(m, "esc")
	if len(m.inboxEntries) != 2 {
		t.Errorf("opening and closing Comms left %d entries, want 2", len(m.inboxEntries))
	}
}

func TestEnterOpensTheTicketAndAcksOnlyThatEntry(t *testing.T) {
	m := newTestModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	assigned := assignedEntry(tk, "alex")
	about := inbox.Entry{Key: "msg:about-it", Kind: inbox.Message, ID: tk.ID, From: "alex", At: time.Now().Add(-time.Minute).UTC(), Text: "see the branch"}
	recordInbox(t, m, assigned, about)

	press(m, "B")
	press(m, "enter")
	if m.mode != modeDetail {
		t.Fatalf("enter on the assignment: mode %v, want the detail", m.mode)
	}
	if len(m.inboxEntries) != 1 || m.inboxEntries[0].Kind != inbox.Message {
		t.Errorf("entries after enter: %+v, want only the message about the ticket", m.inboxEntries)
	}
}

func TestEnterOnAMessageAcksIt(t *testing.T) {
	m := newTestModel(t, 150, 40)
	recordInbox(t, m, inbox.Entry{
		Key:  "msg:test",
		Kind: inbox.Message,
		From: "alex",
		At:   time.Now().UTC(),
		Text: "look at\x1b[31m this\x07\nnow",
	})
	press(m, "B")
	if out := stripANSI(m.render()); !strings.Contains(out, "look at this now") {
		t.Errorf("the message is not shown with its text cleaned:\n%s", out)
	}
	press(m, "enter")
	if len(m.inboxEntries) != 0 {
		t.Errorf("enter on a message left %d entries waiting", len(m.inboxEntries))
	}
}

func TestTheChatTabIsReadOnlyAndSaysHowToAnswer(t *testing.T) {
	m := newTestModel(t, 150, 40)
	m.chatPartners = []string{"alex"}
	m.chatLines = []inbox.ChatLine{
		{Mail: inbox.Mail{At: time.Now().Add(-2 * time.Minute), From: "alex", Text: "ready for review?"}},
		{Mail: inbox.Mail{At: time.Now().Add(-time.Minute), From: "me", Text: "yes, look at it"}, Out: true},
		{Mail: inbox.Mail{At: time.Now(), From: "alex", Text: "thanks\x1b[0m"}},
	}
	// Set the tab directly: C reads the chat from the refs, which this model
	// has none of, and would empty what the test put there.
	m.mode, m.commsTab = modeComms, commsChat
	out := stripANSI(m.render())
	if !strings.Contains(out, "answer with: jaira msg <person> <text>") {
		t.Errorf("the chat tab has no footer on how to answer:\n%s", out)
	}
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
	}
	for _, k := range kinds {
		t.Run(string(k), func(t *testing.T) {
			m := newTestModel(t, 150, 40)
			tk := focusBacklog(t, m, "Rate limit the login endpoint")
			e := inbox.Entry{Key: string(k) + ":test", Kind: k, ID: tk.ID, Title: tk.Title, From: "alex", At: time.Now().UTC()}
			if k == inbox.Assigned {
				e.Text = "handover note from alex"
			}
			recordInbox(t, m, e)
			press(m, "B")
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
	m := newTestModel(t, 150, 60)
	if out := stripANSI(m.renderHelp()); !strings.Contains(out, "Comms") {
		t.Errorf("the help screen does not list B for Comms:\n%s", out)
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
	if len(m.inboxEntries) != 0 {
		t.Errorf("the detail is open and %d entries still wait", len(m.inboxEntries))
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
	if len(m.inboxEntries) != 1 || m.inboxEntries[0].Kind != inbox.Message {
		t.Errorf("entries after opening the ticket: %+v, want only the message about it", m.inboxEntries)
	}
}
