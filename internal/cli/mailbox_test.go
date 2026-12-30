package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/web"
)

const mailboxAsked = "Create your mailbox now?"

// sharedBoard is two boards of two people, each on a computer of their own, with
// something on the remote already. Nobody has a mailbox.
func sharedBoard(t *testing.T) (ada, grace string) {
	t.Helper()
	ada, grace = twoBoards(t)
	atKeyboard(t)
	knowPerson(t, on(t, ada), "zed")
	return ada, grace
}

func wantMailbox(t *testing.T, dir, want string) {
	t.Helper()
	if out := typed(t, on(t, dir), "", "mailbox", "--json"); !strings.Contains(out, `"mailbox": "`+want+`"`) {
		t.Errorf("the mailbox at %s, want %s:\n%s", dir, want, out)
	}
}

func hasKey(t *testing.T, dir string) bool {
	t.Helper()
	typed(t, dir, "", "fetch")
	return strings.Contains(peopleOn(t, dir), "jaira-key-v1.")
}

// 'jaira init' asks a person once they have a name. Only a yes creates the mailbox,
// and who has one is not asked again.
func TestInitOffersAMailbox(t *testing.T) {
	ada, _ := sharedBoard(t)
	on(t, ada)
	for _, later := range []string{"Ada\n\n", "later\n", "no\n", ""} {
		out := typed(t, ada, later, "init")
		if !strings.Contains(out, mailboxAsked) || !strings.Contains(out, "several people") || !strings.Contains(out, "several computers") || hasKey(t, ada) {
			t.Fatalf("%q: not asked, or a mailbox was created:\n%s", later, out)
		}
	}
	if out := typed(t, ada, "yes\n", "init"); !strings.Contains(out, "is on") || !hasKey(t, ada) {
		t.Fatalf("yes created none:\n%s", out)
	}
	if out := typed(t, ada, "yes\n", "init"); strings.Contains(out, mailboxAsked) {
		t.Errorf("asked again:\n%s", out)
	}
	typed(t, ada, "", "mailbox", "off")
	if out := typed(t, ada, "yes\n", "init"); strings.Contains(out, mailboxAsked) {
		t.Errorf("asked although it was switched off:\n%s", out)
	}
	wantMailbox(t, ada, "off")
}

// Nobody but a person at a terminal is asked, and nothing is created for the others,
// by no command that used to.
func TestNobodyElseIsOfferedAMailbox(t *testing.T) {
	for what, set := range map[string]func(t *testing.T) []string{
		"--json":           func(*testing.T) []string { return []string{"--json"} },
		"no terminal":      func(*testing.T) []string { atATerminal = func() bool { return false }; return nil },
		"JAIRA_SESSION_ID": func(t *testing.T) []string { t.Setenv("JAIRA_SESSION_ID", "s"); return nil },
		"CLAUDECODE":       func(t *testing.T) []string { t.Setenv("CLAUDECODE", "1"); return nil },
	} {
		t.Run(what, func(t *testing.T) {
			ada, _ := sharedBoard(t)
			on(t, ada)
			args := set(t)
			if out := typed(t, ada, "yes\nyes\n", append([]string{"init"}, args...)...); strings.Contains(out, mailboxAsked) {
				t.Errorf("asked:\n%s", out)
			}
			typed(t, ada, "", append([]string{"inbox"}, args...)...)
			if _, err := runAndSend(t, ada, "msg", "zed", "hello"); err == nil {
				t.Error("a message went out")
			}
			if hasKey(t, ada) {
				t.Error("a mailbox was created")
			}
		})
	}
}

// A yes on a board that nothing was sent of yet sends nothing, and is kept.
func TestAYesBeforeTheBoardIsShared(t *testing.T) {
	ada, grace := twoBoards(t)
	t.Setenv("JAIRA_USER", "")
	typed(t, on(t, ada), "", "mailbox", "on")
	wantMailbox(t, ada, "pending")
	if out := gitOut(t, ada, "ls-remote", "origin"); strings.TrimSpace(out) != "" {
		t.Errorf("something was sent:\n%s", out)
	}
	knowPerson(t, on(t, grace), "zed")
	on(t, ada)
	typed(t, ada, "", "inbox")
	wantMailbox(t, ada, "on")
}

// One command switches it on and off, for an agent too. While it is off nothing is
// sent to or by the person, and each side is told why.
func TestMailboxOnAndOff(t *testing.T) {
	ada, grace := sharedBoard(t)
	t.Setenv("CLAUDECODE", "1")
	wantMailbox(t, ada, "none")
	refused := func(dir, to, why string) {
		t.Helper()
		out, err := runAndSend(t, on(t, dir), "msg", to, "hello", "--about", "master", "--kind", "info")
		if exitCode(err) != ExitValidation || !strings.Contains(err.Error(), why) {
			t.Errorf("msg to %s: exit %d, %v, want %q\n%s", to, exitCode(err), err, why, out)
		}
	}
	gitRun(t, ada, "commit", "--quiet", "--allow-empty", "-m", "x")
	gitRun(t, ada, "branch", "-M", "master")
	typed(t, on(t, grace), "", "mailbox", "on")
	refused(ada, "grace", "you have no mailbox")
	typed(t, on(t, ada), "", "mailbox", "on")
	typed(t, on(t, ada), "", "msg", "grace", "hello", "--about", "master")
	refused(ada, "zed", "zed has no mailbox")
	typed(t, on(t, grace), "", "mailbox", "off")
	wantMailbox(t, grace, "off")
	refused(ada, "grace", "switched their mailbox off")
	if out := typed(t, on(t, grace), "", "inbox"); !strings.Contains(out, "hello") {
		t.Errorf("the message from before is gone:\n%s", out)
	}
	wantMailbox(t, grace, "off")
	typed(t, on(t, grace), "", "mailbox", "on")
	typed(t, on(t, ada), "", "msg", "grace", "again", "--about", "master")
	if _, err := runCLI(t, ada, "mailbox", "maybe"); err == nil {
		t.Error("an unknown word was taken")
	}
}

