package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/ticket"
)

// freshClone is a remote with two tickets and a milestone on refs, and a clone
// of it in which no jaira command has run: a teammate's first minute.
func freshClone(t *testing.T) (clone, bare string) {
	t.Helper()
	ada := cloneWithRemotes(t, "")
	ticketIn(t, ada, "first")
	mustCLI(t, ada, "create", "second")
	if out, err := runAndSend(t, ada, "milestone", "create", "round-one"); err != nil {
		t.Fatalf("milestone: %v\n%s", err, out)
	}
	bare = strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
	return emptyClone(t, bare, filepath.Join(filepath.Dir(ada), "grace")), bare
}

func emptyClone(t *testing.T, bare, dir string) string {
	t.Helper()
	gitRun(t, filepath.Dir(bare), "clone", "--quiet", bare, dir)
	gitRun(t, dir, "config", "user.name", "grace")
	gitRun(t, dir, "config", "user.email", "grace@example.test")
	if err := os.MkdirAll(filepath.Join(dir, ".jaira", "tickets"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// said runs a command and gives back its stdout and what it wrote to stderr.
func said(t *testing.T, dir string, args ...string) (out, stderr string) {
	t.Helper()
	stderr = stderrOf(t, func() {
		var err error
		if out, err = runCLI(t, dir, args...); err != nil {
			t.Errorf("jaira %v: %v\n%s", args, err, out)
		}
	})
	return out, stderr
}

func networkCalls(calls []string) (out []string) {
	for _, c := range calls {
		if sub, _, _ := strings.Cut(c, " "); slices.Contains([]string{"fetch", "push", "ls-remote", "pull"}, sub) {
			out = append(out, c)
		}
	}
	return out
}

const missing = "tickets may be missing here"

// A clone does not bring refs/jaira/*. Whatever the first command is, it shows
// what everybody else sees, and no later one asks the network again.
func TestTheFirstCommandInAFreshCloneShowsTheWholeBoard(t *testing.T) {
	for _, tc := range []struct {
		name   string
		args   []string
		want   []string
		oldGit bool // before 2.31, without --path-format
	}{
		{"list", []string{"list"}, []string{"first", "second"}, false},
		{"list --json", []string{"list", "--json"}, []string{"first", "second"}, false},
		{"milestone ls", []string{"milestone", "ls"}, []string{"round-one"}, false},
		{"list, git before 2.31", []string{"list"}, []string{"first", "second"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clone, _ := freshClone(t)
			log := countGit(t, tc.oldGit)
			var out, stderr string
			first := gitCallsIn(t, log, func() { out, stderr = said(t, clone, tc.args...) })
			for _, w := range tc.want {
				if !strings.Contains(out, w) {
					t.Errorf("%q is not shown:\n%s", w, out)
				}
			}
			if strings.Contains(stderr, missing) {
				t.Errorf("nothing is missing, and it says so:\n%s", stderr)
			}
			if n := networkCalls(first); len(n) != 1 {
				t.Errorf("the first command asks the network %d times, want once: %v", len(n), n)
			}
			if n := networkCalls(gitCallsIn(t, log, func() { said(t, clone, tc.args...) })); len(n) != 0 {
				t.Errorf("the second command asks the network: %v", n)
			}
		})
	}
}

// A milestone file from before IDs in the clone is left as it is by a command
// that only reads, and hides none of the milestones that came on refs.
func TestAnOldMilestoneFileHidesNoneFromTheRefs(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"milestone ls", "round-one"},
		{"list --milestone round-one", ""},
		{"logbook round-one", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clone, _ := freshClone(t)
			const old = "---\ncolor: 45\n---\n\n# old-plan\n"
			oldMilestoneFiles(t, clone, map[string]string{"old-plan.md": old})
			out, stderr := said(t, clone, strings.Fields(tc.name)...)
			if !strings.Contains(out, tc.want) || strings.Contains(out+stderr, "unknown") {
				t.Errorf("round-one is not found:\n%s%s", out, stderr)
			}
			if strings.HasPrefix(tc.name, "logbook") {
				return // a write, which moves old files
			}
			b, err := os.ReadFile(filepath.Join(milestone.Dir(clone), "old-plan.md"))
			if err != nil || string(b) != old {
				t.Errorf("a command that only reads changed old-plan.md: %v\n%s", err, b)
			}
			if names := milestoneDirNames(t, clone); !strings.Contains(names, "round-one-") {
				t.Errorf("round-one has no file: %s", names)
			}
		})
	}
}

