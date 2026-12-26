//go:build !windows

package bgrun_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// A test binary that starts itself runs its whole suite again, and that suite
// starts the next one. 'go test -c -o' gives it any name, so the name must not
// decide; and what 'go build' made must go on starting its background runs.
func TestATestBinaryStartsNothingWhateverItsName(t *testing.T) {
	dir := t.TempDir()
	for _, b := range []struct {
		name   string
		build  []string
		starts bool
	}{
		{"cli.race3", []string{"test", "-c"}, false},
		{"probe.test", []string{"test", "-c"}, false},
		{"jaira", []string{"build"}, true},
	} {
		bin := filepath.Join(dir, b.name)
		if out, err := exec.Command("go", append(b.build, "-o", bin, "./testdata/probe")...).CombinedOutput(); err != nil {
			t.Fatalf("building %s: %v\n%s", b.name, err, out)
		}
		for _, starter := range []string{"bgrun", "selfupdate"} {
			t.Run(b.name+"/"+starter, func(t *testing.T) {
				cmd := exec.Command(bin)
				for _, kv := range os.Environ() {
					if !strings.HasPrefix(kv, "JAIRA_NO_UPDATE_CHECK=") {
						cmd.Env = append(cmd.Env, kv)
					}
				}
				cmd.Env = append(cmd.Env, "PROBE="+starter, "PROBE_STAMP="+filepath.Join(t.TempDir(), "stamp.json"))
				// Its own process group: a background run outlives the probe in
				// it, can be asked for there, and is killed with it.
				cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
				if err := cmd.Start(); err != nil {
					t.Fatal(err)
				}
				group := -cmd.Process.Pid
				defer syscall.Kill(group, syscall.SIGKILL)
				if err := cmd.Wait(); err != nil {
					t.Fatal(err)
				}
				if started := syscall.Kill(group, 0) == nil; started != b.starts {
					t.Errorf("started a background run: %v, want %v", started, b.starts)
				}
			})
		}
	}
}
