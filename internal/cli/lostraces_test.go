package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// waitingConflict is a clone in which args ran without a network and theirs has
// happened on the remote since: the next send meets the conflict.
func waitingConflict(t *testing.T, args func(h string) []string, theirs func(bare, id string)) (clone, id string) {
	t.Helper()
	clone = cloneWithRemotes(t, "")
	h := ticketIn(t, clone, "shared")
	id = onlyRefID(t, clone)
	mustCLI(t, clone, "pull", h)
	bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	gitRun(t, clone, "remote", "set-url", "origin", "http://127.0.0.1:1/none")
	mustCLI(t, clone, args(h)...)
	gitRun(t, clone, "remote", "set-url", "origin", bare)
	theirs(bare, id)
	return clone, id
}

// filedConflict is waitingConflict after a detached fetch has met it.
func filedConflict(t *testing.T, args func(h string) []string, theirs func(bare, id string)) (clone, id string) {
	t.Helper()
	clone, id = waitingConflict(t, args, theirs)
	mustCLI(t, clone, "fetch", "--background")
	if n := len(filed(t)); n != 1 {
		t.Fatalf("%d conflicts on file, want 1", n)
	}
	return clone, id
}

// offChain takes a queued write off the local ref, as one queued by a jaira from
// before that ref existed: it is merged in the file and told, where one on the
// ref goes out merged without a word.
func offChain(t *testing.T, dir, id string) {
	t.Helper()
	gitRun(t, dir, "update-ref", "-d", gitref.LocalRoot+"tickets/"+id)
	// That jaira wrote the file as well.
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	e, ok := outbox.At(s).Pending(id)
	f, err := s.LoadFile(id)
	if !ok || e.Op != outbox.OpWrite || err != nil {
		return
	}
	if err := os.WriteFile(f.Path, []byte(e.Content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// refusedBefore is what jaira 0.6.16 left where a background send met a
// conflict: the note kept in a file, the ticket marked, the refusal on file and
// nothing queued. This build merges the note instead.
func refusedBefore(t *testing.T) (clone, id string) {
	t.Helper()
	clone, id = waitingConflict(t, note, graceWrites(t))
	offChain(t, clone, id)
	e, ok := refs.Pending(id)
	if !ok {
		t.Fatal("nothing queued")
	}
	kept, err := refs.Box.Refuse(id, []byte(e.Content))
	if err != nil {
		t.Fatal(err)
	}
	if err := refs.Box.Settle(e); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(refsync.Report{Kept: kept, Root: clone,
		Result: outbox.Result{ID: id, Kind: outbox.KindTicket, Op: outbox.OpWrite, Outcome: outbox.Rejected}})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(refs.RepoState(), "lost-races")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "1.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	mustCLI(t, clone, "fetch", "--background")
	return clone, id
}

// mergedLine starts what is told about a note merged into somebody else's write.
func mergedLine(id string) string {
	return ticket.Handle(id) + ": someone else wrote it first; your change was merged into theirs"
}

func mustCLI(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := runCLI(t, dir, args...); err != nil {
		t.Fatalf("jaira %v: %v\n%s", args, err, out)
	}
}

// graceWrites puts another version of the ticket on its ref.
func graceWrites(t *testing.T) func(bare, id string) {
	return func(bare, id string) {
		t.Helper()
		f := remoteTicketFile(t, bare, id)
		secondWriter(t, bare, t.TempDir(), id, strings.Replace(f, "title: shared", "title: shared by grace", 1))
	}
}

// graceWritesLater is graceWrites with a stamp newer than any here.
func graceWritesLater(t *testing.T, bare, id string) {
	t.Helper()
	f := remoteTicketFile(t, bare, id)
	stamp := regexp.MustCompile(`(?m)^updated-at:.*$`)
	if !stamp.MatchString(f) {
		t.Fatalf("no stamp in %s", f)
	}
	secondWriter(t, bare, t.TempDir(), id, stamp.ReplaceAllString(f, "updated-at: 2099-01-01T00:00:00Z"))
}

func deleteIt(h string) []string { return []string{"delete", h, "--force"} }

func filed(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(refs.RepoState(), "lost-races", "*.json"))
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
		tellLostRaces(false)
	})
}

