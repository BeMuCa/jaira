//go:build !windows

package queue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTempDir(t *testing.T) {
	queueDir := filepath.Join(t.TempDir(), "queue")
	// A run's folder that is gone, as what such a run left running still has it,
	// is nobody's choice.
	root, err := tempRoot(queueDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", filepath.Join(root, "run-gone"))
	env, remove, err := TempDir(queueDir)
	if err != nil || len(env) != 1 || env[0] == "TMPDIR="+filepath.Join(root, "run-gone") {
		t.Errorf("of an ended run: %v %v", env, err)
	}
	remove()
	for _, own := range []string{t.TempDir(), "/nonexistent/scratch"} {
		t.Setenv("TMPDIR", own)
		if env, remove, err := TempDir(queueDir); len(env) != 0 || err != nil {
			t.Errorf("%s of the caller's own: %v %v", own, env, err)
		} else {
			remove()
		}
	}
	for _, usual := range []string{"", "/tmp", "/tmp/"} {
		t.Setenv("TMPDIR", usual)
		env, remove, err := TempDir(queueDir)
		if err != nil || len(env) != 1 {
			t.Fatalf("%q: %v %v", usual, env, err)
		}
		dir := strings.TrimPrefix(env[0], "TMPDIR=")
		if inMemory(dir) || dir == "/tmp" {
			t.Errorf("%q: %s", usual, dir)
		}
		// Read-only, and a link out, which stays as it is.
		outside := filepath.Join(t.TempDir(), "kept")
		if err := os.Mkdir(outside, 0o500); err != nil {
			t.Fatal(err)
		}
		ro := filepath.Join(dir, "a", "b")
		if err := os.MkdirAll(ro, 0o755); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(ro, "f"), nil, 0o400)
		_ = os.Symlink(outside, filepath.Join(dir, "out"))
		_ = os.Chmod(ro, 0o500)
		//wintrap:ok the file is built without Windows
		_ = os.Chmod(filepath.Dir(ro), 0o000)
		// Another run beside it does not take it for a leftover.
		_, other, err := TempDir(queueDir)
		if err != nil {
			t.Fatal(err)
		}
		other()
		if _, err := os.Stat(dir); err != nil {
			t.Errorf("%q: swept while in use: %v", usual, err)
		}
		remove()
		for _, path := range []string{dir, dir + lockSuffix} {
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Errorf("%q: %s is still there", usual, path)
			}
		}
		//wintrap:ok the file is built without Windows
		if i, err := os.Stat(outside); err != nil || i.Mode().Perm() != 0o500 {
			t.Errorf("%q: touched what a link points to: %v %v", usual, i, err)
		}
	}
}
