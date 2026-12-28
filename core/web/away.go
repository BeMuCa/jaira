package web

import (
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/BeMuCa/jaira/core/away"
	"github.com/BeMuCa/jaira/core/phone"
)

// AwayProjects is where the person is for each project jaira knows on this
// computer: at it, on the phone or away.
type AwayProjects struct {
	// At is this computer's clock when it was read.
	At       time.Time     `json:"at"`
	Projects []AwayProject `json:"projects"`
}

// AwayProject is that for one project. Key is as in Project.
type AwayProject struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	away.Stand
}

// AwayChange puts the person somewhere: for the project under Key, or with All for
// every one. Until is when that ends by itself, zero for never.
type AwayChange struct {
	Key   string     `json:"key"`
	All   bool       `json:"all"`
	State away.State `json:"state"`
	Until time.Time  `json:"until,omitzero"`
}

func (c AwayChange) check() error {
	switch {
	case !slices.Contains([]away.State{away.Here, away.Phone, away.Away}, c.State):
		return badForm{text: `want a state: "here", "phone" or "away"`}
	case c.All == (c.Key != ""):
		return badForm{text: `want either {"key": "<a project>"} or {"all": true}`}
	case !c.Until.IsZero() && !c.Until.After(time.Now()):
		return badForm{text: "the time it is to end at is over already"}
	}
	return nil
}

var errNoAway = errors.New("where you are is not known here")

// handleAway answers as handleMessages does: whether the person is at home is
// theirs alone. An unsigned GET from elsewhere hears only that it has to sign.
func (s *Server) handleAway(w http.ResponseWriter, r *http.Request) {
	if s.Away == nil {
		writeError(w, http.StatusNotFound, errNoAway)
		return
	}
	if r.Method == http.MethodPost {
		var body phone.Signed
		if !readBody(w, r, &body) {
			return
		}
		if _, err := s.Phones.Answers(body); err != nil {
			answerPhone(w, err)
			return
		}
	} else if err := ownMessages(r); errors.Is(err, errMessagesLocked) {
		writeJSON(w, http.StatusOK, map[string]bool{"read_only": true})
		return
	} else if err != nil {
		writeError(w, http.StatusForbidden, errors.New("where you are is shown only to the user 'jaira web' runs as, and this browser belongs to another user of this computer"))
		return
	}
	v, err := s.Away()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// setAway answers with how all projects stand afterwards.
func (s *Server) setAway(c AwayChange) (any, error) {
	if s.SetAway == nil || s.Away == nil {
		return nil, errNoAway
	}
	if err := s.SetAway(c); err != nil {
		return nil, err
	}
	return s.Away()
}
