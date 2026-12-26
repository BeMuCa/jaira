package release

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestHintTodayIsTrueOncePerLocalDay(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "not", "there yet")
	// Two instants of one local day that are two days in UTC, and the reverse.
	zone := time.FixedZone("east", 10*3600)
	morning := time.Date(2026, 12, 26, 8, 0, 0, 0, zone)
	for i, c := range []struct {
		at   time.Time
		want bool
	}{
		{morning, true},
		{morning, false},
		{morning.Add(15 * time.Hour), false},
		{morning.Add(17 * time.Hour), true},
		{morning.Add(18 * time.Hour), false},
	} {
		if got := HintToday(dir, c.at); got != c.want {
			t.Errorf("call %d at %s = %v, want %v", i, c.at, got, c.want)
		}
	}
	if marks, _ := filepath.Glob(filepath.Join(dir, "*")); len(marks) != 1 {
		t.Errorf("marks left behind: %v, want today's only", marks)
	}
}

// Two time zones a date apart, taking turns: each day's hint comes once.
func TestHintTodaySurvivesTwoTimeZones(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	ahead, behind := now.In(time.FixedZone("ahead", 14*3600)), now.In(time.FixedZone("behind", -11*3600))
	for _, order := range [][]time.Time{{ahead, behind}, {behind, ahead}} {
		dir, given := t.TempDir(), 0
		for i := range 8 {
			if HintToday(dir, order[i%2]) {
				given++
			}
		}
		if given > 3 {
			t.Errorf("%d hints in 8 turns, want no more than 3", given)
		}
	}
}

func TestHintTodayIsTrueForOneOfManyAtOnce(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	var given atomic.Int32
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if HintToday(dir, now) {
				given.Add(1)
			}
		}()
	}
	wg.Wait()
	if n := given.Load(); n != 1 {
		t.Errorf("%d of 32 gave the hint, want 1", n)
	}
}

func TestHintTodayIsTrueWhenTheMarkCannotBeWritten(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	dirs := []string{filepath.Join(file, "sub")}
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		sealed := t.TempDir()
		if err := os.Chmod(sealed, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(sealed, 0o755) })
		dirs = append(dirs, sealed)
	}
	for _, dir := range dirs {
		for range 2 {
			if !HintToday(dir, time.Now()) {
				t.Errorf("HintToday(%s) = false though no mark can be written", dir)
			}
		}
	}
}
