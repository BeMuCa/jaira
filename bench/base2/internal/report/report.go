// Package report answers the questions of the yearly meeting: what is overdue,
// what came in, and which items are used.
package report

import (
	"time"

	"toolshed/internal/model"
	"toolshed/internal/store"
)

// Reporter builds reports from the state of the store.
type Reporter struct {
	store *store.Store
	loc   *time.Location
	today model.Date
}

// New returns a reporter for the day today in the zone loc.
func New(st *store.Store, loc *time.Location, today model.Date) *Reporter {
	return &Reporter{store: st, loc: loc, today: today}
}

// Period is a span of days. A bound that is not set leaves that side open.
type Period struct {
	From model.Date `json:"from"`
	To   model.Date `json:"to"`
}

// ParsePeriod reads the bounds of a period, either of which may be empty. The
// errors name the bound at fault as "from" or "to".
func ParsePeriod(from, to string) (Period, error) {
	var p Period
	if err := p.From.UnmarshalText([]byte(from)); err != nil {
		return p, &model.FieldError{Field: "from", Msg: err.Error()}
	}
	if err := p.To.UnmarshalText([]byte(to)); err != nil {
		return p, &model.FieldError{Field: "to", Msg: err.Error()}
	}
	if !p.From.IsZero() && !p.To.IsZero() && p.To.Before(p.From) {
		return p, &model.FieldError{Field: "to", Msg: "the period ends before it begins"}
	}
	return p, nil
}

func (p Period) contains(d model.Date) bool {
	if !p.From.IsZero() && d.Before(p.From) {
		return false
	}
	return p.To.IsZero() || d.Before(p.To)
}

func (r *Reporter) day(t time.Time) model.Date { return model.DateOf(t, r.loc) }

// loans returns all loans of the library in the order of their IDs.
func (r *Reporter) loans() []store.LoanRow {
	// Only an unknown sort key or position can fail here, and none is given.
	page, _ := r.store.Loans(store.LoanQuery{Today: r.today})
	return page.Rows
}

// feeSoFar returns what an open loan has cost up to today.
func (r *Reporter) feeSoFar(l store.LoanRow) int64 {
	it, _ := r.store.Item(l.ItemID)
	days := r.today.Sub(r.day(l.LentAt)) + 1
	fee := int64(days) * it.DailyFeeCents
	if late := r.today.Sub(l.DueOn); late > 0 {
		fee += int64(late) * it.DailyFeeCents / 2
	}
	if it.DepositCents > 0 && fee > it.DepositCents {
		fee = it.DepositCents
	}
	return fee
}
