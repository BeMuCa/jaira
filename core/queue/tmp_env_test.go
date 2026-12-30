package queue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// On every system: a folder of the caller's own stays and nothing is made in
// it; the folder of an ended run, as what such a run left running still has it,
// is nobody's choice and gets a new one.
func TestTempDirOfAnEndedRun(t *testing.T) {
	queueDir := filepath.Join(t.TempDir(), "queue")
	set := func(v string) {
		for _, name := range tempVars {
			t.Setenv(name, v)
		}
	}
	own := t.TempDir()
	set(own)
	env, remove, err := TempDir(queueDir)
	remove()
	left, _ := os.ReadDir(own)
	if len(env) != 0 || err != nil || len(left) != 0 {
		t.Errorf("own: %v %v %v", env, err, left)
	}
	for _, root := range tempRoots(queueDir) {
		gone := filepath.Join(root, "run-gone")
		set(gone)
		env, remove, err := TempDir(queueDir)
		if err != nil || len(env) != len(tempVars) || strings.HasSuffix(env[0], "="+gone) {
			t.Errorf("%s: %v %v", gone, env, err)
		}
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Errorf("%s was made: %v", gone, err)
		}
		remove()
	}
}
