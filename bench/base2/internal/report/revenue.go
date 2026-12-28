package report

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"toolshed/internal/model"
	"toolshed/internal/textutil"
)

// Revenue sums up the fees by the month the items came back.
type Revenue struct {
	Period
	Months   []RevenueMonth `json:"months"`
	Returns  int            `json:"returns"`
	FeeCents int64          `json:"fee_cents"`
	// The loans that are still open and what they have cost up to today. They
	// do not depend on the period.
	OpenLoans    int   `json:"open_loans"`
	OpenFeeCents int64 `json:"open_fee_cents"`
}

// RevenueMonth is a row of the revenue report. Months without a return are left
// out.
type RevenueMonth struct {
	Month    string `json:"month"`
	Returns  int    `json:"returns"`
	FeeCents int64  `json:"fee_cents"`
}

// Revenue builds the revenue report for the loans returned in p.
func (r *Reporter) Revenue(p Period) *Revenue {
	rep := &Revenue{Period: p, Months: []RevenueMonth{}}
	months := map[string]RevenueMonth{}
	for _, l := range r.loans() {
		if l.Open() {
			rep.OpenLoans++
			rep.OpenFeeCents += r.feeSoFar(l)
			continue
		}
		if !p.contains(r.day(l.ReturnedAt)) {
			continue
		}
		key := l.ReturnedAt.Format("2006-01")
		m := months[key]
		m.Month = key
		m.Returns++
		m.FeeCents += l.FeeCents
		months[key] = m
		rep.Returns++
		rep.FeeCents += l.FeeCents
	}
	for _, m := range months {
		rep.Months = append(rep.Months, m)
	}
	slices.SortFunc(rep.Months, func(a, b RevenueMonth) int { return cmp.Compare(a.Month, b.Month) })
	return rep
}

func (v *Revenue) columns() []column {
	return []column{{"month", "Month"}, {"returns", ">Returns"}, {"fees", ">Fees"}}
}

func (v *Revenue) records() [][]string {
	var rows [][]string
	for _, m := range v.Months {
		rows = append(rows, []string{m.Month, strconv.Itoa(m.Returns), model.FormatMoney(m.FeeCents)})
	}
	return rows
}

func (v *Revenue) summary() string {
	return fmt.Sprintf("Total: %s, fees %s\nStill open: %s, fees so far %s",
		textutil.Plural(v.Returns, "return"), model.FormatMoney(v.FeeCents),
		textutil.Plural(v.OpenLoans, "loan"), model.FormatMoney(v.OpenFeeCents))
}
