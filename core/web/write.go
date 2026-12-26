package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Form is what the page needs to write a ticket: the names it offers, never a
// field to type a new one into, so one person or one subject does not get a
// second name here.
type Form struct {
	Tags   []string `json:"tags"`
	People []string `json:"people"`
	// Lane is where a new ticket lands.
	Lane string `json:"lane"`
	// ReadOnly says this address writes nothing (Server.AllowHost).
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
	f, err := s.Source.Form()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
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

func (s *Server) handleCreateTicket(w http.ResponseWriter, r *http.Request) {
	var in NewTicket
	if !readBody(w, r, &in) {
		return
	}
	in.Title, in.Assignee = strings.TrimSpace(in.Title), strings.TrimSpace(in.Assignee)
	in.Goal, in.Context = strings.TrimSpace(in.Goal), strings.TrimSpace(in.Context)
	var dod []string
	for _, item := range in.DoD {
		if item = strings.TrimSpace(item); item != "" {
			dod = append(dod, item)
		}
	}
	in.DoD = dod
	if missing := in.missing(); len(missing) > 0 {
		labels := make([]string, len(missing))
		for i, f := range missing {
			labels[i] = fieldNames[f]
		}
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Still missing: " + strings.Join(labels, ", "), "missing": missing})
		return
	}
	for _, line := range append([]string{in.Title, in.Assignee}, in.DoD...) {
		if strings.ContainsAny(line, "\r\n") {
			writeError(w, http.StatusBadRequest, fmt.Errorf("the title, the assignee and each item of the definition of done are one line; %q has a line break", line))
			return
		}
	}
	c, err := s.Source.CreateTicket(in)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	s.sent(c.Sending)
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) handleSetAssignee(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Assignee *string `json:"assignee"`
		Was      string  `json:"was"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Assignee == nil || strings.ContainsAny(*body.Assignee, "\r\n") {
		writeError(w, http.StatusBadRequest, errors.New(`want {"assignee": "<one name, or empty for nobody>", "was": "<who the page showed>"}`))
		return
	}
	out, err := s.Source.SetAssignee(r.PathValue("id"), strings.TrimSpace(*body.Assignee), body.Was)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	s.sent(out)
	writeJSON(w, http.StatusOK, out)
}

// sent puts a write that sent itself on the sync record.
func (s *Server) sent(out Sending) {
	if out.Local {
		return
	}
	if out.Push != nil {
		s.logf("push failed: %v", out.Push)
	}
	s.pushed(out.Push)
}
