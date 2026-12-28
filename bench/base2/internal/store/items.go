package store

import (
	"cmp"
	"slices"
	"strings"

	"toolshed/internal/model"
	"toolshed/internal/textutil"
)

// ItemRow is an item together with how many copies are lent and how many can be
// borrowed right now.
type ItemRow struct {
	model.Item
	Out       int `json:"out"`
	Available int `json:"available"`
}

// ItemQuery filters and orders the item list. Fields that are not set do not
// restrict the list.
type ItemQuery struct {
	Search    string // words that must occur in ID, name, category, tags or notes
	Category  string
	Tag       string
	Available *bool
	Retired   *bool
	Sort      string // id, name, category or fee, with "-" for descending
	Window
}

var itemKeys = map[string]compareFunc[ItemRow]{
	"id":       byItemID,
	"name":     func(a, b ItemRow) int { return textutil.NaturalCompare(a.Name, b.Name) },
	"category": func(a, b ItemRow) int { return textutil.NaturalCompare(a.Category, b.Category) },
	"fee":      func(a, b ItemRow) int { return cmp.Compare(a.DailyFeeCents, b.DailyFeeCents) },
}

func byItemID(a, b ItemRow) int { return textutil.NaturalCompare(a.ID, b.ID) }

// Item returns the item with the given ID.
func (s *Store) Item(id string) (ItemRow, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	it, ok := s.items[id]
	return s.itemRow(it), ok
}

func (s *Store) itemRow(it model.Item) ItemRow {
	row := ItemRow{Item: it, Out: s.out[it.ID]}
	if !it.Retired {
		row.Available = max(0, it.Copies-row.Out)
	}
	return row
}

// Items returns the items that match q.
func (s *Store) Items(q ItemQuery) (Page[ItemRow], error) {
	compare, err := order(q.Sort, itemKeys, byItemID)
	if err != nil {
		return Page[ItemRow]{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var after ItemRow
	if q.After != "" {
		it, ok := s.items[q.After]
		if !ok {
			return Page[ItemRow]{}, ErrBadCursor
		}
		after = s.itemRow(it)
	}
	rows := []ItemRow{}
	for _, it := range s.items {
		if row := s.itemRow(it); q.matches(row) {
			rows = append(rows, row)
		}
	}
	return cut(rows, compare, q.Window, after), nil
}

func (q ItemQuery) matches(row ItemRow) bool {
	if q.Retired != nil && row.Retired != *q.Retired {
		return false
	}
	if q.Available != nil && (row.Available > 0) != *q.Available {
		return false
	}
	if q.Category != "" && textutil.Fold(row.Category) != textutil.Fold(q.Category) {
		return false
	}
	if q.Tag != "" && !slices.Contains(row.Tags, textutil.Slug(q.Tag)) {
		return false
	}
	if q.Search == "" {
		return true
	}
	text := strings.Join([]string{row.ID, row.Name, row.Category, strings.Join(row.Tags, " "), row.Notes}, " ")
	return textutil.ContainsAll(text, q.Search)
}