// The people list comes with the first fetch: a first command that writes does
// it under the name the list has for this person, not under git's, and the first
// whoami says that name.
func TestTheFirstWriteInAFreshCloneUsesTheListedName(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada := cloneWithRemotes(t, "")
	ticketIn(t, ada, "first")
	mustCLI(t, ada, "people", "alias", "Grace Hopper", "grace")
	bare := strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
	asks := emptyClone(t, bare, filepath.Join(filepath.Dir(ada), "asks"))
	if who := jsonCLI(t, asks, "whoami")["identity"]; who != "Grace Hopper" {
		t.Errorf("the first whoami says %v", who)
	}
	clone := emptyClone(t, bare, filepath.Join(filepath.Dir(ada), "grace"))
	if out, err := runAndSend(t, clone, "create", "hers"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	rows, _ := jsonCLI(t, clone, "list")["tickets"].([]any)
	for _, r := range rows {
		row := r.(map[string]any)
		if row["title"] != "hers" {
			continue
		}
		ref := gitref.Prefix + row["id"].(string)
		if raw := gitOut(t, clone, "grep", "-h", "^creator:", ref); !strings.Contains(raw, "Grace Hopper") {
			t.Errorf("written as %s", raw)
		}
		if who := gitOut(t, clone, "log", "-1", "--format=%an", ref); strings.TrimSpace(who) != "Grace Hopper" {
			t.Errorf("the ref is committed by %s", who)
		}
		return
	}
	t.Errorf("the new ticket is not listed: %v", rows)
}

// A remote no jaira has written to yet is asked once as well, not by every
// command until somebody writes the first ticket.
func TestARemoteWithoutTicketsIsAskedOnce(t *testing.T) {
	clone := cloneWithRemotes(t, "")
	mustCLI(t, clone, "init")
	log := countGit(t, false)
	n := networkCalls(gitCallsIn(t, log, func() {
		for range 3 {
			if _, stderr := said(t, clone, "list"); strings.Contains(stderr, missing) {
				t.Errorf("nothing is missing, and it says so:\n%s", stderr)
			}
		}
	}))
	if len(n) != 1 {
		t.Errorf("three commands asked the network %d times: %v", len(n), n)
	}
}

// Without the remote every command says in one line that tickets may be
// missing, and only the first waits for it. The line ends with the first fetch
// that works, not with the first ref: one's own ticket, sent later, is a ref too.
func TestAnUnreachableRemoteIsSaidUntilAFetchWorked(t *testing.T) {
	clone, bare := freshClone(t)
	if err := os.Rename(bare, bare+".away"); err != nil {
		t.Fatal(err)
	}
	log := countGit(t, false)
	said(t, clone, "lanes") // sets the lanes up, and says so
	if err := os.RemoveAll(filepath.Join(clone, ".git", "jaira")); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		var stderr string
		n := networkCalls(gitCallsIn(t, log, func() { _, stderr = said(t, clone, "list") }))
		if strings.Count(stderr, missing) != 1 || strings.Count(stderr, "\n") != 1 || !strings.Contains(stderr, "'jaira fetch' gets them") {
			t.Errorf("command %d: want one line that names 'jaira fetch', got:\n%s", i+1, stderr)
		}
		if want := max(0, 1-i); len(n) != want {
			t.Errorf("command %d asked the network %d times, want %d: %v", i+1, len(n), want, n)
		}
	}
	_, stderr := said(t, clone, "list", "--json")
	var line struct{ Warning, Run string }
	if err := json.Unmarshal([]byte(stderr), &line); err != nil || line.Warning != "not_fetched" || line.Run != "jaira fetch" {
		t.Errorf("--json: %v in %q", err, stderr)
	}

	if err := os.Rename(bare+".away", bare); err != nil {
		t.Fatal(err)
	}
	// Sent and nothing fetched: what a flush does with a write that waited.
	id := ticket.NewID(time.Now())
	if _, err := (&gitref.Repo{Dir: clone}).Write(id, []byte("---\nid: "+id+"\ntitle: my own\nstatus: todo\n---\n"), ""); err != nil {
		t.Fatal(err)
	}
	if _, stderr := said(t, clone, "list"); !strings.Contains(stderr, missing) {
		t.Error("one ticket of my own ended the line, the others are still missing")
	}
	if _, stderr := said(t, clone, "fetch"); strings.Contains(stderr, missing) {
		t.Errorf("said after a fetch that worked:\n%s", stderr)
	}
	out, stderr := said(t, clone, "list")
	if strings.Contains(stderr, missing) || !strings.Contains(out, "first") || !strings.Contains(out, "second") {
		t.Errorf("after the fetch:\n%s\n%s", out, stderr)
	}
}

