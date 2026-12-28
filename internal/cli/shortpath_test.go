package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// shortPathBoard is a repository whose board has every shipped lane.
func shortPathBoard(t *testing.T) (string, *ticket.Store) {
	t.Helper()
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "master")
	gitIn(t, dir, "config", "user.name", "berk")
	gitIn(t, dir, "config", "user.email", "berk@example.com")
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "start")
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	all, err := lane.Builtins()
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, l := range all {
		if _, err := lane.Export(l, lane.ProjectLanesDir(dir), true); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, l.ID)
	}
	if err := lane.SaveOrder(dir, ids); err != nil {
		t.Fatal(err)
	}
	// What init and the lanes wrote is no part of a ticket's change.
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-qm", "board", "--allow-empty")
	return dir, s
}

func mustRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := runCLI(t, dir, args...)
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return out
}

func shownJSON(t *testing.T, dir, id string, more ...string) map[string]any {
	t.Helper()
	out := mustRun(t, dir, append([]string{"show", id, "--json"}, more...)...)
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return got
}

func words(v any) string {
	var out []string
	list, _ := v.([]any)
	for _, x := range list {
		out = append(out, x.(string))
	}
	return strings.Join(out, " ")
}

func TestTheShortPathThroughTheCommands(t *testing.T) {
	dir, s := shortPathBoard(t)
	create := []string{"create", "typo", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "berk"}
	for _, bad := range [][]string{
		{"--short-path", "bugfix"},
		{"--short-path", "bugfix", "--short-path-why", " "},
		{"--short-path", "hotfix", "--short-path-why", "w"},
		{"--short-path-why", "w"},
	} {
		if out, err := runCLI(t, dir, append(create, bad...)...); err == nil {
			t.Errorf("%v was accepted: %s", bad, out)
		}
	}
	if ts, _ := s.List(); len(ts) != 0 {
		t.Fatalf("a refused create wrote %d tickets", len(ts))
	}

	mustRun(t, dir, append(create, "--short-path", "bugfix", "--short-path-why", "one word in a help text")...)
	ts, _ := s.List()
	id := ticket.Handle(ts[0].ID)
	got := shownJSON(t, dir, id)
	if got["short_path"] != "bugfix" || got["short_path_why"] != "one word in a help text" || words(got["not_checked"]) != "critique optimize bug hunt" {
		t.Errorf("show says %v, %v, %v", got["short_path"], got["short_path_why"], got["not_checked"])
	}
	if hunt, _ := got["bughunt"].(map[string]any); hunt != nil && hunt["state"] == "fail" {
		t.Errorf("the hunt left out is shown as a fault: %v", hunt)
	}
	if out := mustRun(t, dir, "show", id); !strings.Contains(out, "bugfix: one word in a help text") || !strings.Contains(out, "critique, optimize, bug hunt") {
		t.Errorf("show does not name the path and what is unchecked:\n%s", out)
	}
	if p := shownJSON(t, dir, id, "--for-lane", "testing"); words(p["produces"]) != "test-verdict" || p["short_path"] != "bugfix" {
		t.Errorf("testing's brief: produces %v, short_path %v", p["produces"], p["short_path"])
	}

	mustRun(t, dir, "set", id, "red-test=TestX: got 1")
	if p := shownJSON(t, dir, id, "--for-lane", "review"); p["red_test"] != "TestX: got 1" {
		t.Errorf("the review is not handed the red test: %v", p["red_test"])
	}
	if out := mustRun(t, dir, "show", id); !strings.Contains(out, "TestX: got 1") {
		t.Errorf("show does not print the red test:\n%s", out)
	}

	// The reason cannot go alone; the path takes it along, and back again.
	if out, err := runCLI(t, dir, "set", id, "short-path-why="); err == nil {
		t.Errorf("the reason was taken away alone: %s", out)
	}
	mustRun(t, dir, "set", id, "short-path=")
	if got := shownJSON(t, dir, id); got["short_path"] != "" || got["short_path_why"] != "" || words(got["not_checked"]) != "" {
		t.Errorf("off the path: %v, %v, %v", got["short_path"], got["short_path_why"], got["not_checked"])
	}
	if out, err := runCLI(t, dir, "set", id, "short-path-why=w"); err == nil {
		t.Errorf("a reason without a path was taken: %s", out)
	}
	if out, err := runCLI(t, dir, "set", id, "short-path=bugfix"); err == nil {
		t.Errorf("set took it without a reason: %s", out)
	}
	mustRun(t, dir, "set", id, "short-path=bugfix", "short-path-why=w")

	// A board without a short path does not take the ticket over.
	mustRun(t, dir, "boards", "create", "small", "--description", "x")
	dropBugfixSkips(t, filepath.Join(dir, ".jaira", "boards", "small", "lanes"))
	if out, err := runCLI(t, dir, "set", id, "board=small"); err == nil {
		t.Errorf("moved to a board without a short path: %s", out)
	}

	gitIn(t, dir, "add", ".jaira/boards")
	gitIn(t, dir, "commit", "-qm", "a second board")
	mustRun(t, dir, "move", id, "--to", "todo")
	mustRun(t, dir, "move", id, "--to", "in-progress")
	if got := shownJSON(t, dir, id); got["next_lane"] != "testing" {
		t.Errorf("next lane is %v, want testing", got["next_lane"])
	}

	// 101 lines nobody committed: the move says where it lands, and lands there.
	if err := os.WriteFile(filepath.Join(dir, "big.go"), []byte(strings.Repeat("x\n", 101)), 0o644); err != nil {
		t.Fatal(err)
	}
	move := []string{"move", id, "--to", "testing", "--what", "w", "--why", "y", "--resolves", "r"}
	if out := mustRun(t, dir, append(move, "--dry-run")...); !strings.Contains(out, "critique") {
		t.Errorf("the dry run does not name critique:\n%s", out)
	}
	if got := shownJSON(t, dir, id); got["status"] != "in-progress" || got["short_path"] != "bugfix" {
		t.Errorf("the dry run wrote: %v, %v", got["status"], got["short_path"])
	}
	if out := mustRun(t, dir, append(move, "--json")...); !strings.Contains(out, "left_short_path") || !strings.Contains(out, "101 lines") {
		t.Errorf("the move does not say it left the path:\n%s", out)
	}
	if got := shownJSON(t, dir, id); got["status"] != "critique" || got["short_path"] != "" || !strings.Contains(got["body"].(string), "full path: ") {
		t.Errorf("after the move: %v, %q", got["status"], got["short_path"])
	}

	// Its change is committed by now: it cannot be put back on.
	gitIn(t, dir, "add", "big.go")
	gitIn(t, dir, "commit", "-qm", "fix("+id+"): big")
	if out, err := runCLI(t, dir, "set", id, "short-path=bugfix", "short-path-why=w"); err == nil || !strings.Contains(out+err.Error(), "101 lines") {
		t.Errorf("an outgrown ticket went back on: %v\n%s", err, out)
	}
}

