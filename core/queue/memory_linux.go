package queue

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

// ReadMemory looks at what takes the memory of the machine; ok is false where
// the platform does not tell.
func ReadMemory() (m Memory, ok bool) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return m, false
	}
	for _, line := range strings.Split(string(b), "\n") {
		var kb int
		if _, err := fmt.Sscanf(line, "SwapTotal: %d", &kb); err == nil {
			m.SwapMB = kb / 1024
		}
	}
	mounts, _ := os.ReadFile("/proc/self/mounts")
	m.Tmpfs = tmpfs(string(mounts))
	for _, t := range m.Tmpfs {
		m.TmpfsMB += t.UsedMB
	}
	m.Container = biggestContainer("/proc", "/sys/fs/cgroup")
	flags, _ := limiting(64)
	m.RunLimit = flags != nil
	return m, true
}

// mountName undoes what the kernel writes for a space and its like in a path.
var mountName = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

// tmpfs reads the file systems in memory off the list of mounts. One that is
// mounted in several places counts once.
func tmpfs(mounts string) []Tmpfs {
	out, seen := []Tmpfs{}, map[uint64]bool{}
	for _, line := range strings.Split(mounts, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[2] != "tmpfs" {
			continue
		}
		at := mountName.Replace(f[1])
		var st syscall.Stat_t
		var fs syscall.Statfs_t
		if syscall.Stat(at, &st) != nil || syscall.Statfs(at, &fs) != nil || seen[uint64(st.Dev)] {
			continue
		}
		seen[uint64(st.Dev)] = true
		if mb := int((fs.Blocks - fs.Bfree) * uint64(fs.Bsize) >> 20); mb > 0 {
			out = append(out, Tmpfs{Mount: at, UsedMB: mb})
		}
	}
	slices.SortStableFunc(out, func(a, b Tmpfs) int { return cmp.Compare(b.UsedMB, a.UsedMB) })
	return out
}

// containerGroup finds the id in the control group of a process in a container
// of Docker, Podman, containerd or Kubernetes, however they name the group.
var containerGroup = regexp.MustCompile(`[/:-]([0-9a-f]{64})(\.scope)?(/|$)`)

// biggestContainer is the process with the most memory of all in containers.
func biggestContainer(proc, groups string) *Container {
	var top *Container
	files, _ := filepath.Glob(filepath.Join(proc, "[0-9]*", "cgroup"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue // ended meanwhile
		}
		for _, line := range strings.Split(string(b), "\n") {
			at := containerGroup.FindStringSubmatchIndex(line)
			if at == nil {
				continue
			}
			dir := filepath.Dir(f)
			var size, resident int
			statm, _ := os.ReadFile(filepath.Join(dir, "statm"))
			_, _ = fmt.Sscan(string(statm), &size, &resident)
			mb := resident * os.Getpagesize() >> 20
			if top != nil && mb <= top.MemMB {
				break
			}
			pid, _ := strconv.Atoi(filepath.Base(dir))
			name, _ := os.ReadFile(filepath.Join(dir, "comm"))
			// Up to the container's own group: what is below belongs to it.
			_, group, _ := strings.Cut(strings.TrimSuffix(line[:at[1]], "/"), "::")
			limit, err := os.ReadFile(filepath.Join(groups, group, "memory.max"))
			top = &Container{PID: pid, Name: strings.TrimSpace(string(name)), ID: line[at[2] : at[2]+12], MemMB: mb,
				Limited: err != nil || strings.TrimSpace(string(limit)) != "max"}
			break
		}
	}
	return top
}
