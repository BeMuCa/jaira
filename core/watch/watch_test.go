package watch

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatchNamesTheFilesOfABurst(t *testing.T) {
	dir := t.TempDir()
	ch, closeFn, err := Watch(dir)
	if err != nil {
		t.Skipf("no file watcher here: %v", err)
	}
	defer closeFn()
	a, b := filepath.Join(dir, "a.md"), filepath.Join(dir, "b.md")
	for _, p := range []string{a, b} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case paths := <-ch:
		got := map[string]bool{}
		for _, p := range paths {
			got[p] = true
		}
		if !got[a] || !got[b] {
			t.Fatalf("burst lists %v, want both %s and %s", paths, a, b)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no change reported within 3s")
	}
}

func TestCloseStopsAndMayRepeat(t *testing.T) {
	_, closeFn, err := Watch(t.TempDir())
	if err != nil {
		t.Skip(err)
	}
	closeFn()
	closeFn()
}
