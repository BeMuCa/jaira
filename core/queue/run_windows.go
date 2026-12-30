//go:build windows

package queue

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Run runs cmd at low priority, which its own children inherit, and returns
// its exit code. Ctrl-C reaches every process of the console by itself; it is
// caught here so the turn lasts until the command is gone. A job object ends
// everything the command started when this process is ended from outside, so
// no guard process is needed.
func Run(cmd *exec.Cmd, _ []string, slot *Slot) (int, error) {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt)
	defer signal.Stop(sigs)

	if slot != nil {
		slot.limited(0) // no limit is set here
	}
	priority := uint32(windows.BELOW_NORMAL_PRIORITY_CLASS)
	if slot != nil && !slot.e.Heavy() {
		priority = windows.NORMAL_PRIORITY_CLASS // before the heavy ones
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: priority}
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
		if slot != nil {
			began, spent := time.Now(), 0.0
			ended, gone := make(chan struct{}), make(chan struct{})
			go func() {
				defer close(gone)
				t := time.NewTicker(2 * time.Second)
				defer t.Stop()
				for last := began; ; {
					select {
					case <-ended:
						return
					case now := <-t.C:
						if s, _, ok := jobUsage(job); ok {
							// What it has now, not the most it ever had: 'steady' is
							// read off this, and a peak would stay for good.
							mb, known := jobMemory(job)
							if !known {
								continue
							}
							slot.report(Load{Cores: (s - spent) / now.Sub(last).Seconds(), MemMB: mb, Seconds: int(now.Sub(began).Seconds())})
							spent, last = s, now
						}
					}
				}
			}()
			defer func() {
				close(ended)
				<-gone
				if s, mb, ok := jobUsage(job); ok {
					took := time.Since(began).Seconds()
					clean := cmd.ProcessState != nil && cmd.ProcessState.Success() && !slot.Stopped
					slot.learn(Load{Cores: s / max(0.1, took), MemMB: mb, Seconds: max(1, int(took+0.5))}, clean)
				}
			}()
		}
	}
	err := cmd.Wait()
	if cmd.ProcessState == nil {
		return 0, err
	}
	if slot != nil && cmd.ProcessState.Success() {
		// A command that was stopped may still exit 0, and be gone before the
		// Ctrl-C that ended it arrives here.
		select {
		case <-sigs:
			slot.Stopped = true
		case <-time.After(100 * time.Millisecond):
		}
	}
	return cmd.ProcessState.ExitCode(), nil
}

// jobUsage is the processor time of everything that ran in job, and the most
// memory it had at once.
func jobUsage(job windows.Handle) (seconds float64, peakMB int, ok bool) {
	var times struct {
		user, kernel, periodUser, periodKernel int64 // in 100 ns
		faults, processes, active, terminated  uint32
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	if windows.QueryInformationJobObject(job, windows.JobObjectBasicAccountingInformation,
		uintptr(unsafe.Pointer(&times)), uint32(unsafe.Sizeof(times)), nil) != nil ||
		windows.QueryInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)), nil) != nil {
		return 0, 0, false
	}
	return float64(times.user+times.kernel) / 1e7, int(limits.PeakJobMemoryUsed >> 20), true
}

// jobMemory is what the processes of job have committed at the moment, the
// measure PeakJobMemoryUsed is the highest of.
func jobMemory(job windows.Handle) (mb int, ok bool) {
	const room = 1024
	var list struct {
		assigned, listed uint32
		ids              [room]uintptr
	}
	err := windows.QueryInformationJobObject(job, windows.JobObjectBasicProcessIdList,
		uintptr(unsafe.Pointer(&list)), uint32(unsafe.Sizeof(list)), nil)
	if err != nil && !errors.Is(err, windows.ERROR_MORE_DATA) {
		return 0, false
	}
	var sum uint64
	for _, id := range list.ids[:min(int(list.listed), room)] {
		p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(id))
		if err != nil {
			continue // ended meanwhile
		}
		var c struct {
			cb, pageFaults uint32
			// Peak and current working set, the four pool figures, the
			// page file use and its peak, the private use.
			peakSet, set, peakPaged, paged, peakNonPaged, nonPaged, pagefile, peakPagefile, private uintptr
		}
		c.cb = uint32(unsafe.Sizeof(c))
		if r, _, _ := processMemoryInfo.Call(uintptr(p), uintptr(unsafe.Pointer(&c)), uintptr(c.cb)); r != 0 {
			sum += uint64(c.private)
		}
		windows.CloseHandle(p)
	}
	return int(sum >> 20), true
}

var processMemoryInfo = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

func killOnClose(job windows.Handle, on bool) {
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	if on {
		info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	}
	_, _ = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)))
}

// works is never asked here: nothing is suspended.
func (e Entry) works() bool { return true }

// Guard is never started here; see Run.
func Guard(io.Reader, int) {}
