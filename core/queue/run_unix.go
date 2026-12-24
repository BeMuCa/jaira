//go:build !windows

package queue

import (
	"bufio"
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
// the terminal sends Ctrl-C to, which it could not read from otherwise. What the
// terminal sends ends the command at the same moment as it gets here, too late
// to read the tree, so there the tree is read every second and remembered.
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
	tell, end := startGuard(guard, pid, slot)
	defer end()
	found := map[int]bool{pid: true}
	var tick <-chan time.Time
	if atTerminal {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		tick = t.C
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var stopped chan struct{}
	interrupted := false
	for {
		select {
		case <-tick:
			if stopped == nil {
				below(pid, found)
				tell(found)
			}
		case sig := <-sigs:
			if atTerminal && sig == syscall.SIGINT {
				// Ctrl-C reaches the command by itself. When that ends,
				// now or later, it was stopped, whatever its exit code.
				interrupted = true
				continue
			}
			if stopped == nil {
				stopped = make(chan struct{})
				go func() { endTree(pid, sig.(syscall.Signal), found); close(stopped) }()
			}
		case err := <-done:
			code := 0
			if cmd.ProcessState != nil {
				code = cmd.ProcessState.ExitCode()
				if ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
					code = 128 + int(ws.Signal())
				}
				err = nil
			}
			if stopped != nil {
				<-stopped
				return code, err
			}
			if atTerminal && !interrupted {
				// The command may be gone before the signal that ended
				// it arrives here.
				select {
				case <-sigs:
					interrupted = true
				case <-time.After(100 * time.Millisecond):
				}
			}
			if interrupted {
				endTree(pid, syscall.SIGTERM, found)
			}
			return code, err
		}
	}
}

// startGuard starts the process that outlives a kill -9 of this one. It
// notices by its input, which the kernel closes with this process; tell writes
// the tree known so far there. When it cannot be started the command runs all
// the same.
func startGuard(line []string, command int, slot *Slot) (tell func(found map[int]bool), end func()) {
	tell, end = func(map[int]bool) {}, func() {}
	if len(line) == 0 {
		return tell, end
	}
	g := exec.Command(line[0], append(line[1:len(line):len(line)], strconv.Itoa(command))...)
	g.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if slot != nil {
		// A lock belongs to the open file, whoever has it open.
		g.ExtraFiles = []*os.File{slot.run, slot.entry}
	}
	in, err := g.StdinPipe()
	if err != nil || g.Start() != nil {
		return tell, end
	}
	tell = func(found map[int]bool) {
		var b strings.Builder
		for pid := range found {
			fmt.Fprint(&b, pid, " ")
		}
		_, _ = io.WriteString(in, b.String()+"\n")
	}
	return tell, func() {
		_ = g.Process.Kill() // before its input closes, or it would act
		_ = g.Wait()
		in.Close()
	}
}

// Guard waits until in ends and then ends the command with everything it
// started, the processes of the last whole line it read included.
func Guard(in io.Reader, command int) {
	last := ""
	for r := bufio.NewReader(in); ; {
		line, err := r.ReadString('\n')
		if err != nil {
			break
		}
		last = line
	}
	found := map[int]bool{command: true}
	for _, f := range strings.Fields(last) {
		if pid, err := strconv.Atoi(f); err == nil && pid > 1 {
			found[pid] = true
		}
	}
	endTree(command, syscall.SIGTERM, found)
}

// endTree sends sig to root, to everything it started and to those in found,
// and SIGKILL to what is still there after the grace. The process group alone
// is not enough: timeout(1), setsid and a shell with job control give what they
// start a group of its own. So the tree is read off ps, again and again,
// because a process whose parent has ended is no longer below root; found once,
// it is remembered. What left the tree before anybody read it, a daemon, is not
// part of the run.
func endTree(root int, sig syscall.Signal, found map[int]bool) {
	// At a terminal root leads no group and is meant alone.
	send := func(sig syscall.Signal) error {
		if syscall.Kill(-root, sig) == nil {
			return nil
		}
		return syscall.Kill(root, sig)
	}
	told := map[int]bool{root: true} // by the first send
	first := true
	for end := time.Now().Add(grace); ; time.Sleep(100 * time.Millisecond) {
		// Read before the first signal: that one takes the tree apart.
		alive := below(root, found)
		if first {
			_ = send(sig)
			first = false
		}
		for _, p := range alive {
			if p.group != root && !told[p.pid] {
				told[p.pid] = true
				_ = syscall.Kill(p.pid, sig)
			}
		}
		if len(alive) == 0 && send(0) != nil {
			return
		}
		if time.Now().After(end) {
			_ = send(syscall.SIGKILL)
			for _, p := range alive {
				_ = syscall.Kill(p.pid, syscall.SIGKILL)
			}
			return
		}
	}
}

type process struct{ pid, parent, group int }

// below adds to found every process under one of them or in root's group, takes
// out those that ended, whose ids may come back as somebody else's, and returns
// the ones that live. Without a ps that knows these flags it finds nobody, and
// the group is all that is stopped.
func below(root int, found map[int]bool) (alive []process) {
	ps := exec.Command("ps", "-A", "-o", "pid=,ppid=,pgid=,stat=")
	ps.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // out of reach of Ctrl-C
	out, _ := ps.Output()
	var all []process
	for _, line := range strings.Split(string(out), "\n") {
		var p process
		var stat string
		if n, _ := fmt.Sscan(line, &p.pid, &p.parent, &p.group, &stat); n == 4 && !strings.HasPrefix(stat, "Z") {
			all = append(all, p)
		}
	}
	if len(all) == 0 {
		return nil
	}
	for again := true; again; {
		again = false
		for _, p := range all {
			if !found[p.pid] && (found[p.parent] || p.group == root) {
				found[p.pid], again = true, true
			}
		}
	}
	for _, p := range all {
		if found[p.pid] {
			alive = append(alive, p)
		}
	}
	clear(found)
	found[root] = true
	for _, p := range alive {
		found[p.pid] = true
	}
	return alive
}
