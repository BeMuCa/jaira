package httpapi

import (
	"net/http"

	"toolshed/internal/config"
	"toolshed/internal/store"
)

func (a *API) itemLog(w http.ResponseWriter, r *http.Request, _ config.Token) error {
	id := r.PathValue("id")
	if _, ok := a.store.Item(id); !ok {
		return notFound("item", id)
	}
	return a.writeLog(w, r, store.LogQuery{Item: id})
}

func (a *API) memberLog(w http.ResponseWriter, r *http.Request, _ config.Token) error {
	id := r.PathValue("id")
	if _, ok := a.store.Member(id, a.desk.Today()); !ok {
		return notFound("member", id)
	}
	return a.writeLog(w, r, store.LogQuery{Member: id})
}

func (a *API) writeLog(w http.ResponseWriter, r *http.Request, q store.LogQuery) error {
	p := query(r)
	q.Sort = p.text("sort")
	q.Window = p.window(a.cfg.PageSize, q.Sort)
	if p.err != nil {
		return p.err
	}
	page, err := a.store.Log(q)
	if err != nil {
		return listError(err)
	}
	writeList(w, page, q.Sort, store.LogEntry.Position)
	return nil
}
