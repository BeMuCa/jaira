package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/board"
)

// A shared board's lanes travel with it: whoever clones it works the same
// lanes as whoever shared it.

// ownLanes turns dir's board into one no built-in set matches: a lane gone, two
// swapped, one prompt edited.
func ownLanes(t *testing.T, dir string) {
	t.Helper()
	for _, args := range [][]string{{"lanes", "remove", "signoff"}, {"lanes", "move", "review", "--left"}} {
		if out, err := runCLI(t, dir, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	path := filepath.Join(dir, ".jaira", "lanes", "review.md")
	mustWrite(t, path, append(mustRead(t, path), "\nour own rule\n"...))
}

// commitBoard commits what 'jaira share' tells a person to commit.
func commitBoard(t *testing.T, dir string) {
	t.Helper()
	gitRun(t, dir, "add", ".jaira", ".gitignore")
	gitRun(t, dir, "commit", "--quiet", "-m", "share jaira board")
}

// cloneOf clones as git on Windows does by default, which checks text files
// out with CRLF.
func cloneOf(t *testing.T, origin string) string {
	t.Helper()
	clone := filepath.Join(t.TempDir(), "clone")
	gitRun(t, filepath.Dir(clone), "clone", "--quiet", "-c", "core.autocrlf=true", origin, clone)
	return clone
}

// lanesOf is what 'jaira lanes' says there, less where the files are.
func lanesOf(t *testing.T, dir string) string {
	t.Helper()
	out, err := runCLI(t, dir, "lanes", "--json")
	if err != nil {
		t.Fatalf("lanes: %v\n%s", err, out)
	}
	var p struct {
		Lanes []map[string]any `json:"lanes"`
	}
	if err := json.Unmarshal([]byte(out), &p); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(p.Lanes) == 0 {
		t.Fatalf("no lanes:\n%s", out)
	}
	for _, l := range p.Lanes {
		delete(l, "source")
	}
	b, err := json.Marshal(p.Lanes)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// laneFiles is every file of the board's lane directory with its content.
func laneFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	root := filepath.Join(dir, ".jaira", "lanes")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, e := range entries {
		files[e.Name()] = string(mustRead(t, filepath.Join(root, e.Name())))
	}
	return files
}

func sameLanes(t *testing.T, origin, clone string) {
	t.Helper()
	if got, want := lanesOf(t, clone), lanesOf(t, origin); got != want {
		t.Errorf("the clone's lanes differ:\n got  %s\n want %s", got, want)
	}
	got, want := laneFiles(t, clone), laneFiles(t, origin)
	if len(got) != len(want) {
		t.Errorf("the clone holds %d lane files, the origin %d", len(got), len(want))
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s differs in the clone", name)
		}
	}
}

// oldShare gives a shared board the .gitignore line an older 'jaira share'
// wrote, which kept its lanes out of git.
func oldShare(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, ".gitignore")
	mustWrite(t, path, append(mustRead(t, path), "\n# this project's lane files are this machine's, not the team's\n/.jaira/lanes/\n"...))
}

func TestACloneOfASharedBoardHasItsLanes(t *testing.T) {
	origin := privateBoard(t)
	ownLanes(t, origin)
	out, err := runCLI(t, origin, "share")
	if err != nil {
		t.Fatalf("share: %v\n%s", err, out)
	}
	named, commit := strings.Index(out, "lanes go with the board"), strings.Index(out, "git add .jaira")
	if named < 0 || commit < named {
		t.Errorf("share does not name the lanes before the commit line:\n%s", out)
	}
	commitBoard(t, origin)

	// No 'jaira init' and no ticket: git left .jaira/tickets out of the clone.
	clone := cloneOf(t, origin)
	if _, err := os.Stat(filepath.Join(clone, ".jaira", "tickets")); !os.IsNotExist(err) {
		t.Fatalf("fixture: the clone has a tickets directory (%v)", err)
	}
	if out, err := runCLI(t, clone, "list"); err != nil {
		t.Fatalf("list in a fresh clone: %v\n%s", err, out)
	}
	sameLanes(t, origin, clone)
	if st := gitOut(t, clone, "status", "--porcelain"); st != "" {
		t.Errorf("the first commands left the clone changed:\n%s", st)
	}
	identify(t, clone)
	if out, err := runCLI(t, clone, "create", "a ticket"); err != nil {
		t.Errorf("create in a fresh clone: %v\n%s", err, out)
	}
}