// In a fresh clone the first command may be this one, under a chosen name the people
// list does not have: the person must find their own mailbox again. A name of somebody
// else opens no mailbox, theirs least of all.
func TestTheMailboxIsUnderTheChosenName(t *testing.T) {
	ada, grace := sharedBoard(t)
	on(t, ada)
	typed(t, ada, "", "whoami", "--set", "Igor")
	gitRun(t, ada, "update-ref", "-d", "refs/jaira/people") // as before the first fetch
	typed(t, ada, "", "mailbox", "on")
	wantMailbox(t, ada, "on")

	on(t, grace)
	if out, err := runCLI(t, grace, "whoami", "--set", "Igor"); err == nil {
		t.Fatalf("a name of somebody else was taken:\n%s", out)
	}
	if _, err := runCLI(t, grace, "mailbox", "on"); exitCode(err) != ExitValidation || !strings.Contains(err.Error(), "whoami --join") {
		t.Errorf("mailbox on under a taken name: %v", err)
	}
	if n := strings.Count(peopleOn(t, grace), "jaira-key-v1."); n != 1 {
		t.Errorf("%d keys on the list, want Igor's one", n)
	}
	typed(t, grace, "", "whoami", "--join")
	typed(t, grace, "", "mailbox")
	if n := strings.Count(peopleOn(t, grace), "jaira-key-v1."); n != 2 {
		t.Errorf("%d keys after the second computer said who it is, want 2", n)
	}
}

// A yes given before there was a remote is carried out by a fetch and by asking how
// the mailbox stands. Without git there is nothing to wait for.
func TestAKeptYesIsCarriedOut(t *testing.T) {
	for _, cmd := range []string{"fetch", "mailbox", "inbox"} {
		t.Run(cmd, func(t *testing.T) {
			ada, _ := sharedBoard(t)
			on(t, ada)
			url := strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
			gitRun(t, ada, "remote", "remove", "origin")
			wantYes := typed(t, ada, "", "mailbox", "on")
			if !strings.Contains(wantYes, "first fetch that can") {
				t.Errorf("without a remote: %s", wantYes)
			}
			gitRun(t, ada, "remote", "add", "origin", url)
			typed(t, ada, "", cmd)
			if n := strings.Count(peopleOn(t, ada), "jaira-key-v1."); n != 1 {
				t.Errorf("after %s there are %d keys", cmd, n)
			}
		})
	}
	atKeyboard(t)
	plain := t.TempDir()
	if out := typed(t, on(t, plain), "Ada\nyes\n", "init"); strings.Contains(out, mailboxAsked) {
		t.Errorf("asked without git:\n%s", out)
	}
	if _, err := runCLI(t, plain, "mailbox", "on"); exitCode(err) != ExitValidation {
		t.Errorf("mailbox on without git: %v", err)
	}
}

