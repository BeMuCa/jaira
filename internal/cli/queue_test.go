package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The command the queue tests run: this test binary, told by a variable what
// to do, because no other program is the same on all three platforms.
func TestQueueHelperCommand(t *testing.T) {
	what, arg, _ := strings.Cut(os.Getenv("JAIRA_TEST_COMMAND"), "=")
	switch what {
	case "":
		t.Skip("only as the command of another test")
	case "exit7":
		in := make([]byte, 5)
		_, _ = os.Stdin.Read(in)
		fmt.Fprintf(os.Stdout, "out %s\n", in)
		fmt.Fprint(os.Stderr, "err\n")
		os.Exit(7)
	case "hold": // until the file is there
		for i := 0; i < 1200; i++ {
			if _, err := os.Stat(arg); err == nil {
				os.Exit(0)
			}
			time.Sleep(50 * time.Millisecond)
		}
		os.Exit(1)
	case "alone": // exit 9 when another one runs at the same time
		if err := os.Mkdir(arg, 0o755); err != nil {
			os.Exit(9)
		}
		time.Sleep(150 * time.Millisecond)
		os.Remove(arg)
		os.Exit(0)
	case "nested":
		c := exec.Command(arg, "queue", "run", os.Args[0], "-test.run=^TestQueueHelperCommand$")
		c.Env = append(os.Environ(), "JAIRA_TEST_COMMAND=exit7")
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		_ = c.Run()
		os.Exit(c.ProcessState.ExitCode())
	case "tree": // a command whose child does the work, as 'task test' has it
		c := exec.Command(os.Args[0], "-test.run=^TestQueueHelperCommand$")
		c.Env = append(os.Environ(), "JAIRA_TEST_COMMAND=beat="+arg)
		_ = c.Run()
		os.Exit(0)
	case "owngroup":
		c := exec.Command("bash", "-c", `set -m; "$0" "$1" & wait`, os.Args[0], "-test.run=^TestQueueHelperCommand$")
		c.Env = append(os.Environ(), "JAIRA_TEST_COMMAND=tree="+arg)
		_ = c.Run()
		os.Exit(0)
	case "beat", "stubborn":
		if what == "stubborn" {
			signal.Ignore(syscall.SIGTERM)
		}
		for i := 0; i < 1200; i++ {
			_ = os.WriteFile(arg, []byte(fmt.Sprint(i)), 0o644)
			time.Sleep(50 * time.Millisecond)
		}
		os.Exit(0)
	case "nice":
		out, _ := exec.Command("ps", "-o", "ni=", "-p", fmt.Sprint(os.Getpid())).Output()
		fmt.Print(strings.TrimSpace(string(out)))
		os.Exit(0)
	}
}

type queueRig struct {
	bin, home string
	repos     [2]string
}

