package queue

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// oomScore is what a run is started at, of 1000. Out of memory, Linux ends the
// process with the highest score first, and a session of Claude Code has 200 or
// less: a test goes before it, however small it is.
const oomScore = 900

// firstToDie raises this process to oomScore and returns what puts it back. What
// is started in between is born with it; written after the start it would miss
// the children the command has by then.
func firstToDie() (back func()) {
	const file = "/proc/self/oom_score_adj"
	was, err := os.ReadFile(file)
	if err != nil {
		return func() {}
	}
	if now, err := strconv.Atoi(strings.TrimSpace(string(was))); err != nil || now >= oomScore {
		return func() {}
	}
	if os.WriteFile(file, []byte(strconv.Itoa(oomScore)), 0) != nil {
		return func() {}
	}
	return func() { _ = os.WriteFile(file, was, 0) }
}

// scope is the systemd unit a run with a limit is in.
type scope struct {
	unit string
	// group is its control group, there from when systemd has moved the command
	// into it until all of it has ended.
	group string
	// limitKills is what the group above counted at the last look, and over
	// whether this one had one of them by then.
	limitKills int
	over       bool
	// told gives a byte once systemd-run has become 'jaira queue exec', which
	// holds the other end.
	told, tell *os.File
}

// count reads one number of a control group, 0 when it is not there.
func count(group, file, name string) (n int, ok bool) {
	b, err := os.ReadFile(filepath.Join(group, file))
	for _, l := range strings.Split(string(b), "\n") {
		if v, found := strings.CutPrefix(l, name+" "); found {
			n, _ = strconv.Atoi(v)
		}
	}
	return n, err == nil
}

// look remembers how often a limit has ended something so far. The group of the
// run is gone the moment Linux has ended it; the one above stays and counts
// along, with the other runs in it, so the later the last look the better.
func (s *scope) look() {
	above, _ := count(filepath.Dir(s.group), "memory.events", "oom")
	// After the one above: a kill in between is then not taken for an old one.
	own, there := count(s.group, "memory.events", "oom")
	s.over = s.over || own > 0
	if there {
		s.limitKills = above
	}
}

// spent is the processor time in seconds everything in s has used, those that
// ended included, whoever waited for them; 0 when the system does not tell.
func (s *scope) spent() float64 {
	if s == nil {
		return 0
	}
	s.look()
	usec, _ := count(s.group, "cpu.stat", "usage_usec")
	return float64(usec) / 1e6
}

// systemctl asks the person's own systemd, which may hang with the rest of a
// full machine.
func systemctl(args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // out of reach of Ctrl-C
	out, _ := c.Output()
	return strings.TrimSpace(string(out))
}

// scopeFlags are the ways to ask systemd for a scope with a limit, the best one
// first: before version 253 a scope has no OOMPolicy.
func scopeFlags(mb int) [][]string {
	limit := []string{"--user", "--scope", "--quiet",
		// Else it is the whole command line, which may carry a password, in the journal.
		"--description=a run of jaira queue", "-p", fmt.Sprintf("MemoryMax=%dM", mb), "-p", "MemorySwapMax=0"}
	return [][]string{append(slices.Clone(limit), "-p", "OOMPolicy=kill"), limit}
}

