package clock

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileClockFollowsTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clock")
	write := func(s string) {
		if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := OpenFile(path); err == nil {
		t.Fatal("a missing file must be an error")
	}
	write("tomorrow")
	if _, err := OpenFile(path); err == nil {
		t.Fatal("a file without a time must be an error")
	}
	write("2026-03-02T10:00:00+01:00\n")
	c, err := OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	first := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	if !c.Now().Equal(first) {
		t.Errorf("Now = %s", c.Now())
	}
	write("2026-03-05T10:00:00Z")
	if got := c.Now().Sub(first); got != 73*time.Hour {
		t.Errorf("the clock moved by %s", got)
	}
	write("")
	if got := c.Now().Sub(first); got != 73*time.Hour {
		t.Errorf("an empty file moved the clock to %s", got)
	}
}

func TestManualClock(t *testing.T) {
	c := NewManual(time.Unix(100, 0))
	c.Advance(time.Minute)
	if c.Now().Unix() != 160 {
		t.Errorf("Now = %s", c.Now())
	}
	c.Set(time.Unix(5, 0))
	if c.Now().Unix() != 5 {
		t.Errorf("Now = %s", c.Now())
	}
}
