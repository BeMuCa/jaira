package web

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/BeMuCa/jaira/core/milestone"
)

// The Milestone Roadmap of the page: the picture the terminal's L key draws,
// as data. The layout, the done/total counts and the member rows are computed
// by the repository's source with the functions the terminal calls, so the two
// screens cannot draw different graphs; the page only maps grid cells to
// pixels.

// RoadmapMember is one ticket of a milestone, where it is now: the lane's name,
// "logbook", "archived", "rejected" or "not on this board". Place is what the
// relation index says (board, ref, logbook, archive, rejected, unknown).
type RoadmapMember struct {
	ID     string `json:"id"`
	Handle string `json:"handle"`
	Title  string `json:"title"`
	Where  string `json:"where"`
	Place  string `json:"place"`
}

// RoadmapMilestone is one milestone of the board. Label is what it is called on
// screen: the name, and <name>-<ID> where another milestone has the same name.
// AfterLabels are its predecessors by label, whatever after: holds. Placed
// says whether it is on the roadmap at all.
type RoadmapMilestone struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Label       string          `json:"label"`
	Colour      int             `json:"colour"`
	Goal        string          `json:"goal"`
	AfterLabels []string        `json:"after_labels"`
	Placed      bool            `json:"placed"`
	Done        int             `json:"done"`
	Total       int             `json:"total"`
	Members     []RoadmapMember `json:"members"`
}

// RoadmapData is the whole roadmap: the grid milestone.Layout arranges the
// placed milestones on, and every milestone on the board.
type RoadmapData struct {
	Grid       milestone.Grid     `json:"grid"`
	Milestones []RoadmapMilestone `json:"milestones"`
}

// RoadmapChoice is one milestone a [+] may connect.
type RoadmapChoice struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// Connectable is what the connect picker of one [+] offers, and the
// predecessor list that [+] writes (milestone.Placement).
type Connectable struct {
	After   []string        `json:"after"`
	Choices []RoadmapChoice `json:"choices"`
}

// MilestoneInput is the form behind a new milestone and behind e: a name, a
// goal and the milestones it comes after, each an ID, a name or a
// <name>-<ID>.
type MilestoneInput struct {
	Name  string   `json:"name"`
	Goal  string   `json:"goal"`
	After []string `json:"after"`
}

// Roadmap is the milestone roadmap of one repository. Each write returns the
// refusal wrapped in ErrInvalid, ErrNotFound or ErrConflict, as Writer does,
// and nothing here has a rule of its own: the implementation calls
// core/milestone. A *RecordedError is not a refusal: the write happened, and
// CreateMilestone returns the ID beside it.
type Roadmap interface {
	Roadmap() (*RoadmapData, error)
	// Connectable lists what the [+] of this kind on this milestone ("" for the
	// far one) may connect.
	Connectable(kind, id string) (*Connectable, error)
	// CreateMilestone writes a new milestone placed after in.After and returns
	// its ID.
	CreateMilestone(in MilestoneInput) (id string, err error)
	// EditMilestone is the form behind e: name, goal and predecessors. A rename
	// that lands stays when the rest is refused.
	EditMilestone(id string, in MilestoneInput) error
	// ConnectMilestone puts an existing milestone after these.
	ConnectMilestone(id string, after []string) error
	// NextColour gives the milestone the next free colour of the palette.
	NextColour(id string) error
	// Unplace takes it off the roadmap; its tickets stay and what came after
	// it comes after what came before it.
	Unplace(id string) error
}

