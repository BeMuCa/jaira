package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

// hookBin is the real program: the hooks start one, and a test binary is none.
func hookBin(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ja'ira bin", "jaira")
	if filepath.Separator == '\\' {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, "github.com/BeMuCa/jaira/cmd/jaira").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	old := hookExe
	hookExe = func() string { return bin }
	t.Cleanup(func() { hookExe = old })
	return bin
}

// exportBoard is a shared board with one ticket on its ref and no file, on the
// branch named after the ticket. claim installs the hooks.
func exportBoard(t *testing.T) (clone, h, id string) {
	t.Helper()
	t.Setenv("JAIRA_USER", "ada")
	t.Setenv("JAIRA_NO_FETCH", "1")
	t.Setenv("JAIRA_NO_SNAPSHOT", "1")
	clone = cloneWithRemotes(t, "origin")
	h = ticketIn(t, clone, "a change")
	id = onlyRefID(t, clone)
	mustCLI(t, clone, "share")
	gitRun(t, clone, "add", "-A")
	gitRun(t, clone, "commit", "--quiet", "-m", "board")
	gitRun(t, clone, "checkout", "--quiet", "-b", "feat/"+strings.ToLower(h))
	return clone, h, id
}

func code(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// carriesTheRef fails unless HEAD holds the ticket as its ref has it and git has
// nothing left to report.
func carriesTheRef(t *testing.T, clone, id string) {
	t.Helper()
	want, _, err := (&gitref.Repo{Dir: clone}).ReadNewest(id)
	if err != nil {
		t.Fatal(err)
	}
	file := strings.TrimSpace(gitOut(t, clone, "ls-tree", "--name-only", "HEAD", ".jaira/tickets/"))
	if file == "" || strings.Contains(file, "\n") {
		t.Fatalf("ticket files in the commit: %q", file)
	}
	if got := gitOut(t, clone, "show", "HEAD:"+file); got != string(want) {
		t.Errorf("the commit holds another state than the ref:\n%s\nwant:\n%s", got, want)
	}
	if st := gitOut(t, clone, "status", "--porcelain"); st != "" {
		t.Errorf("git status after the commit:\n%s", st)
	}
}

func TestACommitWithCodeCarriesTheTicketFile(t *testing.T) {
	hookBin(t)
	for name, commit := range map[string]func(t *testing.T, dir string){
		"git add": func(t *testing.T, dir string) {
			gitRun(t, dir, "add", "a.go")
			gitRun(t, dir, "commit", "--quiet", "-m", "x")
		},
		"commit -a": func(t *testing.T, dir string) {
			gitRun(t, dir, "commit", "--quiet", "-a", "-m", "x")
		},
		"commit <path>": func(t *testing.T, dir string) {
			gitRun(t, dir, "commit", "--quiet", "-m", "x", "--", "a.go")
		},
		"from a subdirectory": func(t *testing.T, dir string) {
			sub := filepath.Join(dir, "sub")
			if err := os.MkdirAll(sub, 0o755); err != nil {
				t.Fatal(err)
			}
			gitRun(t, sub, "add", "../a.go")
			gitRun(t, sub, "commit", "--quiet", "-m", "x")
		},
	} {
		t.Run(name, func(t *testing.T) {
			clone, h, id := exportBoard(t)
			mustCLI(t, clone, "claim", h)
			code(t, clone, "a.go", "one")
			gitRun(t, clone, "add", "-N", "a.go")
			commit(t, clone)
			carriesTheRef(t, clone, id)

			// The ref goes on, the file does not; the next commit brings it up.
			mustCLI(t, clone, "note", h, "found it")
			if st := gitOut(t, clone, "status", "--porcelain"); st != "" {
				t.Errorf("a note left something for git to report:\n%s", st)
			}
			code(t, clone, "a.go", "two")
			commit(t, clone)
			carriesTheRef(t, clone, id)
			if !strings.Contains(gitOut(t, clone, "show", "HEAD"), "found it") {
				t.Error("the note is not in the second commit")
			}
		})
	}
}

func TestTheHookWorksInALinkedWorktreeWithASpaceInItsPath(t *testing.T) {
	hookBin(t)
	clone, h, id := exportBoard(t)
	gitRun(t, clone, "checkout", "--quiet", "-")
	wt := filepath.Join(filepath.Dir(clone), "work tree")
	gitRun(t, clone, "worktree", "add", "--quiet", wt, "feat/"+strings.ToLower(h))
	mustCLI(t, wt, "claim", h)
	code(t, wt, "a.go", "one")
	gitRun(t, wt, "add", "a.go")
	gitRun(t, wt, "commit", "--quiet", "-m", "x")
	carriesTheRef(t, wt, id)
	if st := gitOut(t, clone, "status", "--porcelain"); st != "" {
		t.Errorf("the main checkout: %s", st)
	}
}

// A shared board without any ticket file is checked out without the folder, and
// the main checkout's is used there. The file belongs into this one all the same.
func TestPullWritesTheFileIntoTheWorktreeItRunsIn(t *testing.T) {
	clone, h, _ := exportBoard(t)
	flushRefs()
	gitRun(t, clone, "checkout", "--quiet", "-")
	wt := filepath.Join(filepath.Dir(clone), "wt")
	gitRun(t, clone, "worktree", "add", "--quiet", wt, "feat/"+strings.ToLower(h))
	mustCLI(t, wt, "pull", h)
	if len(ticketFiles(t, clone)) != 0 || len(ticketFiles(t, wt)) != 1 {
		t.Errorf("main checkout: %v, worktree: %v", ticketFiles(t, clone), ticketFiles(t, wt))
	}
}

func TestTheHookLeavesACommitWithoutCodeAlone(t *testing.T) {
	hookBin(t)
	clone, h, _ := exportBoard(t)
	mustCLI(t, clone, "claim", h)
	code(t, clone, ".jaira/tags", "x: red\n")
	gitRun(t, clone, "add", ".jaira/tags")
	gitRun(t, clone, "commit", "--quiet", "-m", "tags")
	if f := gitOut(t, clone, "ls-tree", "--name-only", "HEAD", ".jaira/tickets/"); f != "" {
		t.Errorf("a commit without code carries %s", f)
	}
}

// A second ticket on the branch is taken as soon as its file is staged, and one
// filed away does not come back.
func TestTheHookTakesAStagedTicketAndLeavesAFiledOne(t *testing.T) {
	hookBin(t)
	clone, h, id := exportBoard(t)
	mustCLI(t, clone, "claim", h)
	mustCLI(t, clone, "create", "the second")
	ids, err := (&gitref.Repo{Dir: clone}).List()
	if err != nil || len(ids) != 2 {
		t.Fatalf("%v %v", ids, err)
	}
	second := ids[0]
	if second == id {
		second = ids[1]
	}
	mustCLI(t, clone, "export", ticket.Handle(second))
	mustCLI(t, clone, "note", ticket.Handle(second), "written after the export")
	mustCLI(t, clone, "archive", h)
	code(t, clone, "a.go", "one")
	gitRun(t, clone, "add", "-A")
	gitRun(t, clone, "commit", "--quiet", "-m", "x")
	files := gitOut(t, clone, "ls-tree", "--name-only", "HEAD", ".jaira/tickets/")
	if strings.Contains(files, id) || !strings.Contains(files, second) {
		t.Errorf("ticket files in the commit:\n%s", files)
	}
	if !strings.Contains(gitOut(t, clone, "show", "HEAD"), "written after the export") {
		t.Error("the staged ticket was not brought up to its ref")
	}
}

// Committing a merge by hand stages the files the other side brings. Those tickets
// are not this branch's.
func TestAMergeLeavesTheTicketsItBringsAlone(t *testing.T) {
	hookBin(t)
	clone, h, id := exportBoard(t)
	mustCLI(t, clone, "claim", h)
	code(t, clone, "a.go", "ours")
	gitRun(t, clone, "add", "a.go")
	gitRun(t, clone, "commit", "--quiet", "-m", "ours")
	gitRun(t, clone, "checkout", "--quiet", "-b", "theirs", "HEAD~1")
	mustCLI(t, clone, "create", "their ticket")
	ids, err := (&gitref.Repo{Dir: clone}).List()
	if err != nil || len(ids) != 2 {
		t.Fatalf("%v %v", ids, err)
	}
	other := ids[0]
	if other == id {
		other = ids[1]
	}
	mustCLI(t, clone, "export", ticket.Handle(other))
	code(t, clone, "a.go", "theirs")
	gitRun(t, clone, "add", "a.go")
	gitRun(t, clone, "commit", "--quiet", "-m", "theirs")
	mustCLI(t, clone, "note", ticket.Handle(other), "written after their commit")

	gitRun(t, clone, "checkout", "--quiet", "feat/"+strings.ToLower(h))
	merge := exec.Command("git", "-C", clone, "merge", "theirs")
	if out, err := merge.CombinedOutput(); err == nil {
		t.Fatalf("no conflict:\n%s", out)
	}
	code(t, clone, "a.go", "both")
	gitRun(t, clone, "add", "a.go")
	gitRun(t, clone, "commit", "--quiet", "-m", "merge")
	if d := gitOut(t, clone, "diff", "theirs", "HEAD", "--", ".jaira/tickets/*"+other+"*"); d != "" {
		t.Errorf("the merge changed a ticket that is not the branch's:\n%s", d)
	}
	if st := gitOut(t, clone, "status", "--porcelain"); st != "" {
		t.Errorf("git status after the merge:\n%s", st)
	}
}

func TestTheHookNeverStopsACommit(t *testing.T) {
	bin := hookBin(t)
	for name, spoil := range map[string]func(t *testing.T, clone, id string){
		"no jaira": func(t *testing.T, clone, _ string) {
			hook := filepath.Join(clone, ".git", "hooks", "pre-commit")
			b, _ := os.ReadFile(hook)
			code(t, filepath.Dir(hook), "pre-commit", strings.NewReplacer("bin/jaira", "bin/gone", "|| j=jaira", "|| j=no-such-jaira").Replace(string(b)))
		},
		"no ref": func(t *testing.T, clone, id string) {
			gitRun(t, clone, "update-ref", "-d", "refs/jaira/tickets/"+id)
			gitRun(t, clone, "update-ref", "-d", "refs/jaira-local/tickets/"+id)
		},
		"a private board": func(t *testing.T, clone, _ string) { mustCLI(t, clone, "share", "--undo") },
		"no remote":       func(t *testing.T, clone, _ string) { gitRun(t, clone, "remote", "remove", "origin") },
		"no board": func(t *testing.T, clone, _ string) {
			gitRun(t, clone, "rm", "-rq", ".jaira")
			os.RemoveAll(filepath.Join(clone, ".jaira"))
		},
		"a tickets folder that cannot be written": func(t *testing.T, clone, _ string) {
			os.RemoveAll(filepath.Join(clone, ".jaira", "tickets"))
			code(t, clone, ".jaira/tickets", "a file")
		},
	} {
		t.Run(name, func(t *testing.T) {
			clone, h, id := exportBoard(t)
			mustCLI(t, clone, "claim", h)
			flushRefs()
			spoil(t, clone, id)
			code(t, clone, "a.go", "one")
			gitRun(t, clone, "add", "a.go")
			gitRun(t, clone, "commit", "--quiet", "-m", "x")
			if !strings.Contains(gitOut(t, clone, "show", "--name-only", "HEAD"), "a.go") {
				t.Error("nothing was committed")
			}
		})
	}
	_ = bin
}

func TestAForeignHookIsLeftAlone(t *testing.T) {
	hookBin(t)
	const theirs = "#!/bin/sh\necho theirs\n"
	for name, place := range map[string]func(t *testing.T, clone string) string{
		"in .git/hooks": func(t *testing.T, clone string) string { return filepath.Join(clone, ".git", "hooks", "pre-commit") },
		"core.hooksPath": func(t *testing.T, clone string) string {
			gitRun(t, clone, "config", "core.hooksPath", ".githooks")
			return filepath.Join(clone, ".githooks", "pre-commit")
		},
	} {
		t.Run(name, func(t *testing.T) {
			clone, h, _ := exportBoard(t)
			hook := place(t, clone)
			for _, k := range []string{hookPreCommit, hookPostCommit} {
				_ = os.Remove(filepath.Join(clone, ".git", "hooks", k)) // share has installed them
			}
			if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
				t.Fatal(err)
			}
			code(t, filepath.Dir(hook), "pre-commit", theirs)
			out, err := runCLI(t, clone, "claim", h)
			if err != nil || !strings.Contains(out, "jaira export --hook pre-commit || true") {
				t.Errorf("claim does not name the line to add (%v):\n%s", err, out)
			}
			if b, _ := os.ReadFile(hook); string(b) != theirs {
				t.Errorf("the hook was changed:\n%s", b)
			}
			code(t, filepath.Dir(hook), "pre-commit", theirs+"jaira export --hook pre-commit\n")
			if out, _ = runCLI(t, clone, "claim", h); strings.Contains(out, "is not jaira's, so") && strings.Contains(out, "pre-commit hook") {
				t.Errorf("claim still asks for the line:\n%s", out)
			}
		})
	}
}

