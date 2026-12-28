package web

import (
	"errors"
	"net/http"
	"strings"

	"toolshed/internal/model"
	"toolshed/internal/store"
)

type itemsPage struct {
	Search  string
	Sort    string
	Columns []sortLink
	Rows    []store.ItemRow
	Pager   pager
}

func (s *Site) listItems(w http.ResponseWriter, r *http.Request, sess *session) {
	key := listKey{
		search: strings.TrimSpace(r.URL.Query().Get("q")),
		sort:   sortParam(r),
	}
	rows, err := s.items.get(key, func() ([]store.ItemRow, error) {
		active := false
		page, err := s.store.Items(store.ItemQuery{Search: key.search, Sort: key.sort, Retired: &active})
		return page.Rows, err
	})
	if err != nil {
		s.listError(w, r, sess, err)
		return
	}
	p := newPager(r.URL, len(rows), s.cfg.PageSize)
	from, to := p.bounds()
	s.render(w, r, sess, http.StatusOK, "items", language(r).Text("items.title"), itemsPage{
		Search:  key.search,
		Sort:    key.sort,
		Columns: sortLinks(r, key.sort, "id", "name", "category", "fee"),
		Rows:    rows[from:to],
		Pager:   p,
	})
}

// sortParam returns the sort key of a list page; lists are sorted by name
// unless a column was clicked.
func sortParam(r *http.Request) string {
	if sort := r.URL.Query().Get("sort"); sort != "" {
		return sort
	}
	return "name"
}

func (s *Site) listError(w http.ResponseWriter, r *http.Request, sess *session, err error) {
	if errors.Is(err, store.ErrBadSort) {
		s.message(w, r, sess, http.StatusBadRequest, "message.bad_request", "message.bad_sort")
		return
	}
	s.fail(w, r, err)
}

type itemPage struct {
	Item  store.ItemRow
	Loans []store.LoanRow
}

func (s *Site) showItem(w http.ResponseWriter, r *http.Request, sess *session) {
	id := r.PathValue("id")
	it, ok := s.store.Item(id)
	if !ok {
		s.notFound(w, r, sess, "message.no_item", id)
		return
	}
	loans, err := s.store.Loans(store.LoanQuery{Status: model.LoanOpen, Item: id, Sort: "due", Today: s.desk.Today()})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, sess, http.StatusOK, "item", it.Name, itemPage{Item: it, Loans: loans.Rows})
}
