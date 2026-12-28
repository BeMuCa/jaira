package store

import (
	"cmp"
	"slices"
	"strings"

	"toolshed/internal/model"
	"toolshed/internal/textutil"
)

// MemberRow is a member together with the number of loans they have now.
type MemberRow struct {
	model.Member
	OpenLoans    int `json:"open_loans"`
	OverdueLoans int `json:"overdue_loans"`
}

// MemberQuery filters and orders the member list.
type MemberQuery struct {
	Search    string // words that must occur in ID, name, email or phone
	Tier      model.Tier
	Blocked   *bool
	Forgotten *bool
	Sort      string // id, name or tier, with "-" for descending
	Today     model.Date
	// Public leaves out the personal data before the list is searched and
	// sorted, so that a search cannot be used to find it out.
	Public bool
	Window
}

var memberKeys = map[string]compareFunc[MemberRow]{
	"id":   byMemberID,
	"name": func(a, b MemberRow) int { return textutil.NaturalCompare(a.Name, b.Name) },
	"tier": func(a, b MemberRow) int {
		return cmp.Compare(slices.Index(model.Tiers, a.Tier), slices.Index(model.Tiers, b.Tier))
	},
}

func byMemberID(a, b MemberRow) int { return textutil.NaturalCompare(a.ID, b.ID) }

// Member returns the member with the given ID, with the loans counted as of
// today.
func (s *Store) Member(id string, today model.Date) (MemberRow, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.members[id]
	row := MemberRow{Member: m}
	for _, l := range s.loans {
		if l.MemberID == id {
			row.count(l, today)
		}
	}
	return row, ok
}

func (row *MemberRow) count(l model.Loan, today model.Date) {
	if l.Open() {
		row.OpenLoans++
	}
	if l.Overdue(today) {
		row.OverdueLoans++
	}
}

// MemberByEmail returns the member with the given address.
func (s *Store) MemberByEmail(email string) (model.Member, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, m := range s.members {
		if email != "" && m.Email == email {
			return m, true
		}
	}
	return model.Member{}, false
}

// Members returns the members that match q.
func (s *Store) Members(q MemberQuery) (Page[MemberRow], error) {
	compare, err := order(q.Sort, memberKeys, byMemberID)
	if err != nil {
		return Page[MemberRow]{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	after, ok := s.members[q.After]
	if q.After != "" && !ok {
		return Page[MemberRow]{}, ErrBadCursor
	}
	if q.Public {
		after = after.Public()
	}
	found := map[string]*MemberRow{}
	for id, m := range s.members {
		if q.Public {
			m = m.Public()
		}
		if q.matches(m) {
			found[id] = &MemberRow{Member: m}
		}
	}
	for _, l := range s.loans {
		if row := found[l.MemberID]; row != nil {
			row.count(l, q.Today)
		}
	}
	rows := make([]MemberRow, 0, len(found))
	for _, row := range found {
		rows = append(rows, *row)
	}
	return cut(rows, compare, q.Window, MemberRow{Member: after}), nil
}

func (q MemberQuery) matches(m model.Member) bool {
	if q.Tier != "" && m.Tier != q.Tier {
		return false
	}
	if q.Blocked != nil && m.Blocked != *q.Blocked {
		return false
	}
	if q.Forgotten != nil && m.Forgotten != *q.Forgotten {
		return false
	}
	text := strings.Join([]string{m.ID, m.Name, m.Email, m.Phone}, " ")
	return q.Search == "" || textutil.ContainsAll(text, q.Search)
}
