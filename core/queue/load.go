package queue

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"time"
)

// Load is what a run takes of the machine: cores it keeps busy, the most
// memory it held, how long it took.
type Load struct {
	Cores   float64 `json:"cores"`
	MemMB   int     `json:"mem_mb"`
	Seconds int     `json:"seconds"`
	// Assumed: the cores still come from the start value. No run of more than a
	// few seconds has shown them yet: all were brief, or had to share a full
	// machine. MemAssumed is the same for the memory.
	Assumed    bool `json:"cores_assumed,omitempty"`
	MemAssumed bool `json:"mem_assumed,omitempty"`
}

// Machine is what the computer has and what is taken of it, by the queue's runs
// and by everything else. Whatever a platform does not tell counts as free;
// MemMB is 0 then.
type Machine struct {
	Cores  int     `json:"cores"`
	Busy   float64 `json:"busy_cores"`
	MemMB  int     `json:"mem_mb"`
	FreeMB int     `json:"free_mb"`
	// FloorMB: nothing starts while less than this is free.
	FloorMB int `json:"min_free_mb"`
}

// floor is the part of the memory that stays free for what runs already, the
// sessions of the agents above all.
const floor = 8

// meter reads the machine. How busy it is shows only between two readings.
type meter struct {
	busy, total uint64
	at          time.Time
	last        Machine
}

// machineEnv is for tests only, "cores busy total-MB free-MB": on a computer
// that is busy with something else a heavy run would rightly wait.
const machineEnv = "JAIRA_TEST_MACHINE"

// moment is the shortest time between two readings that says anything.
const moment = 200 * time.Millisecond

func (m *meter) read() Machine {
	var set Machine
	if n, _ := fmt.Sscan(os.Getenv(machineEnv), &set.Cores, &set.Busy, &set.MemMB, &set.FreeMB); n == 4 {
		set.FloorMB = set.MemMB / floor
		m.last = set
		return set
	}
	if m.at.IsZero() {
		m.busy, m.total, _ = ticks()
		m.at = time.Now()
		time.Sleep(moment)
	} else if time.Since(m.at) < moment {
		return m.last
	}
	now := Machine{Cores: runtime.NumCPU()}
	if busy, total, ok := ticks(); ok && total > m.total && busy >= m.busy {
		now.Busy = float64(busy-m.busy) / float64(total-m.total) * float64(now.Cores)
		m.busy, m.total = busy, total
	} else if busy, ok := busyCores(); ok {
		now.Busy = math.Min(busy, float64(now.Cores))
	}
	if total, free, ok := memory(); ok {
		now.MemMB, now.FreeMB, now.FloorMB = total, free, total/floor
	}
	m.at, m.last = time.Now(), now
	return now
}