// limiting returns the flags that work on this machine, and the control group
// the scopes are put into; nil when none do: no systemd, none for this person,
// or none that may limit memory.
func limiting(mb int) (flags []string, above string) {
	if _, err := exec.LookPath("systemd-run"); err != nil {
		return nil, ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, flags := range scopeFlags(mb) {
		// Whether a limit holds shows only in the control group itself.
		c := exec.CommandContext(ctx, "systemd-run", append(slices.Clone(flags), "--collect", "--", "sh", "-c",
			`g="/sys/fs/cgroup$(sed -n 's/^0:://p' /proc/self/cgroup)"; cat "$g/memory.max"; echo "$g"`)...)
		c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		c.WaitDelay = time.Second
		out, err := c.Output()
		max, group, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		if n, scan := strconv.Atoi(max); err == nil && scan == nil && n > 0 {
			return flags, filepath.Dir(group)
		}
	}
	return nil, ""
}

// limit puts cmd into a scope that may take mb of memory and no swap; nil when
// this machine cannot. systemd-run becomes 'jaira queue exec' and that the
// command: its process id, its group and its input stay what they are without
// them. In between because systemd-run says of a command that cannot be started
// only 1, and gives a file it cannot run to sh.
func limit(cmd *exec.Cmd, self []string, mb int) *scope {
	if mb <= 0 || len(self) == 0 || cmd.Err != nil {
		return nil
	}
	flags, above := limiting(mb)
	if flags == nil {
		return nil
	}
	told, tell, err := os.Pipe()
	if err != nil {
		return nil
	}
	// Under its own number, not as one of cmd.ExtraFiles: those would replace a
	// descriptor the caller gave the command.
	if _, err := unix.FcntlInt(tell.Fd(), unix.F_SETFD, 0); err != nil {
		told.Close()
		tell.Close()
		return nil
	}
	path, _ := exec.LookPath("systemd-run") // limiting has just run it
	s := &scope{unit: fmt.Sprintf("jaira-run-%d-%d.scope", os.Getpid(), time.Now().UnixNano()), told: told, tell: tell}
	s.group = filepath.Join(above, s.unit)
	s.limitKills, _ = count(above, "memory.events", "oom")
	args := append([]string{path}, flags...)
	// This very program, also when an update has replaced its file since.
	args = append(args, "--unit", s.unit, "--", fmt.Sprintf("/proc/%d/exe", os.Getpid()))
	args = append(append(args, self[1:]...), "exec", strconv.Itoa(int(tell.Fd())), cmd.Path)
	cmd.Path, cmd.Args = path, append(args, cmd.Args...)
	return s
}

// launched lets go of the end that only the command's side may hold.
func (s *scope) launched() {
	if s != nil {
		s.tell.Close()
	}
}

// failed says that systemd-run ended without ever starting the command. Asked
// once it has ended.
func (s *scope) failed() bool {
	if s == nil {
		return false
	}
	defer s.told.Close()
	_ = s.told.SetReadDeadline(time.Now().Add(time.Second))
	n, _ := s.told.Read(make([]byte, 1))
	return n == 0
}

// ended says whether Linux ended the run for lack of memory, and lets systemd
// forget the scope. Asked once the command has ended.
func (s *scope) ended() OutOfMemory {
	if s == nil {
		return ""
	}
	for i := 0; i < 10; i++ {
		is := map[string]string{}
		for _, l := range strings.Split(systemctl("show", s.unit, "-p", "Result", "-p", "ControlGroup"), "\n") {
			k, v, _ := strings.Cut(l, "=")
			is[k] = v
		}
		if is["Result"] == "oom-kill" {
			systemctl("reset-failed", s.unit)
			return s.cause()
		}
		if is["ControlGroup"] == "" {
			if is["Result"] != "success" {
				systemctl("reset-failed", s.unit) // or it stays in the list for good
			}
			return ""
		}
		// Still there: the command left something running, or systemd has not
		// noticed the end yet. The kernel's own count is never late.
		if kills, there := count(s.group, "memory.events", "oom_kill"); there {
			if kills == 0 {
				return ""
			}
			systemctl("reset-failed", s.unit)
			return s.cause()
		}
		time.Sleep(50 * time.Millisecond)
	}
	return ""
}

// cause tells the two ends apart: the kernel counts a kill at the limit of a
// group as 'oom' there and in every group above, one on a full machine nowhere.
func (s *scope) cause() OutOfMemory {
	if above, _ := count(filepath.Dir(s.group), "memory.events", "oom"); s.over || above > s.limitKills {
		return OverLimit
	}
	return MachineFull
}
