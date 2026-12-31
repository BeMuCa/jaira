package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// shipRig is a repository with two shipped tickets, each with a commit on its
// own branch off main.
func shipRig(t *testing.T) (dir, a, b string, git func(...string) string) {
	t.Helper()
	dir = t.TempDir()
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("JAIRA_USER", "ada")
	git = func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	git("config", "user.name", "t")
	git("config", "user.email", "t@t")
	mustCLI(t, dir, "init")
	a = handleOf(createTicket(t, dir, "first"))
	b = handleOf(createTicket(t, dir, "second"))
	mustCLI(t, dir, "ship", "create", "s1", a, b)
	write := func(file, text string) {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("base.txt", "base\n")
	git("add", "base.txt")
	git("commit", "-qm", "chore: base")
	return dir, a, b, git
}

func shipCommit(t *testing.T, dir string, git func(...string) string, id, file, text string) {
	t.Helper()
	git("checkout", "-q", "-B", "feat/"+strings.ToLower(id), "main")
	if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", file)
	git("commit", "-qm", "feat("+id+"): work", "--author", "Author "+id+" <a@x>")
	git("checkout", "-q", "main")
}

func TestShipBranchMergesTheMembersWithoutSquash(t *testing.T) {
	dir, a, b, git := shipRig(t)
	shipCommit(t, dir, git, a, "a.txt", "a\n")
	shipCommit(t, dir, git, b, "b.txt", "b\n")

	got := jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
	if got["branch"] != "jaira-ship-s1" || got["merged"] != true {
		t.Fatalf("got %v", got)
	}
	log := git("log", "--format=%an %s", "main..jaira-ship-s1")
	for _, want := range []string{"Author " + a + " feat(" + a + "): work", "Author " + b + " feat(" + b + "): work"} {
		if !strings.Contains(log, want) {
			t.Errorf("log misses %q:\n%s", want, log)
		}
	}
	tip := git("rev-parse", "jaira-ship-s1")
	jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
	if again := git("rev-parse", "jaira-ship-s1"); again != tip {
		t.Errorf("a second run wrote again: %s -> %s", tip, again)
	}

	// One came back: it is taken out, and the next branch is without it.
	mustCLI(t, dir, "ship", "rm", "s1", b)
	got = jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
	if got["branch"] != "feat/"+strings.ToLower(a) {
		t.Errorf("the one left ships on %v, want its own branch", got["branch"])
	}
}

func TestShipBranchConflictNamesBothTickets(t *testing.T) {
	dir, a, b, git := shipRig(t)
	shipCommit(t, dir, git, a, "same.txt", "a\n")
	shipCommit(t, dir, git, b, "same.txt", "b\n")

	out, err := runCLI(t, dir, "ship", "branch", "s1", "--base", "main")
	if err == nil {
		t.Fatalf("merged two conflicting branches: %s", out)
	}
	for _, want := range []string{"conflict between " + a + " and " + b, "same.txt"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q misses %q", err, want)
		}
	}
}

func TestShipAcceptNamesEveryTicketBeforeItMoves(t *testing.T) {
	dir, a, b, _ := shipRig(t)
	out, err := runCLI(t, dir, "ship", "accept", "s1")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{a, "first", b, "second", "nothing moved"} {
		if !strings.Contains(out, want) {
			t.Errorf("list misses %q:\n%s", want, out)
		}
	}
	if jsonOf(t, dir, "ship", "show", "s1")["done"].(float64) != 0 {
		t.Error("listing moved a ticket")
	}
}

func handleOf(id string) string { return id[len(id)-6:] }

func TestShipAcceptRefusesWhatDoesNotWaitForAcceptance(t *testing.T) {
	dir, _, _, _ := shipRig(t)
	out, err := runCLI(t, dir, "ship", "accept", "s1", "--yes")
	if err == nil || !strings.Contains(err.Error(), "nothing moved") {
		t.Fatalf("accepted tickets from the backlog: %v\n%s", err, out)
	}
}

func TestShipBranchIsReusedAndTakesTheNewerCopy(t *testing.T) {
	dir, a, b, git := shipRig(t)
	shipCommit(t, dir, git, a, "a.txt", "a\n")
	shipCommit(t, dir, git, b, "b.txt", "b\n")
	// A member's branch may name a ticket that is not in the shipment.
	git("checkout", "-q", "feat/"+strings.ToLower(a))
	git("commit", "-q", "--allow-empty", "-m", "fix(ZZZ999): follow-up")
	git("checkout", "-q", "main")
	jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
	if got := jsonOf(t, dir, "ship", "branch", "s1", "--base", "main"); got["branch"] != "jaira-ship-s1" {
		t.Errorf("a second run took %v", got["branch"])
	}
	// A worker elsewhere pushed: the remote's copy is ahead of the local one.
	git("remote", "add", "origin", dir)
	feat := "feat/" + strings.ToLower(b)
	git("checkout", "-q", "-b", "elsewhere", feat)
	git("commit", "-q", "--allow-empty", "-m", "fix("+b+"): after review")
	git("update-ref", "refs/remotes/origin/"+feat, "HEAD")
	git("checkout", "-q", "main")
	git("branch", "-q", "-D", "elsewhere")
	jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
	if log := git("log", "--format=%s", "main..jaira-ship-s1"); !strings.Contains(log, "after review") {
		t.Errorf("the pushed fix is missing:\n%s", log)
	}
}