// roadmapRoutes registers the roadmap's read and write endpoints.
func (h *Hub) roadmapRoutes(mux *http.ServeMux) {
	const r = "/api/repos/{repo}/roadmap"
	const m = "/api/repos/{repo}/milestones"
	mux.HandleFunc("GET "+r, h.roadmapRead(func(rm Roadmap, _ *http.Request) (any, error) {
		d, err := rm.Roadmap()
		if err == nil && d == nil {
			err = errors.New("no roadmap")
		}
		return d, err
	}))
	mux.HandleFunc("GET "+r+"/connectable", h.roadmapRead(func(rm Roadmap, req *http.Request) (any, error) {
		return rm.Connectable(req.URL.Query().Get("kind"), req.URL.Query().Get("id"))
	}))
	mux.HandleFunc("POST "+m, h.roadmapWrite(func(rm Roadmap, w http.ResponseWriter, req *http.Request, _ string) (string, error) {
		var in MilestoneInput
		if err := need(w, req, &in, `{"name": "<name>", "goal": ..., "after": ["<milestone>"]}`); err != nil {
			return "", err
		}
		return rm.CreateMilestone(in)
	}))
	mux.HandleFunc("PATCH "+m+"/{id}", h.roadmapWrite(func(rm Roadmap, w http.ResponseWriter, req *http.Request, id string) (string, error) {
		var in MilestoneInput
		if err := need(w, req, &in, `{"name": "<name>", "goal": ..., "after": ["<milestone>"]}`); err != nil {
			return "", err
		}
		return id, rm.EditMilestone(id, in)
	}))
	mux.HandleFunc("POST "+m+"/{id}/connect", h.roadmapWrite(func(rm Roadmap, w http.ResponseWriter, req *http.Request, id string) (string, error) {
		var b struct {
			After []string `json:"after"`
		}
		if err := need(w, req, &b, `{"after": ["<milestone>"]}`); err != nil {
			return "", err
		}
		return id, rm.ConnectMilestone(id, b.After)
	}))
	mux.HandleFunc("POST "+m+"/{id}/colour", h.roadmapWrite(func(rm Roadmap, _ http.ResponseWriter, _ *http.Request, id string) (string, error) {
		return id, rm.NextColour(id)
	}))
	mux.HandleFunc("POST "+m+"/{id}/unplace", h.roadmapWrite(func(rm Roadmap, _ http.ResponseWriter, _ *http.Request, id string) (string, error) {
		return id, rm.Unplace(id)
	}))
}

// roadmap is the repository's handle, whose Roadmap is set, or a 404 answered
// when it has none.
func (h *Hub) roadmap(w http.ResponseWriter, r *http.Request) *Handle {
	_, hd := h.repo(w, r.PathValue("repo"))
	if hd == nil {
		return nil
	}
	if hd.Roadmap == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("this repository has no milestone roadmap: %w", ErrNotFound))
		return nil
	}
	return hd
}

func (h *Hub) roadmapRead(do func(rm Roadmap, r *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hd := h.roadmap(w, r)
		if hd == nil {
			return
		}
		v, err := do(hd.Roadmap, r)
		if err != nil {
			writeError(w, statusOf(err), err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	}
}

// roadmapWrite answers a milestone write the way writes answers a ticket's:
// what was written is pushed even when part of it failed, and the answer is the
// roadmap as it reads now with the written milestone's id and push_error when
// the remote could not be reached or the write not queued (not_queued holds that
// part alone, beside what else Recorded says). A refusal answers its
// status and the error only; the page re-reads, because a rename can land while
// the rest is refused.
func (h *Hub) roadmapWrite(do func(rm Roadmap, w http.ResponseWriter, r *http.Request, id string) (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hd := h.roadmap(w, r)
		if hd == nil {
			return
		}
		rm := hd.Roadmap
		id, err := do(rm, w, r, r.PathValue("id"))
		rec, err := takeRecorded(err)
		var pushErr error
		if hd.Server != nil && !errors.Is(err, ErrInvalid) {
			pushErr = hd.Server.pushNow()
		}
		if err != nil {
			writeFailure(w, err, Recorded{})
			return
		}
		d, err := rm.Roadmap()
		if err != nil {
			writeError(w, statusOf(err), err)
			return
		}
		ans := struct {
			*RoadmapData
			ID        string `json:"id,omitempty"`
			PushError string `json:"push_error,omitempty"`
			Recorded
		}{RoadmapData: d, ID: id, PushError: pushError(rec.NotQueued, pushErr), Recorded: rec}
		writeJSON(w, http.StatusOK, ans)
	}
}
