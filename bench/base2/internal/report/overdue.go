package report

import (
	"slices"
	"strconv"

	"toolshed/internal/model"
	"toolshed/internal/textutil"
)

// Overdue lists the loans that should have been back, the oldest first.
type Overdue struct {
	Today model.Date    `json:"today"`
	Loans []OverdueLoan `json:"loans"`

	public bool // without the contact data
}

// OverdueLoan is a row of the overdue report with everything needed to call the
// member.
type OverdueLoan struct {
	LoanID        string     `json:"loan_id"`
	ItemID        string     `json:"item_id"`
	ItemName      string     `json:"item_name"`
	MemberID      string     `json:"member_id"`
	MemberName    string     `json:"member_name"`
	Email         *string    `json:"email,omitempty"` // nil if it is not to be shown
	Phone         *string    `json:"phone,omitempty"`
	DueOn         model.Date `json:"due_on"`
	DaysLate      int        `json:"days_late"`
	FeeSoFarCents int64      `json:"fee_so_far_cents"`
}

// Overdue builds the overdue report.
func (r *Reporter) Overdue() *Overdue {
	rep := &Overdue{Today: r.today, Loans: []OverdueLoan{}}
	for _, l := range r.loans() {
		if !l.Overdue(r.today) {
			continue
		}
		m, _ := r.store.Member(l.MemberID, r.today)
		rep.Loans = append(rep.Loans, OverdueLoan{
			LoanID:        l.ID,
			ItemID:        l.ItemID,
			ItemName:      l.ItemName,
			MemberID:      l.MemberID,
			MemberName:    l.MemberName,
			Email:         &m.Email,
			Phone:         &m.Phone,
			DueOn:         l.DueOn,
			DaysLate:      r.today.Sub(l.DueOn),
			FeeSoFarCents: r.feeSoFar(l),
		})
	}
	slices.SortStableFunc(rep.Loans, func(a, b OverdueLoan) int { return a.DueOn.Compare(b.DueOn) })
	return rep
}

// Public returns the report for people who may not see personal data: with short
// names and without the contact data.
func (o *Overdue) Public() *Overdue {
	pub := &Overdue{Today: o.Today, Loans: slices.Clone(o.Loans), public: true}
	for i := range pub.Loans {
		l := &pub.Loans[i]
		l.MemberName, l.Email, l.Phone = model.ShortName(l.MemberName), nil, nil
	}
	return pub
}

func (o *Overdue) columns() []column {
	columns := []column{
		{"loan_id", "Loan"}, {"item_id", "Item"}, {"item_name", "Name"}, {"member_id", "Member"}, {"member_name", "Name"},
	}
	if !o.public {
		columns = append(columns, column{"email", "Email"}, column{"phone", "Phone"})
	}
	return append(columns, column{"due_on", "Due"}, column{"days_late", ">Late"}, column{"fee_so_far", ">Fee"})
}

func (o *Overdue) records() [][]string {
	var rows [][]string
	for _, l := range o.Loans {
		row := []string{l.LoanID, l.ItemID, l.ItemName, l.MemberID, l.MemberName}
		if !o.public {
			row = append(row, *l.Email, *l.Phone)
		}
		rows = append(rows, append(row,
			l.DueOn.String(), strconv.Itoa(l.DaysLate), model.FormatMoney(l.FeeSoFarCents)))
	}
	return rows
}

func (o *Overdue) summary() string {
	return textutil.Plural(len(o.Loans), "overdue loan") + " on " + o.Today.String()
}