// A line a person put into jaira's own hook makes the hook theirs. An untouched one
// follows the program and gains the lines of other boards.
func TestAChangedHookOfJairasIsLeftAlone(t *testing.T) {
	bin := hookBin(t)
	clone, h, id := exportBoard(t)
	mustCLI(t, clone, "claim", h)
	flushRefs()
	for _, k := range []string{hookPreCommit, hookPostCommit} {
		path := filepath.Join(clone, ".git", "hooks", k)
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		ours := string(b)
		last := ours[strings.Index(ours, hookCall):]
		for name, changed := range map[string]string{
			"before the first line": "echo lint\n" + ours,
			"in the middle":         strings.Replace(ours, hookCall, "echo lint\n"+hookCall, 1),
			"before the exit":       strings.Replace(ours, "\nexit 0\n", "\necho lint\nexit 0\n", 1),
			"at the end":            ours + "echo lint\n",
			"on the program's line": strings.Replace(ours, "\nj='", "\necho lint; j='", 1),
			"after the program":     strings.Replace(ours, "\n[ -x", "; echo lint\n[ -x", 1),
			"behind the call":       strings.Replace(ours, last, strings.Replace(last, "\n", "; echo lint\n", 1), 1),
			"for another board":     "echo lint\n" + hookScript(k, bin, "two/", ""),
			"without the call":      strings.Replace(ours, last, "echo lint\n", 1),
		} {
			code(t, filepath.Dir(path), k, changed)
			out, err := runCLI(t, clone, "claim", h)
			if err != nil {
				t.Fatalf("claim: %v\n%s", err, out)
			}
			if got, _ := os.ReadFile(path); string(got) != changed {
				t.Errorf("%s, a line %s: the hook was changed:\n%s", k, name, got)
			}
			if asks := strings.Contains(out, "export --hook "+k+" || true"); asks != (name == "without the call" || name == "for another board") {
				t.Errorf("%s, a line %s: claim asks for the call: %v\n%s", k, name, asks, out)
			}
		}
		code(t, filepath.Dir(path), k, hookScript(k, "/gone/ja'ira", "two/", ""))
		mustCLI(t, clone, "claim", h)
		if got, _ := os.ReadFile(path); string(got) != hookScript(k, bin, "", hookScript(k, bin, "two/", "")) {
			t.Errorf("%s: jaira's own hook did not follow:\n%s", k, got)
		}
	}
	// A hook with a line of theirs still does jaira's part.
	path := filepath.Join(clone, ".git", "hooks", hookPreCommit)
	b, _ := os.ReadFile(path)
	code(t, filepath.Dir(path), hookPreCommit, strings.Replace(string(b), hookCall, "echo lint\n"+hookCall, 1))
	mustCLI(t, clone, "claim", h)
	code(t, clone, "a.go", "one")
	gitRun(t, clone, "add", "a.go")
	gitRun(t, clone, "commit", "--quiet", "-m", "x")
	if got := gitOut(t, clone, "show", "--name-only", "HEAD"); !strings.Contains(got, id) {
		t.Errorf("the commit lacks the ticket file:\n%s", got)
	}
}

