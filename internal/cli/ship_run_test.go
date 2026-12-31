package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/ticket"
)

// suiteNoBad is a full suite that is red exactly where the file bad is there.
const suiteNoBad = "git diff --exit-code 4b825dc642cb6eb9a060e54bf8d69288fbee4904 HEAD -- bad"

// suiteOn commits .jaira/ship-tests on main.
func suiteOn(t *testing.T, dir string, git func(...string) string, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".jaira", "ship-tests"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "-f", ".jaira/ship-tests")
	git("commit", "-qm", "chore: suite", "--", ".jaira/ship-tests")
}

func setTicket(t *testing.T, dir, handle, field, value string) {
	t.Helper()
	s := ticketStore(t, dir)
	cur, err := s.Load(handle)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Mutate(cur.ID, func(t *ticket.Ticket) error { return t.Doc().SetScalar(field, value) }); err != nil {
		t.Fatal(err)
	}
}

func shipOf(t *testing.T, dir, handle string) string {
	t.Helper()
	cur, err := ticketStore(t, dir).Load(handle)
	if err != nil {
		t.Fatal(err)
	}
	return cur.ShipsWith
}

// shipTestRig is shipRig with both tickets done and a commit each, the suite on.
func shipTestRig(t *testing.T, suite, fileA, fileB string) (dir, a, b string, git func(...string) string) {
	t.Helper()
	dir, a, b, git = shipRig(t)
	suiteOn(t, dir, git, suite+"\n")
	shipCommit(t, dir, git, a, fileA, "a\n")
	shipCommit(t, dir, git, b, fileB, "b\n")
	setTicket(t, dir, a, ticket.FieldStatus, "done")
	setTicket(t, dir, b, ticket.FieldStatus, "done")
	return dir, a, b, git
}

func TestShipTestIsOffWithoutTheFile(t *testing.T) {
	dir, _, _, _ := shipRig(t)
	out, err := runCLI(t, dir, "ship", "test", "s1", "--base", "main")
	if err == nil || !strings.Contains(err.Error(), "does not test a shipment") {
		t.Fatalf("got %v\n%s", err, out)
	}
}

func TestShipTestRunsOnceOverTheCommitThatIsMerged(t *testing.T) {
	dir, _, _, git := shipTestRig(t, "git rev-parse HEAD", "a.txt", "b.txt")
	out, err := runCLI(t, dir, "ship", "test", "s1", "--base", "main")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	head := git("rev-parse", "jaira-ship-s1")
	if !strings.Contains(out, "\n"+head+"\n") {
		t.Errorf("the suite did not run over %s:\n%s", head, out)
	}
	got := jsonOf(t, dir, "ship", "test", "s1", "--base", "main")
	if got["ran"] != false || got["green"] != head {
		t.Errorf("a second run: %v, want none, green at %s", got, head)
	}
	repo := &gitrepo.Repo{Dir: dir}
	members, err := shipMembers(ticketStore(t, dir), "s1")
	if err != nil {
		t.Fatal(err)
	}
	if sha := shipGreenAt(repo, members, "jaira-ship-s1"); sha != head {
		t.Errorf("noted %q, want %q", sha, head)
	}
	if sha := shipGreenAt(repo, members, "main"); sha != "" {
		t.Errorf("other code counts as tested: %q", sha)
	}
	if n := strings.Count(git("worktree", "list"), "\n"); n != 0 {
		t.Errorf("a worktree was left behind:\n%s", git("worktree", "list"))
	}
}

func TestShipTestFindTakesOutTheTicketThatTurnsItRed(t *testing.T) {
	for _, bad := range []int{0, 1, 2} {
		dir, a, b, git := shipRig(t)
		c := handleOf(createTicket(t, dir, "third"))
		mustCLI(t, dir, "ship", "add", "s1", c)
		suiteOn(t, dir, git, suiteNoBad+"\n")
		ids := []string{a, b, c}
		for i, id := range ids {
			file := "f" + id
			if i == bad {
				file = "bad"
			}
			shipCommit(t, dir, git, id, file, id+"\n")
			setTicket(t, dir, id, ticket.FieldStatus, "done")
		}

		out, err := runCLI(t, dir, "ship", "test", "s1", "--base", "main")
		if err == nil || !strings.Contains(err.Error(), "nothing was taken out") || shipOf(t, dir, ids[bad]) != "s1" {
			t.Fatalf("red without --find: %v\n%s", err, out)
		}
		out, err = runCLI(t, dir, "ship", "test", "s1", "--base", "main", "--find")
		if err == nil || !strings.Contains(err.Error(), "took "+ids[bad]+" out") {
			t.Fatalf("bad=%d: %v\n%s", bad, err, out)
		}
		for i, id := range ids {
			if want := map[bool]string{true: "", false: "s1"}[i == bad]; shipOf(t, dir, id) != want {
				t.Errorf("bad=%d: %s is in %q, want %q", bad, id, shipOf(t, dir, id), want)
			}
		}
		if out, err := runCLI(t, dir, "ship", "test", "s1", "--base", "main"); err != nil {
			t.Fatalf("bad=%d: the rest does not go on: %v\n%s", bad, err, out)
		}
	}
}

