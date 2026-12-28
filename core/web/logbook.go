package web

import (
	"errors"
	"fmt"
	"net/http"
)

// The Logbook page: every ticket that left the board, and File away for the
// whole last lane.

// LogbookEntry is one ticket off the board. Place is "logbook" or "archive",
// where its file lies, "ref" for one rejected on its ref, which has no file
// here, or "board" for a rejected one whose file is still among the tickets;
// neither of the two has a Restore. Day is YYYY-MM-DD, "" when nothing says it.
// Kind and Why are set on a rejected one.
type LogbookEntry struct {
	ID     string `json:"id"`
	Handle string `json:"handle"`
	Title  string `json:"title"`
	Place  string `json:"place"`
	Day    string `json:"day"`
	By     string `json:"by"`
	Kind   string `json:"kind"`
	Why    string `json:"why"`
}

// FiledTicket is one ticket File away moved into the logbook.
type FiledTicket struct {
	ID     string `json:"id"`
	Handle string `json:"handle"`
	Title  string `json:"title"`
}

// LaneFiled is what File away did: the lane, what left it, and a line for each
// ticket that stayed and was asked for or could not be filed.
type LaneFiled struct {
	Lane  string        `json:"lane"`
	Filed []FiledTicket `json:"filed"`
	Kept  []string      `json:"kept"`
}

// Logbook is one repository's logbook. Errors are as Writer's.
type Logbook interface {
	// Filed lists the tickets off the board, newest day first.
	Filed() ([]LogbookEntry, error)
	// FileAway files those of ids that stand in the last lane of board, and
	// nothing else.
	FileAway(board string, ids []string) (*LaneFiled, error)
}

// logbookRoutes registers the logbook's read and File away.
func (h *Hub) logbookRoutes(mux *http.ServeMux) {
	const p = "/api/repos/{repo}/logbook"
	mux.HandleFunc("GET "+p, h.handleLogbook)
	mux.HandleFunc("POST "+p, h.handleFileAway)
}

// logbook is the repository's handle, whose Logbook is set, or a 404 answered
// when it has none.
func (h *Hub) logbook(w http.ResponseWriter, r *http.Request) *Handle {
	_, hd := h.repo(w, r.PathValue("repo"))
	if hd == nil {
		return nil
	}
	if hd.Logbook == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("this repository has no logbook: %w", ErrNotFound))
		return nil
	}
	return hd
}

func (h *Hub) handleLogbook(w http.ResponseWriter, r *http.Request) {
	hd := h.logbook(w, r)
	if hd == nil {
		return
	}
	list, err := hd.Logbook.Filed()
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tickets": append([]LogbookEntry{}, list...)})
}

// handleFileAway answers as moveMany does: what the batch wrote is pushed once,
// after all of it.
func (h *Hub) handleFileAway(w http.ResponseWriter, r *http.Request) {
	hd := h.logbook(w, r)
	if hd == nil {
		return
	}
	var in struct {
		Board string   `json:"board"`
		IDs   []string `json:"ids"`
	}
	const want = `{"board": "<board>", "ids": ["<ticket id>"]}`
	err := need(w, r, &in, want)
	if err == nil && len(in.IDs) == 0 {
		err = fmt.Errorf("ids names no ticket, want %s: %w", want, ErrInvalid)
	}
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	res, err := hd.Logbook.FileAway(in.Board, in.IDs)
	rec, err := takeRecorded(err)
	var pushErr error
	if hd.Server != nil && !errors.Is(err, ErrInvalid) {
		pushErr = hd.Server.pushNow()
	}
	if err != nil {
		writeFailure(w, err, rec)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		*LaneFiled
		Recorded
		PushError string `json:"push_error,omitempty"`
	}{res, rec, pushError(rec.NotQueued, pushErr)})
}