// What only the file holds is not lost: a write takes a newer one onto the ref,
// and the export keeps an older one first.
func TestWhatOnlyTheFileHoldsIsNotLost(t *testing.T) {
	clone, h, id := exportBoard(t)
	mustCLI(t, clone, "export", h)
	file := ticketFiles(t, clone)[0]
	edit := func(line string) {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, append(b, line+"\n"...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	edit("typed by hand")
	mustCLI(t, clone, "note", h, "a note")
	b, _, err := (&gitref.Repo{Dir: clone}).ReadNewest(id)
	if err != nil || !strings.Contains(string(b), "typed by hand") || !strings.Contains(string(b), "a note") {
		t.Errorf("the ref lacks the edit or the note (%v):\n%s", err, b)
	}

	time.Sleep(1100 * time.Millisecond) // the stamp has seconds
	mustCLI(t, clone, "note", h, "the file is old now")
	edit("typed into the old file")
	mustCLI(t, clone, "export", h)
	now, _ := os.ReadFile(file)
	if strings.Contains(string(now), "typed into the old file") {
		t.Error("the export left the file as it was")
	}
	kept, _ := filepath.Glob(filepath.Join(refs.Box.Dir, "refused", id+"-*.md"))
	if len(kept) != 1 {
		t.Fatalf("kept files: %v", kept)
	}
	if k, _ := os.ReadFile(kept[0]); !strings.Contains(string(k), "typed into the old file") {
		t.Errorf("the kept file lacks the edit:\n%s", k)
	}
}

// A checkout that has the ticket in its history without working it: no command
// gives git anything to report.
func TestNoCommandTouchesTheTicketFileOfAnotherCheckout(t *testing.T) {
	hookBin(t)
	clone, h, id := exportBoard(t)
	mustCLI(t, clone, "export", h)
	gitRun(t, clone, "commit", "--quiet", "-m", "the ticket")
	gitRun(t, clone, "checkout", "--quiet", "-b", "something-else")
	for _, args := range [][]string{
		{"claim", h}, {"note", h, "n"}, {"set", h, "goal=g", "context=c", "assignee=ada"}, {"dod", h, "--add", "d"},
		{"dod", h, "1", "--done", "--proof", "p"}, {"tag", h, "x"}, {"move", h, "--to", "todo", "--force"},
		{"show", h}, {"list"}, {"next"}, {"resume"}, {"create", "another"}, {"claim", h, "--release"}, {"fetch"},
	} {
		mustCLI(t, clone, args...)
		flushRefs()
		if st := gitOut(t, clone, "status", "--porcelain", "--", ".jaira/tickets"); st != "" {
			t.Errorf("after jaira %v:\n%s", args, st)
		}
	}
	if r := remoteTicket(t, clone, id); r.Status != "todo" || r.Goal != "g" {
		t.Errorf("the ref: %+v", r)
	}
}

func TestLogbookAndArchiveWriteTheRefsState(t *testing.T) {
	for _, cmd := range []string{"archive", "logbook"} {
		for _, withFile := range []bool{true, false} {
			t.Run(cmd, func(t *testing.T) {
				clone, h, id := exportBoard(t)
				if withFile {
					mustCLI(t, clone, "export", h)
				}
				mustCLI(t, clone, "note", h, "only on the ref")
				if cmd == "logbook" {
					mustCLI(t, clone, "move", h, "--to", "done", "--force")
				}
				mustCLI(t, clone, cmd, h)
				files, _ := filepath.Glob(filepath.Join(clone, ".jaira", cmd, "*.md"))
				more, _ := filepath.Glob(filepath.Join(clone, ".jaira", cmd, "*", "*.md"))
				files = append(files, more...)
				if len(files) != 1 || len(ticketFiles(t, clone)) != 0 {
					t.Fatalf("filed: %v, on the board: %v", files, ticketFiles(t, clone))
				}
				got, _ := os.ReadFile(files[0])
				want, _, err := (&gitref.Repo{Dir: clone}).ReadNewest(id)
				if err != nil || string(got) != string(want) || !strings.Contains(string(got), "only on the ref") {
					t.Errorf("filed (%v):\n%s\non the ref:\n%s", err, got, want)
				}
			})
		}
	}
}

// Created without a network the ticket is on its ref in this clone, and goes out
// once the remote answers. No file is left for git to report.
func TestCreateWithoutANetworkLeavesNoFile(t *testing.T) {
	clone, _, _ := exportBoard(t)
	flushRefs()
	url := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	gitRun(t, clone, "remote", "set-url", "origin", "http://127.0.0.1:1/board.git")
	out, err := runCLI(t, clone, "create", "offline")
	if err != nil || !strings.Contains(out, "Nobody else sees it yet") {
		t.Errorf("create does not say that it waits (%v):\n%s", err, out)
	}
	if fs := ticketFiles(t, clone); len(fs) != 0 {
		t.Errorf("files: %v", fs)
	}
	if out, err := runCLI(t, clone, "list"); err != nil || !strings.Contains(out, "offline") {
		t.Errorf("not on the board (%v):\n%s", err, out)
	}
	gitRun(t, clone, "remote", "set-url", "origin", url)
	mustCLI(t, clone, "create", "online")
	flushRefs()
	ids, err := (&gitref.Repo{Dir: clone}).List()
	if err != nil || len(ids) != 3 {
		t.Fatalf("%v %v", ids, err)
	}
	for _, id := range ids {
		remoteTicket(t, clone, id)
	}
}

// The clock of whoever wrote the file ran ahead: it is a copy all the same, and
// no write is made on it.
func TestACopyStampedAheadIsNoBase(t *testing.T) {
	clone, h, id := exportBoard(t)
	repo := &gitref.Repo{Dir: clone}
	b, sha, err := repo.ReadNewest(id)
	if err != nil {
		t.Fatal(err)
	}
	d, err := ticket.ParseDoc(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := ticket.Touch(d, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Write(id, d.Bytes(), sha); err != nil {
		t.Fatal(err)
	}
	mustCLI(t, clone, "export", h)
	for _, n := range []string{"ALPHA", "BETA", "GAMMA"} {
		mustCLI(t, clone, "note", h, n)
	}
	b, _, err = repo.ReadNewest(id)
	if err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, clone, "show", h)
	for _, n := range []string{"ALPHA", "BETA", "GAMMA"} {
		if !strings.Contains(string(b), n) || !strings.Contains(out, n) {
			t.Errorf("%s is gone (%v); the ref:\n%s\nshown:\n%s", n, err, b, out)
		}
	}
}

func TestARestoredRejectionIsOffTheRef(t *testing.T) {
	clone, h, id := exportBoard(t)
	mustCLI(t, clone, "export", h)
	mustCLI(t, clone, "reject", h, "--why", "no", "--force")
	files, _ := filepath.Glob(filepath.Join(clone, ".jaira", "archive", "*.md"))
	if len(files) != 1 {
		t.Fatalf("archived: %v", files)
	}
	mustCLI(t, clone, "restore", filepath.Base(files[0]))
	b, _, err := (&gitref.Repo{Dir: clone}).ReadNewest(id)
	if err != nil || strings.Contains(string(b), "rejected-kind") {
		t.Errorf("the ref (%v):\n%s", err, b)
	}
	mustCLI(t, clone, "export", h)
}

func TestAHookServesTheBoardItNames(t *testing.T) {
	for _, c := range []struct {
		line, dir string
		want      bool
	}{
		{"jaira export --hook pre-commit || true", "", true},
		{"jaira -C './' export --hook pre-commit", "", true},
		{"jaira export --hook pre-commit", "one/", false},
		{"jaira -C './one/' export --hook pre-commit || true", "one/", true},
		{"  jaira -C one export --hook pre-commit", "one/", true},
		{`"$j" -C './one/' export --hook pre-commit`, "", false},
		{`"$j" -C './it'\''s one/' export --hook pre-commit`, "it's one/", true},
		{"jaira -C './one/' export --hook pre-commit", "on/", false},
		{`jaira -C "$b" export --hook pre-commit`, "one/", true},
		{"# jaira export --hook pre-commit", "", false},
		{"jaira export --hook post-commit", "", false},
	} {
		if got := hookServes(hookPreCommit, "#!/bin/sh\n"+c.line+"\n", c.dir); got != c.want {
			t.Errorf("%s for %q: %v", c.line, c.dir, got)
		}
	}
}

// One hook place, several boards in the repository: each keeps its line.
func TestTheHookServesEveryBoardOfTheRepository(t *testing.T) {
	one := hookScript(hookPreCommit, "/bin/jaira", "one/", "")
	both := hookScript(hookPreCommit, "/bin/jaira", "two/", one)
	for _, dir := range []string{"'./one/'", "'./two/'"} {
		if strings.Count(both, hookCall+dir+" export --hook pre-commit\n") != 1 {
			t.Errorf("%s is not served once:\n%s", dir, both)
		}
	}
	if again := hookScript(hookPreCommit, "/bin/jaira", "one/", both); again != both {
		t.Errorf("not stable:\n%s", again)
	}
}

func TestHuskysOwnFolderIsNotNamed(t *testing.T) {
	hookBin(t)
	clone, h, _ := exportBoard(t)
	gitRun(t, clone, "config", "core.hooksPath", ".husky/_")
	out, err := runCLI(t, clone, "claim", h)
	if err != nil || !strings.Contains(out, filepath.Join(clone, ".husky", "pre-commit")+":") {
		t.Errorf("claim (%v):\n%s", err, out)
	}
	if err := os.MkdirAll(filepath.Join(clone, ".husky"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{hookPreCommit, hookPostCommit} {
		code(t, clone, ".husky/"+k, "jaira export --hook "+k+" || true\n")
	}
	if out, _ := runCLI(t, clone, "claim", h); strings.Contains(out, "is not jaira's") {
		t.Errorf("claim still asks for the line:\n%s", out)
	}
}

func TestExportOnAPrivateBoardLeavesNoFile(t *testing.T) {
	clone, h, _ := exportBoard(t)
	mustCLI(t, clone, "share", "--undo")
	if out, err := runCLI(t, clone, "export", h); err == nil || !strings.Contains(err.Error()+out, "jaira share") {
		t.Errorf("want a refusal that names share, got %v\n%s", err, out)
	}
	if fs := ticketFiles(t, clone); len(fs) != 0 {
		t.Errorf("files: %v", fs)
	}
}

// Somebody took the rejected ticket up again and wrote on. A restore of the file
// here changes nothing of that.
func TestARestoreLeavesWhatTheRefHasSince(t *testing.T) {
	clone, h, id := exportBoard(t)
	mustCLI(t, clone, "export", h)
	mustCLI(t, clone, "reject", h, "--why", "no", "--force")
	repo := &gitref.Repo{Dir: clone}
	b, _, err := repo.ReadNewest(id)
	if err != nil {
		t.Fatal(err)
	}
	d, err := ticket.ParseDoc(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ticket.Unreject(d); err != nil {
		t.Fatal(err)
	}
	if err := d.SetScalar(ticket.FieldGoal, "grace's goal"); err != nil {
		t.Fatal(err)
	}
	if err := ticket.Touch(d, time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	flushRefs()
	sha, err := repo.SHA(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Write(id, d.Bytes(), sha); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(clone, ".jaira", "archive", "*.md"))
	if len(files) != 1 {
		t.Fatalf("archived: %v", files)
	}
	mustCLI(t, clone, "restore", filepath.Base(files[0]))
	mustCLI(t, clone, "note", h, "after it")
	b, _, err = repo.ReadNewest(id)
	if err != nil || !strings.Contains(string(b), "grace's goal") || !strings.Contains(string(b), "after it") {
		t.Errorf("the ref (%v):\n%s", err, b)
	}
}

// A file saved with CRLF reaches the ref with LF, so its copies are found again.
func TestTheRefHoldsLF(t *testing.T) {
	clone, h, id := exportBoard(t)
	mustCLI(t, clone, "export", h)
	file := ticketFiles(t, clone)[0]
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(strings.ReplaceAll(string(b)+"typed\n", "\n", "\r\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	mustCLI(t, clone, "note", h, "n")
	got, _, err := (&gitref.Repo{Dir: clone}).ReadNewest(id)
	if err != nil || strings.Contains(string(got), "\r") || !strings.Contains(string(got), "typed") {
		t.Errorf("the ref (%v):\n%q", err, got)
	}
}
