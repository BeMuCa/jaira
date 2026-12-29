package queue

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ticks is the time all cores together were busy, and all there was.
func ticks() (busy, total uint64, ok bool) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, 0, false
	}
	line, _, _ := strings.Cut(string(b), "\n")
	var name string
	var v [8]uint64 // user nice system idle iowait irq softirq steal
	if _, err := fmt.Sscan(line, &name, &v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6], &v[7]); err != nil {
		return 0, 0, false
	}
	for _, n := range v {
		total += n
	}
	return total - v[3] - v[4], total, true
}

// spent is the processor time of a process in seconds, its ended children
// included, finer than the whole seconds of ps.
func spent(p process) (float64, bool) {
	f := stat(p.pid)
	if len(f) < 15 {
		return 0, false
	}
	sum := 0
	for _, v := range f[11:15] { // utime stime cutime cstime
		n, _ := strconv.Atoi(v)
		sum += n
	}
	return float64(sum) / 100, true // Linux tells every program 100 a second
}

// stat is what the kernel tells about a process, from its state on.
func stat(pid int) []string {
	b, _ := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	// The name before it, in brackets, may hold anything.
	return strings.Fields(string(b[bytes.LastIndexByte(b, ')')+1:]))
}

// state is the letter ps has for what a process does: T suspended, Z ended and
// not waited for yet; "" when there is none.
func state(pid int) string {
	if f := stat(pid); len(f) > 0 {
		return f[0]
	}
	return ""
}

func busyCores() (float64, bool) { return 0, false }

func memory() (totalMB, freeMB int, ok bool) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, false
	}
	for _, line := range strings.Split(string(b), "\n") {
		var name string
		var kb int
		_, _ = fmt.Sscan(line, &name, &kb)
		switch name {
		case "MemTotal:":
			totalMB = kb / 1024
		case "MemAvailable:":
			freeMB, ok = kb/1024, true
		}
	}
	return totalMB, freeMB, ok && totalMB > 0
}
