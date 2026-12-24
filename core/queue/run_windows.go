//go:build windows

package queue

import (
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Run runs cmd at low priority, which its own children inherit, and returns
// its exit code. Ctrl-C reaches every process of the console by itself; it is
// caught here so the turn lasts until the command is gone. A job object ends
// everything the command started when this process is ended from outside, so
// no guard process is needed.
func Run(cmd *exec.Cmd, _ []string, _ *Slot) (int, error) {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt)
	defer signal.Stop(sigs)

	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.BELOW_NORMAL_PRIORITY_CLASS}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	if job, err := windows.CreateJobObject(nil, nil); err == nil {
		// Without the flag again at the end: what a command that finished left
		// running, a build server say, stays.
		defer func() { killOnClose(job, false); windows.CloseHandle(job) }()
		killOnClose(job, true)
		const access = windows.PROCESS_SET_QUOTA | windows.PROCESS_TERMINATE
		if p, err := windows.OpenProcess(access, false, uint32(cmd.Process.Pid)); err == nil {
			_ = windows.AssignProcessToJobObject(job, p)
			windows.CloseHandle(p)
		}
	}
	err := cmd.Wait()
	if cmd.ProcessState == nil {
		return 0, err
	}
	return cmd.ProcessState.ExitCode(), nil
}

func killOnClose(job windows.Handle, on bool) {
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	if on {
		info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	}
	_, _ = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)))
}

// Guard is never started here; see Run.
func Guard(io.Reader, int) {}
