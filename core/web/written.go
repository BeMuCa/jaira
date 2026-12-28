package web

import "net/http"

// Written is a ticket as one write left it, in the shape of Board.Detail.
type Written = map[string]any

// written is the ticket a write answers with: the state the write itself
// handed back, else one read now. A removed ticket has no id and no state.
func written(hd *Handle, r *http.Request, id string, wrote Written, err error) (map[string]any, error) {
	switch {
	case err != nil:
		return nil, nil
	case id == "":
		return map[string]any{"deleted": true, "id": r.PathValue("id")}, nil
	case wrote != nil:
		return wrote, nil
	}
	return hd.Board.Detail(id)
}
