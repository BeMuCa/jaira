package refsync

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

// twoRemotes is a clone with the remotes origin and upstream, one ticket ref on
// each. open is a process that uses one of them.
func twoRemotes(t *testing.T) (open func(remote string) *Syncer) {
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
	clone := filepath.Join(root, "clone")
	git("init", "--quiet", clone)
	for _, name := range []string{"origin", "upstream"} {
		dir := filepath.Join(root, name+".git")
		git("init", "--bare", "--quiet", dir)
		tree := git("-C", dir, "mktree") // empty
		c := git("-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.test", "commit-tree", tree, "-m", name)
		git("-C", dir, "update-ref", "refs/jaira/tickets/"+ticket.NewID(time.Now()), c)
		git("-C", clone, "remote", "add", name, dir)
	}
	return func(remote string) *Syncer {
		s, err := ticket.At(clone)
		if err != nil {
			t.Fatal(err)
		}
		return New(s, remote, "ada")
	}
}

// A board that stays open goes on with the remote it knew while the setting
// changes beside it. The mark names the remote whose refs are here, whoever
// fetched last.
func TestTheMarkNamesTheRemoteFetchedLast(t *testing.T) {
	open := twoRemotes(t)
	board := open("origin")
	for _, y := range []*Syncer{board, open("upstream"), board, open("upstream")} {
		if err := y.Repo.Fetch(); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"origin", "upstream"} {
			if got, want := open(name).readFetchMark() == hasFetched, name == y.Repo.RemoteName(); got != want {
				t.Errorf("after a fetch from %s, %s counts as fetched: %v", y.Repo.RemoteName(), name, got)
			}
		}
	}
}

// A fetch that worked is not taken back by whoever failed beside it.
func TestAFailedTryDoesNotTakeBackAFetch(t *testing.T) {
	open := twoRemotes(t)
	y := open("origin")
	if !y.NeverFetched() {
		t.Fatal("a fresh clone counts as fetched")
	}
	if err := open("origin").Repo.Fetch(); err != nil {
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

// Two first commands at once: the one that waits for the other's fetch has it.
func TestTwoFirstFetchesBothSeeTheRefs(t *testing.T) {
	open := twoRemotes(t)
	got := make(chan error, 2)
	for range 2 {
		y := open("origin")
		go func() {
			came, err := y.FirstFetch(time.Minute)
			if err == nil && !came && !y.Repo.HasRefs() {
				err = errors.New("nothing missing, and no refs here")
			}
			got <- err
		}()
	}
	for range 2 {
		if err := <-got; err != nil {
			t.Error(err)
		}
	}
}

// A command killed while it waited had the one try: the next asks nothing.
func TestAKilledFirstFetchIsNotTriedAgain(t *testing.T) {
	open := twoRemotes(t)
	if err := open("origin").setFetchMark(firstTrying); err != nil {
		t.Fatal(err)
	}
	y := open("origin")
	if _, err := y.FirstFetch(time.Minute); !errors.Is(err, ErrNotFetched) {
		t.Errorf("err %v, want ErrNotFetched", err)
	}
	if y.Repo.HasRefs() {
		t.Error("it fetched again")
	}
}

// Where the mark cannot be written no fetch could end the line, so refs that
// are here count as fetched.
func TestWithoutAMarkTheRefsSayIt(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a directory this user cannot write")
	}
	for _, before := range []string{"", notFetched, firstFailed} {
		open := twoRemotes(t)
		y := open("origin")
		if before != "" {
			if err := y.setFetchMark(before); err != nil {
				t.Fatal(err)
			}
		}
		dir := filepath.Dir(y.fetchMark())
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(dir, 0o755) })
		if !open("origin").NeverFetched() {
			t.Errorf("mark %q: no refs, and nothing says so", before)
		}
		if err := y.Repo.Fetch(); err != nil {
			t.Fatal(err)
		}
		if open("origin").NeverFetched() {
			t.Errorf("mark %q: said to be missing after a fetch that worked", before)
		}
	}
}