func TestShipAcceptAsJSONIsOneDocument(t *testing.T) {
	dir, _, _, _ := shipRig(t)
	got := jsonOf(t, dir, "ship", "accept", "s1")
	if len(got["tickets"].([]any)) != 2 {
		t.Errorf("got %v", got)
	}
}

func TestShipBranchRunTwiceKeepsAMemberOnABranchNotNamedAfterIt(t *testing.T) {
	dir, a, b, git := shipRig(t)
	shipCommit(t, dir, git, a, "a.txt", "a\n")
	shipCommit(t, dir, git, b, "b.txt", "b\n")
	git("branch", "-m", "feat/"+strings.ToLower(b), "fix-second")
	jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
	// The merge commit Combine wrote is now newer than the member's own.
	time.Sleep(1100 * time.Millisecond)
	got := jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
	if got["branch"] != "jaira-ship-s1" || got["without"] != nil {
		t.Errorf("second run: %v", got)
	}
}

// What is merged gets pushed, so nothing is guessed.
func TestShipBranchPicksNoBranchByGuess(t *testing.T) {
	dir, a, b, git := shipRig(t)
	shipCommit(t, dir, git, a, "a.txt", "a\n")
	shipCommit(t, dir, git, b, "b.txt", "b\n")
	// Another remote's branch of that name is not read.
	git("checkout", "-q", "-b", "junk", "main")
	git("commit", "-q", "--allow-empty", "-m", "private")
	git("update-ref", "refs/remotes/contrib/try/"+strings.ToLower(b), "HEAD")
	git("checkout", "-q", "main")
	git("branch", "-q", "-D", "junk")
	jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
	if log := git("log", "--format=%s", "main..jaira-ship-s1"); strings.Contains(log, "private") {
		t.Errorf("another remote's commit was merged:\n%s", log)
	}
	// Two local branches named after one ticket: refused, both named.
	git("branch", "backup/"+strings.ToLower(a), "feat/"+strings.ToLower(a))
	out, err := runCLI(t, dir, "ship", "branch", "s1", "--base", "main")
	if err == nil || !strings.Contains(err.Error(), "several branches") {
		t.Errorf("picked one of two: %v %s", err, out)
	}
}

// Whatever branch is picked, work of a member that is not in the result stops
// the run and is named.
func TestShipBranchRefusesToLeaveWorkOut(t *testing.T) {
	for name, hide := range map[string]func(git func(...string) string, a, b string){
		// B's own work is only on origin; a local branch of A holds one of B's.
		"own branch on origin": func(git func(...string) string, a, b string) {
			git("update-ref", "refs/remotes/origin/feat/"+b, "feat/"+b)
			git("branch", "-q", "-D", "feat/"+b)
			git("checkout", "-q", "feat/"+a)
			git("commit", "-q", "--allow-empty", "-m", "fix("+strings.ToUpper(b)+"): aside")
			git("checkout", "-q", "main")
		},
		// A remote that is not origin is one commit ahead.
		"newer on another remote": func(git func(...string) string, a, b string) {
			git("checkout", "-q", "-b", "elsewhere", "feat/"+b)
			git("commit", "-q", "--allow-empty", "-m", "fix("+strings.ToUpper(b)+"): second half")
			git("update-ref", "refs/remotes/upstream/feat/"+b, "HEAD")
			git("checkout", "-q", "main")
			git("branch", "-q", "-D", "elsewhere")
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir, a, b, git := shipRig(t)
			shipCommit(t, dir, git, a, "a.txt", "a\n")
			shipCommit(t, dir, git, b, "b.txt", "b\n")
			hide(git, strings.ToLower(a), strings.ToLower(b))
			out, err := runCLI(t, dir, "ship", "branch", "s1", "--base", "main")
			if err == nil || !strings.Contains(err.Error(), "leave out") || !strings.Contains(err.Error(), "("+b+")") {
				t.Fatalf("%v %s", err, out)
			}
			if _, err := exec.Command("git", "-C", dir, "rev-parse", "--verify", "-q", "jaira-ship-s1").Output(); err == nil {
				t.Error("a branch that lacks work was written")
			}
		})
	}
}

