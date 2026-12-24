package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// AgentModel is the model an agent is started on and the effort it runs at.
// Model is what 'claude --model' takes, an alias (opus, sonnet, haiku) or a
// full id; Effort is low, medium, high, xhigh, max, or "" for the model's own
// default. An empty Model is no choice: no --model at all, the account default.
type AgentModel struct {
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
}

// The kinds of agent a model can be named for.
const (
	ModelOrchestrator = "orchestrator" // the teamlead
	ModelWorker       = "worker"       // the session that carries a ticket through its lanes
	ModelStrong       = "strong"       // the lanes of tier strong, the review among them
	ModelCheap        = "cheap"        // the lanes of tier cheap
)

// ModelKeys are those kinds in the order they are listed.
var ModelKeys = []string{ModelOrchestrator, ModelWorker, ModelStrong, ModelCheap}

// ModelChoices are the values the settings screen steps through, after none.
// Anything else is written by hand.
var ModelChoices = []AgentModel{
	{Model: "opus"}, {Model: "opus", Effort: "high"},
	{Model: "sonnet"}, {Model: "sonnet", Effort: "high"},
	{Model: "haiku"}, {Model: "haiku", Effort: "high"},
}

// String is the model and the effort in words a person can type: "opus",
// "haiku high"; "account default" for no model.
func (m AgentModel) String() string {
	switch {
	case m.Model == "":
		return "account default"
	case m.Effort == "":
		return m.Model
	}
	return m.Model + " " + m.Effort
}

// Models are the models one place names, by kind of agent.
type Models map[string]AgentModel

// MachineModels reads the "models" entry of settings.json:
// {"worker": {"model": "sonnet", "effort": "high"}}, or short
// {"worker": "sonnet high"}. What has any other shape names nothing.
func (s Settings) MachineModels() Models {
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(s.Models, &raw)
	m := Models{}
	for key, v := range raw {
		var e AgentModel
		var short string
		if json.Unmarshal(v, &short) == nil {
			if f := strings.Fields(short); len(f) == 1 || len(f) == 2 {
				e = AgentModel{Model: f[0], Effort: strings.Join(f[1:], "")}
			}
		} else if json.Unmarshal(v, &e) != nil {
			continue
		}
		if e.Model != "" {
			m[key] = e
		}
	}
	return m
}

// SetMachineModel puts m into the "models" entry under key, or takes key out
// when m names no model. What the entry says for the other kinds stays as it
// was written, readable or not.
func (s *Settings) SetMachineModel(key string, m AgentModel) {
	raw := map[string]json.RawMessage{}
	if json.Unmarshal(s.Models, &raw) != nil || raw == nil {
		raw = map[string]json.RawMessage{}
	}
	delete(raw, key)
	if m.Model != "" {
		raw[key], _ = json.Marshal(m) // two strings always marshal
	}
	s.Models = nil
	if len(raw) > 0 {
		s.Models, _ = json.Marshal(raw)
	}
}

// BoardModelsPath is where the board at root names the models its agents start
// on: one line per kind of agent, "<kind> <model> [<effort>]", blank lines and
// # comments left out. A line each, because that is what git merges.
func BoardModelsPath(root string) string {
	return filepath.Join(root, ticket.DirName, "models")
}

// BoardModels returns what the board at root names, and what is wrong with the
// file, one sentence each. A line that names no kind of agent or no model name
// counts as absent; an effort that is none is dropped and the model kept; of
// two lines for one kind the first counts.
func BoardModels(root string) (Models, []string) {
	b, err := os.ReadFile(BoardModelsPath(root))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, []string{fmt.Sprintf("cannot be read, so no entry applies: %v", err)}
	}
	m := Models{}
	var bad []string
	for i, line := range strings.Split(strings.TrimPrefix(string(b), "\uFEFF"), "\n") {
		line, _, _ = strings.Cut(line, "#")
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		say := func(format string, a ...any) {
			bad = append(bad, fmt.Sprintf("line %d: ", i+1)+fmt.Sprintf(format, a...))
		}
		if !slices.Contains(ModelKeys, f[0]) {
			say("%q is none of %s; the line is ignored", f[0], strings.Join(ModelKeys, ", "))
			continue
		}
		if len(f) < 2 || len(f) > 3 {
			say("%s takes a model and an optional effort, as in \"%s sonnet high\"; the line is ignored", f[0], f[0])
			continue
		}
		if modelName(f[1]) == "" {
			say("%q is no model name; the line is ignored", f[1])
			continue
		}
		if _, twice := m[f[0]]; twice {
			say("%s is named twice; the first line counts", f[0])
			continue
		}
		e := AgentModel{Model: f[1]}
		if len(f) == 3 {
			if e.Effort = effortName(f[2]); e.Effort == "" {
				say("%q is no effort (low, medium, high, xhigh, max); %s runs without one", f[2], f[1])
			}
		}
		m[f[0]] = e
	}
	return m, bad
}

