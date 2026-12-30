package cli

import (
	"os"
	"path/filepath"
	"testing"
)

// The typed path stays wherever it leads to the same working tree: worktrees
// are placed beside it, and earlier starts placed them there.
func TestHerePathKeepsTheTypedPathInItsOwnTree(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	clone, other := filepath.Join(root, "clone"), filepath.Join(root, "other")
	for _, d := range []string{filepath.Join(clone, ".git"), filepath.Join(clone, "a"), filepath.Join(other, ".git")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := func(at, to string) string {
		if err := os.Symlink(to, at); err != nil {
			t.Skip("no symlinks here:", err)
		}
		return at
	}
	toClone := link(filepath.Join(root, "to-clone"), clone)
	bare := link(filepath.Join(root, "bare"), filepath.Join(clone, "a"))
	foreign := link(filepath.Join(other, "foreign"), filepath.Join(clone, "a"))

	was := g.dir
	t.Cleanup(func() { g.dir = was })
	for dir, want := range map[string]string{
		clone:                       clone,
		toClone:                     toClone,
		filepath.Join(toClone, "a"): filepath.Join(toClone, "a"),
		bare:                        filepath.Join(clone, "a"),
		foreign:                     filepath.Join(clone, "a"),
	} {
		g.dir = dir
		if got, err := herePath(); err != nil || got != want {
			t.Errorf("herePath of %s: %s (%v), want %s", dir, got, err, want)
		}
	}
}