func newQueueRig(t *testing.T) *queueRig {
	t.Helper()
	r := &queueRig{bin: filepath.Join(t.TempDir(), "jaira"), home: t.TempDir()}
	if runtime.GOOS == "windows" {
		r.bin += ".exe"
	}
	//wintrap:ok the .exe suffix is on bin already, from the line above
	if out, err := exec.Command("go", "build", "-o", r.bin, "github.com/BeMuCa/jaira/cmd/jaira").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for i := range r.repos {
		r.repos[i] = filepath.Join(t.TempDir(), fmt.Sprintf("shop%d", i))
		if out, err := exec.Command("git", "init", "-q", r.repos[i]).CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	return r
}

// run is 'jaira queue run' of the helper command, in repository repo.
func (r *queueRig) run(repo int, command string, args ...string) *exec.Cmd {
	args = append(append([]string{"queue", "run"}, args...), os.Args[0], "-test.run=^TestQueueHelperCommand$")
	c := exec.Command(r.bin, args...)
	c.Dir = r.repos[repo]
	c.Env = append(os.Environ(), "JAIRA_HOME="+r.home, "JAIRA_TEST_COMMAND="+command)
	return c
}

type queueState struct {
	Running *struct {
		PID                   int
		Ticket, Repo, Command string
		Started               time.Time `json:"started_at"`
	}
	Waiting []struct {
		PID          int
		Ticket, Repo string
	}
}

func (r *queueRig) state(t *testing.T) (s queueState) {
	t.Helper()
	c := exec.Command(r.bin, "queue", "--json")
	c.Dir = r.repos[0]
	c.Env = append(os.Environ(), "JAIRA_HOME="+r.home)
	out, err := c.Output()
	if err != nil {
		t.Fatalf("jaira queue --json: %v", err)
	}
	if err := json.Unmarshal(out, &s); err != nil {
		t.Fatalf("%v in %s", err, out)
	}
	return s
}

func (r *queueRig) until(t *testing.T, what string, ok func(queueState) bool) queueState {
	t.Helper()
	for i := 0; i < 300; i++ {
		if s := r.state(t); ok(s) {
			return s
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("not within 15 s: %s; %+v", what, r.state(t))
	return queueState{}
}

func start(t *testing.T, c *exec.Cmd) {
	t.Helper()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
}

func TestQueueRunIsTransparent(t *testing.T) {
	r := newQueueRig(t)
	for name, c := range map[string]*exec.Cmd{
		"alone":             r.run(0, "exit7"),
		"after --":          r.run(0, "exit7", "--"),
		"inside a run":      r.run(0, "nested="+r.bin),
		"a stale variable":  r.run(0, "exit7"),
		"outside any board": r.run(1, "exit7", "--ticket", "ab12cd"),
	} {
		var out, errOut bytes.Buffer
		c.Stdin, c.Stdout, c.Stderr = strings.NewReader("input"), &out, &errOut
		if name == "a stale variable" {
			c.Env = append(c.Env, "JAIRA_QUEUE_PID=1")
		}
		want := "out input\n"
		if name == "inside a run" {
			want = "out \x00\x00\x00\x00\x00\n" // the nested one is given no input
		}
		_ = c.Run()
		if code := c.ProcessState.ExitCode(); code != 7 || out.String() != want || errOut.String() != "err\n" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", name, code, out.String(), errOut.String())
		}
	}
	missing := exec.Command(r.bin, "queue", "run", "no-such-command-dprt1v")
	missing.Env = append(os.Environ(), "JAIRA_HOME="+r.home)
	if _ = missing.Run(); missing.ProcessState.ExitCode() != 127 {
		t.Errorf("a missing command exits %d, want 127", missing.ProcessState.ExitCode())
	}
	if s := r.state(t); s.Running != nil || len(s.Waiting) != 0 {
		t.Errorf("the queue is not free afterwards: %+v", s)
	}
}

func TestQueueRunsAtLowPriority(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("ps shows no priority class")
	}
	if _, err := exec.LookPath("ps"); err != nil {
		t.Skip("no ps here")
	}
	out, err := newQueueRig(t).run(0, "nice").Output()
	var ni int
	if _, scan := fmt.Sscan(string(out), &ni); err != nil || scan != nil || ni < 10 {
		t.Errorf("the command runs at nice %q (%v), want 10 or more", out, err)
	}
}

// Six at once out of two repositories: never two commands at a time.
func TestQueueRunsOneAtATimeOverAllRepositories(t *testing.T) {
	r := newQueueRig(t)
	token := filepath.Join(t.TempDir(), "running")
	var all []*exec.Cmd
	for i := 0; i < 6; i++ {
		c := r.run(i%2, "alone="+token)
		start(t, c)
		all = append(all, c)
	}
	for i, c := range all {
		if err := c.Wait(); err != nil {
			t.Errorf("command %d: %v (exit 9: another one ran beside it)", i, err)
		}
	}
}

// atTerminal is c with a terminal as its input, made by script(1). The shell
// around it stays, or the end of the terminal would stop the command as well.
func atTerminal(t *testing.T, c *exec.Cmd) *exec.Cmd {
	t.Helper()
	line := "'" + strings.Join(c.Args, "' '") + "'; sleep 60"
	s := exec.Command("script", "-q", "/dev/null", "sh", "-c", line)
	if runtime.GOOS == "linux" {
		s = exec.Command("script", "-q", "-c", line, "/dev/null")
	}
	s.Dir, s.Env = c.Dir, c.Env
	if _, err := s.StdinPipe(); err != nil { // open until the test ends
		t.Fatal(err)
	}
	return s
}

// Stopping the run ends what its command started, not only the command.
func TestQueueStoppedRunLeavesNothingRunning(t *testing.T) {
	r := newQueueRig(t)
	type stop struct {
		sig      os.Signal
		tree     string
		terminal bool
	}
	stops := map[string]stop{"kill -9": {os.Kill, "tree", false}}
	if runtime.GOOS != "windows" {
		stops["SIGTERM"] = stop{syscall.SIGTERM, "tree", false}
		// As timeout(1), setsid and a shell with job control do it.
		if _, err := exec.LookPath("bash"); err == nil {
			stops["kill -9, a group of its own"] = stop{os.Kill, "owngroup", false}
			stops["SIGTERM, a group of its own"] = stop{syscall.SIGTERM, "owngroup", false}
		}
		if _, err := exec.LookPath("script"); err == nil {
			stops["kill -9 at a terminal"] = stop{os.Kill, "tree", true}
			stops["SIGTERM at a terminal"] = stop{syscall.SIGTERM, "tree", true}
		}
	}
	for name, s := range stops {
		beat := filepath.Join(t.TempDir(), "beat")
		read := func() string { b, _ := os.ReadFile(beat); return string(b) }
		c := r.run(0, s.tree+"="+beat)
		if s.terminal {
			c = atTerminal(t, c)
		}
		start(t, c)
		for i := 0; read() == ""; i++ {
			if i == 300 {
				t.Fatalf("%s: the command never worked", name)
			}
			time.Sleep(50 * time.Millisecond)
		}
		run := c.Process
		if s.terminal {
			run, _ = os.FindProcess(r.state(t).Running.PID)
		}
		if err := run.Signal(s.sig); err != nil {
			t.Fatal(err)
		}
		if !s.terminal {
			_ = c.Wait()
		}
		still := true
		for i := 0; still && i < 20; i++ {
			before := read()
			time.Sleep(500 * time.Millisecond)
			still = read() != before
		}
		if still {
			t.Errorf("%s: the command's child still works ten seconds later", name)
		}
	}
}

// A command that does not end on SIGTERM keeps the turn after a kill -9 of
// 'queue run' until it is gone, so the next one never runs beside it, and both
// the state and the one waiting say so.
func TestQueueTurnLastsUntilTheKilledRunIsGone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the job object ends it at once there")
	}
	r := newQueueRig(t)
	beat := filepath.Join(t.TempDir(), "beat")
	c := r.run(0, "stubborn="+beat, "--ticket", "ab12cd")
	start(t, c)
	for i := 0; ; i++ {
		if _, err := os.Stat(beat); err == nil {
			break
		}
		if i == 300 {
			t.Fatal("the command never worked")
		}
		time.Sleep(50 * time.Millisecond)
	}
	_ = c.Process.Kill()
	_ = c.Wait()
	if s := r.state(t); s.Running == nil || s.Running.Ticket != "AB12CD" {
		t.Errorf("the killed run holds the turn, and the state says %+v", s)
	}
	next := r.run(1, "exit7")
	var said bytes.Buffer
	next.Stdin, next.Stderr = strings.NewReader("input"), &said
	_ = next.Run()
	at := time.Now()
	if next.ProcessState.ExitCode() != 7 {
		t.Fatalf("the next one: %v", next.ProcessState)
	}
	if !strings.Contains(said.String(), "waiting, 1 ahead; first AB12CD") {
		t.Errorf("the next one said %q", said.String())
	}
	time.Sleep(300 * time.Millisecond)
	if st, err := os.Stat(beat); err != nil || st.ModTime().After(at) {
		t.Errorf("the killed run still works after the next one has run (%v)", err)
	}
}

