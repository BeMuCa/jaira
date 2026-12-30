package cli

import (
	"os"
	"path/filepath"
	"regexp"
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
	if err := os.WriteFile(filepath.Join(os.Getenv("JAIRA_HOME"), "settings.json"), []byte(`{"models":{"cheap":"haiku hihg"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, _ = runCLI(t, dir, "validate"); !strings.Contains(out, `"hihg" is no effort`) {
		t.Errorf("validate does not name the bad entry of settings.json:\n%s", out)
	}
	if err := os.WriteFile(filepath.Join(os.Getenv("JAIRA_HOME"), "settings.json"), []byte(`{"models":{},}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, _ = runCLI(t, dir, "validate"); !strings.Contains(out, "no setting in it applies") {
		t.Errorf("validate does not name a settings.json that does not parse:\n%s", out)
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
	run("note", h, "worked: only after raising the timeout, on a slow line")
	run("note", h, "worked: review on Windows only, Linux still fails")
	run("note", h, "blocked without a reason (by jaira move)\nworked: review on opus (by jaira move)")
	const by = "sonnet-5-6 high"
	run("move", h, "--to", "in-progress", "--force", "--executed-by", by)
	for range 4 {
		run("move", h, "--to", "review", "--force", "--executed-by", "sonnet-5-6\nhigh")
		run("move", h, "--to", "in-progress", "--force")
	}
	body := jsonCLI(t, dir, "show", h)["body"].(string)
	if n := strings.Count(body, "worked: in-progress on "+by+" (by jaira move)\n"); n != 4 || strings.Count(body, "worked: ") != 7 {
		t.Errorf("want four notes of a move, all for in-progress:\n%s", body)
	}
	out, err := runCLI(t, dir, "show", h, "--brief")
	if err != nil || !strings.Contains(out, "critique: the finding") || strings.Contains(out, by) ||
		!strings.Contains(out, "only after raising") || !strings.Contains(out, "Linux still fails") || !strings.Contains(out, "without a reason") {
		t.Errorf("the brief does not carry the four notes and no move's: %v\n%s", err, out)
	}
}

// A ticket in a lane its board does not have moves with --executed-by as it
// does without: refused by the gate, or taken along by --force.
func TestMoveWithExecutedByOutOfALaneThatIsNotInstalled(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_DEFAULT_BOARD", filepath.Join(t.TempDir(), "none.md"))
	t.Setenv("JAIRA_HOME", t.TempDir())
	dir, h := newModeTicket(t)
	path := jsonCLI(t, dir, "show", h)["path"].(string)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	gone := regexp.MustCompile(`(?m)^status: .*$`).ReplaceAll(b, []byte("status: gone-lane"))
	if err := os.WriteFile(path, gone, 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, dir, "move", h, "--to", "in-progress", "--executed-by", "sonnet high"); err == nil {
		t.Errorf("the gate let it pass:\n%s", out)
	}
	if out, err := runCLI(t, dir, "move", h, "--to", "in-progress", "--executed-by", "sonnet high", "--force"); err != nil {
		t.Errorf("--force: %v\n%s", err, out)
	}
}

// A ticket's own model goes before the board's and the machine's for its
// worker and its cheap lanes; the strong lanes keep the board's. Anything that
// reads as no model is refused at every write and counts for nothing when it
// was written by hand.
func TestATicketNamesItsOwnModel(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_DEFAULT_BOARD", filepath.Join(t.TempDir(), "none.md"))
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	dir, h := newModeTicket(t)
	writeBoardModels(t, dir, "worker sonnet high\nstrong opus\ncheap sonnet\n")
	check := func(want, source string) {
		t.Helper()
		got := jsonCLI(t, dir, "show", h)
		have := strings.TrimSpace(got["worker_model"].(string) + " " + got["worker_effort"].(string))
		if src, _ := got["worker_model_source"].(string); have != want || !strings.Contains(src, source) {
			t.Errorf("show: worker starts on %q (%v), want %q from %s", have, got["worker_model_source"], want, source)
		}
		for lane, w := range map[string]string{"in-progress": want, "review": "opus"} {
			got := jsonCLI(t, dir, "show", h, "--for-lane", lane)
			m := strings.TrimSpace(got["model"].(string) + " " + got["effort"].(string))
			if lane == "in-progress" && source != "from the ticket" {
				w = "sonnet"
			}
			if m != w {
				t.Errorf("%s runs on %q, want %q", lane, m, w)
			}
		}
	}
	check("sonnet high", ".jaira/models")

	if out, err := runCLI(t, dir, "set", h, "model=  haiku   low "); err != nil {
		t.Fatalf("set model: %v\n%s", err, out)
	}
	check("haiku low", "from the ticket")
	if got := jsonCLI(t, dir, "show", h)["model"]; got != "haiku low" {
		t.Errorf("show --json: model = %v", got)
	}
	out, err := runCLI(t, dir, "show", h)
	if err != nil || !strings.Contains(out, "haiku low (from the ticket)") {
		t.Errorf("show does not name the ticket's model: %v\n%s", err, out)
	}
	made := createTicket(t, dir, "with a model", "--model", "claude-opus-5-5[1m]")
	if got := jsonCLI(t, dir, "show", made)["worker_model"]; got != "claude-opus-5-5[1m]" {
		t.Errorf("create --model: worker_model = %v", got)
	}

	for _, bad := range []string{"--dangerously-skip-permissions", "haiku;id", "$(id)", "a'b", "haiku huge", "haiku low x", "a\nb c"} {
		for _, args := range [][]string{
			{"set", h, "model=" + bad},
			{"create", "no", "--model=" + bad},
		} {
			if out, err := runCLI(t, dir, args...); err == nil || !strings.Contains(err.Error(), "is no model") {
				t.Errorf("%q: not refused: %v\n%s", args, err, out)
			}
		}
	}
	check("haiku low", "from the ticket")

	path := jsonCLI(t, dir, "show", h)["path"].(string)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	hand := regexp.MustCompile(`(?m)^model: .*$`).ReplaceAll(b, []byte(`model: "x;rm -rf ~"`))
	if err := os.WriteFile(path, hand, 0o644); err != nil {
		t.Fatal(err)
	}
	check("sonnet high", ".jaira/models")
	if got := jsonCLI(t, dir, "show", h)["model"]; got != "" {
		t.Errorf("show --json hands on a model no agent is started on: %v", got)
	}
	if out, _ := runCLI(t, dir, "validate"); !strings.Contains(out, "no agent is started on it") {
		t.Errorf("validate does not name the hand-written model:\n%s", out)
	}

	if out, err := runCLI(t, dir, "set", h, "model="); err != nil {
		t.Fatalf("clear: %v\n%s", err, out)
	}
	check("sonnet high", ".jaira/models")
}
