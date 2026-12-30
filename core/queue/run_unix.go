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
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/charmbracelet/x/term"

	"golang.org/x/sys/unix"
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

// untilTerm is how long one that got another signal than SIGTERM, and may ignore
// that, is left before it gets SIGTERM.
const untilTerm = 1500 * time.Millisecond

// markEnv names the run in the environment of everything the command starts, so
// that one whose parent is gone is still known: a mark for each run around it.
const markEnv = "JAIRA_QUEUE_RUN"

// Run runs cmd at low priority and returns its exit code, 128+n when signal n
// ended it, as a shell has it; when a stop had to be followed by SIGTERM or
// SIGKILL, n is still the signal of the stop. The turn lasts until the command
// is gone.
//
// On Linux it is the first to go when the machine runs out of memory, and it
// has a limit of its own where systemd can set one; slot.OOM says afterwards
// whether memory ended it.
//
// The command gets a process group of its own, and stopping this process stops
// everything the command started: a test run is a tree, and ending only its
// root left the tests running beside whoever came next. That holds for kill -9
// too: self is the command line of 'jaira queue', whose guard calls Guard. It holds slot's entry, and so its turn, along
// with this process, so the next one waits, and sees for whom, until the tree
// is gone.
// slot is nil inside another run. At a terminal the command stays in the group
// the terminal sends Ctrl-C to, which it could not read from otherwise. What the
// terminal sends ends the command at the same moment as it gets here, too late
// to read the tree, so there the tree is read every second and remembered, for
// what marked cannot see.
func Run(cmd *exec.Cmd, self []string, slot *Slot) (int, error) {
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

	mark := Entry{PID: os.Getpid(), Queued: time.Now()}.mark()
	if slot != nil {
		mark = slot.e.mark()
	}
	cmd.Env = append(cmd.Environ(), markEnv+"="+strings.TrimSpace(os.Getenv(markEnv)+" "+mark))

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
	var within *scope
	if slot != nil {
		mb := slot.limitMB()
		if within = limit(cmd, self, mb); within == nil {
			mb = 0
		}
		slot.limited(mb)
	}
	back := firstToDie()
	err = cmd.Start()
	back()
	within.launched()
	if err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid
	if slot != nil {
		slot.e.CommandPID = pid
		slot.save()
	}
	tell, end := startGuard(self, pid, mark, slot)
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
	var by syscall.Signal // the signal of the stop
	if slot != nil {
		defer func() {
			took, clean := use.whole(cmd.ProcessState)
			if slot.OOM = within.ended(); slot.OOM == OverLimit {
				took.MemMB = slot.stoppedAt()
			}
			slot.Stopped = by != 0
			slot.learn(took, clean && !slot.Stopped) // a stopped command may still exit 0
		}()
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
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
		case <-t.C:
			if stopped != nil {
				continue
			}
			alive := below(pid, seen)
			if atTerminal {
				tell(found)
			}
			if slot != nil && use.add(use.exact(alive), within.spent()) {
				slot.report(use.now)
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
			} else {
				// The command may be gone before the signal that ended
				// it arrives here, or both came at once.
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
			if by == 0 && cmd.ProcessState.ExitCode() > 0 && within.failed() {
				return 0, fmt.Errorf("%w: systemd-run ended with exit code %d", ErrLimit, cmd.ProcessState.ExitCode())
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
func startGuard(self []string, command int, mark string, slot *Slot) (tell func(found map[int]bool), end func()) {
	tell, end = func(map[int]bool) {}, func() {}
	if len(self) == 0 {
		return tell, end
	}
	g := exec.Command(self[0], append(slices.Clone(self[1:]), "guard", strconv.Itoa(command))...)
	g.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if slot != nil {
		// A lock belongs to the open file, whoever has it open.
		g.ExtraFiles = []*os.File{slot.entry}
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
// its process group SIGTERM, whatever is left after untilTerm SIGTERM as well, and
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
	asked := map[int]bool{}  // to end, with SIGTERM
	var before map[int]bool  // those there at the first look
	helper := map[int]bool{} // by those seen since: started by one that was asked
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
			if _, seen := helper[p.pid]; !seen && !before[p.pid] {
				helper[p.pid] = asked[p.parent] || helper[p.parent]
			}
		}
		for _, p := range alive {
			had := p.pid == root || p.group == root || p.group == reached
			// What one that is ending starts to clean up with is left to it, and
			// until untilTerm nobody knows whether its parent is one.
			late := !before[p.pid] && found[p.parent]
			if !asked[p.pid] && !(late && helper[p.pid]) && (!had && !late || took > untilTerm) {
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

// works says that the command of e, or something it started, is neither stopped
// nor ended. What is in a process group of its own gets no Ctrl-Z. A session of
// its own is a helper's, which waits there for work (a guard of ours, a build
// daemon), and does not count. Once the command itself has ended the turn is
// over, whatever it left behind.
func (e Entry) works() bool {
	switch state(e.CommandPID) {
	case "Z", "":
		return false
	case "T":
	default:
		return true
	}
	found := map[int]bool{e.CommandPID: true}
	for _, pid := range marked(e.mark()) {
		found[pid] = true
	}
	session, _ := unix.Getsid(e.CommandPID)
	return slices.ContainsFunc(below(e.CommandPID, found), func(p process) bool {
		if p.stopped {
			return false
		}
		its, err := unix.Getsid(p.pid)
		return err == nil && its == session
	})
}

type process struct {
	pid, parent, group int
	kb                 int     // of memory
	cpu                float64 // seconds, with those of its ended children
	stopped            bool    // with Ctrl-Z or its like
}

// below adds to found every process under one of them or in root's group, takes
// out those that ended, whose ids may come back as somebody else's, and returns
// the ones that live. Without a ps that knows these flags it finds nobody, and
// the group is all that is stopped.
func below(root int, found map[int]bool) (alive []process) {
	args := []string{"-A", "-o", "pid=,ppid=,pgid=,stat=,rss=,time="}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" { // there spent does it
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
			p.cpu, p.stopped = cpuSeconds(cpu), strings.HasPrefix(stat, "T")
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
	total       float64         // the same, with what only the control group saw
	peakMB      int
	now         Load
	stopped     time.Duration // suspended, which is no time it ran
}

// idle is how much of the time since the last look, or the start, the tree was
// stopped: all of it when everybody in it is, and all but one look's worth when
// this process was not there to look for much longer than that and the tree did
// not do what it would have done at work, at cores as before.
func (u *usage) idle(gap time.Duration, halted bool, did, cores float64) time.Duration {
	switch {
	case halted:
		return gap
	case gap > 3*measure && did <= 1.5*max(1, cores)*measure.Seconds():
		return gap - measure
	}
	return 0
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
		if s, ok := spent(p); ok {
			p.cpu = s
			look = append(look, p)
		}
	}
	if len(look) == 0 {
		return alive // the system does not tell spent
	}
	return look
}

// add takes in one look; false when ps told nothing. group is the time the
// control group of the run has counted so far, 0 without one: the tree misses
// what came and went between two looks and was waited for by nobody in it. The
// group misses a run inside this one, which has its own.
func (u *usage) add(alive []process, group float64) bool {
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
	u.last, u.tree, u.spent = at, tree, u.spent+spent
	total := max(u.total, u.spent, group)
	gap := at.Sub(since)
	halted := !slices.ContainsFunc(alive, func(p process) bool { return !p.stopped })
	off := u.idle(gap, halted, total-u.total, u.now.Cores)
	u.stopped += off
	cores := (total - u.total) / max(0.1, (gap-off).Seconds())
	u.total = total
	u.peakMB = max(u.peakMB, kb/1024)
	u.now = Load{Cores: cores, MemMB: kb / 1024, Seconds: max(1, int((at.Sub(u.began) - u.stopped).Seconds()))}
	return true
}

// whole is what the run took from its start to its end, and whether it ended
// well. The kernel's own count has the processes too short-lived for ps.
func (u *usage) whole(end *os.ProcessState) (Load, bool) {
	ran := time.Since(u.began) - u.stopped
	spent, peak, clean := u.total, u.peakMB, false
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
	// Ended before the next look after a stop. Without any look nobody can tell
	// a stopped run from an idle one.
	if !u.last.IsZero() {
		ran -= u.idle(time.Since(u.last), false, spent-u.total, u.now.Cores)
	}
	took := ran.Seconds()
	return Load{Cores: spent / max(0.1, took), MemMB: peak, Seconds: max(1, int(took+0.5))}, clean
}
