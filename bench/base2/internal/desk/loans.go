package desk

import (
	"time"

	"toolshed/internal/fees"
	"toolshed/internal/journal"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

// MaxRenewals is how often a loan can be renewed.
const MaxRenewals = 2

// Lend hands one copy of an item to a member.
func (d *Desk) Lend(itemID, memberID string) (store.LoanRow, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.now()
	today := d.day(now)
	m, ok := d.store.Member(memberID, today)
	if !ok {
		return store.LoanRow{}, notFound("member", memberID, "member_id")
	}
	it, ok := d.store.Item(itemID)
	if !ok {
		return store.LoanRow{}, notFound("item", itemID, "item_id")
	}
	if err := d.mayBorrow(m); err != nil {
		return store.LoanRow{}, err
	}
	if it.Retired {
		return store.LoanRow{}, refuse(CodeItemRetired, it.ID)
	}
	if it.Available < 1 {
		return store.LoanRow{}, refuse(CodeNoCopyLeft, it.ID, it.Copies)
	}
	loan := model.Loan{
		ID:       d.store.NextLoanID(),
		ItemID:   it.ID,
		MemberID: m.ID,
		LentAt:   now,
		DueOn:    d.cfg.NextOpenDay(today.AddDays(d.cfg.LoanDays[m.Tier])),
	}
	if err := d.commit(now, journal.LoanLent, loan); err != nil {
		return store.LoanRow{}, err
	}
	return d.loan(loan.ID, today)
}

func (d *Desk) mayBorrow(m store.MemberRow) error {
	if m.Forgotten {
		return refuse(CodeMemberForgotten, m.ID)
	}
	if m.Blocked {
		return refuse(CodeMemberBlocked, m.ID)
	}
	if m.OverdueLoans > 0 {
		return refuse(CodeMemberOverdue, m.ID)
	}
	if limit := d.cfg.MaxLoans[m.Tier]; m.OpenLoans >= limit {
		return refuse(CodeLoanLimit, m.ID, m.OpenLoans, limit)
	}
	return nil
}

// LoanDetails is a loan as it is shown on its own.
type LoanDetails struct {
	store.LoanRow
	FeeSoFarCents *int64 `json:"fee_so_far_cents,omitempty"` // while it is open
}

// Loan returns a loan with everything there is to say about it.
func (d *Desk) Loan(id string) (LoanDetails, error) {
	today := d.Today()
	l, err := d.loan(id, today)
	if err != nil {
		return LoanDetails{}, err
	}
	details := LoanDetails{LoanRow: l}
	if l.Open() {
		fee := d.feeSoFar(l, today)
		details.FeeSoFarCents = &fee
	}
	return details, nil
}

// feeSoFar returns the fee for the days since the item was lent.
func (d *Desk) feeSoFar(l store.LoanRow, today model.Date) int64 {
	it, _ := d.store.Item(l.ItemID)
	days := max(1, today.Sub(d.day(l.LentAt)))
	late := max(0, today.Sub(l.DueOn))
	lateFee := it.DailyFeeCents * 3 / 2
	fee := int64(days-late)*it.DailyFeeCents + int64(late)*lateFee
	if it.DepositCents > 0 {
		fee = min(fee, it.DepositCents)
	}
	return fee
}

// Return takes an item back and settles the fee.
func (d *Desk) Return(loanID string) (store.LoanRow, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.now()
	today := d.day(now)
	loan, err := d.loan(loanID, today)
	if err != nil {
		return store.LoanRow{}, err
	}
	if !loan.Open() {
		return store.LoanRow{}, refuse(CodeAlreadyReturned, loanID)
	}
	it, _ := d.store.Item(loan.ItemID)
	terms := fees.Terms{
		DailyFeeCents: it.DailyFeeCents,
		DepositCents:  it.DepositCents,
		LentOn:        d.day(loan.LentAt),
		DueOn:         loan.DueOn,
	}
	data := store.Return{ID: loanID, ReturnedAt: now, FeeCents: fees.Fee(terms, today)}
	if err := d.commit(now, journal.LoanReturned, data); err != nil {
		return store.LoanRow{}, err
	}
	return d.loan(loanID, today)
}

// Renew extends a loan by another loan period, counted from its due day.
func (d *Desk) Renew(loanID string) (store.LoanRow, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.now()
	today := d.day(now)
	loan, err := d.loan(loanID, today)
	if err != nil {
		return store.LoanRow{}, err
	}
	m, _ := d.store.Member(loan.MemberID, today)
	it, _ := d.store.Item(loan.ItemID)
	switch {
	case !loan.Open():
		return store.LoanRow{}, refuse(CodeAlreadyReturned, loanID)
	case m.Blocked:
		return store.LoanRow{}, refuse(CodeMemberBlocked, m.ID)
	case it.Retired:
		return store.LoanRow{}, refuse(CodeItemRetired, it.ID)
	case loan.Overdue(today):
		return store.LoanRow{}, refuse(CodeLoanOverdue, loanID, loan.DueOn)
	case loan.Renewals >= MaxRenewals:
		return store.LoanRow{}, refuse(CodeRenewalLimit, loanID, loan.Renewals)
	}
	period := time.Duration(d.cfg.LoanDays[m.Tier]) * 24 * time.Hour
	until := loan.DueOn.In(d.cfg.Location()).Add(period)
	data := store.Renewal{ID: loanID, DueOn: d.cfg.NextOpenDay(d.day(until))}
	if err := d.commit(now, journal.LoanRenewed, data); err != nil {
		return store.LoanRow{}, err
	}
	return d.loan(loanID, today)
}

func (d *Desk) loan(id string, today model.Date) (store.LoanRow, error) {
	loan, ok := d.store.Loan(id, today)
	if !ok {
		return store.LoanRow{}, notFound("loan", id, "")
	}
	return loan, nil
}

// RemindOverdue publishes an event for every loan that is overdue, at most one
// per loan and day, and returns how many there were.
func (d *Desk) RemindOverdue() (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.now()
	today := d.day(now)
	page, err := d.store.Loans(store.LoanQuery{Status: model.LoanOverdue, Today: today})
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, l := range page.Rows {
		if d.store.RemindedOn(l.ID) == today {
			continue
		}
		data := store.Reminder{ID: l.ID, ItemID: l.ItemID, MemberID: l.MemberID, DueOn: l.DueOn, Day: today}
		if err := d.commit(now, journal.LoanOverdue, data); err != nil {
			return sent, err
		}
		sent++
	}
	return sent, nil
}
