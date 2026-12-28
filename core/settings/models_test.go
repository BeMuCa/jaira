package settings_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/BeMuCa/jaira/core/settings"
)

func boardWithModels(t *testing.T, content string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings.BoardModelsPath(root), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// Without any setting no agent has a model: everything starts on the account
// default, and no worker changes to another model by itself.
func TestModelsNothingConfigured(t *testing.T) {
	if m, src := (settings.Settings{}).ModelFor("", "Strong"); m.Model != "" || !strings.Contains(src, `"Strong" is neither`) {
		t.Errorf("a tier of another name: %q (%s)", m, src)
	}
	for name, root := range map[string]string{
		"no board": "", "no file": t.TempDir(), "empty file": boardWithModels(t, ""),
		"only comments": boardWithModels(t, "# worker sonnet\n\n"),
	} {
		for _, key := range settings.ModelKeys {
			if m, src := (settings.Settings{}).ModelFor(root, key); m != (settings.AgentModel{}) || src != "nothing configured" {
				t.Errorf("%s, %s: %q (%s), want no model", name, key, m, src)
			}
		}
	}
}

// The board's entry goes before the machine's and counts whole; what the board
// does not name comes from the machine. cheap follows worker in the same place,
// strong never does.
func TestModelsBoardBeforeMachine(t *testing.T) {
	root := boardWithModels(t, "\uFEFF# trial\r\nworker sonnet\r\norchestrator claude-opus-5-6[1m] xhigh # teamlead\r\n")
	s := settings.Settings{Models: []byte(`{"worker":"haiku high","cheap":{"model":"haiku"}}`)}
	check := func(root, key, want, from string) {
		t.Helper()
		if m, src := s.ModelFor(root, key); m.String() != want || !strings.Contains(src, from) {
			t.Errorf("%s: %q (%s), want %q from %s", key, m, src, want, from)
		}
	}
	check(root, "worker", "sonnet", ".jaira/models")
	check(root, "cheap", "sonnet", ".jaira/models, shared with the board, as the worker")
	check(root, "orchestrator", "claude-opus-5-6[1m] xhigh", ".jaira/models")
	check(root, "strong", "account default", "nothing configured")
	check("", "worker", "haiku high", "settings.json")
	// A tier by a project's own name never follows the worker.
	check(root, "Strong", "account default", "neither strong nor cheap")
	s.SetMachineModel("strong", settings.AgentModel{Model: "opus"})
	check(root, "strong", "opus", "settings.json")
	if _, bad := settings.BoardModels(root); len(bad) != 0 {
		t.Errorf("a sound file is reported: %q", bad)
	}
}

// What is no kind of agent, no model or no effort never comes out of ModelFor,
// and BoardModels says so.
func TestModelsRejectBadValues(t *testing.T) {
	for _, c := range []struct{ line, want, says string }{
		{"worker x;rm", "account default", "no model name"},
		{"worker $(id)", "account default", "no model name"},
		{"worker --dangerously-skip-permissions", "account default", "no model name"},
		{"worker sonnet huge", "sonnet", "no effort"},
		{"worker", "account default", "takes a model"},
		{"worker sonnet high now", "account default", "takes a model"},
		{"worker: sonnet", "account default", "is none of"},
		{"worker sonnet\nworker haiku", "sonnet", "named twice"},
	} {
		root := boardWithModels(t, c.line+"\n")
		if m, _ := (settings.Settings{}).ModelFor(root, "worker"); m.String() != c.want {
			t.Errorf("%q: %q, want %q", c.line, m, c.want)
		}
		if _, bad := settings.BoardModels(root); len(bad) != 1 || !strings.Contains(bad[0], c.says) {
			t.Errorf("%q: reported %q, want one that says %q", c.line, bad, c.says)
		}
	}
	unreadable := t.TempDir()
	if err := os.MkdirAll(settings.BoardModelsPath(unreadable), 0o755); err != nil {
		t.Fatal(err)
	}
	if m, bad := settings.BoardModels(unreadable); len(m) != 0 || len(bad) != 1 {
		t.Errorf("unreadable: %v %q", m, bad)
	}
	s := settings.Settings{Models: []byte(`{"worker":"x;rm","strong":"opus huge"}`)}
	if m, _ := s.ModelFor("", "worker"); m.Model != "" {
		t.Errorf("settings.json, bad model: %q", m)
	}
	if m, _ := s.ModelFor("", "strong"); m.String() != "opus" {
		t.Errorf("settings.json, bad effort: %q, want opus", m)
	}
}

// A "models" of the wrong shape costs none of the settings beside it, and the
// short form reads like a line of .jaira/models.
func TestModelsOfAnyShapeKeepTheOtherSettings(t *testing.T) {
	for _, c := range []struct {
		models, want string
		says         []string
	}{
		{`"sonnet"`, "account default", []string{"is no object"}},
		{`[1]`, "account default", []string{"is no object"}},
		{`{"worker": 3, "strong": {"model": 4}}`, "account default", []string{"worker takes a model", "strong takes a model"}},
		{`{"worker": "sonnet high", "strong": 1}`, "sonnet high", []string{"strong takes a model"}},
		{`{"worker": "claude sonnet high"}`, "account default", []string{"worker takes a model"}},
		{`{"worker": {"effort": "high"}}`, "account default", []string{"no model name"}},
		{`{"worker": "haiku hihg", "wroker": "opus"}`, "haiku", []string{`"hihg" is no effort`, `"wroker" is none of`}},
		{`{"worker": {"model": "haiku", "effort": "low"}}`, "haiku low", nil},
		{`{"worker": {"model": "sonnet", "efort": "high"}}`, "sonnet", []string{`"efort", which is neither`}},
		{`{"worker": {"model": "opus", "Model": "haiku"}}`, "haiku", []string{`names "model" twice`}},
		{`{"worker": {"model": "opus", "model": null}}`, "account default", []string{`names "model" twice`, "no model name"}},
		{`{"worker": {"model": "opus", "effort": "high", "effort": null}}`, "opus", []string{`names "effort" twice`}},
		{`{"worker": "sonnet", "worker": "opus"}`, "opus", []string{"named twice; the last"}},
		{`{"worker": "sonnet", "worker": 3}`, "account default", []string{"worker takes a model", "named twice"}},
		{`{}`, "account default", nil},
	} {
		home := t.TempDir()
		t.Setenv("JAIRA_HOME", home)
		if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(`{"remote":"upstream","models":`+c.models+`}`), 0o644); err != nil {
			t.Fatal(err)
		}
		s := settings.Load()
		if s.Remote != "upstream" {
			t.Errorf("%s: the remote beside it is lost", c.models)
		}
		if m, _ := s.ModelFor("", "worker"); m.String() != c.want {
			t.Errorf("%s: worker %q, want %q", c.models, m, c.want)
		}
		_, bad := s.MachineModels()
		if len(bad) != len(c.says) {
			t.Errorf("%s: reported %q, want %q", c.models, bad, c.says)
		} else {
			for i, say := range c.says {
				if !strings.Contains(bad[i], say) {
					t.Errorf("%s: reported %q, want %q", c.models, bad[i], say)
				}
			}
		}
		// Another setting written: what was typed by hand is still there.
		got, err := settings.Update(func(cur *settings.Settings) { cur.Dispatch = "worker" })
		if err != nil {
			t.Fatal(err)
		}
		var before, after any
		if json.Unmarshal([]byte(c.models), &before) != nil || json.Unmarshal(settings.Load().Models, &after) != nil || !reflect.DeepEqual(before, after) {
			t.Errorf("%s: became %s", c.models, got.Models)
		}
	}
}

