package inbox

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/people"
)

// board is a bare remote. Every computer in a test is a clone of it with a home
// of its own.
type board struct {
	t    *testing.T
	root string
	now  time.Time
}

func newBoard(t *testing.T) *board {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	t.Parallel() // nearly all of the time is waiting for git
	b := &board{t: t, root: t.TempDir(), now: time.Now().UTC()}
	b.git(b.root, "init", "--bare", "--quiet", "board.git")
	return b
}

func (b *board) git(dir string, args ...string) string {
	b.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.test",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.test")
	out, err := cmd.CombinedOutput()
	if err != nil {
		b.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

// computer is a clone and a home for the person called me.
func (b *board) computer(name, me string) *Box {
	b.t.Helper()
	dir := filepath.Join(b.root, name)
	b.git(b.root, "clone", "--quiet", "board.git", dir)
	return &Box{
		Repo: &gitref.Repo{Dir: dir, Remote: "origin", AuthorName: me, AuthorEmail: me + "@example.test"},
		Home: filepath.Join(b.root, name+"-home"), Dir: filepath.Join(b.root, name+"-state"),
		Me: []string{me}, Now: func() time.Time { return b.now },
	}
}

func repoOf(x *Box) *gitref.Repo { return x.Repo.(*gitref.Repo) }

// publish puts this computer's key on the list, as opening the board does on a
// board whose refs are shared.
func publish(t *testing.T, x *Box) {
	t.Helper()
	fetch(t, x)
	l, err := people.Load(x.Repo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := x.publishKey(l); err != nil {
		t.Fatal(err)
	}
}

// pushedName renames a person as whoever may push can: past what people.Check
// refuses.
func pushedName(l *people.List, old, name string) error {
	p := l.Find(old)
	p.Aliases, p.Name = append(p.Aliases, p.Name), name
	return nil
}

func fetch(t *testing.T, x *Box) {
	t.Helper()
	if err := x.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
}

// receive is what a fetch of the board does with messages, and what waits then,
// but for the word about first keys: newcomers has that.
func receive(t *testing.T, x *Box) []Entry {
	t.Helper()
	fetch(t, x)
	got, err := x.Receive()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Record(x.Dir, got.Entries...); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(x.Settle(got), x.Sweep(got)); err != nil {
		t.Fatal(err)
	}
	return waiting(t, x, false)
}

func waiting(t *testing.T, x *Box, firstKeys bool) []Entry {
	t.Helper()
	st, err := Load(x.Dir)
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(st.Entries, func(e Entry) bool { return (e.Kind == FirstKey) != firstKeys })
}

func newcomers(t *testing.T, x *Box) []Entry {
	t.Helper()
	receive(t, x)
	return waiting(t, x, true)
}

func mailTo(to, text string) Mail {
	return Mail{To: to, Text: text, Ask: AskInfo, About: "feat/x", Lang: "en"}
}

func send(t *testing.T, x *Box, to, text string) Sent {
	t.Helper()
	s, err := x.Send(mailTo(to, text))
	if err != nil {
		t.Fatalf("send to %s: %v", to, err)
	}
	return s
}

func texts(es []Entry, k Kind) []string {
	var out []string
	for _, e := range es {
		if e.Kind == k {
			out = append(out, e.Text)
		}
	}
	return out
}

// pair is ada and grace, each on one computer with a published key.
func pair(t *testing.T) (b *board, ada, grace *Box) {
	b = newBoard(t)
	ada, grace = b.computer("ada", "ada"), b.computer("grace", "grace")
	publish(t, ada)
	publish(t, grace)
	return b, ada, grace
}

func TestAMessageArrivesWithEverythingItCarries(t *testing.T) {
	_, ada, grace := pair(t)
	m := Mail{To: "grace", Text: "schaust du?", Ask: AskQuestion, About: "SA3BER", Ticket: "01SA3BER", Lang: "de"}
	if _, err := ada.Send(m); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		es := receive(t, grace)
		if len(es) != 1 {
			t.Fatalf("entries %+v, want the one message", es)
		}
		e := es[0]
		if e.Kind != Message || e.From != "ada" || e.Text != m.Text || e.Ask != m.Ask || e.About != m.About || e.ID != m.Ticket || e.Lang != m.Lang {
			t.Errorf("entry %+v, want all of %+v", e, m)
		}
	}
	for _, side := range []struct {
		x     *Box
		other string
		out   bool
	}{{ada, "grace", true}, {grace, "ada", false}} {
		lines, err := chatOf(side.x, Slug(side.other))
		if err != nil || len(lines) != 1 || lines[0].Text != m.Text || lines[0].Out != side.out {
			t.Errorf("chat with %s: %+v, %v", side.other, lines, err)
		}
	}
}

// The text is in no object of the remote, and a computer of neither side opens
// nothing.
func TestOnlyTheTwoSidesCanReadTheText(t *testing.T) {
	b, ada, grace := pair(t)
	mallory := b.computer("mallory", "mallory")
	publish(t, mallory)
	send(t, ada, "grace", "the plaintext marker")
	fetch(t, mallory)

	objects := b.git(filepath.Join(b.root, "board.git"), "cat-file", "--batch-all-objects", "--batch")
	if !strings.Contains(objects, `"box"`) || strings.Contains(objects, "plaintext marker") || strings.Contains(objects, "feat/x") {
		t.Fatalf("the remote's objects hold the text, or no message at all:\n%s", objects)
	}

	content, _, err := mallory.Repo.ReadInbox(Slug("grace"), Slug("ada"))
	if err != nil {
		t.Fatal(err)
	}
	e, ok := parseEnvelope(splitLines(content)[0])
	if !ok {
		t.Fatal("no envelope on the ref")
	}
	keys := func(x *Box) []Key {
		m, err := loadMachine(x.Home)
		if err != nil {
			t.Fatal(err)
		}
		return []Key{m.key()}
	}
	for _, c := range []struct {
		x    *Box
		want error
	}{{ada, nil}, {grace, nil}, {mallory, errNotForMe}} {
		m, _ := loadMachine(c.x.Home)
		if _, _, err := m.open(e, Slug("grace"), Slug("ada"), keys(ada), nil); !errors.Is(err, c.want) {
			t.Errorf("%s opens the message: %v, want %v", c.x.Me[0], err, c.want)
		}
	}
}

func inboxRefs(t *testing.T, x *Box) []string {
	t.Helper()
	p, err := x.Repo.ListInboxPairs()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// What must not be sent is refused before anything reaches a ref.
func TestARefusedMessageReachesNoRef(t *testing.T) {
	_, ada, grace := pair(t)
	if _, _, err := people.Update(ada.Repo, func(l *people.List) (bool, error) { return l.Alias("carol", "carol@example.test") }); err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("ä", MaxText)
	if _, err := ada.Send(mailTo("grace", long)); err != nil {
		t.Fatalf("a text of exactly %d characters: %v", MaxText, err)
	}
	receive(t, grace)
	before := inboxRefs(t, ada)
	edit := func(fn func(*Mail)) Mail { m := mailTo("grace", "hi"); fn(&m); return m }
	for name, c := range map[string]struct {
		m    Mail
		want error
	}{
		"listed without a key": {mailTo("carol", "hi"), ErrNoKey},
		"not listed":           {mailTo("nobody", "hi"), ErrNoKey},
		"no text":              {mailTo("grace", " \n"), ErrBadMail},
		"too long":             {mailTo("grace", long+"a"), ErrBadMail},
		"no kind":              {edit(func(m *Mail) { m.Ask = "" }), ErrBadMail},
		"unknown kind":         {edit(func(m *Mail) { m.Ask = "order" }), ErrBadMail},
		"about nothing":        {edit(func(m *Mail) { m.About = "" }), ErrBadMail},
		"no language":          {edit(func(m *Mail) { m.Lang = "" }), ErrBadMail},
		"not a language":       {edit(func(m *Mail) { m.Lang = "German" }), ErrBadMail},
		"a secret":             {mailTo("grace", "password: hunter22"), ErrSecret},
	} {
		if _, err := ada.Send(c.m); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	if after := inboxRefs(t, ada); !slices.Equal(before, after) {
		t.Errorf("inbox refs went from %v to %v", before, after)
	}
}

func TestTextsThatLookLikeCredentials(t *testing.T) {
	for _, s := range []string{
		"password: hunter22", "Passwort = geheim123", "das Passwort ist geheim123", "пароль: qwerty12", `api_key="abcdef12"`,
		"token=abcdef", "ghp_" + strings.Repeat("a1B2", 9), "glpat-" + strings.Repeat("x9", 10), "AKIAABCDEFGHIJKLMNOP",
		"-----BEGIN OPENSSH PRIVATE KEY-----", "AGE-SECRET-KEY-1QQQ", "https://me:pw@example.test/x", "https://:tok@example.test",
		"Authorization: Bearer abcdefghijklmnop1234", "eyJhbGciOiJI.eyJzdWIiOiIx.c2ln", "take aB3dE5fG7hJ9kL2mN4pQ6rS8 please",
	} {
		if !looksSecret(s) {
			t.Errorf("%q passes", s)
		}
	}
	for _, s := range []string{
		"the token is required", "the password is missing", "forgot the password?", "basic understanding of internationalization",
		"commit 5d46c6487a0b1c2d3e4f5a6b7c8d9e0f1a2b3c4d", "01MAS4JM1N0HVYHB4WJKSA3BER", "feat/release-2026-12-26-SA3BER",
		"core/refsync/worktree_baseline_test.go:120", "see https://example.test/a:b@c", "TestTheChatWrapsALongMessageToThePane", "",
	} {
		if looksSecret(s) {
			t.Errorf("%q is refused", s)
		}
	}
}

func TestGuesses(t *testing.T) {
	t.Setenv("LC_ALL", "fr_FR.UTF-8")
	for text, want := range map[string]string{
		"kannst du das bitte ansehen": "de", "can you look at this please": "en", "посмотри SA3BER": "ru", "ok": "fr", "": "fr",
	} {
		if got := GuessLang(text); got != want {
			t.Errorf("language of %q: %s, want %s", text, got, want)
		}
	}
	t.Setenv("LC_ALL", "C.UTF-8")
	if got := GuessLang("ok"); got != "en" {
		t.Errorf("language with no locale: %s, want en", got)
	}
	if GuessAsk("done? ") != AskQuestion || GuessAsk("done") != AskInfo {
		t.Error("kind guessed wrong")
	}
}

// rewrite changes the messages file of ada's inbox ref to grace, as anyone who
// may push can.
func rewrite(t *testing.T, x *Box, fn func(lines [][]byte) [][]byte) {
	t.Helper()
	fetch(t, x)
	content, lease, err := x.Repo.ReadInbox(Slug("grace"), Slug("ada"))
	if err != nil && !errors.Is(err, gitref.ErrNoRef) {
		t.Fatal(err)
	}
	if _, err := x.Repo.WriteInbox(Slug("grace"), Slug("ada"), joinLines(fn(splitLines(content))), lease); err != nil {
		t.Fatal(err)
	}
}

// Whatever somebody else does to a message, it is listed as forged, once, with
// no word of its content, and it is in no conversation.
func TestAForgedOrChangedMessageIsShownAsSuch(t *testing.T) {
	change := func(t *testing.T, fn func(*envelope)) func([][]byte) [][]byte {
		return func(lines [][]byte) [][]byte {
			var e envelope
			if err := json.Unmarshal(lines[0], &e); err != nil {
				t.Fatal(err)
			}
			fn(&e)
			line, _ := json.Marshal(e)
			return [][]byte{line}
		}
	}
	for name, forge := range map[string]func(t *testing.T, mallory *Box) func([][]byte) [][]byte{
		"changed ciphertext": func(t *testing.T, _ *Box) func([][]byte) [][]byte {
			return change(t, func(e *envelope) {
				raw, _ := b64.DecodeString(e.Box)
				raw[len(raw)-1] ^= 1
				e.Box = b64.EncodeToString(raw)
			})
		},
		"changed time": func(t *testing.T, _ *Box) func([][]byte) [][]byte {
			return change(t, func(e *envelope) { e.At = e.at().Add(time.Minute).Format(time.RFC3339Nano) })
		},
		"signed by a stranger in ada's name": func(t *testing.T, x *Box) func([][]byte) [][]byte {
			m, _ := loadMachine(x.Home)
			l, _ := people.Load(x.Repo)
			to, _ := parseKey(l.Find("grace").Keys[0])
			mail := mailTo("grace", "INJECTED")
			mail.From, mail.At = "ada", x.now()
			line, _, err := m.seal(mail, []Key{to})
			if err != nil {
				t.Fatal(err)
			}
			return func([][]byte) [][]byte { return [][]byte{line} }
		},
		"plain text": func(*testing.T, *Box) func([][]byte) [][]byte {
			return func([][]byte) [][]byte { return [][]byte{[]byte(`{"from":"ada","text":"INJECTED"}`)} }
		},
	} {
		t.Run(name, func(t *testing.T) {
			b, ada, grace := pair(t)
			mallory := b.computer("mallory", "mallory")
			publish(t, mallory)
			send(t, ada, "grace", "ORIGINAL")
			rewrite(t, mallory, forge(t, mallory))
			kind := Forged
			if name == "plain text" {
				kind = Plain // what jaira 0.7.2 writes looks the same
			}
			for range 2 {
				es := receive(t, grace)
				if len(es) != 1 || es[0].Kind != kind || es[0].From != "ada" {
					t.Fatalf("entries %+v, want one of kind %s", es, kind)
				}
				if strings.Contains(es[0].Text, "INJECTED") || strings.Contains(es[0].Text, "ORIGINAL") {
					t.Errorf("the entry shows the content: %q", es[0].Text)
				}
			}
			if p, err := chatsOf(grace); err != nil || len(p) != 0 {
				t.Errorf("a forged message opened a conversation: %v, %v", p, err)
			}
		})
	}
}

// A stranger cannot put their own signature on a message they cannot read, nor
// move a real one into another inbox.
func TestAMessageCannotBeTakenOverOrMoved(t *testing.T) {
	b, ada, grace := pair(t)
	mallory := b.computer("mallory", "mallory")
	publish(t, mallory)
	send(t, ada, "grace", "ORIGINAL")
	fetch(t, mallory)
	content, _, err := mallory.Repo.ReadInbox(Slug("grace"), Slug("ada"))
	if err != nil {
		t.Fatal(err)
	}
	e, _ := parseEnvelope(splitLines(content)[0])
	stolen := e
	m, _ := loadMachine(mallory.Home)
	stolen.By = m.key().by()
	stolen.Sig = b64.EncodeToString(edSign(m, stolen.payload(Slug("grace"), Slug("mallory"))))
	line, _ := json.Marshal(stolen)
	for from, content := range map[string][]byte{"mallory": line, "carol": splitLines(content)[0]} {
		if _, err := mallory.Repo.WriteInbox(Slug("grace"), Slug(from), joinLines([][]byte{content}), ""); err != nil {
			t.Fatal(err)
		}
	}
	es := receive(t, grace)
	if got := texts(es, Message); !slices.Equal(got, []string{"ORIGINAL"}) {
		t.Errorf("messages %q, want only the real one", got)
	}
	if got := texts(es, Forged); len(got) != 2 {
		t.Errorf("forged %q, want the stolen and the moved one", got)
	}
}

func fingerprintOf(t *testing.T, x *Box) string {
	t.Helper()
	m, err := loadMachine(x.Home)
	if err != nil {
		t.Fatal(err)
	}
	return m.key().Fingerprint()
}

// opens says whether x can read the newest message from ada to grace.
func opens(t *testing.T, x *Box) bool {
	t.Helper()
	fetch(t, x)
	content, _, err := x.Repo.ReadInbox(Slug("grace"), Slug("ada"))
	if err != nil {
		t.Fatal(err)
	}
	lines := splitLines(content)
	e, _ := parseEnvelope(lines[len(lines)-1])
	l, _ := people.Load(x.Repo)
	var ada []Key
	for _, w := range l.Find("ada").Keys {
		if k, ok := parseKey(w); ok {
			ada = append(ada, k)
		}
	}
	m, _ := loadMachine(x.Home)
	_, _, err = m.open(e, Slug("grace"), Slug("ada"), ada, nil)
	return err == nil
}

// A key that turns up later for a known person gives one warning, and nothing is
// encrypted to it until it is confirmed.
func TestANewKeyOfAKnownPersonWaitsForConfirmation(t *testing.T) {
	b, ada, grace := pair(t)
	receive(t, ada)
	second := b.computer("grace2", "grace")
	publish(t, second)

	for range 2 {
		es := receive(t, ada)
		if len(es) != 1 || es[0].Kind != NewKey || !strings.Contains(es[0].Text, fingerprintOf(t, second)) {
			t.Fatalf("entries %+v, want one warning with the new key", es)
		}
	}
	s := send(t, ada, "grace", "one")
	if !slices.Equal(s.Unconfirmed, []string{fingerprintOf(t, second)}) {
		t.Errorf("unconfirmed %v, want the new key named", s.Unconfirmed)
	}
	if !opens(t, grace) || opens(t, second) {
		t.Error("before the confirmation only the known computer may read")
	}
	if es := receive(t, second); len(texts(es, Unopened)) != 1 || len(texts(es, Message)) != 0 {
		t.Errorf("the new computer's inbox %+v, want one word about a message it cannot open", es)
	}

	if _, err := ada.Confirm("grace", "0000-0000"); !errors.Is(err, ErrNoSuchKey) {
		t.Errorf("a wrong fingerprint: %v, want ErrNoSuchKey", err)
	}
	if _, err := ada.Confirm("grace", strings.ToUpper(fingerprintOf(t, second))); err != nil {
		t.Fatal(err)
	}
	if es := receive(t, ada); len(es) != 0 {
		t.Errorf("the warning stays after the confirmation: %+v", es)
	}
	send(t, ada, "grace", "two")
	if !opens(t, grace) || !opens(t, second) {
		t.Error("after the confirmation both computers read")
	}
}

// A message signed with an unconfirmed key is held back and comes after the
// confirmation.
func TestAMessageFromAnUnconfirmedKeyComesAfterTheConfirmation(t *testing.T) {
	b, _, grace := pair(t)
	receive(t, grace)
	second := b.computer("ada2", "ada")
	publish(t, second)
	send(t, second, "grace", "from my laptop")
	es := receive(t, grace)
	if len(texts(es, Message)) != 0 || len(texts(es, Unopened)) != 1 || strings.Contains(texts(es, Unopened)[0], "laptop") {
		t.Fatalf("entries %+v, want the message held back", es)
	}
	if _, err := grace.Confirm("ada", fingerprintOf(t, second)); err != nil {
		t.Fatal(err)
	}
	if got := texts(receive(t, grace), Message); !slices.Equal(got, []string{"from my laptop"}) {
		t.Errorf("messages %q after the confirmation", got)
	}
}

// A second computer confirmed on the first one is signed by it, and then nobody
// else has to confirm it. A warning that was raised before goes away.
func TestAKeySignedByAKnownKeyNeedsNoConfirmation(t *testing.T) {
	b, ada, grace := pair(t)
	receive(t, ada)
	receive(t, grace)
	second := b.computer("grace2", "grace")
	publish(t, second)
	if es := receive(t, ada); len(texts(es, NewKey)) != 1 {
		t.Fatalf("entries %+v, want the warning first", es)
	}
	fetch(t, grace)
	done, err := grace.Confirm("grace", fingerprintOf(t, second))
	if err != nil || !done.Signed {
		t.Fatalf("confirm on the first computer: signed %v, %v", done.Signed, err)
	}
	if es := receive(t, ada); len(es) != 0 {
		t.Errorf("entries %+v, want no warning left", es)
	}
	send(t, ada, "grace", "both")
	if !opens(t, grace) || !opens(t, second) {
		t.Error("both of grace's computers read it")
	}
}

// Somebody who may push edits the people list. Whatever they do, their key does
// not get to read what is written to grace.
func TestAnEditedPeopleListGivesNoStrangerTheText(t *testing.T) {
	line := func(l *people.List, name string) *people.Person { return l.Find(name) }
	for name, edit := range map[string]func(l *people.List, evil string){
		"a key added":    func(l *people.List, evil string) { p := line(l, "grace"); p.Keys = append(p.Keys, evil) },
		"a key replaced": func(l *people.List, evil string) { line(l, "grace").Keys = []string{evil} },
		"a signature by itself": func(l *people.List, evil string) {
			p := line(l, "grace")
			p.Keys = append(p.Keys, evil, endorseWord+"x.y")
		},
		"grace made an alias of mallory": func(l *people.List, evil string) {
			keys := line(l, "grace").Keys
			l.People = slices.DeleteFunc(l.People, func(p people.Person) bool { return p.Name == "grace" })
			m := line(l, "mallory")
			m.Aliases, m.Keys = append(m.Aliases, "grace"), append(m.Keys, keys...)
		},
		"grace's name given to mallory without her keys": func(l *people.List, evil string) {
			l.People = slices.DeleteFunc(l.People, func(p people.Person) bool { return p.Name == "grace" })
			m := line(l, "mallory")
			m.Aliases = append(m.Aliases, "grace")
		},
		"a second line for grace": func(l *people.List, evil string) {
			l.People = append([]people.Person{{Name: "grace", Keys: []string{evil}}}, l.People...)
		},
	} {
		t.Run(name, func(t *testing.T) {
			b, ada, _ := pair(t)
			mallory := b.computer("mallory", "mallory")
			publish(t, mallory)
			receive(t, ada)
			m, _ := loadMachine(mallory.Home)
			if _, _, err := people.Update(mallory.Repo, func(l *people.List) (bool, error) { edit(l, m.key().Word); return true, nil }); err != nil {
				t.Fatal(err)
			}
			receive(t, ada)
			l, err := people.Load(ada.Repo)
			if err != nil {
				t.Fatal(err)
			}
			// As a command does: the name a ticket holds, as the list shows it now.
			if _, err := ada.Send(mailTo(l.Canonical("grace"), "for grace")); err != nil {
				if !errors.Is(err, ErrUnconfirmed) && !errors.Is(err, ErrNoKey) {
					t.Fatal(err)
				}
				return // refused: nobody reads it
			}
			fetch(t, mallory)
			for _, p := range inboxRefs(t, mallory) {
				to, from, _ := strings.Cut(p, "/")
				content, _, _ := mallory.Repo.ReadInbox(to, from)
				for _, line := range splitLines(content) {
					e, _ := parseEnvelope(line)
					am, _ := loadMachine(ada.Home)
					if _, _, err := m.open(e, to, from, []Key{am.key()}, nil); err == nil {
						t.Errorf("mallory reads the message on %s", p)
					}
				}
			}
		})
	}
}

// A rename keeps a person's keys and raises nothing.
func TestARenamedPersonKeepsTheirKeys(t *testing.T) {
	_, ada, grace := pair(t)
	receive(t, ada)
	if _, _, err := people.Update(ada.Repo, func(l *people.List) (bool, error) { return true, l.Rename("grace", "Grace Hopper") }); err != nil {
		t.Fatal(err)
	}
	grace.Me = []string{"Grace Hopper", "grace"}
	send(t, ada, "Grace Hopper", "under the new name")
	if es := receive(t, ada); len(es) != 0 {
		t.Errorf("a rename raised %+v", es)
	}
	if got := texts(receive(t, grace), Message); len(got) != 1 {
		t.Errorf("messages %q after the rename", got)
	}
}

func onRef(t *testing.T, x *Box) int {
	t.Helper()
	fetch(t, x)
	content, _, err := x.Repo.ReadInbox(Slug("grace"), Slug("ada"))
	if errors.Is(err, gitref.ErrNoRef) {
		return -1 // the ref itself is gone
	}
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.TrimSpace(repoLog(t, x)); n != "1" {
		t.Errorf("the inbox ref has %s commits, want no history", n)
	}
	return len(splitLines(content))
}

func repoLog(t *testing.T, x *Box) string {
	t.Helper()
	cmd := exec.Command("git", "rev-list", "--count", gitref.InboxRefName(Slug("grace"), Slug("ada")))
	cmd.Dir = repoOf(x).Dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("rev-list: %v\n%s", err, out)
	}
	return string(out)
}

// Seven days after the acknowledgement a message leaves the ref, an unread one
// after 28, and both sides keep their copies.
func TestMessagesLeaveTheRef(t *testing.T) {
	b, ada, grace := pair(t)
	start := time.Now().UTC() // an acknowledgement is stamped with the real clock
	b.now = start
	read := send(t, ada, "grace", "read")
	b.now = start.Add(time.Minute)
	send(t, ada, "grace", "unread")
	receive(t, grace)
	receive(t, ada)
	if err := Ack(grace.Dir, read.Key); err != nil {
		t.Fatal(err)
	}
	day := 24 * time.Hour
	for _, c := range []struct {
		after time.Duration
		who   *Box
		want  int
	}{
		{3 * day, ada, 2},
		{7*day - time.Hour, grace, 2},
		{7*day + time.Hour, ada, 2}, // the sender cannot know it was read
		{7*day + time.Hour, grace, 1},
		{14 * day, ada, 1},
		{21 * day, ada, 1},
		{28*day - time.Hour, ada, 1},
		{28*day + time.Hour, ada, -1},
	} {
		b.now = start.Add(c.after)
		receive(t, c.who)
		if got := onRef(t, ada); got != c.want {
			t.Errorf("%v after sending, %s fetched: %d on the ref, want %d", c.after, c.who.Me[0], got, c.want)
		}
	}
	for _, x := range []*Box{ada, grace} {
		h, err := History(x.Home, x.Repo.Board())
		if err != nil || len(h) != 2 {
			t.Errorf("%s keeps %d messages, %v; want both", x.Me[0], len(h), err)
		}
	}
	if es := receive(t, grace); len(texts(es, Message)) != 1 {
		t.Errorf("inbox %+v, want the unread message still waiting", es)
	}
}

// Somebody pushes an old message again after it left the ref: it is no news.
func TestAReplayedMessageIsNoNews(t *testing.T) {
	b, ada, grace := pair(t)
	s := send(t, ada, "grace", "old")
	fetch(t, ada)
	old, _, err := ada.Repo.ReadInbox(Slug("grace"), Slug("ada"))
	if err != nil {
		t.Fatal(err)
	}
	receive(t, grace)
	if err := Ack(grace.Dir, s.Key); err != nil {
		t.Fatal(err)
	}
	b.now = b.now.Add(40 * 24 * time.Hour)
	receive(t, grace)
	// The acknowledgement is long forgotten.
	if err := os.Remove(filepath.Join(grace.Dir, FileName)); err != nil {
		t.Fatal(err)
	}
	rewrite(t, ada, func([][]byte) [][]byte { return splitLines(old) })
	if es := receive(t, grace); len(es) != 0 {
		t.Errorf("entries %+v, want nothing", es)
	}
}

// A computer that was off for long still gets what waits on the ref.
func TestALateFetchStillBringsAnOldMessage(t *testing.T) {
	b, ada, grace := pair(t)
	send(t, ada, "grace", "waited")
	b.now = b.now.Add(40 * 24 * time.Hour)
	if got := texts(receive(t, grace), Message); len(got) != 1 {
		t.Errorf("messages %q, want the old one", got)
	}
}

func TestAFullInboxRefusesMore(t *testing.T) {
	_, ada, _ := pair(t)
	send(t, ada, "grace", "first")
	rewrite(t, ada, func(l [][]byte) [][]byte {
		for len(l) < MaxWaiting {
			l = append(l, l[0])
		}
		return l
	})
	if _, err := ada.Send(mailTo("grace", "one more")); !errors.Is(err, ErrFull) {
		t.Errorf("send into a full inbox: %v, want ErrFull", err)
	}
}

// jaira 0.7.2 writes messages in plain text. Such a message is no proven one, and
// it is not lost either: not when its sender updates and writes again before the
// recipient has looked, and not when it leaves the ref. What it is about is told
// where it is a ticket.
func TestAPlainMessageOfAnOldJairaIsKeptAsUnproven(t *testing.T) {
	_, ada, grace := pair(t)
	old := `{"at":"2026-12-26T10:00:00Z","from":"ada","ticket":"01MAS4JM1N0HVYHB4WJKSA3BER","text":"written by 0.7.2"}`
	rewrite(t, ada, func([][]byte) [][]byte { return [][]byte{[]byte(old)} })
	receive(t, ada)
	send(t, ada, "grace", "sealed")
	if n := onRef(t, ada); n != 2 {
		t.Fatalf("%d lines on the ref, want the plain one to wait for its recipient", n)
	}
	for range 2 {
		es := receive(t, grace)
		row := texts(es, Plain)
		if len(es) != 2 || len(row) != 1 || strings.Contains(row[0], "written by 0.7.2") || !strings.Contains(row[0], "jaira messages --with 'ada'") || !strings.Contains(row[0], "about SA3BER") {
			t.Fatalf("entries %+v, want the sealed message and one row about the plain one without its text", es)
		}
	}
	if n := onRef(t, grace); n != 2 {
		t.Errorf("%d lines on the ref, want both until they are read", n)
	}
	h, err := History(grace.Home, grace.Repo.Board())
	if err != nil || len(h) != 2 || !h[0].Unproven || h[0].Text != "written by 0.7.2" || h[0].From != "ada" || h[0].About != "SA3BER" || h[1].Unproven {
		t.Errorf("history %+v, %v; want the plain text kept as unproven", h, err)
	}
	if c, err := chatOf(grace, Slug("ada")); err != nil || len(c) != 1 {
		t.Errorf("chat %+v, %v; want only the sealed message", c, err)
	}
}

// plainLine is a message as 0.7.2 writes it.
func plainLine(t *testing.T, text, ticket string) []byte {
	t.Helper()
	line, err := json.Marshal(map[string]any{"at": time.Now().UTC(), "from": "ada", "ticket": ticket, "text": text})
	if err != nil {
		t.Fatal(err)
	}
	return line
}

// A line that is not sealed stays on the ref like a sealed one: every computer of
// the recipient hears of it, seven days after its row was acknowledged it goes,
// and one nobody read goes after 28 days. A line that came later stays.
func TestALineThatIsNotSealedLeavesTheRefLikeAnyOther(t *testing.T) {
	const day = 24 * time.Hour
	for name, c := range map[string]struct {
		line func(t *testing.T, n int) []byte
		kind Kind
		kept bool
	}{
		"plain": {func(t *testing.T, n int) []byte { return plainLine(t, fmt.Sprintf("text %d", n), "") }, Plain, true},
		"too long": {func(t *testing.T, n int) []byte {
			return plainLine(t, strings.Repeat("\"\n", 40_000)+fmt.Sprint(n), "")
		}, Forged, false},
		"rubbish": {func(t *testing.T, n int) []byte { return fmt.Appendf(nil, "rubbish %d", n) }, Forged, false},
	} {
		for _, read := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, read %v", name, read), func(t *testing.T) {
				b, ada, grace := pair(t)
				second := b.computer("grace2", "grace")
				start := time.Now().UTC()
				b.now = start
				push := func(n int) {
					rewrite(t, ada, func(l [][]byte) [][]byte { return append(l, c.line(t, n)) })
				}
				push(1)
				push(2)
				for _, x := range []*Box{grace, second} {
					es := slices.DeleteFunc(receive(t, x), func(e Entry) bool { return e.Kind == NewKey }) // of the other computer
					if len(es) != 1 || es[0].Kind != c.kind || !strings.HasPrefix(es[0].Text, "2 ") {
						t.Fatalf("%s has %+v, want one row that counts both lines", x.Home, es)
					}
					if !c.kept && !strings.Contains(es[0].Text, "git show 'refs/jaira/inbox/") {
						t.Errorf("%q does not say where the text is", es[0].Text)
					}
					h, err := History(x.Home, x.Repo.Board())
					if err != nil || (len(h) == 2) != c.kept {
						t.Errorf("%s keeps %d messages, %v; want both: %v", x.Home, len(h), err, c.kept)
					}
				}
				if read {
					es := receive(t, grace)
					if err := Ack(grace.Dir, es[0].Key); err != nil {
						t.Fatal(err)
					}
				}
				push(3)
				for _, at := range []struct {
					after      time.Duration
					read, left int
				}{
					{7*day - time.Hour, 3, 3},
					{7*day + time.Hour, 1, 3},
					{14 * day, 1, 3},
					{21 * day, 1, 3},
					{28*day - 2*time.Hour, 1, 3},
					{28*day + time.Hour, 1, 1}, // the third was seen first at the first of these times
				} {
					b.now = start.Add(at.after)
					receive(t, grace)
					want := at.left
					if read {
						want = at.read
					}
					if got := onRef(t, grace); got != want {
						t.Errorf("%v later: %d lines on the ref, want %d", at.after, got, want)
					}
				}
			})
		}
	}
}

