package report

import (
	"cmp"
	"slices"
	"strconv"

	"toolshed/internal/model"
	"toolshed/internal/store"
	"toolshed/internal/textutil"
)

// Usage shows how often each item was lent, the most wanted first.
type Usage struct {
	Period
	Items []UsageItem `json:"items"`
}

// UsageItem is a row of the usage report.
type UsageItem struct {
	ItemID     string     `json:"item_id"`
	Name       string     `json:"name"`
	Category   string     `json:"category"`
	Lent       int        `json:"lent"`
	Renewals   int        `json:"renewals"`
	DaysOut    int        `json:"days_out"`
	LastLentOn model.Date `json:"last_lent_on"`
}

// Usage builds the usage report for the loans that began in p. Items that were
// never lent are listed with zeros, because those are the candidates for the
// next flea market. Retired items are listed only if they were lent.
func (r *Reporter) Usage(p Period) (*Usage, error) {
	items, err := r.store.Items(store.ItemQuery{})
	if err != nil {
		return nil, err
	}
	used := map[string]*UsageItem{}
	for _, l := range r.loans() {
		if p.contains(r.day(l.LentAt)) {
			u := used[l.ItemID]
			if u == nil {
				u = &UsageItem{}
				used[l.ItemID] = u
			}
			r.count(u, l)
		}
	}
	rep := &Usage{Period: p, Items: []UsageItem{}}
	for _, it := range items.Rows {
		u := used[it.ID]
		if u == nil && it.Retired {
			continue
		}
		if u == nil {
			u = &UsageItem{}
		}
		u.ItemID, u.Name, u.Category = it.ID, it.Name, it.Category
		rep.Items = append(rep.Items, *u)
	}
	slices.SortStableFunc(rep.Items, func(a, b UsageItem) int { return cmp.Compare(b.Lent, a.Lent) })
	return rep, nil
}

func (r *Reporter) count(u *UsageItem, l store.LoanRow) {
	lent, back := r.day(l.LentAt), r.today
	if !l.Open() {
		back = r.day(l.ReturnedAt)
	}
	u.Lent++
	u.Renewals += l.Renewals
	u.DaysOut += max(0, back.Sub(lent))
	if u.LastLentOn.IsZero() || lent.After(u.LastLentOn) {
		u.LastLentOn = lent
	}
}

func (u *Usage) columns() []column {
	return []column{
		{"item_id", "Item"}, {"name", "Name"}, {"category", "Category"}, {"lent", ">Lent"},
		{"renewals", ">Renewals"}, {"days_out", ">Days out"}, {"last_lent_on", "Last lent"},
	}
}

func (u *Usage) records() [][]string {
	var rows [][]string
	for _, it := range u.Items {
		rows = append(rows, []string{
			it.ItemID, it.Name, it.Category, strconv.Itoa(it.Lent), strconv.Itoa(it.Renewals),
			strconv.Itoa(it.DaysOut), it.LastLentOn.String(),
		})
	}
	return rows
}

func (u *Usage) summary() string { return textutil.Plural(len(u.Items), "item") }
