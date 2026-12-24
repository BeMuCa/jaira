package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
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
	case "leavesgroup": // with its whole tree, as timeout(1) does
		c := exec.Command("bash", "-c", `set -m; "$0" "$1" & wait`, os.Args[0], "-test.run=^TestQueueHelperCommand$")
		c.Env = append(os.Environ(), "JAIRA_TEST_COMMAND=beat="+arg)
		signal.Ignore(os.Interrupt) // of the terminal's group: it is not in it
		_ = c.Run()
		os.Exit(0)
	case "answers0": // to Ctrl-C, with a child in a group of its own
		sigs := make(chan os.Signal, 1)
		signal.Notify(sigs, os.Interrupt)
		c := exec.Command("bash", "-c", `set -m; "$0" "$1" & wait`, os.Args[0], "-test.run=^TestQueueHelperCommand$")
		c.Env = append(os.Environ(), "JAIRA_TEST_COMMAND=beat="+arg)
		_ = c.Start()
		<-sigs
		os.Exit(0)
	case "leaves255": // a child running, and ends by itself
		c := exec.Command("bash", "-c", `set -m; "$0" "$1" & wait`, os.Args[0], "-test.run=^TestQueueHelperCommand$")
		c.Env = append(os.Environ(), "JAIRA_TEST_COMMAND=beat="+arg)
		_ = c.Start()
		time.Sleep(3 * time.Second)
		os.Exit(255)
	case "lastchild": // started on the stop, in a session or group of its own, and left alone
		sigs := make(chan os.Signal, 1)
		signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
		_ = os.WriteFile(arg, []byte("ready"), 0o644)
		<-sigs
		c := exec.Command("bash", "-c", `set -m; "$0" "$1" & exit 0`, os.Args[0], "-test.run=^TestQueueHelperCommand$")
		c.Env = append(os.Environ(), "JAIRA_TEST_COMMAND=beat="+arg)
		_ = c.Run()
		os.Exit(0)
	case "beat", "stubborn":
		if what == "stubborn" {
			signal.Ignore(syscall.SIGTERM)
		}
		for i := 0; i < 1200; i++ {
			_ = os.WriteFile(arg, []byte(fmt.Sprint(i)), 0o644)
			if _, err := os.Stat(arg + ".stop"); err == nil {
				break
			}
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

// atTerminal is c with a terminal as its input, made by script(1), and what a
// person types there. With leader the shell around it is replaced by it;
// otherwise the shell stays, so that its end is not that of the terminal.
func atTerminal(t *testing.T, c *exec.Cmd, leader bool) (*exec.Cmd, io.Writer) {
	t.Helper()
	line := "'" + strings.Join(c.Args, "' '") + "'"
	if leader {
		line = "exec " + line
	} else {
		line += "; sleep 60"
	}
	s := exec.Command("script", "-q", "/dev/null", "sh", "-c", line)
	if runtime.GOOS == "linux" {
		s = exec.Command("script", "-q", "-c", line, "/dev/null")
	}
	s.Dir, s.Env = c.Dir, c.Env
	keys, err := s.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	return s, keys
}

// Stopping the run ends what its command started, not only the command, also
// what has a group of its own, as timeout(1), setsid and a shell with job
// control give it.
func TestQueueStoppedRunLeavesNothingRunning(t *testing.T) {
	type stop struct {
		how, tree        string
		terminal, leader bool
	}
	stops := []stop{{"kill -9", "tree", false, false}}
	if runtime.GOOS != "windows" {
		stops = append(stops, stop{"SIGTERM", "tree", false, false})
		if _, err := exec.LookPath("bash"); err == nil {
			stops = append(stops, stop{"kill -9", "owngroup", false, false}, stop{"SIGTERM", "owngroup", false, false},
				stop{"SIGTERM", "lastchild", false, false}, stop{"kill -9", "lastchild", false, false})
			if _, err := exec.LookPath("script"); err == nil {
				stops = append(stops,
					stop{"kill -9", "tree", true, false}, stop{"SIGTERM", "tree", true, false},
					stop{"kill -9", "owngroup", true, true}, stop{"Ctrl-C", "owngroup", true, false},
					stop{"tab closed", "owngroup", true, false}, stop{"Ctrl-C", "answers0", true, false},
					stop{"Ctrl-C", "leavesgroup", true, false}, stop{"Ctrl-C", "lastchild", true, false},
					stop{"Ctrl-\\", "owngroup", true, false})
			}
		}
	}
	built := newQueueRig(t)
	for _, s := range stops {
		t.Run(fmt.Sprintf("%s %s terminal=%v leader=%v", s.how, s.tree, s.terminal, s.leader), func(t *testing.T) {
			t.Parallel()
			r := *built
			r.home = t.TempDir() // a line of its own
			beat := filepath.Join(t.TempDir(), "beat")
			read := func() string { b, _ := os.ReadFile(beat); return string(b) }
			c := r.run(0, s.tree+"="+beat)
			var keys io.Writer
			if s.terminal {
				c, keys = atTerminal(t, c, s.leader)
			}
			start(t, c)
			for i := 0; read() == ""; i++ {
				if i == 300 {
					t.Fatal("the command never worked")
				}
				time.Sleep(50 * time.Millisecond)
			}
			if s.terminal {
				time.Sleep(3 * time.Second) // the tree is read every second there
			}
			run, err := os.FindProcess(r.state(t).Running.PID)
			if err != nil {
				t.Fatal(err)
			}
			switch s.how {
			case "kill -9":
				err = run.Kill()
			case "SIGTERM":
				err = run.Signal(syscall.SIGTERM)
			case "Ctrl-C":
				_, err = io.WriteString(keys, "\x03")
			case "Ctrl-\\":
				_, err = io.WriteString(keys, "\x1c")
			case "tab closed":
				err = c.Process.Kill()
			}
			if err != nil {
				t.Fatal(err)
			}
			still := true
			for i := 0; still && i < 20; i++ {
				before := read()
				time.Sleep(500 * time.Millisecond)
				still = read() != before
			}
			if still {
				t.Error("the command's child still works ten seconds later")
			}
		})
	}
}

// What is left after a stop is asked to end with SIGTERM within two seconds,
// also what ignores the signal of the stop, and what a program cleans up with
// is left to it.
func TestQueueStoppedRunMayCleanUp(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil || runtime.GOOS == "windows" {
		t.Skip("needs bash and signals")
	}
	background := `(trap '' HUP; trap 'echo clean >"$0"; exit' TERM; echo >"$0.up"; while :; do sleep 0.1; done) & wait`
	handles := `trap 'echo >/dev/null' INT; trap 'echo clean >"$0"; exit' TERM; echo >"$0.up"; while :; do sleep 0.1; done`
	slow := `trap 'sleep 3 && echo clean >"$0"; exit' TERM; echo >"$0.up"; while :; do sleep 0.1; done`
	built := newQueueRig(t)
	for name, c := range map[string]struct {
		script, keys string
		sig          syscall.Signal
		within       time.Duration
	}{
		"background job, Ctrl-C":            {background, "\x03", 0, 4 * time.Second},
		"background job, Ctrl-\\":           {background, "\x1c", 0, 4 * time.Second},
		"background job, SIGINT":            {background, "", syscall.SIGINT, 4 * time.Second},
		"background job, SIGHUP":            {background, "", syscall.SIGHUP, 4 * time.Second},
		"one that goes on, SIGINT":          {handles, "", syscall.SIGINT, 4 * time.Second},
		"cleans up for 3 s, SIGTERM":        {slow, "", syscall.SIGTERM, 8 * time.Second},
		"cleans up for 3 s, SIGINT ignored": {slow, "", syscall.SIGINT, 8 * time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := *built
			r.home = t.TempDir()
			file := filepath.Join(t.TempDir(), "file")
			script := c.script
			if strings.HasPrefix(name, "cleans up for 3 s, SIGINT") {
				script = "trap '' INT; " + script
			}
			// In a file: atTerminal quotes with the quotes the script has.
			path := filepath.Join(t.TempDir(), "script")
			if err := os.WriteFile(path, []byte(strings.ReplaceAll(script, "$0", "$1")), 0o644); err != nil {
				t.Fatal(err)
			}
			run := exec.Command(r.bin, "queue", "run", "bash", path, file)
			run.Dir, run.Env = r.repos[0], append(os.Environ(), "JAIRA_HOME="+r.home)
			var keys io.Writer
			if c.keys != "" {
				if _, err := exec.LookPath("script"); err != nil {
					t.Skip("no script(1)")
				}
				run, keys = atTerminal(t, run, false)
			}
			start(t, run)
			for i := 0; ; i++ {
				if _, err := os.Stat(file + ".up"); err == nil {
					break
				}
				if i == 300 {
					t.Fatal("the command never worked")
				}
				time.Sleep(50 * time.Millisecond)
			}
			var err error
			if keys != nil {
				_, err = io.WriteString(keys, c.keys)
			} else {
				err = run.Process.Signal(c.sig)
			}
			if err != nil {
				t.Fatal(err)
			}
			at := time.Now()
			r.until(t, "the queue is free", func(s queueState) bool { return s.Running == nil })
			if took := time.Since(at); took > c.within {
				t.Errorf("it took %s", took)
			}
			if b, _ := os.ReadFile(file); string(b) != "clean\n" {
				t.Error("it was killed before it could clean up")
			}
		})
	}
}

