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
	mb   int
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

// limiting returns the flags that work on this machine, nil when none do: no
// systemd, none for this person, or none that may limit memory.
func limiting(mb int) []string {
	if _, err := exec.LookPath("systemd-run"); err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, flags := range scopeFlags(mb) {
		// Whether a limit holds shows only in the control group itself.
		c := exec.CommandContext(ctx, "systemd-run", append(slices.Clone(flags), "--collect", "--", "sh", "-c",
			`cat "/sys/fs/cgroup$(sed -n 's/^0:://p' /proc/self/cgroup)/memory.max"`)...)
		c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		c.WaitDelay = time.Second
		out, err := c.Output()
		if n, scan := strconv.Atoi(strings.TrimSpace(string(out))); err == nil && scan == nil && n > 0 {
			return flags
		}
	}
	return nil
}

// limit puts cmd into a scope that may take mb of memory and no swap; nil when
// this machine cannot. systemd-run becomes the command: its process id, its
// group and its input stay what they are without it.
func limit(cmd *exec.Cmd, mb int) *scope {
	if mb <= 0 {
		return nil
	}
	command := cmd.Path
	at := command
	if !filepath.IsAbs(command) {
		// Relative to the directory cmd starts in, as without systemd-run.
		command = "./" + strings.TrimPrefix(command, "./")
		at = filepath.Join(cmd.Dir, command)
	}
	if st, err := os.Stat(at); err != nil || st.IsDir() || unix.Access(at, unix.X_OK) != nil {
		return nil // for the start to fail with the reason
	}
	flags := limiting(mb)
	if flags == nil {
		return nil
	}
	path, _ := exec.LookPath("systemd-run") // limiting has just run it
	s := &scope{unit: fmt.Sprintf("jaira-run-%d-%d.scope", os.Getpid(), time.Now().UnixNano()), mb: mb}
	args := append([]string{path}, flags...)
	args = append(args, "--unit", s.unit, "--", command)
	cmd.Path, cmd.Args = path, append(args, cmd.Args[1:]...)
	return s
}

// ended says whether Linux ended the run for lack of memory, and lets systemd
// forget the scope. Asked once the command has ended.
func (s *scope) ended() OutOfMemory {
	if s == nil {
		return ""
	}
	for i := 0; i < 10; i++ {
		is := map[string]string{}
		for _, l := range strings.Split(systemctl("show", s.unit, "-p", "Result", "-p", "ControlGroup", "-p", "MemoryPeak"), "\n") {
			k, v, _ := strings.Cut(l, "=")
			is[k] = v
		}
		if is["Result"] == "oom-kill" {
			systemctl("reset-failed", s.unit)
			return causeOf(is["MemoryPeak"], s.mb)
		}
		if is["ControlGroup"] == "" {
			if is["Result"] != "success" {
				systemctl("reset-failed", s.unit) // or it stays in the list for good
			}
			return ""
		}
		// Still there: the command left something running, or systemd has not
		// noticed the end yet. The kernel's own count is never late.
		dir := filepath.Join("/sys/fs/cgroup", is["ControlGroup"])
		if b, err := os.ReadFile(filepath.Join(dir, "memory.events")); err == nil {
			_, kills, _ := strings.Cut(string(b), "oom_kill ")
			if n, _, _ := strings.Cut(kills, "\n"); n == "" || n == "0" {
				return ""
			}
			peak, _ := os.ReadFile(filepath.Join(dir, "memory.peak"))
			systemctl("reset-failed", s.unit)
			return causeOf(string(peak), s.mb)
		}
		time.Sleep(50 * time.Millisecond)
	}
	return ""
}

// causeOf tells the two ends apart by the most memory the run ever had, in
// bytes: killed far below its limit, it was the machine that was full. systemd
// before version 255 does not say.
func causeOf(peak string, limitMB int) OutOfMemory {
	if n, err := strconv.Atoi(strings.TrimSpace(peak)); err == nil && n>>20 < limitMB*9/10 {
		return MachineFull
	}
	return OverLimit
}
