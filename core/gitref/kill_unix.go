//go:build !windows

package gitref

import (
	"os/exec"
	"syscall"
)

// ownTree gives cmd a process group. Ending cmd asks the whole group to stop,
// which lets git remove its lock files; the returned func kills what is left.
func ownTree(cmd *exec.Cmd) (kill func()) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	signal := func(s syscall.Signal) error { return syscall.Kill(-cmd.Process.Pid, s) }
	cmd.Cancel = func() error { return signal(syscall.SIGTERM) }
	return func() {
		if cmd.Process != nil {
			_ = signal(syscall.SIGKILL)
		}
	}
}
