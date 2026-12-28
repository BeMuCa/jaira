package web

import (
	"errors"
	"net/http"
	"net/url"

	"toolshed/internal/desk"
	"toolshed/internal/i18n"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

type loansPage struct {
	Rows   []store.LoanRow
	Pager  pager
	Notice string
	Error  *desk.Error
	// What was typed into the forms, to correct it after an error.
	ItemID, MemberID, LoanID string
}

func (s *Site) showLoans(w http.ResponseWriter, r *http.Request, sess *session) {
	page := loansPage{ItemID: r.URL.Query().Get("item"), MemberID: r.URL.Query().Get("member")}
	if l, ok := s.store.Loan(r.URL.Query().Get("done"), s.desk.Today()); ok {
		page.Notice = noticeFor(language(r), l)
	}
	s.renderLoans(w, r, sess, http.StatusOK, page)
}

// noticeFor confirms what was just done with a loan.
func noticeFor(lang *i18n.Language, l store.LoanRow) string {
	if l.Open() {
		return lang.Text("loans.lent", l.ID, l.ItemName, memberName(lang, l), l.DueOn)
	}
	return lang.Text("loans.returned", l.ID, l.ItemName, lang.Money(l.FeeCents))
}

func (s *Site) renderLoans(w http.ResponseWriter, r *http.Request, sess *session, status int, page loansPage) {
	list, err := s.store.Loans(store.LoanQuery{Status: model.LoanOpen, Sort: "due", Today: s.desk.Today()})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// The page is also the answer to the forms, which have another address.
	u := &url.URL{Path: "/loans", RawQuery: url.Values{"page": {r.URL.Query().Get("page")}}.Encode()}
	page.Pager = newPager(u, list.Total, s.cfg.PageSize)
	from, to := page.Pager.bounds()
	page.Rows = list.Rows[from:to]
	s.render(w, r, sess, status, "loans", language(r).Text("loans.title"), page)
}

func (s *Site) lend(w http.ResponseWriter, r *http.Request, sess *session) {
	page := loansPage{
		ItemID:   model.NormalizeID(r.PostForm.Get("item_id")),
		MemberID: model.NormalizeID(r.PostForm.Get("member_id")),
	}
	l, err := s.desk.As(sess.user).Lend(page.ItemID, page.MemberID)
	s.afterLoan(w, r, sess, page, l, err)
}

func (s *Site) takeBack(w http.ResponseWriter, r *http.Request, sess *session) {
	page := loansPage{LoanID: model.NormalizeID(r.PostForm.Get("loan_id"))}
	l, err := s.desk.As(sess.user).Return(page.LoanID)
	s.afterLoan(w, r, sess, page, l, err)
}

// afterLoan sends the browser back to the loans page, or shows the page with
// the reason when the desk said no.
func (s *Site) afterLoan(w http.ResponseWriter, r *http.Request, sess *session, page loansPage, l store.LoanRow, err error) {
	if err == nil {
		http.Redirect(w, r, "/loans?done="+url.QueryEscape(l.ID), http.StatusSeeOther)
		return
	}
	if !errors.As(err, &page.Error) {
		s.fail(w, r, err)
		return
	}
	status := http.StatusConflict
	if page.Error.Kind == desk.NotFound {
		status = http.StatusNotFound
	}
	s.renderLoans(w, r, sess, status, page)
}
