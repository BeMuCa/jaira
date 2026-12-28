// Package clock is the only source of the current time in toolshed. Everything
// that depends on a date - due days, reminders, retries, sessions - asks a
// Clock, so a person can rehearse a whole month in a few minutes.
package clock

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// PollInterval is how often a waiting loop wakes up to ask the clock whether
// something is due. Loops cannot sleep until a due time, because a file clock
// may jump.
const PollInterval = 100 * time.Millisecond

// Clock tells the current time.
type Clock interface {
	Now() time.Time
}

// System is the clock of the machine.
type System struct{}

// Now returns the time of the machine.
func (System) Now() time.Time { return time.Now() }

// File is a clock that shows whatever time is written in a file. The file holds
// one RFC 3339 time and is read again on every call.
type File struct {
	path string

	mu   sync.Mutex
	last time.Time
}

// OpenFile returns the clock kept in path. The file must hold a valid time when
// the clock is opened.
func OpenFile(path string) (*File, error) {
	t, err := readTime(path)
	if err != nil {
		return nil, err
	}
	return &File{path: path, last: t}, nil
}

// Now returns the time written in the file. While the file cannot be read, for
// example because an editor is just replacing it, the clock stands still.
func (f *File) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	if t, err := readTime(f.path); err == nil {
		f.last = t
	}
	return f.last
}

func readTime(path string) (time.Time, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return time.Time{}, fmt.Errorf("clock file: %w", err)
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(string(raw)))
	if err != nil {
		return time.Time{}, fmt.Errorf("clock file %s: want a time like 2026-03-02T10:00:00+01:00", path)
	}
	return t, nil
}

// Manual is a clock that is set by hand. Tests use it.
type Manual struct {
	mu  sync.Mutex
	now time.Time
}

// NewManual returns a clock standing at t.
func NewManual(t time.Time) *Manual { return &Manual{now: t} }

// Now returns the time the clock was last set to.
func (m *Manual) Now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.now
}

// Set moves the clock to t.
func (m *Manual) Set(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = t
}

// Advance moves the clock forward by d.
func (m *Manual) Advance(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = m.now.Add(d)
}