// A remote that refuses the list keeps the yes waiting and says why; it is done once
// the remote takes it.
func TestAKeptYesSaysWhyItWaits(t *testing.T) {
	ada, _ := sharedBoard(t)
	on(t, ada)
	url := strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
	gitRun(t, ada, "remote", "remove", "origin")
	typed(t, ada, "", "mailbox", "on")
	gitRun(t, ada, "remote", "add", "origin", url)
	hook := filepath.Join(url, "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho no writing here >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"mailbox", "inbox", "fetch"} {
		said := stderrOf(t, func() { typed(t, ada, "", cmd) })
		if !strings.Contains(said, "could not be created yet") || !strings.Contains(said, "no writing here") {
			t.Errorf("%s says nothing of the refusal: %q", cmd, said)
		}
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	wantMailbox(t, ada, "on")
}

// The list that comes with a fetch can have the person under another name than this
// computer went by: their git name, or one it knows by their email only. The mailbox is on that line, not on a second one, and
// what others send there arrives.
func TestTheMailboxIsOnTheLineTheListHasThePersonOn(t *testing.T) {
	for _, c := range []struct {
		chosen, listed string // the name set here, "" for none, and the one on the list
		first          string
	}{
		{"Igor", "ada", "mailbox on"}, {"Igor", "ada", "fetch"}, {"Igor", "ada", "inbox"}, {"Igor", "ada", "mailbox"},
		{"", "Ada L", "mailbox on"}, {"", "Ada L", "fetch"}, {"", "Ada L", "inbox"}, {"", "Ada L", "mailbox"},
	} {
		first := strings.Fields(c.first)
		t.Run(c.chosen+" "+c.first, func(t *testing.T) {
			ada, grace := sharedBoard(t)
			on(t, ada)
			url := strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
			gitRun(t, ada, "remote", "remove", "origin")
			if c.chosen != "" {
				typed(t, ada, "", "whoami", "--set", c.chosen)
			}
			if len(first) == 1 {
				typed(t, ada, "", "mailbox", "on") // kept
			}
			// A line with nobody's id on it.
			if out, err := runAndSend(t, on(t, grace), "people", "alias", c.listed, "ada@example.test"); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			typed(t, grace, "", "mailbox", "on")

			on(t, ada)
			gitRun(t, ada, "remote", "add", "origin", url)
			typed(t, ada, "", first...)
			wantMailbox(t, ada, "on")
			if n := strings.Count(peopleOn(t, ada), "jaira-key-v1."); n != 2 {
				t.Fatalf("%d keys, want one of each:\n%s", n, peopleOn(t, ada))
			}
			on(t, grace)
			gitRun(t, grace, "checkout", "--quiet", "-b", "talk")
			gitRun(t, grace, "commit", "--quiet", "--allow-empty", "-m", "start")
			if out, err := runAndSend(t, grace, "msg", c.listed, "are you there?", "--about", "talk"); err != nil {
				t.Fatalf("msg: %v\n%s", err, out)
			}
			if out := typed(t, on(t, ada), "", "inbox"); !strings.Contains(out, "are you there?") {
				t.Errorf("the message is not in the inbox:\n%s", out)
			}
		})
	}
}

// A yes for a name that turns out to be somebody else's waits until the person has
// said who they are, and is still theirs then.
func TestAKeptYesOutlivesATakenName(t *testing.T) {
	ada, grace := sharedBoard(t)
	on(t, ada)
	url := strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
	gitRun(t, ada, "remote", "remove", "origin")
	typed(t, ada, "", "whoami", "--set", "Igor")
	typed(t, ada, "", "mailbox", "on")
	typed(t, on(t, grace), "", "whoami", "--set", "Igor")
	typed(t, grace, "", "mailbox", "on")
	on(t, ada)
	gitRun(t, ada, "remote", "add", "origin", url)
	for range 2 {
		if said := stderrOf(t, func() { typed(t, ada, "", "fetch") }); !strings.Contains(said, "whoami --here") {
			t.Errorf("fetch says %q", said)
		}
		wantMailbox(t, ada, "pending")
	}
	typed(t, ada, "", "whoami", "--here", "Igor of the desk")
	typed(t, ada, "", "fetch")
	wantMailbox(t, ada, "on")
	if n := strings.Count(peopleOn(t, ada), "jaira-key-v1."); n != 2 {
		t.Errorf("%d keys, want one of each", n)
	}
}

// Under a name the list came with only now the first message already says that the
// person's other computers cannot read it.
func TestTheFirstMessageUnderANewNameSaysWhoCannotReadIt(t *testing.T) {
	ada, grace := sharedBoard(t)
	typed(t, on(t, grace), "", "mailbox", "on")
	laptop := ada + "-laptop"
	gitRun(t, filepath.Dir(ada), "clone", "--quiet", strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin")), laptop)
	gitRun(t, laptop, "config", "user.name", "laptop user")
	gitRun(t, laptop, "config", "user.email", "ada@example.test")
	gitRun(t, laptop, "checkout", "--quiet", "-b", "talk")
	gitRun(t, laptop, "commit", "--quiet", "--allow-empty", "-m", "start")
	typed(t, on(t, ada), "", "whoami", "--set", "Ada L")
	typed(t, ada, "", "mailbox", "on")
	typed(t, on(t, laptop), "", "init")
	_, _ = runAndSend(t, laptop, "whoami", "--set", "Ada L") // asks for the next one
	typed(t, laptop, "", "whoami", "--join")
	typed(t, on(t, ada), "", "people", "rename", "Ada L", "Ada of the desk")
	on(t, laptop)
	for i := range 2 {
		if said := stderrOf(t, func() { typed(t, laptop, "", "msg", "grace", "hello", "--about", "talk") }); !strings.Contains(said, "no other computer of yours counts here") {
			t.Errorf("message %d says %q", i+1, said)
		}
	}
}

// A git name can be two people's. Where the line it leads to carries another computer's
// id, no key goes there and nothing is switched off there until the person said that the
// line is theirs, or who else they are.
func TestAGitNameAloneIsNotThePerson(t *testing.T) {
	name := "anna"
	setup := func(t *testing.T) (bob string) {
		anna, _ := sharedBoard(t)
		gitRun(t, on(t, anna), "config", "user.name", "dev")
		if name != "" {
			typed(t, anna, "", "whoami", "--set", name)
		}
		typed(t, anna, "", "mailbox", "on")
		bob = anna + "-bob"
		gitRun(t, filepath.Dir(anna), "clone", "--quiet", strings.TrimSpace(gitOut(t, anna, "remote", "get-url", "origin")), bob)
		gitRun(t, bob, "config", "user.name", "dev")
		gitRun(t, bob, "config", "user.email", "bob@example.test")
		typed(t, on(t, bob), "", "init")
		return bob
	}
	keys := func(t *testing.T, bob string) int {
		typed(t, bob, "", "inbox")
		return strings.Count(peopleOn(t, bob), "jaira-key-v1.")
	}
	// Her name is another one, the git name itself, or none was chosen and the line has no id.
	for _, name = range []string{"anna", "dev", ""} {
		t.Run("nothing is done unasked, named "+name, func(t *testing.T) {
			bob := setup(t)
			before := peopleOn(t, bob)
			typed(t, bob, "", "inbox")
			typed(t, bob, "", "mailbox")
			wantMailbox(t, bob, "unsure")
			for _, c := range []string{"on", "off"} {
				if out, err := runAndSend(t, bob, "mailbox", c); err == nil || !strings.Contains(err.Error(), "whoami --join") {
					t.Errorf("mailbox %s: %v\n%s", c, err, out)
				}
			}
			if n := keys(t, bob); n != 1 || peopleOn(t, bob) != before {
				t.Errorf("%d keys on the list, want anna's alone:\n%s", n, peopleOn(t, bob))
			}
		})
	}
	// Jaira puts the id of a computer with a chosen name on a line by itself: not on hers.
	t.Run("her line has no id, and he a name", func(t *testing.T) {
		name = ""
		bob := setup(t)
		if err := os.WriteFile(filepath.Join(bob+"-home", "name"), []byte("bob\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		before := strings.Split(peopleOn(t, bob), "\ndev: ")[1]
		typed(t, bob, "", "fetch")
		if n := keys(t, bob); n != 1 {
			t.Errorf("%d keys, want hers alone:\n%s", n, peopleOn(t, bob))
		}
		typed(t, bob, "", "whoami", "--set", "bob")
		typed(t, bob, "", "mailbox", "on")
		typed(t, bob, "", "mailbox", "off")
		if after := peopleOn(t, bob); !strings.Contains(after, "\ndev: "+strings.SplitN(before, "\n", 2)[0]+"\n") || !strings.Contains(after, "\nbob: ") {
			t.Errorf("her line was %q, now:\n%s", before, after)
		}
	})
	name = "anna"
	t.Run("it is them", func(t *testing.T) {
		bob := setup(t)
		if _, err := runAndSend(t, bob, "whoami", "--set", "anna"); err == nil || !strings.Contains(err.Error(), "--join") {
			t.Errorf("whoami --set: %v", err)
		}
		typed(t, bob, "", "whoami", "--join")
		if n := keys(t, bob); n != 2 {
			t.Errorf("%d keys, want the second computer joined unasked", n)
		}
		wantMailbox(t, bob, "on")
	})
	t.Run("it is somebody else", func(t *testing.T) {
		bob := setup(t)
		typed(t, bob, "", "whoami", "--set", "bob")
		wantMailbox(t, bob, "none")
		typed(t, bob, "", "mailbox", "on")
		if n := keys(t, bob); n != 2 || !strings.Contains(peopleOn(t, bob), "\nbob: ") {
			t.Errorf("%d keys, want bob on a line of his own:\n%s", n, peopleOn(t, bob))
		}
	})
}

// oldSharedLine is a board after jaira 0.8, which put the key of every computer on the
// line git's name led to, without an id: two computers with the git name dev, and grace.
func oldSharedLine(t *testing.T) (ada, laptop, grace string) {
	t.Helper()
	ada, grace = sharedBoard(t)
	typed(t, on(t, grace), "", "mailbox", "on")
	gitRun(t, on(t, ada), "config", "user.name", "dev")
	typed(t, ada, "", "mailbox", "on")
	laptop = ada + "-laptop"
	gitRun(t, filepath.Dir(ada), "clone", "--quiet", strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin")), laptop)
	gitRun(t, laptop, "config", "user.name", "dev")
	typed(t, on(t, laptop), "", "init")
	t.Setenv("JAIRA_USER", "dev") // is taken at its word, as 0.8 took git's name
	typed(t, laptop, "", "inbox")
	t.Setenv("JAIRA_USER", "")
	if line := lineOf(t, laptop, "dev"); strings.Count(line, "jaira-key-v1.") != 2 || strings.Contains(line, "id=") {
		t.Fatalf("not the line of 0.8:\n%s", line)
	}
	return ada, laptop, grace
}

// lineOf is the line of the people list that is called name, "" for none.
func lineOf(t *testing.T, dir, name string) string {
	t.Helper()
	for _, line := range strings.Split(peopleOn(t, dir), "\n") {
		if strings.HasPrefix(line, name+":") {
			return line
		}
	}
	return ""
}

// ownPrint is the fingerprint of the key of the computer at dir.
func ownPrint(t *testing.T, dir, name string) string {
	t.Helper()
	for _, k := range jsonCLI(t, on(t, dir), "people", "trust", name)["keys"].([]any) {
		if k := k.(map[string]any); k["this_computer"] == true {
			return k["fingerprint"].(string)
		}
	}
	t.Fatalf("no key of this computer on the line %s", name)
	return ""
}

// Two people whose keys stand on one line since 0.8: each says who they are, on a line
// there already or a new one, and takes the own key along only. The other key is named.
func TestTwoPeopleLeaveASharedLineWithTheirOwnKey(t *testing.T) {
	for _, joins := range []bool{true, false} {
		ada, bob, grace := oldSharedLine(t)
		his, hers := ownPrint(t, bob, "dev"), ownPrint(t, ada, "dev")
		if out, err := runAndSend(t, on(t, grace), "msg", "dev", "to whoever that is"); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		typed(t, on(t, bob), "", "fetch")
		if joins {
			typed(t, on(t, grace), "", "people", "alias", "Bob", "bob@example.test")
			if _, err := runAndSend(t, on(t, bob), "whoami", "--set", "Bob"); exitCode(err) != ExitValidation {
				t.Fatalf("a name on the list: %v", err)
			}
		} else {
			// She is first, so the shared line is hers when he says who he is.
			if out := typed(t, on(t, ada), "", "whoami", "--set", "Ada L"); !strings.Contains(out, "on your line") || !strings.Contains(out, his) {
				t.Errorf("his key on her line is not named:\n%s", out)
			}
		}
		args := []string{"whoami", "--set", "Bob"}
		if joins {
			args = []string{"whoami", "--join"}
		}
		out := typed(t, on(t, bob), "", args...)
		if !strings.Contains(out, "stay on the line") || !strings.Contains(out, hers) || strings.Contains(out, his) {
			t.Errorf("joins %v: her key is not named as left:\n%s", joins, out)
		}
		if out := typed(t, bob, "", "messages"); !strings.Contains(out, "to whoever that is") {
			t.Errorf("joins %v: the message to the shared line is lost for him:\n%s", joins, out)
		}
		typed(t, on(t, ada), "", "fetch")
		if p, q := ownPrint(t, bob, "Bob"), ownPrint(t, ada, "dev"); p != his || q != hers {
			t.Errorf("joins %v: keys %s and %s, want %s and %s", joins, p, q, his, hers)
		}
		for _, name := range []string{"Bob", "dev", "Ada L"} {
			if n := strings.Count(lineOf(t, ada, name), "jaira-key-v1."); n > 1 {
				t.Errorf("joins %v: %d keys on the line %s:\n%s", joins, n, name, peopleOn(t, ada))
			}
		}
		for _, dir := range []string{ada, bob} {
			wantMailbox(t, dir, "on")
		}
	}
}

// chooseName is a name the person chose on another board of the computer at dir.
func chooseName(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir+"-home", "name"), []byte(name+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// With his key on a line that is somebody else's by now nothing moves unasked: he goes on
// under it, is asked whether that is him, and the answer moves his key.
func TestAKeyMovesOnlyWhenThePersonSaysWhoTheyAre(t *testing.T) {
	for _, answer := range []string{"keyboard", "page"} {
		ada, bob, grace := oldSharedLine(t)
		his := ownPrint(t, bob, "dev")
		if out, err := runAndSend(t, on(t, bob), "msg", "grace", "from the shared line"); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		typed(t, on(t, ada), "", "whoami", "--set", "Ada L")
		chooseName(t, bob, "Bob")
		typed(t, on(t, bob), "", "fetch")
		before := lineOf(t, bob, "Ada L")
		for _, args := range [][]string{{"mailbox", "on"}, {"inbox"}} {
			if out, err := runAndSend(t, bob, args...); err != nil {
				t.Errorf("%v: %v\n%s", args, err, out)
			}
		}
		// It would reach grace as a message of hers.
		if _, err := runAndSend(t, bob, "msg", "grace", "under her name"); exitCode(err) != ExitValidation || !strings.Contains(err.Error(), "whoami --set") {
			t.Errorf("a message from her line: exit %d, %v", exitCode(err), err)
		}
		typed(t, on(t, grace), "", "inbox")
		if out := typed(t, grace, "", "messages"); !strings.Contains(out, "from the shared line") || strings.Contains(out, "under her name") {
			t.Errorf("his message does not count:\n%s", out)
		}
		if after := lineOf(t, on(t, bob), "Ada L"); after != before || lineOf(t, bob, "Bob") != "" {
			t.Errorf("moved unasked:\n%s", peopleOn(t, bob))
		}
		wantMailbox(t, bob, "on")
		// The line is about her by now: he switches nothing there, and takes no key off.
		if _, err := runAndSend(t, bob, "mailbox", "off"); err == nil || !strings.Contains(err.Error(), "whoami") {
			t.Errorf("he switched her mailbox off: %v", err)
		}
		typed(t, on(t, ada), "", "mailbox", "off")
		if _, err := runAndSend(t, on(t, bob), "mailbox", "on"); err == nil {
			t.Error("he switched her mailbox on")
		}
		typed(t, on(t, ada), "", "mailbox", "on")
		typed(t, on(t, bob), "", "fetch")
		if after := lineOf(t, bob, "Ada L"); after != before {
			t.Errorf("her line was\n%s\nand is\n%s", before, after)
		}
		if q := askedHere(bob); q.Ask != askIfLine || q.Here != "Ada L" {
			t.Errorf("not asked whether he is her: %+v", q)
		}
		// The page asks as well and sends nothing meanwhile. Its yes would join another
		// line, so it names the commands that do it.
		if q := openQuestion(bob); q.Ask != askIfYou || q.Here != "Ada L" {
			t.Errorf("the page does not ask: %+v", q)
		}
		if err := answerFromPage(bob, web.NameAnswer{Do: "set", Name: "Bob"}); err != nil || openQuestion(bob).Ask != askIfYou {
			t.Errorf("a name typed on the page settles it: %v", err)
		}
		if err := answerFromPage(bob, web.NameAnswer{Do: "join"}); !errors.Is(err, web.ErrInvalid) || !strings.Contains(err.Error(), "jaira whoami") {
			t.Errorf("the page's yes: %v", err)
		}
		src, _ := pageOn(t, bob)
		if _, err := src.SendMessage(web.Outgoing{To: "grace", Text: "too early"}); err == nil || !strings.Contains(err.Error(), "what to call you") {
			t.Errorf("the page sends before he said who he is: %v", err)
		}
		if lineOf(t, bob, "Bob") != "" || lineOf(t, bob, "Ada L") != before {
			t.Errorf("the page moved something:\n%s", peopleOn(t, bob))
		}
		said := ""
		if answer == "keyboard" {
			said = typed(t, bob, "n\nBob\n", "init")
		} else {
			if err := answerFromPage(bob, web.NameAnswer{Do: "here", Name: "Bob"}); err != nil {
				t.Fatal(err)
			}
			said = typed(t, bob, "", "inbox")
		}
		if !strings.Contains(said, "send it again") {
			t.Errorf("%s: not said that the key has moved:\n%s", answer, said)
		}
		if ownPrint(t, bob, "Bob") != his || strings.Count(lineOf(t, bob, "Ada L"), "jaira-key-v1.") != 1 {
			t.Errorf("%s: his key is not on his line alone:\n%s", answer, peopleOn(t, bob))
		}
	}
}

// --join means the chosen name where the list has it, also from a line that is somebody
// else's by now.
func TestJoinMeansTheChosenName(t *testing.T) {
	ada, bob, grace := oldSharedLine(t)
	his := ownPrint(t, bob, "dev")
	typed(t, on(t, ada), "", "whoami", "--set", "Ada L")
	typed(t, on(t, grace), "", "people", "alias", "Bob", "bob@example.test")
	if _, err := runAndSend(t, on(t, bob), "whoami", "--set", "Bob"); exitCode(err) != ExitValidation {
		t.Fatalf("a name on the list: %v", err)
	}
	if q := askedHere(bob); q.Here != "Bob" {
		t.Errorf("asked about %+v", q)
	}
	typed(t, bob, "", "whoami", "--join")
	if ownPrint(t, bob, "Bob") != his || strings.Count(lineOf(t, bob, "Ada L"), "id=") != 1 {
		t.Errorf("he joined another line:\n%s", peopleOn(t, bob))
	}
}

// A yes is about the line that was shown. Where the name has gone to somebody else since,
// nothing is joined: at the keyboard, by the command an agent runs, and on the page.
func TestAYesIsAboutTheLineThatWasShown(t *testing.T) {
	ada, bob, grace := oldSharedLine(t)
	typed(t, on(t, ada), "", "whoami", "--set", "Ada L")
	typed(t, on(t, bob), "", "fetch")
	chooseName(t, bob, "Bob")
	shown := askedHere(bob)
	if out := typed(t, bob, "", "whoami"); !strings.Contains(out, "--set='Ada L'") {
		t.Errorf("whoami names no command:\n%s", out)
	}
	typed(t, on(t, ada), "", "whoami", "--set", "Ada Lovelace")
	typed(t, ada, "", "people", "unalias", "Ada Lovelace", "Ada L")
	typed(t, on(t, grace), "", "whoami", "--set", "Ada L")
	unchanged := func(what string, err error) {
		t.Helper()
		if !errors.Is(err, errLineChanged) && (err == nil || !strings.Contains(err.Error(), errLineChanged.Error())) {
			t.Errorf("%s: %v", what, err)
		}
		if strings.Contains(peopleOn(t, bob), coreidentity.UserID()) {
			t.Errorf("%s joined a line:\n%s", what, peopleOn(t, bob))
		}
	}
	_, err := joinLine(on(t, bob), shown.Here, shown.line)
	unchanged("the keyboard", err)

	typed(t, on(t, grace), "", "people", "alias", "Bob", "bob@example.test")
	typed(t, on(t, bob), "", "fetch")
	// The page asks about a line, and the yes comes when it asks about another one.
	if err := answerFromPage(bob, web.NameAnswer{Do: "join"}); !errors.Is(err, web.ErrInvalid) {
		t.Errorf("the page's yes: %v", err)
	}
	if strings.Contains(peopleOn(t, bob), coreidentity.UserID()) {
		t.Errorf("the page joined a line:\n%s", peopleOn(t, bob))
	}
	// The line Bob goes to somebody else before 'whoami --join' arrives.
	if _, _, err := people.Update(&gitref.Repo{Dir: grace, Remote: "origin"}, func(l *people.List) (bool, error) {
		return l.AddKey("Bob", people.KeyPrefix+"v1.stranger")
	}); err != nil {
		t.Fatal(err)
	}
	_, err = runAndSend(t, on(t, bob), "whoami", "--join")
	unchanged("whoami --join", err)
}

// The same where the list has nobody of that name, and where this clone does not know yet
// that it has: the line he stands on is never taken for the one he named.
func TestJoinNeverTakesTheLineOneStandsOn(t *testing.T) {
	for _, known := range []bool{false, true} {
		ada, bob, grace := oldSharedLine(t)
		his := ownPrint(t, bob, "dev")
		typed(t, on(t, ada), "", "whoami", "--set", "Ada L")
		typed(t, on(t, bob), "", "fetch")
		if known {
			typed(t, on(t, grace), "", "people", "alias", "Bob", "bob@example.test")
		}
		typed(t, on(t, bob), "", "whoami", "--set", "Bob", "--join")
		if ownPrint(t, bob, "Bob") != his || strings.Count(lineOf(t, bob, "Ada L"), "id=") != 1 {
			t.Errorf("known %v: he joined another line:\n%s", known, peopleOn(t, bob))
		}
	}
}

// On a line with her id he takes no key off by his key alone.
func TestDistrustNeedsMoreThanAKeyBesideAnID(t *testing.T) {
	ada, bob, _ := oldSharedLine(t)
	hers := ownPrint(t, ada, "dev")
	typed(t, on(t, ada), "", "whoami", "--set", "dev")
	typed(t, on(t, bob), "", "fetch")
	before := lineOf(t, bob, "dev")
	if out := typed(t, bob, "", "people", "distrust", hers); !strings.Contains(out, "whoami --join") || lineOf(t, bob, "dev") != before {
		t.Errorf("said\n%s\nthe line was\n%s\nand is\n%s", out, before, lineOf(t, bob, "dev"))
	}
}

// Two computers of one person with one chosen name stay one person.
func TestTwoComputersWithOneChosenNameAreNotSplit(t *testing.T) {
	ada, laptop, _ := oldSharedLine(t)
	chooseName(t, ada, "Ada")
	chooseName(t, laptop, "Ada")
	for _, dir := range []string{ada, laptop, ada} {
		typed(t, on(t, dir), "", "fetch")
		wantMailbox(t, dir, "on")
	}
	typed(t, on(t, laptop), "y\n", "init")
	if line := lineOf(t, laptop, "dev"); strings.Count(line, "id=") != 2 || strings.Count(line, "jaira-key-v1.") != 2 || lineOf(t, laptop, "Ada") != "" {
		t.Errorf("not one line with both computers:\n%s", peopleOn(t, laptop))
	}
}

// He changed git's name before he says who he is: the list does not say whose the old line
// is, so his key stays there, and jaira says so with the way out, which works. Where the
// remote refuses the list, nothing is said to have moved.
func TestAKeyUnderAnOldGitNameIsTold(t *testing.T) {
	ada, bob, _ := oldSharedLine(t)
	his := ownPrint(t, bob, "dev")
	gitRun(t, bob, "config", "user.name", "bob")
	const told = "also stands on the line dev"
	typed(t, on(t, bob), "Bob\n", "init")
	if out := typed(t, bob, "", "whoami"); !strings.Contains(out, told) || !strings.Contains(out, "git config user.name dev") {
		t.Errorf("whoami does not say where his key is:\n%s", out)
	}
	if out := typed(t, bob, "", "whoami", "--set", "Bob"); !strings.Contains(out, told) {
		t.Errorf("--set does not say where his key is:\n%s", out)
	}
	gitRun(t, bob, "config", "user.name", "dev")
	hook := filepath.Join(strings.TrimSpace(gitOut(t, bob, "remote", "get-url", "origin")), "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	before := peopleOn(t, bob)
	if out := typed(t, bob, "", "whoami", "--set", "Bob"); strings.Contains(out, "send it again") || !strings.Contains(out, "does not have it yet") || peopleOn(t, bob) != before {
		t.Errorf("told as done though the remote refused it:\n%s", out)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	if out := typed(t, bob, "", "whoami", "--set", "Bob"); !strings.Contains(out, "send it again") || strings.Contains(out, told) {
		t.Errorf("not said that the key has moved:\n%s", out)
	}
	if ownPrint(t, bob, "Bob") != his || strings.Count(lineOf(t, bob, "dev"), "jaira-key-v1.") != 1 {
		t.Errorf("his key is not on his line alone:\n%s", peopleOn(t, bob))
	}
	for _, dir := range []string{ada, bob} {
		wantMailbox(t, dir, "on")
	}
}

// A computer that joined a line whose mailbox is off has its id there and no key. The person
// joins another line with it: their mailbox stays off, and no key of theirs goes out.
func TestAnOffMailboxStaysOffAfterAJoin(t *testing.T) {
	ada, laptop, grace := oldSharedLine(t)
	typed(t, on(t, ada), "", "whoami", "--set", "Ada L")
	typed(t, ada, "", "mailbox", "off")
	typed(t, on(t, grace), "", "whoami", "--set", "Berk")
	pc := ada + "-pc"
	gitRun(t, filepath.Dir(ada), "clone", "--quiet", strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin")), pc)
	gitRun(t, pc, "config", "user.name", "pc")
	typed(t, on(t, pc), "", "init")
	for _, name := range []string{"Ada L", "Berk"} {
		if _, err := runAndSend(t, pc, "whoami", "--set", name); exitCode(err) != ExitValidation {
			t.Fatalf("whoami --set %s: %v", name, err)
		}
		typed(t, pc, "", "whoami", "--join")
		typed(t, pc, "", "inbox")
	}
	wantMailbox(t, pc, "off")
	if line := lineOf(t, pc, "Berk"); strings.Count(line, "jaira-key-v1.") != 1 {
		t.Errorf("a key went out though the mailbox was off:\n%s", peopleOn(t, pc))
	}
	wantMailbox(t, laptop, "off")
}

// He switched the mailbox of the shared line off, and then she said that the line is hers:
// his own line starts off, and he is told so with the command that switches it on.
func TestAnOffFromBeforeHerIDStaysHis(t *testing.T) {
	ada, bob, grace := oldSharedLine(t)
	typed(t, on(t, bob), "", "mailbox", "off")
	typed(t, on(t, ada), "", "whoami", "--set", "Ada L")
	if out := typed(t, on(t, bob), "", "whoami", "--set", "Bob"); !strings.Contains(out, "is off") || !strings.Contains(out, "'jaira mailbox on'") {
		t.Errorf("not told that the mailbox is off:\n%s", out)
	}
	wantMailbox(t, bob, "off")
	if _, err := runAndSend(t, on(t, grace), "msg", "Bob", "hi"); err == nil {
		t.Error("a message went to a mailbox he had switched off")
	}
	if out := typed(t, on(t, bob), "", "mailbox", "on"); strings.Contains(out, "is off") {
		t.Error(out)
	}
	wantMailbox(t, bob, "on")
}

// An agent under JAIRA_USER has the keys of the computers it runs on on a line of its own.
// The person at one of them says who they are: the agent keeps its key, the person their mailbox.
func TestAnAgentOnTwoComputersKeepsItsKey(t *testing.T) {
	ada, grace := sharedBoard(t)
	typed(t, on(t, ada), "", "whoami", "--set", "Ada L")
	typed(t, ada, "", "mailbox", "on")
	for _, dir := range []string{ada, grace} {
		t.Setenv("JAIRA_USER", "bot")
		typed(t, on(t, dir), "", "mailbox", "on")
		typed(t, dir, "", "inbox")
	}
	typed(t, grace, "", "mailbox", "off")
	t.Setenv("JAIRA_USER", "")
	typed(t, on(t, ada), "", "fetch")
	before := lineOf(t, ada, "bot")
	if strings.Count(before, "jaira-key-v1.") != 2 {
		t.Fatalf("not two computers of one agent:\n%s", peopleOn(t, ada))
	}
	typed(t, ada, "", "whoami", "--set", "Ada L")
	typed(t, ada, "", "whoami", "--set", "Ada Lovelace")
	if after := lineOf(t, ada, "bot"); after != before {
		t.Errorf("the agent's line was\n%s\nand is\n%s", before, after)
	}
	wantMailbox(t, ada, "on")
}

// Who only shares a git name with a line takes no key off it, and is told what to do.
func TestDistrustLeavesTheLineOfSomebodyElse(t *testing.T) {
	anna, _ := sharedBoard(t)
	gitRun(t, on(t, anna), "config", "user.name", "dev")
	typed(t, anna, "", "mailbox", "on")
	fp := ownPrint(t, anna, "dev")
	bob := anna + "-bob"
	gitRun(t, filepath.Dir(anna), "clone", "--quiet", strings.TrimSpace(gitOut(t, anna, "remote", "get-url", "origin")), bob)
	gitRun(t, bob, "config", "user.name", "dev")
	typed(t, on(t, bob), "", "init")
	before := peopleOn(t, bob)
	out := typed(t, bob, "", "people", "distrust", fp)
	if !strings.Contains(out, "whoami --set") || !strings.Contains(out, "whoami --join") {
		t.Errorf("not said what to do:\n%s", out)
	}
	if after := peopleOn(t, bob); after != before {
		t.Errorf("the list was\n%s\nand is\n%s", before, after)
	}
	wantMailbox(t, anna, "on")
	// Once the person said that the line is theirs, the key goes.
	if _, err := runAndSend(t, on(t, bob), "whoami", "--set", "dev"); exitCode(err) != ExitValidation {
		t.Fatalf("whoami --set: %v", err)
	}
	if out := typed(t, bob, "", "whoami", "--join"); !strings.Contains(out, fp) {
		t.Errorf("the key beside his is not named before he has one there:\n%s", out)
	}
	if out := typed(t, bob, "", "people", "distrust", fp); strings.Contains(out, "still stands") {
		t.Errorf("their own line keeps the key:\n%s", out)
	}
}

// Both computers of a person whose line is from jaira 0.8 keep the mailbox, and nothing is
// asked of them.
func TestTwoComputersOfAnOlderJairaKeepTheMailbox(t *testing.T) {
	ada, laptop, _ := oldSharedLine(t)
	before := peopleOn(t, laptop)
	for _, dir := range []string{ada, laptop} {
		wantMailbox(t, on(t, dir), "on")
		typed(t, dir, "", "inbox")
		if out, err := runAndSend(t, dir, "msg", "grace", "from "+filepath.Base(dir)); err != nil {
			t.Errorf("%v\n%s", err, out)
		}
	}
	if after := peopleOn(t, laptop); after != before {
		t.Errorf("the list was\n%s\nand is\n%s", before, after)
	}
	// One of them says who they are: the other one still has the mailbox.
	typed(t, laptop, "", "whoami", "--set", "Dev")
	for _, dir := range []string{laptop, ada} {
		typed(t, on(t, dir), "", "fetch")
		wantMailbox(t, dir, "on")
	}
}
