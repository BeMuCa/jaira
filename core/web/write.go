package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// TicketInput is a new ticket: the fields 'jaira create' takes that a form
// has. Only Title is required; the lane is the board's first and the board is
// today's when they are empty.
type TicketInput struct {
	Title    string   `json:"title"`
	Goal     string   `json:"goal"`
	Context  string   `json:"context"`
	Assignee string   `json:"assignee"`
	Board    string   `json:"board"`
	Lane     string   `json:"lane"`
	DoD      []string `json:"dod"`
	Tags     []string `json:"tags"`
}

// TicketPatch sets fields of a ticket: a nil one stays as it is. id, status
// and approved are not here, and a request naming one is refused as an unknown
// key — the lane changes by a move, an approval by a person leaving a lane.
type TicketPatch struct {
	Title     *string `json:"title"`
	Goal      *string `json:"goal"`
	Context   *string `json:"context"`
	Assignee  *string `json:"assignee"`
	Tier      *string `json:"tier"`
	Question  *string `json:"question"`
	Mode      *string `json:"mode"`
	WaitingOn *string `json:"waiting_on"`
	Body      *string `json:"body"`
	// Version is the version the client read (the ticket answer's "version"); when it
	// is given and the ticket was written since, the patch is refused 409
	// instead of overwriting what another session wrote.
	Version string `json:"version"`
}

// ItemEdit changes one checklist item. Section is dod (the default), plan or
// after-done; a nil State, empty Text or empty Proof leaves that part as it is.
type ItemEdit struct {
	Section string  `json:"section"`
	State   *string `json:"state"`
	Text    string  `json:"text"`
	Proof   string  `json:"proof"`
}

// ItemsAdd appends items to a checklist.
type ItemsAdd struct {
	Section string   `json:"section"`
	Items   []string `json:"items"`
}

// Reject is a rejection: the reason is required, the kind is wontfix unless
// DuplicateOf names the original.
type Reject struct {
	Why         string `json:"why"`
	Kind        string `json:"kind"`
	DuplicateOf string `json:"duplicate_of"`
}

// Writer is every ticket write the CLI can make, as one repository's source
// takes it. Each one returns the refusal wrapped in ErrInvalid, ErrNotFound or
// ErrConflict, so the handler answers 400, 404 or 409, and anything else 500.
// Nothing here has a rule of its own: the implementation calls core/edit.
type Writer interface {
	CreateTicket(in TicketInput) (id string, err error)
	PatchTicket(id string, p TicketPatch) error
	AddNote(id, text string) error
	SetItem(id string, n int, e ItemEdit) error
	AddItems(id string, a ItemsAdd) error
	SetTags(id string, add, remove []string) error
	SetMilestones(id string, add, remove []string) error
	// Claim and Release are 'jaira claim' and 'jaira claim --release' for
	// the web session; they are not 'jaira release', which gives the ticket
	// back to its ref.
	Claim(id string) error
	Release(id string) error
	Reject(id string, r Reject) error
	Archive(id string) error
	Restore(id string) error
	Logbook(id string) error
	// Delete removes the file for good; confirm must be the ticket's handle.
	Delete(id, confirm string) error
}

// maxWrite bounds a request body: a ticket body is prose, and a megabyte is
// far more of it than anybody types.
const maxWrite = 1 << 20

// decode reads a request body strictly: unknown keys and trailing data are
// refused, as is a body over maxWrite. An empty body is io.EOF for the caller
// to accept or refuse.
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxWrite))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		var big *http.MaxBytesError
		switch {
		case errors.Is(err, io.EOF):
			return io.EOF
		case errors.As(err, &big):
			return fmt.Errorf("the request is over %d bytes: %w", big.Limit, ErrInvalid)
		}
		return fmt.Errorf("%v: %w", err, ErrInvalid)
	}
	if dec.More() {
		return fmt.Errorf("one JSON object, nothing after it: %w", ErrInvalid)
	}
	return nil
}

// need decodes a body that has to be there.
func need(w http.ResponseWriter, r *http.Request, v any, want string) error {
	err := decode(w, r, v)
	if errors.Is(err, io.EOF) {
		return fmt.Errorf("want %s: %w", want, ErrInvalid)
	}
	return err
}