// A refused delete marks no file, and nobody has seen it: it has to be told.
func TestARefusedDeleteMetInTheBackgroundIsTold(t *testing.T) {
	clone, id := filedConflict(t, deleteIt, graceWrites(t))
	h := ticket.Handle(id)
	got := nextCommand(t, clone)
	for _, want := range []string{h + " was not sent: ", "'jaira show " + h + "'", "'jaira delete " + h + "'"} {
		if !strings.Contains(got, want) {
			t.Errorf("the refused delete is told without %q: %q", want, got)
		}
	}
	if strings.Contains(got, "jaira fetch") {
		t.Errorf("a fetch does not help here: %q", got)
	}
	if got := nextCommand(t, clone); strings.Contains(got, "was not sent") {
		t.Errorf("told twice: %q", got)
	}
	// The advice is true.
	mustCLI(t, clone, "show", h)
	mustCLI(t, clone, deleteIt(h)...)
}

// The board shows a teammate's version over an old file, so that is what a delete
// is for: after a fetch brought it, and after a refused write.
func TestADeleteOnAnOldFileTakesTheTicketTheBoardShows(t *testing.T) {
	for name, prepare := range map[string]func(t *testing.T) (clone, id string){
		"after a fetch": func(t *testing.T) (string, string) {
			clone := cloneWithRemotes(t, "")
			h := ticketIn(t, clone, "shared")
			id := onlyRefID(t, clone)
			mustCLI(t, clone, "pull", h)
			bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
			graceWritesLater(t, bare, id)
			mustCLI(t, clone, "fetch")
			return clone, id
		},
		"after a refused note": func(t *testing.T) (string, string) {
			return refusedBefore(t)
		},
	} {
		t.Run(name, func(t *testing.T) {
			clone, id := prepare(t)
			h := ticket.Handle(id)
			mustCLI(t, clone, deleteIt(h)...)
			flushRefs()
			if out := gitOut(t, clone, "ls-remote", "origin", gitref.RefName(id)); strings.Contains(out, id) {
				t.Errorf("the ticket is still on the remote: %q", out)
			}
			if _, err := runCLI(t, clone, "show", h); !errors.Is(err, ticket.ErrNotFound) {
				t.Errorf("the ticket is still on the board: %v", err)
			}
		})
	}
}

