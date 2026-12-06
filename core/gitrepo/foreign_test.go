package gitrepo

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

func TestForeignCommit(t *testing.T) {
	for _, c := range []struct {
		in, repo, sha string
		ok            bool
	}{
		{"code@abc1234", "code", "abc1234", true},
		{" my-code@ABCDEF0 ", "my-code", "ABCDEF0", true},
		{"abc1234", "", "", false},
		{"@abc1234", "", "", false},
		{"code@", "", "", false},
		{"code@not-a-sha", "", "", false},
		{"a@b@abc1234", "", "", false},
		{"", "", "", false},
	} {
		repo, sha, ok := ForeignCommit(c.in)
		if repo != c.repo || sha != c.sha || ok != c.ok {
			t.Errorf("ForeignCommit(%q) = %q, %q, %v; want %q, %q, %v", c.in, repo, sha, ok, c.repo, c.sha, c.ok)
		}
	}
}

// The second repository is named after its main checkout, whichever of its
// worktrees is asked, and only with characters a commits: entry carries.
func TestCommitsElsewhereNamesTheRepository(t *testing.T) {
	board, _ := fixtureRepo(t)
	if !Available() {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	code := filepath.Join(root, "my code,repo")
	if out, err := exec.Command("git", "init", "-q", code).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	for _, kv := range [][2]string{{"user.email", "f@example.com"}, {"user.name", "F"}} {
		exec.Command("git", "-C", code, "config", kv[0], kv[1]).Run()
	}
	id := ticket.NewID(time.Now())
	h := ticket.Handle(id)
	base := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	first := fixtureCommit(t, code, map[string]string{"a": "1"}, "fix("+h+"): first", base)
	fixtureCommit(t, code, map[string]string{"b": "1"}, "chore: other", base.Add(time.Minute))
	second := fixtureCommit(t, code, map[string]string{"c": "1"}, "feat("+strings.ToLower(h)+"): second", base.Add(2*time.Minute))

	wt := filepath.Join(root, "wt")
	if out, err := exec.Command("git", "-C", code, "worktree", "add", "-q", wt).CombinedOutput(); err != nil {
		t.Fatalf("worktree: %v\n%s", err, out)
	}
	want := []string{"my-code-repo@" + first, "my-code-repo@" + second}
	defer func() {
		// Letters of another script name a repository as they are.
		cyr := filepath.Join(root, "проект")
		if out, err := exec.Command("git", "init", "-q", cyr).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
		if name, err := (&Repo{Dir: cyr}).name(); err != nil || name != "проект" {
			t.Errorf("name of проект = %q, %v", name, err)
		}
		// Combining marks belong to their letter (Devanagari vowel signs).
		dev := filepath.Join(root, "परियोजना")
		if out, err := exec.Command("git", "init", "-q", dev).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
		if name, err := (&Repo{Dir: dev}).name(); err != nil || name != "परियोजना" {
			t.Errorf("name of परियोजना = %q, %v", name, err)
		}
	}()
	for _, dir := range []string{code, wt} {
		got, err := (&Repo{Dir: dir}).CommitsElsewhere(board, id)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%s: got %q, want %q", dir, got, want)
		}
	}
	if _, err := (&Repo{Dir: wt}).CommitsElsewhere(code, id); err != ErrSameRepository {
		t.Errorf("a worktree of the board's repository: err %v, want ErrSameRepository", err)
	}
}

// A commit recorded from another repository is shown as being there, not as
// garbage and not as missing from this one.
func TestDiffSaysWhereAForeignCommitLives(t *testing.T) {
	_, repo := fixtureRepo(t)
	diff, unavailable := repo.Diff([]string{"code@abc1234", "junk"})
	if !strings.Contains(diff, "commit code@abc1234\n  (in repository code, not this one)") {
		t.Errorf("diff does not place the foreign commit:\n%s", diff)
	}
	if !strings.Contains(diff, "commit junk\n  (not a commit id)") {
		t.Errorf("diff lost the plain refusal:\n%s", diff)
	}
	if len(unavailable) != 2 {
		t.Errorf("unavailable %q, want both", unavailable)
	}
}