// writeRoutes registers the write endpoints of one repository.
func (h *Hub) writeRoutes(mux *http.ServeMux) {
	const t = "/api/repos/{repo}/tickets"
	mux.HandleFunc("POST "+t, h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, _ string) (string, error) {
		var in TicketInput
		if err := need(w, r, &in, `{"title": ..., "goal": ..., "context": ..., "dod": [...], "tags": [...], "assignee": ..., "board": ..., "lane": ...}`); err != nil {
			return "", err
		}
		return hd.Writer.CreateTicket(in)
	}))
	mux.HandleFunc("PATCH "+t+"/{id}", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		var p TicketPatch
		if err := need(w, r, &p, `{"title"|"goal"|"context"|"assignee"|"tier"|"question"|"mode"|"waiting_on"|"body": "..."}`); err != nil {
			return "", err
		}
		return id, hd.Writer.PatchTicket(id, p)
	}))
	mux.HandleFunc("POST "+t+"/{id}/notes", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		var b struct {
			Text string `json:"text"`
		}
		if err := need(w, r, &b, `{"text": "<the note>"}`); err != nil {
			return "", err
		}
		return id, hd.Writer.AddNote(id, b.Text)
	}))
	mux.HandleFunc("POST "+t+"/{id}/dod", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		var a ItemsAdd
		if err := need(w, r, &a, `{"section": "dod|plan|after-done", "items": ["..."]}`); err != nil {
			return "", err
		}
		return id, hd.Writer.AddItems(id, a)
	}))
	mux.HandleFunc("PATCH "+t+"/{id}/dod/{n}", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil || n < 1 {
			return "", fmt.Errorf("item number must be a positive integer, got %q: %w", r.PathValue("n"), ErrInvalid)
		}
		var e ItemEdit
		if err := need(w, r, &e, `{"section": "dod|plan|after-done", "state": "todo|doing|done|superseded", "text": ..., "proof": ...}`); err != nil {
			return "", err
		}
		return id, hd.Writer.SetItem(id, n, e)
	}))
	mux.HandleFunc("POST "+t+"/{id}/tags", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		var b struct {
			Add    []string `json:"add"`
			Remove []string `json:"remove"`
		}
		if err := need(w, r, &b, `{"add": [...], "remove": [...]}`); err != nil {
			return "", err
		}
		return id, hd.Writer.SetTags(id, b.Add, b.Remove)
	}))
	mux.HandleFunc("POST "+t+"/{id}/milestones", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		var b struct {
			Add    []string `json:"add"`
			Remove []string `json:"remove"`
		}
		if err := need(w, r, &b, `{"add": ["<milestone>"], "remove": ["<milestone>"]}`); err != nil {
			return "", err
		}
		return id, hd.Writer.SetMilestones(id, b.Add, b.Remove)
	}))
	mux.HandleFunc("POST "+t+"/{id}/claim", h.writes(func(hd *Handle, _ http.ResponseWriter, _ *http.Request, id string) (string, error) {
		return id, hd.Writer.Claim(id)
	}))
	mux.HandleFunc("POST "+t+"/{id}/release", h.writes(func(hd *Handle, _ http.ResponseWriter, _ *http.Request, id string) (string, error) {
		return id, hd.Writer.Release(id)
	}))
	mux.HandleFunc("POST "+t+"/{id}/reject", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		var b Reject
		if err := need(w, r, &b, `{"why": "<reason>", "kind": "wontfix|obsolete", "duplicate_of": "<ticket>"}`); err != nil {
			return "", err
		}
		return id, hd.Writer.Reject(id, b)
	}))
	mux.HandleFunc("POST "+t+"/{id}/archive", h.writes(func(hd *Handle, _ http.ResponseWriter, _ *http.Request, id string) (string, error) {
		return id, hd.Writer.Archive(id)
	}))
	mux.HandleFunc("POST "+t+"/{id}/restore", h.writes(func(hd *Handle, _ http.ResponseWriter, _ *http.Request, id string) (string, error) {
		return id, hd.Writer.Restore(id)
	}))
	mux.HandleFunc("POST "+t+"/{id}/logbook", h.writes(func(hd *Handle, _ http.ResponseWriter, _ *http.Request, id string) (string, error) {
		return id, hd.Writer.Logbook(id)
	}))
	mux.HandleFunc("DELETE "+t+"/{id}", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		var b struct {
			Confirm string `json:"confirm"`
		}
		if err := need(w, r, &b, `{"confirm": "<the ticket's handle>"}`); err != nil {
			return "", err
		}
		// No id back: there is no ticket left to answer with.
		return "", hd.Writer.Delete(id, b.Confirm)
	}))
}

// writes answers a ticket write: do runs it against the repository's Writer,
// whatever part of it was recorded is pushed even when another part failed, and
// the answer is the ticket as it reads now, with push_error when the remote
// could not be reached — the write stands and the next push retries it.
func (h *Hub) writes(do func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, hd := h.repo(w, r.PathValue("repo"))
		if hd == nil {
			return
		}
		if hd.Writer == nil {
			writeError(w, http.StatusNotFound, fmt.Errorf("this repository takes no ticket writes: %w", ErrNotFound))
			return
		}
		id, err := do(hd, w, r, r.PathValue("id"))
		var pushErr error
		if hd.Server != nil && !errors.Is(err, ErrInvalid) {
			pushErr = hd.Server.pushNow()
		}
		if err != nil {
			writeError(w, statusOf(err), err)
			return
		}
		ans := map[string]any{"deleted": true, "id": r.PathValue("id")}
		if id != "" {
			if ans, err = hd.Board.Detail(id); err != nil {
				writeError(w, statusOf(err), err)
				return
			}
		}
		if pushErr != nil {
			ans["push_error"] = pushErr.Error()
		}
		writeJSON(w, http.StatusOK, ans)
	}
}
