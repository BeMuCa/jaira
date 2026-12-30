//go:build !windows

package cli

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// Every run has a temporary folder of its own, which is gone with it however it
// ends; after a kill -9 the next run removes it.
func TestQueueRunHasATemporaryFolderOfItsOwn(t *testing.T) {
	r := newQueueRig(t)
	said := func(how string) (string, func()) {
		t.Helper()
		file := filepath.Join(t.TempDir(), "said")
		c := r.run(0, how+"="+file)
		c.Env = append(c.Env, "TMPDIR=/tmp")
		start(t, c)
		var dir []byte
		for i := 0; len(dir) == 0; i++ {
			if i == 600 {
				t.Fatal("the command never started")
			}
			time.Sleep(50 * time.Millisecond)
			dir, _ = os.ReadFile(file)
		}
		return string(dir), func() {
			t.Helper()
			if how == "tmpstays" {
				if err := c.Process.Signal(stopWith); err != nil {
					t.Fatal(err)
				}
			}
			_ = c.Wait()
		}
	}
	gone := func(what, dir string) {
		t.Helper()
		if dir == "/tmp" || dir == "" {
			t.Fatalf("%s: TMPDIR %q", what, dir)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Errorf("%s: %s is still there: %v", what, dir, err)
		}
	}
	dir, wait := said("tmp")
	wait()
	gone("ended", dir)
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		stopWith = sig
		dir, wait = said("tmpstays")
		wait()
		gone(sig.String(), dir)
	}
	stopWith = syscall.SIGKILL
	left, wait := said("tmpstays")
	wait()
	if _, err := os.Stat(left); err != nil {
		t.Fatalf("a killed run removes nothing: %v", err)
	}
	dir, wait = said("tmp")
	wait()
	gone("the next run", dir)
	gone("what the killed run left", left)
}

var stopWith syscall.Signal
