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
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/charmbracelet/x/term"
)

// What a command runs at: behind everything a person is doing, and a heavy one
// behind the small ones.
const (
	niceness      = 10
	nicenessSmall = 5
)

// measure is how often the tree is read to see what it takes.
const measure = 2 * time.Second

// grace is how long a stopped command has to end by itself.
const grace = 10 * time.Second

// Run runs cmd at low priority and returns its exit code, 128+n when signal n
// ended it, as a shell has it. The turn lasts until the command is gone.
//
// The command gets a process group of its own, and stopping this process stops
// everything the command started: a test run is a tree, and ending only its
// root left the tests running beside whoever came next. That holds for kill -9
// too: guard is the command line of a process that calls Guard, to which the
// command's process id is added. It holds slot's entry, and so its turn, along
// with this process, so the next one waits, and sees for whom, until the tree
// is gone.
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
	// process lands on the slowed thread.
	runtime.LockOSThread()
	nice := niceness
	if slot != nil && !slot.e.Heavy() {
		nice = nicenessSmall
	}
	now, err := syscall.Getpriority(syscall.PRIO_PROCESS, 0)
	if runtime.GOOS == "linux" {
		now = 20 - now // as the kernel hands it out there
	}
	if err != nil || now < nice { // root could raise it, too
		_ = syscall.Setpriority(syscall.PRIO_PROCESS, 0, nice)
	}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	tell, end := startGuard(guard, pid, slot)
	defer end()
	found := map[int]bool{pid: true}
	// Only at a terminal does a stop reach what the ticks have found.
	seen, every := map[int]bool{pid: true}, measure
	if atTerminal {
		seen, every = found, time.Second
	}
	t := time.NewTicker(every)
	defer t.Stop()
	use := usage{began: time.Now()}
	cut := false // a command that was stopped may still exit 0
	if slot != nil {
		defer func() {
			took, clean := use.whole(cmd.ProcessState)
			slot.learn(took, clean && !cut)
		}()
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	stop := func(sig os.Signal) {
		cut = true
		reached := 0
		if atTerminal && sig == syscall.SIGINT {
			reached = syscall.Getpgrp() // Ctrl-C went to all of it
		}
		endTree(pid, sig.(syscall.Signal), reached, found)
	}
	var stopped chan struct{}
	for {
		select {
		case <-t.C:
			if stopped != nil {
				continue
			}
			alive := below(pid, seen)
			if atTerminal {
				tell(found)
			}
			if slot != nil && use.add(use.exact(alive)) {
				slot.report(use.now)
			}
		case sig := <-sigs:
			if stopped == nil {
				stopped = make(chan struct{})
				go func() { stop(sig); close(stopped) }()
			}
		case err := <-done:
			if stopped != nil {
				<-stopped
			} else if atTerminal {
				// The command may be gone before the signal that ended
				// it arrives here.
				select {
				case sig := <-sigs:
					stop(sig)
				case <-time.After(100 * time.Millisecond):
				}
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
		g.ExtraFiles = []*os.File{slot.entry}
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
	endTree(command, syscall.SIGTERM, 0, found)
}

// endTree sends sig to root, to everything it started and to those in found,
// and SIGKILL to what is still there after the grace. The process group alone
// is not enough: timeout(1), setsid and a shell with job control give what they
// start a group of its own. So the tree is read off ps, again and again,
// because a process whose parent has ended is no longer below root; found once,
// it is remembered. What left the tree before anybody read it, a daemon, is not
// part of the run. The process group reached, unless 0, has had sig already: a
// second Ctrl-C means something else to many programs.
func endTree(root int, sig syscall.Signal, reached int, found map[int]bool) {
	// At a terminal root leads no group and is meant alone.
	send := func(sig syscall.Signal) error {
		if syscall.Kill(-root, sig) == nil {
			return nil
		}
		return syscall.Kill(root, sig)
	}
	told := map[int]bool{root: true} // by the first send
	first := true
	rest := sig
	if sig == syscall.SIGINT {
		rest = syscall.SIGTERM // a shell has its background jobs ignore SIGINT
	}
	for end := time.Now().Add(grace); ; time.Sleep(100 * time.Millisecond) {
		// Read before the first signal: that one takes the tree apart.
		alive := below(root, found)
		if first {
			if group, err := syscall.Getpgid(root); err != nil || group != reached {
				_ = send(sig)
			}
			first = false
		}
		for _, p := range alive {
			if p.group != root && p.group != reached && !told[p.pid] {
				told[p.pid] = true
				_ = syscall.Kill(p.pid, rest)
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

type process struct {
	pid, parent, group int
	kb                 int     // of memory
	cpu                float64 // seconds, with those of its ended children
}

// below adds to found every process under one of them or in root's group, takes
// out those that ended, whose ids may come back as somebody else's, and returns
// the ones that live. Without a ps that knows these flags it finds nobody, and
// the group is all that is stopped.
func below(root int, found map[int]bool) (alive []process) {
	args := []string{"-A", "-o", "pid=,ppid=,pgid=,stat=,rss=,time="}
	if runtime.GOOS != "linux" { // there spent does it
		args = append([]string{"-S"}, args...) // with the time of ended children
	}
	ps := exec.Command("ps", args...)
	ps.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // out of reach of Ctrl-C
	out, _ := ps.Output()
	var all []process
	for _, line := range strings.Split(string(out), "\n") {
		var p process
		var stat, cpu string
		if n, _ := fmt.Sscan(line, &p.pid, &p.parent, &p.group, &stat, &p.kb, &cpu); n >= 4 && !strings.HasPrefix(stat, "Z") {
			p.cpu = cpuSeconds(cpu)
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

// cpuSeconds reads the time column of ps: [[days-]hours:]minutes:seconds, the
// seconds with a fraction on macOS.
func cpuSeconds(s string) float64 {
	days, rest, found := strings.Cut(s, "-")
	if !found {
		days, rest = "0", s
	}
	sum, _ := strconv.ParseFloat(days, 64)
	sum *= 24
	parts := strings.Split(strings.Replace(rest, ",", ".", 1), ":")
	for i, p := range parts {
		v, _ := strconv.ParseFloat(p, 64)
		if i == 0 && len(parts) == 3 {
			sum += v
			continue
		}
		sum = sum*60 + v
	}
	return sum
}

// usage adds up what a tree takes from one look at it to the next.
type usage struct {
	began, last time.Time
	tree        map[int]process // at the last look
	spent       float64         // seconds of all of them, those gone included
	peakMB      int
	now         Load
}

// exact puts the times spent knows into a look, all or none of them. One that
// ended and was not waited for yet is in no list of below, but still has its
// time; one that is gone altogether has handed it on. Children, as a rule the
// higher ids, are read before their parents, so that none is found in both.
func (u *usage) exact(alive []process) (look []process) {
	seen := map[int]bool{}
	for _, p := range alive {
		seen[p.pid] = true
	}
	all := slices.Clone(alive)
	for pid, p := range u.tree {
		if !seen[pid] {
			p.kb = 0
			all = append(all, p)
		}
	}
	slices.SortFunc(all, func(a, b process) int { return b.pid - a.pid })
	for _, p := range all {
		if s, ok := spent(p.pid); ok {
			p.cpu = s
			look = append(look, p)
		}
	}
	if len(look) == 0 {
		return alive // no /proc here
	}
	return look
}

// add takes in one look; false when ps told nothing.
func (u *usage) add(alive []process) bool {
	if len(alive) == 0 {
		return false
	}
	at, kb, spent, tree := time.Now(), 0, 0.0, map[int]process{}
	for _, p := range alive {
		kb += p.kb
		tree[p.pid] = p
		spent += max(0, p.cpu-u.tree[p.pid].cpu)
	}
	// One that ended handed its time on to the parent that waited for it, where
	// it counts a second time. One without a living ancestor in the tree, a
	// worker left on its own, did not.
	handed := map[int]float64{}
	for pid, p := range u.tree {
		if _, lives := tree[pid]; lives {
			continue
		}
		up, ok := p, true
		for steps := 0; ok && steps < len(u.tree); steps++ {
			if _, lives := tree[up.parent]; lives {
				handed[up.parent] += p.cpu
				break
			}
			up, ok = u.tree[up.parent]
		}
	}
	for pid, cpu := range handed {
		spent -= min(cpu, max(0, tree[pid].cpu-u.tree[pid].cpu))
	}
	since := u.last
	if since.IsZero() {
		since = u.began
	}
	cores := spent / max(0.1, at.Sub(since).Seconds())
	u.last, u.tree, u.spent = at, tree, u.spent+spent
	u.peakMB = max(u.peakMB, kb/1024)
	u.now = Load{Cores: cores, MemMB: kb / 1024, Seconds: max(1, int(at.Sub(u.began).Seconds()))}
	return true
}

// whole is what the run took from its start to its end, and whether it ended
// well. The kernel's own count has the processes too short-lived for ps.
func (u *usage) whole(end *os.ProcessState) (Load, bool) {
	took := time.Since(u.began).Seconds()
	spent, peak, clean := u.spent, u.peakMB, false
	if end != nil {
		clean = end.Success()
		spent = max(spent, (end.UserTime() + end.SystemTime()).Seconds())
		if r, ok := end.SysUsage().(*syscall.Rusage); ok {
			biggest := int(r.Maxrss) / 1024
			if runtime.GOOS == "darwin" {
				biggest /= 1024 // bytes there
			}
			peak = max(peak, biggest)
		}
	}
	return Load{Cores: spent / max(0.1, took), MemMB: peak, Seconds: max(1, int(took+0.5))}, clean
}
