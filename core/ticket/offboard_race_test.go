package ticket

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type operation struct {
	name  string
	filed bool // whether the ticket is filed away afterwards
	run   func(s *Store, id string) error
}

// The four ways a ticket file leaves tickets/.
var offboard = []operation{
	{"archive", true, func(s *Store, id string) error { _, err := s.Archive(id); return err }},
	{"logbook", true, func(s *Store, id string) error { _, err := s.Logbook(id, "as-20261222"); return err }},
	{"reject", true, func(s *Store, id string) error {
		_, err := s.Reject(id, RejectWontfix, "no", "", time.Now())
		return err
	}},
	{"delete", false, func(s *Store, id string) error { _, err := s.Delete(id); return err }},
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

func onePlace(t *testing.T, s *Store, tk *Ticket, filed bool) {
	t.Helper()
	if _, err := os.Stat(tk.Path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the ticket is on the board (stat: %v)", err)
	}
	if got := s.FiledAwayIDs()[tk.ID] != ""; got != filed {
		t.Errorf("filed away: %v, want %v", got, filed)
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

// atCheck runs hook once, under the ticket's lock: after an operation has read
// the ticket and before it has moved it. written waits for the operation's own
// write, which a rejection makes before it moves the file.
type atCheck struct {
	written bool
	fired   atomic.Bool
	hook    func()
}

func (r *atCheck) fire(at bool) {
	if at && r.fired.CompareAndSwap(false, true) {
		r.hook()
	}
}

func (r *atCheck) Record(string, []byte) error           { r.fire(r.written); return nil }
func (r *atCheck) RecordFiled(string, []byte) error      { return nil }
func (r *atCheck) RecordDelete(string) error             { return nil }
func (r *atCheck) Base(string, *Ticket) (*Ticket, error) { r.fire(!r.written); return nil, nil }
func (r *atCheck) RecordRef(string, []byte) error        { return nil }
func (r *atCheck) Replacing(*Ticket) (bool, error)       { return false, nil }

func TestAWriteWhileLeavingTheBoard(t *testing.T) {
	for _, op := range offboard {
		t.Run(op.name, func(t *testing.T) {
			s, ts := trimStore(t, 1)
			var got <-chan error
			s.Recorder = &atCheck{written: op.name == "reject", hook: func() {
				got = beside(func() error { _, err := s.Mutate(ts[0].ID, note); return err })
			}}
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

// A file named by hand has an id in its name that is only a fragment, here one
// that ends another ticket's id. Where the file left while an operation waited
// for the lock, the operation finds nothing, and never that other ticket.
func TestAWaitingOperationNeverTakesAnotherTicketForAHandNamedFile(t *testing.T) {
	write := operation{name: "write", run: func(s *Store, id string) error { _, err := s.Mutate(id, note); return err }}
	for _, op := range append([]operation{write}, offboard...) {
		t.Run(op.name, func(t *testing.T) {
			s, _ := trimStore(t, 0)
			mk := func(id string) *Ticket {
				tk, err := s.Create(map[string]string{FieldID: id, FieldTitle: id, FieldStatus: "done"}, nil, "")
				if err != nil {
					t.Fatal(err)
				}
				return tk
			}
			mine, other := mk("01MAEN3ZSTVY0K0V26DZ7A728Z"), mk("01MAEN40NQ6TR9T7MYCD8WNAH1")
			hand := filepath.Join(s.TicketsDir(), "1-fix.md")
			if err := os.Rename(mine.Path, hand); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(other.Path)
			if err != nil {
				t.Fatal(err)
			}
			unlock, err := s.Lock(mine.ID)
			if err != nil {
				t.Fatal(err)
			}
			got := beside(func() error { return op.run(s, mine.ID) })
			if err := os.Remove(hand); err != nil {
				t.Fatal(err)
			}
			unlock()
			if err := <-got; !errors.Is(err, ErrNotFound) {
				t.Errorf("%s = %v, want ErrNotFound", op.name, err)
			}
			if after, err := os.ReadFile(other.Path); err != nil || string(after) != string(before) {
				t.Errorf("the other ticket was touched: %v", err)
			}
		})
	}
}