// Scripts read the gate's two streams as one answer: an installed land.sh
// offered a merge the gate had refused because of the line before it.
func TestThePRGateKeepsQuietAboutMissingTickets(t *testing.T) {
	clone, bare := freshClone(t)
	if err := os.Rename(bare, bare+".away"); err != nil {
		t.Fatal(err)
	}
	said(t, clone, "lanes") // sets the lanes up, and says so
	stderr := stderrOf(t, func() {
		if _, err := runCLI(t, clone, "--json", "roles", "pr-gate", "--merge", "HEAD"); err == nil {
			t.Error("the gate let a branch without a ticket through")
		}
	})
	if strings.Contains(stderr, "not_fetched") {
		t.Errorf("said by the gate:\n%s", stderr)
	}
	if _, stderr := said(t, clone, "list"); !strings.Contains(stderr, missing) {
		t.Error("the next command does not say it any more")
	}
}

// 'jaira fetch' without a network is no error, so it has to say that it got
// nothing.
func TestAFetchWithoutANetworkSaysThatTicketsMayBeMissing(t *testing.T) {
	clone, _ := freshClone(t)
	gitRun(t, clone, "remote", "set-url", "origin", "http://127.0.0.1:1/none")
	if _, stderr := said(t, clone, "fetch"); strings.Count(stderr, missing) != 1 {
		t.Errorf("not said:\n%s", stderr)
	}
}

// JAIRA_NO_FETCH turns the fetch off, not the line, and does not use up the
// one try.
func TestWithTheFetchSwitchedOffTheLineRemains(t *testing.T) {
	clone, _ := freshClone(t)
	t.Setenv("JAIRA_NO_FETCH", "1")
	log := countGit(t, false)
	n := networkCalls(gitCallsIn(t, log, func() {
		if _, stderr := said(t, clone, "list"); strings.Count(stderr, missing) != 1 {
			t.Errorf("not said:\n%s", stderr)
		}
	}))
	if len(n) != 0 {
		t.Errorf("asked the network: %v", n)
	}
	t.Setenv("JAIRA_NO_FETCH", "")
	if out, _ := said(t, clone, "list"); !strings.Contains(out, "second") {
		t.Errorf("not fetched once it was allowed:\n%s", out)
	}
}

