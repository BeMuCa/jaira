package queue

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// ticks needs cgo on macOS; busyCores asks ps instead.
func ticks() (busy, total uint64, ok bool) { return 0, 0, false }

// spent is left to ps, which has fractions of a second here.
func spent(int) (float64, bool) { return 0, false }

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