func TestShipTestBlamesNoTicketForARedBaseOrASuiteThatDoesNotStart(t *testing.T) {
	for suite, want := range map[string]string{
		"git rev-parse --verify --quiet nothing": "no ticket is blamed",
		"no-such-command-jaira":                  "did not give a result",
	} {
		dir, a, b, _ := shipTestRig(t, suite, "a.txt", "b.txt")
		out, err := runCLI(t, dir, "ship", "test", "s1", "--base", "main", "--find")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: %v\n%s", suite, err, out)
		}
		if shipOf(t, dir, a) != "s1" || shipOf(t, dir, b) != "s1" {
			t.Errorf("%s: a ticket was taken out", suite)
		}
	}
}

func TestShipTestFindOnOneSharedBranchSaysWhatToRevert(t *testing.T) {
	dir, a, b, git := shipRig(t)
	suiteOn(t, dir, git, suiteNoBad+"\n")
	git("checkout", "-q", "-b", "feat/"+strings.ToLower(a), "main")
	for file, id := range map[string]string{"a.txt": a, "bad": b} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", file)
		git("commit", "-qm", "feat("+id+"): work")
	}
	git("checkout", "-q", "main")
	setTicket(t, dir, a, ticket.FieldStatus, "done")
	setTicket(t, dir, b, ticket.FieldStatus, "done")

	out, err := runCLI(t, dir, "ship", "test", "s1", "--base", "main", "--find")
	if err == nil || !strings.Contains(err.Error(), "took "+b+" out") || !strings.Contains(err.Error(), "drop them from that branch first") {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestShipTestLeavesWithoutTheUnfinishedOnceTheWaitIsOver(t *testing.T) {
	rig := func(config string) (dir string, ids []string) {
		dir, a, b, git := shipRig(t)
		c := handleOf(createTicket(t, dir, "third"))
		mustCLI(t, dir, "ship", "add", "s1", c)
		suiteOn(t, dir, git, "git rev-parse HEAD\n"+config)
		for _, id := range []string{a, b, c} {
			shipCommit(t, dir, git, id, "f"+id, id+"\n")
		}
		return dir, []string{a, b, c}
	}

	dir, ids := rig("")
	if out, err := runCLI(t, dir, "ship", "test", "s1", "--base", "main"); err == nil || !strings.Contains(err.Error(), "no ticket is finished") {
		t.Fatalf("%v\n%s", err, out)
	}
	setTicket(t, dir, ids[0], ticket.FieldStatus, "done")
	if out, err := runCLI(t, dir, "ship", "test", "s1", "--base", "main"); err == nil || !strings.Contains(err.Error(), "waits for") {
		t.Fatalf("inside the 30 minutes: %v\n%s", err, out)
	}

	dir, ids = rig("wait 0s\n")
	// The third is finished but blocked-by the second, which is not.
	s := ticketStore(t, dir)
	second, err := s.Load(ids[1])
	if err != nil {
		t.Fatal(err)
	}
	mustCLI(t, dir, "set", ids[2], "blocked-by="+second.ID)
	setTicket(t, dir, ids[0], ticket.FieldStatus, "done")
	setTicket(t, dir, ids[2], ticket.FieldStatus, "done")
	got := jsonOf(t, dir, "ship", "test", "s1", "--base", "main")
	if left := got["left"].([]any); len(left) != 2 {
		t.Fatalf("left %v", left)
	}
	if shipOf(t, dir, ids[0]) != "s1" || shipOf(t, dir, ids[1]) != "" || shipOf(t, dir, ids[2]) != "" {
		t.Errorf("shipment is now %q %q %q", shipOf(t, dir, ids[0]), shipOf(t, dir, ids[1]), shipOf(t, dir, ids[2]))
	}
}

func TestShipTestedHoldsAMergeUntilTheSuiteRan(t *testing.T) {
	dir, a, _, git := shipTestRig(t, "git rev-parse HEAD", "a.txt", "b.txt")
	mustCLI(t, dir, "ship", "branch", "s1", "--base", "main")
	git("checkout", "-q", "jaira-ship-s1")
	s := ticketStore(t, dir)
	repo := &gitrepo.Repo{Dir: dir}
	if err := shipTested(s, repo, "main", []string{a}); err == nil || !strings.Contains(err.Error(), "has not run green") {
		t.Fatalf("untested: %v", err)
	}
	mustCLI(t, dir, "ship", "test", "s1", "--base", "main")
	if err := shipTested(s, repo, "main", []string{a}); err != nil {
		t.Fatalf("tested: %v", err)
	}
}

// What is in every probe is never a ticket's fault: a commit naming none, and a
// branch cut from a base that was red then.
func TestShipTestFindBlamesNoTicketForWhatNoTicketBrought(t *testing.T) {
	dir, a, b, git := shipRig(t)
	suiteOn(t, dir, git, suiteNoBad+"\n")
	git("checkout", "-q", "-b", "feat/"+strings.ToLower(a), "main")
	for _, c := range [][2]string{{"a.txt", "feat(" + a + "): work"}, {"b.txt", "feat(" + b + "): work"}, {"bad", "chore: unnamed"}} {
		if err := os.WriteFile(filepath.Join(dir, c[0]), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", c[0])
		git("commit", "-qm", c[1])
	}
	git("checkout", "-q", "main")
	setTicket(t, dir, a, ticket.FieldStatus, "done")
	setTicket(t, dir, b, ticket.FieldStatus, "done")
	out, err := runCLI(t, dir, "ship", "test", "s1", "--base", "main", "--find")
	if err == nil || !strings.Contains(err.Error(), "no ticket is blamed") || shipOf(t, dir, a) != "s1" || shipOf(t, dir, b) != "s1" {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestShipTestOverFiledTicketsIsRememberedAndAllowsTheMerge(t *testing.T) {
	dir, a, b, git := shipTestRig(t, "git rev-parse HEAD", "a.txt", "b.txt")
	mustCLI(t, dir, "logbook", a)
	mustCLI(t, dir, "logbook", b)
	mustCLI(t, dir, "ship", "test", "s1", "--base", "main")
	if got := jsonOf(t, dir, "ship", "test", "s1", "--base", "main"); got["ran"] != false {
		t.Errorf("ran again: %v", got)
	}
	git("checkout", "-q", "jaira-ship-s1")
	if err := shipTested(ticketStore(t, dir), &gitrepo.Repo{Dir: dir}, "main", []string{a}); err != nil {
		t.Fatal(err)
	}
}

func TestShipTestedIgnoresTheTicketsOfABoardInASubdirectory(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(file, text string) {
		file = filepath.Join(dir, "proj", file)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", "-f", file)
		git("commit", "-qm", "chore: "+text)
	}
	git("init", "-q", "-b", "main")
	write("code", "one")
	before := git("rev-parse", "HEAD")
	write(".jaira/tickets/x.md", "two")
	repo := &gitrepo.Repo{Dir: filepath.Join(dir, "proj")}
	write(".jaira/ship-tests", "sh all.sh")
	if !shipOn(repo, "main") {
		t.Error("a board in a subdirectory reads as off")
	}
	before = git("rev-parse", "HEAD")
	if !repo.SameCode(before, "HEAD") {
		t.Error("a ticket of the board counts as code")
	}
	write("code", "three")
	if repo.SameCode(before, "HEAD") {
		t.Error("a change of the code does not count")
	}
}

func TestShipTestRefusesAnEmptyFile(t *testing.T) {
	dir, _, _, git := shipRig(t)
	suiteOn(t, dir, git, "")
	out, err := runCLI(t, dir, "ship", "test", "s1", "--base", "main")
	if err == nil || !strings.Contains(err.Error(), "no command") {
		t.Fatalf("%v\n%s", err, out)
	}
}

// A suite that ends by itself when interrupted is not a red one.
func TestShipTestAnInterruptedRunBlamesNoTicket(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("signals")
	}
	script := filepath.Join(t.TempDir(), "suite.sh")
	if err := os.WriteFile(script, []byte("kill -INT $PPID\nsleep 1\nexit 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir, a, b, _ := shipTestRig(t, "sh "+script, "a.txt", "b.txt")
	out, err := runCLI(t, dir, "ship", "test", "s1", "--base", "main", "--find")
	if err == nil || !strings.Contains(err.Error(), "interrupted") || shipOf(t, dir, a) != "s1" || shipOf(t, dir, b) != "s1" {
		t.Fatalf("%v\n%s", err, out)
	}
}
