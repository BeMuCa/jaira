// Package store keeps the state of the library in memory. The state is what the
// snapshot and the events in the journal add up to; it changes only by
// appending an event.
package store

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"toolshed/internal/fsutil"
	"toolshed/internal/journal"
	"toolshed/internal/model"
)

// Store is the state of one data directory. It is safe for concurrent use.
type Store struct {
	dir     string
	lock    *journal.Lock
	journal *journal.Journal

	mu       sync.RWMutex
	items    map[string]model.Item
	members  map[string]model.Member
	loans    map[string]model.Loan
	out      map[string]int        // copies lent, by item
	reminded map[string]model.Date // day of the last overdue event, by loan
	log      []LogEntry            // in the order of the events

	lastItem, lastMember, lastLoan int

	// Where the state came from: the last event of the snapshot and the first
	// one of the journal, 0 without any.
	snapshotSeq, firstSeq int64
}

// Open locks dir and rebuilds the state from it. Things that were repaired on
// the way are reported to warn.
func Open(dir string, warn func(string)) (*Store, error) {
	if info, err := os.Stat(dir); err != nil {
		return nil, err
	} else if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", dir)
	}
	lock, err := journal.Acquire(dir)
	if err != nil {
		return nil, err
	}
	s := &Store{
		dir:      dir,
		lock:     lock,
		items:    map[string]model.Item{},
		members:  map[string]model.Member{},
		loans:    map[string]model.Loan{},
		out:      map[string]int{},
		reminded: map[string]model.Date{},
		log:      []LogEntry{},
	}
	if err := s.load(warn); err != nil {
		lock.Release()
		return nil, err
	}
	return s, nil
}

func (s *Store) load(warn func(string)) error {
	if err := fsutil.RemoveLeftovers(s.dir); err != nil {
		return err
	}
	snap, err := readSnapshot(s.dir)
	if err != nil {
		return err
	}
	s.restore(snap)
	s.snapshotSeq = snap.Seq
	j, rec, err := journal.Open(s.dir, func(ev journal.Event) error {
		if s.firstSeq == 0 {
			s.firstSeq = ev.Seq
		}
		return s.apply(ev)
	})
	if err != nil {
		return err
	}
	if rec.CutBytes > 0 {
		warn(fmt.Sprintf("%s: line %d was not complete, cut off %d bytes",
			journal.FileName, rec.Line, rec.CutBytes))
	}
	j.SetSeq(snap.Seq)
	s.journal = j
	// The program may have been stopped between forgetting a member and erasing
	// the data from all files.
	if err := s.eraseForgotten(); err != nil {
		j.Close()
		return err
	}
	return nil
}

// Append writes an event to the journal and applies it to the state. by is the
// name of the token that asked for the change, or journal.CommandLine or
// journal.System.
func (s *Store) Append(at time.Time, by, eventType string, data any) (journal.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ev, err := s.journal.Append(at, by, eventType, data)
	if err != nil {
		return journal.Event{}, err
	}
	return ev, s.apply(ev)
}

// Compact moves the state into a new snapshot and empties the journal.
func (s *Store) Compact(at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := writeSnapshot(s.dir, s.snapshot(at)); err != nil {
		return err
	}
	s.snapshotSeq, s.firstSeq = s.journal.Seq(), 0
	return s.journal.Reset()
}

// Close closes the journal and gives the data directory back.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return errors.Join(s.journal.Close(), s.lock.Release())
}

// Seq returns the number of the last event.
func (s *Store) Seq() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.journal.Seq()
}

// Counts returns how many items, members and loans there are.
func (s *Store) Counts() (items, members, loans int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items), len(s.members), len(s.loans)
}

// NextItemID returns the ID the next item gets. IDs are never used twice.
func (s *Store) NextItemID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return model.ItemID(s.lastItem + 1)
}

// NextMemberID returns the ID the next member gets.
func (s *Store) NextMemberID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return model.MemberID(s.lastMember + 1)
}

// NextLoanID returns the ID the next loan gets.
func (s *Store) NextLoanID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return model.LoanID(s.lastLoan + 1)
}
