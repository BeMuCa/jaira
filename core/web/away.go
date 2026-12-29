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
	// Mandate turns the mandate of the project under Key on or off, and then State
	// is empty: one change is one thing.
	Mandate *bool `json:"mandate,omitempty"`
	// Back answers "are you back?" for every project the person is away in, and then
	// everything else is empty.
	Back *bool `json:"back,omitempty"`
}

func (c AwayChange) check() error {
	if c.Back != nil {
		if c != (AwayChange{Back: c.Back}) {
			return badForm{text: `want {"back": true or false} and nothing beside it`}
		}
		return nil
	}
	if c.Mandate != nil {
		if c.Key == "" || c.All || c.State != "" || !c.Until.IsZero() {
			return badForm{text: `want {"key": "<a project>", "mandate": true or false}`}
		}
		return nil
	}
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

// setAway carries out what the page on this computer sent. No device signed it, so
// an agent may have: it turns no mandate on, and the 'away' it sets gives none
// anything to act on. Nor does it say that the person stays away while they write.
func (s *Server) setAway(c AwayChange) (any, error) {
	if c.Mandate != nil && *c.Mandate {
		return nil, badForm{text: "only you turn this on: unlock this device first, or run 'jaira mandate on' at a terminal"}
	}
	if c.Back != nil && !*c.Back {
		return nil, badForm{text: "only you say that you stay away: unlock this device first, or answer in the cockpit"}
	}
	return s.changeAway(c, false)
}

// setAwaySigned is setAway for a change a person's unlocked device signed.
func (s *Server) setAwaySigned(c AwayChange) (any, error) { return s.changeAway(c, true) }

// changeAway answers with how all projects stand afterwards.
func (s *Server) changeAway(c AwayChange, isByPerson bool) (any, error) {
	if s.SetAway == nil || s.Away == nil {
		return nil, errNoAway
	}
	if err := s.SetAway(c, isByPerson); err != nil {
		return nil, err
	}
	return s.Away()
}
