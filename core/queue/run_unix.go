//go:build !windows

package queue

import (
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/charmbracelet/x/term"
)

// niceness is what the command runs at: behind everything a person is doing.
const niceness = 10

// grace is how long a stopped command has to end by itself.
const grace = 10 * time.Second

// Run runs cmd at low priority and returns its exit code, 128+n when signal n
// ended it, as a shell has it. The turn lasts until the command is gone.
//
// The command gets a process group of its own, and stopping this process stops
// the whole group: a test run is a tree, and ending only its root left the
// tests running beside whoever came next. That holds for kill -9 too: guard is
// the command line of a process that calls Guard, to which the group is added.
// At a terminal the command stays in the group the terminal sends Ctrl-C to,
// which it could not read from otherwise, and there is no guard.
func Run(cmd *exec.Cmd, guard []string) (int, error) {
	sigs := make(chan os.Signal, 4)
	defer signal.Stop(sigs)
	for _, sig := range []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		// One that is ignored from outside, as nohup does, stays ignored, for
		// the command too.
		if !signal.Ignored(sig) {
			signal.Notify(sigs, sig)
		}
	}
	atTerminal := term.IsTerminal(os.Stdin.Fd())
	if !atTerminal {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	}

	// On Linux a priority belongs to the thread, and a new process gets that
	// of the thread that starts it. Never unlocked, so no other work of this
	// process lands on the slowed thread. An error leaves the priority as it
	// is: it was lower already.
	runtime.LockOSThread()
	_ = syscall.Setpriority(syscall.PRIO_PROCESS, 0, niceness)
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	if !atTerminal {
		if end := startGuard(guard, pid); end != nil {
			defer end()
		}
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var stopped chan struct{}
	for {
		select {
		case sig := <-sigs:
			if atTerminal {
				// Ctrl-C reaches the command by itself.
				if sig != syscall.SIGINT {
					_ = cmd.Process.Signal(sig)
				}
			} else if stopped == nil {
				stopped = make(chan struct{})
				go func() { endGroup(pid, sig.(syscall.Signal)); close(stopped) }()
			}
		case err := <-done:
			if stopped != nil {
				<-stopped
			}
			if cmd.ProcessState == nil {
				return 0, err
			}
			if ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				return 128 + int(ws.Signal()), nil
			}
			return cmd.ProcessState.ExitCode(), nil
		}
	}
}

// startGuard starts the process that outlives a kill -9 of this one. It
// notices by its input, which the kernel closes with this process. end is nil
// when it could not be started: the command runs all the same.
func startGuard(line []string, group int) (end func()) {
	if len(line) == 0 {
		return nil
	}
	g := exec.Command(line[0], append(line[1:len(line):len(line)], strconv.Itoa(group))...)
	g.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	in, err := g.StdinPipe()
	if err != nil || g.Start() != nil {
		return nil
	}
	return func() {
		_ = g.Process.Kill() // before its input closes, or it would act
		_ = g.Wait()
		in.Close()
	}
}

// Guard waits until in ends and then ends the process group.
func Guard(in io.Reader, group int) {
	_, _ = io.Copy(io.Discard, in)
	endGroup(group, syscall.SIGTERM)
}

// endGroup sends sig to every process of the group, and SIGKILL to those that
// are still there after the grace.
func endGroup(group int, sig syscall.Signal) {
	_ = syscall.Kill(-group, sig)
	for end := time.Now().Add(grace); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if syscall.Kill(-group, 0) != nil {
			return
		}
	}
	_ = syscall.Kill(-group, syscall.SIGKILL)
}
