package web

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
)

// Workers is every worker of the person, over all projects this computer knows and
// all their computers. 'jaira worker overview --json' prints the same.
type Workers struct {
	// At is this computer's clock when it was read.
	At time.Time `json:"at"`
	// QuietAfter is the minutes after which a computer that wrote nothing is quiet.
	QuietAfter int `json:"quiet_after_minutes"`
	// Workers has first those that wait for the person, and those on a quiet
	// computer behind the ones known to run.
	Workers []WorkerRow `json:"workers"`
	// Computers are the person's other ones, one entry per project they share.
	Computers []Computer `json:"computers"`
	// Problems are what could not be read, a line each.
	Problems []string `json:"problems"`
}

// WorkerRow is one worker.
type WorkerRow struct {
	Computer string `json:"computer"`
	Here     bool   `json:"this_computer"`
	Project  string `json:"project"`
	Ticket   string `json:"ticket"`
	Title    string `json:"title"` // "" where this computer does not have the ticket
	Lane     string `json:"lane"`  // "" when the ticket is off the board
	Role     string `json:"role"`
	// Since is when it was started.
	Since    time.Time `json:"since"`
	State    string    `json:"state"`
	Question string    `json:"question"`
	Waits    bool      `json:"waits_for_person"`
	// Heard is when State was known last. Quiet: too long ago to say that it is so.
	Heard time.Time `json:"heard"`
	Quiet bool      `json:"quiet"`
}

// Computer is another computer of the person's in one project.
type Computer struct {
	Computer    string `json:"computer"`
	Fingerprint string `json:"fingerprint"`
	Project     string `json:"project"`
	// Heard is absent when it never wrote, or not for a week.
	Heard time.Time `json:"heard,omitzero"`
	Quiet bool      `json:"quiet"`
}

// workersWithin bounds one look at all workers, below the 30 seconds the page waits: a
// project that hangs is named then, and the others are shown.
const workersWithin = 20 * time.Second

// handleWorkers answers only to a signed look, as handleSummary does: the names of
// all projects and what runs in them are the person's alone.
func (s *Server) handleWorkers(w http.ResponseWriter, r *http.Request) {
	var body phone.Signed
	if !readBody(w, r, &body) {
		return
	}
	if _, err := s.Phones.Answers(body); err != nil {
		answerPhone(w, err)
		return
	}
	if s.Workers == nil {
		writeError(w, http.StatusNotFound, errors.New("the workers are not known here"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), workersWithin)
	defer cancel()
	writeJSON(w, http.StatusOK, s.Workers(ctx))
}
