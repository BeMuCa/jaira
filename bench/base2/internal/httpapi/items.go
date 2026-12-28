package httpapi

import (
	"fmt"
	"hash/fnv"
	"net/http"

	"toolshed/internal/config"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

func (a *API) listItems(w http.ResponseWriter, r *http.Request, _ config.Token) error {
	p := query(r)
	q := store.ItemQuery{
		Search:    p.text("q"),
		Category:  p.text("category"),
		Tag:       p.text("tag"),
		Available: p.flag("available"),
		Sort:      p.text("sort"),
	}
	switch p.oneOf("retired", "true", "false", "all") {
	case "", "false":
		q.Retired = new(bool)
	case "true":
		yes := true
		q.Retired = &yes
	}
	q.Window = p.window(a.cfg.PageSize, q.Sort)
	if p.err != nil {
		return p.err
	}
	page, err := a.store.Items(q)
	if err != nil {
		return listError(err)
	}
	writeList(w, page, q.Sort, func(it store.ItemRow) string { return it.ID })
	return nil
}

func (a *API) getItem(w http.ResponseWriter, r *http.Request, _ config.Token) error {
	id := r.PathValue("id")
	it, ok := a.store.Item(id)
	if !ok {
		return notFound("item", id)
	}
	w.Header().Set("ETag", itemTag(it.Item))
	writeJSON(w, http.StatusOK, it)
	return nil
}

// itemTag returns the entity tag of an item.
func itemTag(it model.Item) string {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s|%s|%s|%d|%d|%t", it.ID, it.Name, it.Category, it.DailyFeeCents, it.DepositCents, it.Retired)
	return fmt.Sprintf(`"%016x"`, h.Sum64())
}

// newItem is the body of POST /items. Copies is a pointer to tell a missing
// value, which means one, from a zero, which is a mistake.
type newItem struct {
	Name          string   `json:"name"`
	Category      string   `json:"category"`
	Tags          []string `json:"tags"`
	Copies        *int     `json:"copies"`
	DailyFeeCents int64    `json:"daily_fee_cents"`
	DepositCents  int64    `json:"deposit_cents"`
	Notes         string   `json:"notes"`
}

func (a *API) createItem(w http.ResponseWriter, r *http.Request, who config.Token) error {
	var body newItem
	if err := decode(r, &body); err != nil {
		return err
	}
	copies := 1
	if body.Copies != nil {
		copies = *body.Copies
	}
	it, err := a.desk.As(who.Name).AddItem(model.Item{
		Name:          body.Name,
		Category:      body.Category,
		Tags:          body.Tags,
		Copies:        copies,
		DailyFeeCents: body.DailyFeeCents,
		DepositCents:  body.DepositCents,
		Notes:         body.Notes,
	})
	if err != nil {
		return err
	}
	w.Header().Set("Location", "/api/v1/items/"+it.ID)
	writeJSON(w, http.StatusCreated, it)
	return nil
}
