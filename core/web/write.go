package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/BeMuCa/jaira/core/gate"
)

// TicketInput is a new ticket: the fields 'jaira create' takes that a form
// has. A follow-up needs only Title; any other ticket needs Goal, Context,
// DoD and Assignee too. The lane is the board's first and the board is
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
	// Follows is the ticket this one follows on from, a handle or an id.
	Follows string `json:"follows"`
}

// complete drops the blank definition of done lines of a new ticket and
// names every field of it that is blank.
func complete(in *TicketInput) error {
	in.DoD = slices.DeleteFunc(in.DoD, func(l string) bool { return strings.TrimSpace(l) == "" })
	var missing []string
	for _, f := range []struct{ name, v string }{
		{"title", in.Title}, {"goal", in.Goal}, {"context", in.Context},
		{"dod", strings.Join(in.DoD, "")}, {"assignee", in.Assignee},
	} {
		if strings.TrimSpace(f.v) == "" {
			missing = append(missing, f.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("a new ticket needs %s: %w", strings.Join(missing, ", "), ErrInvalid)
	}
	return nil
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
	// Version is TicketPatch's: given and no longer current, the write is 409,
	// so a number read earlier cannot reach another item.
	Version string `json:"version"`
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
	// From is MoveInput's.
	From string `json:"from"`
	// Version is MoveInput's; a ticket with no file here takes none without it.
	Version string `json:"version"`
}

// Confirm names one definition-of-done item by its number and the text the page
// showed for it.
type Confirm struct {
	N    int    `json:"n"`
	Text string `json:"text"`
}

// MoveInput is a lane change: 'jaira move' with the flags a person's move
// brings. Question is for a lane a question waits in, Reason for a parking
// lane, Note for the reason a person gives when work leaves their lane for an
// earlier one, and What, Why and Resolves are the outcome a lane that produces
// it asks for. Force overrides what the gates refused, as --force does.
type MoveInput struct {
	To       string `json:"to"`
	Force    bool   `json:"force"`
	Question string `json:"question"`
	Reason   string `json:"reason"`
	Note     string `json:"note"`
	What     string `json:"what"`
	Why      string `json:"why"`
	Resolves string `json:"resolves"`
	// From is the lane the page showed the ticket in. A ticket that is
	// elsewhere by the time of the write is refused and nothing is written;
	// Force does not override it. Empty is not checked.
	From string `json:"from"`
	// Answers is Note's: the question the note answers, see NoteInput.
	Answers string `json:"answers"`
	// Shown is the question the page showed, "" for none: the move empties no
	// other. Left out by a page that does not say.
	Shown *string `json:"shown"`
	// Confirm are the definition-of-done items the person ticked in the accept
	// dialog. They are ticked in the move's own write, so a refused move ticks
	// none. Only the accept takes them, and only with Version.
	Confirm []Confirm `json:"confirm"`
	// Version is the ticket's version the page showed; another one by the time
	// of the write is refused and nothing is written. A ticket with no current
	// file here is refused without one; a bulk move names one per such ticket.
	// Otherwise empty is not checked.
	Version string `json:"version"`
}

// NoteInput is a progress note. From is MoveInput's. Answers is the question the
// page showed: the write that carries the note empties it, while it still reads
// so.
type NoteInput struct {
	Text    string `json:"text"`
	From    string `json:"from"`
	Answers string `json:"answers"`
	// Version is MoveInput's.
	Version string `json:"version"`
}

// MoveRefusal is a move the board refused, as data a page can show: why, whether
// force would write it anyway, and which of the request's fields would have
// satisfied the gates (question, reason, note, what, why, resolves). It is an
// ErrConflict. ForceAllowed is false for what no override reaches: a send-back
// without its note.
type MoveRefusal struct {
	Refused      []gate.Violation `json:"refused"`
	ForceAllowed bool             `json:"force_allowed"`
	Needs        []string         `json:"needs"`
}

func (e *MoveRefusal) Error() string {
	parts := make([]string, len(e.Refused))
	for i, v := range e.Refused {
		parts[i] = v.Message
	}
	return "the move is refused: " + strings.Join(parts, "; ")
}

func (e *MoveRefusal) Is(target error) bool { return target == ErrConflict }

// Noted is what a note's, claim's or release's write did to the ticket's version. From is the one the
// note was applied to: a write on a ref fetches first, so it may be one the
// page never read.
type Noted struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// MoveNotes is what a move that landed has to say beyond "moved": the refusals
// force switched off (overrode), the count of definition-of-done items still
// unticked (dod_unticked), and the lane's trim or logbook filing that failed
// after the write (trim_error). The CLI prints the first two on stderr.
type MoveNotes struct {
	Overrode    []gate.Violation `json:"overrode,omitempty"`
	DoDUnticked int              `json:"dod_unticked,omitempty"`
	TrimError   string           `json:"trim_error,omitempty"`
	// FetchError says the branches could not be fetched, so the move was judged
	// on what was fetched last.
	FetchError string `json:"fetch_error,omitempty"`
	// Recorded covers every ticket the move wrote, the ones its lane filed
	// away included; set on a refused move too, which keeps the typed text.
	Recorded
	// Wrote, when set, is the answer's ticket in place of a read after do.
	Wrote Written `json:"-"`
	// Noted is set by a landed note, claim or release.
	Noted *Noted `json:"-"`
}

// MoveResult is what became of one ticket of a bulk move: Moved, Unchanged (it
// was in the lane already), or the refusal or error that left it where it was.
type MoveResult struct {
	ID        string       `json:"id"`
	Moved     bool         `json:"moved"`
	Unchanged bool         `json:"unchanged,omitempty"`
	Refusal   *MoveRefusal `json:"refusal,omitempty"`
	MoveNotes
	Error string `json:"error,omitempty"`
	// Status is what the single move would have answered: 404 for a ticket
	// that is not there, 409 for a refusal or a stale one.
	Status int `json:"status,omitempty"`
	// Elsewhere says the ticket has left the lane from names: the one 409 a
	// retry cannot get past.
	Elsewhere bool           `json:"elsewhere,omitempty"`
	Ticket    map[string]any `json:"ticket,omitempty"`
}

// Fail records why the move did not land: a refusal with its data, anything
// else as its message, with the status the single move would answer.
func (r *MoveResult) Fail(err error) {
	r.Moved, r.Unchanged = false, false
	r.Error, r.Status = err.Error(), statusOf(err)
	var mr *MoveRefusal
	if errors.As(err, &mr) {
		r.Refusal = mr
	}
}

// Recorded is what a write put into the remote's queue, by ticket or milestone
// ID, and what it could not. A page clears a warning only for an ID in Queued,
// since a write that changed nothing queues nothing, and files each text of
// Unqueued under its ID. NotQueued is those texts joined.
type Recorded struct {
	Queued    []string          `json:"queued,omitempty"`
	Unqueued  map[string]string `json:"unqueued,omitempty"`
	NotQueued string            `json:"not_queued,omitempty"`
}

// add takes in what a later write of the same request recorded: per ID the
// later outcome holds.
func (r *Recorded) add(o Recorded) {
	for _, id := range o.Queued {
		delete(r.Unqueued, id)
		if !slices.Contains(r.Queued, id) {
			r.Queued = append(r.Queued, id)
		}
	}
	for id, text := range o.Unqueued {
		r.Queued = slices.DeleteFunc(r.Queued, func(q string) bool { return q == id })
		if r.Unqueued == nil {
			r.Unqueued = map[string]string{}
		}
		r.Unqueued[id] = text
	}
	if o.NotQueued != "" {
		r.NotQueued = strings.TrimSpace(r.NotQueued + " " + o.NotQueued)
	}
}

// into adds the fields to an answer, each only when set.
func (r Recorded) into(ans map[string]any) {
	if r.Queued != nil {
		ans["queued"] = r.Queued
	}
	if r.Unqueued != nil {
		ans["unqueued"] = r.Unqueued
	}
	if r.NotQueued != "" {
		ans["not_queued"] = r.NotQueued
	}
}

// RecordedError carries Recorded as the error of a write that stands: it is no
// failure and is answered 200, NotQueued also as push_error. A new ticket made
// whose later step failed says so in NotQueued too.
type RecordedError struct{ Recorded }

func (e *RecordedError) Error() string { return e.NotQueued }

// takeRecorded splits a write's error: what a RecordedError carries, and what
// is left to answer as a failure.
func takeRecorded(err error) (rec Recorded, rest error) {
	var re *RecordedError
	if errors.As(err, &re) {
		return re.Recorded, nil
	}
	return Recorded{}, err
}

// pushError is an answer's push_error: what could not be queued and why the
// push failed, either or both.
func pushError(queued string, push error) string {
	switch {
	case push == nil:
		return queued
	case queued == "":
		return push.Error()
	}
	return queued + "; " + push.Error()
}

// Writer is every ticket write the CLI can make, as one repository's source
// takes it. Each one returns the refusal wrapped in ErrInvalid, ErrNotFound or
// ErrConflict, so the handler answers 400, 404 or 409, and anything else 500.
// Nothing here has a rule of its own: the implementation calls core/edit.
// A *RecordedError is not a refusal: the write happened.
type Writer interface {
	CreateTicket(in TicketInput) (id string, wrote Written, err error)
	PatchTicket(id string, p TicketPatch) (Written, error)
	AddNote(id string, n NoteInput) (*Noted, error)
	SetItem(id string, n int, e ItemEdit) (Written, error)
	AddItems(id string, a ItemsAdd) (*Noted, error)
	SetTags(id string, add, remove []string) (*Noted, error)
	SetMilestones(id string, add, remove []string) error
	// Claim and Release are 'jaira claim' and 'jaira claim --release' for
	// the web session; they are not 'jaira release', which gives the ticket
	// back to its ref.
	Claim(id string) (*Noted, error)
	Release(id string) (*Noted, error)
	Reject(id string, r Reject) error
	Archive(id string, f Filing) error
	Restore(id string) error
	Logbook(id string, f Filing) error
	// Move is 'jaira move' as a person makes it: the gates judge it, a refusal
	// is a *MoveRefusal, and a ticket already in the lane is left alone. The
	// notes are what the landed move reports besides moved.
	Move(id string, in MoveInput) (MoveNotes, error)
	// MoveMany moves each ticket on its own gates, one result per distinct id
	// in the order given; one refusal never stops the others. from is
	// MoveInput.From per ticket, keyed by any spelling of its id, shown and
	// version MoveInput.Shown and Version likewise; in.From, in.Shown and
	// in.Version are not read. A key that names none of ids is ErrInvalid and
	// nothing moves.
	MoveMany(ids []string, in MoveInput, from, shown, version map[string]string) ([]MoveResult, error)
	// Delete removes the ticket for good: its file, or for one with no current
	// file here its ref. confirm must be the ticket's handle.
	Delete(id, confirm string, f Filing) error
}

// Filing names what the person was shown when pressing Archive, File away or
// Delete: the version, which a ticket without a current file here needs, and
// the lane.
type Filing struct {
	Version string `json:"version"`
	From    string `json:"from"`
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
	mux.HandleFunc("POST "+t, h.writesWith(func(hd *Handle, w http.ResponseWriter, r *http.Request, _ string) (string, MoveNotes, error) {
		var in TicketInput
		if err := need(w, r, &in, `{"title": ..., "goal": ..., "context": ..., "dod": [...], "tags": [...], "assignee": ..., "board": ..., "lane": ..., "follows": ...}`); err != nil {
			return "", MoveNotes{}, err
		}
		// A follow-up may be filled in later. A ticket of its own has to be able
		// to leave the backlog as it is. The request is checked, not the ticket,
		// so no board template fills a gap.
		if strings.TrimSpace(in.Follows) == "" {
			if err := complete(&in); err != nil {
				return "", MoveNotes{}, err
			}
		}
		id, wrote, err := hd.Writer.CreateTicket(in)
		return id, MoveNotes{Wrote: wrote}, err
	}))
	mux.HandleFunc("PATCH "+t+"/{id}", h.writesWith(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, MoveNotes, error) {
		var p TicketPatch
		if err := need(w, r, &p, `{"title"|"goal"|"context"|"assignee"|"tier"|"question"|"mode"|"waiting_on"|"body": "..."}`); err != nil {
			return "", MoveNotes{}, err
		}
		wrote, err := hd.Writer.PatchTicket(id, p)
		return id, MoveNotes{Wrote: wrote}, err
	}))
	mux.HandleFunc("POST "+t+"/{id}/notes", h.writesWith(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, MoveNotes, error) {
		var b NoteInput
		if err := need(w, r, &b, `{"text": "<the note>"}`); err != nil {
			return "", MoveNotes{}, err
		}
		noted, err := hd.Writer.AddNote(id, b)
		return id, MoveNotes{Noted: noted}, err
	}))
	mux.HandleFunc("POST "+t+"/{id}/dod", h.writesWith(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, MoveNotes, error) {
		var a ItemsAdd
		if err := need(w, r, &a, `{"section": "dod|plan|after-done", "items": ["..."]}`); err != nil {
			return "", MoveNotes{}, err
		}
		noted, err := hd.Writer.AddItems(id, a)
		return id, MoveNotes{Noted: noted}, err
	}))
	mux.HandleFunc("PATCH "+t+"/{id}/dod/{n}", h.writesWith(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, MoveNotes, error) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil || n < 1 {
			return "", MoveNotes{}, fmt.Errorf("item number must be a positive integer, got %q: %w", r.PathValue("n"), ErrInvalid)
		}
		var e ItemEdit
		if err := need(w, r, &e, `{"section": "dod|plan|after-done", "state": "todo|doing|done|superseded", "text": ..., "proof": ..., "version": ...}`); err != nil {
			return "", MoveNotes{}, err
		}
		wrote, err := hd.Writer.SetItem(id, n, e)
		return id, MoveNotes{Wrote: wrote}, err
	}))
	mux.HandleFunc("POST "+t+"/{id}/tags", h.writesWith(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, MoveNotes, error) {
		var b struct {
			Add    []string `json:"add"`
			Remove []string `json:"remove"`
		}
		if err := need(w, r, &b, `{"add": [...], "remove": [...]}`); err != nil {
			return "", MoveNotes{}, err
		}
		noted, err := hd.Writer.SetTags(id, b.Add, b.Remove)
		return id, MoveNotes{Noted: noted}, err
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
	mux.HandleFunc("POST "+t+"/{id}/move", h.writesWith(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, MoveNotes, error) {
		var in MoveInput
		if err := need(w, r, &in, `{"to": "<lane>", "from": "<lane>", "force": false, "question": ..., "reason": ..., "note": ..., "what": ..., "why": ..., "resolves": ...}`); err != nil {
			return "", MoveNotes{}, err
		}
		notes, err := hd.Writer.Move(id, in)
		return id, notes, err
	}))
	mux.HandleFunc("POST "+t+"/move", h.moveMany)
	mux.HandleFunc("POST "+t+"/{id}/claim", h.writesWith(func(hd *Handle, _ http.ResponseWriter, _ *http.Request, id string) (string, MoveNotes, error) {
		noted, err := hd.Writer.Claim(id)
		return id, MoveNotes{Noted: noted}, err
	}))
	mux.HandleFunc("POST "+t+"/{id}/release", h.writesWith(func(hd *Handle, _ http.ResponseWriter, _ *http.Request, id string) (string, MoveNotes, error) {
		noted, err := hd.Writer.Release(id)
		return id, MoveNotes{Noted: noted}, err
	}))
	mux.HandleFunc("POST "+t+"/{id}/reject", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		var b Reject
		if err := need(w, r, &b, `{"why": "<reason>", "kind": "wontfix|obsolete", "duplicate_of": "<ticket>"}`); err != nil {
			return "", err
		}
		return id, hd.Writer.Reject(id, b)
	}))
	mux.HandleFunc("POST "+t+"/{id}/archive", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		var f Filing
		if err := decode(w, r, &f); err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		return id, hd.Writer.Archive(id, f)
	}))
	mux.HandleFunc("POST "+t+"/{id}/restore", h.writes(func(hd *Handle, _ http.ResponseWriter, _ *http.Request, id string) (string, error) {
		return id, hd.Writer.Restore(id)
	}))
	mux.HandleFunc("POST "+t+"/{id}/logbook", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		var f Filing
		if err := decode(w, r, &f); err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		return id, hd.Writer.Logbook(id, f)
	}))
	mux.HandleFunc("DELETE "+t+"/{id}", h.writes(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error) {
		var b struct {
			Confirm string `json:"confirm"`
			Filing
		}
		if err := need(w, r, &b, `{"confirm": "<the ticket's handle>"}`); err != nil {
			return "", err
		}
		// No id back: there is no ticket left to answer with.
		return "", hd.Writer.Delete(id, b.Confirm, b.Filing)
	}))
}

