package queue

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32       = windows.NewLazySystemDLL("kernel32.dll")
	getSystemTimes = kernel32.NewProc("GetSystemTimes")
	memoryStatus   = kernel32.NewProc("GlobalMemoryStatusEx")
)

// ticks is the time all cores together were busy, and all there was.
func ticks() (busy, total uint64, ok bool) {
	var idle, kernel, user windows.Filetime
	r, _, _ := getSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	of := func(f windows.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }
	total = of(kernel) + of(user) // the kernel's time has the idle time in it
	return total - of(idle), total, r != 0
}

// state is not known here: every process counts as running.
func state(int) string { return "R" }

func busyCores() (float64, bool) { return 0, false }

func memory() (totalMB, freeMB int, ok bool) {
	var s struct {
		length, load                                             uint32
		total, avail, totalPage, availPage, totalVirt, availVirt uint64
		availExt                                                 uint64
	}
	s.length = uint32(unsafe.Sizeof(s))
	r, _, _ := memoryStatus.Call(uintptr(unsafe.Pointer(&s)))
	return int(s.total >> 20), int(s.avail >> 20), r != 0
}
