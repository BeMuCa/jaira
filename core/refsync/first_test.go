package refsync

import (
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A fetch that hangs in another process is waited for once, not by every
// command for as long as it hangs; and once it works nothing is missing.
func TestAFetchThatRunsIsWaitedForOnce(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	bare, clone := filepath.Join(root, "board.git"), filepath.Join(root, "clone")
	for _, args := range [][]string{{"init", "--bare", "--quiet", bare}, {"clone", "--quiet", bare, clone}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	open := func() *Syncer {
		s, err := ticket.At(clone)
		if err != nil {
			t.Fatal(err)
		}
		return New(s, "origin", "ada")
	}
	release, ok := open().HoldFetch(0)
	if !ok {
		t.Fatal("the lock is taken already")
	}
	const wait = 3 * time.Second // well above what a loaded machine needs for the call that does not wait
	for i, want := range []bool{true, false} {
		start := time.Now()
		came, err := open().FirstFetch(wait)
		if came || !errors.Is(err, ErrNotFetched) {
			t.Errorf("call %d: came %v, err %v", i+1, came, err)
		}
		if waited := time.Since(start) >= wait; waited != want {
			t.Errorf("call %d waited: %v, want %v", i+1, waited, want)
		}
	}
	release()
	if err := open().Repo.Fetch(); err != nil { // as the question for a name does
		t.Fatal(err)
	}
	if open().NeverFetched() {
		t.Error("said to be missing after a fetch that worked")
	}
}
