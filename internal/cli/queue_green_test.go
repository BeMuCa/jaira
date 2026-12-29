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
	look("uncommitted again", r.run(0, count), true, 0, "not kept")
	git("commit", "-qam", "two")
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
	script := filepath.Join(bin, "checks.sh")
	key := func() string {
		t.Helper()
		s, why := checkStand([]string{"bash", script, "--config=" + script + ".conf"})
		if s.key == "" {
			t.Fatalf("no key: %s", why)
		}
		return s.key
	}
	is("checks.sh", "one")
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
		"script":  {func() { is("checks.sh", "two") }, func() { is("checks.sh", "one") }},
		"config":  {func() { is("checks.sh.conf", "x") }, func() { os.Remove(script + ".conf") }},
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

// What the arguments lead to is in the key, or nothing is kept.
func TestArgFilesStayInTheTree(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the lines are for a POSIX shell")
	}
	top, away := t.TempDir(), filepath.Join(t.TempDir(), "a b")
	for _, d := range []string{filepath.Join(top, ".git"), filepath.Join(top, "sub"), filepath.Join(top, "nested", ".git"), away} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	plain := filepath.Dir(away)
	script := filepath.Join(plain, "x.sh")
	if err := os.Symlink(plain, filepath.Join(top, "link")); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"bash", "-c", "cd " + plain + " && sh check.sh"},
		{"bash", "-c", "cd '" + away + "' && sh check.sh"},
		{"bash", "-c", "cd " + plain + "/a\\ b && sh check.sh"},
		{"bash", "-c", "cd ../" + filepath.Base(plain) + " ; cd .. && sh check.sh"},
		{"bash", "-c", "cd link && sh check.sh"},
		{"bash", "-c", "cd nested;sh check.sh"},
		{"bash", "-c", "cd $WT && sh check.sh"},
		{"bash", "-c", "cd `cat where` && sh check.sh"},
		{"bash", "-c", "cd && sh check.sh"},
		{"bash", "-c", "cd - ; sh check.sh"},
		{"bash", "-c", "cd ~ && sh check.sh"},
		{"bash", "-c", "for f in " + plain + "/*.sh; do sh f; done"},
		{"env", "-C", plain, "sh", "check.sh"},
		{"make", "-C" + plain},
		{"npm", "--prefix=" + plain, "test"},
		{"go", "test", "../..."},
	} {
		if files, why := argFiles(top, top, args); why == "" {
			t.Errorf("%q is kept: %s", args, files)
		}
	}
	for _, args := range [][]string{
		{"go", "test", "-race", "-run", "^(TestA|TestB)$", "./...", "./sub/..."},
		{"bash", "-c", "cd sub && go test ./... 2>/dev/null; exit $?"},
		{"go", "-C", "sub", "test", "example.com/shop/..."},
		{"task", "test", "URL=http://localhost:3000/x"},
	} {
		if _, why := argFiles(top, top, args); why != "" {
			t.Errorf("%q is not kept: %s", args, why)
		}
	}
	// A script counts with its content wherever it is named.
	for _, args := range [][]string{{"sh", script}, {"bash", "-c", "sh " + script + " && true"}, {"x", "--with=" + script}} {
		var was string
		for _, text := range []string{"", "exit 0", "exit 1"} {
			if text != "" {
				if err := os.WriteFile(script, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			files, why := argFiles(top, top, args)
			if files == was || why != "" {
				t.Errorf("%q with %q: %s, %s", args, text, files, why)
			}
			was = files
		}
		os.Remove(script)
	}
}