// A board shared by an older jaira hears that its lanes are not in git and
// which command publishes them. Nothing but that command does it.
func TestAnOldShareIsToldHowToPublishItsLanes(t *testing.T) {
	origin := privateBoard(t)
	ownLanes(t, origin)
	if out, err := runCLI(t, origin, "share"); err != nil {
		t.Fatalf("share: %v\n%s", err, out)
	}
	oldShare(t, origin)
	commitBoard(t, origin)
	clone := cloneOf(t, origin)
	if out, err := runCLI(t, clone, "list"); err != nil {
		t.Fatalf("list: %v\n%s", err, out)
	}
	if lanesOf(t, clone) == lanesOf(t, origin) {
		t.Fatal("fixture: the clone already has the origin's lanes")
	}

	before := readIgnore(t, origin)
	for _, args := range [][]string{{"update", "--dry-run"}, {"update"}, {"init"}} {
		out, err := runCLI(t, origin, args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		if !strings.Contains(out, board.LanesIgnoreLine) || !strings.Contains(out, "run 'jaira share'") || !strings.Contains(out, lanesReplaceNote) {
			t.Errorf("%v does not say how to publish the lanes:\n%s", args, out)
		}
		out, err = runCLI(t, origin, append(args, "--json")...)
		if err != nil || !strings.Contains(out, `"lanes_ignored": true`) {
			t.Errorf("%v --json: %v, want lanes_ignored true:\n%s", args, err, out)
		}
	}
	if got := readIgnore(t, origin); got != before {
		t.Errorf("update or init changed .gitignore:\n before %q\n after  %q", before, got)
	}

	out, err := runCLI(t, origin, "share")
	if err != nil {
		t.Fatalf("share again: %v\n%s", err, out)
	}
	if !strings.Contains(out, lanesReplaceNote) {
		t.Errorf("share does not say what a teammate's own lanes become:\n%s", out)
	}
	commitBoard(t, origin)
	// The pull replaces the clone's own files and leaves the lane the origin
	// removed, which update names.
	gitRun(t, clone, "pull", "--quiet")
	const left = ".jaira/lanes/signoff.md"
	if out, err = runCLI(t, clone, "update"); err != nil || !strings.Contains(out, "lane files the shared board does not: "+left+".") {
		t.Errorf("update in the clone: %v, want %s named:\n%s", err, left, out)
	}
	if err := os.Remove(filepath.Join(clone, left)); err != nil {
		t.Fatal(err)
	}
	sameLanes(t, origin, clone)
	for _, dir := range []string{origin, clone} {
		out, err := runCLI(t, dir, "update", "--json")
		if err != nil || !strings.Contains(out, `"lanes_ignored": false`) || !strings.Contains(out, `"lanes_uncommitted": []`) {
			t.Errorf("update --json once all is shared: %v\n%s", err, out)
		}
	}
}

func TestShareUndoMakesTheLanesPrivateToo(t *testing.T) {
	for _, old := range []bool{false, true} {
		dir := privateBoard(t)
		if out, err := runCLI(t, dir, "share"); err != nil {
			t.Fatalf("share: %v\n%s", err, out)
		}
		if old {
			oldShare(t, dir)
		}
		commitBoard(t, dir)
		if out, err := runCLI(t, dir, "share", "--undo"); err != nil {
			t.Fatalf("share --undo: %v\n%s", err, out)
		}
		if got := readIgnore(t, dir); strings.Contains(got, ".jaira") {
			t.Errorf("old=%v: --undo left a line behind: %q", old, got)
		}
		gitRun(t, dir, "rm", "-r", "--quiet", "--cached", ".jaira")
		gitRun(t, dir, "add", ".gitignore")
		gitRun(t, dir, "commit", "--quiet", "-m", "private again")
		if out := gitOut(t, dir, "ls-files", "--cached", "--others", "--exclude-standard", ".jaira"); out != "" {
			t.Errorf("old=%v: git still sees board files:\n%s", old, out)
		}
	}
}

// share does not claim the lanes go along where a person's own rule, which it
// leaves alone, keeps them out.
func TestShareNamesAForeignRuleOnTheLanes(t *testing.T) {
	for _, rule := range []string{".jaira/lanes", "/.jaira/lanes/*", ".jaira/lanes/review.md", ".jaira/lanes/order"} {
		dir := privateBoard(t)
		mustWrite(t, filepath.Join(dir, ".gitignore"), []byte(rule+"\n"))
		out, err := runCLI(t, dir, "share")
		if err != nil {
			t.Fatalf("share: %v\n%s", err, out)
		}
		if !strings.Contains(out, ".gitignore:1:"+rule) || strings.Contains(out, "lanes go with the board") {
			t.Errorf("rule %s is not named:\n%s", rule, out)
		}
		out, err = runCLI(t, dir, "share", "--json")
		if err != nil || strings.Contains(out, `"lanes_left_out": []`) {
			t.Errorf("share --json: %v, want lanes_left_out filled:\n%s", err, out)
		}
	}
}

// An ignored editor file beside the lanes is no lane file, and lanes added
// with 'git add -f' are shared whatever .gitignore says.
func TestLaneStateIsWhatGitHolds(t *testing.T) {
	dir := privateBoard(t)
	mustWrite(t, filepath.Join(dir, ".gitignore"), []byte("*.swp\n*~\n"))
	mustWrite(t, filepath.Join(dir, ".jaira", "lanes", "order~"), nil)
	mustWrite(t, filepath.Join(dir, ".jaira", "lanes", ".review.md.swp"), nil)
	if out, err := runCLI(t, dir, "share"); err != nil || !strings.Contains(out, "lanes go with the board") {
		t.Errorf("share beside an editor file: %v\n%s", err, out)
	}
	oldShare(t, dir)
	gitRun(t, dir, "add", "-f", ".jaira/lanes")
	commitBoard(t, dir)
	if out, err := runCLI(t, dir, "update", "--json"); err != nil || !strings.Contains(out, `"lanes_ignored": false`) {
		t.Errorf("update with force-added lanes: %v\n%s", err, out)
	}
}

// share promises the lanes only where git takes every lane file's content.
func TestShareNamesLaneFilesGitDoesNotTake(t *testing.T) {
	link := func(rel string) func(t *testing.T, dir string) {
		return func(t *testing.T, dir string) {
			path, target := filepath.Join(dir, rel), filepath.Join(t.TempDir(), "elsewhere")
			if err := os.Rename(path, target); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, path); err != nil {
				t.Skipf("no symbolic links here: %v", err)
			}
		}
	}
	for name, breakIt := range map[string]func(t *testing.T, dir string){
		"linked directory": link(".jaira/lanes"),
		"linked file":      link(".jaira/lanes/review.md"),
		"own repository": func(t *testing.T, dir string) {
			lanes := filepath.Join(dir, ".jaira", "lanes")
			gitRun(t, lanes, "init", "--quiet")
			identify(t, lanes)
			gitRun(t, lanes, "add", ".")
			gitRun(t, lanes, "commit", "--quiet", "-m", "lanes")
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := privateBoard(t)
			breakIt(t, dir)
			out, err := runCLI(t, dir, "share")
			if err != nil || strings.Contains(out, "lanes go with the board") || !strings.Contains(out, ".jaira/lanes/review.md") {
				t.Errorf("share: %v\n%s", err, out)
			}
			// The hint for an old share does not depend on why git has no lanes.
			oldShare(t, dir)
			if out, err := runCLI(t, dir, "update", "--dry-run", "--json"); err != nil || !strings.Contains(out, `"lanes_ignored": true`) {
				t.Errorf("update: %v\n%s", err, out)
			}
		})
	}
}

