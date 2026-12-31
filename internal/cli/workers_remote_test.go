package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/remote"
)

// twoOfOnePerson are ada's laptop and her server, each with a key of its own that the
// other has confirmed. It returns the fingerprints too.
func twoOfOnePerson(t *testing.T) (laptop, server, onLaptop, onServer string) {
	t.Helper()
	laptop, server = twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	knowPerson(t, on(t, laptop), "grace") // a key is published only on a board that is shared
	print := func(dir string) string {
		out, err := runAndSend(t, on(t, dir), "worker", "allow")
		if err != nil {
			t.Fatalf("worker allow: %v\n%s", err, out)
		}
		for _, l := range strings.Split(out, "\n") {
			if strings.HasSuffix(l, "this computer") {
				return strings.Fields(l)[0]
			}
		}
		t.Fatalf("no computer listed:\n%s", out)
		return ""
	}
	onLaptop, onServer = print(laptop), print(server)
	for dir, fp := range map[string]string{laptop: onServer, server: onLaptop} {
		if out, err := runAndSend(t, on(t, dir), "people", "trust", "--own", "ada", fp); err != nil {
			t.Fatalf("trust: %v\n%s", err, out)
		}
	}
	return laptop, server, onLaptop, onServer
}

// A computer that is distrusted may not start workers any more.
func TestDistrustTakesAComputerOffTheAllowedOnes(t *testing.T) {
	_, server, onLaptop, _ := twoOfOnePerson(t)
	on(t, server)
	typedAtTerminal(t, true)
	for _, args := range [][]string{{"worker", "allow", onLaptop}, {"people", "distrust", strings.ReplaceAll(onLaptop, "-", " ")}} {
		if out, err := runAndSend(t, server, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	if out, err := runAndSend(t, server, "worker", "allow"); err != nil || strings.Contains(out, onLaptop) {
		t.Errorf("still one of hers: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, server, "worker", "allow", "--rm", onLaptop); exitCode(err) != ExitNotFound {
		t.Errorf("it was still allowed: %v\n%s", err, out)
	}
}

func typedAtTerminal(t *testing.T, yes bool) {
	t.Helper()
	old := atATerminal
	atATerminal = func() bool { return yes }
	t.Cleanup(func() { atATerminal = old })
}

func TestAPersonAllowsAComputerAtATerminal(t *testing.T) {
	_, server, onLaptop, _ := twoOfOnePerson(t)
	on(t, server)
	typedAtTerminal(t, false)
	if out, err := runCLI(t, server, "worker", "allow", onLaptop); err == nil || !strings.Contains(err.Error(), "at a terminal") {
		t.Errorf("allowed without a terminal: %v\n%s", err, out)
	}
	typedAtTerminal(t, true)
	if _, err := runCLI(t, server, "worker", "allow", "0000-0000-0000-0000-0000"); err == nil {
		t.Error("allowed a key nobody has")
	}
	if out, err := runCLI(t, server, "worker", "allow", onLaptop); err != nil {
		t.Fatalf("allow: %v\n%s", err, out)
	}
	if out, _ := runCLI(t, server, "worker", "allow"); !strings.Contains(out, "may start workers here") || strings.Contains(out, "may not") {
		t.Errorf("listed\n%s", out)
	}
	typedAtTerminal(t, false) // taking it back needs none
	if out, err := runCLI(t, server, "worker", "allow", "--rm", onLaptop); err != nil {
		t.Fatalf("allow --rm: %v\n%s", err, out)
	}
	if out, _ := runCLI(t, server, "worker", "allow"); !strings.Contains(out, "may not start workers here") {
		t.Errorf("listed\n%s", out)
	}
}

func TestListenNeedsALimitAndRunsOncePerClone(t *testing.T) {
	_, server, _, _ := twoOfOnePerson(t)
	home := on(t, server) + "-home"
	if _, err := runCLI(t, server, "worker", "listen", "--once"); err == nil || !strings.Contains(err.Error(), "max-workers") {
		t.Errorf("listening without a limit: %v", err)
	}
	if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(`{"max-workers":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, server, "worker", "listen", "--once"); err != nil {
		t.Fatalf("listen: %v\n%s", err, out)
	}
	release := holdListen(refs.Remote())
	if release == nil {
		t.Fatal("the lock is still held after a listener ended")
	}
	defer release()
	if _, err := runCLI(t, server, "worker", "listen", "--once"); err == nil || !strings.Contains(err.Error(), "already") {
		t.Errorf("a second listener: %v", err)
	}
}

// This computer's own key is called what it is, with the computer's name, by each
// command that is given it.
func TestTheOwnKeyIsSaidToBeThisComputers(t *testing.T) {
	_, server, _, onServer := twoOfOnePerson(t)
	on(t, server)
	typedAtTerminal(t, true)
	host := inbox.Clean(hostName())
	for _, args := range [][]string{{"people", "trust", "--own", "ada", onServer}, {"worker", "allow", onServer}} {
		out, err := runAndSend(t, server, args...)
		if exitCode(err) != ExitValidation || !strings.Contains(err.Error(), "the key of this computer ("+host+")") || strings.Contains(out, "counts now") {
			t.Errorf("%v: exit %d, %v\n%s", args[:2], exitCode(err), err, out)
		}
	}
	for _, args := range [][]string{{"people", "trust", "ada"}, {"worker", "allow"}} {
		if out, err := runAndSend(t, server, args...); err != nil || !strings.Contains(out, host) {
			t.Errorf("%v does not name the computer: %v\n%s", args, err, out)
		}
	}
}

// A refusal of 'trust --own' and 'distrust' names the command that helps.
func TestARefusedTrustOrDistrustSaysWhatHelps(t *testing.T) {
	_, server, onLaptop, onServer := twoOfOnePerson(t)
	on(t, server)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"people", "trust", "--own", "nobody", onLaptop}, "jaira people"},
		{[]string{"people", "trust", "--own", "ada", "0000-0000-0000-0000-0000"}, "without a fingerprint"},
		{[]string{"people", "trust", "--own", "ada", onServer}, `jaira people trust --own -- "ada"`},
		{[]string{"people", "distrust", onServer}, "jaira people trust <your name>"},
		{[]string{"people", "distrust", "0000-0000-0000-0000-0000"}, "jaira whoami --set <name>"},
	} {
		out, err := runAndSend(t, server, c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: %v, want %q\n%s", c.args, err, c.want, out)
		}
	}
	t.Setenv("JAIRA_USER", "grace") // ada's line is somebody else's to her
	if out, err := runAndSend(t, server, "people", "trust", "--own", "ada", onLaptop); err == nil || !strings.Contains(err.Error(), `jaira people trust -- "ada"`) || !strings.Contains(err.Error(), "whoami --set") {
		t.Errorf("a line that is not hers: %v\n%s", err, out)
	}
}

// What the laptop shows has to be what the server would read.
func TestAStartOfATicketThatWasNotSentIsRefused(t *testing.T) {
	laptop, _, _, onServer := twoOfOnePerson(t)
	on(t, laptop)
	id := createTicket(t, laptop, "Ask me")
	if out, err := runAndSend(t, laptop, "pull", id); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	files, _ := filepath.Glob(filepath.Join(laptop, ".jaira", "tickets", "*"+id+"*"))
	if len(files) != 1 {
		t.Fatalf("ticket files %v", files)
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(files[0], append(raw, "\nby hand\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLI(t, laptop, "worker", "start", id, "--on", onServer); err == nil || !strings.Contains(err.Error(), "not what is on its ref") {
		t.Errorf("start: %v", err)
	}
	if _, err := runCLI(t, laptop, "worker", "start", id, "--on", onServer, "--force"); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Errorf("start with --force: %v", err)
	}
	if _, err := runCLI(t, laptop, "worker", "stop", id, "--on", "nowhere"); err == nil || !strings.Contains(err.Error(), "nowhere") {
		t.Errorf("stop on an unknown computer: %v", err)
	}
}

// A write without a network leaves the file a copy of an older state, or no file at
// all: what is not sent yet is refused all the same.
func TestAStartAfterAnUnsentWriteIsRefused(t *testing.T) {
	for _, pulled := range []bool{true, false} {
		laptop, _, _, onServer := twoOfOnePerson(t)
		on(t, laptop)
		id := createTicket(t, laptop, "Ask me")
		flushRefs()
		if pulled {
			if out, err := runAndSend(t, laptop, "pull", id); err != nil {
				t.Fatalf("pull: %v\n%s", err, out)
			}
		}
		offline(t, laptop, func() {
			if out, err := runAndSend(t, laptop, "note", id, "written on the train"); err != nil {
				t.Fatalf("note: %v\n%s", err, out)
			}
		})
		if _, err := runCLI(t, laptop, "worker", "start", id, "--on", onServer); err == nil || !strings.Contains(err.Error(), "not what is on its ref") {
			t.Errorf("pulled %v: start: %v", pulled, err)
		}
		if out, err := runAndSend(t, laptop, "fetch"); err != nil {
			t.Fatalf("fetch: %v\n%s", err, out)
		}
		if _, err := runCLI(t, laptop, "worker", "start", id, "--on", onServer); err != nil && strings.Contains(err.Error(), "not what is on its ref") {
			t.Errorf("pulled %v: refused after the fetch: %v", pulled, err)
		}
	}
}

func TestNoStartOnAFullDisk(t *testing.T) {
	old := freeKB
	defer func() { freeKB = old }()
	laptop, _ := twoBoards(t)
	id := createTicket(t, laptop, "Ask me")
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	freeKB = func(string) (int, bool) { return minFree - 1, true }
	if _, err := (remoteHost{}).Start(context.Background(), tk.ID, ""); !errors.Is(err, remote.ErrFull) || !strings.Contains(err.Error(), "MB free") {
		t.Errorf("start on a full disk: %v", err)
	}
	freeKB = old
	if kb, ok := freeKB(t.TempDir()); !ok || kb <= 0 {
		if _, err := exec.LookPath("df"); err == nil {
			t.Errorf("df read as %d, %v", kb, ok)
		}
	}
}

// The branch a worker starts on is at the commit the command named, and nothing that is
// only on this computer goes.
func TestTakeBranch(t *testing.T) {
	dir, other := twoBoards(t)
	if _, err := runCLI(t, dir, "list"); err != nil { // opens the board
		t.Fatal(err)
	}
	git := func(dir string, args ...string) string {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.test"}, args...)...)
		b, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
	push := func(text string) string {
		t.Helper()
		git(other, "commit", "-q", "--allow-empty", "-m", text)
		git(other, "push", "-q", "-f", "origin", "HEAD:refs/heads/feat/x")
		return git(other, "rev-parse", "HEAD")
	}
	tip := func() string { return git(dir, "rev-parse", "refs/heads/feat/x") }

	first := push("one")
	if err := takeBranch("feat/x", first); err != nil || tip() != first {
		t.Fatalf("a new branch: %v", err)
	}
	second := push("two")
	if err := takeBranch("feat/x", second); err != nil || tip() != second {
		t.Fatalf("forward: %v", err)
	}
	wt := filepath.Join(t.TempDir(), "wt")
	git(dir, "worktree", "add", "-q", wt, "feat/x")
	third := push("three")
	if err := takeBranch("feat/x", third); err != nil || git(wt, "rev-parse", "HEAD") != third {
		t.Fatalf("forward in its worktree: %v", err)
	}
	git(wt, "commit", "-q", "--allow-empty", "-m", "only here")
	own := tip()
	if err := takeBranch("feat/x", third); err != nil || tip() != own {
		t.Errorf("own commits on top: %v", err)
	}
	// What keeps git from fetching here stays; a remote that is away does not.
	git(dir, "update-ref", "refs/remotes/origin/feat/y/z", own)
	git(other, "push", "-q", "origin", "HEAD:refs/heads/feat/y")
	if err := takeBranch("feat/y", third); err == nil || errors.Is(err, gitref.ErrOffline) {
		t.Errorf("a fetch that cannot be written: %v", err)
	}
	url := git(dir, "remote", "get-url", "origin")
	git(dir, "remote", "set-url", "origin", "http://127.0.0.1:1/x.git")
	if err := takeBranch("feat/x", third); !errors.Is(err, gitref.ErrOffline) {
		t.Errorf("a remote that is away: %v", err)
	}
	git(dir, "remote", "set-url", "origin", url)
	if err := takeBranch("feat/x", push("four")); err == nil || tip() != own {
		t.Errorf("both went on: %v, want it refused and nothing lost", err)
	}
}

func TestAnAnswerIsOneCleanLine(t *testing.T) {
	if got := inbox.Clean("yes\x1b[2J\r\n## Plan\x00\u202e"); got != "yes  ## Plan" {
		t.Errorf("%q", got)
	}
}

// Only the other computer is further: the start goes out. Commits that are only
// here stay a refusal, also beside new ones there, and a git that fails is said
// as that.
func TestAStartAsksForAPushOnlyForCommitsThatAreOnlyHere(t *testing.T) {
	laptop, server, _, onServer := twoOfOnePerson(t)
	on(t, laptop)
	id := createTicket(t, laptop, "Ask me")
	flushRefs()
	branch := workerBranch(id)
	commit := func(dir, msg string) {
		t.Helper()
		gitRun(t, dir, "-c", "user.name=a", "-c", "user.email=a@x", "commit", "-q", "--allow-empty", "-m", msg)
	}
	gitRun(t, laptop, "checkout", "-q", "-b", branch)
	commit(laptop, "first")
	gitRun(t, laptop, "push", "-q", "origin", branch)
	gitRun(t, server, "fetch", "-q", "origin")
	gitRun(t, server, "checkout", "-q", "-b", branch, "origin/"+branch)
	commit(server, "second, only there")
	gitRun(t, server, "push", "-q", "origin", branch)

	start := func() error {
		on(t, laptop)
		_, err := runAndSend(t, laptop, "worker", "start", id, "--on", onServer)
		return err
	}
	if err := start(); err != nil && strings.Contains(err.Error(), "push it first") {
		t.Errorf("origin is further, nothing is only here: %v", err)
	}
	commit(laptop, "only here, beside theirs")
	if err := start(); err == nil || !strings.Contains(err.Error(), "push it first") {
		t.Errorf("diverged: %v", err)
	}
	gitRun(t, laptop, "reset", "-q", "--hard", "origin/"+branch)
	commit(laptop, "only here, on top")
	if err := start(); err == nil || !strings.Contains(err.Error(), "push it first") {
		t.Errorf("ahead: %v", err)
	}
	lock := filepath.Join(laptop, ".git", "refs", "remotes", "origin", filepath.FromSlash(branch)+".lock")
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, server, "pull", "-q", "origin", branch)
	commit(server, "third")
	gitRun(t, server, "push", "-q", "origin", branch)
	if err := start(); err == nil || !strings.Contains(err.Error(), "git fetch") || strings.Contains(err.Error(), "push it first") {
		t.Errorf("a git that fails: %v", err)
	}
}
