package httpapi

import (
	"net/http"

	"toolshed/internal/config"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

func (a *API) listMembers(w http.ResponseWriter, r *http.Request, who config.Token) error {
	p := query(r)
	q := store.MemberQuery{
		Search:  p.text("q"),
		Tier:    model.Tier(p.oneOf("tier", "basic", "plus", "staff")),
		Blocked: p.flag("blocked"),
		Sort:    p.text("sort"),
		Today:   a.desk.Today(),
		Public:  !seesPersonal(who),
	}
	switch p.oneOf("forgotten", "true", "false", "all") {
	case "", "false":
		q.Forgotten = new(bool)
	case "true":
		yes := true
		q.Forgotten = &yes
	}
	q.Window = p.window(a.cfg.PageSize, q.Sort)
	if p.err != nil {
		return p.err
	}
	page, err := a.store.Members(q)
	if err != nil {
		return listError(err)
	}
	if q.Public {
		writeList(w, mapPage(page, publicMemberOf), q.Sort, func(m publicMember) string { return m.ID })
		return nil
	}
	writeList(w, page, q.Sort, func(m store.MemberRow) string { return m.ID })
	return nil
}

func (a *API) getMember(w http.ResponseWriter, r *http.Request, who config.Token) error {
	id := r.PathValue("id")
	m, ok := a.store.Member(id, a.desk.Today())
	if !ok {
		return notFound("member", id)
	}
	if !seesPersonal(who) {
		writeJSON(w, http.StatusOK, publicMemberOf(m))
		return nil
	}
	writeJSON(w, http.StatusOK, m)
	return nil
}

func (a *API) forgetMember(w http.ResponseWriter, r *http.Request, who config.Token) error {
	m, err := a.desk.As(who.Name).Forget(r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, m)
	return nil
}

func (a *API) createMember(w http.ResponseWriter, r *http.Request, who config.Token) error {
	var body struct {
		Name  string     `json:"name"`
		Email string     `json:"email"`
		Phone string     `json:"phone"`
		Tier  model.Tier `json:"tier"`
	}
	if err := decode(r, &body); err != nil {
		return err
	}
	m, err := a.desk.As(who.Name).AddMember(model.Member{Name: body.Name, Email: body.Email, Phone: body.Phone, Tier: body.Tier})
	if err != nil {
		return err
	}
	w.Header().Set("Location", "/api/v1/members/"+m.ID)
	writeJSON(w, http.StatusCreated, m)
	return nil
}
