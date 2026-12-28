package selfupdate

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	spawnEnv    = "JAIRA_TEST_SPAWN_REFRESH"
	childMarker = "child-ran"
	// returnedMarker is the parent saying SpawnRefresh has come back.
	returnedMarker = "spawn-returned"
)

// A long-running parent ('jaira web') must not collect a zombie for each
// refresh it spawns. SpawnRefresh does nothing from a test binary, so the parent
// is a copy of this binary that calls what comes after that guard; see TestMain.
func TestSpawnRefreshReapsItsChild(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no zombie processes")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	jaira := filepath.Join(dir, "jaira")
	if err := os.WriteFile(jaira, b, 0o755); err != nil {
		t.Fatal(err)
	}

	parent := exec.Command(jaira)
	parent.Env = append(os.Environ(), spawnEnv+"=1", "JAIRA_HOME="+dir)
	stdin, err := parent.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stdin.Close()
		if err := parent.Wait(); err != nil {
			t.Errorf("parent: %v", err)
		}
	})

	pid := strconv.Itoa(parent.Process.Pid)
	deadline := time.Now().Add(10 * time.Second)
	for {
		_, markerErr := os.Stat(filepath.Join(dir, childMarker))
		// ps runs here, not in the parent, where it would count as a child.
		out, err := exec.Command("ps", "-A", "-o", "ppid=", "-o", "stat=").Output()
		if err != nil {
			t.Fatalf("ps: %v", err)
		}
		var children []string
		for _, line := range strings.Split(string(out), "\n") {
			if f := strings.Fields(line); len(f) == 2 && f[0] == pid {
				children = append(children, line)
			}
		}
		if markerErr == nil && len(children) == 0 {
			return
		}
		if time.Now().After(deadline) {
			if markerErr != nil {
				t.Fatalf("child never ran: %v", markerErr)
			}
			t.Fatalf("children of parent %s left unreaped (ppid stat):\n%s", pid, strings.Join(children, "\n"))
		}
		time.Sleep(20 * time.Millisecond)
	}
}