// Two lane files left out for two reasons each get their own.
func TestShareGivesEachLaneFileItsReason(t *testing.T) {
	dir := privateBoard(t)
	mustWrite(t, filepath.Join(dir, ".gitignore"), []byte("*.md\n!.jaira/**/*.md\n.jaira/lanes/backlog.md\n"))
	review := filepath.Join(dir, ".jaira", "lanes", "review.md")
	target := filepath.Join(t.TempDir(), "review.md")
	if err := os.Rename(review, target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, review); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	out, err := runCLI(t, dir, "share")
	if err != nil || !strings.Contains(out, "backlog.md (ignored by .gitignore:3:") || !strings.Contains(out, "review.md ('git add' does not") {
		t.Errorf("share: %v\n%s", err, out)
	}
}

// A lane folder that cannot be listed is unknown, never "nothing left out".
func TestLanesThatCannotBeListedAreUnknown(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("the mode does not make a folder unreadable here")
	}
	dir := privateBoard(t)
	lanes := filepath.Join(dir, ".jaira", "lanes")
	if err := os.Chmod(lanes, 0o311); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(lanes, 0o755) })
	out, err := runCLI(t, dir, "share", "--json")
	if err != nil || !strings.Contains(out, `"lanes_left_out": null`) || !strings.Contains(out, "permission denied") {
		t.Errorf("share --json: %v\n%s", err, out)
	}
	oldShare(t, dir)
	if out, err := runCLI(t, dir, "update", "--dry-run", "--json"); err != nil || !strings.Contains(out, `"lanes_ignored": true`) {
		t.Errorf("update: %v\n%s", err, out)
	}
}

// 'jaira web' opens a listed board without going through Discover.
func TestWebOpensACloneWithoutTickets(t *testing.T) {
	origin := privateBoard(t)
	if out, err := runCLI(t, origin, "share"); err != nil {
		t.Fatalf("share: %v\n%s", err, out)
	}
	commitBoard(t, origin)
	clone := cloneOf(t, origin)
	h, err := openWebRepo(clone)
	if err != nil {
		t.Fatalf("openWebRepo: %v", err)
	}
	if _, err := h.Board.Board("", ""); err != nil {
		t.Errorf("board: %v", err)
	}
	if _, err := h.Board.Scan(); err != nil {
		t.Errorf("scan: %v", err)
	}
	if n, problem, err := h.Waiting(); n != 0 || problem != "" || err != nil {
		t.Errorf("waiting = %d %q %v", n, problem, err)
	}
}
