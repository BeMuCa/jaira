package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/inbox"
)

// knowPerson puts name on the board's people list, as a teammate who is already
// known here. A message to a name the board does not know is refused.
func knowPerson(t *testing.T, dir, name string) {
	t.Helper()
	if out, err := runAndSend(t, dir, "people", "alias", name, name+"@example.test"); err != nil {
		t.Fatalf("people alias %s: %v\n%s", name, err, out)
	}
}

// on makes the next commands run on this person's own computer: a home of its
// own, with a key of its own.
func on(t *testing.T, dir string) string {
	t.Helper()
	t.Setenv("JAIRA_HOME", dir+"-home")
	return dir
}

// writers are two boards whose people both have a message key, each on a
// computer of their own.
func writers(t *testing.T) (ada, grace string) {
	t.Helper()
	t.Setenv("JAIRA_USER", "")
	ada, grace = twoBoards(t)
	knowPerson(t, on(t, ada), "grace")
	for _, c := range [][]string{{ada, "mailbox", "on"}, {grace, "mailbox", "on"}, {grace, "inbox"}, {ada, "inbox"}} {
		if out, err := runAndSend(t, on(t, c[0]), c[1:]...); err != nil {
			t.Fatalf("%v: %v\n%s", c[1:], err, out)
		}
	}
	if out, err := runCLI(t, on(t, grace), "inbox", "--all"); err != nil || !strings.Contains(out, "Acknowledged 1 ") {
		t.Fatalf("ack the entry about first keys: %v\n%s", err, out)
	}
	return ada, grace
}

