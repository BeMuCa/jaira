// Package journal keeps the append-only file journal.jsonl that every change is
// written to before it counts, and the lock that keeps a second process away.
package journal

import (
	"encoding/json"
	"fmt"
	"time"
)

// The event types. A type, once released, keeps its name and its data for good;
// see docs/journal.md.
const (
	ItemAdded       = "item.added"
	ItemEdited      = "item.edited"
	ItemRetired     = "item.retired"
	MemberAdded     = "member.added"
	MemberBlocked   = "member.blocked"
	MemberUnblocked = "member.unblocked"
	MemberForgotten = "member.forgotten"
	LoanLent        = "loan.lent"
	LoanRenewed     = "loan.renewed"
	LoanReturned    = "loan.returned"
	LoanOverdue     = "loan.overdue"
)

// Event is one accepted change, one line in the journal.
type Event struct {
	Seq int64     `json:"seq"`
	At  time.Time `json:"at"`
	// By is the name of the token the change came with, or CommandLine or
	// System. It is empty in events that were written before format 2.
	By   string          `json:"by,omitempty"`
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// The names in By that do not belong to a token.
const (
	CommandLine = "cli"
	System      = "system" // the jobs
)

// NewEvent builds an event with data encoded as JSON.
func NewEvent(seq int64, at time.Time, by, eventType string, data any) (Event, error) {
	if by == "" {
		return Event{}, fmt.Errorf("%s: nobody is named who did it", eventType)
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return Event{}, fmt.Errorf("encode %s: %w", eventType, err)
	}
	return Event{Seq: seq, At: at, By: by, Type: eventType, Data: raw}, nil
}

// Decode reads the data of the event into v.
func (ev Event) Decode(v any) error {
	if err := json.Unmarshal(ev.Data, v); err != nil {
		return fmt.Errorf("event %d (%s): %w", ev.Seq, ev.Type, err)
	}
	return nil
}
