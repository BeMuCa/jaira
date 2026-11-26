package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// knowPerson puts name on the board's people list, as a teammate who is already
// known here. A message to a name the board does not know is refused.
func knowPerson(t *testing.T, dir, name string) {
	t.Helper()
	if out, err := runAndSend(t, dir, "people", "alias", name, name+"@example.test"); err != nil {
		t.Fatalf("people alias %s: %v\n%s", name, err, out)
	}
}

func TestMsgReachesThePersonsInboxAsDataNotAnInstruction(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace := twoBoards(t)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("baseline fetch: %v\n%s", err, out)
	}
	knowPerson(t, ada, "grace")
	if out, err := runAndSend(t, ada, "msg", "grace", "look", "at", "this"); err != nil {
		t.Fatalf("msg: %v\n%s", err, out)
	}

	out, err := runCLI(t, grace, "inbox", "--json")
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
	t.Setenv("JAIRA_USER", "")
	ada, grace := twoBoards(t)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("baseline fetch: %v\n%s", err, out)
	}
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
	if out, err := runAndSend(t, ada, "msg", h, "check the branch"); err != nil {
		t.Fatalf("msg: %v\n%s", err, out)
	}
	out, err := runCLI(t, grace, "inbox")
	if err != nil {
		t.Fatalf("inbox: %v\n%s", err, out)
	}
	if !strings.Contains(out, "message from ada about "+h+": check the branch") {
		t.Errorf("inbox %q, want the message about %s", out, h)
	}
}

func TestMsgCleansControlCharactersForPeopleButKeepsThemInJSON(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace := twoBoards(t)
	if out, err := runCLI(t, grace, "fetch"); err != nil {
		t.Fatalf("baseline fetch: %v\n%s", err, out)
	}
	knowPerson(t, ada, "grace")
	raw := "red\x1b[31m alarm\tnow\x07"
	if out, err := runAndSend(t, ada, "msg", "grace", raw); err != nil {
		t.Fatalf("msg: %v\n%s", err, out)
	}
	text, err := runCLI(t, grace, "inbox")
	if err != nil {
		t.Fatalf("inbox: %v\n%s", err, text)
	}
	if strings.ContainsAny(text, "\x1b\x07\t") {
		t.Errorf("text output %q still has control characters", text)
	}
	js, err := runCLI(t, grace, "inbox", "--json")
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
	out, err := runAndSend(t, ada, "msg", "Zelda Unknown", "hello")
	if exitCode(err) != ExitValidation {
		t.Fatalf("msg to an unknown name: exit %d (%v), want %d\n%s", exitCode(err), err, ExitValidation, out)
	}
	if refs := gitOut(t, ada, "for-each-ref", "refs/jaira/inbox/"); strings.TrimSpace(refs) != "" {
		t.Errorf("a refused message left an inbox ref behind:\n%s", refs)
	}
}

// A name that is not on the people list still gets its message when somebody
// here works under it: an assignee of a ticket on this board is active.
func TestMsgToAnActiveNameIsNotRefused(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _ := twoBoards(t)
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
	if out, err := runAndSend(t, ada, "msg", "grace", "hello"); err != nil {
		t.Fatalf("msg to an active name was refused: %v\n%s", err, out)
	}
}

func TestMsgRefusesEmptyTextAndWritesNothing(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace := twoBoards(t)
	if out, err := runAndSend(t, ada, "msg", "grace", "   "); err == nil {
		t.Fatalf("an empty message was accepted:\n%s", out)
	}
	if out, err := runCLI(t, grace, "inbox", "--json"); err != nil || strings.Contains(out, `"kind"`) {
		t.Fatalf("inbox after a refused message: %v\n%s", err, out)
	}
}

func TestMsgWithNoReachableRemoteWritesNothing(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _ := twoBoards(t)
	knowPerson(t, ada, "grace")
	gitRun(t, ada, "remote", "set-url", "origin", "/no/such/remote.git")
	if out, err := runAndSend(t, ada, "msg", "grace", "hello"); err == nil {
		t.Fatalf("a message with no remote was reported sent:\n%s", out)
	}
}