// What is remembered belongs to the clone and to the remote it uses: neither a
// new clone at the path of an old one nor another remote takes it over.
func TestTheFirstFetchIsRememberedPerCloneAndRemote(t *testing.T) {
	clone, bare := freshClone(t)
	said(t, clone, "list")
	if err := os.RemoveAll(clone); err != nil {
		t.Fatal(err)
	}
	emptyClone(t, bare, clone)
	if out, _ := said(t, clone, "list"); !strings.Contains(out, "second") {
		t.Errorf("a second clone at the same path shows:\n%s", out)
	}

	// origin is a fork without tickets, the board is on upstream.
	fork := filepath.Join(filepath.Dir(bare), "fork.git")
	gitRun(t, filepath.Dir(bare), "init", "--bare", "--quiet", fork)
	mine := emptyClone(t, fork, filepath.Join(filepath.Dir(bare), "mine"))
	if out, _ := said(t, mine, "list"); strings.Contains(out, "second") {
		t.Fatal("the fork has tickets, so this proves nothing")
	}
	gitRun(t, mine, "remote", "add", "upstream", bare)
	gitRun(t, mine, "config", "jaira.remote", "upstream")
	if out, _ := said(t, mine, "list"); !strings.Contains(out, "second") {
		t.Errorf("after the board's remote was set:\n%s", out)
	}
}

// Refs that came from a fork say nothing about the board's own remote. No command asks the network for it, a clone with refs
// being a normal start; each says so until a fetch has worked.
func TestAnotherRemoteIsNotTakenAsFetched(t *testing.T) {
	_, bare := freshClone(t)
	fork := filepath.Join(filepath.Dir(bare), "fork.git")
	gitRun(t, filepath.Dir(bare), "init", "--bare", "--quiet", fork)
	mine := emptyClone(t, fork, filepath.Join(filepath.Dir(bare), "mine"))
	said(t, mine, "list")
	if out, err := runAndSend(t, mine, "create", "in the fork"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	gitRun(t, mine, "remote", "add", "upstream", bare)
	gitRun(t, mine, "config", "jaira.remote", "upstream")
	log := countGit(t, false)
	n := networkCalls(gitCallsIn(t, log, func() {
		for range 2 {
			if _, stderr := said(t, mine, "list"); strings.Count(stderr, missing) != 1 {
				t.Errorf("not said:\n%s", stderr)
			}
		}
	}))
	if len(n) != 0 {
		t.Errorf("asked the network: %v", n)
	}
	said(t, mine, "fetch")
	if out, stderr := said(t, mine, "list"); strings.Contains(stderr, missing) || !strings.Contains(out, "second") {
		t.Errorf("after the fetch:\n%s\n%s", out, stderr)
	}
}

// A dry run promised to write nothing, and a fetch writes milestone files.
func TestADryRunInAFreshCloneWritesNothing(t *testing.T) {
	clone, _ := freshClone(t)
	if _, stderr := said(t, clone, "update", "--dry-run"); strings.Count(stderr, missing) != 1 {
		t.Errorf("not said:\n%s", stderr)
	}
	if ms, _ := filepath.Glob(filepath.Join(clone, ".jaira", "milestones", "*")); len(ms) != 0 {
		t.Errorf("a dry run wrote %v", ms)
	}
	if out, _ := said(t, clone, "milestone", "ls"); !strings.Contains(out, "round-one") {
		t.Errorf("the next command did not fetch:\n%s", out)
	}
}

// Every worktree of a clone shares its refs, so one fetch serves them all.
func TestAWorktreeOfAFetchedCloneAsksNothing(t *testing.T) {
	clone, _ := freshClone(t)
	said(t, clone, "list")
	gitRun(t, clone, "commit", "--quiet", "--allow-empty", "-m", "x")
	wt := filepath.Join(filepath.Dir(clone), "wt")
	gitRun(t, clone, "worktree", "add", "--quiet", wt)
	if err := os.MkdirAll(filepath.Join(wt, ".jaira", "tickets"), 0o755); err != nil {
		t.Fatal(err)
	}
	log := countGit(t, false)
	if n := networkCalls(gitCallsIn(t, log, func() { said(t, wt, "list") })); len(n) != 0 {
		t.Errorf("asked the network: %v", n)
	}
}
