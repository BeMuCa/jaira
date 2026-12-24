package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeBoardModels(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".jaira", "models"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A lane's --for-lane payload names the model its tier runs on: none without a
// setting, the machine's settings.json, and before it the board's
// .jaira/models. The review stays on strong while the worker has a smaller one.
func TestForLaneCarriesTheTierModel(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_DEFAULT_BOARD", filepath.Join(t.TempDir(), "none.md"))
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	dir, h := newModeTicket(t)
	check := func(lane, model, effort, source string) {
		t.Helper()
		got := jsonCLI(t, dir, "show", h, "--for-lane", lane)
		if src, _ := got["model_source"].(string); got["model"] != model || got["effort"] != effort || !strings.Contains(src, source) {
			t.Errorf("%s: model=%v effort=%v (%v), want %q %q from %s", lane, got["model"], got["effort"], got["model_source"], model, effort, source)
		}
	}
	check("review", "", "", "nothing configured")
	check("in-progress", "", "", "nothing configured")

	if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(`{"models":{"strong":{"model":"opus","effort":"high"},"worker":{"model":"haiku"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	check("review", "opus", "high", "settings.json")
	check("in-progress", "haiku", "", "settings.json")

	writeBoardModels(t, dir, "worker sonnet high\n")
	check("review", "opus", "high", "settings.json")
	check("in-progress", "sonnet", "high", ".jaira/models")

	out, err := runCLI(t, dir, "show", h, "--for-lane", "review")
	if err != nil {
		t.Fatalf("show --for-lane review: %v\n%s", err, out)
	}
	if !strings.Contains(out, "tier: strong (opus high)") {
		t.Errorf("plain-text head does not name the model:\n%s", out)
	}
}

// roles list names all four entries and where each came from, and validate
// names a line of .jaira/models that does not count.
func TestRolesListAndValidateReadTheBoardModels(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_DEFAULT_BOARD", filepath.Join(t.TempDir(), "none.md"))
	t.Setenv("JAIRA_HOME", t.TempDir())
	dir, _ := newModeTicket(t)

	got := jsonCLI(t, dir, "roles", "list")
	for _, k := range []string{"orchestrator", "worker", "strong", "cheap"} {
		if got[k+"_model"] != "" || got[k+"_effort"] != "" || got[k+"_model_source"] != "nothing configured" {
			t.Errorf("%s without a setting: %v %v (%v)", k, got[k+"_model"], got[k+"_effort"], got[k+"_model_source"])
		}
	}
	writeBoardModels(t, dir, "worker sonnet high\nstrong x;rm\n")
	got = jsonCLI(t, dir, "roles", "list")
	if got["worker_model"] != "sonnet" || got["worker_effort"] != "high" || got["cheap_model"] != "sonnet" || got["strong_model"] != "" {
		t.Errorf("with .jaira/models: %v", got)
	}
	out, err := runCLI(t, dir, "roles", "list")
	if err != nil || !strings.Contains(out, "worker model: sonnet high (from .jaira/models, shared with the board)") {
		t.Errorf("roles list does not name the worker's model: %v\n%s", err, out)
	}
	out, _ = runCLI(t, dir, "validate") // the bare test ticket has errors of its own
	if !strings.Contains(out, `line 2: "x;rm" is no model name`) {
		t.Errorf("validate does not name the bad line:\n%s", out)
	}
}

// A move out of an agent's lane that says what worked it leaves a note; a move
// out of a lane without an agent step, or without saying, leaves none. The brief
// carries the newest notes about the work, never these.
func TestMoveNotesWhichModelWorkedTheLane(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_DEFAULT_BOARD", filepath.Join(t.TempDir(), "none.md"))
	t.Setenv("JAIRA_HOME", t.TempDir())
	dir, h := newModeTicket(t)
	run := func(args ...string) {
		t.Helper()
		if out, err := runCLI(t, dir, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	run("note", h, "critique: the finding")
	const by = "sonnet-5-6 high"
	run("move", h, "--to", "in-progress", "--force", "--executed-by", by)
	for range 4 {
		run("move", h, "--to", "review", "--force", "--executed-by", by)
		run("move", h, "--to", "in-progress", "--force")
	}
	body := jsonCLI(t, dir, "show", h)["body"].(string)
	if n := strings.Count(body, "worked: in-progress on "+by); n != 4 || strings.Count(body, "worked: ") != 4 {
		t.Errorf("want four notes, all for in-progress:\n%s", body)
	}
	out, err := runCLI(t, dir, "show", h, "--brief")
	if err != nil || !strings.Contains(out, "critique: the finding") || strings.Contains(out, "worked: ") {
		t.Errorf("the brief does not carry the finding alone: %v\n%s", err, out)
	}
}
