//go:build !windows

package queue

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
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
// everything the command started: a test run is a tree, and ending only its
// root left the tests running beside whoever came next. That holds for kill -9
// too: guard is the command line of a process that calls Guard, to which the
// command's process id is added. It holds slot's turn and entry along with this
// process, so the next one waits, and sees for whom, until the tree is gone.
// slot is nil inside another run. At a terminal the command stays in the group
// the terminal sends Ctrl-C to, which it could not read from otherwise; it is
// stopped by its process id then.
func Run(cmd *exec.Cmd, guard []string, slot *Slot) (int, error) {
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
	if end := startGuard(guard, pid, slot); end != nil {
		defer end()
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var stopped chan struct{}
	for {
		select {
		case sig := <-sigs:
			if atTerminal && sig == syscall.SIGINT {
				continue // Ctrl-C reaches the command by itself
			}
			if stopped == nil {
				stopped = make(chan struct{})
				go func() { endTree(pid, sig.(syscall.Signal)); close(stopped) }()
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
func startGuard(line []string, command int, slot *Slot) (end func()) {
	if len(line) == 0 {
		return nil
	}
	g := exec.Command(line[0], append(line[1:len(line):len(line)], strconv.Itoa(command))...)
	g.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if slot != nil {
		// A lock belongs to the open file, whoever has it open.
		g.ExtraFiles = []*os.File{slot.run, slot.entry}
	}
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

// Guard waits until in ends and then ends the command with everything it
// started.
func Guard(in io.Reader, command int) {
	_, _ = io.Copy(io.Discard, in)
	endTree(command, syscall.SIGTERM)
}

// endTree sends sig to root and to everything it started, and SIGKILL to what
// is still there after the grace. The process group alone is not enough:
// timeout(1), setsid and a shell with job control give what they start a group
// of its own. So the tree is read off ps, again and again, because a process
// whose parent has ended is no longer below root; found once, it is remembered.
// What left the tree before the stop, a daemon, is not part of the run.
func endTree(root int, sig syscall.Signal) {
	// At a terminal root leads no group and is meant alone.
	send := func(sig syscall.Signal) error {
		if syscall.Kill(-root, sig) == nil {
			return nil
		}
		return syscall.Kill(root, sig)
	}
	found := map[int]bool{root: true}
	first := true
	for end := time.Now().Add(grace); ; time.Sleep(100 * time.Millisecond) {
		// Read before the first signal: that one takes the tree apart.
		alive, added := below(root, found)
		if first {
			_ = send(sig)
			first = false
		}
		for _, pid := range added {
			_ = syscall.Kill(pid, sig)
		}
		if len(alive) == 0 && send(0) != nil {
			return
		}
		if time.Now().After(end) {
			_ = send(syscall.SIGKILL)
			for _, pid := range alive {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
			return
		}
	}
}

// below adds to found every process under one of them or in root's group. It
// returns those of found that live, and those outside the group that are new.
// Without a ps that knows these flags it finds nobody, and the group is all
// that is stopped.
func below(root int, found map[int]bool) (alive, added []int) {
	out, _ := exec.Command("ps", "-A", "-o", "pid=,ppid=,pgid=,stat=").Output()
	type proc struct{ pid, parent, group int }
	var all []proc
	for _, line := range strings.Split(string(out), "\n") {
		var p proc
		var stat string
		if n, _ := fmt.Sscan(line, &p.pid, &p.parent, &p.group, &stat); n == 4 && !strings.HasPrefix(stat, "Z") {
			all = append(all, p)
		}
	}
	for again := true; again; {
		again = false
		for _, p := range all {
			if !found[p.pid] && (found[p.parent] || p.group == root) {
				found[p.pid], again = true, true
				if p.group != root {
					added = append(added, p.pid)
				}
			}
		}
	}
	for _, p := range all {
		if found[p.pid] {
			alive = append(alive, p.pid)
		}
	}
	return alive, added
}