func TestABoardWithoutBugfixSkipsRefusesTheShortPath(t *testing.T) {
	dir, _ := shortPathBoard(t)
	dropBugfixSkips(t, lane.ProjectLanesDir(dir))
	out, err := runCLI(t, dir, "create", "typo", "--short-path", "bugfix", "--short-path-why", "w")
	if err == nil || !strings.Contains(out+err.Error(), "jaira update --lanes") {
		t.Errorf("got %v\n%s", err, out)
	}
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// dropBugfixSkips makes the lane files what they were before the key.
func dropBugfixSkips(t *testing.T, lanesDir string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(lanesDir, "*.md"))
	if err != nil || len(files) == 0 {
		t.Fatal(err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var kept []string
		for _, line := range strings.Split(string(b), "\n") {
			if !strings.HasPrefix(line, "bugfix-skips:") {
				kept = append(kept, line)
			}
		}
		if err := os.WriteFile(f, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// Taken off by hand, the path leaves no lane unchecked without a word: past a
// lane it left out it stays on, whatever board the same write names.
func TestTheShortPathStaysOnPastALaneItSkipped(t *testing.T) {
	dir, s := shortPathBoard(t)
	mustRun(t, dir, "boards", "create", "old", "--description", "x")
	dropBugfixSkips(t, filepath.Join(dir, ".jaira", "boards", "old", "lanes"))
	mustRun(t, dir, "boards", "create", "less", "--description", "x") // leaves out the planning only
	for _, c := range []struct {
		from, parked string
		off          bool
	}{
		{"todo", "", true}, {"in-progress", "", true}, {"blocked", "in-progress", true},
		{"testing", "", false}, {"review", "", false}, {"signoff", "", false}, {"done", "", false}, {"blocked", "testing", false},
		{"blocked", "", false}, {"blocked", "gone", false},
	} {
		for _, more := range [][]string{nil, {"board=old"}} {
			t.Run(strings.Join(append([]string{c.from, c.parked}, more...), " "), func(t *testing.T) {
				fields := map[string]string{
					"id": ticket.NewID(time.Now()), "title": "typo", "status": c.from, "goal": "g", "context": "c",
					"definition-of-done": "d", "assignee": "berk", "short-path": "bugfix", "short-path-why": "one word",
				}
				if c.parked != "" {
					fields["parked-from"] = c.parked
				}
				tk, err := s.Create(fields, nil, "")
				if err != nil {
					t.Fatal(err)
				}
				id := ticket.Handle(tk.ID)
				out, err := runCLI(t, dir, append([]string{"set", id, "short-path="}, more...)...)
				got := shownJSON(t, dir, id)
				if out, err := runCLI(t, dir, "set", id, "board=less"); !c.off && err == nil {
					t.Errorf("took it to a board that leaves out less: %s", out)
				}
				if (err == nil) != c.off || (got["short_path"] == "") != c.off || got["status"] != c.from {
					t.Errorf("err %v, in %v, short path %q; want it off: %v\n%s", err, got["status"], got["short_path"], c.off, out)
				}
			})
		}
	}
}
