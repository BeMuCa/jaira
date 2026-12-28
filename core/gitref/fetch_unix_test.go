//go:build !windows

package gitref_test

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A branch fetch past its deadline leaves no process of its own and no lock
// behind: the next one goes through.
func TestFetchBranchesPastItsDeadline(t *testing.T) {
	for _, c := range []struct{ name, trap string }{
		{"a hung transport", ""},
		{"a hung transport that ignores SIGTERM", "trap '' TERM; "},
	} {
		t.Run(c.name, func(t *testing.T) {
			ada, _ := twoClones(t)
			pidFile := filepath.Join(t.TempDir(), "pid")
			git(t, ada.Dir, "remote", "add", "hung", "host:repo")
			ada.Env = []string{"GIT_SSH_COMMAND=" + c.trap + "sleep 60 & echo $! > " + pidFile + "; wait; :"}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			start := time.Now()
			if err := ada.FetchBranches(ctx, "hung"); err == nil || time.Since(start) > 20*time.Second {
				t.Fatalf("err %v after %s", err, time.Since(start))
			}
			raw, err := os.ReadFile(pidFile)
			if err != nil {
				t.Fatal(err)
			}
			pid, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
			for i := 0; syscall.Kill(pid, 0) == nil && !zombie(pid); i++ {
				if i == 50 {
					t.Fatalf("the transport's child %d still runs", pid)
				}
				time.Sleep(100 * time.Millisecond)
			}
		})
	}
	t.Run("hung while the refs are locked", func(t *testing.T) {
		ada, grace := twoClones(t)
		git(t, grace.Dir, "commit", "--allow-empty", "-m", "base")
		git(t, grace.Dir, "push", "-q", "origin", "HEAD:refs/heads/main")
		hook := filepath.Join(ada.Dir, ".git", "hooks", "reference-transaction")
		if err := os.WriteFile(hook, []byte("#!/bin/sh\n[ \"$1\" = prepared ] && sleep 60\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := ada.FetchBranches(ctx, "origin"); err == nil {
			t.Fatal("the hung fetch is no error")
		}
		if err := os.Remove(hook); err != nil {
			t.Fatal(err)
		}
		if err := ada.FetchBranches(context.Background(), "origin"); err != nil {
			t.Fatalf("the fetch after it: %v", err)
		}
	})
}

// zombie says pid has ended and only waits for its parent to read that.
func zombie(pid int) bool {
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	return err == nil && strings.Contains(string(raw), ") Z ")
}