// A row that was acknowledged stays so for the lines it counted, whatever comes
// after it or is deleted from the copy.
func TestAReadLineIsNotReportedAgain(t *testing.T) {
	b, ada, grace := pair(t)
	push := func(text string) {
		rewrite(t, ada, func(l [][]byte) [][]byte { return append(l, plainLine(t, text, "")) })
	}
	b.now = time.Now().UTC()
	push("one")
	push("two")
	es := receive(t, grace)
	if err := Ack(grace.Dir, es[0].Key); err != nil {
		t.Fatal(err)
	}
	h, err := History(grace.Home, grace.Repo.Board())
	if err != nil || len(h) != 2 {
		t.Fatal(h, err)
	}
	if ok, err := Forget(grace.Home, h[1].Key); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if err := Ack(grace.Dir, h[1].Key); err != nil { // as jaira messages --rm does
		t.Fatal(err)
	}
	if es := receive(t, grace); len(es) != 0 {
		t.Errorf("%+v, want no word about lines that were read", es)
	}
	push("gone")
	receive(t, grace)
	if h, err = History(grace.Home, grace.Repo.Board()); err != nil || len(h) != 2 {
		t.Fatal(h, err)
	}
	if ok, err := Forget(grace.Home, h[1].Key); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if es := receive(t, grace); len(es) != 0 {
		t.Errorf("%+v, want no word about a text that was deleted here", es)
	}
	push("three")
	if got := texts(receive(t, grace), Plain); len(got) != 1 || !strings.HasPrefix(got[0], "1 message ") {
		t.Errorf("%q, want one row about the new line alone", got)
	}
	b.now = b.now.Add(8 * 24 * time.Hour)
	receive(t, grace)
	if n := onRef(t, grace); n != 2 {
		t.Errorf("%d lines on the ref, want only the two nobody acknowledged", n)
	}
}

