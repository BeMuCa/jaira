package tui

import (
	"fmt"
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

func TestTheCommsBlockCountsUnseenAndTurnsAccentWhenThereIsOne(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	if out := stripANSI(m.render()); !strings.Contains(out, "@ 0") {
		t.Fatalf("an empty inbox: no dim @ 0 block in the head:\n%s", out)
	}
	if m.commsBlock() != styMeta.Render("@ 0") {
		t.Errorf("an empty inbox: the block is not dim")
	}

	recordInbox(t, m, assignedEntry(tk, "alex"))
	out := stripANSI(m.render())
	if !strings.Contains(out, "@ 1") {
		t.Errorf("one unseen entry: no @ 1 block in the head:\n%s", out)
	}
	if m.commsBlock() != styAsks.Render("@ 1") {
		t.Errorf("one unseen entry: the block is not in the accent colour")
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
	m.refSync = &refsync.Syncer{Repo: repo, Store: m.store, Me: identity.Aliases(m.store.Root)}
	bob, grace := mailOf(t, repo, "bob"), mailOf(t, repo, "grace")
	publishKeys(t, m.refSync.Mail(), bob, grace)
	for _, b := range []*inbox.Box{bob, grace} {
		sendTo(t, b, m.refSync.Mail().Me[0], "hi from "+b.Me[0])
	}
	take(t, m.refSync.Mail())
	press(m, "i")
	if out := stripANSI(m.render()); !strings.Contains(out, "look at this now") {
		t.Errorf("the message is not shown with its text cleaned:\n%s", out)
	}
	press(m, "enter")
	if len(m.inboxEntries) != 1 {
		t.Errorf("enter on a message left %d entries waiting, want 1", len(m.inboxEntries))
	}
	if m.commsTab != commsChat || len(m.chatPartners) != 2 || m.chatPartners[m.chatIdx] != inbox.Slug("grace") {
		t.Errorf("enter on grace's message: tab %v, partner %d of %q, want the chat with grace", m.commsTab, m.chatIdx, m.chatPartners)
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
		inbox.PRAssigned, inbox.PRReview, inbox.Forged, inbox.Unopened, inbox.NewKey,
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

// The Comms block is in the header once, not twice.
func TestTheCommsBlockRendersOnceInTheHead(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"))
	if n := strings.Count(stripANSI(m.render()), "@ 1"); n != 1 {
		t.Errorf("the Comms block renders %d times in the head, want once", n)
	}
}

// When the header has no room left for the full block, it shrinks to @N; the
// full form is kept as long as it fits.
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
		case strings.Contains(head, "@ 1") && full < 0:
			full = w
		case strings.Contains(head, "@1") && short < 0:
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

// The chat reads this computer's copy of the messages, and shows a partner by name, not by slug.
func TestTheChatTabShowsAReceivedMessage(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	m.refSync = &refsync.Syncer{Repo: repo, Store: m.store, Me: identity.Aliases(m.store.Root)}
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
	// The board still has the names from before a rename that a fetch just brought.
	before := boardPeople.Load()
	t.Cleanup(func() { boardPeople.Store(before) })
	boardPeople.Store(people.Parse([]byte("Old Grace: grace\n")))
	m.setChatInput("half a reply")
	m.loadChat()
	if len(m.chatLines) != 1 || m.chatWith() != inbox.Slug("grace") || m.chatInput() != "half a reply" {
		t.Errorf("with older names the chat is with %q, has %+v and the line %q", m.chatWith(), m.chatLines, m.chatInput())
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
		if _, err := b.PublishKey(); err != nil {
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

// The list is two blocks: what asks something of the reader under YOUR MOVE,
// messages included, and the rest under FYI below it, dimmed. Each row starts
// with its kind's marker.
func TestTheNotificationListPutsYourMoveAboveFYI(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	now := time.Now().UTC()
	recordInbox(t, m,
		inbox.Entry{Key: "ms", Kind: inbox.NewMilestone, Title: "q4-release", From: "alex", At: now},
		inbox.Entry{Key: "tk", Kind: inbox.Taken, ID: tk.ID, Title: "taken title", From: "alex", At: now.Add(-time.Minute)},
		inbox.Entry{Key: "gb", Kind: inbox.GaveBack, ID: tk.ID, Title: "given back title", From: "alex", At: now.Add(-2 * time.Hour)},
		inbox.Entry{Key: "msg:1", Kind: inbox.Message, From: "alex", Text: "hello there", At: now.Add(-3 * 24 * time.Hour)},
	)
	press(m, "i")
	var kinds []inbox.Kind
	for _, e := range m.inboxEntries {
		kinds = append(kinds, e.Kind)
	}
	if want := []inbox.Kind{inbox.GaveBack, inbox.Message, inbox.NewMilestone, inbox.Taken}; !slices.Equal(kinds, want) {
		t.Fatalf("order %v, want %v", kinds, want)
	}
	out := stripANSI(m.render())
	order := []string{"YOUR MOVE  2", "< " + ticket.Handle(tk.ID) + "  given back title", "@ alex  hello there", "FYI  2", "+ new milestone  q4-release", "~ " + ticket.Handle(tk.ID) + "  taken title"}
	at := -1
	for _, w := range order {
		i := strings.Index(out, w)
		if i <= at {
			t.Fatalf("%q is missing or out of order:\n%s", w, out)
		}
		at = i
	}
	for _, age := range []string{"2h", "3d"} {
		if !strings.Contains(out, age) {
			t.Errorf("no age %q in the list:\n%s", age, out)
		}
	}
	m.commsIdx = 0
	dim, _, _ := strings.Cut(styMeta.Render("x"), "x")
	for _, l := range strings.Split(m.renderNotifications(20), "\n") {
		if strings.Contains(l, "taken title") && !strings.HasPrefix(l, dim+"  ~ ") {
			t.Errorf("the FYI row is not dimmed: %q", l)
		}
		if strings.Contains(l, "hello there") && strings.HasPrefix(l, dim) && dim != "" {
			t.Errorf("a your-move row is dimmed: %q", l)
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
	m.refSync = &refsync.Syncer{Repo: repo, Store: m.store, Me: identity.Aliases(m.store.Root)}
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
	got, err := grace.Chat(inbox.Slug("ada"))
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
			m.chatPartners = []string{c.slug, grace}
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
			if got := chatName(m.chatWith()); got != "Rear Admiral" {
				t.Errorf("a send goes to %q", got)
			}
			m.Update(chatSentMsg{chat: m.chatKey(), to: old, text: "first", err: fmt.Errorf("offline")})
			if got := m.chatInput(); m.chatWith() != inbox.Slug("Rear Admiral") || got != "first typed on" {
				t.Errorf("the line to %s is %q", m.chatWith(), got)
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

// While a reply is on its way another conversation may move the list. The chat
// stays with its person, and what was typed on meanwhile stays in the line.
func TestTheChatKeepsItsPersonWhileTheListChanges(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	repo := mailRepo(t)
	m.refSync = &refsync.Syncer{Repo: repo, Store: m.store, Me: identity.Aliases(m.store.Root)}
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
	if len(m.chatPartners) != 2 || m.chatPartners[m.chatIdx] != inbox.Slug("grace") || m.chatInput() != "and more" {
		t.Errorf("partner %d of %q, line %q; want grace and what was typed on", m.chatIdx, m.chatPartners, m.chatInput())
	}
	row := commsRowText(inbox.Entry{Kind: inbox.Message, ID: "01MAS4JM1N0HVYHB4WJKSA3BER", From: "grace", Text: "look"})
	if !strings.Contains(row, "grace") || !strings.Contains(row, "look") {
		t.Errorf("the row of a message about a ticket is %q", row)
	}
}