// A fix committed on the combined branch itself is not dropped with it.
func TestShipBranchRefusesToDropAFixOnTheCombinedBranch(t *testing.T) {
	dir, a, b, git := shipRig(t)
	shipCommit(t, dir, git, a, "a.txt", "a\n")
	shipCommit(t, dir, git, b, "b.txt", "b\n")
	jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
	git("checkout", "-q", "jaira-ship-s1")
	git("commit", "-q", "--allow-empty", "-m", "fix("+a+"): review answered")
	git("checkout", "-q", "main")
	mustCLI(t, dir, "ship", "rm", "s1", b)
	out, err := runCLI(t, dir, "ship", "branch", "s1", "--base", "main")
	if err == nil || !strings.Contains(err.Error(), "review answered") {
		t.Fatalf("%v %s", err, out)
	}
}

// From signoff a person's own run accepts, and an agent's does not.
func TestShipAcceptFromSignoffIsThePersons(t *testing.T) {
	for name, person := range map[string]bool{"agent": false, "person": true, "person, the first blocked by the second": true} {
		t.Run(name, func(t *testing.T) {
			dir, a, b, git := shipRig(t)
			for _, id := range []string{a, b} {
				shipCommit(t, dir, git, id, id+".txt", "x\n")
				git("checkout", "-q", "main")
				mustCLI(t, dir, "set", id, "outcome-what=w", "outcome-why=y", "outcome-resolves=r")
				mustCLI(t, dir, "dod", id, "1", "--done", "--proof", "p")
				mustCLI(t, dir, "move", id, "--to", "signoff", "--force")
			}
			if strings.Contains(name, "blocked") {
				mustCLI(t, dir, "set", a, "blocked-by="+b)
			}
			// The gates ask for the commits: they are all on the shipment's branch.
			jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
			git("checkout", "-q", "jaira-ship-s1")
			was := atATerminal
			atATerminal = func() bool { return person }
			t.Cleanup(func() { atATerminal = was })
			if person {
				for _, k := range []string{"JAIRA_SESSION_ID", "CLAUDE_SESSION_ID", "CLAUDECODE"} {
					t.Setenv(k, "")
				}
			}
			out, err := runCLI(t, dir, "ship", "accept", "s1", "--yes")
			status := jsonOf(t, dir, "show", a)["status"]
			if person && (err != nil || status != "done") {
				t.Fatalf("status %v: %v\n%s", status, err, out)
			}
			if !person && (err == nil || status != "signoff") {
				t.Fatalf("an agent accepted: status %v %v\n%s", status, err, out)
			}
		})
	}
}

// Once merged into the base, a shipment is not missing its work.
func TestShipBranchSaysAShipmentHasArrived(t *testing.T) {
	dir, a, b, git := shipRig(t)
	shipCommit(t, dir, git, a, "a.txt", "a\n")
	shipCommit(t, dir, git, b, "b.txt", "b\n")
	jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
	git("checkout", "-q", "main")
	git("merge", "-q", "--no-ff", "-m", "merge", "jaira-ship-s1")
	for _, gone := range []bool{false, true} {
		if gone {
			git("branch", "-q", "-D", "feat/"+strings.ToLower(a), "feat/"+strings.ToLower(b), "jaira-ship-s1")
		}
		got := jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
		if got["arrived"] != true || got["branch"] != "main" || got["without"] != nil {
			t.Errorf("branches gone %v: %v", gone, got)
		}
	}
}

// The combined branch goes on from origin's copy, never beside it.
func TestShipBranchGoesOnFromOriginsCopy(t *testing.T) {
	dir, a, b, git := shipRig(t)
	shipCommit(t, dir, git, a, "a.txt", "a\n")
	shipCommit(t, dir, git, b, "b.txt", "b\n")
	jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
	git("remote", "add", "origin", dir)
	git("checkout", "-q", "-b", "elsewhere", "jaira-ship-s1")
	git("commit", "-q", "--allow-empty", "-m", "fix("+a+"): after review")
	git("update-ref", "refs/remotes/origin/jaira-ship-s1", "HEAD")
	git("checkout", "-q", "main")
	git("branch", "-q", "-D", "elsewhere")
	for _, local := range []string{"behind", "gone"} {
		if local == "gone" {
			git("branch", "-q", "-D", "jaira-ship-s1")
		}
		got := jsonOf(t, dir, "ship", "branch", "s1", "--base", "main")
		if log := git("log", "--format=%s", "main.."+got["branch"].(string)); got["branch"] != "jaira-ship-s1" || !strings.Contains(log, "after review") {
			t.Errorf("local %s: %v\n%s", local, got, log)
		}
	}
}
