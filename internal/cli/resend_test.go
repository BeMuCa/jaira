package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

// The lines a person reads about a write the ref did not take, from the real
// binary in two worktrees of one repository: the send runs after the command
// and the resend in a detached child, and a test binary does neither.
func TestAWriteTheRefDidNotTakeIsToldOnceAndResentFromAnotherWorktree(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	main := cloneWithRemotes(t, "")
	root := filepath.Dir(main)
	bin := buildJaira(t, root)
	noFetch := "" // detached fetches run; "1" stops them
	jaira := func(who, dir string, args ...string) (stdout, stderr string, err error) {
		t.Helper()
		var o, e bytes.Buffer
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		// PWD as a shell sets it, or a symlinked temp dir (/var on macOS) is
		// another path to the binary than the one asked for below.
		cmd.Env = append(os.Environ(), "PWD="+dir, "JAIRA_USER="+who, "JAIRA_NO_FETCH="+noFetch, "JAIRA_NO_SNAPSHOT=1", "JAIRA_NO_UPDATE_CHECK=1")
		cmd.Stdout, cmd.Stderr = &o, &e
		err = cmd.Run()
		return o.String(), e.String(), err
	}
	ok := func(who, dir string, args ...string) (stdout, stderr string) {
		t.Helper()
		o, e, err := jaira(who, dir, args...)
		if err != nil {
			t.Fatalf("jaira %v: %v\n%s%s", args, err, o, e)
		}
		return o, e
	}

	ok("ada", main, "init")
	ok("ada", main, "create", "shared", "--goal", "g", "--context", "c", "--dod", "d")
	id := onlyRefID(t, main)
	h := ticket.Handle(id)
	gitRun(t, main, "commit", "--quiet", "--allow-empty", "-m", "start")
	wt := filepath.Join(root, "wt")
	gitRun(t, main, "worktree", "add", "--quiet", "-b", "feat/x", wt)
	ok("bob", wt, "init")
	ok("ada", main, "pull", h)
	src := onlyTicketFile(t, main)
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	wtTickets := filepath.Join(wt, ticket.DirName, ticket.TicketsSubdir)
	if err := os.MkdirAll(wtTickets, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtTickets, filepath.Base(src)), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, stderr := ok("ada", main, "note", h, "plain"); strings.Contains(stderr, h) {
		t.Errorf("a write that went out is reported:\n%s", stderr)
	}
	ok("bob", wt, "pull", h) // up to ada's note

	// No network: said once, with when it goes out; and a command in the
	// other worktree that only reads sends it, without waiting.
	bare := strings.TrimSpace(gitOut(t, main, "remote", "get-url", "origin"))
	gitRun(t, main, "remote", "set-url", "origin", "http://127.0.0.1:1/none")
	_, stderr := ok("bob", wt, "note", h, "written offline")
	if strings.Count(stderr, h) != 1 || !strings.Contains(stderr, "the remote was not reached") || !strings.Contains(stderr, whenSent) {
		t.Errorf("want one line naming %s and when it goes out:\n%s", h, stderr)
	}
	gitRun(t, main, "remote", "set-url", "origin", bare)
	ok("ada", main, "list")
	waitUntil(t, "the offline note on the remote", func() bool {
		out, _ := exec.Command("git", "-C", bare, "show", "refs/jaira/tickets/"+id+":"+id+".md").Output()
		return strings.Contains(string(out), "written offline")
	})

	// A conflict met by such a background send is told by the next command.
	// No detached child from here on: one that outlives the test writes into
	// the directory that is being removed.
	noFetch = "1"
	ok("ada", main, "pull", h)
	gitRun(t, main, "remote", "set-url", "origin", "http://127.0.0.1:1/none")
	ok("bob", wt, "note", h, "bob's note")
	gitRun(t, main, "remote", "set-url", "origin", bare)
	f := remoteTicketFile(t, bare, id)
	secondWriter(t, bare, root, id, strings.Replace(f, "goal: g", "goal: grace's goal", 1)+"\ngrace's line\n")
	ok("ada", main, "fetch", "--background")
	_, stderr = ok("ada", main, "list")
	// jaira names the resolved path; the temp dir is a symlink on macOS and a
	// short name on Windows.
	realWT, err := filepath.EvalSymlinks(wt)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr, h+" was not sent: ") || !strings.Contains(stderr, "run 'jaira fetch' in "+realWT) ||
		!strings.Contains(stderr, "then repeat your command") {
		t.Errorf("the conflict is not told with the next step:\n%s", stderr)
	}
	if _, stderr = ok("ada", main, "list"); strings.Contains(stderr, h) {
		t.Errorf("the conflict is told twice:\n%s", stderr)
	}

	// The advice is true: fetch, then repeat, and both changes are there.
	ok("bob", wt, "fetch")
	ok("bob", wt, "note", h, "bob's note")
	if got := remoteTicketFile(t, bare, id); !strings.Contains(got, "grace's goal") || !strings.Contains(got, "bob's note") {
		t.Errorf("one of the two changes is gone:\n%s", got)
	}
}

// buildJaira builds the real binary into dir and returns its path.
func buildJaira(t *testing.T, dir string) string {
	t.Helper()
	bin := filepath.Join(dir, "jaira")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	//wintrap:ok the .exe suffix is on bin already, from the lines above
	build := exec.Command("go", "build", "-o", bin, "github.com/BeMuCa/jaira/cmd/jaira")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the binary: %v\n%s", err, out)
	}
	return bin
}

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatalf("never happened: %s", what)
}

func onlyTicketFile(t *testing.T, dir string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, ticket.DirName, ticket.TicketsSubdir, "*.md"))
	if err != nil || len(files) != 1 {
		t.Fatalf("ticket files: %v (%v)", files, err)
	}
	return files[0]
}

func ticketStore(t *testing.T, dir string) *ticket.Store {
	t.Helper()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func remoteTicketFile(t *testing.T, bare, id string) string {
	t.Helper()
	return gitOut(t, bare, "show", "refs/jaira/tickets/"+id+":"+id+".md")
}

// secondWriter puts content on the ticket's ref from a clone of its own, as a
// teammate's jaira would.
func secondWriter(t *testing.T, bare, root, id, content string) {
	t.Helper()
	dir := filepath.Join(root, "grace")
	gitRun(t, root, "clone", "--quiet", bare, dir)
	r := &gitref.Repo{Dir: dir, AuthorName: "grace"}
	if err := r.Fetch(); err != nil {
		t.Fatal(err)
	}
	sha, err := r.SHA(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Write(id, []byte(content), sha); err != nil {
		t.Fatal(err)
	}
}
