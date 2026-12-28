package web

import (
	"fmt"
	"net/http"
)

// The settings page and the lane editor: what the terminal's settings screen
// (S) and lane screen edit, as data. Nothing here has a rule of its own: the
// repository's Config calls core/settings and core/lane, the functions the
// terminal and the CLI call, and answers a refusal wrapped in ErrInvalid,
// ErrNotFound or ErrConflict.
//
// The client names things by id - a lane id, a shared lane's folder and id -
// never by path. The Config resolves each against what core/lane lists, so an
// id it does not know is a 404 and nothing is written.

// DefaultLane is one row of the default board: a lane and whether a new board
// starts with it.
type DefaultLane struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	On   bool   `json:"on"`
}

// DefaultOption is one ticket option and whether it starts ticked.
type DefaultOption struct {
	Name string `json:"name"`
	On   bool   `json:"on"`
}

// DefaultBoardData is the per-user default board: which lanes a new board
// gets and which options start ticked. Empty lanes mean the built-ins.
type DefaultBoardData struct {
	Lanes    []DefaultLane   `json:"lanes"`
	Options  []DefaultOption `json:"options"`
	Warnings []string        `json:"warnings"`
	// Version is the hash of what is on plus the warnings. A save names the
	// version it read and is refused 409 when that is no longer current.
	Version string `json:"version"`
}

// SettingsData is every setting the terminal's settings screen edits.
// ChatModel is the board's own (.jaira/chat-model, "" for none) and
// ChatModelEffective what chats start on, from ChatModelSource.
type SettingsData struct {
	LogbookDays        int              `json:"logbook_days"`
	Dispatch           string           `json:"dispatch"`
	DispatchChoices    []string         `json:"dispatch_choices"`
	ChatModel          string           `json:"chat_model"`
	ChatModelChoices   []string         `json:"chat_model_choices"`
	ChatModelEffective string           `json:"chat_model_effective"`
	ChatModelSource    string           `json:"chat_model_source"`
	Language           string           `json:"language"`
	LanguageChoices    []string         `json:"language_choices"`
	DefaultBoard       DefaultBoardData `json:"default_board"`
}

// DefaultBoardPatch is the whole selection of the default board: the lane ids
// and option names that are on.
type DefaultBoardPatch struct {
	Lanes   []string `json:"lanes"`
	Options []string `json:"options"`
	Version string   `json:"version"`
}

// SettingsPatch sets settings: a nil one stays as it is. Unknown keys are
// refused by the decoder, a value out of range by the Config.
type SettingsPatch struct {
	LogbookDays  *int               `json:"logbook_days"`
	Dispatch     *string            `json:"dispatch"`
	ChatModel    *string            `json:"chat_model"`
	Language     *string            `json:"language"`
	DefaultBoard *DefaultBoardPatch `json:"default_board"`
}

// LaneRow is one lane of the editor. Source is where it comes from, in the
// terminal's words: project (this board's own file), catalogue or built-in.
type LaneRow struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Source      string `json:"source"`
	Tier        string `json:"tier"`
	Drifted     bool   `json:"drifted"`
	// Kind and Agentic are the Lane fields of the same names: the editor's rows
	// are coloured and given their icon as the board's lanes are.
	Kind    string `json:"kind"`
	Agentic bool   `json:"agentic"`
}

