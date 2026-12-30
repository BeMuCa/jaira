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
	"strconv"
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
	case "count", "countred", "dirty", "dirtyred", "stopsitself", "stopsatonce": // leave a line; dirty also a file in the repository
		f, _ := os.OpenFile(arg, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		fmt.Fprintln(f, what)
		f.Close()
		if strings.HasPrefix(what, "dirty") {
			_ = os.WriteFile("left.txt", nil, 0o644)
		}
		if strings.HasPrefix(what, "stops") { // stops the run it is in, and says all went well
			sigs := make(chan os.Signal, 1)
			signal.Notify(sigs, syscall.SIGTERM)
			pid, _ := strconv.Atoi(os.Getenv(queueEnv))
			run, _ := os.FindProcess(pid)
			_ = run.Signal(syscall.SIGTERM)
			if what == "stopsitself" {
				<-sigs
			}
		}
		if strings.HasSuffix(what, "red") {
			os.Exit(3)
		}
		os.Exit(0)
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
	case "stops0": // on SIGTERM, as if it had finished
		sigs := make(chan os.Signal, 1)
		signal.Notify(sigs, syscall.SIGTERM)
		_ = os.WriteFile(arg, nil, 0o644)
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
	case "oomscore": // its own, and that of a child
		own, _ := os.ReadFile("/proc/self/oom_score_adj")
		below, _ := exec.Command("cat", "/proc/self/oom_score_adj").Output()
		fmt.Print(strings.TrimSpace(string(own)), " ", strings.TrimSpace(string(below)))
		os.Exit(0)
	case "eat", "childeats": // so many MB
		if what == "childeats" { // and says itself that all went well
			c := exec.Command(os.Args[0], "-test.run=^TestQueueHelperCommand$")
			c.Env = append(os.Environ(), "JAIRA_TEST_COMMAND=eat="+arg)
			_ = c.Run()
			os.Exit(0)
		}
		mb, _ := strconv.Atoi(arg)
		held := make([]byte, mb<<20)
		for i := range held {
			held[i] = 1
		}
		fmt.Print("ate ", len(held)>>20)
		os.Exit(0)
	case "tmp", "tmpstays": // says its temporary folder and leaves something read-only in it
		dir := os.Getenv("TMPDIR")
		if err := os.MkdirAll(filepath.Join(dir, "ro"), 0o755); err != nil {
			os.Exit(8)
		}
		_ = os.WriteFile(filepath.Join(dir, "ro", "f"), nil, 0o444)
		_ = os.Chmod(filepath.Join(dir, "ro"), 0o500)
		_ = os.WriteFile(arg, []byte(dir), 0o644)
		if what == "tmpstays" {
			time.Sleep(time.Minute)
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
	r := &queueRig{bin: filepath.Join(t.TempDir(), "jaira")}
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
	r.ownLine(t)
	return r
}

// ownLine gives r a line of its own that t removes only once it is empty: a
// stopped run writes there after its command is gone, what it took and its own
// way out, and leaves the line last of all.
func (r *queueRig) ownLine(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	r.home = home
	t.Cleanup(func() {
		in := queueRig{bin: r.bin, home: home, repos: r.repos}
		for i := 0; i < 600; i++ {
			if s := in.state(t); len(s.Running)+len(s.Waiting) == 0 {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Errorf("still in the line 30 s after the end: %+v", in.state(t))
	})
}

// run is 'jaira queue run --as suite' of the helper command, in repository repo.
func (r *queueRig) run(repo int, command string, args ...string) *exec.Cmd {
	return r.small(repo, command, append([]string{"--as", "suite"}, args...)...)
}

// small is run without a kind.
func (r *queueRig) small(repo int, command string, args ...string) *exec.Cmd {
	args = append(append([]string{"queue", "run"}, args...), os.Args[0], "-test.run=^TestQueueHelperCommand$")
	c := exec.Command(r.bin, args...)
	c.Dir = r.repos[repo]
	c.Env = append(os.Environ(), "JAIRA_HOME="+r.home, "JAIRA_TEST_COMMAND="+command,
		"JAIRA_TEST_MACHINE=8 0 16000 15000")
	return c
}

type queueLoad struct {
	Cores   float64
	MemMB   int `json:"mem_mb"`
	Seconds int
}

type queueState struct {
	Running []struct {
		PID                         int
		CommandPID                  int `json:"command_pid"`
		Ticket, Repo, Command, Kind string
		Started                     time.Time `json:"started_at"`
		Expected                    queueLoad
	}
	Waiting []struct {
		PID, Place              int
		Ticket, Repo, Kind, Why string
	}
	Machine struct{ Cores int }
	Kinds   map[string]queueLoad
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
	if s := r.state(t); len(s.Running) != 0 || len(s.Waiting) != 0 {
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

// Out of memory, Linux ends the highest score first: that has to be the run,
// never the session that started it.
func TestQueueRunsDieBeforeSessions(t *testing.T) {
	b, err := os.ReadFile("/proc/self/oom_score_adj")
	if err != nil {
		t.Skip("Linux only")
	}
	var session, run, below int
	_, _ = fmt.Sscan(string(b), &session)
	r := newQueueRig(t)
	for name, c := range map[string]*exec.Cmd{"heavy": r.run(0, "oomscore"), "small": r.small(0, "oomscore")} {
		out, err := c.Output()
		if _, scan := fmt.Sscan(string(out), &run, &below); err != nil || scan != nil || run != below || run < 900 || run < session {
			t.Errorf("%s: the run and its child have %q (%v), this session %d", name, out, err, session)
		}
	}
}

func TestQueueEndsARunOverItsLimit(t *testing.T) {
	r := newQueueRig(t)
	shown := exec.Command(r.bin, "queue", "--json")
	shown.Env = append(os.Environ(), "JAIRA_HOME="+r.home)
	var machine struct {
		Memory struct {
			Limited bool `json:"runs_limited"`
		}
	}
	if out, err := shown.Output(); err != nil || json.Unmarshal(out, &machine) != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if !machine.Memory.Limited {
		t.Skip("no systemd for this person here")
	}
	// So that these short runs count: after a first one the plan stays assumed.
	_ = os.MkdirAll(filepath.Join(r.home, "queue"), 0o755)
	_ = os.WriteFile(filepath.Join(r.home, "queue", "loads.json"),
		[]byte(fmt.Sprintf(`{"repos": {%q: {"suite": {"cores": 0.1, "mem_mb": 10, "seconds": 1}}}}`, r.repos[0])), 0o600)
	for name, c := range map[string]struct {
		run  *exec.Cmd
		over bool
	}{
		"the usual limit is enough":     {r.run(0, "eat=50"), false},
		"over --memory":                 {r.run(0, "eat=400", "--memory", "150"), true},
		"a small run":                   {r.small(0, "eat=400", "--memory", "150"), true},
		"the child of one that exits 0": {r.run(0, "childeats=400", "--memory", "150"), true},
	} {
		var out, errOut bytes.Buffer
		c.run.Stdout, c.run.Stderr = &out, &errOut
		_ = c.run.Run()
		code, said := c.run.ProcessState.ExitCode(), errOut.String()
		if c.over && (code != 137 || !strings.Contains(said, "went over its limit of 150 MB")) || !c.over && (code != 0 || said != "" || out.String() != "ate 50") {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", name, code, out.String(), said)
		}
	}
	if s := r.state(t); s.Kinds["suite"].MemMB < 50 || s.Kinds["suite"].MemMB > 200 {
		t.Errorf("a run over its limit taught more than the limit: %+v", s.Kinds["suite"])
	}
}

// With a limit another program starts the command, and what cannot be started
// still ends as in a shell; so does one with arguments that look like flags.
func TestQueueSaysWhatCannotBeStarted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("scripts and formats are different there")
	}
	r := newQueueRig(t)
	dir := t.TempDir()
	for name, c := range map[string]struct {
		text string
		mode os.FileMode
		args []string
		code int
		out  string
	}{
		"no-interpreter": {"#!/no/such/interpreter\n", 0o755, nil, 127, ""},
		"no-format":      {"echo a shell read this\n", 0o755, nil, 126, ""},
		"not-executable": {"#!/bin/sh\necho ran\n", 0o644, nil, 126, ""},
		"flags":          {"#!/bin/sh\necho \"$@\"\n", 0o755, []string{"--help", "-x", "--", "a b"}, 0, "--help -x -- a b\n"},
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(c.text), c.mode); err != nil {
			t.Fatal(err)
		}
		for _, limited := range []bool{true, false} {
			run := exec.Command(r.bin, append([]string{"queue", "run", "--", "./" + name}, c.args...)...)
			run.Dir = dir
			run.Env = append(os.Environ(), "JAIRA_HOME="+r.home, "JAIRA_TEST_MACHINE=8 0 16000 12000")
			if !limited {
				run.Env = append(run.Env, "PATH=/nowhere") // no systemd-run
			}
			var out, errOut bytes.Buffer
			run.Stdout, run.Stderr = &out, &errOut
			_ = run.Run()
			if code := run.ProcessState.ExitCode(); code != c.code || out.String() != c.out || (code != 0) != strings.Contains(errOut.String(), "jaira queue: ") {
				t.Errorf("%s, limited %v: exit %d, stdout %q, stderr %q", name, limited, code, out.String(), errOut.String())
			}
		}
	}
}

// Six at once out of two repositories, each of a kind never measured: it is
// taken for most of the machine, so never two at a time.
func TestQueueRunsTheUnmeasuredOneAtATime(t *testing.T) {
	r := newQueueRig(t)
	token := filepath.Join(t.TempDir(), "running")
	var all []*exec.Cmd
	for i := 0; i < 6; i++ {
		c := r.run(i%2, "alone="+token, "--as", fmt.Sprint("kind", i))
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
			r.ownLine(t)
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
			run, err := os.FindProcess(r.state(t).Running[0].PID)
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
	// The second program starts after the stop, but is no cleanup of a script
	// that has not been asked to end yet. On a loaded machine SIGTERM may come
	// before it is ready to clean up.
	inTurn := `trap 'if [ ! -e "$0.two" ] || [ "$(cat "$0")" = second ]; then echo clean >"$0"; fi; exit' TERM
bash -c 'trap "exit 0" INT; echo >"$0.up"; while :; do sleep 0.1; done' x "$0"
bash -c 'trap "echo second >\"$0\"; exit" TERM; echo >"$0.two"; while :; do sleep 0.1; done' x "$0"`
	// The cleanup of one that ends by the signal of the stop itself, in a group
	// of its own as timeout(1) has it, has until the SIGTERM for all.
	ownGroup := `trap 'set -m; (trap "echo asked >\"$0\"; exit" TERM; sleep 0.4; echo clean >"$0") & wait; exit 1' INT; echo >"$0.up"; while :; do sleep 0.1; done`
	built := newQueueRig(t)
	for name, c := range map[string]struct {
		script, keys string
		sig          syscall.Signal
	}{
		"background job, Ctrl-C":            {background, "\x03", 0},
		"background job, Ctrl-\\":           {background, "\x1c", 0},
		"background job, SIGINT":            {background, "", syscall.SIGINT},
		"background job, SIGHUP":            {background, "", syscall.SIGHUP},
		"one that goes on, SIGINT":          {handles, "", syscall.SIGINT},
		"two programs in turn, SIGINT":      {inTurn, "", syscall.SIGINT},
		"cleans up in its own group":        {ownGroup, "", syscall.SIGINT},
		"cleans up for 3 s, SIGTERM":        {slow, "", syscall.SIGTERM},
		"cleans up for 3 s, SIGINT ignored": {slow, "", syscall.SIGINT},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := *built
			r.ownLine(t)
			file := filepath.Join(t.TempDir(), "file")
			script := c.script
			if strings.HasPrefix(name, "cleans up for 3 s, SIGINT") {
				script = "trap '' INT; " + script
			}
			// In a file: atTerminal quotes with the quotes the script has.
			path := filepath.Join(t.TempDir(), "script")
			script = strings.ReplaceAll(script, "$0", "$1")
			// Its loops end with this process, should that be killed.
			script = strings.ReplaceAll(script, "while :;", fmt.Sprintf("while kill -0 %d 2>/dev/null;", os.Getpid()))
			if err := os.WriteFile(path, []byte(script), 0o644); err != nil {
				t.Fatal(err)
			}
			run := exec.Command(r.bin, "queue", "run", "bash", path, file)
			run.Dir, run.Env = r.repos[0], append(os.Environ(), "JAIRA_HOME="+r.home, "JAIRA_TEST_MACHINE=8 0 16000 15000")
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
			r.until(t, "the queue is free", func(s queueState) bool { return len(s.Running) == 0 })
			// Well before the ten seconds, with room for a loaded machine. One
			// that cleans up for long shows by its file that it was not killed.
			if took := time.Since(at); took > 8*time.Second && c.script != slow {
				t.Errorf("it took %s", took)
			}
			b, _ := os.ReadFile(file)
			if f, err := os.Stat(file); err == nil && string(b) == "asked\n" && f.ModTime().Sub(at) > time.Second {
				return // a loaded machine: it was not done when SIGTERM was due
			}
			if string(b) != "clean\n" {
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
		c := exec.Command(r.bin, append([]string{"queue", "run", "--as", "suite"}, command...)...)
		c.Dir, c.Env = r.repos[0], append(os.Environ(), "JAIRA_HOME="+r.home, "JAIRA_TEST_MACHINE=8 0 16000 15000")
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
	quit("running", func(s queueState) bool { return len(s.Running) > 0 }, "sleep", "60")
	quit("one that ignores it", func(s queueState) bool { return len(s.Running) > 0 }, "sh", "-c", "trap '' QUIT; sleep 60; exit 3")
	done := filepath.Join(t.TempDir(), "done")
	t.Cleanup(func() { _ = os.WriteFile(done, nil, 0o644) })
	start(t, r.run(0, "hold="+done))
	r.until(t, "the holder runs", func(s queueState) bool { return len(s.Running) > 0 })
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
	r.until(t, "the command runs", func(s queueState) bool { return len(s.Running) > 0 })
	r.until(t, "the command ended", func(s queueState) bool { return len(s.Running) == 0 })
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
	if s := r.state(t); len(s.Running) == 0 || s.Running[0].Ticket != "AB12CD" {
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
	r.until(t, "the holder runs", func(s queueState) bool { return len(s.Running) > 0 })
	dies := r.run(1, "hold="+done, "--ticket", "DEAD00")
	start(t, dies)
	r.until(t, "one waits", func(s queueState) bool { return len(s.Waiting) == 1 })
	next := r.run(1, "hold="+done, "--ticket", "EF34GH")
	var said bytes.Buffer
	next.Stderr = &said
	start(t, next)

	s := r.until(t, "two wait", func(s queueState) bool { return len(s.Waiting) == 2 })
	if s.Running[0].Ticket != "AB12CD" || filepath.Base(s.Running[0].Repo) != "shop0" || s.Running[0].PID != holder.Process.Pid ||
		time.Since(s.Running[0].Started) > time.Minute || s.Running[0].Command == "" {
		t.Errorf("running: %+v", s.Running[0])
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
	s = r.until(t, "the next one runs", func(s queueState) bool { return len(s.Running) > 0 && s.Running[0].Ticket == "EF34GH" })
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

// A small run goes past a heavy one and the line behind it, and a heavy one
// inside a small one stands in line all the same.
func TestQueueSmallRunsPassTheHeavyOnes(t *testing.T) {
	r := newQueueRig(t)
	done := filepath.Join(t.TempDir(), "done")
	t.Cleanup(func() { _ = os.WriteFile(done, nil, 0o644) })
	start(t, r.run(0, "hold="+done, "--as", "video"))
	r.until(t, "the video runs", func(s queueState) bool { return len(s.Running) == 1 })
	second := r.run(1, "hold="+done, "--as", "video")
	start(t, second)
	s := r.until(t, "the second one waits", func(s queueState) bool { return len(s.Waiting) == 1 && s.Waiting[0].Why != "" })
	if w := s.Waiting[0]; w.Kind != "video" || w.Place != 2 || s.Running[0].Expected.Cores <= 0 || s.Machine.Cores < 1 {
		t.Errorf("%+v", s)
	}
	small := r.small(1, "exit7")
	small.Stdin = strings.NewReader("input")
	if _ = small.Run(); small.ProcessState.ExitCode() != 7 {
		t.Errorf("the small one: %v", small.ProcessState)
	}
	if s := r.state(t); len(s.Running) != 1 || len(s.Waiting) != 1 {
		t.Errorf("the small one waited for the heavy ones: %+v", s)
	}
	_ = os.WriteFile(done, nil, 0o644)
	if err := second.Wait(); err != nil {
		t.Error(err)
	}
	if k := r.state(t).Kinds["video"]; k.Seconds < 1 {
		t.Errorf("the video was not measured: %+v", k)
	}
}

// One that waits for much longer than its kind takes says so, once, and how to
// go without the queue; one never measured has nothing to compare with.
func TestQueueWarnsOfALongWait(t *testing.T) {
	r := newQueueRig(t)
	dir := filepath.Join(r.home, "queue")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	loads := `{"kinds": {"video": {"cores": 6, "mem_mb": 100, "seconds": 100}, "build": {"cores": 6, "mem_mb": 100, "seconds": 1}}}`
	if err := os.WriteFile(filepath.Join(dir, "loads.json"), []byte(loads), 0o644); err != nil {
		t.Fatal(err)
	}
	done := filepath.Join(t.TempDir(), "done")
	t.Cleanup(func() { _ = os.WriteFile(done, nil, 0o644) })
	start(t, r.run(0, "hold="+done, "--as", "video"))
	r.until(t, "the video runs", func(s queueState) bool { return len(s.Running) == 1 })
	var said [2]bytes.Buffer
	var waits [2]*exec.Cmd
	for i, kind := range []string{"build", "unknown"} {
		waits[i] = r.run(0, "hold="+done, "--as", kind)
		waits[i].Stderr = &said[i]
		start(t, waits[i])
		r.until(t, kind+" waits", func(s queueState) bool { return len(s.Waiting) == i+1 })
	}
	time.Sleep(5 * time.Second) // more than three times the second a build takes
	_ = os.WriteFile(done, nil, 0o644)
	for i, want := range []int{1, 0} {
		if err := waits[i].Wait(); err != nil {
			t.Error(err)
		}
		text := said[i].String()
		if strings.Count(text, "a run of kind build takes about 1s; ") != want || strings.Count(text, "without 'jaira queue run'") != want {
			t.Errorf("run %d said %q", i, text)
		}
	}
}

// A run that was stopped is no measurement, even when its command exits 0.
func TestQueueDoesNotLearnFromAStoppedRun(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no SIGTERM there")
	}
	r := newQueueRig(t)
	ready := filepath.Join(t.TempDir(), "ready")
	c := r.run(0, "stops0="+ready)
	start(t, c)
	for i := 0; ; i++ {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if i == 600 {
			t.Fatal("the command never started")
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := c.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := c.Wait(); err != nil {
		t.Errorf("the command exits 0, the run says %v", err)
	}
	if k, learned := r.state(t).Kinds["suite"]; learned {
		t.Errorf("learned from a stopped run: %+v", k)
	}
}

// What was started as small and was heavy stands in line the next time, and
// says why. On a machine of 8 MB everything is heavy.
func TestQueueRemembersAHeavyRunCalledSmall(t *testing.T) {
	r := newQueueRig(t)
	for i, want := range []bool{false, true} {
		c := r.small(0, "exit7")
		c.Env = append(c.Env, "JAIRA_TEST_MACHINE=8 0 8 8")
		var said bytes.Buffer
		c.Stderr = &said
		_ = c.Run()
		if got := strings.Contains(said.String(), "queued as a heavy run: this command took "); got != want {
			t.Errorf("run %d said %q", i, said.String())
		}
	}
}

func TestQueueRefusesAKindThatIsNoWord(t *testing.T) {
	r := newQueueRig(t)
	for _, kind := range []string{"", "two words", "../x", "-x"} {
		c := r.small(0, "exit7", "--as="+kind)
		if _ = c.Run(); c.ProcessState.ExitCode() != ExitUsage {
			t.Errorf("--as=%q exits %d, want %d", kind, c.ProcessState.ExitCode(), ExitUsage)
		}
	}
}
