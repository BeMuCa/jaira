package queue

import "fmt"

// Memory is what takes the memory of the machine besides the runs of the line,
// as far as the platform tells: Linux only.
type Memory struct {
	// TmpfsMB is what lies in file systems that are memory, /tmp on many
	// machines; Tmpfs has those that hold any, the fullest first.
	TmpfsMB int     `json:"tmpfs_mb"`
	Tmpfs   []Tmpfs `json:"tmpfs"`
	SwapMB  int     `json:"swap_mb"` // all there is, 0 for none
	// Container is the biggest process that runs in a container, nil for none:
	// no run of the line, wherever it was started from.
	Container *Container `json:"container"`
	// RunLimit says that a run gets a memory limit on this machine.
	RunLimit bool `json:"runs_limited"`
}

// Tmpfs is one file system that is memory.
type Tmpfs struct {
	Mount  string `json:"mount"`
	UsedMB int    `json:"used_mb"`
}

// Container is a process inside a container.
type Container struct {
	PID   int    `json:"pid"`
	Name  string `json:"name"`      // of the process
	ID    string `json:"container"` // the first twelve characters, as docker ps has them
	MemMB int    `json:"mem_mb"`
	// Limited: its container has a memory limit, or nobody can say.
	Limited bool `json:"limited"`
}

// Warnings are what a person should do something about before Linux ends
// processes to get memory back.
func (m Memory) Warnings(on Machine) []string {
	out := []string{}
	if on.FreeMB < on.FloorMB {
		out = append(out, fmt.Sprintf("only %d MB of memory are free: below %d MB no run and no worker starts", on.FreeMB, on.FloorMB))
	}
	if m.TmpfsMB > on.MemMB/floor {
		out = append(out, fmt.Sprintf("%d MB of files lie in memory, most of them in %s (%d MB): delete what nobody needs there", m.TmpfsMB, m.Tmpfs[0].Mount, m.Tmpfs[0].UsedMB))
	}
	if m.SwapMB == 0 {
		out = append(out, "this machine has no swap: once the memory is full, Linux ends processes at once")
	}
	if !m.RunLimit {
		out = append(out, "a run has no memory limit here: that needs systemd with a session of your own")
	}
	if c := m.Container; c != nil && !c.Limited && c.MemMB > on.MemMB/floor {
		out = append(out, fmt.Sprintf("container %s has no memory limit: start it with docker run --memory", c.ID))
	}
	return out
}
