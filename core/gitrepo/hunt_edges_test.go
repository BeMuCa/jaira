package gitrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

func huntNotes(notes ...string) string {
	body := ticket.NoteHeading + "\n"
	for _, n := range notes {
		body += "\n- **2026-12-29 08:00 · t** — " + n + "\n"
	}
	return body
}

// What a merge's conflict resolution wrote was read by nobody (H52JTE): it
// makes the hunt stale and is what the next hunter reads.
func TestHuntSeesMergeResolution(t *testing.T) {
	const id = "01MAZN7BB5AGJK131NKVH52JTE"
	at := time.Date(2026, 12, 29, 8, 0, 0, 0, time.UTC)
	dir, repo := fixtureRepo(t)
	git := func(args ...string) error {
		return exec.Command("git", append([]string{"-C", dir}, args...)...).Run()
	}
	fixtureCommit(t, dir, map[string]string{"a.go": "a\n", "other.go": "x\n"}, "start", at)
	if err := git("branch", "base"); err != nil {
		t.Fatal(err)
	}
	head := fixtureCommit(t, dir, map[string]string{"a.go": "mine\n"}, "fix(H52JTE): mine", at.Add(time.Minute))
	tk := &ticket.Ticket{ID: id, Body: huntNotes("bughunt: done at " + head[:9] + " - first hunt, 0 findings; files: a.go")}
	for _, args := range [][]string{{"checkout", "-q", "-b", "theirs", "base"}} {
		if err := git(args...); err != nil {
			t.Fatal(args, err)
		}
	}
	fixtureCommit(t, dir, map[string]string{"a.go": "theirs\n"}, "somebody else", at.Add(2*time.Minute))
	if err := git("checkout", "-q", "-"); err != nil {
		t.Fatal(err)
	}
	if err := git("merge", "theirs"); err == nil {
		t.Fatal("the merge did not conflict")
	}
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("resolved\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "a.go"}, {"commit", "-q", "-m", "merge(H52JTE): theirs"}} {
		if err := git(args...); err != nil {
			t.Fatal(args, err)
		}
	}
	p, err := repo.HuntPlan(tk)
	if err != nil {
		t.Fatal(err)
	}
	if p.Read != ReadFix || !slices.Equal(p.Diff, []string{"a.go"}) {
		t.Errorf("plan %s, diff %v, whole %v; want fix of a.go", p.Read, p.Diff, p.Whole)
	}
	if got := repo.HuntCheck(tk); got.State != "fail" {
		t.Errorf("gate: %+v, want fail", got)
	}
}

func TestReadHunts(t *testing.T) {
	const blocker = "bughunt: change: blocker: a.go:1 - wrong"
	clean := "bughunt: done at 1234567 - fix check, 0 findings (0 change, 0 of them blockers, 0 pre-existing); files: a.go"
	found := "bughunt: done at 1234567 - first hunt, 1 findings (1 change, 1 of them blockers, 0 pre-existing); files: a.go"
	for name, tc := range map[string]struct {
		notes       []string
		open, found bool
	}{
		"a blocker the closing line counts":            {[]string{blocker, found}, true, true},
		"a dead hunter's note, then a clean hunt":      {[]string{blocker, clean}, false, false},
		"an old line without counts":                   {[]string{blocker, "bughunt: done at 1234567; files: a.go"}, true, true},
		"a second hunter's blocker, then a clean line": {[]string{blocker, "secrets hunt: done at 1234567 - 1 finding (1 change, 1 of them a blocker)", clean}, true, true},
		"a dead hunter's note with nothing after it":   {[]string{clean, blocker}, false, true},
		"a second hunter that found no blocker":        {[]string{blocker, "secrets hunt: done at 1234567 - 0 findings", clean}, false, false},
	} {
		l := readHunts(&ticket.Ticket{Body: huntNotes(tc.notes...)}, nil)
		if l.open != tc.open || l.found != tc.found {
			t.Errorf("%s: open %v found %v, want %v %v", name, l.open, l.found, tc.open, tc.found)
		}
	}
}

// Only the teamlead or a person lifts the limit of readings, whatever an
// agent calls itself.
func TestLiftsLimit(t *testing.T) {
	persons := []string{"Sascha", "Alex", ""}
	for signed, want := range map[string]bool{
		"teamlead 2026-12-29":           true,
		"Alex via jaira-8b, 2026-12-28": true,
		"sascha":                        true,
		"worker 2026-12-29":             false,
		"jaira-role-lane 2026-12-29":    false,
		"testing 2026-12-29":            false,
		"parent <teamlead-session>":     false,
		"Alexa":                         false,
		"settled, worker":               false,
		"teamlead-helper 2026-12-29":    false,
	} {
		if got := liftsLimit(signed, func() []string { return persons }); got != want {
			t.Errorf("%q: %v, want %v", signed, got, want)
		}
	}
}

func TestHuntFilesWithSpaces(t *testing.T) {
	files := []string{"a b.go", "c.go", "d e/f g.go"}
	line := "bughunt: done at 1234567 - first hunt, 0 findings; files: " + JoinHuntFiles(files)
	if got := readHunts(&ticket.Ticket{Body: huntNotes(line)}, nil).files; !slices.Equal(got, files) {
		t.Errorf("%q read back as %q", line, got)
	}
}

// With stop-after-fix only a commit of the ticket's code settles a blocker: a
// reworded commit leaves the hunt's commit behind and corrects nothing.
func TestOpenBlockerUnderStopAfterFix(t *testing.T) {
	const id = "01MAZN7BB5AGJK131NKVH52JTE"
	at := time.Date(2026, 12, 29, 8, 0, 0, 0, time.UTC)
	dir, repo := fixtureRepo(t)
	fixtureCommit(t, dir, map[string]string{"other.go": "x"}, "start", at)
	head := fixtureCommit(t, dir, map[string]string{"a.go": "a"}, "fix(H52JTE): a", at.Add(time.Minute))
	tk := &ticket.Ticket{ID: id, StopAfterFix: true, Body: huntNotes("bughunt: change: blocker: a.go:1 - wrong",
		"bughunt: done at "+head[:9]+" - closing hunt, 1 findings (1 change, 1 of them blockers); files: a.go")}
	open := func(want bool, step string) {
		t.Helper()
		if got := repo.HuntCheck(tk); got.Open != want {
			t.Errorf("%s: %+v, want open %v", step, got, want)
		}
	}
	open(true, "at the hunt")
	if err := exec.Command("git", "-C", dir, "commit", "-q", "--amend", "-m", "fix(H52JTE): reworded").Run(); err != nil {
		t.Fatal(err)
	}
	open(true, "reworded")
	if err := exec.Command("git", "-C", dir, "reset", "-q", "--hard", head).Run(); err != nil {
		t.Fatal(err)
	}
	fixtureCommit(t, dir, map[string]string{"new.go": "n"}, "fix(H52JTE): correction", at.Add(2*time.Minute))
	open(false, "corrected")
	tk.StopAfterFix = false
	open(true, "without stop-after-fix a hunt reads it first")
}
