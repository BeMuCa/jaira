package ticket

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// The four ways a ticket file leaves tickets/.
var offboard = []struct {
	name  string
	filed int // files of the ticket off the board afterwards
	run   func(s *Store, id string) error
}{
	{"archive", 1, func(s *Store, id string) error { _, err := s.Archive(id); return err }},
	{"logbook", 1, func(s *Store, id string) error { _, err := s.Logbook(id, "as-20261222", nil); return err }},
	{"reject", 1, func(s *Store, id string) error {
		_, err := s.Reject(id, RejectWontfix, "no", "", time.Now())
		return err
	}},
	{"delete", 0, func(s *Store, id string) error { _, err := s.Delete(id, nil); return err }},
}

func note(tk *Ticket) error { return AppendNote(tk.Doc(), "beside", time.Now(), "as") }

// beside runs fn in its own goroutine and waits until it returned or, held
// back by the ticket's lock, a second passed. The channel carries its error.
func beside(fn func() error) <-chan error {
	done, got := make(chan error, 1), make(chan error, 1)
	go func() { done <- fn() }()
	select {
	case err := <-done:
		got <- err
	case <-time.After(time.Second):
		go func() { got <- <-done }()
	}
	return got
}

func onePlace(t *testing.T, s *Store, tk *Ticket, filed int) {
	t.Helper()
	if _, err := os.Stat(tk.Path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the ticket is on the board (stat: %v)", err)
	}
	n := 0
	if p := s.FiledAwayIDs()[tk.ID]; p != "" {
		n = 1
	}
	if n != filed {
		t.Errorf("%d filed copies, want %d", n, filed)
	}
}

func TestAWriteBeforeLeavingTheBoard(t *testing.T) {
	for _, op := range offboard {
		t.Run(op.name, func(t *testing.T) {
			s, ts := trimStore(t, 1)
			var got <-chan error
			if _, err := s.Mutate(ts[0].ID, func(tk *Ticket) error {
				got = beside(func() error { return op.run(s, ts[0].ID) })
				return note(tk)
			}); err != nil {
				t.Fatalf("write: %v", err)
			}
			if err := <-got; err != nil {
				t.Fatalf("%s: %v", op.name, err)
			}
			onePlace(t, s, ts[0], op.filed)
		})
	}
}

// atCheck runs hook once, the first time a ticket passing when is asked about:
// after the operation has read it and before it has moved it.
type atCheck struct {
	when func(*Ticket) bool
	once sync.Once
	hook func()
}

func (r *atCheck) Record(string, []byte) error      { return nil }
func (r *atCheck) RecordFiled(string, []byte) error { return nil }
func (r *atCheck) RecordDelete(string) error        { return nil }
func (r *atCheck) CheckFresh(t *Ticket) error {
	if r.when(t) {
		fire := false
		r.once.Do(func() { fire = true })
		if fire {
			r.hook()
		}
	}
	return nil
}

func TestAWriteWhileLeavingTheBoard(t *testing.T) {
	// delete asks no CheckFresh, so it has no such moment to stop at.
	for _, op := range offboard[:3] {
		t.Run(op.name, func(t *testing.T) {
			s, ts := trimStore(t, 1)
			var got <-chan error
			r := &atCheck{when: func(tk *Ticket) bool { return op.name != "reject" || tk.Rejected.Kind != "" }}
			r.hook = func() {
				got = beside(func() error { _, err := s.Mutate(ts[0].ID, note); return err })
			}
			s.Recorder = r
			if err := op.run(s, ts[0].ID); err != nil {
				t.Fatalf("%s: %v", op.name, err)
			}
			if got == nil {
				t.Fatal("the moment never came; this test proves nothing")
			}
			if err := <-got; !errors.Is(err, ErrNotFound) {
				t.Errorf("the write that waited: %v, want ErrNotFound", err)
			}
			onePlace(t, s, ts[0], op.filed)
		})
	}
}

// A file renamed while a write waited for the lock is still the ticket.
func TestAWriteFindsAFileRenamedWhileItWaited(t *testing.T) {
	s, ts := trimStore(t, 1)
	unlock, err := s.Lock(ts[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	got := beside(func() error { _, err := s.Mutate(ts[0].ID, note); return err })
	renamed := filepath.Join(s.TicketsDir(), Filename(ts[0].ID, "another title"))
	if err := os.Rename(ts[0].Path, renamed); err != nil {
		t.Fatal(err)
	}
	unlock()
	if err := <-got; err != nil {
		t.Fatalf("write: %v", err)
	}
	if raw, err := os.ReadFile(renamed); err != nil || !strings.Contains(string(raw), "beside") {
		t.Errorf("the note is not in the renamed file (%v)", err)
	}
	if _, err := os.Stat(ts[0].Path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the old name was written again (stat: %v)", err)
	}
}
