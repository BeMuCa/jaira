package store

import (
	"toolshed/internal/model"
	"toolshed/internal/textutil"
)

// LoanRow is a loan together with the names a person wants to read next to the
// IDs, and where it stands today.
type LoanRow struct {
	model.Loan
	ItemName   string           `json:"item_name"`
	MemberName string           `json:"member_name"`
	Status     model.LoanStatus `json:"status"`

	// MemberForgotten says that MemberName is not a name.
	MemberForgotten bool `json:"-"`
}

// Public returns the loan as people see it who may not see personal data.
func (l LoanRow) Public() LoanRow {
	if !l.MemberForgotten {
		l.MemberName = model.ShortName(l.MemberName)
	}
	return l
}

// LoanQuery filters and orders the loan list. The status "open" includes the
// overdue loans.
type LoanQuery struct {
	Status model.LoanStatus
	Item   string
	Member string
	Sort   string // id, due or lent, with "-" for descending
	Today  model.Date
	Window
}

var loanKeys = map[string]compareFunc[LoanRow]{
	"id":   byLoanID,
	"due":  func(a, b LoanRow) int { return a.DueOn.Compare(b.DueOn) },
	"lent": func(a, b LoanRow) int { return a.LentAt.Compare(b.LentAt) },
}

func byLoanID(a, b LoanRow) int { return textutil.NaturalCompare(a.ID, b.ID) }

// Loan returns the loan with the given ID and its status today.
func (s *Store) Loan(id string, today model.Date) (LoanRow, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.loans[id]
	return s.loanRow(l, today), ok
}

func (s *Store) loanRow(l model.Loan, today model.Date) LoanRow {
	m := s.members[l.MemberID]
	return LoanRow{
		Loan:            l,
		ItemName:        s.items[l.ItemID].Name,
		MemberName:      m.Name,
		Status:          l.Status(today),
		MemberForgotten: m.Forgotten,
	}
}

// Loans returns the loans that match q.
func (s *Store) Loans(q LoanQuery) (Page[LoanRow], error) {
	compare, err := order(q.Sort, loanKeys, byLoanID)
	if err != nil {
		return Page[LoanRow]{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	after, ok := s.loans[q.After]
	if q.After != "" && !ok {
		return Page[LoanRow]{}, ErrBadCursor
	}
	rows := []LoanRow{}
	for _, l := range s.loans {
		if q.matches(l) {
			rows = append(rows, s.loanRow(l, q.Today))
		}
	}
	return cut(rows, compare, q.Window, s.loanRow(after, q.Today)), nil
}

func (q LoanQuery) matches(l model.Loan) bool {
	if (q.Item != "" && l.ItemID != q.Item) || (q.Member != "" && l.MemberID != q.Member) {
		return false
	}
	switch q.Status {
	case model.LoanOpen:
		return l.Open()
	case "":
		return true
	}
	return l.Status(q.Today) == q.Status
}

// RemindedOn returns the day of the last overdue event for a loan.
func (s *Store) RemindedOn(loanID string) model.Date {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.reminded[loanID]
}
