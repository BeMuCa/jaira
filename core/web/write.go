package web

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/BeMuCa/jaira/core/phone"
)

// Form is what the page needs to write a ticket: the names it offers, never a
// field to type a new one into, so one person or one subject does not get a
// second name here.
type Form struct {
	Tags   []string `json:"tags"`
	People []string `json:"people"`
	// Lane is where a new ticket lands.
	Lane string `json:"lane"`
	// ReadOnly says this address writes nothing but what a phone signed
	// (Server.AllowHost).
	ReadOnly bool `json:"read_only,omitzero"`
}

// NewTicket is a ticket as the form sends it.
type NewTicket struct {
	Title    string   `json:"title"`
	Goal     string   `json:"goal"`
	Context  string   `json:"context"`
	DoD      []string `json:"dod"`
	Tags     []string `json:"tags"`
	Assignee string   `json:"assignee"`
	// Board is the board it goes on, "default" for today's. Empty leaves that to
	// the board's template, as 'jaira create' without --board does.
	Board string `json:"board"`
}

// missing names the empty fields a ticket from the page needs. 'jaira create'
// asks for the title only, because whoever typed it can add the rest before
// the ticket leaves the backlog. Whoever writes here hands the ticket to
// somebody else, who could only ask back.
func (n NewTicket) missing() []string {
	out := []string{}
	for _, f := range []struct{ name, value string }{
		{"title", n.Title}, {"goal", n.Goal}, {"context", n.Context}, {"dod", strings.Join(n.DoD, "")}, {"assignee", n.Assignee},
	} {
		if strings.TrimSpace(f.value) == "" {
			out = append(out, f.name)
		}
	}
	return out
}

// fieldNames is how the form labels the fields missing names.
var fieldNames = map[string]string{"title": "Title", "goal": "Goal", "context": "Context", "dod": "Definition of done", "assignee": "Assignee"}

// Sending is what became of a write on its way to the remote.
type Sending struct {
	// Unsent is why the remote did not take it. The write is safe on this
	// computer then, and nobody else sees it yet.
	Unsent string `json:"unsent,omitzero"`
	// Local says the board has no remote to send it to.
	Local bool `json:"local,omitzero"`
	// Push is what the sending came to, for the sync record: a write queued
	// before this one may have failed where this one did not.
	Push error `json:"-"`
}

// Created is a ticket the page made.
type Created struct {
	ID     string `json:"id"`
	Handle string `json:"handle"`
	Sending
	// Warning is a later step that failed; the ticket is there all the same.
	Warning string `json:"warning,omitzero"`
}

// ErrRemote is a change that had to reach the remote and did not: nothing was
// written.
var ErrRemote = errors.New("nothing was changed")

func (s *Server) handleForm(w http.ResponseWriter, r *http.Request) {
	f, err := s.Source.Form(r.URL.Query().Get("board"))
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	if f.Tags == nil {
		f.Tags = []string{}
	}
	if f.People == nil {
		f.People = []string{}
	}
	f.ReadOnly = s.readOnly(r)
	writeJSON(w, http.StatusOK, f)
}

// badForm is a form that cannot be written as it is; missing names its empty
// fields.
type badForm struct {
	text    string
	missing []string
}

func (b badForm) Error() string { return b.text }
func (b badForm) Unwrap() error { return ErrInvalid }

// tidy trims what was typed, and says what keeps it from being a ticket.
func (n *NewTicket) tidy() error {
	n.Title, n.Assignee = strings.TrimSpace(n.Title), strings.TrimSpace(n.Assignee)
	n.Goal, n.Context = strings.TrimSpace(n.Goal), strings.TrimSpace(n.Context)
	var dod []string
	for _, item := range n.DoD {
		if item = strings.TrimSpace(item); item != "" {
			dod = append(dod, item)
		}
	}
	n.DoD = dod
	if missing := n.missing(); len(missing) > 0 {
		labels := make([]string, len(missing))
		for i, f := range missing {
			labels[i] = fieldNames[f]
		}
		return badForm{"Still missing: " + strings.Join(labels, ", "), missing}
	}
	for _, line := range append([]string{n.Title, n.Assignee}, n.DoD...) {
		if strings.ContainsAny(line, "\r\n") {
			return badForm{text: fmt.Sprintf("the title, the assignee and each item of the definition of done are one line; %q has a line break", line)}
		}
	}
	return nil
}

func (s *Server) create(in NewTicket) (Created, error) {
	c, err := s.Source.CreateTicket(in)
	if err == nil && !c.Local {
		s.pushed(c.Push)
	}
	return c, err
}

func (s *Server) handleCreateTicket(w http.ResponseWriter, r *http.Request) {
	var in NewTicket
	if !readBody(w, r, &in) {
		return
	}
	err := in.tidy()
	var c Created
	if err == nil {
		c, err = s.create(in)
	}
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// assignment gives a ticket to somebody, or to nobody. Was is who the page
// showed.
type assignment struct {
	Ticket   string  `json:"ticket"`
	Assignee *string `json:"assignee"`
	Was      string  `json:"was"`
}

func (a assignment) check() error {
	if a.Ticket == "" || a.Assignee == nil || strings.ContainsAny(*a.Assignee, "\r\n") {
		return badForm{text: `want {"assignee": "<one name, or empty for nobody>", "was": "<who the page showed>"}`}
	}
	return nil
}

func (s *Server) assign(a assignment, isByPerson bool) (Sending, error) {
	out, err := s.Source.SetAssignee(a.Ticket, strings.TrimSpace(*a.Assignee), a.Was, isByPerson)
	if err == nil && !out.Local {
		s.pushed(out.Push)
	}
	return out, err
}

func (s *Server) handleSetAssignee(w http.ResponseWriter, r *http.Request) {
	var in assignment
	if !readBody(w, r, &in) {
		return
	}
	in.Ticket = r.PathValue("id")
	err := in.check()
	var out Sending
	if err == nil {
		out, err = s.assign(in, false)
	}
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// writeFailure answers a write that was not made.
func writeFailure(w http.ResponseWriter, err error) {
	var bad badForm
	switch {
	case errors.As(err, &bad) && bad.missing != nil:
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": bad.text, "missing": bad.missing})
	case errors.Is(err, phone.ErrRefused):
		answerPhone(w, err)
	default:
		writeError(w, statusOf(err), err)
	}
}