// writes answers a ticket write: do runs it against the repository's Writer,
// whatever part of it was recorded is pushed even when another part failed, and
// the answer is the ticket as it read before that push, with push_error when the
// remote could not be reached — the write stands and the next push retries it —
// or when the write could not be queued at all. That part is in not_queued on
// its own too: the next push does not cure it. The answer also holds what
// Recorded says; a move says it in its MoveNotes instead of as an error.
func (h *Hub) writes(do func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, error)) http.HandlerFunc {
	return h.writesWith(func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, MoveNotes, error) {
		id, err := do(hd, w, r, id)
		return id, MoveNotes{}, err
	})
}

// writesWith is writes for a write that has notes to add to the answer.
func (h *Hub) writesWith(do func(hd *Handle, w http.ResponseWriter, r *http.Request, id string) (string, MoveNotes, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, hd := h.repo(w, r.PathValue("repo"))
		if hd == nil {
			return
		}
		if hd.Writer == nil {
			writeError(w, http.StatusNotFound, fmt.Errorf("this repository takes no ticket writes: %w", ErrNotFound))
			return
		}
		id, notes, err := do(hd, w, r, r.PathValue("id"))
		rec, err := takeRecorded(err)
		if rec.NotQueued == "" && rec.Queued == nil {
			rec = notes.Recorded
		}
		// The answer is read before the push: that takes seconds, and what
		// another writer changes meanwhile is not the state this write left.
		ans, readErr := written(hd, r, id, notes.Wrote, err)
		var pushErr error
		if hd.Server != nil && !errors.Is(err, ErrInvalid) {
			pushErr = hd.Server.pushNow()
		}
		if err != nil {
			writeFailure(w, err, rec)
			return
		}
		if readErr != nil {
			writeError(w, statusOf(readErr), readErr)
			return
		}
		if len(notes.Overrode) > 0 {
			ans["overrode"] = notes.Overrode
		}
		if notes.Noted != nil {
			ans["noted"] = notes.Noted
		}
		if notes.DoDUnticked > 0 {
			ans["dod_unticked"] = notes.DoDUnticked
		}
		if notes.TrimError != "" {
			ans["trim_error"] = notes.TrimError
		}
		if notes.FetchError != "" {
			ans["fetch_error"] = notes.FetchError
		}
		rec.into(ans)
		if msg := pushError(rec.NotQueued, pushErr); msg != "" {
			ans["push_error"] = msg
		}
		writeJSON(w, http.StatusOK, ans)
	}
}

