package cli

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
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
	if n := len(filed(t)); n != 1 {
		t.Fatalf("%d conflicts on file, want 1", n)
	}
	return clone, id
}

func filed(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(lostRacesDir(), "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	return files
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

// The output of a command is not the command's: its reader goes away in the
// middle of the filed lines ('jaira list 2>&1 | head -n 1'), or stands still
// while a background send meets the next conflict. Neither loses one.
func TestNoFiledConflictIsLostToAnOutputThatBreaksOffOrStandsStill(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	clone := cloneWithRemotes(t, "")
	ticketIn(t, clone, "shared")
	bin := buildJaira(t, t.TempDir())
	s := ticketStore(t, clone)
	conflict := func(id, kept string) refsync.Report {
		return refsync.Report{Kept: kept, Result: outbox.Result{
			ID: id, Kind: outbox.KindTicket, Op: outbox.OpWrite, Outcome: outbox.Rejected}}
	}
	list := func(stderr io.Writer) *exec.Cmd {
		cmd := exec.Command(bin, "list")
		cmd.Dir = clone
		cmd.Env = append(os.Environ(), "JAIRA_NO_FETCH=1", "JAIRA_NO_SNAPSHOT=1", "JAIRA_NO_UPDATE_CHECK=1")
		cmd.Stderr = stderr
		return cmd
	}
	for _, breaks := range []bool{true, false} {
		// Each line is more than a pipe holds, so the command is still writing.
		long := strings.Repeat("x", 200_000)
		if err := keepLostRaces(s, []refsync.Report{conflict("01AAAAAAAAAAAAAAAAAAAAAAA1", long), conflict("01AAAAAAAAAAAAAAAAAAAAAAA2", long)}); err != nil {
			t.Fatal(err)
		}
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		cmd := list(w)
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

		want := []string{"AAAAA1", "AAAAA2"} // what the next command has to tell
		if breaks {
			r.Close()
			_ = cmd.Wait() // killed by the pipe, or not, depending on the system
		} else {
			if err := keepLostRaces(s, []refsync.Report{conflict("01AAAAAAAAAAAAAAAAAAAAAAA3", "")}); err != nil {
				t.Fatalf("a conflict met while the output stands still: %v", err)
			}
			if _, err := io.Copy(io.Discard, in); err != nil {
				t.Fatal(err)
			}
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
			r.Close()
			want = []string{"AAAAA3"}
		}
		if n := len(filed(t)); n != len(want) {
			t.Errorf("breaks=%v: %d on file, want %d", breaks, n, len(want))
		}
		var next strings.Builder
		if err := list(&next).Run(); err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(next.String(), "was not sent"); got != len(want) {
			t.Errorf("breaks=%v: the next command told %d, want %d", breaks, got, len(want))
		}
		for _, h := range want {
			if !strings.Contains(next.String(), h+" was not sent") {
				t.Errorf("breaks=%v: %s is not told", breaks, h)
			}
		}
		if n := len(filed(t)); n != 0 {
			t.Errorf("breaks=%v: %d told and still on file", breaks, n)
		}
	}
}
