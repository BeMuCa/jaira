package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/lane"
)

// hintsFrom runs one command and counts the hints to run 'jaira update'.
func hintsFrom(t *testing.T, dir string, args ...string) (int, string) {
	t.Helper()
	_, stderr := captureStdio(t, func() {
		if out, err := runCLI(t, dir, args...); err != nil {
			t.Errorf("jaira %v: %v\n%s", args, err, out)
		}
	})
	return strings.Count(stderr, "set up by an older version of jaira"), stderr
}

// hintTrees is a shared board with a linked worktree after an upgrade to
// 1.0.1, the clock standing at noon; day moves it by whole days.
func hintTrees(t *testing.T) (dir, wt string, day func(n int)) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("JAIRA_HOME", filepath.Join(home, "jaira"))
	setCurrent(t, "1.0.0")
	dir, wt = sharedBoardWorktree(t)
	// With a tickets directory of its own the worktree is a board of its own,
	// with its own stamps; without one it stands on the main checkout's.
	if err := os.MkdirAll(filepath.Join(wt, ".jaira", "tickets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if stateDirOf(t, dir) == stateDirOf(t, wt) {
		t.Fatal("setup: both trees share one state directory")
	}
	setCurrent(t, "1.0.1")
	orig := hintNow
	t.Cleanup(func() { hintNow = orig })
	day = func(n int) {
		hintNow = func() time.Time { return time.Date(2026, 12, 26+n, 12, 0, 0, 0, time.Local) }
	}
	day(0)
	return dir, wt, day
}

func TestTheUpdateHintComesOnceADayForAllWorktrees(t *testing.T) {
	dir, wt, day := hintTrees(t)
	for n := range 2 {
		day(n)
		if got, stderr := hintsFrom(t, wt, "list"); got != 1 {
			t.Fatalf("day %d, first command: %d hints, want 1:\n%s", n, got, stderr)
		}
		for _, tree := range []string{wt, dir, dir} {
			if got, stderr := hintsFrom(t, tree, "list"); got != 0 {
				t.Errorf("day %d, %s: hinted again:\n%s", n, tree, stderr)
			}
		}
	}

	// After 'jaira update' in both trees the next day stays quiet.
	for _, tree := range []string{dir, wt} {
		if out, err := runUpdate(t, tree); err != nil {
			t.Fatalf("update: %v\n%s", err, out)
		}
	}
	day(2)
	for _, tree := range []string{dir, wt} {
		if got, stderr := hintsFrom(t, tree, "list"); got != 0 {
			t.Errorf("hinted after 'jaira update':\n%s", stderr)
		}
	}
}

// Nobody reads the stderr of these, so they must not use up the day's hint.
func TestUnreadCommandsLeaveTheUpdateHintToTheNext(t *testing.T) {
	dir, wt, _ := hintTrees(t)
	for _, args := range [][]string{{"list", "--json"}, {"fetch", "--background"}, {"sync-tasks", "--dry-run"}} {
		_, stderr := captureStdio(t, func() { runCLI(t, wt, args...) })
		if strings.Contains(stderr, "set up by an older version") {
			t.Errorf("jaira %v printed the hint:\n%s", args, stderr)
		}
	}
	if got, stderr := hintsFrom(t, dir, "list"); got != 1 {
		t.Errorf("the next command gave %d hints, want 1:\n%s", got, stderr)
	}
}

// The day's hint is the repository's, the refresh is each working tree's.
func TestEveryWorktreeIsStillRefreshedAfterTheDaysHint(t *testing.T) {
	dir, wt, _ := hintTrees(t)
	old := mustRead(t, filepath.Join("..", "..", "core", "lane", "testdata", "testing-catalogue-2fb8f177.md"))
	path := func(tree string) string { return filepath.Join(lane.ProjectLanesDir(tree), "testing.md") }
	if got, stderr := hintsFrom(t, dir, "list"); got != 1 {
		t.Fatalf("setup: %d hints, want the day's one:\n%s", got, stderr)
	}
	for _, tree := range []string{dir, wt} {
		if out, err := runCLI(t, tree, "lanes", "add", "testing"); err != nil {
			t.Fatalf("lanes add: %v\n%s", err, out)
		}
		forgetRefresh(t, tree)
		mustWrite(t, path(tree), old)
		_, stderr := hintsFrom(t, tree, "list", "--json")
		if lines := refreshLines(stderr); len(lines) != 1 || !strings.Contains(lines[0], "updated lanes testing") {
			t.Errorf("%s: the refresh did not say what it changed:\n%s", tree, stderr)
		}
		if string(mustRead(t, path(tree))) != string(shippedLane(t, "testing")) {
			t.Errorf("%s: the lane was not brought up to date", tree)
		}
	}
}
