//go:build !windows

package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode"

	"github.com/BeMuCa/jaira/core/queue"
)

// A person presses Ctrl-Z on a run, waiting or running, and forgets it: the
// others go on, and it does when it is woken.
func TestQueueGoesPastASuspendedRun(t *testing.T) {
	r := newQueueRig(t)
	go1, go2 := filepath.Join(t.TempDir(), "go"), filepath.Join(t.TempDir(), "go")
	first := r.run(0, "hold="+go1)
	start(t, first)
	r.until(t, "the first one runs", func(s queueState) bool { return len(s.Running) == 1 })
	asleep := r.run(0, "hold="+go2)
	start(t, asleep)
	r.until(t, "the second one waits", func(s queueState) bool { return len(s.Waiting) == 1 })
	last := r.run(1, "exit7")
	start(t, last)
	r.until(t, "the third one waits behind it", func(s queueState) bool {
		return len(s.Waiting) == 2 && strings.Contains(s.Waiting[1].Why, "its turn comes after")
	})
	_ = asleep.Process.Signal(syscall.SIGSTOP)
	s := r.until(t, "the second one is shown as suspended", func(s queueState) bool {
		return len(s.Waiting) == 2 && strings.Contains(s.Waiting[0].Why, "suspended")
	})
	if s.Waiting[1].Place != 2 { // behind the one that runs
		t.Errorf("place %d behind a run and a suspended one, want 2", s.Waiting[1].Place)
	}
	_ = os.WriteFile(go1, nil, 0o644)
	if err := first.Wait(); err != nil {
		t.Error(err)
	}
	_ = last.Wait()
	if code := last.ProcessState.ExitCode(); code != 7 {
		t.Errorf("the one behind the suspended one ended with %d, want its own 7", code)
	}
	_ = asleep.Process.Signal(syscall.SIGCONT)
	s = r.until(t, "the woken one runs", func(s queueState) bool { return len(s.Running) == 1 && s.Running[0].CommandPID != 0 })

	// While it runs its command has to be stopped too, or it works on.
	_ = asleep.Process.Signal(syscall.SIGSTOP)
	after := r.run(1, "exit7")
	start(t, after)
	r.until(t, "one stopped without its command is waited for", func(s queueState) bool {
		return len(s.Waiting) == 1 && strings.Contains(s.Waiting[0].Why, "cores")
	})
	_ = syscall.Kill(-s.Running[0].CommandPID, syscall.SIGSTOP)
	_ = after.Wait()
	if code := after.ProcessState.ExitCode(); code != 7 {
		t.Errorf("beside a suspended one that runs: exit %d, want 7", code)
	}
	// Its command goes on and ends, and nobody is there to notice.
	_ = os.WriteFile(go2, nil, 0o644)
	_ = syscall.Kill(-s.Running[0].CommandPID, syscall.SIGCONT)
	after = r.run(1, "exit7")
	start(t, after)
	_ = after.Wait()
	if code := after.ProcessState.ExitCode(); code != 7 {
		t.Errorf("beside a suspended one whose command has ended: exit %d, want 7", code)
	}
	_ = asleep.Process.Signal(syscall.SIGCONT)
	if err := asleep.Wait(); err != nil {
		t.Error(err)
	}
}

// Ctrl-Z reaches the group of the terminal only. What the command has put into
// one of its own works on, with a parent in the tree or without.
func TestQueueWaitsForThePartThatWorksOn(t *testing.T) {
	r := newQueueRig(t)
	for name, script := range map[string]string{
		"in the tree": `set -m; while :; do sleep 0.2; done & wait`,
		"an orphan":   `set -m; (while :; do sleep 0.2; done &); set +m; while :; do sleep 0.2; done`,
	} {
		first := r.run(0, "")
		first.Args = []string{r.bin, "queue", "run", "--as", "suite", "bash", "-c", script}
		start(t, first)
		s := r.until(t, name+": it runs", func(s queueState) bool { return len(s.Running) == 1 && s.Running[0].CommandPID != 0 })
		time.Sleep(500 * time.Millisecond) // until bash has started it
		_ = first.Process.Signal(syscall.SIGSTOP)
		_ = syscall.Kill(-s.Running[0].CommandPID, syscall.SIGSTOP)
		after := r.run(1, "exit7")
		start(t, after)
		r.until(t, name+": the next one waits for it", func(s queueState) bool {
			return len(s.Waiting) == 1 && strings.Contains(s.Waiting[0].Why, "cores")
		})
		_ = syscall.Kill(-s.Running[0].CommandPID, syscall.SIGCONT)
		_ = first.Process.Signal(syscall.SIGCONT)
		_ = first.Process.Signal(syscall.SIGTERM)
		_ = first.Wait()
		_ = after.Wait()
		if code := after.ProcessState.ExitCode(); code != 7 {
			t.Errorf("%s: the next one ended with %d, want 7", name, code)
		}
	}
}

// A helper that has a session of its own and waits there is no work.
func TestQueueGoesPastAStoppedRunWithAHelper(t *testing.T) {
	if _, err := exec.LookPath("setsid"); err != nil {
		t.Skip("no setsid here")
	}
	r := newQueueRig(t)
	first := r.run(0, "")
	first.Args = []string{r.bin, "queue", "run", "--as", "suite", "bash", "-c", "setsid sleep 60 & while :; do sleep 0.2; done"}
	start(t, first)
	s := r.until(t, "it runs", func(s queueState) bool { return len(s.Running) == 1 && s.Running[0].CommandPID != 0 })
	time.Sleep(500 * time.Millisecond) // until bash has started it
	_ = first.Process.Signal(syscall.SIGSTOP)
	_ = syscall.Kill(-s.Running[0].CommandPID, syscall.SIGSTOP)
	after := r.run(1, "exit7")
	start(t, after)
	ended := make(chan struct{})
	go func() { _ = after.Wait(); close(ended) }()
	select {
	case <-ended:
		if code := after.ProcessState.ExitCode(); code != 7 {
			t.Errorf("the next one ended with %d, want 7", code)
		}
	case <-time.After(20 * time.Second):
		t.Error("the next one waits for a helper that sleeps")
	}
	_ = syscall.Kill(-s.Running[0].CommandPID, syscall.SIGCONT)
	_ = first.Process.Signal(syscall.SIGCONT)
	_ = first.Process.Signal(syscall.SIGTERM)
	_ = first.Wait()
	<-ended
}