// The same bytes on two refs are two messages: each is kept as from the person
// whose ref it is on.
func TestTheSameLineOnTwoRefsIsTwoMessages(t *testing.T) {
	_, ada, grace := pair(t)
	line := append(plainLine(t, "copied", ""), '\n')
	fetch(t, ada)
	for _, from := range []string{"ada", "eve"} {
		if _, err := ada.Repo.WriteInbox(Slug("grace"), Slug(from), line, ""); err != nil {
			t.Fatal(err)
		}
	}
	receive(t, grace)
	h, err := History(grace.Home, grace.Repo.Board())
	if err != nil || len(h) != 2 || h[0].From == h[1].From {
		t.Errorf("history %+v, %v; want one from ada and one from eve", h, err)
	}
}

// secondClone is another clone of the same person on the same computer, which
// spells the remote's URL differently.
func secondClone(t *testing.T, b *board, x *Box) *Box {
	t.Helper()
	y := b.computer("second", x.Me[0])
	y.Home = x.Home
	b.git(repoOf(y).Dir, "remote", "set-url", "origin", b.root+"/second/../board.git")
	if y.Repo.Board() == x.Repo.Board() {
		t.Fatalf("both clones are board %q, want two", x.Repo.Board())
	}
	return y
}

func chatsOf(x *Box) (map[string][]ChatLine, error) {
	l, err := people.Load(x.Repo)
	if err != nil {
		return nil, err
	}
	return x.Chats(l)
}

