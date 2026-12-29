package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/ticket"
)

// signedPaths take a POST through the proxy: each answers only to a signature
// or a one-time code, never to whoever merely reached the page.
var signedPaths = map[string]bool{"/api/phone": true, "/api/phone/code": true, "/api/decisions": true, "/api/asks": true, "/api/asks/answers": true, "/api/changes": true, "/api/summary": true, "/api/workers": true, "/api/messages": true, "/api/questions": true, "/api/away": true}

var errPhoneOnly = errors.New("only a page opened through --allow-host over HTTPS signs what it writes")

// Phone is what the page needs to decide on a phone. Host is "" where nobody
// can: no --allow-host.
type Phone struct {
	Host string `json:"host"`
	// Now is this machine's clock, which bounds every signature: a phone's
	// own may be off.
	Now int64 `json:"now"`
	// SessionSeconds is how long a session may last.
	SessionSeconds int64 `json:"session_seconds"`
	// Enrolling says a one-time code is open.
	Enrolling bool `json:"enrolling"`
	// Phones are the passkeys registered under Host.
	Phones [][]byte `json:"phones"`
	// Cockpit is when a cockpit last asked for decisions, zero when never.
	Cockpit   time.Time       `json:"cockpit,omitzero"`
	Decisions []PhoneDecision `json:"decisions"`
}

// PhoneDecision is one decision on file and what became of it.
type PhoneDecision struct {
	Ticket string `json:"ticket"`
	// State is waiting, taken, unclear (taken long ago, and nothing heard) or
	// done.
	State    string    `json:"state"`
	Received time.Time `json:"received"`
	// Ended is when it was over; absent until then.
	Ended time.Time `json:"ended,omitzero"`
	Moved bool      `json:"moved"`
	Text  string    `json:"text"`
	// Outcome is Text in parts; absent where a cockpit gave none.
	Outcome *phone.Outcome `json:"outcome,omitempty"`
}

