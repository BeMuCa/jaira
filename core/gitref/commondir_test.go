package gitref

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The clone's .git directory is the same one however its root is spelled.
func TestCommonDirIsTheClonesOwn(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	clone, sub, wt := filepath.Join(root, "clone"), filepath.Join(root, "clone", "a", "b"), filepath.Join(root, "wt")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"-c", "user.name=t", "-c", "user.email=t@example.test", "commit", "--quiet", "--allow-empty", "-m", "x"},
		{"worktree", "add", "--quiet", wt},
	} {
		if out, err := exec.Command("git", append([]string{"-C", clone}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	link := func(name, to string) string {
		at := filepath.Join(root, name)
		if err := os.Symlink(to, at); err != nil {
			t.Skip("no symlinks here:", err)
		}
		return at
	}
	want := filepath.Join(clone, ".git")
	for _, dir := range []string{clone, sub, wt, link("to-clone", clone), link("to-sub", sub), link("to-wt", wt)} {
		if got := (&Repo{Dir: dir}).CommonDir(); got != want {
			t.Errorf("from %s: %s, want %s", dir, got, want)
		}
	}
	if got := (&Repo{Dir: root}).CommonDir(); got != "" {
		t.Errorf("outside a repository: %s", got)
	}
}