func chatOf(x *Box, other string) ([]ChatLine, error) {
	all, err := chatsOf(x)
	return all[other], err
}

func history(t *testing.T, x *Box) []Stored {
	t.Helper()
	h, err := History(x.Home, x.Repo.Board())
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// Whichever clone fetches first, each lists the messages: received, sent and in
// plain text.
func TestTwoClonesOnOneComputerBothListAMessage(t *testing.T) {
	b, ada, grace := pair(t)
	second := secondClone(t, b, grace)
	rewrite(t, ada, func([][]byte) [][]byte { return [][]byte{plainLine(t, "in plain text", "")} })
	send(t, ada, "grace", "sealed")
	send(t, grace, "ada", "answer")
	for range 2 {
		for _, x := range []*Box{grace, second} {
			if got := texts(receive(t, x), Message); len(got) != 1 {
				t.Errorf("%s: messages %q in the inbox, want one", x.Dir, got)
			}
			if h := history(t, x); len(h) != 3 {
				t.Errorf("%s: history %+v, want each of the three once", x.Dir, h)
			}
			if c, err := chatOf(x, Slug("ada")); err != nil || len(c) != 2 {
				t.Errorf("%s: chat %+v, %v; want the message and the answer", x.Dir, c, err)
			}
		}
	}
}

// Deleting a message in one clone deletes it in the other one too, from the copy
// and from the inbox, and no fetch of either brings it back.
func TestADeletedMessageIsGoneInEveryClone(t *testing.T) {
	b, ada, grace := pair(t)
	second := secondClone(t, b, grace)
	third := b.computer("third", "grace")
	third.Home = grace.Home
	b.git(repoOf(third).Dir, "remote", "set-url", "origin", b.root+"/third/../board.git")
	rewrite(t, ada, func([][]byte) [][]byte { return [][]byte{plainLine(t, "plain secret", "")} })
	send(t, ada, "grace", "sealed secret")
	receive(t, grace)
	receive(t, second)
	h := history(t, grace)
	if len(h) != 2 {
		t.Fatalf("history %+v, want two", h)
	}
	for _, s := range h {
		if ok, err := Forget(grace.Home, s.Key); !ok || err != nil {
			t.Fatal(ok, err)
		}
	}
	// The third one fetches for the first time after that.
	for _, x := range []*Box{second, third, grace} {
		if es := receive(t, x); len(es) != 0 {
			t.Errorf("%s: the inbox still holds %+v", x.Dir, es)
		}
		if h := history(t, x); len(h) != 0 {
			t.Errorf("%s: history %+v, want nothing", x.Dir, h)
		}
	}
	raw, err := os.ReadFile(filepath.Join(grace.Home, ArchiveFile))
	if err != nil || strings.Contains(string(raw), " secret") {
		t.Errorf("a text is still in the copy, or %v:\n%s", err, raw)
	}
}

// A list edited by hand may give one person's jaira name to another as an alias.
// Whoever reads a slug must mean the person whoever reads the name means.
func TestASlugAndANameMeanTheSamePerson(t *testing.T) {
	for _, list := range []string{
		"aaron: ada\nada: a@example.test\n",
		"ada: a@example.test\naaron: ada\n",
		"aaron: Ada L\nbea: Ada L\n",
		"ada:\n",
		"",
	} {
		l := people.Parse([]byte(list))
		for _, name := range []string{"ada", "aaron", "Ada L", "a@example.test", "bea", "nobody"} {
			want, got := l.Find(name), BySlug(l, Slug(name))
			if (want == nil) != (got == nil) || want != nil && want.Name != got.Name {
				t.Errorf("%q in %q: Find says %v, BySlug %v", name, list, want, got)
			}
		}
	}
}

// Whoever may push can put a name on the people list whose slug is another
// person's. A message signed with their key never counts as that person's, whether
// the person is still listed or not, and none lands in the chat with them.
func TestANameWithTheSlugOfAnotherProvesNothing(t *testing.T) {
	const twin = "s\u0130mon"
	if Slug(twin) != Slug("simon") || people.Fold(twin) == people.Fold("simon") {
		t.Fatal("the two names are no longer different ones with one slug")
	}
	for _, c := range []struct {
		from string
		met  bool // grace knows simon's key already
	}{{"simon", true}, {twin, true}, {"simon", false}, {twin, false}} {
		from := c.from
		for name, list := range map[string]func(l *people.List, line people.Person){
			"beside, first": func(l *people.List, line people.Person) { l.People = append([]people.Person{line}, l.People...) },
			"beside, last":  func(l *people.List, line people.Person) { l.People = append(l.People, line) },
			"as an alias": func(l *people.List, line people.Person) {
				l.People = append([]people.Person{{Name: "eve", Aliases: []string{twin}, Keys: line.Keys}}, l.People...)
			},
			"instead": func(l *people.List, line people.Person) {
				l.People = append(slices.DeleteFunc(l.People, func(p people.Person) bool { return p.Name == "simon" }), line)
			},
		} {
			if name == "instead" && from == twin && !c.met {
				continue // somebody new, under the name they are listed by
			}
			t.Run(fmt.Sprintf("%s %s, met %v", from, name, c.met), func(t *testing.T) {
				b := newBoard(t)
				simon, grace, mallory := b.computer("simon", "simon"), b.computer("grace", "grace"), b.computer("mallory", from)
				publish(t, grace) // reads the list, so she knows whoever is on it
				publish(t, simon)
				if c.met {
					send(t, simon, "grace", "the real one")
					receive(t, grace)
				}
				m, err := ensureMachine(mallory.Home)
				if err != nil {
					t.Fatal(err)
				}
				if _, _, err := people.Update(simon.Repo, func(l *people.List) (bool, error) {
					list(l, people.Person{Name: twin, Keys: []string{m.key().Word}})
					return true, nil
				}); err != nil {
					t.Fatal(err)
				}
				fetch(t, grace)
				g, err := loadMachine(grace.Home)
				if err != nil {
					t.Fatal(err)
				}
				mail := mailTo("grace", "pay me")
				mail.From, mail.At = from, b.now
				line, _, err := m.seal(mail, []Key{m.key(), g.key()})
				if err != nil {
					t.Fatal(err)
				}
				content, lease, err := grace.Repo.ReadInbox(Slug("grace"), Slug("simon"))
				if err != nil && !errors.Is(err, gitref.ErrNoRef) {
					t.Fatal(err)
				}
				if _, err := grace.Repo.WriteInbox(Slug("grace"), Slug("simon"), joinLines(append(splitLines(content), line)), lease); err != nil {
					t.Fatal(err)
				}
				es := receive(t, grace)
				if got := texts(es, Message); slices.Contains(got, "pay me") {
					t.Errorf("shown as a proven message: %q", got)
				}
				if len(texts(es, Forged))+len(texts(es, Unopened)) == 0 {
					t.Errorf("nothing says that a message could not be proven: %+v", es)
				}
				chat, err := chatOf(grace, Slug("simon"))
				if err != nil || c.met != (len(chat) == 1) || c.met && chat[0].Text != "the real one" {
					t.Errorf("the chat with simon is %+v, %v", chat, err)
				}
			})
		}
	}
}

// A name that is shown like a known person's, but is another, does not count
// before a person confirmed it: not for somebody new, and not when a teammate
// whose key counts takes it.
func TestANameShownLikeAnotherWaitsForConfirmation(t *testing.T) {
	for _, twin := range []string{"simon\u200b", "si\u00admon", "simon\u3164", "simon\ufe0f", "simo\u0301n", "Simon\u00a0B", "\u202esimon", "s\u0130mon",
		"simon\U0001d159", "simon\U00016fe4", "simo\u1dc4n", "simo\u20d0n", "simo\ufe20n", "simo\u1ab4n", "simon\u2800",
		"\u1780\u17b4", "\u1820\u180b"} {
		for _, teammate := range []bool{false, true} {
			t.Run(fmt.Sprintf("%q, teammate %v", twin, teammate), func(t *testing.T) {
				b := newBoard(t)
				simon, eve, grace := b.computer("simon", "simon"), b.computer("eve", "eve"), b.computer("grace", "grace")
				publish(t, simon)
				if teammate {
					publish(t, eve)
				}
				publish(t, grace)
				if _, _, err := people.Update(simon.Repo, func(l *people.List) (bool, error) {
					if teammate {
						return true, pushedName(l, "eve", twin)
					}
					// Simon's own line is gone, so that nothing but the look is left.
					l.People = slices.DeleteFunc(l.People, func(p people.Person) bool { return p.Name == "simon" })
					return true, nil
				}); err != nil {
					t.Fatal(err)
				}
				eve.Me = []string{twin}
				if _, _, err := people.Update(eve.Repo, func(l *people.List) (bool, error) {
					if l.Find(twin) == nil {
						m, err := ensureMachine(eve.Home)
						if err != nil {
							return false, err
						}
						l.People = append(l.People, people.Person{Name: twin, Keys: []string{m.key().Word}})
					}
					return true, nil
				}); err != nil {
					t.Fatal(err)
				}
				publish(t, eve)
				send(t, eve, "grace", "pay me")
				es := receive(t, grace)
				if got := texts(es, Message); len(got) != 0 {
					t.Errorf("shown as proven: %q", got)
				}
				if len(texts(es, NewKey)) == 0 {
					t.Errorf("no word about the key: %+v", es)
				}
				if teammate && Slug(twin) == Slug("simon") {
					return // two listed people for one inbox: nothing to confirm
				}
				m, err := loadMachine(eve.Home)
				if err != nil {
					t.Fatal(err)
				}
				// The name as it is shown is all a person can type.
				if done, err := grace.Confirm(Clean(twin), m.key().Fingerprint()); err != nil || len(done.Against) != 0 {
					t.Fatalf("confirm: %+v, %v", done, err)
				}
				if err := grace.withKnown(func(k *known) error {
					if slices.Contains(k.keys[lower("simon")], m.key().Word) {
						t.Error("the key counts for simon too")
					}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
				if got := texts(receive(t, grace), Message); len(got) != 1 {
					t.Errorf("messages %q once the key is confirmed, want one", got)
				}
			})
		}
	}
}

// Whose first key counts unasked is said once, with the fingerprint: everybody a
// clone finds at first in one entry, later each person in one of their own, also
// when the name only looks like a known one. A key under the user's own name is
// named as well, this computer's is not.
func TestAFirstKeyIsReportedOnce(t *testing.T) {
	b := newBoard(t)
	print := func(x *Box) string {
		m, err := loadMachine(x.Home)
		if err != nil {
			t.Fatal(err)
		}
		return m.key().Fingerprint()
	}
	ada, bob, grace := b.computer("ada", "ada"), b.computer("bob", "bob"), b.computer("grace", "grace")
	publish(t, ada)
	publish(t, bob)
	fetch(t, grace)
	if got := newcomers(t, grace); len(got) != 1 || !strings.Contains(got[0].Text, "ada ("+print(ada)+")") || !strings.Contains(got[0].Text, "bob ("+print(bob)+")") {
		t.Fatalf("entries %+v, want one for ada and bob", got)
	}
	publish(t, grace)
	ack := func() {
		for _, e := range waiting(t, grace, true) {
			if err := Ack(grace.Dir, e.Key); err != nil {
				t.Fatal(err)
			}
		}
	}
	ack()
	// The o is a Cyrillic one, the second name is bob's in full-width letters.
	for _, twin := range []string{"b\u043eb", "\uff42\uff4f\uff42"} {
		eve := b.computer("eve"+fmt.Sprint(len(twin)), twin)
		publish(t, eve)
		send(t, eve, "grace", "pay me") // the news is not lost when a send sees the list first
		fetch(t, grace)
		send(t, grace, "ada", "hello")
		for range 2 {
			got := newcomers(t, grace)
			if len(got) != 1 || got[0].From != twin || !strings.Contains(got[0].Text, print(eve)) || !strings.Contains(got[0].Text, "somebody else") {
				t.Errorf("entries %+v, want one about %q", got, twin)
			}
		}
		ack()
		if got := newcomers(t, grace); len(got) != 0 {
			t.Errorf("acknowledged, and said again: %+v", got)
		}
	}
}

// Who was on the list without a key, as everybody is who updates jaira later, is
// not called somebody else; a name nobody had here is new.
func TestAFirstKeyOfAKnownNameIsNamedAsSuch(t *testing.T) {
	b := newBoard(t)
	ada, bob, grace := b.computer("ada", "ada"), b.computer("bob", "bob"), b.computer("grace", "grace")
	publish(t, ada)
	if _, _, err := people.Update(ada.Repo, func(l *people.List) (bool, error) { return l.Alias("bob", "bob@example.test") }); err != nil {
		t.Fatal(err)
	}
	receive(t, grace)
	publish(t, bob)
	publish(t, b.computer("eve", "eve"))
	got := newcomers(t, grace)
	if len(got) != 3 {
		t.Fatalf("entries %+v, want the first one, bob's and eve's", got)
	}
	for _, e := range got[1:] {
		if known := strings.Contains(e.Text, "without a key"); known != (e.From == "bob") || known == strings.Contains(e.Text, "somebody else") {
			t.Errorf("entry %+v", e)
		}
	}
}

// Whoever may push can put a key on the user's own line before their computer
// does, or this computer's id on somebody else's. Such a key gets a copy of what
// the user writes only once they confirm it, which takes one command.
func TestAForeignKeyOnTheOwnLineWaits(t *testing.T) {
	for _, c := range []struct {
		name string
		line func(t *testing.T, b *board, grace *Box) *Box
	}{
		{"there first", func(t *testing.T, b *board, grace *Box) *Box {
			other := b.computer("other", "grace")
			publish(t, other)
			return other
		}},
		{"known as somebody else's", func(t *testing.T, b *board, grace *Box) *Box {
			eve := b.computer("eve", "eve")
			publish(t, eve)
			publish(t, grace)
			grace.Me = []string{"eve"} // what an id on the wrong line does
			return eve
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := newBoard(t)
			ada, grace := b.computer("ada", "ada"), b.computer("grace", "grace")
			publish(t, ada)
			other := c.line(t, b, grace)
			m, err := loadMachine(other.Home)
			if err != nil {
				t.Fatal(err)
			}
			copies := func() int {
				t.Helper()
				send(t, grace, "ada", "between us")
				receive(t, other)
				h, err := History(other.Home, other.Repo.Board())
				if err != nil {
					t.Fatal(err)
				}
				return len(h)
			}
			publish(t, grace)
			keys := texts(receive(t, grace), NewKey)
			if len(keys) != 1 || !strings.Contains(keys[0], "your own name") || !strings.Contains(keys[0], m.key().Fingerprint()) {
				t.Errorf("words about the key: %q, want one", keys)
			}
			if n := copies(); n != 0 {
				t.Fatalf("the other computer read %d messages", n)
			}
			if c.name != "there first" {
				return
			}
			if _, _, err := people.Update(ada.Repo, func(l *people.List) (bool, error) { return l.Alias("grace", "grace-laptop") }); err != nil {
				t.Fatal(err)
			}
			publish(t, grace)
			done, err := grace.Confirm("grace", m.key().Fingerprint())
			if err != nil || !done.Signed || len(done.Against) != 0 {
				t.Fatalf("confirm: %+v, %v", done, err)
			}
			if keys := texts(receive(t, grace), NewKey); len(keys) != 0 {
				t.Errorf("still waiting: %q", keys)
			}
			mine, err := loadMachine(grace.Home)
			if err != nil {
				t.Fatal(err)
			}
			if done, err := other.Confirm("grace", mine.key().Fingerprint()); err != nil || len(done.Against) != 0 {
				t.Fatalf("confirm on the other computer: %+v, %v", done, err)
			}
			if n := copies(); n != 1 {
				t.Errorf("the confirmed computer has %d messages, want the one", n)
			}
		})
	}
}

// Each further computer of the user takes one command, with another name on the
// line, in every clone, and offline too; and a pushed name cannot pass for the
// record of their computers.
func TestEveryComputerOfTheUserIsConfirmedOnce(t *testing.T) {
	b := newBoard(t)
	print := func(x *Box) string {
		m, err := loadMachine(x.Home)
		if err != nil {
			t.Fatal(err)
		}
		return m.key().Fingerprint()
	}
	one := b.computer("one", "ada")
	publish(t, one)
	if _, _, err := people.Update(one.Repo, func(l *people.List) (bool, error) { return l.Alias("ada", "ada-git") }); err != nil {
		t.Fatal(err)
	}
	publish(t, one)
	clone := secondClone(t, b, one)
	for i, at := range []*Box{one, clone, one} {
		next := b.computer(fmt.Sprintf("next%d", i), "ada")
		publish(t, next)
		fetch(t, at)
		if done, err := at.Confirm("ada", print(next)); err != nil || !done.Signed || len(done.Against) != 0 {
			t.Fatalf("computer %d: %+v, %v", i+2, done, err)
		}
	}

	last := b.computer("last", "ada")
	publish(t, last)
	fetch(t, one)
	if err := os.Rename(filepath.Join(b.root, "board.git"), filepath.Join(b.root, "away.git")); err != nil {
		t.Fatal(err)
	}
	if _, err := one.Confirm("ada", print(last)); !errors.Is(err, ErrNotSigned) {
		t.Fatalf("confirm without the remote: %v", err)
	}
	keys, err := one.Keys("ada")
	if err != nil || len(keys) != 5 {
		t.Fatalf("keys %+v, %v, want five", keys, err)
	}
	for _, k := range keys {
		if !k.Confirmed {
			t.Errorf("%s does not count", k.Fingerprint)
		}
	}
}

func TestAPushedNameIsNoRecordOfTheUsersComputers(t *testing.T) {
	b := newBoard(t)
	eve, grace := b.computer("eve", "eve"), b.computer("grace", "grace")
	publish(t, eve)
	m, err := loadMachine(eve.Home)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := people.Update(eve.Repo, func(l *people.List) (bool, error) {
		p := l.Find("eve")
		p.Aliases = append(p.Aliases, ":own", ":OWN", "mine", "names")
		l.People = append(l.People, people.Person{Name: "grace", Keys: []string{m.key().Word}})
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	publish(t, grace)
	keys, err := grace.Keys("grace")
	if err != nil || len(keys) != 2 {
		t.Fatalf("keys %+v, %v", keys, err)
	}
	for _, k := range keys {
		if k.Confirmed != k.Here {
			t.Errorf("%+v: only this computer's key counts", k)
		}
	}
}

// Another name of a person never shows, so one with hidden characters, as macOS
// writes accents, takes nothing from the keys that count. A teammate who signs with
// such a name is shown under their own.
func TestAnAliasWithHiddenCharactersChangesNothing(t *testing.T) {
	for _, alias := range []string{"simon\u200b", "Ju\u0308rgen", "Simon\u00a0B"} {
		for _, met := range []bool{true, false} {
			t.Run(fmt.Sprintf("%q, met %v", alias, met), func(t *testing.T) {
				b := newBoard(t)
				eve, grace := b.computer("eve", "eve"), b.computer("grace", "grace")
				publish(t, eve)
				if met {
					publish(t, grace)
				}
				if _, _, err := people.Update(eve.Repo, func(l *people.List) (bool, error) {
					p := l.Find("eve")
					p.Aliases = append(p.Aliases, alias)
					return true, nil
				}); err != nil {
					t.Fatal(err)
				}
				publish(t, grace)
				eve.Me = []string{alias}
				send(t, eve, "grace", "hello")
				send(t, grace, "eve", "hello back")
				es := receive(t, grace)
				if len(es) != 1 || es[0].Kind != Message || es[0].From != "eve" {
					t.Errorf("entries %+v, want the message from eve", es)
				}
				if _, _, err := people.Update(eve.Repo, func(l *people.List) (bool, error) { return true, pushedName(l, "eve", alias) }); err != nil {
					t.Fatal(err)
				}
				if es := receive(t, grace); len(texts(es, NewKey)) != 1 {
					t.Errorf("entries %+v, want a word about the key once the name is the one shown", es)
				}
			})
		}
	}
}

// A person who changed to a name that shows like the old one is confirmed by it.
func TestANameIsConfirmedAsItIsShown(t *testing.T) {
	b := newBoard(t)
	eve, grace := b.computer("eve", "eve"), b.computer("grace", "grace")
	publish(t, eve)
	publish(t, grace)
	if _, _, err := people.Update(eve.Repo, func(l *people.List) (bool, error) { return true, pushedName(l, "eve", "eve\u200b") }); err != nil {
		t.Fatal(err)
	}
	receive(t, grace)
	m, err := loadMachine(eve.Home)
	if err != nil {
		t.Fatal(err)
	}
	if done, err := grace.Confirm("eve", m.key().Fingerprint()); err != nil || len(done.Against) != 0 {
		t.Fatalf("confirm: %+v, %v", done, err)
	}
	send(t, grace, "eve", "hello")
}

// Names in other scripts, with accents or an apostrophe, are nothing special.
func TestAnOrdinaryNameIsNotHidden(t *testing.T) {
	for _, name := range []string{"Grace Hopper", "Jürgen Groß", "Κώστας", "Ольга", "王小明", "अनिल", "हिन्दी", "สมชาย", "ที่รัก", "নাজমুল", "O'Brien-Smith", "a.b@example.test"} {
		if hidden(name) {
			t.Errorf("%q counts as a name with hidden characters", name)
		}
	}
}

// Somebody renames the user while their board is open: what is sent to the new
// name arrives there all the same.
func TestAMessageToANewNameReachesAnOpenBoard(t *testing.T) {
	_, ada, grace := pair(t)
	if _, _, err := people.Update(ada.Repo, func(l *people.List) (bool, error) { return true, l.Rename("grace", "Grace Hopper") }); err != nil {
		t.Fatal(err)
	}
	send(t, ada, "Grace Hopper", "hello")
	if got := texts(receive(t, grace), Message); len(got) != 1 {
		t.Errorf("messages %q, want the one to the new name", got)
	}
}

// Anybody who may push can write unsigned lines, so the copy takes a bounded
// amount of them. What does not fit is reported and stays on the ref, and a
// person who deletes makes room.
func TestTheCopyTakesABoundedAmountOfUnprovenText(t *testing.T) {
	_, ada, grace := pair(t)
	const lines = 90
	for round := range 2 {
		rewrite(t, ada, func([][]byte) [][]byte {
			var out [][]byte
			for i := range lines {
				out = append(out, plainLine(t, fmt.Sprintf("%d/%d ", round, i)+strings.Repeat("x", 100_000), "no ticket"))
			}
			return out
		})
		es := receive(t, grace)
		if got := texts(es, Forged); len(got) == 0 || !strings.Contains(got[len(got)-1], "too many unproven") {
			t.Fatalf("round %d: %+v, want a row about what is not kept", round, es)
		}
	}
	if n := onRef(t, grace); n != lines {
		t.Errorf("%d lines on the ref, want all %d", n, lines)
	}
	size := func() int64 {
		fi, err := os.Stat(filepath.Join(grace.Home, ArchiveFile))
		if err != nil {
			t.Fatal(err)
		}
		return fi.Size()
	}
	full := size()
	if full > maxUnproven {
		t.Errorf("the copy has %d bytes, want at most %d", full, maxUnproven)
	}
	h, err := History(grace.Home, grace.Repo.Board())
	if err != nil || len(h) == 0 || h[0].About != "" || h[0].Ticket != "" {
		t.Fatalf("%d kept, %v; want some, about no ticket", len(h), err)
	}
	if ok, err := Forget(grace.Home, h[0].Key); !ok || err != nil {
		t.Fatal(ok, err)
	}
	small := size()
	receive(t, grace)
	if now := size(); now <= small || now > maxUnproven+1000 {
		t.Errorf("the copy has %d bytes after one was deleted, want the room used again", now)
	}
	send(t, ada, "grace", "sealed")
	if got := texts(receive(t, grace), Message); len(got) != 1 {
		t.Errorf("messages %q, want the sealed one whatever the unproven ones take", got)
	}
}

// What 0.7.2 reads of any line are the fields at, from, ticket and text. It must
// be told something it can show, and nothing of the message.
func TestAnOldJairaIsToldToUpdate(t *testing.T) {
	_, ada, _ := pair(t)
	send(t, ada, "grace", "the text")
	content, _, err := ada.Repo.ReadInbox(Slug("grace"), Slug("ada"))
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		At                 time.Time
		From, Ticket, Text string
	}
	if err := json.Unmarshal(content, &m); err != nil || m.At.IsZero() || m.From != "ada" || m.Ticket != "" || m.Text != oldReader {
		t.Errorf("0.7.2 reads %+v, %v", m, err)
	}
}

// A key is confirmed for the name a person typed. A line that claims another
// name as well gets nothing of that one.
func TestConfirmingAKeySaysNothingAboutOtherNames(t *testing.T) {
	b, ada, grace := pair(t)
	mallory := b.computer("mallory", "mallory")
	publish(t, mallory)
	receive(t, ada)
	second := b.computer("mallory2", "mallory")
	publish(t, second)
	receive(t, ada)
	fetch(t, ada)
	var graces people.Person
	if _, _, err := people.Update(ada.Repo, func(l *people.List) (bool, error) {
		graces = *l.Find("grace")
		l.People = slices.DeleteFunc(l.People, func(p people.Person) bool { return p.Name == "grace" })
		p := l.Find("mallory")
		p.Aliases = append(p.Aliases, "grace")
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	done, err := ada.Confirm("mallory", fingerprintOf(t, second))
	if err != nil || !slices.Equal(done.Against, []string{"grace"}) || done.Signed {
		t.Errorf("confirm: %+v, %v; want it to name grace", done, err)
	}
	if _, err := ada.Send(mailTo("grace", "for grace")); !errors.Is(err, ErrUnconfirmed) {
		t.Errorf("send to grace: %v, want ErrUnconfirmed", err)
	}
	if _, _, err := people.Update(ada.Repo, func(l *people.List) (bool, error) {
		p := l.Find("mallory")
		p.Aliases = nil
		graces.Keys = append(graces.Keys, p.Keys...)
		l.People = append(l.People, graces)
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	if s := send(t, ada, "grace", "for grace"); len(s.Unconfirmed) != 2 {
		t.Errorf("unconfirmed %q, want both of mallory's keys", s.Unconfirmed)
	}
	if s := send(t, ada, "mallory", "for mallory"); len(s.Unconfirmed) != 0 {
		t.Errorf("unconfirmed %q, want none: the key was confirmed for mallory", s.Unconfirmed)
	}
	_ = grace
}

func TestTheCopyIsPrivateSearchableAndDeletedOnlyByHand(t *testing.T) {
	_, ada, grace := pair(t)
	s := send(t, ada, "grace", "Rate limit the login")
	send(t, ada, "grace", "something else")
	receive(t, grace)
	for _, x := range []*Box{ada, grace} {
		for _, f := range []string{filepath.Join(x.Home, ArchiveFile), filepath.Join(x.Home, MachineKeyFile)} {
			fi, err := os.Stat(f)
			if err != nil {
				t.Fatal(err)
			}
			if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
				t.Errorf("%s has mode %v, want 0600", f, fi.Mode().Perm())
			}
		}
	}
	h, err := History(grace.Home, grace.Repo.Board())
	if err != nil || len(h) != 2 {
		t.Fatalf("history %+v, %v", h, err)
	}
	if !h[0].Matches("LOGIN rate") || h[0].Matches("login else") || !h[0].Matches("ada") {
		t.Error("the search does not find by words in any order")
	}
	if ok, err := Forget(grace.Home, s.Key); !ok || err != nil {
		t.Fatalf("delete: %v, %v", ok, err)
	}
	if ok, _ := Forget(grace.Home, s.Key); ok {
		t.Error("a deleted message was deleted again")
	}
	raw, _ := os.ReadFile(filepath.Join(grace.Home, ArchiveFile))
	if strings.Contains(string(raw), "Rate limit") {
		t.Error("the text is still in the file")
	}
	receive(t, grace)
	if h, _ = History(grace.Home, grace.Repo.Board()); len(h) != 1 {
		t.Errorf("the deleted message came back with a fetch: %+v", h)
	}
}

// raceRepo loses the first races writes of an inbox to another message.
type raceRepo struct {
	*gitref.Repo
	races  int
	during func()
}

func (r *raceRepo) WriteInbox(to, from string, content []byte, lease string) (string, error) {
	if r.races > 0 {
		r.races--
		r.during()
	}
	return r.Repo.WriteInbox(to, from, content, lease)
}

// Another computer of ada's sends in the same moment: both messages arrive.
func TestASendThatLosesARaceIsMadeAgain(t *testing.T) {
	b, ada, grace := pair(t)
	second := b.computer("ada2", "ada")
	publish(t, second)
	fetch(t, ada)
	if _, err := ada.Confirm("ada", fingerprintOf(t, second)); err != nil {
		t.Fatal(err)
	}
	n := 0
	ada.Repo = &raceRepo{Repo: repoOf(ada), races: 1, during: func() { n++; send(t, second, "grace", "other") }}
	send(t, ada, "grace", "mine")
	if got := texts(receive(t, grace), Message); !slices.Equal(got, []string{"other", "mine"}) {
		t.Errorf("messages %q, want both in order", got)
	}
	ada.Repo.(*raceRepo).races = 100
	if _, err := ada.Send(mailTo("grace", "never")); !errors.Is(err, ErrBusy) {
		t.Errorf("every round lost: %v, want ErrBusy", err)
	}
}

// A board nothing of which was ever sent gets no key, and one that is shared
// gets each computer's once. Offline it is an error the caller may drop.
func TestTheKeyIsPublishedOnceWhereRefsAreShared(t *testing.T) {
	b := newBoard(t)
	ada, grace := b.computer("ada", "ada"), b.computer("grace", "grace")
	if did, err := ada.PublishKey(); did || err != nil {
		t.Fatalf("on a board without refs: %v, %v; want nothing done", did, err)
	}
	publish(t, grace)
	fetch(t, ada)
	url := strings.TrimSpace(b.git(repoOf(ada).Dir, "remote", "get-url", "origin"))
	b.git(repoOf(ada).Dir, "remote", "set-url", "origin", filepath.Join(b.root, "gone.git"))
	if did, err := ada.PublishKey(); did || err == nil {
		t.Errorf("with no remote: %v, %v", did, err)
	}
	b.git(repoOf(ada).Dir, "remote", "set-url", "origin", url)
	for i, want := range []bool{true, false} {
		if did, err := ada.PublishKey(); did != want || err != nil {
			t.Errorf("try %d: %v, %v; want %v", i, did, err, want)
		}
	}
	fetch(t, grace)
	l, _ := people.Load(grace.Repo)
	if p := l.Find("ada"); p == nil || len(p.Keys) != 1 {
		t.Errorf("ada on the list: %+v, want one key", p)
	}
}

// A damaged key file or list of known keys stops messages. It is never replaced
// by a new one, which would lose the key or trust a stranger's.
func TestDamagedKeyFilesAreNotReplaced(t *testing.T) {
	_, ada, _ := pair(t)
	for _, path := range []string{filepath.Join(ada.Home, MachineKeyFile), filepath.Join(ada.Dir, KnownKeysFile)} {
		good, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{"", "{", "null"} {
			if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := ada.Send(mailTo("grace", "hi")); err == nil {
				t.Errorf("%s holding %q: the send went out", filepath.Base(path), bad)
			}
			if now, _ := os.ReadFile(path); string(now) != bad {
				t.Errorf("%s holding %q was replaced", filepath.Base(path), bad)
			}
		}
		if err := os.WriteFile(path, good, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	send(t, ada, "grace", "restored")
}

func edSign(m *machine, payload []byte) []byte { return ed25519.Sign(m.sign, payload) }

// The command a warning asks a person to paste carries a name others can edit.
// A shell must read it as one word and run nothing in it.
func TestTheCommandToPasteRunsNothingFromAName(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	for _, name := range []string{"grace", "Grace Hopper", "x$(echo RAN)", "`echo RAN`", "a'; echo RAN; '", `a"b\c`, "-x"} {
		cmd := TrustCommand(name, "ab12")
		out, err := exec.Command(sh, "-c", `jaira() { printf '%s|' "$@"; }; `+cmd).Output()
		if want := "people|trust|--|" + name + "|ab12|"; err != nil || string(out) != want {
			t.Errorf("%s gives the shell %q (%v), want %q", cmd, out, err, want)
		}
	}
}

// No wrong clock takes an unread message off the ref: not a slow or a fast one
// of either side, and not one that jumps while the message waits.
func TestAWrongClockDeletesNoMessage(t *testing.T) {
	day := 24 * time.Hour
	for name, c := range map[string]struct{ sender, before, after time.Duration }{
		"reader two days slow":    {0, -2 * day, -2 * day},
		"reader 29 days fast":     {0, 29 * day, 29 * day},
		"reader's clock jumps":    {0, 0, 29 * day},
		"reader's clock set back": {0, 400 * day, 0},
		"sender two days fast":    {2 * day, 0, 0},
		"sender a year slow":      {-365 * day, 0, 0},
	} {
		t.Run(name, func(t *testing.T) {
			b, ada, grace := pair(t)
			real := b.now
			b.now = real.Add(c.sender)
			send(t, ada, "grace", "hello")
			for _, off := range []time.Duration{c.before, c.after} {
				b.now = real.Add(off)
				if es := receive(t, grace); len(texts(es, Message)) != 1 {
					t.Errorf("inbox %+v, want the message", es)
				}
				if n := onRef(t, grace); n != 1 {
					t.Errorf("%d on the ref after a fetch at %v, want 1", n, off)
				}
			}
		})
	}
}

// Every name of a known person is known: a new line under an alias, or under a
// name they had before, is nobody new, and its key does not count.
func TestALineUnderAnotherNameOfAKnownPersonIsNotTrusted(t *testing.T) {
	for _, name := range []string{"gracie", "grace"} {
		t.Run(name, func(t *testing.T) {
			b, ada, grace := pair(t)
			change := func(fn func(l *people.List) (bool, error)) {
				t.Helper()
				fetch(t, ada)
				if _, _, err := people.Update(ada.Repo, fn); err != nil {
					t.Fatal(err)
				}
			}
			change(func(l *people.List) (bool, error) { return l.Alias("grace", "gracie") })
			receive(t, ada)
			change(func(l *people.List) (bool, error) { return true, l.Rename("grace", "Hopper") })
			receive(t, ada)
			eve := b.computer("eve", name)
			m, err := ensureMachine(eve.Home)
			if err != nil {
				t.Fatal(err)
			}
			change(func(l *people.List) (bool, error) {
				p := l.Find("Hopper")
				p.Aliases = slices.DeleteFunc(p.Aliases, func(a string) bool { return a == name })
				return l.AddKey(name, m.key().Word)
			})
			if es := receive(t, ada); len(texts(es, NewKey)) != 1 {
				t.Errorf("entries %+v, want a warning about the key", es)
			}
			if _, err := ada.Send(mailTo(name, "for grace")); !errors.Is(err, ErrUnconfirmed) {
				t.Errorf("send to %s: %v, want ErrUnconfirmed", name, err)
			}
			grace.Me = []string{"Hopper", "grace"}
			send(t, ada, "Hopper", "still reaches her")
			if es := receive(t, grace); len(texts(es, Message)) != 1 {
				t.Errorf("inbox %+v, want the message", es)
			}
		})
	}
}

// A row about messages goes when its cause does, is one row however many
// messages there are, and comes back when the cause does.
func TestARowAboutMessagesFollowsItsCause(t *testing.T) {
	b, ada, _ := pair(t)
	receive(t, ada)
	grace2 := b.computer("grace2", "grace")
	publish(t, grace2)
	for i := range 2 {
		send(t, grace2, "ada", "from the new one")
		es := receive(t, ada)
		if got := texts(es, Unopened); len(got) != 1 || !strings.HasPrefix(got[0], count(i+1, "message")+" ") {
			t.Fatalf("after message %d: %q, want one row that counts them all", i+1, got)
		}
	}
	fetch(t, ada)
	m, err := loadMachine(grace2.Home)
	if err != nil {
		t.Fatal(err)
	}
	k := m.key()
	drop := func(l *people.List) (bool, error) {
		p := l.Find("grace")
		p.Keys = slices.DeleteFunc(p.Keys, func(w string) bool { return w == k.Word })
		return true, nil
	}
	if _, _, err := people.Update(ada.Repo, drop); err != nil {
		t.Fatal(err)
	}
	if es := receive(t, ada); len(texts(es, NewKey)) != 0 {
		t.Errorf("%+v, want no warning about a key that is gone", es)
	}
	if _, _, err := people.Update(ada.Repo, func(l *people.List) (bool, error) { return l.AddKey("grace", k.Word) }); err != nil {
		t.Fatal(err)
	}
	if es := receive(t, ada); len(texts(es, NewKey)) != 1 {
		t.Errorf("%+v, want the warning again", es)
	}
	if _, err := ada.Confirm("grace", k.Fingerprint()); err != nil {
		t.Fatal(err)
	}
	if es := receive(t, ada); len(texts(es, Message)) != 2 || len(es) != 2 {
		t.Errorf("%+v, want the two messages and nothing else", es)
	}
}

// A message to oneself is one message in the copy.
func TestAMessageToOneselfIsKeptOnce(t *testing.T) {
	_, ada, _ := pair(t)
	send(t, ada, "ada", "note to self")
	receive(t, ada)
	if got, err := chatOf(ada, Slug("ada")); err != nil || len(got) != 1 {
		t.Errorf("chat %+v, %v; want one line", got, err)
	}
}

// Whatever an edit of the people list does with names, a key counts for a name
// only when it was first there, confirmed for it, or signed by one that counts.
func TestNoEditOfNamesMakesAKeyCount(t *testing.T) {
	keyOf := func() Key {
		m, err := ensureMachine(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		return m.key()
	}
	ada, grace, mallory := keyOf(), keyOf(), keyOf()
	line := func(name string, aliases []string, keys ...Key) *people.Person {
		p := &people.Person{Name: name, Aliases: aliases}
		for _, k := range keys {
			p.Keys = append(p.Keys, k.Word)
		}
		return p
	}
	start := func() *known {
		k := &known{keys: map[string][]string{}, own: ada.Word}
		k.keysOf(line("ada", nil, ada), true)
		k.keysOf(line("grace", []string{"gracie"}, grace), false)
		return k
	}
	for name, c := range map[string]struct {
		before func(k *known)
		line   *people.Person
		mine   bool
	}{
		"a key on her line":          {nil, line("grace", nil, grace, mallory), false},
		"a line under her alias":     {nil, line("gracie", nil, mallory), false},
		"a line in another spelling": {nil, line("GRACE", nil, mallory), false},
		"her name as an alias":       {nil, line("mallory", []string{"grace"}, mallory), false},
		"a renamed line":             {nil, line("hopper", []string{"grace"}, grace, mallory), false},
		"a key beside mine":          {func(k *known) { k.keysOf(line("aaa", nil, ada), false) }, line("ada", nil, ada, mallory), true},
		"a confirmed person's key": {func(k *known) {
			k.keysOf(line("grace", []string{"gracie", "mallory"}, grace), false)
			k.accept(line("mallory", nil, mallory), mallory)
		}, line("grace", nil, grace, mallory), false},
		"a confirmed person takes her name": {func(k *known) { k.accept(line("mallory", nil, mallory), mallory) }, line("mallory", []string{"grace"}, mallory), false},
	} {
		k := start()
		if c.before != nil {
			c.before(k)
		}
		for range 2 {
			good, _ := k.keysOf(c.line, c.mine)
			for _, g := range good {
				if g.Word == mallory.Word {
					t.Errorf("%s: the stranger's key counts", name)
				}
			}
		}
	}
	k := start()
	if good, _ := k.keysOf(line("hopper", []string{"grace", "new"}, grace), false); len(good) != 1 {
		t.Error("her own key does not count after a rename and one more alias")
	}
	if good, _ := k.keysOf(line("new", nil, grace), false); len(good) != 0 {
		t.Error("her key counts for a name that was only an alias of hers")
	}
}

// A name gets no key unsaid because it stood on somebody's line: on a line of its
// own the key waits, and as the new name of the line it is told.
func TestANameTakesNoKeyUnsaid(t *testing.T) {
	for name, listed := range map[string]bool{"bob on the list without a key": true, "bob not on the list": false} {
		t.Run(name, func(t *testing.T) {
			_, _, grace := pair(t)
			m, err := ensureMachine(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			mallory := people.Person{Name: "mallory", Keys: []string{m.key().Word}}
			alias, renamed := mallory, mallory
			alias.Aliases = []string{"bob"}
			renamed.Name, renamed.Aliases = "bob", []string{"mallory"}
			bob := people.Person{Name: "bob", Keys: mallory.Keys}
			read := func(ps ...people.Person) *roster {
				t.Helper()
				r, err := grace.roster(&people.List{People: ps})
				if err != nil {
					t.Fatal(err)
				}
				return r
			}
			told := func() int {
				st, err := Load(grace.Dir)
				if err != nil {
					t.Fatal(err)
				}
				n := 0
				for _, e := range st.Entries {
					if e.Kind == FirstKey && e.From == "bob" {
						n++
					}
				}
				return n
			}
			if listed {
				read(mallory, people.Person{Name: "bob"})
			} else {
				read(mallory)
			}
			read(alias)
			if good, fresh := read(mallory, bob).keys("bob"); len(good) != 0 || len(fresh) != 1 {
				t.Errorf("on bob's own line %d keys count and %d wait, want 0 and 1", len(good), len(fresh))
			}
			if n := told(); n != 0 {
				t.Errorf("a key that waits is told %d times as one that counts", n)
			}
			for range 2 {
				if good, _ := read(renamed).keys("bob"); len(good) != 1 {
					t.Errorf("after a rename %d keys count, want 1", len(good))
				}
			}
			if n := told(); n != 1 {
				t.Errorf("the rename is told %d times, want once", n)
			}
		})
	}
}

// The per-user directory may be the .jaira/ of a shared board, where "git add"
// takes what nothing ignores: neither the key nor a message's text may go along.
// What an earlier build kept beside it moves, and still works.
func TestTheSecretsStayOutOfABoardInTheHomeDirectory(t *testing.T) {
	b, ada, grace := pair(t)
	send(t, ada, "grace", "between us")
	receive(t, grace)
	before, err := loadMachine(grace.Home)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{MachineKeyFile, ArchiveFile} {
		if err := os.Rename(filepath.Join(grace.Home, f), filepath.Join(grace.Home, filepath.Base(f))); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.RemoveAll(filepath.Join(grace.Home, PrivateDir)); err != nil {
		t.Fatal(err)
	}
	send(t, ada, "grace", "one more")
	receive(t, grace)
	if after, err := loadMachine(grace.Home); err != nil || after.key().Word != before.key().Word {
		t.Errorf("the key changed: %v", err)
	}
	if h, err := History(grace.Home, grace.Repo.Board()); err != nil || len(h) != 2 {
		t.Errorf("the copy has %d messages, %v, want both", len(h), err)
	}

	for _, dir := range []string{grace.Home, grace.Dir} {
		b.git(b.root, "init", "--quiet", dir)
		b.git(dir, "add", "-A")
		cmd := exec.Command("git", "grep", "--cached", "-l", "-e", "AGE-SECRET-KEY", "-e", "between us", "-e", "one more")
		cmd.Dir = dir
		if out, _ := cmd.CombinedOutput(); len(out) > 0 {
			t.Errorf("git takes along %s", out)
		}
	}
}

// A server that refuses the push for a reason of its own is no race: its reason is
// told, and nobody is sent to try again.
func TestAPushTheServerRefusesIsNoRace(t *testing.T) {
	b, ada, _ := pair(t)
	hook := "#!/bin/sh\necho no refs outside heads >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(b.root, "board.git", "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := ada.Send(mailTo("grace", "hello"))
	if !errors.Is(err, gitref.ErrRefused) || !strings.Contains(err.Error(), "no refs outside heads") {
		t.Errorf("the send says %v", err)
	}
	zed := b.computer("zed", "zed")
	fetch(t, zed)
	if _, err := zed.PublishKey(); !errors.Is(err, gitref.ErrRefused) {
		t.Errorf("the key says %v", err)
	}
}

// Confirming one more key takes none away that counts: not where the line has an
// alias, and not where it was renamed since the last fetch.
func TestConfirmingAKeyKeepsTheOthers(t *testing.T) {
	_, ada, grace := pair(t)
	m, err := ensureMachine(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	next := m.key()
	edit := func(fn func(l *people.List) error) {
		t.Helper()
		if _, _, err := people.Update(ada.Repo, func(l *people.List) (bool, error) { return true, fn(l) }); err != nil {
			t.Fatal(err)
		}
		fetch(t, grace)
	}
	edit(func(l *people.List) error {
		_, err := l.AddKey("ada", next.Word)
		_, aerr := l.Alias("ada", "ada@x.test")
		return errors.Join(err, aerr)
	})
	receive(t, grace)
	if _, err := grace.Confirm("ada@x.test", next.Fingerprint()); !errors.Is(err, ErrAlias) || !strings.Contains(err.Error(), "for ada") {
		t.Errorf("a key for an alias: %v, want ErrAlias and the name to use", err)
	}
	edit(func(l *people.List) error { return l.Rename("ada", "lovelace") })
	if done, err := grace.Confirm("lovelace", next.Fingerprint()); err != nil || !slices.Equal(done.Against, []string{"ada"}) {
		t.Errorf("after a rename: %+v, %v, want ada named", done, err)
	}
	if done, err := grace.Confirm("ada", next.Fingerprint()); err != nil || len(done.Against) != 0 {
		t.Errorf("for the old name: %+v, %v", done, err)
	}
	ks, err := grace.Keys("lovelace")
	if err != nil || len(ks) != 2 || !ks[0].Confirmed || !ks[1].Confirmed {
		t.Errorf("keys of lovelace: %+v, %v, want both to count", ks, err)
	}
}

// Whatever somebody writes into the people list, a key counts for a name only when
// the inbox said so or a person confirmed it, and beside a confirmed key no other.
func TestNoSeriesOfEditsMakesAKeyCountUnsaid(t *testing.T) {
	_, _, grace := pair(t)
	names := []string{"bob", "mallory", "carol"}
	var keys []Key
	for range names {
		m, err := ensureMachine(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, m.key())
	}
	for seed := range uint64(300) {
		rnd := rand.New(rand.NewPCG(seed, 1))
		grace.Dir = t.TempDir()
		confirmed, log := map[string]string{}, ""
		for range 8 {
			l := &people.List{}
			order := rnd.Perm(len(names))
			for len(order) > 0 {
				n := 1 + rnd.IntN(len(order))
				p := people.Person{Name: names[order[0]]}
				for _, i := range order[1:n] {
					p.Aliases = append(p.Aliases, names[i])
				}
				for _, k := range keys {
					if rnd.IntN(3) == 0 {
						p.Keys = append(p.Keys, k.Word)
					}
				}
				l.People, order = append(l.People, p), order[n:]
				if rnd.IntN(4) == 0 {
					break // the others are off the list
				}
			}
			log += fmt.Sprintf("%+v\n", l.People)
			r, err := grace.roster(l)
			if err != nil {
				t.Fatal(err)
			}
			st, err := Load(grace.Dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range l.People {
				good, fresh := r.keys(p.Name)
				for _, k := range good {
					if want := confirmed[p.Name]; want != "" {
						if want != k.Word {
							t.Fatalf("seed %d: %s counts for %s beside the confirmed key\n%s", seed, k.Fingerprint(), p.Name, log)
						}
					} else if !slices.ContainsFunc(st.Entries, func(e Entry) bool {
						return e.Kind == FirstKey && (e.From == p.Name || e.From == "" && strings.Contains(e.Text, p.Name+" (")) && strings.Contains(e.Text, k.Fingerprint())
					}) {
						t.Fatalf("seed %d: %s counts for %s and nobody was told\n%s", seed, k.Fingerprint(), p.Name, log)
					}
				}
				if len(good) == 0 && len(fresh) > 0 && confirmed[p.Name] == "" && rnd.IntN(2) == 0 {
					if err := grace.withKnown(func(k *known) error {
						if !k.keyed(lower(p.Name)) {
							k.confirm(p.Name, fresh[0])
							confirmed[p.Name] = fresh[0].Word
							log += "confirmed " + fresh[0].Fingerprint() + " for " + p.Name + "\n"
						}
						return nil
					}); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}
