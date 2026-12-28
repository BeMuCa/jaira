package store

import (
	"fmt"
	"time"

	"toolshed/internal/journal"
	"toolshed/internal/model"
)

// The data of the events that do not carry a whole record.
type (
	// Ref is the data of the events that only say which record they are about,
	// like item.retired.
	Ref struct {
		ID string `json:"id"`
	}

	// Renewal is the data of loan.renewed.
	Renewal struct {
		ID    string     `json:"id"`
		DueOn model.Date `json:"due_on"`
	}

	// Return is the data of loan.returned.
	Return struct {
		ID         string    `json:"id"`
		ReturnedAt time.Time `json:"returned_at"`
		FeeCents   int64     `json:"fee_cents"`
	}

	// Reminder is the data of loan.overdue. Day is the day of the reminder.
	Reminder struct {
		ID       string     `json:"id"`
		ItemID   string     `json:"item_id"`
		MemberID string     `json:"member_id"`
		DueOn    model.Date `json:"due_on"`
		Day      model.Date `json:"day"`
	}
)

// apply is the only place where the state changes after loading a snapshot. Every
// event leaves an entry in the log of the records it concerns.
func (s *Store) apply(ev journal.Event) error {
	switch ev.Type {
	case journal.ItemAdded, journal.ItemEdited:
		var it model.Item
		if err := ev.Decode(&it); err != nil {
			return err
		}
		if it.Tags == nil {
			it.Tags = []string{}
		}
		about := LogEntry{ItemID: it.ID}
		if ev.Type == journal.ItemEdited {
			about.Changes = difference(s.items[it.ID], it)
		}
		s.putItem(it)
		s.note(ev, about)
	case journal.ItemRetired:
		it, err := lookup(ev, s.items)
		if err != nil {
			return err
		}
		about := LogEntry{ItemID: it.ID, Changes: Changes{}}
		it.Retired = true
		s.items[it.ID] = it
		about.Changes.set("retired", true)
		s.note(ev, about)
	case journal.MemberAdded, journal.MemberBlocked, journal.MemberUnblocked, journal.MemberForgotten:
		return s.applyMember(ev)
	case journal.LoanLent, journal.LoanRenewed, journal.LoanReturned, journal.LoanOverdue:
		return s.applyLoan(ev)
	default:
		return fmt.Errorf("event %d has the unknown type %q, was it written by a newer version?", ev.Seq, ev.Type)
	}
	return nil
}

func (s *Store) applyMember(ev journal.Event) error {
	if ev.Type == journal.MemberAdded {
		var m model.Member
		if err := ev.Decode(&m); err != nil {
			return err
		}
		s.putMember(m)
		s.note(ev, LogEntry{MemberID: m.ID})
		return nil
	}
	m, err := lookup(ev, s.members)
	if err != nil {
		return err
	}
	about := LogEntry{MemberID: m.ID, Changes: Changes{}}
	if ev.Type == journal.MemberForgotten {
		m = m.Forget()
		about.Changes.set("forgotten", true)
	} else {
		m.Blocked = ev.Type == journal.MemberBlocked
		about.Changes.set("blocked", m.Blocked)
	}
	s.members[m.ID] = m
	s.note(ev, about)
	return nil
}

func (s *Store) applyLoan(ev journal.Event) error {
	if ev.Type == journal.LoanLent {
		var l model.Loan
		if err := ev.Decode(&l); err != nil {
			return err
		}
		s.putLoan(l)
		about := LogEntry{ItemID: l.ItemID, MemberID: l.MemberID, LoanID: l.ID, Changes: Changes{}}
		about.Changes.set("due_on", l.DueOn)
		s.note(ev, about)
		return nil
	}
	l, err := lookup(ev, s.loans)
	if err != nil {
		return err
	}
	about := LogEntry{ItemID: l.ItemID, MemberID: l.MemberID, LoanID: l.ID, Changes: Changes{}}
	switch ev.Type {
	case journal.LoanRenewed:
		var data Renewal
		if err := ev.Decode(&data); err != nil {
			return err
		}
		l.DueOn = data.DueOn
		l.Renewals++
		about.Changes.set("due_on", l.DueOn)
	case journal.LoanReturned:
		var data Return
		if err := ev.Decode(&data); err != nil {
			return err
		}
		l.ReturnedAt = data.ReturnedAt
		l.FeeCents = data.FeeCents
		s.out[l.ItemID]--
		delete(s.reminded, l.ID)
		about.Changes.set("fee_cents", l.FeeCents)
	case journal.LoanOverdue:
		var data Reminder
		if err := ev.Decode(&data); err != nil {
			return err
		}
		s.reminded[l.ID] = data.Day
	}
	s.loans[l.ID] = l
	s.note(ev, about)
	return nil
}

// lookup finds the record an event is about by the id in its data.
func lookup[T any](ev journal.Event, records map[string]T) (T, error) {
	var ref Ref
	var none T
	if err := ev.Decode(&ref); err != nil {
		return none, err
	}
	record, ok := records[ref.ID]
	if !ok {
		return none, fmt.Errorf("event %d (%s) is about %q, which does not exist", ev.Seq, ev.Type, ref.ID)
	}
	return record, nil
}

func (s *Store) putItem(it model.Item) {
	if it.Tags == nil {
		it.Tags = []string{}
	}
	s.items[it.ID] = it
	if n, ok := model.IDNumber(model.ItemPrefix, it.ID); ok {
		s.lastItem = max(s.lastItem, n)
	}
}

func (s *Store) putMember(m model.Member) {
	s.members[m.ID] = m
	if n, ok := model.IDNumber(model.MemberPrefix, m.ID); ok {
		s.lastMember = max(s.lastMember, n)
	}
}

func (s *Store) putLoan(l model.Loan) {
	s.loans[l.ID] = l
	if l.Open() {
		s.out[l.ItemID]++
	}
	if n, ok := model.IDNumber(model.LoanPrefix, l.ID); ok {
		s.lastLoan = max(s.lastLoan, n)
	}
}
