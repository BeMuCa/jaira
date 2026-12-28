package store

import (
	"bytes"
	"cmp"
	"encoding/json"
	"strconv"
	"time"

	"toolshed/internal/journal"
)

// LogEntry is one event in the history of the records it concerns. It names them
// by ID only and never holds personal data, so it can be shown to everybody and
// stays when a member is forgotten.
type LogEntry struct {
	Seq      int64     `json:"seq"`
	At       time.Time `json:"at"`
	By       string    `json:"by"`
	Type     string    `json:"type"`
	ItemID   string    `json:"item_id,omitempty"`
	MemberID string    `json:"member_id,omitempty"`
	LoanID   string    `json:"loan_id,omitempty"`
	Changes  Changes   `json:"changes"`
}

// Changes are the fields that got a new value, with that value.
type Changes map[string]json.RawMessage

// set notes a new value. The values are fields of records, which can always be
// encoded.
func (c Changes) set(field string, value any) { c[field], _ = json.Marshal(value) }

// difference returns the fields in which the record now differs from the one
// before.
func difference(before, now any) Changes {
	old, changes := fieldsOf(before), fieldsOf(now)
	for field, value := range changes {
		if bytes.Equal(old[field], value) {
			delete(changes, field)
		}
	}
	return changes
}

func fieldsOf(record any) Changes {
	raw, _ := json.Marshal(record)
	fields := Changes{}
	json.Unmarshal(raw, &fields)
	return fields
}

// LogQuery selects the log of an item or of a member.
type LogQuery struct {
	Item   string
	Member string
	Sort   string // seq, with "-" for the newest first
	Window
}

var logKeys = map[string]compareFunc[LogEntry]{"seq": bySeq}

func bySeq(a, b LogEntry) int { return cmp.Compare(a.Seq, b.Seq) }

// Position is the text a window for the log uses to name an entry.
func (e LogEntry) Position() string { return strconv.FormatInt(e.Seq, 10) }

// about returns the ID of the record that the event changed.
func (e LogEntry) about() string { return cmp.Or(e.LoanID, e.MemberID, e.ItemID) }

// Log returns the changes that concern the record in q.
func (s *Store) Log(q LogQuery) (Page[LogEntry], error) {
	compare, err := order(q.Sort, logKeys, bySeq)
	if err != nil {
		return Page[LogEntry]{}, err
	}
	var after LogEntry
	if q.After != "" {
		if after.Seq, err = strconv.ParseInt(q.After, 10, 64); err != nil {
			return Page[LogEntry]{}, ErrBadCursor
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	rows := []LogEntry{}
	for _, e := range s.log {
		if (q.Item == "" || e.ItemID == q.Item) && (q.Member == "" || e.MemberID == q.Member) {
			rows = append(rows, e)
		}
	}
	return cut(rows, compare, q.Window, after), nil
}

// note adds an event to the log.
func (s *Store) note(ev journal.Event, about LogEntry) {
	about.Seq, about.At, about.By, about.Type = ev.Seq, ev.At, ev.By, ev.Type
	if about.Changes == nil {
		about.Changes = Changes{}
	}
	s.log = append(s.log, about)
}
