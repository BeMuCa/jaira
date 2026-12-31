package settings

import (
	"bytes"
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

// readEntry is one entry of either place: the kind and the words after it,
// "sonnet" or "sonnet high". What is wrong comes back as a sentence; an entry
// that then names no model is ignored, an effort that is none is dropped and
// the model kept.
func readEntry(key string, words []string) (e AgentModel, bad string) {
	switch {
	case !slices.Contains(ModelKeys, key):
		return e, fmt.Sprintf("%q is none of %s; it is ignored", key, strings.Join(ModelKeys, ", "))
	case len(words) != 1 && len(words) != 2:
		return e, fmt.Sprintf("%s takes a model and an optional effort, as in \"sonnet high\"; it is ignored", key)
	case modelName(words[0]) == "":
		return e, fmt.Sprintf("%q is no model name; %s is ignored", words[0], key)
	}
	e.Model = modelName(words[0])
	if len(words) == 2 {
		if e.Effort = effortName(words[1]); e.Effort == "" {
			bad = fmt.Sprintf("%q is no effort (low, medium, high, xhigh, max); %s runs without one", words[1], e.Model)
		}
	}
	return e, bad
}

type field struct {
	name  string
	value json.RawMessage
}

// fieldsOf is a JSON object field by field as it was written, a name that is
// there twice included, which decoding into a map or a struct drops without a
// word. ok is false for anything but an object.
func fieldsOf(b []byte) (fields []field, ok bool) {
	dec := json.NewDecoder(bytes.NewReader(b))
	if open, _ := dec.Token(); open != json.Delim('{') {
		return nil, false
	}
	for dec.More() {
		var f field
		name, _ := dec.Token()
		f.name, _ = name.(string)
		if dec.Decode(&f.value) != nil {
			return nil, false
		}
		fields = append(fields, f)
	}
	return fields, true
}

// MachineModels reads the "models" entry of settings.json:
// {"worker": {"model": "sonnet", "effort": "high"}}, or short
// {"worker": "sonnet high"}, and says what is wrong with it, one sentence each,
// as BoardModels does. Of a name that is there twice the last counts, as
// everywhere in JSON.
func (s Settings) MachineModels() (Models, []string) {
	if len(s.Models) == 0 {
		return nil, nil
	}
	kinds, ok := fieldsOf(s.Models)
	if !ok {
		return nil, []string{`"models" is no object, as in {"worker": "sonnet high"}; no entry applies`}
	}
	m, seen := Models{}, map[string]bool{}
	var bad []string
	for _, kind := range kinds {
		key := kind.name
		var words []string
		var short string
		if json.Unmarshal(kind.value, &short) == nil {
			words = strings.Fields(short)
		} else if json.Unmarshal(kind.value, new(AgentModel)) == nil {
			parts, _ := fieldsOf(kind.value)
			had, last := map[string]bool{}, map[string]string{}
			for _, p := range parts {
				// Decoding takes "Model" for "model" too.
				name := strings.ToLower(p.name)
				switch {
				case name != "model" && name != "effort":
					bad = append(bad, fmt.Sprintf(`%s has a field %q, which is neither "model" nor "effort"; that field is ignored`, key, p.name))
				case had[name]:
					bad = append(bad, fmt.Sprintf("%s names %q twice; the last one counts", key, name))
				}
				had[name] = true
				// A string of its own each time: decoding null into one that
				// is set leaves the earlier value.
				var value string
				_ = json.Unmarshal(p.value, &value)
				last[name] = value
			}
			words = []string{last["model"]}
			if last["effort"] != "" {
				words = append(words, last["effort"])
			}
		}
		e, say := readEntry(key, words)
		if say != "" {
			bad = append(bad, say)
		}
		if seen[key] {
			bad = append(bad, key+" is named twice; the last entry counts")
		}
		seen[key] = true
		delete(m, key)
		if e.Model != "" {
			m[key] = e
		}
	}
	return m, bad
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
		e, say := readEntry(f[0], f[1:])
		if _, twice := m[f[0]]; twice && e.Model != "" {
			e, say = AgentModel{}, f[0]+" is named twice; the first line counts"
		}
		if say != "" {
			bad = append(bad, fmt.Sprintf("line %d: %s", i+1, say))
		}
		if e.Model != "" {
			m[f[0]] = e
		}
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

// ParseModel reads a ticket's own model, "sonnet" or "sonnet high". Both
// words are checked, because they end up on a command line: what is no model
// name or no effort level is refused whole, never cut down to what is left.
// An empty v is no choice.
func ParseModel(v string) (m AgentModel, err error) {
	words := strings.Fields(v)
	if len(words) == 0 {
		return AgentModel{}, nil
	}
	if len(words) <= 2 {
		m.Model = modelName(words[0])
		if len(words) == 2 {
			m.Effort = effortName(words[1])
		}
		if m.Model != "" && (len(words) == 1 || m.Effort != "") {
			return m, nil
		}
	}
	return AgentModel{}, fmt.Errorf("%q is no model: a model name and an optional effort (low, medium, high, xhigh, max), as in \"sonnet high\"", v)
}

// ModelForTicket is ModelFor for an agent of a ticket whose own model is own.
// The ticket's goes first for its worker and its cheap lanes. The strong
// lanes, the review among them, and the teamlead keep what the board names:
// a review is worth nothing on the model it checks. An own that does not
// parse counts as none.
func (s Settings) ModelForTicket(root, key, own string) (AgentModel, string) {
	if key == ModelWorker || key == ModelCheap {
		if m, err := ParseModel(own); err == nil && m.Model != "" {
			return m, "from the ticket"
		}
	}
	return s.ModelFor(root, key)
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
	machine, _ := s.MachineModels()
	var board Models
	if root != "" {
		board, _ = BoardModels(root)
	}
	for _, place := range []struct {
		models Models
		source string
	}{
		{board, "from .jaira/models, shared with the board"},
		{machine, "from settings.json on this machine"},
	} {
		for _, k := range keys {
			e, ok := place.models[k]
			if !ok {
				continue
			}
			src := place.source
			if k != keys[0] {
				src += ", as the worker"
			}
			return e, src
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