// The state names everybody with ticket and repository, and a killed process,
// waiting or running, is out of the line without anybody clearing up.
func TestQueueShowsTheLineAndForgetsTheDead(t *testing.T) {
	r := newQueueRig(t)
	done := filepath.Join(t.TempDir(), "done")
	t.Cleanup(func() { _ = os.WriteFile(done, nil, 0o644) }) // ends the orphan too
	holder := r.run(0, "hold="+done, "--ticket", "ab12cd")
	start(t, holder)
	r.until(t, "the holder runs", func(s queueState) bool { return s.Running != nil })
	dies := r.run(1, "hold="+done, "--ticket", "DEAD00")
	start(t, dies)
	r.until(t, "one waits", func(s queueState) bool { return len(s.Waiting) == 1 })
	next := r.run(1, "hold="+done, "--ticket", "EF34GH")
	var said bytes.Buffer
	next.Stderr = &said
	start(t, next)

	s := r.until(t, "two wait", func(s queueState) bool { return len(s.Waiting) == 2 })
	if s.Running.Ticket != "AB12CD" || filepath.Base(s.Running.Repo) != "shop0" || s.Running.PID != holder.Process.Pid ||
		time.Since(s.Running.Started) > time.Minute || s.Running.Command == "" {
		t.Errorf("running: %+v", *s.Running)
	}
	if s.Waiting[0].Ticket != "DEAD00" || s.Waiting[1].Ticket != "EF34GH" || filepath.Base(s.Waiting[1].Repo) != "shop1" {
		t.Errorf("waiting: %+v", s.Waiting)
	}
	text := exec.Command(r.bin, "queue")
	text.Env = append(os.Environ(), "JAIRA_HOME="+r.home)
	if out, err := text.Output(); err != nil || !strings.Contains(string(out), "running  since ") ||
		!strings.Contains(string(out), "EF34GH in shop1") {
		t.Errorf("jaira queue: %v\n%s", err, out)
	}

	_ = dies.Process.Kill()
	_ = dies.Wait()
	_ = holder.Process.Kill()
	_ = holder.Wait()
	s = r.until(t, "the next one runs", func(s queueState) bool { return s.Running != nil && s.Running.Ticket == "EF34GH" })
	if len(s.Waiting) != 0 {
		t.Errorf("still waiting: %+v", s.Waiting)
	}
	_ = os.WriteFile(done, nil, 0o644)
	if err := next.Wait(); err != nil {
		t.Error(err)
	}
	if !strings.Contains(said.String(), "waiting, 2 ahead; first AB12CD in shop0") {
		t.Errorf("the one waiting said %q", said.String())
	}
}