// Ctrl-\ ends a run with 131 and without a stack dump of jaira's own, whether
// its command runs or it still waits.
func TestQueueQuit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no SIGQUIT there")
	}
	r := newQueueRig(t)
	quit := func(what string, ready func(queueState) bool, command ...string) {
		t.Helper()
		c := exec.Command(r.bin, append([]string{"queue", "run"}, command...)...)
		c.Dir, c.Env = r.repos[0], append(os.Environ(), "JAIRA_HOME="+r.home)
		var said bytes.Buffer
		c.Stderr = &said
		start(t, c)
		r.until(t, what, ready)
		time.Sleep(300 * time.Millisecond)
		_ = c.Process.Signal(syscall.SIGQUIT)
		_ = c.Wait()
		if c.ProcessState.ExitCode() != 131 || strings.Contains(said.String(), "goroutine") {
			t.Errorf("%s: %v, stderr %q", what, c.ProcessState, said.String())
		}
	}
	quit("running", func(s queueState) bool { return s.Running != nil }, "sleep", "60")
	quit("one that ignores it", func(s queueState) bool { return s.Running != nil }, "sh", "-c", "trap '' QUIT; sleep 60; exit 3")
	done := filepath.Join(t.TempDir(), "done")
	t.Cleanup(func() { _ = os.WriteFile(done, nil, 0o644) })
	start(t, r.run(0, "hold="+done))
	r.until(t, "the holder runs", func(s queueState) bool { return s.Running != nil })
	quit("waiting", func(s queueState) bool { return len(s.Waiting) == 1 }, "sleep", "60")
}

// Without a stop, what the command left running stays, whatever its exit code.
func TestQueueLeavesWhatTheCommandLeft(t *testing.T) {
	for _, needs := range []string{"bash", "script"} {
		if _, err := exec.LookPath(needs); err != nil || runtime.GOOS == "windows" {
			t.Skip("needs a terminal and job control")
		}
	}
	r := newQueueRig(t)
	beat := filepath.Join(t.TempDir(), "beat")
	t.Cleanup(func() { _ = os.WriteFile(beat+".stop", nil, 0o644); time.Sleep(300 * time.Millisecond) })
	c, _ := atTerminal(t, r.run(0, "leaves255="+beat), false)
	start(t, c)
	r.until(t, "the command runs", func(s queueState) bool { return s.Running != nil })
	r.until(t, "the command ended", func(s queueState) bool { return s.Running == nil })
	before, err := os.ReadFile(beat)
	time.Sleep(time.Second)
	after, _ := os.ReadFile(beat)
	if err != nil || string(before) == string(after) {
		t.Errorf("what the command left was stopped (%v)", err)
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
