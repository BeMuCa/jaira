package httpapi

import (
	"net/http"

	"toolshed/internal/config"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

func (a *API) listLoans(w http.ResponseWriter, r *http.Request, who config.Token) error {
	p := query(r)
	q := store.LoanQuery{
		Status: model.LoanStatus(p.oneOf("status", "open", "overdue", "returned")),
		Item:   p.text("item"),
		Member: p.text("member"),
		Sort:   p.text("sort"),
		Today:  a.desk.Today(),
	}
	q.Window = p.window(a.cfg.PageSize, q.Sort)
	if p.err != nil {
		return p.err
	}
	page, err := a.store.Loans(q)
	if err != nil {
		return listError(err)
	}
	if !seesPersonal(who) {
		page = mapPage(page, store.LoanRow.Public)
	}
	writeList(w, page, q.Sort, func(l store.LoanRow) string { return l.ID })
	return nil
}

func (a *API) getLoan(w http.ResponseWriter, r *http.Request, who config.Token) error {
	l, err := a.desk.Loan(r.PathValue("id"))
	if err != nil {
		return err
	}
	if !seesPersonal(who) {
		l.LoanRow = l.LoanRow.Public()
	}
	writeJSON(w, http.StatusOK, l)
	return nil
}

func (a *API) createLoan(w http.ResponseWriter, r *http.Request, who config.Token) error {
	var body struct {
		ItemID   string `json:"item_id"`
		MemberID string `json:"member_id"`
	}
	if err := decode(r, &body); err != nil {
		return err
	}
	l, err := a.desk.As(who.Name).Lend(body.ItemID, body.MemberID)
	if err != nil {
		return err
	}
	w.Header().Set("Location", "/api/v1/loans/"+l.ID)
	writeJSON(w, http.StatusCreated, l)
	return nil
}

func (a *API) returnLoan(w http.ResponseWriter, r *http.Request, who config.Token) error {
	return writeLoan(w, r, a.desk.As(who.Name).Return)
}

func (a *API) renewLoan(w http.ResponseWriter, r *http.Request, who config.Token) error {
	return writeLoan(w, r, a.desk.As(who.Name).Renew)
}

// writeLoan runs an action of the desk on the loan in the path. These requests
// have no body.
func writeLoan(w http.ResponseWriter, r *http.Request, action func(id string) (store.LoanRow, error)) error {
	l, err := action(r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, l)
	return nil
}
