package queue

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Of all processes the biggest one in a container is found, however its
// control group is named, with the limit of the container it is in.
func TestTheBiggestContainerProcess(t *testing.T) {
	id := strings.Repeat("0123456789abcdef", 4)
	for name, c := range map[string]struct {
		group, limitAt string
		found          bool
	}{
		"docker under systemd":     {"0::/system.slice/docker-" + id + ".scope", "system.slice/docker-" + id + ".scope", true},
		"docker without":           {"0::/docker/" + id, "docker/" + id, true},
		"a group below it":         {"0::/docker/" + id + "/init", "docker/" + id, true},
		"podman":                   {"0::/user.slice/libpod-" + id + ".scope/container", "user.slice/libpod-" + id + ".scope", true},
		"kubernetes":               {"0::/kubepods.slice/cri-containerd-" + id + ".scope", "kubepods.slice/cri-containerd-" + id + ".scope", true},
		"the daemon is no such":    {"0::/system.slice/docker.service", "", false},
		"nor is a session's scope": {"0::/user.slice/user-1001.slice/run-p1-i2.scope", "", false},
	} {
		t.Run(name, func(t *testing.T) {
			proc, groups := t.TempDir(), t.TempDir()
			process := func(pid, mb int, comm, group string) {
				dir := filepath.Join(proc, fmt.Sprint(pid))
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				pages := mb << 20 / os.Getpagesize()
				for f, text := range map[string]string{"cgroup": group + "\n", "comm": comm + "\n", "statm": fmt.Sprintf("%d %d 1 1 0 1 0\n", pages*3, pages)} {
					if err := os.WriteFile(filepath.Join(dir, f), []byte(text), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
			process(10, 9000, "claude", "0::/user.slice/user-1001.slice")
			process(11, 100, "sh", c.group)
			process(12, 2500, "node", c.group)
			process(13, 200, "sh", c.group)
			got := biggestContainer(proc, groups)
			if !c.found {
				if got != nil {
					t.Fatalf("found %+v", *got)
				}
				return
			}
			if got == nil || got.PID != 12 || got.Name != "node" || got.ID != id[:12] || got.MemMB != 2500 || !got.Limited {
				t.Fatalf("found %+v; a limit nobody can read is no missing one", got)
			}
			if err := os.MkdirAll(filepath.Join(groups, c.limitAt), 0o755); err != nil {
				t.Fatal(err)
			}
			for text, limited := range map[string]bool{"max\n": false, "1073741824\n": true} {
				if err := os.WriteFile(filepath.Join(groups, c.limitAt, "memory.max"), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
				if got := biggestContainer(proc, groups); got.Limited != limited {
					t.Errorf("memory.max %q: limited %v", text, got.Limited)
				}
			}
		})
	}
}

func TestTmpfsReadsOnlyWhatIsMemory(t *testing.T) {
	dir := t.TempDir()
	// Not a tmpfs, a line cut short, a mount that is gone: none counts or fails.
	if got := tmpfs("/dev/sda1 " + dir + " ext4 rw 0 0\ntmpfs /x\n\ntmpfs " + dir + "/gone tmpfs rw 0 0\n"); len(got) != 0 {
		t.Errorf("%+v", got)
	}
	// Whatever the file system is, the list calls it a tmpfs; named twice it
	// counts once.
	spaced := filepath.Join(dir, "a b")
	if err := os.Mkdir(spaced, 0o755); err != nil {
		t.Fatal(err)
	}
	line := "tmpfs " + strings.ReplaceAll(spaced, " ", `\040`) + " tmpfs rw 0 0\n"
	got := tmpfs(line + line)
	if len(got) > 1 || len(got) == 1 && got[0].Mount != spaced {
		t.Errorf("%+v", got)
	}
}
