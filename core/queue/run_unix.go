//go:build !windows

package queue

import (
	"bufio"
	"bytes"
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
	"time"

	"github.com/charmbracelet/x/term"
)

// niceness is what the command runs at: behind everything a person is doing.
const niceness = 10

// grace is how long a stopped command has to end by itself.
const grace = 10 * time.Second

// patience is how long one that got another signal than SIGTERM, and may ignore
// that, is left before it gets SIGTERM.
const patience = 1500 * time.Millisecond

// markEnv names the run in the environment of everything the command starts, so
// that one whose parent is gone is still known: a mark for each run around it.
const markEnv = "JAIRA_QUEUE_RUN"

// Run runs cmd at low priority and returns its exit code, 128+n when signal n
// ended it, as a shell has it; when a stop had to be followed by SIGTERM or
// SIGKILL, n is still the signal of the stop. The turn lasts until the command
// is gone.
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
// to read the tree, so there the tree is read every second and remembered, for
// what marked cannot see.
func Run(cmd *exec.Cmd, guard []string, slot *Slot) (int, error) {
	sigs := make(chan os.Signal, 4)
	defer signal.Stop(sigs)
	for _, sig := range []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT} {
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

	mark := fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano())
	cmd.Env = append(cmd.Environ(), markEnv+"="+strings.TrimSpace(os.Getenv(markEnv)+" "+mark))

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
	tell, end := startGuard(guard, pid, mark, slot)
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
	var by syscall.Signal // the signal of the stop
	stop := func(sig syscall.Signal) {
		reached := 0
		if atTerminal && (sig == syscall.SIGINT || sig == syscall.SIGQUIT) {
			reached = syscall.Getpgrp() // Ctrl-C and Ctrl-\ went to all of it
		}
		endTree(pid, sig, reached, mark, found)
	}
	var stopped chan struct{}
	for {
		select {
		case <-tick:
			if stopped == nil {
				below(pid, found)
				tell(found)
			}
		case sig := <-sigs:
			if stopped == nil {
				stopped = make(chan struct{})
				by = sig.(syscall.Signal)
				go func() { stop(by); close(stopped) }()
			}
		case err := <-done:
			if stopped != nil {
				<-stopped
			} else if atTerminal {
				// The command may be gone before the signal that ended
				// it arrives here.
				select {
				case sig := <-sigs:
					by = sig.(syscall.Signal)
					stop(by)
				case <-time.After(100 * time.Millisecond):
				}
			}
			if cmd.ProcessState == nil {
				return 0, err
			}
			if ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				n := ws.Signal()
				if by != 0 && (n == syscall.SIGTERM || n == syscall.SIGKILL) {
					n = by
				}
				return 128 + int(n), nil
			}
			return cmd.ProcessState.ExitCode(), nil
		}
	}
}

// startGuard starts the process that outlives a kill -9 of this one. It
// notices by its input, which the kernel closes with this process; tell writes
// the tree known so far there. When it cannot be started the command runs all
// the same.
func startGuard(line []string, command int, mark string, slot *Slot) (tell func(found map[int]bool), end func()) {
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
	_, _ = io.WriteString(in, mark+"\n")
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
// started. The first line it reads is the mark of the run, every later one the
// processes known so far.
func Guard(in io.Reader, command int) {
	r := bufio.NewReader(in)
	mark, _ := r.ReadString('\n')
	last := ""
	for {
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
	endTree(command, syscall.SIGTERM, 0, strings.TrimSpace(mark), found)
}

// endTree ends root and everything it started: root gets sig, what is outside
// its process group SIGTERM, whatever is left after patience SIGTERM as well, and
// what is still there after the grace SIGKILL. The process group alone is not
// enough: timeout(1), setsid and a shell with job control give what they start a
// group of its own. So the tree is read off ps, with what carries mark and those
// in found, again and again until two looks in a row find nobody. The process
// group reached, unless 0, has had sig already: a second Ctrl-C means something
// else to many programs.
func endTree(root int, sig syscall.Signal, reached int, mark string, found map[int]bool) {
	// At a terminal root leads no group and is meant alone.
	send := func(sig syscall.Signal) error {
		if syscall.Kill(-root, sig) == nil {
			return nil
		}
		return syscall.Kill(root, sig)
	}
	asked := map[int]bool{} // to end, with SIGTERM
	var before map[int]bool // those there at the first look
	start := time.Now()
	for none := 0; none < 2; time.Sleep(100 * time.Millisecond) {
		for _, pid := range marked(mark) {
			found[pid] = true
		}
		// Read before the first signal: that one takes the tree apart.
		alive := below(root, found)
		took := time.Since(start)
		if len(alive) == 0 && (before == nil || send(0) != nil) {
			none++
		} else {
			none = 0
		}
		if took > grace {
			_ = send(syscall.SIGKILL)
			for _, p := range alive {
				_ = syscall.Kill(p.pid, syscall.SIGKILL)
			}
			if took > grace+2*time.Second {
				return // one the kernel does not let go of
			}
			continue
		}
		if before == nil {
			before = map[int]bool{}
			group, err := syscall.Getpgid(root)
			if err != nil || group != reached {
				_ = send(sig)
			}
			for _, p := range alive {
				before[p.pid] = true
				asked[p.pid] = sig == syscall.SIGTERM && (p.pid == root || p.group == root)
			}
		}
		for _, p := range alive {
			// What one that is ending starts to clean up with is left to it.
			helper := !before[p.pid] && found[p.parent]
			had := p.pid == root || p.group == root || p.group == reached
			if !asked[p.pid] && !helper && (!had || took > patience) {
				asked[p.pid] = true
				_ = syscall.Kill(p.pid, syscall.SIGTERM)
			}
		}
	}
}

// marked returns the processes that carry mark in their environment, as far as
// the system shows it: macOS hides that of its own programs.
func marked(mark string) (pids []int) {
	if mark == "" {
		return nil
	}
	if _, err := os.Stat("/proc/self/environ"); err == nil {
		files, _ := filepath.Glob("/proc/[0-9]*/environ")
		for _, f := range files {
			if env, err := os.ReadFile(f); err == nil && bytes.Contains(env, []byte(mark)) {
				pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(f)))
				pids = append(pids, pid)
			}
		}
		return pids
	}
	ps := exec.Command("ps", "-A", "-E", "-ww", "-o", "pid=,command=")
	ps.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	out, _ := ps.Output()
	for _, line := range strings.Split(string(out), "\n") {
		var pid int
		if _, err := fmt.Sscan(line, &pid); err == nil && strings.Contains(line, mark) {
			pids = append(pids, pid)
		}
	}
	return pids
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
