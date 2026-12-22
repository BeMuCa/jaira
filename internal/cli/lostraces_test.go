package cli

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/refsync"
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

// The reader of a command's stderr goes away in the middle of the filed lines,
// as in 'jaira list 2>&1 | head -n 1'. What was not read stays on file, and the
// next command tells it.
func TestAFiledConflictSurvivesAnOutputThatBreaksOff(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	clone, _ := filedConflict(t,
		func(h string) []string { return []string{"delete", h, "--force"} },
		func(bare, id string) {
			f := remoteTicketFile(t, bare, id)
			secondWriter(t, bare, t.TempDir(), id, strings.Replace(f, "title: shared", "title: shared by grace", 1))
		})
	lost := lostRacesFile()
	b, err := os.ReadFile(lost)
	if err != nil {
		t.Fatal(err)
	}
	var one, many []refsync.Report
	if err := json.Unmarshal(b, &one); err != nil {
		t.Fatal(err)
	}
	for range 2000 { // more than a pipe holds, so the command is still writing
		many = append(many, one...)
	}
	if b, err = json.Marshal(many); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lost, b, 0o644); err != nil {
		t.Fatal(err)
	}

	bin := buildJaira(t, t.TempDir())
	list := func() *exec.Cmd {
		cmd := exec.Command(bin, "list")
		cmd.Dir = clone
		cmd.Env = append(os.Environ(), "JAIRA_NO_FETCH=1")
		return cmd
	}
	cmd := list()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = w
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	w.Close()
	in := bufio.NewReader(r)
	for line := ""; !strings.Contains(line, "was not sent"); {
		if line, err = in.ReadString('\n'); err != nil {
			t.Fatalf("no filed line before the end: %v", err)
		}
	}
	r.Close()
	_ = cmd.Wait() // killed by the pipe, or not, depending on the system

	if now, err := os.ReadFile(lost); err != nil || string(now) != string(b) {
		t.Fatalf("the filed lines are gone or changed: %v (%d of %d bytes)", err, len(now), len(b))
	}
	if _, err := os.Stat(lost + ".lock"); !os.IsNotExist(err) {
		t.Errorf("the lock is left behind: %v", err)
	}
	var next strings.Builder
	cmd = list()
	cmd.Stderr = &next
	if err := cmd.Run(); err != nil {
		t.Fatalf("list: %v\n%.500s", err, next.String())
	}
	if got := strings.Count(next.String(), "was not sent"); got != len(many) {
		t.Errorf("the next command told %d of %d", got, len(many))
	}
	if _, err := os.Stat(lost); !os.IsNotExist(err) {
		t.Errorf("told and still on file: %v", err)
	}
}
