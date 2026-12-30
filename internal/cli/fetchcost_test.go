package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/bgrun"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

// gitCallsIn is what gitCalls finds in log for fn alone.
func gitCallsIn(t *testing.T, log string, fn func()) []string {
	t.Helper()
	if err := os.Remove(log); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	fn()
	return gitCalls(t, log)
}

// putOnRemote writes a ref with one file each into the bare repository, in one
// git process.
func putOnRemote(t *testing.T, bare string, files map[string][2]string) {
	t.Helper()
	var in strings.Builder
	for ref, f := range files {
		fmt.Fprintf(&in, "commit %s\ncommitter t <t@example.test> 1700000000 +0000\ndata 1\nx\nM 100644 inline %s\ndata %d\n%s\n",
			ref, f[0], len(f[1]), f[1])
	}
	cmd := exec.Command("git", "-C", bare, "fast-import", "--quiet")
	cmd.Stdin = strings.NewReader(in.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fast-import: %v\n%s", err, out)
	}
}

// A fetch that brings nothing new costs the same number of git processes on a
// board of 10 tickets and on one of 300. Every kind of thing a fetch looks at
// grows here, because each had a loop of its own that asked git per item:
// tickets assigned to me and to others, tickets filed away here, milestones.
func TestAFetchStartsTheSameNumberOfGitProcessesOnABigBoard(t *testing.T) {
	ada, _ := twoBoards(t)
	bare := filepath.Join(filepath.Dir(ada), "board.git")
	log := countGit(t, false)
	made := 0
	grow := func(to int) {
		files := map[string][2]string{}
		archive := filepath.Join(ada, ".jaira", "archive")
		if err := os.MkdirAll(archive, 0o755); err != nil {
			t.Fatal(err)
		}
		for ; made < to; made++ {
			id := ticket.NewID(time.Now())
			who := []string{"ada", "grace", "ada@example.test"}[made%3]
			files[gitref.RefName(id)] = [2]string{id + ".md",
				fmt.Sprintf("---\nid: %s\ntitle: t%d\nstatus: todo\nassignee: %s\n---\n", id, made, who)}
			ms := fmt.Sprintf("K%05d", made)
			files[gitref.MilestoneRefName(ms)] = [2]string{fmt.Sprintf("round %d-%s.md", made, ms),
				fmt.Sprintf("# round %d\n", made)}
			gone := ticket.NewID(time.Now())
			if err := os.WriteFile(filepath.Join(archive, gone+"-gone.md"),
				[]byte("---\nid: "+gone+"\ntitle: gone\nstatus: done\n---\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		putOnRemote(t, bare, files)
	}
	fetch := func() (out string) {
		var err error
		if out, err = runCLI(t, ada, "fetch", "--json", "--quiet"); err != nil {
			t.Fatalf("fetch: %v\n%s", err, out)
		}
		return out
	}
	measure := func(n int) []string {
		grow(n)
		fetch() // brings the new ones; the next has nothing to do
		var out string
		calls := gitCallsIn(t, log, func() { out = fetch() })
		var got struct {
			Arrivals []struct{ Mine, Changed bool }
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatal(err)
		}
		mine := 0
		for _, a := range got.Arrivals {
			if a.Changed {
				t.Error("a ticket that did not move is reported as changed")
			}
			if a.Mine {
				mine++
			}
		}
		if len(got.Arrivals) != n || mine != n-(n+1)/3 {
			t.Fatalf("%d tickets: %d arrived, %d mine", n, len(got.Arrivals), mine)
		}
		if ms, err := filepath.Glob(filepath.Join(ada, ".jaira", "milestones", "round *.md")); err != nil || len(ms) != n {
			t.Fatalf("%d milestones on disk, want %d (%v)", len(ms), n, err)
		}
		return calls
	}
	small, big := measure(10), measure(300)
	if len(small) != len(big) {
		t.Errorf("%d git processes with 10 tickets, %d with 300", len(small), len(big))
	}
	if len(big) > 27 {
		t.Errorf("%d git processes for a fetch with nothing new:\n%s", len(big), strings.Join(big, "\n"))
	}
}

// While one background fetch of a repository runs, no second one works: not
// from the same tree, not from another worktree and not from 'jaira web'. The
// one a person types runs regardless.
func TestOneBackgroundFetchPerRepository(t *testing.T) {
	ada, _ := twoBoards(t)
	gitRun(t, ada, "commit", "--quiet", "--allow-empty", "-m", "start")
	wt := filepath.Join(filepath.Dir(ada), "wt")
	gitRun(t, ada, "worktree", "add", "--quiet", "-b", "feat/x", wt)
	if out, err := runCLI(t, wt, "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	log := countGit(t, false)
	// A background fetch that finds another one running says so and does nothing.
	fetches := func(dir string, args ...string) (n int) {
		for _, c := range gitCallsIn(t, log, func() {
			if out, err := runCLI(t, dir, append([]string{"fetch", "--quiet"}, args...)...); err != nil && !errors.Is(err, errFetchRunning) {
				t.Fatalf("fetch: %v\n%s", err, out)
			}
		}) {
			if strings.HasPrefix(c, "fetch ") {
				n++
			}
		}
		return n
	}

	if n := fetches(wt, "--background"); n != 1 {
		t.Fatalf("a background fetch with none running fetched %d times", n)
	}
	mustCLI(t, ada, "list")
	release, ok := refs.HoldFetch(0) // the fetch that runs, in the main tree
	if !ok {
		t.Fatal("the lock was still held after the fetch ended")
	}
	for _, dir := range []string{ada, wt} {
		if n := fetches(dir, "--background"); n != 0 {
			t.Errorf("a second background fetch ran in %s", filepath.Base(dir))
		}
		if n := fetches(dir); n != 1 {
			t.Errorf("a typed fetch in %s fetched %d times", filepath.Base(dir), n)
		}
		// The one 'jaira web' starts waits for its turn; out of patience it
		// must not call it a success: the page shows when it last fetched.
		if out, err := runCLI(t, dir, append(webFetchArgs, "--wait", "50ms")...); !errors.Is(err, errFetchRunning) {
			t.Errorf("the fetch of jaira web in %s: %v, want %v\n%s", filepath.Base(dir), err, errFetchRunning, out)
		}
		// And a due task neither starts nor counts as run.
		stamp := filepath.Join(refs.RepoState(), "fetch.json")
		_ = os.Remove(stamp)
		refs.SpawnFetch(refs.RepoState(), dir, time.Nanosecond)
		if _, err := os.Stat(stamp); err == nil {
			t.Errorf("a fetch was started from %s", filepath.Base(dir))
		}
	}
	time.AfterFunc(500*time.Millisecond, release)
	if n := fetches(ada, webFetchArgs[1:]...); n != 1 {
		t.Errorf("the fetch of jaira web, let in while it waited, fetched %d times", n)
	}
	if bgrun.Held(filepath.Join(refs.RepoState(), "fetch.lock")) {
		t.Error("the lock outlived its holder")
	}
	if n := fetches(wt, "--background"); n != 1 {
		t.Errorf("after it ended a background fetch fetched %d times", n)
	}
}

// Without a network a fetch is no error to whoever typed it, but 'jaira web'
// must hear of it: its page would say it had just fetched.
func TestTheFetchOfJairaWebFailsWhereTheRemoteWasNotReached(t *testing.T) {
	ada, _ := twoBoards(t)
	if out, err := runCLI(t, ada, webFetchArgs...); err != nil {
		t.Fatalf("with a remote: %v\n%s", err, out)
	}
	gitRun(t, ada, "remote", "set-url", "origin", "http://127.0.0.1:1/none")
	if out, err := runCLI(t, ada, "fetch", "--background"); err != nil {
		t.Errorf("any other background fetch: %v\n%s", err, out)
	}
	if out, err := runCLI(t, ada, webFetchArgs...); !errors.Is(err, gitref.ErrOffline) {
		t.Errorf("the fetch of jaira web: %v, want %v\n%s", err, gitref.ErrOffline, out)
	}
}
