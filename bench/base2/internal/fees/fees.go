// Package fees computes what a loan costs. The rules are written down for
// people in docs/fees.md.
package fees

import "toolshed/internal/model"

// Terms is everything about a loan that its fee depends on.
type Terms struct {
	DailyFeeCents int64
	DepositCents  int64
	LentOn        model.Date
	DueOn         model.Date
}

// Fee returns the fee in cents for bringing the item back on the day returned.
func Fee(t Terms, returned model.Date) int64 {
	days := max(1, returned.Sub(t.LentOn))
	late := max(0, returned.Sub(t.DueOn))
	fee := t.DailyFeeCents * int64(days)
	// Half a cent is rounded in favour of the member, once for the whole loan.
	fee += t.DailyFeeCents * int64(late) / 2
	if t.DepositCents > 0 {
		fee = min(fee, t.DepositCents)
	}
	return fee
}