// What systemd-run does when it works in the probe and then not is the queue's
// failure and not the command's; the command's own 1 stays a 1. Whoever asked
// for a limit hears it when there is none.
func TestQueueTellsWhenThereIsNoLimit(t *testing.T) {
	r := newQueueRig(t)
	bin := t.TempDir()
	fake := func(body string) {
		if err := os.WriteFile(filepath.Join(bin, "systemd-run"), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	const probe = `case " $* " in *" --collect "*) printf '1000\n/sys/fs/cgroup/none/x.scope\n'; exit;; esac` + "\n"
	const works = probe + `while [ "$1" != -- ]; do shift; done; shift; exec "$@"`
	const noEffect = "--memory 50 has no effect"
	for name, c := range map[string]struct {
		systemd string
		args    []string
		code    int
		said    string // "": nothing
	}{
		"systemd-run fails":           {probe + "exit 1", []string{"sh", "-c", "exit 0"}, 125, "memory limit"},
		"systemd-run fails otherwise": {probe + "exit 3", []string{"--memory", "50", "true"}, 125, "memory limit"},
		"the command fails":           {works, []string{"sh", "-c", "exit 1"}, 1, ""},
		"it cannot be started":        {works, []string{"/dev/null"}, 126, "/dev/null"},
		"no limit, --memory":          {"exit 1", []string{"--memory", "50", "true"}, 0, noEffect},
		"no limit, --as --memory":     {"exit 1", []string{"--as", "suite", "--memory", "50", "true"}, 0, noEffect},
		"no limit, nobody asked":      {"exit 1", []string{"true"}, 0, ""},
		"a limit":                     {works, []string{"--memory", "50", "true"}, 0, ""},
		"inside another":              {works, []string{r.bin, "queue", "run", "--memory", "50", "true"}, 0, noEffect},
		"no such folder":              {works, []string{"true"}, 127, "no such file"},
	} {
		// Only Linux asks systemd-run: elsewhere no run has a limit, whatever it does.
		if runtime.GOOS != "linux" {
			switch name {
			case "systemd-run fails":
				c.code, c.said = 0, ""
			case "systemd-run fails otherwise", "a limit":
				c.code, c.said = 0, noEffect
			}
		}
		fake(c.systemd)
		run := exec.Command(r.bin, append([]string{"queue", "run"}, c.args...)...)
		run.Dir = r.repos[0]
		if name == "no such folder" {
			run.Args = append([]string{r.bin, "-C", "/missing"}, run.Args[1:]...)
		}
		run.Env = append(os.Environ(), "JAIRA_HOME="+r.home, "JAIRA_TEST_MACHINE=8 0 16000 15000", "PATH="+bin+":"+os.Getenv("PATH"))
		var errOut bytes.Buffer
		run.Stderr = &errOut
		_ = run.Run()
		code, said := run.ProcessState.ExitCode(), errOut.String()
		if code != c.code || (c.said == "") != (said == "") || !strings.Contains(said, c.said) || strings.Count(said, "\n") > 1 {
			t.Errorf("%s: exit %d, stderr %q; want %d, %q", name, code, said, c.code, c.said)
		}
	}
}

// Names come from containers and command lines of others: nothing in them may
// reach the terminal as more than text.
func TestQueuePrintsNoControlCharacters(t *testing.T) {
	const evil = "a\x1b[2J\x1b]0;x\x07\u009b\u202e\nb"
	var out bytes.Buffer
	printMemory(&out, queue.Memory{Container: &queue.Container{Name: evil, ID: "0123456789ab", MemMB: 7}})
	printEntry(&out, "running", queue.Entry{Ticket: evil, Repo: "/r/" + evil, Command: "sh " + evil}, time.Now())
	for _, r := range out.String() {
		if r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r)) {
			t.Fatalf("%q reaches the terminal: %q", r, out.String())
		}
	}
	if n := strings.Count(out.String(), "\n"); n != 3 || strings.Count(out.String(), "a b") != 4 {
		t.Errorf("%d lines, want 3 with each name in it: %q", n, out.String())
	}
}

// The descriptors the caller gave the command stay its own.
func TestQueueKeepsTheCallersDescriptors(t *testing.T) {
	r := newQueueRig(t)
	c := exec.Command("sh", "-c", `"$0" queue run sh -c 'cat <&3; ls /proc/self/fd 2>/dev/null | wc -l' 3<<x
from outside
x
sh -c 'ls /proc/self/fd 2>/dev/null | wc -l' 3</dev/null`, r.bin)
	c.Dir = r.repos[0]
	c.Env = append(os.Environ(), "JAIRA_HOME="+r.home, "JAIRA_TEST_MACHINE=8 0 16000 15000")
	out, err := c.Output()
	f := strings.Fields(string(out))
	if err != nil || len(f) != 4 || f[0] != "from" || f[2] != f[3] {
		t.Errorf("%v: %q, want the text of descriptor 3 and as many open ones as without the queue", err, out)
	}
}
