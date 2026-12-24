// Package queue is the one line heavy commands of a machine wait in, whatever
// repository they belong to: one runs at a time, the rest wait their turn.
//
// There is no service behind it, only files under ~/.jaira/queue and locks the
// kernel holds. Everyone in the line has a file of its own and keeps it locked
// for as long as the process lives, so an entry whose lock can be had belongs
// to nobody any more: a killed process leaves nothing anybody has to clear up.
//
//	registry.lock  held for moments, around every look at the entries
//	run.lock       held by the one whose command runs
//	<time>-<pid>.json  one per process in the line, in the order it came
//
// The order comes from the entries, that only one runs from run.lock alone: a
// clock set back mixes up who is next, never how many run.
package queue

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Entry is one process in the line.
type Entry struct {
	PID     int       `json:"pid"`
	Ticket  string    `json:"ticket"`
	Repo    string    `json:"repo"`
	Command string    `json:"command"`
	Queued  time.Time `json:"queued_at"`
	// Started is when its command got its turn; nil while it waits.
	Started *time.Time `json:"started_at"`
}

// poll is how often somebody waiting looks whether it is their turn.
const poll = 300 * time.Millisecond

// Slot is a turn in the line. Release gives it back.
type Slot struct {
	dir   string
	path  string
	entry *os.File
	run   *os.File
}

// Acquire joins the line in dir and returns once it is e's turn. waiting is
// called once, and only when somebody is ahead, with everybody who is.
func Acquire(dir string, e Entry, waiting func(ahead []Entry)) (*Slot, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Slot{dir: dir}
	if err := s.join(e); err != nil {
		return nil, err
	}
	for told := false; ; time.Sleep(poll) {
		ahead, err := s.try(e)
		if err != nil {
			s.Release()
			return nil, err
		}
		if s.run != nil {
			return s, nil
		}
		// Nobody ahead and no turn yet: whoever ran last is just leaving.
		if !told && len(ahead) > 0 {
			waiting(ahead)
			told = true
		}
	}
}

// join puts e at the end of the line.
func (s *Slot) join(e Entry) error {
	unlock, err := registry(s.dir)
	if err != nil {
		return err
	}
	defer unlock()
	s.path = filepath.Join(s.dir, fmt.Sprintf("%020d-%d.json", e.Queued.UnixNano(), e.PID))
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	s.entry = f
	ok, err := tryLock(f)
	if err == nil && !ok {
		err = errors.New("somebody else holds it")
	}
	if err == nil {
		err = write(f, e)
	}
	if err != nil {
		f.Close()
		os.Remove(s.path)
		return fmt.Errorf("%s: %w", s.path, err)
	}
	return nil
}

// try takes the turn when nobody is ahead, and says who is otherwise.
func (s *Slot) try(e Entry) ([]Entry, error) {
	unlock, err := registry(s.dir)
	if err != nil {
		return nil, err
	}
	defer unlock()
	line, err := live(s.dir, s.path)
	if err != nil {
		return nil, err
	}
	var ahead []Entry
	for _, l := range line {
		if l.path == s.path {
			break
		}
		ahead = append(ahead, l.Entry)
	}
	if len(ahead) > 0 {
		return ahead, nil
	}
	f, err := os.OpenFile(filepath.Join(s.dir, "run.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	ok, err := tryLock(f)
	if err != nil || !ok {
		f.Close()
		return nil, err
	}
	now := time.Now()
	e.Started = &now
	if err := write(s.entry, e); err != nil {
		f.Close()
		return nil, err
	}
	s.run = f
	return nil, nil
}

// Release leaves the line. Closing the files is what lets go of the locks.
func (s *Slot) Release() {
	unlock, err := registry(s.dir)
	s.entry.Close()
	os.Remove(s.path)
	if s.run != nil {
		s.run.Close()
	}
	if err == nil {
		unlock()
	}
}

// List returns everybody in the line in dir, the one running first.
func List(dir string) ([]Entry, error) {
	out := []Entry{}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return out, nil
	}
	unlock, err := registry(dir)
	if err != nil {
		return nil, err
	}
	defer unlock()
	line, err := live(dir, "")
	if err != nil {
		return nil, err
	}
	for _, l := range line {
		out = append(out, l.Entry)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Started != nil && out[j].Started == nil })
	return out, nil
}

type located struct {
	Entry
	path string
}

// live reads the line in order and removes the entries whose process is gone.
// own is the caller's entry, which is not probed. The registry lock has to be
// held: an entry just made and not locked yet would be taken for a dead one.
func live(dir, own string) ([]located, error) {
	files, err := os.ReadDir(dir) // sorted by name, which is by arrival
	if err != nil {
		return nil, err
	}
	var out []located
	for _, de := range files {
		if filepath.Ext(de.Name()) != ".json" {
			continue
		}
		p := filepath.Join(dir, de.Name())
		if p != own {
			f, err := os.OpenFile(p, os.O_RDWR, 0)
			if err != nil {
				return nil, err
			}
			dead, err := tryLock(f)
			f.Close()
			if err != nil {
				return nil, fmt.Errorf("%s: %w", p, err)
			}
			if dead {
				os.Remove(p)
				continue
			}
		}
		l := located{path: p}
		// One that does not parse still has a living process behind it, so it
		// keeps its place, only without a name.
		if b, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(b, &l.Entry)
		}
		out = append(out, l)
	}
	return out, nil
}

// registry takes the lock every look at the entries happens under.
func registry(dir string) (unlock func(), err error) {
	path := filepath.Join(dir, "registry.lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := waitLock(f); err != nil {
		f.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return func() { f.Close() }, nil
}

func write(f *os.File, e Entry) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if err := f.Truncate(0); err != nil {
		return err
	}
	_, err = f.WriteAt(append(b, '\n'), 0)
	return err
}
