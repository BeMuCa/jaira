package refsync

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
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

// twoRemotes is a clone and two repositories with one ticket ref each.
func twoRemotes(t *testing.T) (open func() *Syncer, use func(remote string), a, b string) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	remote := func(name string) string {
		dir := filepath.Join(root, name+".git")
		git("init", "--bare", "--quiet", dir)
		tree := git("-C", dir, "mktree") // empty
		c := git("-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.test", "commit-tree", tree, "-m", name)
		git("-C", dir, "update-ref", "refs/jaira/tickets/"+ticket.NewID(time.Now()), c)
		return dir
	}
	a, b = remote("a"), remote("b")
	clone := filepath.Join(root, "clone")
	git("clone", "--quiet", a, clone)
	open = func() *Syncer {
		s, err := ticket.At(clone)
		if err != nil {
			t.Fatal(err)
		}
		return New(s, "origin", "ada")
	}
	return open, func(remote string) { git("-C", clone, "remote", "set-url", "origin", remote) }, a, b
}

// A board that stays open sees the remote's url change under it. The mark names
// what was fetched, whoever fetched it, and never what the board knew at its start.
func TestAnOpenBoardMarksTheRemoteItFetched(t *testing.T) {
	t.Run("both on the new one", func(t *testing.T) {
		open, use, _, b := twoRemotes(t)
		board := open()
		for _, y := range []*Syncer{board, nil, board} {
			if y == nil {
				use(b)
				y = open()
			}
			if err := y.Repo.Fetch(); err != nil {
				t.Fatal(err)
			}
			if open().NeverFetched() || board.NeverFetched() {
				t.Error("said to be missing right after a fetch")
			}
		}
	})
	t.Run("there and back", func(t *testing.T) {
		open, use, a, b := twoRemotes(t)
		use(b)
		board := open()
		for _, remote := range []string{b, a} {
			use(remote)
			if err := board.Repo.Fetch(); err != nil {
				t.Fatal(err)
			}
		}
		use(b)
		if !open().NeverFetched() {
			t.Error("the refs here are of the other repository, and nothing says so")
		}
	})
	t.Run("not reached, then changed", func(t *testing.T) {
		open, use, a, b := twoRemotes(t)
		use(a + ".gone")
		board := open()
		if _, err := board.FirstFetch(time.Minute); err == nil {
			t.Fatal("a remote that is not there was fetched")
		}
		use(b)
		if err := open().Repo.Fetch(); err != nil {
			t.Fatal(err)
		}
		if board.NeverFetched() || open().NeverFetched() {
			t.Error("said to be missing after a fetch that worked")
		}
	})
}

// A fetch that worked is not taken back by whoever failed beside it.
func TestAFailedTryDoesNotTakeBackAFetch(t *testing.T) {
	open, _, _, _ := twoRemotes(t)
	y := open()
	if !y.NeverFetched() {
		t.Fatal("a fresh clone counts as fetched")
	}
	if err := open().Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{firstFailed, notFetched} {
		if err := y.setFetchMark(state); err != nil {
			t.Fatal(err)
		}
		if y.NeverFetched() {
			t.Errorf("%q went over a fetch that worked", state)
		}
	}
	if came, err := y.fetchedBeside(ErrNotFetched); !came || err != nil {
		t.Errorf("came %v, err %v", came, err)
	}
}
