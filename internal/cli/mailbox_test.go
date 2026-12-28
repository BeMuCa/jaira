package cli

import (
	"strings"
	"testing"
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
