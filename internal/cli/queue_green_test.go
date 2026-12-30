package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// once lists the helper as the rig runs it in .jaira/tests-once of repo.
func once(t *testing.T, repo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(repo, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	line := "# ours\r\n\n  " + os.Args[0] + "  -test.run=^TestQueueHelperCommand$\r\n"
	if err := os.WriteFile(filepath.Join(repo, ".jaira", "tests-once"), []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A check runs once per commit and environment, and only a green one counts.
func TestQueueRunsAGreenCheckOnce(t *testing.T) {
	r := newQueueRig(t)
	repo, ran := r.repos[0], filepath.Join(t.TempDir(), "ran")
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		c.Dir = repo
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	put := func(name, text string) {
		t.Helper()
		p := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runs := func() int { b, _ := os.ReadFile(ran); return bytes.Count(b, []byte("\n")) }
	// look runs c and says whether its command was started.
	look := func(what string, c *exec.Cmd, started bool, exit int, says string) {
		t.Helper()
		before := runs()
		var said bytes.Buffer
		c.Stderr = &said
		_ = c.Run()
		if got := runs() > before; got != started || c.ProcessState.ExitCode() != exit {
			t.Errorf("%s: started %v, exit %d, want %v and %d; said %q", what, got, c.ProcessState.ExitCode(), started, exit, said.String())
		}
		if says != "" && !strings.Contains(said.String(), says) || says == "" && strings.Contains(said.String(), "kept") {
			t.Errorf("%s said %q, want %q", what, said.String(), says)
		}
	}
	count, already := "count="+ran, "already green: this command ended with exit code 0 on commit "
	with := func(c *exec.Cmd, env ...string) *exec.Cmd { c.Env = append(c.Env, env...); return c }

	look("no commit yet", r.run(0, count), true, 0, "")
	put("a.txt", "1")
	put(".jaira/tests-env", "# ours\nSHOP_DB\n")
	put(".jaira/tickets/first.md", "x")
	git("add", ".")
	git("commit", "-qm", "no list")
	look("not listed", r.run(0, count), true, 0, "")
	look("not listed again", r.run(0, count), true, 0, "")
	once(t, repo)
	look("a list that is not committed", r.run(0, count), true, 0, "")
	if _, err := os.Stat(filepath.Join(r.home, "queue", "runs.json")); !os.IsNotExist(err) {
		t.Errorf("something is kept of a command nobody listed: %v", err)
	}
	git("add", ".")
	git("commit", "-qm", "one")
	look("the first", r.run(0, count), true, 0, "")
	look("the second", r.run(0, count), false, 0, already)
	look("--again", r.run(0, count, "--again"), true, 0, "")
	longer := func() *exec.Cmd { c := r.run(0, count); c.Args = append(c.Args, "-test.v"); return c }
	look("one word more than the list has", longer(), true, 0, "")
	look("that again", longer(), true, 0, "")
	look("another kind", r.small(0, count, "--as", "build"), true, 0, "")
	look("small", r.small(0, count), true, 0, "")

	// Another environment.
	look("a listed variable", with(r.run(0, count), "GOFLAGS=-mod=mod"), true, 0, "")
	look("the board's variable", with(r.run(0, count), "SHOP_DB=other"), true, 0, "")
	look("the board's variable again", with(r.run(0, count), "SHOP_DB=other"), false, 0, already)
	look("a variable nobody listed", with(r.run(0, count), "SHOP_COLOUR=red"), false, 0, already)

	// The working tree.
	look("ticket files", func() *exec.Cmd { put(".jaira/tickets/x.md", "x"); return r.run(0, count) }(), false, 0, already)
	put("a.txt", "2")
	look("uncommitted", r.run(0, count), true, 0, "not kept for the next run: the working tree has uncommitted changes")
	look("uncommitted, and git told to look elsewhere", with(r.run(0, count), "GIT_LITERAL_PATHSPECS=1"), true, 0, "uncommitted changes")
	look("uncommitted again", r.run(0, count), true, 0, "not kept")
	git("commit", "-qam", "two")
	git("update-index", "--skip-worktree", "a.txt")
	look("a file git hides", r.run(0, count), true, 0, "told to hide")
	git("update-index", "--no-skip-worktree", "a.txt")
	git("update-index", "--assume-unchanged", "a.txt")
	look("another way to hide it", r.run(0, count), true, 0, "told to hide")
	git("update-index", "--no-assume-unchanged", "a.txt")
	git("update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("1", 40)+",lib")
	git("commit", "-qm", "a submodule")
	if err := os.Mkdir(filepath.Join(repo, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	look("a submodule", r.run(0, count), true, 0, "a submodule")
	look("a submodule again", r.run(0, count), true, 0, "a submodule")
	git("rm", "-q", "--cached", "lib")
	git("commit", "-qm", "none")
	left := func() { os.Remove(filepath.Join(repo, "left.txt")) }
	look("changed while it ran", r.run(0, "dirty="+ran), true, 0, "uncommitted changes after it ran")
	left()
	piped := r.run(0, count)
	piped.Stdin = strings.NewReader("echo hello")
	look("given input", piped, true, 0, "it is given input")

	// Red is never relied on, and takes back an earlier green.
	look("red", r.run(0, "countred="+ran), true, 3, "")
	look("red again", r.run(0, "countred="+ran), true, 3, "")
	look("green after red", r.run(0, count), true, 0, "")
	look("red after green", r.run(0, "countred="+ran, "--again"), true, 3, "")
	look("after that", r.run(0, count), true, 0, "")
	look("red that leaves a file", r.run(0, "dirtyred="+ran, "--again"), true, 3, "")
	left()
	look("does not leave the green before it", r.run(0, count), true, 0, "")
	if runtime.GOOS != "windows" {
		look("stopped, and exits 0", r.run(0, "stopsitself="+ran, "--again"), true, 0, "it was stopped")
		look("stopped as it ends", r.run(0, "stopsatonce="+ran, "--again"), true, 0, "it was stopped")
	}

	// A folder reached by a link is in the repository it really lies in.
	if err := os.Symlink(r.repos[1], filepath.Join(repo, "away")); err == nil {
		put(".git/info/exclude", "away\n")
		linked := r.run(0, count)
		linked.Dir = filepath.Join(repo, "away")
		linked.Env = append(linked.Env, "PWD="+linked.Dir)
		look("by a link", linked, true, 0, "")
		linked = r.run(0, count)
		linked.Dir = filepath.Join(repo, "away")
		linked.Env = append(linked.Env, "PWD="+linked.Dir)
		look("by a link again", linked, true, 0, "")
		os.Remove(filepath.Join(repo, "away"))
	}

	// A folder of the repository has its own list.
	sub := func(env string) *exec.Cmd {
		c := with(r.run(0, count), env)
		c.Dir = filepath.Join(repo, "sub")
		return c
	}
	put("sub/.jaira/tests-env", "SUB_DB\n")
	put("sub/.jaira/tickets/x.md", "x")
	git("add", ".")
	git("commit", "-qm", "three")
	look("a folder without a list", sub("SUB_DB=a"), true, 0, "")
	look("a folder without a list again", sub("SUB_DB=a"), true, 0, "")
	once(t, filepath.Join(repo, "sub"))
	git("add", ".")
	git("commit", "-qm", "four")
	put("sub/.jaira/tickets/x.md", "y")
	look("a list below", sub("SUB_DB=a"), true, 0, "")
	look("a list below again", sub("SUB_DB=a"), false, 0, already)
	look("its variable", sub("SUB_DB=b"), true, 0, "")
	git("checkout", "-q", ".")
	put("sub/.jaira/tests-env", "export SUB_DB\n")
	git("commit", "-qam", "no name")
	look("no name of a variable", sub("SUB_DB=a"), true, 0, "is no name of a variable")
	git("rm", "-q", "--cached", "sub/.jaira/tests-env")
	put(".git/info/exclude", "away\ntests-env\n")
	git("commit", "-qm", "ignored")
	look("variables that are not committed", sub("SUB_DB=a"), true, 0, "tests-env is no plain file of this commit")
	if err := os.Remove(filepath.Join(repo, "sub/.jaira/tests-env")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("names", filepath.Join(repo, "sub/.jaira/tests-env")); err == nil {
		put("sub/.jaira/names", "SUB_DB\n")
		git("add", "-f", "sub")
		git("commit", "-qm", "a link")
		look("a link to the variables", sub("SUB_DB=a"), true, 0, "tests-env is no plain file of this commit")
	}
	look("at the top", r.run(0, count), true, 0, "")

	// Another worktree of the same repository on the same commit.
	other := filepath.Join(t.TempDir(), "other")
	git("worktree", "add", "-q", "--detach", other, "HEAD")
	c := r.run(0, count)
	c.Dir = other
	look("another worktree", c, false, 0, already)

	b, err := os.ReadFile(filepath.Join(r.home, "queue", "runs.json"))
	if err != nil || strings.Contains(string(b), "TestQueueHelperCommand") {
		t.Errorf("%v; the command is kept: %s", err, b)
	}
	host, _ := os.Hostname()
	for _, want := range []string{`"commit": "`, `"exit": 0`, `"at": "`, `"machine": "` + host} {
		if !strings.Contains(string(b), want) {
			t.Errorf("no %s in %s", want, b)
		}
	}
}

// Two of the same check at once: the second waits, and then need not run.
func TestQueueCheckThatWaitedForItselfDoesNotRun(t *testing.T) {
	r := newQueueRig(t)
	once(t, r.repos[0])
	for _, args := range [][]string{{"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "one"}} {
		c := exec.Command("git", args...)
		c.Dir = r.repos[0]
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	// So light a kind that two would run side by side.
	if err := os.MkdirAll(filepath.Join(r.home, "queue"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.home, "queue", "loads.json"), []byte(`{"kinds":{"suite":{"cores":0.1,"mem_mb":10,"seconds":60}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	done := filepath.Join(t.TempDir(), "done")
	first := r.run(0, "hold="+done)
	start(t, first)
	r.until(t, "the first runs", func(s queueState) bool { return len(s.Running) == 1 })
	second := r.run(0, "exit7") // would end with 7
	var said bytes.Buffer
	second.Stderr = &said
	start(t, second)
	r.until(t, "the second waits", func(s queueState) bool { return len(s.Waiting) == 1 })
	if err := os.WriteFile(done, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := second.Wait(); err != nil || !strings.Contains(said.String(), "already green") {
		t.Errorf("%v; said %q", err, said.String())
	}
}

// Each of these makes it another check, and back again the same.
func TestCheckStandIsOfOneEnvironment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-ins for go and node are shell scripts")
	}
	repo, bin := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".jaira", "tests-once"), []byte("task test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "one"}} {
		c := exec.Command("git", args...)
		c.Dir = repo
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	is := func(tool, version string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(bin, tool), []byte("#!/bin/sh\necho "+version+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	is("go", "go1.26.1")
	is("node", "v24.1.0")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	was, host := g.dir, hostname
	g.dir = repo
	t.Cleanup(func() { g.dir, hostname = was, host })
	key := func() string {
		t.Helper()
		s, why := checkStand([]string{"task", "test"})
		if s.key == "" {
			t.Fatalf("no key: %s", why)
		}
		return s.key
	}
	for _, tool := range []string{"go", "node"} {
		is(tool, "broken; exit 1")
		if s, why := checkStand([]string{"task", "test"}); s.key != "" || !strings.Contains(why, tool+" does not say its version") {
			t.Errorf("%s fails: key %q, %q", tool, s.key, why)
		}
		is(tool, map[string]string{"go": "go1.26.1", "node": "v24.1.0"}[tool])
	}
	first := key()
	for what, set := range map[string][2]func(){
		"machine": {func() { hostname = func() (string, error) { return "elsewhere", nil } }, func() { hostname = host }},
		"go":      {func() { is("go", "go1.27.0") }, func() { is("go", "go1.26.1") }},
		"node":    {func() { is("node", "v26.0.0") }, func() { is("node", "v24.1.0") }},
	} {
		set[0]()
		if key() == first {
			t.Errorf("another %s is the same check", what)
		}
		set[1]()
		if key() != first {
			t.Errorf("%s: not the same check again", what)
		}
	}
}
