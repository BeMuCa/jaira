package bgrun_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/bgrun"
)

func TestHoldLetsOneInAtATime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "x.lock")
	release, ok := bgrun.Hold(path, 0, time.Minute)
	if !ok || !bgrun.Held(path) {
		t.Fatalf("ok %v, held %v", ok, bgrun.Held(path))
	}
	if again, ok := bgrun.Hold(path, 0, time.Minute); ok {
		t.Error("a second holder got in")
	} else {
		again() // must be safe, and must not free the first one's lock
	}
	if !bgrun.Held(path) {
		t.Error("the loser's release freed the lock")
	}
	time.AfterFunc(50*time.Millisecond, release)
	release2, ok := bgrun.Hold(path, 10*time.Second, time.Minute)
	if !ok {
		t.Fatal("waiting did not get the lock once it was free")
	}
	release2()
	// The file stays behind, and means nothing: a killed holder leaves one too.
	if _, err := os.Stat(path); err != nil {
		t.Error(err)
	}
	if bgrun.Held(path) {
		t.Error("held by nobody")
	}
}

// A place that cannot hold a lock runs the task rather than never.
func TestHoldWithoutAPlaceForTheLockLetsEverybodyIn(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	release, ok := bgrun.Hold(filepath.Join(file, "x.lock"), 0, time.Minute)
	release()
	if !ok {
		t.Error("refused")
	}
}

// A run that never ends keeps the lock for its time and no longer, and its late
// release does not take the lock from the one that followed.
func TestAHungHolderLosesTheLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	hung, ok := bgrun.Hold(path, 0, 50*time.Millisecond)
	if !ok {
		t.Fatal("not taken")
	}
	next, ok := bgrun.Hold(path, 10*time.Second, time.Minute)
	if !ok {
		t.Fatal("a hung holder kept the lock")
	}
	defer next()
	hung()
	if !bgrun.Held(path) {
		t.Error("the hung one's release freed the next one's lock")
	}
}