// SharedRow is a lane a teammate published under .jaira/shared. Prompt is shown
// before Adopt: adopting means agreeing to run it. Exists says the catalogue
// holds a lane of that id already, which adopting would overwrite.
type SharedRow struct {
	Folder  string `json:"folder"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Creator string `json:"creator"`
	Prompt  string `json:"prompt"`
	Exists  bool   `json:"exists"`
}

// LaneEditorData is the editor: the board's lanes in order, the lanes it could
// add, the shared ones, what the loader warned about, and the skeleton a new
// lane starts from. After a write Message says what was done (MessageError: it
// is a warning, the write stands), ID names the lane written and Version the
// bytes its file now holds.
type LaneEditorData struct {
	Lanes        []LaneRow   `json:"lanes"`
	Available    []LaneRow   `json:"available"`
	Shared       []SharedRow `json:"shared"`
	Warnings     []string    `json:"warnings"`
	Template     string      `json:"template"`
	Placeholder  string      `json:"placeholder"`
	Message      string      `json:"message,omitempty"`
	MessageError bool        `json:"message_error,omitempty"`
	ID           string      `json:"id,omitempty"`
	Version      string      `json:"version,omitempty"`
}

// LaneFile is one lane's file as the textarea edits it. Version is the hash of
// Content's bytes: a save names the version it read and is refused 409 with
// "stale": true when the file was written since. Path is for display only. Builtin says the lane
// has no file of its own, and a save makes a catalogue override of it.
type LaneFile struct {
	ID      string `json:"id"`
	Content string `json:"content"`
	Version string `json:"version"`
	Path    string `json:"path"`
	Builtin bool   `json:"builtin"`
}

// LaneFileSave is a save of a lane file: the whole text and the version read.
type LaneFileSave struct {
	Content string `json:"content"`
	Version string `json:"version"`
}

// LaneAdopt names a shared lane by the folder it was published under and its
// id; Overwrite replaces a catalogue lane of that id.
type LaneAdopt struct {
	Folder    string `json:"folder"`
	ID        string `json:"id"`
	Overwrite bool   `json:"overwrite"`
}

// Config is one repository's settings and lane editor. Lane edits work on the
// default board's lane directory, as the terminal's lane screen does.
type Config interface {
	Settings() (*SettingsData, error)
	PatchSettings(p SettingsPatch) (*SettingsData, error)
	LaneEditor() (*LaneEditorData, error)
	AddLane(id string) (*LaneEditorData, error)
	RemoveLane(id string) (*LaneEditorData, error)
	// MoveLane shifts the lane one column; past either end is ErrConflict.
	MoveLane(id string, delta int) (*LaneEditorData, error)
	PublishLane(id string) (*LaneEditorData, error)
	// RefreshLane pulls the catalogue copy of a drifted lane into the board.
	RefreshLane(id string) (*LaneEditorData, error)
	AdoptLane(in LaneAdopt) (*LaneEditorData, error)
	LaneFile(id string) (*LaneFile, error)
	// SaveLaneFile writes nothing unless the text parses as a lane that keeps
	// the id and the version is the current one.
	SaveLaneFile(id string, in LaneFileSave) (*LaneEditorData, error)
	// NewLane writes a lane file from its text, under its own id.
	NewLane(content string) (*LaneEditorData, error)
}

// configRoutes registers the settings and lane editor endpoints. The editor
// lives under lane-editor, not lanes: the legacy GET lanes keeps its shape.
func (h *Hub) configRoutes(mux *http.ServeMux) {
	const s = "/api/repos/{repo}/settings"
	const e = "/api/repos/{repo}/lane-editor"
	mux.HandleFunc("GET "+s, h.config(func(c Config, _ http.ResponseWriter, _ *http.Request) (any, error) { return c.Settings() }))
	mux.HandleFunc("PATCH "+s, h.config(func(c Config, w http.ResponseWriter, r *http.Request) (any, error) {
		var p SettingsPatch
		if err := need(w, r, &p, `{"logbook_days": 28, "dispatch": "lanes|worker", "chat_model": ..., "language": ..., "default_board": {"lanes": [...], "options": [...], "version": "<from GET settings>"}}`); err != nil {
			return nil, err
		}
		return c.PatchSettings(p)
	}))
	mux.HandleFunc("GET "+e, h.config(func(c Config, _ http.ResponseWriter, _ *http.Request) (any, error) { return c.LaneEditor() }))
	mux.HandleFunc("POST "+e+"/lanes", h.config(func(c Config, w http.ResponseWriter, r *http.Request) (any, error) {
		var b struct {
			ID string `json:"id"`
		}
		if err := need(w, r, &b, `{"id": "<lane>"}`); err != nil {
			return nil, err
		}
		return c.AddLane(b.ID)
	}))
	mux.HandleFunc("DELETE "+e+"/lanes/{id}", h.config(func(c Config, _ http.ResponseWriter, r *http.Request) (any, error) {
		return c.RemoveLane(r.PathValue("id"))
	}))
	mux.HandleFunc("POST "+e+"/lanes/{id}/move", h.config(func(c Config, w http.ResponseWriter, r *http.Request) (any, error) {
		var b struct {
			Delta int `json:"delta"`
		}
		if err := need(w, r, &b, `{"delta": -1|1}`); err != nil {
			return nil, err
		}
		if b.Delta != -1 && b.Delta != 1 {
			return nil, fmt.Errorf("delta is -1 (left) or 1 (right): %w", ErrInvalid)
		}
		return c.MoveLane(r.PathValue("id"), b.Delta)
	}))
	mux.HandleFunc("POST "+e+"/lanes/{id}/publish", h.config(func(c Config, _ http.ResponseWriter, r *http.Request) (any, error) {
		return c.PublishLane(r.PathValue("id"))
	}))
	mux.HandleFunc("POST "+e+"/lanes/{id}/refresh", h.config(func(c Config, _ http.ResponseWriter, r *http.Request) (any, error) {
		return c.RefreshLane(r.PathValue("id"))
	}))
	mux.HandleFunc("POST "+e+"/adopt", h.config(func(c Config, w http.ResponseWriter, r *http.Request) (any, error) {
		var in LaneAdopt
		if err := need(w, r, &in, `{"folder": "<shared folder>", "id": "<lane>", "overwrite": false}`); err != nil {
			return nil, err
		}
		return c.AdoptLane(in)
	}))
	mux.HandleFunc("GET "+e+"/lanes/{id}/file", h.config(func(c Config, _ http.ResponseWriter, r *http.Request) (any, error) {
		return c.LaneFile(r.PathValue("id"))
	}))
	mux.HandleFunc("PUT "+e+"/lanes/{id}/file", h.config(func(c Config, w http.ResponseWriter, r *http.Request) (any, error) {
		var in LaneFileSave
		if err := need(w, r, &in, `{"content": "<the lane file>", "version": "<from GET file>"}`); err != nil {
			return nil, err
		}
		return c.SaveLaneFile(r.PathValue("id"), in)
	}))
	mux.HandleFunc("POST "+e+"/new", h.config(func(c Config, w http.ResponseWriter, r *http.Request) (any, error) {
		var b struct {
			Content string `json:"content"`
		}
		if err := need(w, r, &b, `{"content": "<the lane file>"}`); err != nil {
			return nil, err
		}
		return c.NewLane(b.Content)
	}))
}

// config answers a settings or lane editor request: do runs against the
// repository's Config and its value is the answer; a refusal is its status
// and the error. A repository without a Config answers 404.
func (h *Hub) config(do func(c Config, w http.ResponseWriter, r *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, hd := h.repo(w, r.PathValue("repo"))
		if hd == nil {
			return
		}
		if hd.Config == nil {
			writeError(w, http.StatusNotFound, fmt.Errorf("this repository has no settings: %w", ErrNotFound))
			return
		}
		v, err := do(hd.Config, w, r)
		if err != nil {
			writeError(w, statusOf(err), err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	}
}
