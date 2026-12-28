package fees

import (
	"testing"

	"toolshed/internal/model"
)

// The examples are the ones in docs/fees.md.
func TestFee(t *testing.T) {
	terms := Terms{
		DailyFeeCents: 125,
		DepositCents:  6000,
		LentOn:        model.Date{Year: 2026, Month: 3, Day: 2},
		DueOn:         model.Date{Year: 2026, Month: 3, Day: 9},
	}
	for _, tt := range []struct {
		name string
		day  model.Date
		want int64
	}{
		{"same day", model.Date{Year: 2026, Month: 3, Day: 2}, 125},
		{"next day", model.Date{Year: 2026, Month: 3, Day: 3}, 125},
		{"on the due day", model.Date{Year: 2026, Month: 3, Day: 9}, 875},
		{"one day late", model.Date{Year: 2026, Month: 3, Day: 10}, 1062},
		{"two days late", model.Date{Year: 2026, Month: 3, Day: 11}, 1250},
		{"months late", model.Date{Year: 2026, Month: 6, Day: 2}, 6000},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := Fee(terms, tt.day); got != tt.want {
				t.Errorf("Fee = %d, want %d", got, tt.want)
			}
		})
	}
	terms.DepositCents = 0
	if got := Fee(terms, model.Date{Year: 2026, Month: 6, Day: 2}); got != 92*125+85*125/2 {
		t.Errorf("without a deposit there is no limit, got %d", got)
	}
}