func (s *Server) handlePhone(w http.ResponseWriter, _ *http.Request) {
	out := Phone{Now: time.Now().Unix(), SessionSeconds: int64(phone.SessionFor.Seconds()), Phones: [][]byte{}, Decisions: []PhoneDecision{}}
	if s.Phones == nil || s.AllowHost == "" {
		writeJSON(w, http.StatusOK, out)
		return
	}
	// As the browser writes its own: a passkey takes no other spelling.
	out.Host = strings.ToLower(s.AllowHost)
	phones, err := s.Phones.Phones()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	for _, p := range phones {
		if strings.EqualFold(p.Host, s.AllowHost) {
			out.Phones = append(out.Phones, p.ID)
		}
	}
	records, err := s.Phones.Current()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	for _, r := range records {
		d := PhoneDecision{Ticket: r.Ticket, State: r.State, Received: r.Received, Ended: r.EndedAt, Moved: r.Moved, Text: r.Text, Outcome: r.Outcome}
		if r.Unclear(time.Now()) {
			d.State = "unclear"
		}
		out.Decisions = append(out.Decisions, d)
	}
	out.Enrolling = s.Phones.Enrolling()
	out.Cockpit = s.Phones.LastLook()
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handlePhoneCode(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if !readBody(w, r, &body) {
		return
	}
	answerPhone(w, s.Phones.CheckCode(body.Code))
}

func (s *Server) handleRegisterPhone(w http.ResponseWriter, r *http.Request) {
	var body phone.Registration
	if !readBody(w, r, &body) {
		return
	}
	name, err := s.Phones.Register(body, s.AllowHost)
	if err == nil {
		s.logf("phone %q registered for %s", name, s.AllowHost)
	}
	answerPhone(w, err)
}

func (s *Server) handleDecide(w http.ResponseWriter, r *http.Request) {
	var body phone.Signed
	if !readBody(w, r, &body) {
		return
	}
	answerPhone(w, s.Phones.Submit(body, func(d phone.Decision) error {
		now, err := s.Source.Waiting()
		if err != nil {
			return err
		}
		return now.Holds(d)
	}))
}

func (s *Server) handleAsk(w http.ResponseWriter, r *http.Request) {
	var body phone.Signed
	if !readBody(w, r, &body) {
		return
	}
	answerPhone(w, s.Phones.SubmitAsk(body))
}

// PhoneAnswer is one ask on file and what became of it: waiting, taken or done.
// With a Kind it is the last answer kept of that kind.
type PhoneAnswer struct {
	ID     string `json:"id"`
	State  string `json:"state"`
	OK     bool   `json:"ok"`
	Answer string `json:"answer"`
	// Outcome is what became of it in parts; absent where a cockpit gave none.
	Outcome *phone.Outcome `json:"outcome,omitempty"`
	Kind    string         `json:"kind,omitempty"`
}

func (s *Server) handleAnswers(w http.ResponseWriter, r *http.Request) {
	var body phone.Signed
	if !readBody(w, r, &body) {
		return
	}
	records, err := s.Phones.Answers(body)
	if err != nil {
		answerPhone(w, err)
		return
	}
	out := make([]PhoneAnswer, 0, len(records))
	for _, r := range records {
		out = append(out, PhoneAnswer{ID: r.ID, State: r.State, OK: r.OK, Answer: r.Answer, Outcome: r.Outcome, Kind: r.Kind})
	}
	writeJSON(w, http.StatusOK, map[string]any{"answers": out})
}

// assignment gives a ticket to somebody, or with "" to nobody. Was is who the
// page showed.
type assignment struct {
	Ticket   string  `json:"ticket"`
	Assignee *string `json:"assignee"`
	Was      *string `json:"was"`
}

var errBody = phone.Refuse("textChanged", "this jaira web does not know what the page sent; reload the page")

// newTicket is a ticket a phone creates, and the epic it goes into, "" for
// none: the computer's page sends that in a second request, which is not signed.
type newTicket struct {
	TicketInput
	Epic string `json:"epic"`
}

// handleChange is what a phone writes itself, with no cockpit: the assignee of
// a ticket, a new ticket, and what the pages Messages and Waiting send. Nothing
// else.
func (s *Server) handleChange(w http.ResponseWriter, r *http.Request) {
	var signed phone.Signed
	if !readBody(w, r, &signed) {
		return
	}
	var notQueued string
	ticketWrite := true // a message sends itself, and what is read stays here
	made, err := s.Phones.Carry(signed, func(c phone.Change) (func() (any, error), error) {
		switch c.Kind {
		case "assign":
			var in assignment
			if strictly(c.Body, &in) != nil || in.Ticket == "" || in.Assignee == nil || in.Was == nil {
				break
			}
			return func() (any, error) {
				rec, err := takeRecorded(s.Source.SetAssignee(in.Ticket, *in.Assignee, *in.Was))
				notQueued = rec.NotQueued
				ans := map[string]any{}
				rec.into(ans)
				return ans, err
			}, nil
		case "create":
			// A lane or a follows would get past what the computer's route asks of
			// a new ticket.
			var in newTicket
			if strictly(c.Body, &in) != nil || in.Lane != "" || in.Follows != "" {
				break
			}
			// Before the number is used up.
			if err := complete(&in.TicketInput); err != nil {
				return nil, err
			}
			return func() (any, error) {
				id, _, err := s.Source.CreateTicket(in.TicketInput)
				rec, err := takeRecorded(err)
				if err != nil {
					return nil, err
				}
				notQueued = rec.NotQueued
				ans := map[string]any{"id": id, "handle": ticket.Handle(id)}
				rec.into(ans)
				// The ticket exists: an error from here would free the number, and
				// the next press would make it a second time.
				if in.Epic != "" {
					if err := s.Source.Assign(in.Epic, "", id, false); err != nil {
						ans["epic_error"] = err.Error()
					}
				}
				return ans, nil
			}, nil
		case "message":
			ticketWrite = false
			return carried(c.Body, s.sendMessage)
		case "read":
			ticketWrite = false
			return carried(c.Body, s.markRead)
		case "done":
			ticketWrite = false
			return carried(c.Body, s.markDone)
		case "close":
			ticketWrite = false
			return carried(c.Body, s.closeQuestions)
		case "away":
			return carried(c.Body, s.setAway)
		}
		return nil, errBody
	})
	var before phone.MadeBefore
	switch {
	case errors.As(err, &before):
		// What became of the first: made for the very same change, else before.
		key := "before"
		if before.IsSame {
			key = "made"
		}
		writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error(), "kind": phone.KindOf(err), key: before.Made})
	case errors.Is(err, phone.ErrRefused):
		answerPhone(w, err)
	case err != nil:
		writeError(w, statusOf(err), err)
	default:
		ans := map[string]any{}
		if err := json.Unmarshal(made, &ans); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		if ticketWrite {
			if msg := pushError(notQueued, s.pushNow()); msg != "" {
				ans["push_error"] = msg
			}
		}
		writeJSON(w, http.StatusOK, ans)
	}
}

// carried reads the body of a signed write to the messages.
func carried[T interface{ check() error }](body []byte, do func(T) (any, error)) (func() (any, error), error) {
	var in T
	if err := strictly(body, &in); err != nil {
		return nil, err
	}
	return func() (any, error) { return do(in) }, in.check()
}

// strictly reads a signed body: a field this version would drop was signed too,
// so it is refused.
func strictly(raw []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil {
		return errBody
	}
	return nil
}

func readBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		msg := errors.New("the request cannot be read; reload the page")
		// A reload does not make a long text shorter: name the limit.
		if big := new(*http.MaxBytesError); errors.As(err, big) {
			msg = fmt.Errorf("the request is over %d bytes", (*big).Limit)
		}
		writeError(w, http.StatusBadRequest, msg)
		return false
	}
	return true
}

func answerPhone(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case errors.Is(err, phone.ErrRefused):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error(), "kind": phone.KindOf(err)})
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}
