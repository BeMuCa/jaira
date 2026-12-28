package jobs

import (
	"bytes"
	"errors"
	"log"
	"strings"
	"testing"
	"time"

	"toolshed/internal/clock"
)

func TestDaily(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	c := clock.NewManual(time.Date(2026, 3, 2, 8, 59, 0, 0, berlin))
	r := NewRunner(c, log.New(&bytes.Buffer{}, "", 0))
	runs := 0
	r.Daily("count", 9, berlin, func() error { runs++; return nil })
	for _, step := range []struct {
		wait time.Duration
		want int
	}{
		{0, 0}, {time.Minute, 1}, {time.Hour, 1}, {14 * time.Hour, 1}, {9 * time.Hour, 2}, {72 * time.Hour, 3},
	} {
		c.Advance(step.wait)
		r.Tick()
		r.Tick()
		if runs != step.want {
			t.Errorf("at %s the job ran %d times, want %d", c.Now(), runs, step.want)
		}
	}
}

func TestEvery(t *testing.T) {
	c := clock.NewManual(time.Date(2026, 3, 2, 8, 0, 0, 0, time.UTC))
	r := NewRunner(c, log.New(&bytes.Buffer{}, "", 0))
	runs := 0
	r.Every("count", time.Hour, func() error { runs++; return nil })
	r.Tick()
	c.Advance(59 * time.Minute)
	r.Tick()
	if runs != 1 {
		t.Errorf("ran %d times in the first hour", runs)
	}
	c.Advance(time.Minute)
	r.Tick()
	if runs != 2 {
		t.Errorf("ran %d times after an hour", runs)
	}
}

func TestFailureIsLoggedAndDoesNotStopOthers(t *testing.T) {
	var out bytes.Buffer
	r := NewRunner(clock.NewManual(time.Unix(0, 0)), log.New(&out, "", 0))
	ran := false
	r.Every("bad", time.Hour, func() error { return errors.New("no paper") })
	r.Every("good", time.Hour, func() error { ran = true; return nil })
	r.Tick()
	if !ran || !strings.Contains(out.String(), "job bad: no paper") {
		t.Errorf("ran = %t, log %q", ran, out.String())
	}
}