// Setting one entry leaves every other line of a hand-written file alone, takes
// the place of a line that did not count, and drops a second one for the kind.
func TestSetBoardModelKeepsTheOtherLines(t *testing.T) {
	root := boardWithModels(t, "# ours\nstrong opus\nworker x;rm # trial\nworker haiku\n")
	read := func() string {
		b, err := os.ReadFile(settings.BoardModelsPath(root))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if err := settings.SetBoardModel(root, "worker", settings.AgentModel{Model: "sonnet", Effort: "high"}); err != nil {
		t.Fatal(err)
	}
	if got, want := read(), "# ours\nstrong opus\nworker sonnet high # trial\n"; got != want {
		t.Errorf("set: %q, want %q", got, want)
	}
	if err := settings.SetBoardModel(root, "worker", settings.AgentModel{}); err != nil {
		t.Fatal(err)
	}
	if got, want := read(), "# ours\nstrong opus\n"; got != want {
		t.Errorf("removed: %q, want %q", got, want)
	}
	if err := settings.SetBoardModel(root, "cheap", settings.AgentModel{Model: "haiku"}); err != nil {
		t.Fatal(err)
	}
	if got, want := read(), "# ours\nstrong opus\ncheap haiku\n"; got != want {
		t.Errorf("added: %q, want %q", got, want)
	}
}

// Writers at the same moment, one per kind: every line arrives, and no lock
// file stays beside the tickets.
func TestSetBoardModelTwoWritersAtOnce(t *testing.T) {
	root := boardWithModels(t, "")
	var wg sync.WaitGroup
	for _, key := range settings.ModelKeys {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := settings.SetBoardModel(root, key, settings.AgentModel{Model: "sonnet"}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if m, bad := settings.BoardModels(root); len(m) != len(settings.ModelKeys) || len(bad) != 0 {
		t.Errorf("after four writers: %v %q", m, bad)
	}
	if _, err := os.Stat(settings.BoardModelsPath(root) + ".lock"); !os.IsNotExist(err) {
		t.Errorf("the lock file stays: %v", err)
	}
}

// Stepping one kind on this machine keeps what is written for the others, an
// entry nobody can read among them.
func TestSetMachineModelKeepsTheOthers(t *testing.T) {
	s := settings.Settings{Models: []byte(`{"cheap":{"model":"haiku","note":"trial"},"worker":3}`)}
	s.SetMachineModel("strong", settings.AgentModel{Model: "opus"})
	if got, want := string(s.Models), `{"cheap":{"model":"haiku","note":"trial"},"strong":{"model":"opus"},"worker":3}`; got != want {
		t.Errorf("set: %s, want %s", got, want)
	}
	one := settings.Settings{Models: []byte(`{"strong":"opus"}`)}
	one.SetMachineModel("strong", settings.AgentModel{})
	if one.Models != nil {
		t.Errorf("the last entry taken out leaves %s", one.Models)
	}
}

// A settings.json that does not load as a whole says so; one that is missing or
// empty is no problem.
func TestLoadProblem(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	t.Setenv("JAIRA_HOME", filepath.Dir(path))
	if why := settings.LoadProblem(); why != "" {
		t.Errorf("no file: %q", why)
	}
	for content, bad := range map[string]bool{
		"": false, " \n": false, `{"models":{"worker":"sonnet"}}`: false,
		`{"models":{"worker":"sonnet"},}`: true, `{"chat-model":5,"models":{"worker":"sonnet"}}`: true,
		`{"models":{"worker":"opus"},"Models":{"strong":"opus"}}`: true,
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if why := settings.LoadProblem(); (why != "") != bad {
			t.Errorf("%q: %q", content, why)
		}
	}
}
