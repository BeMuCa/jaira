package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/ticket"
)

// mentionChat is a chat with grace whose one message is text.
func mentionChat(t *testing.T, m *Model, text string) {
	t.Helper()
	m.mode, m.commsTab, m.chatFocus = modeComms, commsChat, chatConversation
	m.chatPartners, m.chatIdx = []string{inbox.Slug("grace")}, 0
	m.chatLines = []inbox.ChatLine{{Mail: inbox.Mail{At: time.Now().UTC(), From: "grace", Text: text}}}
	m.chatMsgIdx = 0
}

func TestEnterOnAMentionOpensTheTicket(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	a := m.allTickets[0]
	recordInbox(t, m, inbox.Entry{Key: inbox.MentionKey(a.ID, "n"), Kind: inbox.Mentioned, ID: a.ID, Title: a.Title, From: "grace", At: time.Now().UTC(), Text: "@ada look"})
	press(m, "i")
	if out := stripANSI(m.render()); !strings.Contains(out, "MENTIONS") || !strings.Contains(out, "@ada look") {
		t.Errorf("the mention is not on screen:\n%s", out)
	}
	press(m, "enter")
	if m.mode != modeDetail || m.detail == nil || m.detail.ID != a.ID {
		t.Errorf("enter: mode %v, want the detail of %s", m.mode, ticket.Handle(a.ID))
	}
}

func TestANameInAMessageIsMarkedAndOpensTheChat(t *testing.T) {
	m := newInboxModel(t, 100, 30)
	withPeople(t, "Berk Can: bemuca\ngrace: grace@example.test\n")
	repo := mailRepo(t)
	m.refSync = mailSync(m, repo)

	// Berk is on the list and not active here, so not among the people yet.
	mentionChat(t, m, "words before it to make the line wrap somewhere, ask @berk can about it, not x@bemuca nor `@bemuca`")
	out := m.renderChat(20)
	if n := strings.Count(out, styMention.Render("@berk")) + strings.Count(out, styMention.Render("can")); n != 2 {
		t.Errorf("%d marked words, want the two of the name:\n%s", n, out)
	}
	if strings.Contains(out, styMention.Render("@bemuca")) {
		t.Error("an address or code is marked")
	}
	press(m, "m")
	if m.chatPartner() != inbox.Slug("Berk Can") || m.chatFocus != chatConversation {
		t.Fatalf("m: partner %q focus %v, want the conversation with Berk Can", m.chatPartner(), m.chatFocus)
	}
	m.refreshChat()
	if m.chatPartner() != inbox.Slug("Berk Can") {
		t.Errorf("a reload left for %q", m.chatPartner())
	}

	// Two names of one person and a ticket: two things to choose from.
	mentionChat(t, m, "@bemuca @Berk Can @"+ticket.Handle(m.allTickets[0].ID))
	press(m, "m")
	if len(m.chatRefs) != 2 {
		t.Fatalf("%+v to choose from, want the ticket and one person", m.chatRefs)
	}
	pressKey(m, "down")
	press(m, "enter")
	if m.chatPartner() != inbox.Slug("Berk Can") {
		t.Errorf("enter on the person: %q", m.chatPartner())
	}
}