// A fetch or a pull tells the refusals on file before it takes the other version
// in, for a program too: told after that, their advice would have the note
// written a second time. It removes what it told and nothing else: a conflict of
// the same ticket that is filed while it runs is for the next command.
func TestAFetchOrPullTellsFirstAndRemovesOnlyWhatItTold(t *testing.T) {
	for _, cmd := range []string{"fetch", "pull"} {
		t.Run(cmd, func(t *testing.T) {
			clone, id := refusedBefore(t)
			first := filed(t)[0]
			b, err := os.ReadFile(first)
			if err != nil {
				t.Fatal(err)
			}
			// The next conflict comes up while the command talks to the remote
			// and has told the first: this runs in place of git-upload-pack.
			next := filepath.Join(t.TempDir(), "next")
			if err := os.WriteFile(next, b, 0o644); err != nil {
				t.Fatal(err)
			}
			script := filepath.Join(t.TempDir(), "upload-pack")
			dst := filepath.Join(filepath.Dir(first), "09999999999999999999-1-000001.json")
			sh := "#!/bin/sh\n[ -e '" + filepath.ToSlash(first) + "' ] || [ ! -e '" + filepath.ToSlash(next) + "' ] || mv '" +
				filepath.ToSlash(next) + "' '" + filepath.ToSlash(dst) + "'\nexec git-upload-pack \"$@\"\n"
			if err := os.WriteFile(script, []byte(sh), 0o755); err != nil {
				t.Fatal(err)
			}
			gitRun(t, clone, "config", "remote.origin.uploadpack", "'"+filepath.ToSlash(script)+"'")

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
			if !json.Valid([]byte(out)) {
				t.Errorf("stdout is not JSON alone: %q", out)
			}
			if !strings.Contains(errOut, `"outcome":"rejected"`) {
				t.Errorf("%s does not tell the refusal: %q", cmd, errOut)
			}
			if !strings.Contains(out+errOut, `"kept"`) {
				t.Errorf("%s does not say where the refused version is kept:\n%s%s", cmd, out, errOut)
			}
			if left := filed(t); len(left) != 1 || left[0] != dst {
				t.Fatalf("on file: %q, want the one filed meanwhile", left)
			}
			if got := nextCommand(t, clone); strings.Count(got, "was not sent") != 1 {
				t.Errorf("the one filed meanwhile is not told once: %q", got)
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

// A send meets whatever is queued, not only what its command wrote: 'create' and
// 'note' look at their own ticket alone, and the other one's conflict still
// has to reach a person.
func TestAConflictMetByAnotherTicketsCommandIsTold(t *testing.T) {
	for _, cmd := range []string{"create", "note"} {
		t.Run(cmd, func(t *testing.T) {
			var other string
			clone, id := waitingConflict(t, note, graceWrites(t))
			offChain(t, clone, id)
			args := []string{"create", "Other", "--goal", "g", "--context", "c", "--dod", "d"}
			if cmd == "note" {
				bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
				gitRun(t, clone, "remote", "set-url", "origin", "http://127.0.0.1:1/none")
				mustCLI(t, clone, args...) // no network: it stays a file, and note is what sends it
				gitRun(t, clone, "remote", "set-url", "origin", bare)
				refs, err := (&gitref.Repo{Dir: clone}).States() // unsent ones too
				if err != nil {
					t.Fatal(err)
				}
				for x := range refs {
					if x != id {
						other = x
					}
				}
				args = []string{"note", other, "on its own ticket alone"}
			}
			got := stderrOf(t, func() {
				mustCLI(t, clone, args...)
				afterCommand()
			})
			if !strings.Contains(got, mergedLine(id)) {
				t.Errorf("%s met the conflict and nobody was told: %q", cmd, got)
			}
			if n := len(filed(t)); n != 0 {
				t.Errorf("%d told and still on file", n)
			}
		})
	}
}

// The page shows a refused write with its next step, for as long as it is on
// file, and takes nothing off: a page nobody looks at has told nobody.
func TestTheWebPageShowsARefusedWrite(t *testing.T) {
	clone, id := refusedBefore(t)
	g.dir = clone
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	src, err := newWebSource(s.Root)
	if err != nil {
		t.Fatal(err)
	}
	h := (&web.Server{Source: src, Push: src.push, Refused: func() []string { return webRefused(src.y, src.s) }}).Handler()
	if w := webDo(t, h, "POST", "/api/epics", `{"name":"later"}`); w.Code != 200 || strings.Contains(w.Body.String(), "push_error") {
		t.Fatalf("create an epic: %d %s", w.Code, w.Body)
	}
	for range 2 {
		var st web.Sync
		webGet(t, h, "/api/sync", &st)
		if len(st.Refused) != 1 || !strings.Contains(st.Refused[0], ticket.Handle(id)+" was not sent: ") || !strings.Contains(st.Refused[0], "run 'jaira fetch'") {
			t.Fatalf("the page is told %q", st.Refused)
		}
	}
	mustCLI(t, clone, "fetch")
	var st web.Sync
	webGet(t, h, "/api/sync", &st)
	if len(st.Refused) != 0 {
		t.Errorf("a fetch dealt with it and the page still shows %q", st.Refused)
	}
}

// binCmd is a command of the real binary that starts nothing detached. PWD is
// what a shell sets: without it the binary sees dir with its symlinks resolved
// (/var on macOS), and that spelling of the path has an outbox of its own.
func binCmd(bin, dir string, stderr io.Writer, args ...string) *exec.Cmd {
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PWD="+dir, "JAIRA_NO_FETCH=1", "JAIRA_NO_SNAPSHOT=1", "JAIRA_NO_UPDATE_CHECK=1")
	cmd.Stderr = stderr
	return cmd
}

// The command that meets the conflict itself loses its output: the refusal is on
// file before it is printed, and the next command tells it.
func TestAConflictMetInTheForegroundSurvivesAClosedOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	bin := buildJaira(t, t.TempDir())
	for name, tc := range map[string]struct {
		args func(h string) []string
		told func(id string) string
	}{
		"note":   {note, mergedLine},
		"delete": {deleteIt, func(id string) string { return ticket.Handle(id) + " was not sent: " }},
	} {
		t.Run(name, func(t *testing.T) {
			// The write waits, and a second command's send meets the conflict.
			clone, id := waitingConflict(t, tc.args, graceWrites(t))
			offChain(t, clone, id)
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			r.Close()
			_ = binCmd(bin, clone, w, "fetch").Run() // killed by the pipe, or not
			w.Close()
			var next strings.Builder
			if err := binCmd(bin, clone, &next, "list").Run(); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(next.String(), tc.told(id)) {
				t.Errorf("the next command does not tell it: %q", next.String())
			}
		})
	}
	t.Run("the writing command", func(t *testing.T) {
		clone, id := waitingConflict(t, func(h string) []string { return []string{"set", h, "title=mine"} }, graceWrites(t))
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		r.Close()
		_ = binCmd(bin, clone, w, "set", ticket.Handle(id), "title=mine again").Run()
		w.Close()
		var next strings.Builder
		if err := binCmd(bin, clone, &next, "list").Run(); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(next.String(), ticket.Handle(id)+" is held, not sent: title changed on both sides") {
			t.Errorf("the next command does not tell it: %q", next.String())
		}
	})
}

// The output of a command is not the command's: its reader goes away in the
// middle of the filed lines ('jaira list 2>&1 | head -n 1'), or stands still
// while a background send meets the next conflict. Neither loses one.
func TestNoFiledConflictIsLostToAnOutputThatBreaksOffOrStandsStill(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	bin := buildJaira(t, t.TempDir())
	for _, breaks := range []bool{true, false} {
		clone, id := waitingConflict(t, deleteIt, graceWrites(t))
		dir := filepath.Join(refs.RepoState(), "lost-races")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"1", "2"} {
			b, err := json.Marshal(refsync.Report{
				// More than a pipe holds, so the command is still writing.
				Kept:   strings.Repeat("x", 200_000),
				Result: outbox.Result{ID: "01AAAAAAAAAAAAAAAAAAAAAAA" + n, Kind: outbox.KindTicket, Op: outbox.OpWrite, Outcome: outbox.Rejected}})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, n+".json"), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		cmd := binCmd(bin, clone, w, "list")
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
			mustCLI(t, clone, "fetch", "--background") // meets the next one meanwhile
			if _, err := io.Copy(io.Discard, in); err != nil {
				t.Fatal(err)
			}
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
			r.Close()
			want = []string{ticket.Handle(id)}
		}
		if n := len(filed(t)); n != len(want) {
			t.Errorf("breaks=%v: %d on file, want %d", breaks, n, len(want))
		}
		var next strings.Builder
		if err := binCmd(bin, clone, &next, "list").Run(); err != nil {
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

// A worktree whose queue cannot be read fails its own fetch and no other one's.
func TestAFetchSurvivesAnotherWorktreeThatCannotSend(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("file modes do not keep this user out")
	}
	main := cloneWithRemotes(t, "")
	h := ticketIn(t, main, "shared")
	gitRun(t, main, "commit", "--quiet", "--allow-empty", "-m", "start")
	wt := filepath.Join(filepath.Dir(main), "wt")
	gitRun(t, main, "worktree", "add", "--quiet", "-b", "feat/x", wt)
	mustCLI(t, wt, "init")
	mustCLI(t, wt, "pull", h)
	bare := strings.TrimSpace(gitOut(t, main, "remote", "get-url", "origin"))
	gitRun(t, main, "remote", "set-url", "origin", "http://127.0.0.1:1/none")
	mustCLI(t, wt, "note", h, "written offline")
	mustCLI(t, wt, "fetch") // marks the tree as one with a write waiting
	gitRun(t, main, "remote", "set-url", "origin", bare)

	s, err := ticket.At(wt)
	if err != nil {
		t.Fatal(err)
	}
	box := filepath.Join(s.StateDir(), "outbox")
	if err := os.Chmod(box, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(box, 0o755) })

	stderr := stderrOf(t, func() { mustCLI(t, main, "fetch") })
	if strings.Count(stderr, "another worktree could not be sent: "+s.RealRoot()) != 1 {
		t.Errorf("the tree that could not send is not named once:\n%s", stderr)
	}
	if out, err := runCLI(t, wt, "fetch"); err == nil {
		t.Errorf("the broken tree's own fetch says nothing:\n%s", out)
	}
}

// A filed ticket the remote took is told in words of its own: nothing was refused
// and nothing is to be repeated.
func TestAFiledTicketThatWasSentIsToldAsSent(t *testing.T) {
	id := "01MASY05X6P152ZGE0N8MHERA9"
	payload, text := lostLine(refsync.Report{Taken: true, Kept: "kept.md", Winner: &refsync.Winner{UpdatedBy: "ada"},
		Result: outbox.Result{ID: id, Kind: outbox.KindTicket, Op: outbox.OpWrite}}, nil)
	if payload["outcome"] != "filed" {
		t.Errorf("payload: %v", payload)
	}
	for _, want := range []string{"MHERA9 was sent", "ada wrote it as well", "git show refs/jaira/tickets/" + id + ":" + id + ".md", "kept.md"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in %q", want, text)
		}
	}
	for _, not := range []string{"not sent", "repeat", "first"} {
		if strings.Contains(text, not) {
			t.Errorf("%q in %q", not, text)
		}
	}
}
