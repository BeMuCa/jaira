package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/web"
)

func messagesOf(t *testing.T, src *webSource, with string) web.Messages {
	t.Helper()
	m, err := src.Messages(with)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// named makes the next commands and the page run on this person's own computer,
// where they said what jaira should call them.
func named(t *testing.T, dir string) string {
	t.Helper()
	if err := coreidentity.SetMachineName(filepath.Base(on(t, dir))); err != nil {
		t.Fatal(err)
	}
	return dir
}

func personOf(t *testing.T, m web.Messages, name string) web.ChatPerson {
	t.Helper()
	for _, p := range m.People {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("%s is not among %+v", name, m.People)
	return web.ChatPerson{}
}

// fileQuestion files a question as the cockpit does (recordOf in its asks.ts).
func fileQuestion(t *testing.T, project, thread, text string, more map[string]any) {
	t.Helper()
	q := map[string]any{"asked": "2026-12-27T10:00:00Z", "project": project, "ticket": nil, "title": "chat", "question": text, "options": []string{"yes", "no"}, "answered": nil, "settled": nil}
	for k, v := range more {
		q[k] = v
	}
	raw, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(settings.Home(), "questions", "2026-12")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "20261227T100000000Z-"+filepath.Base(project)+"-"+thread+".json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAMessageGoesThereAndBackThroughThePage(t *testing.T) {
	ada, grace := writers(t)
	src, _ := pageOn(t, named(t, ada))
	if p := personOf(t, messagesOf(t, src, ""), "grace"); p.Talked || p.Unread != 0 {
		t.Errorf("before: %+v", p)
	}
	const text = "look at this,\nplease?"
	if sent, err := src.SendMessage(web.Outgoing{To: inbox.Slug("grace"), Text: text}); err != nil || !sent.Sent {
		t.Fatalf("send: %+v %v", sent, err)
	}
	if talk := messagesOf(t, src, inbox.Slug("grace")).Talk; talk == nil || len(talk.Lines) != 1 || !talk.Lines[0].Out || talk.Lines[0].Text != text || talk.Blocked != "" {
		t.Fatalf("ada's own side: %+v", talk)
	}

	// 'jaira msg' and the page write one and the same: grace's inbox has it.
	if out, err := runAndSend(t, on(t, grace), "inbox", "--json"); err != nil || !strings.Contains(out, `"message_kind": "question"`) && !strings.Contains(out, `"message_kind":"question"`) {
		t.Fatalf("%v\n%s", err, out)
	}
	src, _ = pageOn(t, grace)
	m := messagesOf(t, src, inbox.Slug("ada"))
	if p := personOf(t, m, "ada"); p.Unread != 1 || !p.Talked {
		t.Errorf("ada for grace: %+v", p)
	}
	if m.Talk == nil || len(m.Talk.Unread) != 1 || m.Talk.Lines[0].Out || m.Talk.Lines[0].Text != text {
		t.Fatalf("talk: %+v", m.Talk)
	}
	before, _ := src.Unread()
	if err := src.MarkNotices(m.Talk.Unread, false); err != nil {
		t.Fatal(err)
	}
	if after, _ := src.Unread(); after != before-1 {
		t.Errorf("unread %d, then %d", before, after)
	}
	m = messagesOf(t, src, "")
	if p := personOf(t, m, "ada"); p.Unread != 0 || len(m.Notices) == 0 {
		t.Errorf("read, and it waits on: %+v %+v", p, m.Notices)
	}
	i := slices.IndexFunc(m.Notices, func(n web.Notice) bool { return n.Kind == string(inbox.Message) })
	if i < 0 || m.Notices[i].Person != inbox.Slug("ada") || !m.Notices[i].Read {
		t.Fatalf("notices: %+v", m.Notices)
	}
	if err := src.MarkNotices([]string{m.Notices[i].Key}, true); err != nil {
		t.Fatal(err)
	}
	if after := messagesOf(t, src, ""); len(after.Notices) != len(m.Notices)-1 {
		t.Errorf("done, and still there: %+v", after.Notices)
	}
}

func TestThePageSaysWhatSomebodyWithoutAMailboxHasToDo(t *testing.T) {
	ada, _ := writers(t)
	knowPerson(t, named(t, ada), "linus")
	createTicket(t, ada, "His", "--assignee", "linus")
	src, _ := pageOn(t, ada)
	// As in Comms: a ticket alone puts nobody among the people to write to.
	if m := messagesOf(t, src, ""); len(m.People) != 1 || m.People[0].Name != "grace" || m.Mailbox != "" {
		t.Errorf("people %+v, mailbox %q", m.People, m.Mailbox)
	}
	talk := messagesOf(t, src, inbox.Slug("linus")).Talk
	if talk == nil || !strings.Contains(talk.Blocked, "linus has no mailbox on this board yet") || !strings.Contains(talk.Blocked, "jaira mailbox on") {
		t.Fatalf("%+v", talk)
	}
	for _, to := range []string{inbox.Slug("linus"), "nobody-00000000", ""} {
		if _, err := src.SendMessage(web.Outgoing{To: to, Text: "hi"}); err == nil {
			t.Errorf("sent to %q", to)
		}
	}
	if talk := messagesOf(t, src, inbox.Slug("linus")).Talk; len(talk.Lines) != 0 {
		t.Errorf("kept as sent: %+v", talk.Lines)
	}
}

// An entry whose time is over is gone from the page, from 'jaira inbox' and from
// what Comms reads alike, in whichever of them it is noticed first, and stays gone.
// The ticket it is about and the messages stay where they are.
func TestWhatIsOverIsGoneEverywhere(t *testing.T) {
	ada, _ := writers(t)
	src, _ := pageOn(t, on(t, ada))
	id := createTicket(t, ada, "Stays")
	dir, now := src.s.RepoStateDir(), time.Now()
	entries := []inbox.Entry{
		{Key: "arrived long ago", Kind: inbox.Taken, ID: id, Title: "t", At: now},
		{Key: "seen long ago", Kind: inbox.PRMerged, Title: "t", At: now},
		{Key: "seen today", Kind: inbox.PRClosed, Title: "t", At: now},
		{Key: "msg:1", Kind: inbox.Message, Ask: inbox.AskInfo, From: "grace", Text: "hi", At: now.AddDate(0, -3, 0)},
	}
	if _, err := inbox.Record(dir, entries...); err != nil {
		t.Fatal(err)
	}
	if err := inbox.MarkRead(dir, entries[1:]...); err != nil {
		t.Fatal(err)
	}
	st, err := inbox.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	st.Since["arrived long ago"], st.Looked["seen long ago"] = now.AddDate(0, 0, -30), now.AddDate(0, 0, -3)
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, inbox.FileName)
	page := func() []string {
		var keys []string
		for _, n := range messagesOf(t, src, "").Notices {
			keys = append(keys, n.Key)
		}
		return keys
	}
	list := func() []string {
		entries, err := waiting(src.s, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		var keys []string
		for _, e := range entries {
			keys = append(keys, e.Key)
		}
		return keys
	}
	comms := func() []string {
		b, err := src.mailboard()
		if err != nil {
			t.Fatal(err)
		}
		var keys []string
		for _, e := range b.looked.Entries {
			keys = append(keys, e.Key)
		}
		return keys
	}
	for first, look := range map[string]func() []string{"the page": page, "jaira inbox": list, "Comms": comms} {
		if err := os.WriteFile(file, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		look()
		if _, err := inbox.Record(dir, entries...); err != nil { // the next fetch
			t.Fatal(err)
		}
		for name, keys := range map[string][]string{"the page": page(), "jaira inbox": list(), "Comms": comms()} {
			if slices.Contains(keys, "arrived long ago") || slices.Contains(keys, "seen long ago") || !slices.Contains(keys, "seen today") {
				t.Errorf("first looked at in %s, %s has %q", first, name, keys)
			}
		}
		if !slices.Contains(list(), "msg:1") {
			t.Errorf("the message is gone from jaira inbox: %q", list())
		}
	}
	if _, err := src.s.Load(id); err != nil {
		t.Errorf("the ticket: %v", err)
	}
}

// The page lists what Comms lists, in its order (both read inbox.Look), and the
// questions of the cockpit before them.
func TestTheNoticesAreThoseOfCommsAndTheQuestions(t *testing.T) {
	ada, _ := writers(t)
	src, _ := pageOn(t, on(t, ada))
	at := time.Now().Add(-time.Hour)
	entries := []inbox.Entry{
		{Key: "e1", Kind: inbox.NewEpic, Title: "epic", At: at.Add(3 * time.Minute)},
		{Key: "e2", Kind: inbox.Rejected, Title: "older", From: "grace", At: at},
		{Key: "e3", Kind: inbox.Rejected, Title: "newer\x1b[31m\u202e", From: "grace", At: at.Add(time.Minute)},
	}
	if _, err := inbox.Record(src.s.RepoStateDir(), entries...); err != nil {
		t.Fatal(err)
	}
	fileQuestion(t, question.Project(src.s.Root), "one", "Which one?\nThe <b>body</b>", nil)
	fileQuestion(t, question.Project(src.s.Root), "two", "Answered", map[string]any{"answered": "2026-12-27T11:00:00Z"})
	fileQuestion(t, "/elsewhere/"+filepath.Base(question.Project(src.s.Root)), "three", "Another project", nil)

	b, err := src.mailboard()
	if err != nil {
		t.Fatal(err)
	}
	comms, err := inbox.Look(src.s, b.tickets, b.milestones, func(string) bool { return true }, nil, nil, settings.Load().NotificationLimits())
	if err != nil {
		t.Fatal(err)
	}
	var want, got []string
	for _, e := range comms.Entries {
		want = append(want, e.Key)
	}
	m := messagesOf(t, src, "")
	for _, n := range m.Notices[1:] {
		got = append(got, n.Key)
	}
	if !slices.Equal(got, want) || slices.Index(got, "e3") > slices.Index(got, "e2") || slices.Index(got, "e1") < slices.Index(got, "e2") {
		t.Errorf("the page has %v; Comms %v", got, want)
	}
	q := m.Notices[0]
	if q.Kind != string(inbox.ChatQuestion) || q.Title != "Which one?" || q.Text != "The <b>body</b>" || !slices.Equal(q.Options, []string{"yes", "no"}) || q.Read {
		t.Errorf("question %+v", q)
	}
	if i := slices.IndexFunc(m.Notices, func(n web.Notice) bool { return n.Key == "e3" }); m.Notices[i].Title != "newer" {
		t.Errorf("title %q", m.Notices[i].Title)
	}
	n, _ := src.Unread()
	if err := src.MarkNotices([]string{q.Key, "e2"}, false); err != nil {
		t.Fatal(err)
	}
	if after, _ := src.Unread(); after != n-1 {
		t.Errorf("unread %d, then %d: a question counts until it is done", n, after)
	}
	if err := src.MarkNotices([]string{q.Key}, true); err != nil {
		t.Fatal(err)
	}
	if m := messagesOf(t, src, ""); m.Notices[0].Kind == string(inbox.ChatQuestion) {
		t.Error("the question is done, and still there")
	}
}

// One that also stands in its ticket's question field is on the page once, and
// one answered on the board waits there no more.
func TestAChatsQuestionIsOnThePageOnce(t *testing.T) {
	ada, _ := writers(t)
	id := createTicket(t, on(t, ada), "Pay later")
	if out, err := runAndSend(t, ada, "move", id, "--to", "human", "--question", "Which one?", "--force"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	src, _ := pageOn(t, ada)
	asked := func() (got []web.Notice) {
		for _, n := range messagesOf(t, src, "").Notices {
			if n.Kind == string(inbox.ChatQuestion) || n.Kind == string(inbox.Question) {
				got = append(got, n)
			}
		}
		return got
	}
	if got := asked(); len(got) != 1 || got[0].Kind != string(inbox.Question) {
		t.Fatalf("before the chat asked: %+v", got)
	}
	handle := id[len(id)-6:]
	fileQuestion(t, question.Project(src.s.Root), "one", "Which one?\nLeft is short.", map[string]any{"ticket": handle})
	if got := asked(); len(got) != 1 || got[0].Kind != string(inbox.ChatQuestion) || got[0].About != handle || got[0].Ticket != "" {
		t.Fatalf("%+v, want the chat's, which unfolds and does not open the ticket", got)
	}
	open, err := src.asked()
	if err != nil || len(open) != 1 {
		t.Fatalf("%+v %v", open, err)
	}
	if err := question.Give(settings.Home(), open[0], "yes"); err != nil {
		t.Fatal(err)
	}
	if got := asked(); len(got) != 0 {
		t.Errorf("answered, and still there: %+v", got)
	}
	if s, err := src.Summary(); err != nil || len(s.Questions) != 0 {
		t.Errorf("answered, and still in the summary: %+v %v", s.Questions, err)
	}
}

func TestAMessageNamesTicketsAndMilestones(t *testing.T) {
	ada, _ := writers(t)
	id := createTicket(t, on(t, ada), "Pay later")
	handle := id[len(id)-6:]
	if out, err := runAndSend(t, ada, "milestone", "create", "round-one", id); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "msg", "grace", "see @"+handle+", @round-one. and @nothing"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	src, _ := pageOn(t, ada)
	refs := messagesOf(t, src, inbox.Slug("grace")).Talk.Lines[0].Refs
	if len(refs) != 2 || refs[0].Ticket != id || refs[0].Name != handle || refs[1].Name != "round-one" {
		t.Fatalf("%+v", refs)
	}
	m, err := src.Milestone(refs[1].Milestone)
	if err != nil || m.Name != "round-one" || len(m.Tickets) != 1 || m.Tickets[0].Title != "Pay later" || m.Tickets[0].Lane == "" {
		t.Fatalf("%+v %v", m, err)
	}
	if _, err := src.Milestone("XXXXXX"); err == nil {
		t.Error("a milestone nobody has")
	}
}

// Somebody on the people list who is not active here can be named, and their
// conversation opens; a slug nobody has opens none.
func TestAMessageNamesAPerson(t *testing.T) {
	ada, _ := writers(t)
	if out, err := runAndSend(t, on(t, ada), "people", "alias", "Berk Can", "bemuca"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "msg", "grace", "ask @bemuca, not x@bemuca"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	src, _ := pageOn(t, ada)
	refs := messagesOf(t, src, inbox.Slug("grace")).Talk.Lines[0].Refs
	if len(refs) != 1 || refs[0].Name != "bemuca" || refs[0].Person != inbox.Slug("Berk Can") {
		t.Fatalf("%+v", refs)
	}
	if got := messagesOf(t, src, refs[0].Person); got.Talk == nil || got.Talk.With != refs[0].Person {
		t.Errorf("their conversation is %+v", got.Talk)
	}
	if got := messagesOf(t, src, "nobody-00000000"); got.Talk != nil {
		t.Errorf("a conversation with nobody: %+v", got.Talk)
	}
}

// No address of the API gives a message or a question of a chat to somebody who
// came through the proxy and signed nothing.
func TestTheProxyGetsNoTextUnsigned(t *testing.T) {
	ada, grace := writers(t)
	if out, err := runAndSend(t, on(t, grace), "msg", "ada", "the-message-text"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runAndSend(t, on(t, ada), "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	src, _ := pageOn(t, ada)
	fileQuestion(t, question.Project(src.s.Root), "one", "the-question-text", nil)
	m := messagesOf(t, src, inbox.Slug("grace"))
	if raw, _ := json.Marshal(m); !strings.Contains(string(raw), "the-message-text") || !strings.Contains(string(raw), "the-question-text") {
		t.Fatalf("the test's texts are not there: %s", raw)
	}
	h := (&web.Server{Source: src, AllowHost: phoneHost, Phones: phonesOf(src.s)}).Handler()
	for _, path := range []string{"epics", "unassigned?all=1", "tickets", "form", "boards", "name", "sync", "waiting", "phone", "messages", "messages?with=" + inbox.Slug("grace"), "messages/unread"} {
		for _, host := range []string{phoneHost, "127.0.0.1:7420"} {
			r := httptest.NewRequest(http.MethodGet, "/api/"+path, nil)
			r.Host = host
			r.Header.Set("X-Forwarded-For", "100.64.0.7")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if body := w.Body.String(); strings.Contains(body, "-text") || w.Code != 200 && !strings.HasPrefix(path, "messages") {
				t.Errorf("%s as %s: %d %.300s", path, host, w.Code, body)
			}
		}
	}
}

// eventually waits for what the page does beside its answer.
func eventually(t *testing.T, what string, is func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); !is(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("never: %s", what)
		}
	}
}

// The key belongs to the name the person has when it goes out, and it goes out as
// soon as it can: not before they said their name, and again after the remote was
// away when they asked for a mailbox.
func TestThePagePublishesTheKeyUnderTodaysName(t *testing.T) {
	ada, _ := twoBoards(t)
	atKeyboard(t)
	onComputer(t, t.TempDir())
	createTicket(t, ada, "Makes the board a shared one", "--assignee", "grace")
	src, _ := pageOn(t, ada)
	hasKey := func(name string) bool {
		keys, err := src.mail([]string{name}).Keys(name)
		return err == nil && len(keys) > 0
	}
	idle := func() { eventually(t, "the try is over", func() bool { return !src.keyGoing.Load() }) }

	messagesOf(t, src, "")
	idle()
	_, err := src.SendMessage(web.Outgoing{To: inbox.Slug("grace"), Text: "too early"})
	if err == nil || !strings.Contains(err.Error(), "what to call you") {
		t.Errorf("sent while the page asks for the name: %v", err)
	}
	if hasKey("ada") {
		t.Fatal("published while the page asks for the name")
	}
	if err := answerFromPage(ada, web.NameAnswer{Do: "set", Name: "Ada Lovelace"}); err != nil {
		t.Fatal(err)
	}
	remote := strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
	if err := os.Rename(remote, remote+".away"); err != nil {
		t.Fatal(err)
	}
	if stands, err := src.mail([]string{"Ada Lovelace"}).OpenMailbox(); err != nil || stands != inbox.MailboxWanted {
		t.Fatalf("asked for a mailbox with the remote away: %v, %v", stands, err)
	}
	messagesOf(t, src, "")
	idle()
	if hasKey("Ada Lovelace") {
		t.Fatal("published with no remote")
	}
	if err := os.Rename(remote+".away", remote); err != nil {
		t.Fatal(err)
	}
	messagesOf(t, src, "")
	idle()
	if !hasKey("Ada Lovelace") {
		t.Fatal("not published once the remote was back")
	}
	if m := messagesOf(t, src, ""); m.Said != inbox.KeyPublished {
		t.Errorf("said %q", m.Said)
	}
	if n := len(coreidentity.People(ada).Sorted()); n != 1 {
		t.Errorf("%d people on the list; want Ada Lovelace alone", n)
	}
}

func TestAMessageIsWrittenAsWhoThePersonIsNow(t *testing.T) {
	ada, grace := writers(t)
	createTicket(t, named(t, ada), "Hers", "--assignee", "grace")
	src, _ := pageOn(t, ada)
	if out, err := runAndSend(t, ada, "people", "rename", "ada", "Ada Lovelace"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := src.SendMessage(web.Outgoing{To: inbox.Slug("grace"), Text: "hello"}); err != nil {
		t.Fatal(err)
	}
	if out := gitOut(t, ada, "for-each-ref", "--sort=-committerdate", "--count=1", "--format=%(authorname)", "refs/jaira/inbox"); strings.TrimSpace(out) != "Ada Lovelace" {
		t.Errorf("the ref commit is by %q", out)
	}
	src, _ = pageOn(t, on(t, grace))
	if _, err := runAndSend(t, grace, "fetch"); err != nil {
		t.Fatal(err)
	}
	personOf(t, messagesOf(t, src, ""), "Ada Lovelace")
}

// Many tabs read and write while a rename changes who the board acts as; for go
// test -race.
func TestMessagesAreReadAndSentBesideARename(t *testing.T) {
	ada, _ := writers(t)
	id := createTicket(t, named(t, ada), "Hers", "--assignee", "grace")
	src, _ := pageOn(t, ada)
	// The branch names a ticket, so sending looks it up.
	gitRun(t, ada, "checkout", "--quiet", "--orphan", "feat/"+strings.ToLower(id[len(id)-6:]))
	done := make(chan error, 4)
	go func() {
		_, err := src.SendMessage(web.Outgoing{To: inbox.Slug("grace"), Text: "beside it"})
		done <- err
	}()
	for range cap(done) - 1 {
		go func() {
			_, err := src.Messages(inbox.Slug("grace"))
			done <- err
		}()
	}
	for left := cap(done); left > 0; {
		src.mu.Lock()
		src.refs.Me = nil // as before a rename
		src.actAsNow()
		src.mu.Unlock()
		select {
		case err := <-done:
			if left--; err != nil {
				t.Error(err)
			}
		case <-time.After(time.Millisecond):
		}
	}
}

func TestATextKeepsItsLinesAndTheirIndentation(t *testing.T) {
	for in, want := range map[string]string{
		"steps:\n  - a\n    b: 1\n":  "steps:\n  - a\n    b: 1",
		"\n\n\tcode\r\n\tmore  \n\n": "\tcode\n\tmore",
		"a\x1b[31m\n \u202eb":        "a\n b",
		"  \n ":                      "",
	} {
		if got := cleanLines(in); got != want {
			t.Errorf("%q: %q; want %q", in, got, want)
		}
	}
}

// Opening the page creates no mailbox. It lists nobody and says how to get one, and
// once there is one it is as with everybody else. Switched off, it says that.
func TestThePageCreatesNoMailbox(t *testing.T) {
	ada, grace := sharedBoard(t)
	typed(t, on(t, grace), "", "mailbox", "on")
	typed(t, named(t, ada), "", "fetch")
	src, _ := pageOn(t, ada)
	for range 2 {
		if m := messagesOf(t, src, ""); len(m.People) > 0 || !strings.Contains(m.Mailbox, "You have no mailbox on this board") {
			t.Fatalf("people %+v, mailbox %q", m.People, m.Mailbox)
		}
	}
	time.Sleep(200 * time.Millisecond) // for a key published beside the page
	if n := strings.Count(peopleOn(t, ada), "jaira-key-v1."); n != 1 {
		t.Fatalf("%d keys on the list, want grace's", n)
	}
	if _, err := src.SendMessage(web.Outgoing{To: inbox.Slug("grace"), Text: "hi"}); err == nil {
		t.Error("sent without a mailbox")
	}
	typed(t, ada, "", "mailbox", "on")
	if m := messagesOf(t, src, ""); len(m.People) != 1 || m.Mailbox != "" {
		t.Errorf("with a mailbox: people %+v, %q", m.People, m.Mailbox)
	}
	typed(t, on(t, grace), "", "mailbox", "off")
	typed(t, on(t, ada), "", "fetch")
	if talk := messagesOf(t, src, inbox.Slug("grace")).Talk; talk == nil || !strings.Contains(talk.Blocked, "grace switched their mailbox off") {
		t.Errorf("grace's is off: %+v", talk)
	}
}
