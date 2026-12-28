package web

import (
	"net/http"
	"time"

	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/phone"
)

// Summary is where the project stands for somebody who was away, read from
// files alone: it needs no session on the computer. The words around the facts
// are the page's.
type Summary struct {
	// At is this machine's clock when it was read.
	At time.Time `json:"at"`
	// Written is the summary a teamlead session wrote last, nil without one.
	Written *journal.Summary `json:"written"`
	// Now and Next are the newest journal line of these kinds, nil without one.
	Now  *journal.Entry `json:"now"`
	Next *journal.Entry `json:"next"`
	// Working are the tickets a session holds right now.
	Working []SummaryTicket `json:"working"`
	// Lines is how many lines the journal has: it only ever grows, so a page
	// that remembers the number knows which came since. nil where the journal
	// could not be read.
	Lines *int `json:"lines"`
	// Events are the things worth telling that were written last, the newest
	// first. IsCut says that ones written before them were left out.
	Events []SummaryEvent `json:"events"`
	IsCut  bool           `json:"is_cut"`
	// Questions are the open questions of the chats, the one asked last first.
	Questions []SummaryQuestion `json:"questions"`
	// Problems are what could not be read, a line each.
	Problems []string `json:"problems"`
}

// SummaryTicket is a ticket in one line.
type SummaryTicket struct {
	Handle string `json:"handle"`
	Title  string `json:"title"`
	Lane   string `json:"lane"`
}

// SummaryEvent is one journal line.
type SummaryEvent struct {
	journal.Entry
	// Line is its place in the journal, counted from 1.
	Line int `json:"line"`
	// LaneKind is what the lane a ticket came to is, "" where it left the
	// board, and on every other kind of line.
	LaneKind string `json:"lane_kind,omitempty"`
}

// SummaryQuestion is a question a chat put to the person.
type SummaryQuestion struct {
	Ticket   string    `json:"ticket,omitempty"`
	Question string    `json:"question"`
	Asked    time.Time `json:"asked,omitzero"`
	ChatQuestion
}

// handleSummary answers only to a signed look: the journal and the questions
// are private to the person, unlike the board, and any account on this machine
// reaches the port.
func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	var body phone.Signed
	if !readBody(w, r, &body) {
		return
	}
	if _, err := s.Phones.Answers(body); err != nil {
		answerPhone(w, err)
		return
	}
	v, err := s.Source.Summary()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