// Naming berk in a message to grace writes to grace alone.
func TestAMessageGoesToNobodyItNames(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	// A message is about the branch it is written on.
	run(t, m.store.Root, "git", "init", "-q", "-b", "work")
	run(t, m.store.Root, "git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "base")
	repo := mailRepo(t)
	m.refSync = mailSync(m, repo)
	grace, berk := mailOf(t, repo, "grace"), mailOf(t, repo, "berk")
	publishKeys(t, m.refSync.Mail(), grace, berk)
	m.mode, m.commsTab, m.chatFocus = modeComms, commsChat, chatTyping
	m.chatPartners, m.chatIdx = []string{inbox.Slug("grace")}, 0
	m.setChatInput("tell @berk the secret ")
	msg, ok := press(m, "enter")().(chatSentMsg)
	if !ok || msg.err != nil || msg.to != "grace" {
		t.Fatalf("sent %+v: %v", msg, msg.err)
	}
	for _, c := range []struct {
		box  *inbox.Box
		want int
	}{{grace, 1}, {berk, 0}} {
		if err := c.box.Repo.Fetch(); err != nil {
			t.Fatal(err)
		}
		got, err := c.box.Receive()
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, e := range got.Entries {
			if e.Kind == inbox.Message || e.Kind == inbox.Unopened {
				n++
			}
		}
		if n != c.want {
			t.Errorf("%s has %d messages, want %d", c.box.Me[0], n, c.want)
		}
	}
}

func TestTypingAnAtSuggests(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	m := newInboxModel(t, 120, 35)
	withPeople(t, "Berk Can: bemuca\nBerk Cansu: cansu\ngrace: grace@example.test\nada: ada@example.test\n")
	// The ID is fixed like the ticket handles: a rolled one can start with
	// what is typed below.
	if _, err := milestone.Create(m.store.Root, m.store, m.refSync, func([]*milestone.Milestone) (*milestone.Milestone, error) {
		ms := milestone.New("q4-release", 0, time.Now())
		ms.ID = "7MXQZZ"
		return ms, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	m.mode, m.commsTab, m.chatFocus = modeComms, commsChat, chatTyping
	m.chatPartners, m.chatIdx = []string{inbox.Slug("grace")}, 0
	h := ticket.Handle(m.allTickets[0].ID)
	inserts := func(text string) []string {
		m.setChatInput(text)
		m.typedOn()
		var out []string
		for _, s := range m.suggestions() {
			out = append(out, s.insert)
		}
		return out
	}

	all := inserts("hi @")
	for _, want := range []string{"Berk Can", "grace", "q4-release", h} {
		if !slices.Contains(all, want) {
			t.Errorf("@ suggests %q, without %s", all, want)
		}
	}
	if slices.Contains(all, "ada") {
		t.Error("the reader is suggested to themselves")
	}
	for text, want := range map[string]string{
		"@be": "Berk Can,Berk Cansu", "@BEM": "Berk Can", "@berk cans": "Berk Cansu", "@q4": "q4-release", "@" + strings.ToLower(h[:5]): h, "@" + h: "",
		"@grace": "", "@grace and": "", "@Berk Can wants": "", "mail x@be": "", "`@be`": "", "@zzz": "", "plain": "", "@ be": "",
	} {
		if got := strings.Join(inserts(text), ","); got != want {
			t.Errorf("%q suggests %q, want %q", text, got, want)
		}
	}

	inserts("ask @be")
	if out := stripANSI(m.render()); !strings.Contains(out, "▌ Berk Can") || !strings.Contains(out, "enter take") {
		t.Errorf("the list is not on screen:\n%s", out)
	}
	pressKey(m, "down")
	if cmd := press(m, "enter"); cmd != nil || m.chatInput() != "ask @Berk Cansu " {
		t.Errorf("enter: line %q, sent %v; want the second name taken and nothing sent", m.chatInput(), cmd != nil)
	}

	inserts("ask @be")
	press(m, "esc")
	if len(m.suggestions()) != 0 || m.chatFocus != chatTyping || m.chatInput() != "ask @be" {
		t.Errorf("esc: %d suggestions, focus %v, line %q", len(m.suggestions()), m.chatFocus, m.chatInput())
	}
	press(m, "r")
	if len(m.suggestions()) != 0 {
		t.Error("the list esc closed is back on the next letter")
	}
	m.chatPartners = append(m.chatPartners, inbox.Slug("berk"))
	m.chatIdx = 1
	m.setChatInput("ask @be")
	if len(m.suggestions()) == 0 {
		t.Error("the list closed in one chat is closed in another")
	}
	m.chatIdx = 0
	if got := inserts("ask @berk @gr"); !slices.Equal(got, []string{"grace"}) {
		t.Errorf("the next @ suggests %q", got)
	}

	// A ticket whose handle starts with what is typed is suggested, behind the
	// people ("berk" among them by now: it is a chat partner).
	now := time.Now()
	if _, err := m.store.Create(map[string]string{
		ticket.FieldID: ticket.NewID(now)[:20] + "BESBC6", ticket.FieldTitle: "Handle like a name",
		ticket.FieldStatus: "backlog", ticket.FieldCreatedAt: ticket.FormatTime(now), ticket.FieldUpdatedAt: ticket.FormatTime(now),
	}, nil, ""); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(inserts("ask @be"), ","); got != "berk,Berk Can,Berk Cansu,BESBC6" {
		t.Errorf("with the ticket BESBC6, @be suggests %q", got)
	}
}
