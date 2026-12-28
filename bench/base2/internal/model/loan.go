package model

import "time"

// Loan is one copy of an item in the hands of one member.
type Loan struct {
	ID         string    `json:"id"`
	ItemID     string    `json:"item_id"`
	MemberID   string    `json:"member_id"`
	LentAt     time.Time `json:"lent_at"`
	DueOn      Date      `json:"due_on"`
	ReturnedAt time.Time `json:"returned_at,omitzero"`
	FeeCents   int64     `json:"fee_cents"`
	Renewals   int       `json:"renewals"`
}

// LoanStatus is where a loan stands on a given day.
type LoanStatus string

// The states of a loan. An overdue loan is an open one past its due day.
const (
	LoanOpen     LoanStatus = "open"
	LoanOverdue  LoanStatus = "overdue"
	LoanReturned LoanStatus = "returned"
)

// Open reports whether the item is still with the member.
func (l Loan) Open() bool { return l.ReturnedAt.IsZero() }

// Overdue reports whether the item should have been back before today. On the
// due day itself a loan is still in time.
func (l Loan) Overdue(today Date) bool { return l.Open() && l.DueOn.Before(today) }

// Status returns where the loan stands today.
func (l Loan) Status(today Date) LoanStatus {
	switch {
	case !l.Open():
		return LoanReturned
	case l.Overdue(today):
		return LoanOverdue
	}
	return LoanOpen
}
