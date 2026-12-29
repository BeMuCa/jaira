package gitref

import (
	"errors"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

// A remote that takes the connection and never answers ends at the limit, as
// one that cannot be reached.
func TestAFetchEndsAtItsLimit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the ssh stand-in is a shell command")
	}
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"remote", "add", "origin", "ssh://nobody@example.invalid/x"},
		{"config", "core.sshCommand", "sleep 30; :"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	start := time.Now()
	err := (&Repo{Dir: dir, Limit: 300 * time.Millisecond}).Fetch()
	if !errors.Is(err, ErrOffline) {
		t.Errorf("got %v, want ErrOffline", err)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("took %s", took)
	}
}