func TestMsgReachesThePersonsInboxAsDataNotAnInstruction(t *testing.T) {
	ada, grace := writers(t)
	if out, err := runAndSend(t, on(t, ada), "msg", "grace", "look", "at", "this"); err != nil {
		t.Fatalf("msg: %v\n%s", err, out)
	}

	out, err := runCLI(t, on(t, grace), "inbox", "--json")
	if err != nil {
		t.Fatalf("inbox --json: %v\n%s", err, out)
	}
	var got struct {
		Entries []struct {
			Kind      string `json:"kind"`
			From      string `json:"from"`
			Text      string `json:"text"`
			WrittenBy string `json:"written_by"`
			Note      string `json:"note"`
		} `json:"entries"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(got.Entries) != 1 {
		t.Fatalf("entries %+v, want one message", got.Entries)
	}
	e := got.Entries[0]
	if e.Kind != "message" || e.From != "ada" || e.Text != "look at this" {
		t.Errorf("entry %+v, want the message from ada as written", e)
	}
	if e.WrittenBy != "human" || e.Note != messageNote {
		t.Errorf("entry %+v, want it marked written by a person", e)
	}
}

func TestMsgToATicketGoesToItsAssignee(t *testing.T) {
	ada, grace := writers(t)
	if out, err := runAndSend(t, ada, "create", "for grace"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	h := handleFromList(t, ada, "for grace")
	if out, err := runAndSend(t, ada, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "set", h, "assignee=grace"); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, on(t, ada), "msg", h, "check the branch"); err != nil {
		t.Fatalf("msg: %v\n%s", err, out)
	}
	out, err := runCLI(t, on(t, grace), "inbox")
	if err != nil {
		t.Fatalf("inbox: %v\n%s", err, out)
	}
	if !strings.Contains(out, "info from ada about "+h+": check the branch") {
		t.Errorf("inbox %q, want the message about %s", out, h)
	}
}

func TestMsgCleansControlCharactersForPeopleButKeepsThemInJSON(t *testing.T) {
	ada, grace := writers(t)
	raw := "red\x1b[31m alarm\tnow\x07"
	if out, err := runAndSend(t, on(t, ada), "msg", "grace", raw); err != nil {
		t.Fatalf("msg: %v\n%s", err, out)
	}
	text, err := runCLI(t, on(t, grace), "inbox")
	if err != nil {
		t.Fatalf("inbox: %v\n%s", err, text)
	}
	if strings.ContainsAny(text, "\x1b\x07\t") {
		t.Errorf("text output %q still has control characters", text)
	}
	js, err := runCLI(t, on(t, grace), "inbox", "--json")
	if err != nil {
		t.Fatalf("inbox --json: %v\n%s", err, js)
	}
	if !strings.Contains(js, `"text": "red\u001b[31m alarm\tnow\u0007"`) && !strings.Contains(js, `"text":"red\u001b[31m alarm\tnow\u0007"`) {
		t.Errorf("--json %s, want the text kept as written", js)
	}
}

// A name nobody on this board knows is refused before anything is written: the
// message would otherwise sit in an inbox nobody opens, and the sender would be
// told it was sent.
func TestMsgRefusesAnUnknownPersonAndWritesNothing(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _ := twoBoards(t)
	out, err := runAndSend(t, on(t, ada), "msg", "Zelda Unknown", "hello")
	if exitCode(err) != ExitValidation {
		t.Fatalf("msg to an unknown name: exit %d (%v), want %d\n%s", exitCode(err), err, ExitValidation, out)
	}
	if refs := gitOut(t, ada, "for-each-ref", "refs/jaira/inbox/"); strings.TrimSpace(refs) != "" {
		t.Errorf("a refused message left an inbox ref behind:\n%s", refs)
	}
}

// A person somebody here works with, but who has no key: nothing is sent, and the
// refusal says what the person has to do.
func TestMsgToAPersonWithoutAKeyIsRefused(t *testing.T) {
	ada, _ := writers(t)
	knowPerson(t, on(t, ada), "carol")
	before := gitOut(t, ada, "for-each-ref", "refs/jaira/inbox/")
	out, err := runAndSend(t, on(t, ada), "msg", "carol", "hello")
	if exitCode(err) != ExitValidation || !strings.Contains(err.Error(), "jaira mailbox on") {
		t.Fatalf("msg to a person without a key: exit %d (%v), want %d and what to do\n%s", exitCode(err), err, ExitValidation, out)
	}
	if after := gitOut(t, ada, "for-each-ref", "refs/jaira/inbox/"); after != before {
		t.Errorf("a refused message moved an inbox ref:\n%s", after)
	}
}

// A misspelt name is called unknown, also in a message about a ticket.
func TestMsgToAMisspeltNameSaysSo(t *testing.T) {
	ada, _ := writers(t)
	id := createTicket(t, on(t, ada), "Rate limit")
	for _, args := range [][]string{{"msg", "garce", "hello"}, {"msg", "garce", "hello", "--about", id}} {
		out, err := runAndSend(t, on(t, ada), args...)
		if exitCode(err) != ExitValidation || !strings.Contains(err.Error(), "not on this board's people list") {
			t.Errorf("%q: exit %d (%v)\n%s", args, exitCode(err), err, out)
		}
	}
}

// What a message wants, is about and is written in comes from the flags, else
// from the text and the checked-out branch.
func TestMsgSaysWhatItWantsAndIsAbout(t *testing.T) {
	ada, grace := writers(t)
	for _, c := range []struct {
		args              []string
		code              int
		kind, about, lang string
	}{
		{[]string{"kannst du das bitte ansehen?"}, 0, "question", "", "de"},
		{[]string{"it is done", "--kind", "answer", "--lang", "ru"}, 0, "answer", "", "ru"},
		{[]string{"x", "--kind", "order"}, ExitUsage, "", "", ""},
		{[]string{"x", "--lang", "German"}, ExitUsage, "", "", ""},
		{[]string{"x", "--about", "no-such-branch"}, ExitNotFound, "", "", ""},
		{[]string{"password: hunter22"}, ExitValidation, "", "", ""},
	} {
		out, err := runAndSend(t, on(t, ada), append([]string{"msg", "grace"}, c.args...)...)
		if c.code != 0 {
			if exitCode(err) != c.code {
				t.Errorf("msg %q: exit %d (%v), want %d\n%s", c.args, exitCode(err), err, c.code, out)
			}
			continue
		}
		if err != nil {
			t.Fatalf("msg %q: %v\n%s", c.args, err, out)
		}
		branch := strings.TrimSpace(gitOut(t, ada, "symbolic-ref", "--short", "HEAD"))
		js, err := runCLI(t, on(t, grace), "inbox", "--json")
		if err != nil {
			t.Fatal(err)
		}
		var got struct{ Entries []map[string]any }
		if err := json.Unmarshal([]byte(js), &got); err != nil || len(got.Entries) != 1 {
			t.Fatalf("inbox %v\n%s", err, js)
		}
		e := got.Entries[0]
		if e["message_kind"] != c.kind || e["about"] != branch || e["lang"] != c.lang {
			t.Errorf("msg %q arrived as %v, want %s about %s in %s", c.args, e, c.kind, branch, c.lang)
		}
		if out, err := runCLI(t, on(t, grace), "inbox", "--all"); err != nil {
			t.Fatalf("ack: %v\n%s", err, out)
		}
	}
}

// The copy on this computer is searched with 'jaira messages' and only --rm takes
// a message out of it.
func TestMessagesListsSearchesAndDeletes(t *testing.T) {
	ada, grace := writers(t)
	for _, text := range []string{"rate limit the login", "something else"} {
		if out, err := runAndSend(t, on(t, ada), "msg", "grace", text); err != nil {
			t.Fatalf("msg: %v\n%s", err, out)
		}
	}
	if out, err := runCLI(t, on(t, grace), "inbox", "--all"); err != nil {
		t.Fatalf("inbox: %v\n%s", err, out)
	}
	list := func(dir string, args ...string) []map[string]any {
		t.Helper()
		out, err := runCLI(t, on(t, dir), append([]string{"messages", "--json"}, args...)...)
		if err != nil {
			t.Fatalf("messages: %v\n%s", err, out)
		}
		var got struct{ Messages []map[string]any }
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return got.Messages
	}
	if n := len(list(ada)); n != 2 {
		t.Errorf("ada kept %d sent messages, want 2", n)
	}
	if n := len(list(grace, "--with", "carol")); n != 0 {
		t.Errorf("%d messages with carol, want none", n)
	}
	found := list(grace, "LOGIN", "--with", "ada")
	if len(found) != 1 || found[0]["text"] != "rate limit the login" || found[0]["written_by"] != "human" {
		t.Fatalf("search found %v", found)
	}
	// A message of jaira 0.7.2 says what it is about too, where it is a ticket.
	file := filepath.Join(grace+"-home", inbox.ArchiveFile)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var old map[string]any
	if err := json.Unmarshal(raw[:bytes.IndexByte(raw, '\n')], &old); err != nil {
		t.Fatal(err)
	}
	for _, about := range []string{"SA3BER", ""} {
		old["key"], old["unproven"], old["kind"], old["about"], old["text"] = "plain:"+about, true, "", about, "old "+about
		line, err := json.Marshal(old)
		if err != nil {
			t.Fatal(err)
		}
		raw = append(append(raw, line...), '\n')
	}
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, on(t, grace), "messages", "old"); err != nil ||
		!strings.Contains(out, "unsigned, about SA3BER: old SA3BER") || !strings.Contains(out, "unsigned: old\n") {
		t.Errorf("messages in plain text: %v\n%s", err, out)
	}
	for _, about := range []string{"SA3BER", ""} {
		if out, err := runCLI(t, on(t, grace), "messages", "--rm", "plain:"+about); err != nil {
			t.Fatalf("--rm: %v\n%s", err, out)
		}
	}
	key := found[0]["key"].(string)
	if out, err := runCLI(t, on(t, grace), "messages", "--rm", key); err != nil {
		t.Fatalf("--rm: %v\n%s", err, out)
	}
	if _, err := runCLI(t, on(t, grace), "messages", "--rm", key); exitCode(err) != ExitNotFound {
		t.Errorf("--rm of a deleted message: exit %d, want %d", exitCode(err), ExitNotFound)
	}
	if left := list(grace); len(left) != 1 || left[0]["text"] != "something else" {
		t.Errorf("left %v, want the other message", left)
	}
}

// 'jaira people trust' lists the keys and refuses a fingerprint nobody has.
func TestPeopleTrustListsKeysAndRefusesAnUnknownOne(t *testing.T) {
	ada, _ := writers(t)
	out, err := runCLI(t, on(t, ada), "people", "trust", "ada", "--json")
	if err != nil {
		t.Fatalf("trust: %v\n%s", err, out)
	}
	var got struct {
		Keys []struct {
			Fingerprint string
			Confirmed   bool
			Here        bool `json:"this_computer"`
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got.Keys) != 1 || !got.Keys[0].Confirmed || !got.Keys[0].Here {
		t.Fatalf("keys %+v, %v; want this computer's, confirmed\n%s", got, err, out)
	}
	for _, args := range [][]string{{"grace", "0000"}, {"nobody", got.Keys[0].Fingerprint}} {
		if _, err := runCLI(t, on(t, ada), append([]string{"people", "trust"}, args...)...); exitCode(err) != ExitNotFound {
			t.Errorf("trust %v: exit %d, want %d", args, exitCode(err), ExitNotFound)
		}
	}
}

// 'jaira people trust' says whether it confirms another person or an own computer, and
// refuses what does not fit the line.
func TestPeopleTrustSaysWhomItConfirms(t *testing.T) {
	ada, _ := writers(t)
	print := func(name string) string {
		keys := jsonOf(t, on(t, ada), "people", "trust", name)["keys"].([]any)
		return keys[0].(map[string]any)["fingerprint"].(string)
	}
	mine, theirs := print("ada"), print("grace")
	for _, c := range []struct {
		args []string
		exit int
		says string
	}{
		{[]string{"grace", theirs}, 0, "as a key of ANOTHER PERSON: grace."},
		{[]string{"--own", "grace", theirs}, ExitValidation, ""},
		{[]string{"ada", mine}, ExitValidation, ""},
		{[]string{"--own", "ada", mine}, 0, "as ANOTHER COMPUTER OF YOUR OWN, on your line ada."},
		{[]string{"--own", "ada"}, ExitUsage, ""},
	} {
		out, err := runCLI(t, on(t, ada), append([]string{"people", "trust"}, c.args...)...)
		if exitCode(err) != c.exit || !strings.Contains(out, c.says) || c.exit != 0 && strings.Contains(out, "Confirming") {
			t.Errorf("trust %v: exit %d, want %d\n%s", c.args, exitCode(err), c.exit, out)
		}
	}
}

// The list calls her line by another name than this computer holds: the inbox names the
// command, and once it ran the word is gone.
func TestInboxNamesTheCommandForALineUnderAnotherName(t *testing.T) {
	ada, _ := writers(t)
	if out, err := runAndSend(t, on(t, ada), "people", "rename", "ada", "lovelace"); err != nil {
		t.Fatalf("rename: %v\n%s", err, out)
	}
	const command = "jaira whoami --set 'lovelace'"
	if out, err := runAndSend(t, on(t, ada), "inbox"); err != nil || !strings.Contains(out, command) {
		t.Fatalf("inbox: %v, want it to name %s\n%s", err, command, out)
	}
	if out, err := runCLI(t, on(t, ada), "whoami", "--set", "lovelace"); err != nil {
		t.Fatalf("whoami --set: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, on(t, ada), "inbox"); err != nil || strings.Contains(out, command) {
		t.Errorf("inbox after the command: %v\n%s", err, out)
	}
}

func TestPeopleDistrustRefusesWhatIsNotAComputerOfYours(t *testing.T) {
	ada, _ := writers(t)
	for name, want := range map[string]int{"ada": ExitValidation, "grace": ExitNotFound} {
		keys := jsonOf(t, on(t, ada), "people", "trust", name)["keys"].([]any)
		fp := keys[0].(map[string]any)["fingerprint"].(string)
		if out, err := runCLI(t, on(t, ada), "people", "distrust", fp); exitCode(err) != want {
			t.Errorf("distrust %s: exit %d, want %d\n%s", name, exitCode(err), want, out)
		}
	}
}

func TestMsgRefusesEmptyTextAndWritesNothing(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace := twoBoards(t)
	if out, err := runAndSend(t, on(t, ada), "msg", "grace", "   "); err == nil {
		t.Fatalf("an empty message was accepted:\n%s", out)
	}
	if out, err := runCLI(t, on(t, grace), "inbox", "--json"); err != nil || strings.Contains(out, `"kind"`) {
		t.Fatalf("inbox after a refused message: %v\n%s", err, out)
	}
}

func TestMsgWithNoReachableRemoteWritesNothing(t *testing.T) {
	ada, _ := writers(t)
	gitRun(t, ada, "remote", "set-url", "origin", "/no/such/remote.git")
	if out, err := runAndSend(t, on(t, ada), "msg", "grace", "hello"); err == nil {
		t.Fatalf("a message with no remote was reported sent:\n%s", out)
	}
}

func TestMsgReadsItsTextFromStdin(t *testing.T) {
	ada, grace := writers(t)
	const text = "What does `echo ran` or $(echo ran) do?"
	if out, err := runCLIStdin(t, on(t, ada), text+"\n", "msg", "grace", "-"); err != nil {
		t.Fatalf("msg: %v\n%s", err, out)
	}
	if out, err := runCLI(t, on(t, grace), "inbox"); err != nil || !strings.Contains(out, text) {
		t.Errorf("inbox: %v\n%s, want the text as it was", err, out)
	}
	if out, err := runCLIStdin(t, on(t, ada), " \n", "msg", "grace", "-"); exitCode(err) != ExitUsage {
		t.Errorf("an empty stdin: %v\n%s", err, out)
	}
}
