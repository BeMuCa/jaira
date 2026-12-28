package web

import (
	"net/http"
	"strings"

	"github.com/BeMuCa/jaira/core/phone"
)

// Waiting is what waits for the person 'jaira web' runs as: the page at
// /waiting, made to be read on a phone.
//
// Lanes and tickets go out in the shape 'jaira lanes --json' and 'jaira show
// --json' print them in, because the page reads them with the cockpit's own
// rules (core/mod/builtin/jaira-cockpit/hooks/board.ts): its light and its
// note classes are the cockpit's code, not a second version of it.
type Waiting struct {
	// Me is the name whose tickets these are.
	Me string `json:"me"`
	// Lanes are each board's lanes by the board's name, "" for the default.
	Lanes map[string][]map[string]any `json:"lanes"`
	// Tickets are the longest waiting first.
	Tickets []WaitingTicket `json:"tickets"`
	// Problems are what could not be read, a line each: a ticket missing from
	// the list because its file or its board is broken must not look like one
	// that does not wait.
	Problems []string `json:"problems"`
	// Gone are the ids known not to wait, whatever else could not be read:
	// read in another lane or as somebody else's, rejected, or filed away.
	Gone map[string]bool `json:"-"`
}

// WaitingTicket is one ticket in a person's lane. Board is "" on the default
// board.
type WaitingTicket struct {
	Board string `json:"board"`
	// Commit is the newest commit of the ticket's work, "" without any, and
	// Stand a fingerprint of the whole ticket: a decision names both, and one
	// about a ticket that changed since is refused.
	Commit string         `json:"commit"`
	Stand  string         `json:"stand"`
	Ticket map[string]any `json:"ticket"`
}

// Holds says whether d is still about the ticket as w lists it.
func (w Waiting) Holds(d phone.Decision) error {
	for _, t := range w.Tickets {
		if t.Ticket["id"] != d.Ticket {
			continue
		}
		if t.Commit != d.Commit {
			return phone.Refuse("textChanged", "the ticket has a newer commit than the one you saw; nothing was done, look again")
		}
		if t.Stand != d.Stand {
			return phone.Refuse("textChanged", "the ticket changed since you saw it (lane, notes or review); nothing was done, look again")
		}
		return nil
	}
	if len(w.Problems) > 0 && !w.Gone[d.Ticket] {
		// It may be the one that could not be read.
		return phone.Refuse("again", "the ticket is not on the list, and the list is incomplete ("+strings.Join(w.Problems, "; ")+"); nothing was done, press again")
	}
	return phone.Refuse("decided", "the ticket does not wait for you any more; nothing was done")
}

func (s *Server) handleWaiting(w http.ResponseWriter, _ *http.Request) {
	v, err := s.Source.Waiting()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if v.Lanes == nil {
		v.Lanes = map[string][]map[string]any{}
	}
	if v.Tickets == nil {
		v.Tickets = []WaitingTicket{}
	}
	if v.Problems == nil {
		v.Problems = []string{}
	}
	writeJSON(w, http.StatusOK, v)
}
