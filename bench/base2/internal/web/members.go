package web

import (
	"net/http"
	"strings"

	"toolshed/internal/i18n"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

type membersPage struct {
	Search  string
	Sort    string
	Columns []sortLink
	Rows    []store.MemberRow
	Pager   pager
}

func (s *Site) listMembers(w http.ResponseWriter, r *http.Request, sess *session) {
	q := store.MemberQuery{
		Search:    strings.TrimSpace(r.URL.Query().Get("q")),
		Forgotten: new(bool),
		Sort:      sortParam(r),
		Today:     s.desk.Today(),
	}
	list, err := s.store.Members(q)
	if err != nil {
		s.listError(w, r, sess, err)
		return
	}
	p := newPager(r.URL, list.Total, s.cfg.PageSize)
	from, to := p.bounds()
	s.render(w, r, sess, http.StatusOK, "members", language(r).Text("members.title"), membersPage{
		Search:  q.Search,
		Sort:    q.Sort,
		Columns: sortLinks(r, q.Sort, "id", "name", "tier"),
		Rows:    list.Rows[from:to],
		Pager:   p,
	})
}

type memberPage struct {
	Member store.MemberRow
	Loans  []memberLoan
}

type memberLoan struct {
	store.LoanRow
	FeeSoFar int64
}

func (s *Site) showMember(w http.ResponseWriter, r *http.Request, sess *session) {
	id := r.PathValue("id")
	today := s.desk.Today()
	m, ok := s.store.Member(id, today)
	if !ok {
		s.notFound(w, r, sess, "message.no_member", id)
		return
	}
	loans, err := s.store.Loans(store.LoanQuery{Status: model.LoanOpen, Member: id, Sort: "due", Today: today})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	page := memberPage{Member: m}
	for _, l := range loans.Rows {
		page.Loans = append(page.Loans, memberLoan{l, s.feeSoFar(l, today)})
	}
	title := m.Name
	if m.Forgotten {
		title = language(r).Text("member.former")
	}
	s.render(w, r, sess, http.StatusOK, "member", title, page)
}

// memberStatus is the code of what the desk has to know first about a member.
func memberStatus(m store.MemberRow) string {
	switch {
	case m.Forgotten:
		return "forgotten"
	case m.Blocked:
		return "blocked"
	case m.OverdueLoans > 0:
		return "overdue"
	}
	return "active"
}

// memberName returns the name to show for a loan.
func memberName(lang *i18n.Language, l store.LoanRow) string {
	if l.MemberForgotten {
		return lang.Text("member.former")
	}
	return l.MemberName
}

// feeSoFar returns what an open loan would cost if it came back today.
func (s *Site) feeSoFar(l store.LoanRow, today model.Date) int64 {
	it, _ := s.store.Item(l.ItemID)
	days := max(1, today.Sub(model.DateOf(l.LentAt, s.cfg.Location())))
	fee := it.DailyFeeCents * int64(days)
	if l.Renewals == 0 && today.After(l.DueOn) {
		fee += it.DailyFeeCents * int64(today.Sub(l.DueOn)) / 2
	}
	if it.DepositCents > 0 {
		fee = min(fee, it.DepositCents)
	}
	return fee
}