// modelsHeader is written above the entries of a new file, for whoever opens it.
const modelsHeader = `# The model and effort jaira starts this project's agents on, for everybody
# working it: "<kind> <model> [<effort>]", one line per kind, as in
#   worker sonnet high
# Kinds: orchestrator, worker, strong, cheap (without one: as worker).
# Efforts: low, medium, high, xhigh, max. A kind without a line starts on
# "models" in each machine's ~/.jaira/settings.json, else the account default.
`

// SetBoardModel writes the board's entry for key and leaves every other line,
// comments included, as it stands; no Model takes the entry out. A file with
// nothing but jaira's own header left in it is removed.
func SetBoardModel(root, key string, m AgentModel) error {
	path := BoardModelsPath(root)
	// Two settings screens may each write a line of their own at once.
	unlock, err := ticket.LockFile(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := strings.TrimPrefix(string(b), "\uFEFF")
	if strings.TrimSpace(text) == "" {
		text = modelsHeader
	}
	entry := strings.TrimSpace(key + " " + m.Model + " " + m.Effort)
	written := m.Model == ""
	var out []string
	for _, line := range strings.Split(strings.TrimRight(text, "\r\n"), "\n") {
		said, comment, commented := strings.Cut(line, "#")
		if f := strings.Fields(said); len(f) == 0 || f[0] != key {
			out = append(out, line)
			continue
		}
		if written {
			continue
		}
		written = true
		line = entry
		if commented {
			line += " #" + comment
		}
		out = append(out, line)
	}
	if !written {
		out = append(out, entry)
	}
	text = strings.Join(out, "\n") + "\n"
	if text == modelsHeader {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return ticket.WriteAtomic(path, []byte(text))
}

// ModelFor returns the model an agent of kind key starts on, on the board at
// root, and where it came from in words a person can read: the board's
// .jaira/models first, then this machine's settings.json, else no model, the
// account default. An entry counts whole: one without an effort does not take
// the other place's. root may be "" outside any board.
//
// cheap without an entry follows worker in the same place, so a project that
// names only its worker's model has every lane that needs no strong model on
// it. strong never does: the review is worth nothing on the model it checks.
// A tier that is none of the kinds names no model: it may be the project's own
// word for a lane that judges, and must not end up on the worker's.
func (s Settings) ModelFor(root, key string) (m AgentModel, source string) {
	keys := []string{key}
	switch {
	case key == ModelCheap:
		keys = append(keys, ModelWorker)
	case !slices.Contains(ModelKeys, key):
		return AgentModel{}, fmt.Sprintf("tier %q is neither strong nor cheap, so no model is set for it", key)
	}
	var board Models
	if root != "" {
		board, _ = BoardModels(root)
	}
	for _, place := range []struct {
		models Models
		source string
	}{
		{board, "from .jaira/models, shared with the board"},
		{s.MachineModels(), "from settings.json on this machine"},
	} {
		for _, k := range keys {
			e := place.models[k]
			name := modelName(e.Model)
			if name == "" {
				continue
			}
			src := place.source
			if k != keys[0] {
				src += ", as the worker"
			}
			return AgentModel{Model: name, Effort: effortName(e.Effort)}, src
		}
	}
	return AgentModel{}, "nothing configured"
}

// effortName returns v trimmed when it is an effort level, or "" when it is not.
func effortName(v string) string {
	switch v = strings.TrimSpace(v); v {
	case "low", "medium", "high", "xhigh", "max":
		return v
	}
	return ""
}
