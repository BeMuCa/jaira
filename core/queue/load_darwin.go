package queue

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

// ticks needs cgo on macOS; busyCores asks ps instead.
func ticks() (busy, total uint64, ok bool) { return 0, 0, false }

// spent is the processor time of a process in seconds, its ended children
// included, which ps leaves out here whatever its flags. The call is what
// proc_pid_rusage of the system's library does, without cgo. A process of
// another user is not shown to it and keeps the time ps has.
func spent(p process) (float64, bool) {
	const procInfo, pidRusage, version1 = 336, 9, 1
	var info struct { // rusage_info_v1
		_                      [16]byte
		user, system           uint64
		_                      [8]uint64
		childUser, childSystem uint64
		_                      [4]uint64
	}
	_, _, errno := syscall.Syscall6(procInfo, pidRusage, uintptr(p.pid), version1, 0, uintptr(unsafe.Pointer(&info)), 0)
	if errno == syscall.EPERM {
		return p.cpu, true
	}
	// In ticks of the machine's clock, not in nanoseconds on Apple's processors.
	hz, err := unix.SysctlUint64("hw.tbfrequency")
	if errno != 0 || err != nil || hz == 0 {
		return 0, false
	}
	return float64(info.user+info.system+info.childUser+info.childSystem) / float64(hz), true
}

// state is the letter ps has for what a process does: T suspended, Z ended and
// not waited for yet; "" when there is none.
func state(pid int) string {
	p, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil {
		return ""
	}
	switch p.Proc.P_stat {
	case 4: // SSTOP
		return "T"
	case 5: // SZOMB
		return "Z"
	}
	return "R"
}

func busyCores() (float64, bool) {
	out, err := exec.Command("ps", "-A", "-o", "%cpu=").Output()
	sum := 0.0
	for _, f := range strings.Fields(string(out)) {
		// Some languages write the fraction with a comma.
		v, _ := strconv.ParseFloat(strings.Replace(f, ",", ".", 1), 64)
		sum += v
	}
	return sum / 100, err == nil
}

func memory() (totalMB, freeMB int, ok bool) {
	total, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		return 0, 0, false
	}
	out, err := exec.Command("vm_stat").Output()
	if err != nil {
		return 0, 0, false
	}
	page, pages := 0, 0
	for _, line := range strings.Split(string(out), "\n") {
		if _, size, found := strings.Cut(line, "page size of "); found {
			_, _ = fmt.Sscan(size, &page)
		}
		name, n, _ := strings.Cut(line, ":")
		switch name {
		case "Pages free", "Pages inactive", "Pages speculative":
			v, _ := strconv.Atoi(strings.Trim(n, " ."))
			pages += v
		}
	}
	return int(total >> 20), pages * page >> 20, page > 0 && pages > 0
}
