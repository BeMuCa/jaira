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

// byName calls the helper of c by its name, through PATH: a program named with a
// path outside the tree is not kept.
func byName(c *exec.Cmd) *exec.Cmd {
	for i, a := range c.Args {
		if a == os.Args[0] {
			c.Args[i] = filepath.Base(a)
		}
	}
	c.Env = append(c.Env, "PATH="+filepath.Dir(os.Args[0])+string(os.PathListSeparator)+os.Getenv("PATH"))
	return c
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
		byName(c)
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
	git("commit", "-qm", "one")
	look("the first", r.run(0, count), true, 0, "")
	look("the second", r.run(0, count), false, 0, already)
	look("--again", r.run(0, count, "--again"), true, 0, "")
	look("other arguments", func() *exec.Cmd { c := r.run(0, count); c.Args = append(c.Args, "-test.v"); return c }(), true, 0, "")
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
	look("a file git hides", r.run(0, count), true, 0, "told to hide changes")
	git("update-index", "--no-skip-worktree", "a.txt")
	git("update-index", "--assume-unchanged", "a.txt")
	look("another way to hide it", r.run(0, count), true, 0, "told to hide changes")
	git("update-index", "--no-assume-unchanged", "a.txt")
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

	// A board in a folder of the repository.
	put("sub/.jaira/tests-env", "SUB_DB\n")
	put("sub/.jaira/tickets/x.md", "x")
	git("add", ".")
	git("commit", "-qm", "three")
	put("sub/.jaira/tickets/x.md", "y")
	sub := func(env string) *exec.Cmd {
		c := with(r.run(0, count), env)
		c.Dir = filepath.Join(repo, "sub")
		return c
	}
	look("a board below", sub("SUB_DB=a"), true, 0, "")
	look("a board below again", sub("SUB_DB=a"), false, 0, already)
	look("its variable", sub("SUB_DB=b"), true, 0, "")
	git("checkout", "-q", ".")
	put("sub/.jaira/tests-env", "export SUB_DB\n")
	git("commit", "-qam", "no name")
	look("no name of a variable", sub("SUB_DB=a"), true, 0, "is no name of a variable")
	look("at the top", r.run(0, count), true, 0, "")

	// Another worktree of the same repository on the same commit.
	other := filepath.Join(t.TempDir(), "other")
	git("worktree", "add", "-q", "--detach", other, "HEAD")
	c := r.run(0, count)
	c.Dir = other
	look("another worktree", c, false, 0, already)

	// A list counts without a board beside it, and beside the board's own.
	git("rm", "-rq", "--cached", ".jaira/tickets")
	put(".git/info/exclude", ".jaira/tickets\n")
	put(".jaira/tests-env", "SHOP_DB\nSHOP_KEY\n")
	git("add", ".")
	git("commit", "-qm", "a list and no tickets")
	listed := filepath.Join(t.TempDir(), "listed")
	git("worktree", "add", "-q", "--detach", listed, "HEAD")
	put(".jaira/tests-env", "SHOP_MAIN\n")
	at := func(env string) *exec.Cmd { c := with(r.run(0, count), env); c.Dir = listed; return c }
	look("a list without a board", at("SHOP_KEY=a"), true, 0, "")
	look("a list without a board again", at("SHOP_KEY=a"), false, 0, already)
	look("its own variable", at("SHOP_KEY=b"), true, 0, "")
	look("that of the main checkout", with(at("SHOP_KEY=a"), "SHOP_MAIN=b"), true, 0, "")
	git("checkout", "-q", ".")

	// One without a board of its own has that of the main checkout.
	git("rm", "-rq", "--cached", ".jaira")
	put(".git/info/exclude", ".jaira\n")
	git("commit", "-qm", "four")
	bare := filepath.Join(t.TempDir(), "bare")
	git("worktree", "add", "-q", "--detach", bare, "HEAD")
	in := func(env string) *exec.Cmd { c := with(r.run(0, count), env); c.Dir = bare; return c }
	look("the main checkout's board", in("SHOP_DB=a"), true, 0, "")
	look("the main checkout's board again", in("SHOP_DB=a"), false, 0, already)
	look("its variable there", in("SHOP_DB=b"), true, 0, "")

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
	c := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "one")
	c.Dir = r.repos[0]
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	// So light a kind that two would run side by side.
	if err := os.MkdirAll(filepath.Join(r.home, "queue"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.home, "queue", "loads.json"), []byte(`{"kinds":{"suite":{"cores":0.1,"mem_mb":10,"seconds":60}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	done := filepath.Join(t.TempDir(), "done")
	first := byName(r.run(0, "hold="+done))
	start(t, first)
	r.until(t, "the first runs", func(s queueState) bool { return len(s.Running) == 1 })
	second := byName(r.run(0, "exit7")) // would end with 7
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
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "one"}} {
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
		s, why := checkStand([]string{"bash", "checks.sh", "--config=checks.conf"})
		if s.key == "" {
			t.Fatalf("no key: %s", why)
		}
		return s.key
	}
	put := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(".git/info/exclude", "checks.*\n") // what git ignores is in no commit
	put("checks.sh", "one")
	put("checks.conf", "y")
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
		"script":  {func() { put("checks.sh", "two") }, func() { put("checks.sh", "one") }},
		"config":  {func() { put("checks.conf", "x") }, func() { put("checks.conf", "y") }},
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

// Only a plain command is kept, whose arguments stay in the tree or name a file.
func TestArgFilesStayInTheTree(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the paths are those of a POSIX system")
	}
	real := func(dir string) string {
		d, err := filepath.EvalSymlinks(dir)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	top, away := real(t.TempDir()), real(t.TempDir())
	for _, d := range []string{filepath.Join(top, ".git"), filepath.Join(top, "sub"), filepath.Join(top, "nested", ".git")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script := filepath.Join(away, "x.sh")
	if err := os.Symlink(away, filepath.Join(top, "link")); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"bash", "-c", "true"},
		{"bash", "-ec", "./check.sh"},
		{"x", "cd sub && cd ../../other && sh check.sh"},
		{"x", "cd;sh"},
		{"x", "$WT/check.sh"},
		{"x", "`cat where`"},
		{"x", "require('/x')"},
		{"sh", "/dev/zero"},
		{"sh", "args.sh", "@" + away + "/check.sh"},
		{"sh", "link/*.sh"},
		{"sh", "link"},
		{"sh", "nested"},
		{"sh", "sub/../../x/check.sh"},
		{"sh", away + "/*.sh"},
		{"env", "-C", away, "sh", "check.sh"},
		{"env", "PYTHONPATH=lib:" + away, "x"},
		{"make", "-C" + away},
		{"make", "-C../other"},
		{"npm", "--prefix=" + away, "test"},
		{"x", "~/check.sh"},
		{"go", "test", "../..."},
		{"go", "test", ".."},
		{"make", "-sC" + away, "test"},
		{"make", "-sC../other", "test"},
		{"make", "-sCnested", "test"},
		{"env", "MAKEFLAGS=-C" + away, "make"},
		{"node", "--import", "file://" + away + "/t.mjs", "ok.mjs"},
		{"sh", script},
		{script},
		{"../other/run"},
		{"nested/run"},
		{"sh", "nested/t.sh"},
		{"task", "-t", script},
		{"x", "--config=" + script},
		{"x", "OUT=/dev/null:" + away},
	} {
		if files, why := argFiles(top, top, args); why == "" {
			t.Errorf("%q is kept: %s", args, files)
		}
	}
	for _, args := range [][]string{
		{"go", "test", "-race", "-p", "2", "-run", "^(TestA|TestB.*)$", "./...", "./sub/..."},
		{"go", "-C", "sub", "test", "example.com/shop/...", "-coverprofile=cover.out"},
		{"task", "test:all", "URL=http://localhost:3000/x", "OUT=/dev/null"},
		{"npx", "playwright", "test", "sub/a.spec.ts"},
	} {
		if _, why := argFiles(top, top, args); why != "" {
			t.Errorf("%q is not kept: %s", args, why)
		}
	}
	// One in the tree that git may ignore counts with its content.
	for _, args := range [][]string{{"sh", "x.sh"}, {"./x.sh"}, {"x", "--with=x.sh"}, {"x", "-fx.sh"}} {
		was := ""
		for _, text := range []string{"exit 0", "exit 1"} {
			if err := os.WriteFile(filepath.Join(top, "x.sh"), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			files, why := argFiles(top, top, args)
			if files == was || why != "" {
				t.Errorf("%q with %q: %s, %s", args, text, files, why)
			}
			was = files
		}
	}
}
