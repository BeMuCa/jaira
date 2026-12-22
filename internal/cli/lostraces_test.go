package cli

import (
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

// stderrOf is what fn writes to stderr, where every line about a ref goes.
func stderrOf(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = old }()
	fn()
	w.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// filedConflict leaves one refused command on file, the way a background send
// does: args run without a network, theirs happens on the remote, and a
// detached fetch meets it.
func filedConflict(t *testing.T, args func(h string) []string, theirs func(bare, id string)) (clone, id string) {
	t.Helper()
	clone = cloneWithRemotes(t, "")
	h := ticketIn(t, clone, "shared")
	id = onlyRefID(t, clone)
	ok := func(args ...string) {
		t.Helper()
		if out, err := runCLI(t, clone, args...); err != nil {
			t.Fatalf("jaira %v: %v\n%s", args, err, out)
		}
	}
	ok("pull", h)
	bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	gitRun(t, clone, "remote", "set-url", "origin", "http://127.0.0.1:1/none")
	ok(args(h)...)
	gitRun(t, clone, "remote", "set-url", "origin", bare)
	theirs(bare, id)
	ok("fetch", "--background")
	if _, err := os.Stat(lostRacesFile()); err != nil {
		t.Fatalf("no conflict on file: %v", err)
	}
	return clone, id
}

func note(h string) []string { return []string{"note", h, "mine"} }

// nextCommand is what a plain command prints about refs afterwards.
func nextCommand(t *testing.T, clone string) string {
	t.Helper()
	return stderrOf(t, func() {
		if out, err := runCLI(t, clone, "list"); err != nil {
			t.Fatalf("list: %v\n%s", err, out)
		}
		tellLostRaces()
	})
}

// A refused delete marks no file, and nobody has seen it: it has to be told.
func TestARefusedDeleteMetInTheBackgroundIsTold(t *testing.T) {
	clone, id := filedConflict(t,
		func(h string) []string { return []string{"delete", h, "--force"} },
		func(bare, id string) {
			f := remoteTicketFile(t, bare, id)
			secondWriter(t, bare, t.TempDir(), id, strings.Replace(f, "title: shared", "title: shared by grace", 1))
		})
	if got := nextCommand(t, clone); !strings.Contains(got, ticket.Handle(id)+" was not sent: ") {
		t.Errorf("the refused delete is not told: %q", got)
	}
	if got := nextCommand(t, clone); strings.Contains(got, "was not sent") {
		t.Errorf("told twice: %q", got)
	}
}

// A fetch or pull for a program tells how the refusal ended, so the filed line
// goes: its advice would have the note written a second time.
func TestAConflictAFetchOrPullDealtWithIsNotToldAgain(t *testing.T) {
	for _, cmd := range []string{"fetch", "pull"} {
		t.Run(cmd, func(t *testing.T) {
			clone, id := filedConflict(t, note, func(bare, id string) {
				f := remoteTicketFile(t, bare, id)
				secondWriter(t, bare, t.TempDir(), id, strings.Replace(f, "title: shared", "title: shared by grace", 1))
			})
			args := []string{cmd, "--json"}
			if cmd == "pull" {
				args = append(args, id)
			}
			var out string
			errOut := stderrOf(t, func() {
				var err error
				if out, err = runCLI(t, clone, args...); err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out)
				}
			})
			if !strings.Contains(out+errOut, `"kept"`) {
				t.Errorf("%s does not say where the refused version is kept:\n%s%s", cmd, out, errOut)
			}
			if got := nextCommand(t, clone); strings.Contains(got, "was not sent") {
				t.Errorf("told after it was dealt with: %q", got)
			}
		})
	}
}

// The other side took the ticket off its ref. A pull lifts the refusal like a
// fetch does, so it has to say why there was one.
func TestAPullSaysThatTheTicketWasTakenOffItsRef(t *testing.T) {
	clone, id := filedConflict(t, note, func(bare, id string) {
		if out, err := exec.Command("git", "-C", bare, "update-ref", "-d", gitref.RefName(id)).CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	})
	h := ticket.Handle(id)
	if out, err := runCLI(t, clone, "note", h, "again"); err == nil {
		t.Fatalf("the write passed before anybody was told:\n%s", out)
	}
	out, err := runCLI(t, clone, "pull", h)
	if err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	if !strings.Contains(out, "taken off its ref by somebody else") {
		t.Errorf("the pull does not say it: %q", out)
	}
	if out, err := runCLI(t, clone, "note", h, "again"); err != nil {
		t.Fatalf("after the pull it is the person's choice: %v\n%s", err, out)
	}
}