// writeFailure answers a refused write: a refused move carries the data a page
// shows, anything else is the plain error. rec stands beside a refused move,
// which keeps the typed text.
func writeFailure(w http.ResponseWriter, err error, rec Recorded) {
	var mr *MoveRefusal
	if errors.As(err, &mr) {
		body := map[string]any{
			"error": err.Error(), "refused": mr.Refused, "force_allowed": mr.ForceAllowed, "needs": mr.Needs,
		}
		rec.into(body)
		writeJSON(w, http.StatusConflict, body)
		return
	}
	writeError(w, statusOf(err), err)
}

// moveMany is POST tickets/move: the same move for several tickets, each on its
// own gates. The answer is 200 with one result per ticket; what the batch
// wrote is pushed once, after all of it.
func (h *Hub) moveMany(w http.ResponseWriter, r *http.Request) {
	_, hd := h.repo(w, r.PathValue("repo"))
	if hd == nil {
		return
	}
	if hd.Writer == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("this repository takes no ticket writes: %w", ErrNotFound))
		return
	}
	var in struct {
		IDs []string `json:"ids"`
		MoveInput
		// Shadow MoveInput's: one lane, question and version per ticket.
		From    map[string]string `json:"from"`
		Shown   map[string]string `json:"shown"`
		Version map[string]string `json:"version"`
	}
	err := need(w, r, &in, `{"ids": ["<ticket>"], "to": "<lane>", "from": {"<ticket>": "<lane>"}, "force": false, ...}`)
	if err == nil && len(in.IDs) == 0 {
		err = fmt.Errorf("ids names no ticket: %w", ErrInvalid)
	}
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	results, err := hd.Writer.MoveMany(in.IDs, in.MoveInput, in.From, in.Shown, in.Version)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	for i := range results {
		if results[i].Moved {
			if t, err := hd.Board.Detail(results[i].ID); err == nil {
				results[i].Ticket = t
			}
		}
	}
	var pushErr error
	if hd.Server != nil {
		pushErr = hd.Server.pushNow()
	}
	var all Recorded
	for _, r := range results {
		all.add(r.Recorded)
	}
	writeJSON(w, http.StatusOK, struct {
		Results []MoveResult `json:"results"`
		Recorded
		PushError string `json:"push_error,omitempty"`
	}{results, all, pushError(all.NotQueued, pushErr)})
}
