package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// lanesTestCatalogue isolates a test from the real user catalogue at
// ~/.jaira/lanes, the same way core/lane's own tests do.
func lanesTestCatalogue(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("JAIRA_LANES_DIR", dir)
	return dir
}

// runLanes drives the real 'lanes' command tree, the same path a user or
// agent invokes it through, and returns its combined stdout/stderr.
func runLanes(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	root := newRoot("test")
	var out strings.Builder
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(append([]string{"-C", dir, "lanes"}, args...))
	err := root.Execute()
	return out.String(), err
}

// TestLanesJSONIncludesPromptAndCreator asserts every lane in 'lanes --json'
// carries its prompt and creator, not only the fields the table already shows.
func TestLanesJSONIncludesPromptAndCreator(t *testing.T) {
	lanesTestCatalogue(t)
	dir := t.TempDir()

	out, err := runLanes(t, dir, "--json")
	if err != nil {
		t.Fatalf("lanes --json: %v\n%s", err, out)
	}
	var payload struct {
		Lanes []map[string]any `json:"lanes"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out)
	}
	if len(payload.Lanes) == 0 {
		t.Fatal("no lanes in json output")
	}

	found := false
	for _, l := range payload.Lanes {
		if _, ok := l["creator"]; !ok {
			t.Errorf("lane %v missing creator field", l["id"])
		}
		if _, ok := l["prompt"]; !ok {
			t.Errorf("lane %v missing prompt field", l["id"])
		}
		if l["id"] == "review" {
			found = true
			prompt, _ := l["prompt"].(string)
			if !strings.Contains(prompt, "Review this change") {
				t.Errorf("review prompt = %q, want it to contain the built-in prompt text", prompt)
			}
			if l["creator"] != "jaira" {
				t.Errorf("review creator = %v, want %q", l["creator"], "jaira")
			}
		}
	}
	if !found {
		t.Fatal("review lane not present in --json output")
	}
}

// TestLanesShowPrintsFullContract asserts 'lanes show <id>' carries the id,
// name, anchor, precedence, tier, creator, source and the full prompt body
// with no ticket in hand.
func TestLanesShowPrintsFullContract(t *testing.T) {
	lanesTestCatalogue(t)
	dir := t.TempDir()

	out, err := runLanes(t, dir, "show", "review")
	if err != nil {
		t.Fatalf("lanes show review: %v\n%s", err, out)
	}
	for _, want := range []string{
		"ID:          review",
		"Name:        Review",
		"Anchor:      human",
		"Merge rank:  50",
		"Tier:        strong",
		"Creator:     jaira",
		"Source:      built-in",
		"Review this change against its definition of done.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("lanes show review missing %q, got:\n%s", want, out)
		}
	}
}

// TestLanesShowSpeaksBothBackEdges asserts 'lanes show' says two back edges the
// way the generated agent note says them — "in-progress or human". A comma-joined
// list reads like a sequence (first back to in-progress, then to a person), which
// is not what two back edges mean, and two renderings of one fact would leave a
// reader working out that they are the same fact.
func TestLanesShowSpeaksBothBackEdges(t *testing.T) {
	cat := lanesTestCatalogue(t)
	if err := os.WriteFile(filepath.Join(cat, "critique.md"), []byte(`---
id: critique
name: Critique
after: in-progress
rejects-to: [in-progress, human]
description: Judges whether this is the right implementation.
---
`), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runLanes(t, t.TempDir(), "show", "critique")
	if err != nil {
		t.Fatalf("lanes show critique: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Rejects to:  in-progress or human") {
		t.Errorf("lanes show critique missing %q, got:\n%s", "Rejects to:  in-progress or human", out)
	}
}

// TestLanesTableLabelsRankNotPosition asserts the human table column header
// no longer claims the number is a display position (task 10): the value is
// a merge rank, and column order follows the after: anchor, not this field.
func TestLanesTableLabelsRankNotPosition(t *testing.T) {
	lanesTestCatalogue(t)
	out, err := runLanes(t, t.TempDir())
	if err != nil {
		t.Fatalf("lanes: %v\n%s", err, out)
	}
	if strings.Contains(out, "PREC") {
		t.Errorf("lanes table = %q, must not label the column PREC (a position claim)", out)
	}
	if !strings.Contains(out, "RANK") {
		t.Errorf("lanes table = %q, want a RANK column labelling the merge rank", out)
	}
}

// TestLanesShowUnknownExitsUsage asserts an id no lane claims exits 2 with a
// machine-readable reason, matching how 'move' already reports it.
func TestLanesShowUnknownExitsUsage(t *testing.T) {
	lanesTestCatalogue(t)
	dir := t.TempDir()

	_, err := runLanes(t, dir, "show", "nope")
	if err == nil {
		t.Fatal("expected an error for an unknown lane id")
	}
	var ce *codedError
	if !errors.As(err, &ce) {
		t.Fatalf("error is not a codedError: %v", err)
	}
	if ce.code != ExitUsage {
		t.Errorf("code = %d, want %d", ce.code, ExitUsage)
	}
	if ce.reason != "no_such_lane" {
		t.Errorf("reason = %q, want %q", ce.reason, "no_such_lane")
	}
}

// TestLanesShowJSONCarriesFullContract asserts 'lanes show <id> --json' is
// valid JSON carrying the same fields the human output shows.
func TestLanesShowJSONCarriesFullContract(t *testing.T) {
	lanesTestCatalogue(t)
	dir := t.TempDir()

	out, err := runLanes(t, dir, "show", "review", "--json")
	if err != nil {
		t.Fatalf("lanes show review --json: %v\n%s", err, out)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out)
	}
	for _, key := range []string{
		"id", "name", "after", "precedence", "model_tier",
		"input_requires", "output_produces", "creator", "source",
		"prompt", "description", "overrides",
	} {
		if _, ok := payload[key]; !ok {
			t.Errorf("lanes show --json missing field %q: %v", key, payload)
		}
	}
	if payload["id"] != "review" {
		t.Errorf("id = %v, want %q", payload["id"], "review")
	}
}

// TestLanesTypoFallsThroughToUsageError asserts an unrecognised subcommand
// name falls through to the parent's noArgs() check and exits 2, rather than
// being silently swallowed. This stays true across cobra upgrades only if it
// is asserted.
func TestLanesTypoFallsThroughToUsageError(t *testing.T) {
	lanesTestCatalogue(t)
	dir := t.TempDir()

	_, err := runLanes(t, dir, "typo")
	if err == nil {
		t.Fatal("expected 'jaira lanes typo' to fail")
	}
	var ce *codedError
	if !errors.As(err, &ce) {
		t.Fatalf("error is not a codedError: %v", err)
	}
	if ce.code != ExitUsage {
		t.Errorf("code = %d, want %d", ce.code, ExitUsage)
	}
}

// TestLanesPathNamesBothDirectoriesAndMarksActive asserts 'lanes path' prints
// the catalogue and project directories and marks whichever is authoritative
// under D-03, both outside a project and once one exists.
func TestLanesPathNamesBothDirectoriesAndMarksActive(t *testing.T) {
	catalogue := lanesTestCatalogue(t)

	// Outside any project: only the catalogue is in force.
	outside := t.TempDir()
	out, err := runLanes(t, outside, "path")
	if err != nil {
		t.Fatalf("lanes path (outside a project): %v\n%s", err, out)
	}
	if !strings.Contains(out, catalogue) || !strings.Contains(out, "(active)") {
		t.Errorf("lanes path outside a project = %q, want the catalogue marked active", out)
	}
	if !strings.Contains(out, "not in a project directory") {
		t.Errorf("lanes path outside a project = %q, want it to say there is no project", out)
	}

	jout, err := runLanes(t, outside, "path", "--json")
	if err != nil {
		t.Fatalf("lanes path --json (outside a project): %v\n%s", err, jout)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(jout), &payload); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, jout)
	}
	if payload["active"] != "catalogue" || payload["in_project"] != false {
		t.Errorf("lanes path --json outside a project = %v", payload)
	}

	// Inside a project with no lane directory of its own: still the catalogue.
	root := t.TempDir()
	s, err := ticket.At(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	out2, err := runLanes(t, root, "path")
	if err != nil {
		t.Fatalf("lanes path (empty project): %v\n%s", err, out2)
	}
	projDir := lane.ProjectLanesDir(root)
	if !strings.Contains(out2, projDir) {
		t.Errorf("lanes path (empty project) = %q, want it to name %q", out2, projDir)
	}
	catalogueLine, projectLine := pathLines(t, out2)
	if !strings.Contains(catalogueLine, "(active)") || strings.Contains(projectLine, "(active)") {
		t.Errorf("lanes path (empty project) = %q, want the catalogue marked active", out2)
	}

	// Once the project directory holds a lane file, it becomes authoritative.
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "todo.md"), []byte("---\nid: todo\nname: Todo\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out3, err := runLanes(t, root, "path")
	if err != nil {
		t.Fatalf("lanes path (active project): %v\n%s", err, out3)
	}
	catalogueLine3, projectLine3 := pathLines(t, out3)
	if strings.Contains(catalogueLine3, "(active)") || !strings.Contains(projectLine3, "(active)") {
		t.Errorf("lanes path (active project) = %q, want the project directory marked active", out3)
	}

	jout3, err := runLanes(t, root, "path", "--json")
	if err != nil {
		t.Fatalf("lanes path --json (active project): %v\n%s", err, jout3)
	}
	var payload3 map[string]any
	if err := json.Unmarshal([]byte(jout3), &payload3); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, jout3)
	}
	if payload3["active"] != "project" || payload3["in_project"] != true {
		t.Errorf("lanes path --json (active project) = %v", payload3)
	}
}

// lanesTestProject initialises a board at a fresh directory, isolated from
// the real ~/.jaira, for tests that exercise use/publish/adopt against a
// project rather than only the catalogue.
func lanesTestProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	s, err := ticket.At(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	return root
}

// TestLanesUseWritesToProjectDir asserts 'lanes use <id>' copies a catalogue
// lane, verbatim, into the board's own lane directory and onto the board — a
// board is its lane directory, so the file is the lane, and it takes the last
// column like 'lanes add'.
func TestLanesUseWritesToProjectDir(t *testing.T) {
	catalogue := lanesTestCatalogue(t)
	root := lanesTestProject(t)
	if err := os.WriteFile(filepath.Join(catalogue, "custom.md"), []byte(
		"---\nid: custom\nname: Custom\nafter: human\nprecedence: 41\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runLanes(t, root, "use", "custom")
	if err != nil {
		t.Fatalf("lanes use custom: %v\n%s", err, out)
	}
	dst := filepath.Join(lane.ProjectLanesDir(root), "custom.md")
	if _, statErr := os.Stat(dst); statErr != nil {
		t.Errorf("expected %s to exist: %v", dst, statErr)
	}
	if !strings.Contains(out, dst) {
		t.Errorf("lanes use output = %q, want it to name %s", out, dst)
	}
	if ids, _ := lane.LoadOrder(root); len(ids) == 0 || ids[len(ids)-1] != "custom" {
		t.Errorf("order file = %v, want custom appended as the last column", ids)
	}
}

// TestLanesUseRefusesThenOverwritesWithForce asserts 'use' of a lane the
// board already has — every shipped lane, on a fresh board — refuses without
// --force and overwrites with it.
func TestLanesUseRefusesThenOverwritesWithForce(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)

	_, err := runLanes(t, root, "use", "review")
	if err == nil {
		t.Fatal("expected 'use' of a lane already on the board to refuse")
	}
	var ce *codedError
	if !errors.As(err, &ce) {
		t.Fatalf("error is not a codedError: %v", err)
	}
	if ce.code != ExitValidation {
		t.Errorf("code = %d, want %d", ce.code, ExitValidation)
	}

	if _, err := runLanes(t, root, "use", "review", "--force"); err != nil {
		t.Fatalf("use --force: %v", err)
	}
}

// TestLanesUseJSONCarriesPath asserts --json reports the id and the path
// written, for an agent to consume without scraping a sentence.
func TestLanesUseJSONCarriesPath(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)

	out, err := runLanes(t, root, "use", "review", "--force", "--json")
	if err != nil {
		t.Fatalf("lanes use --json: %v\n%s", err, out)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out)
	}
	if payload["id"] != "review" {
		t.Errorf("id = %v, want %q", payload["id"], "review")
	}
	if payload["path"] != filepath.Join(lane.ProjectLanesDir(root), "review.md") {
		t.Errorf("path = %v", payload["path"])
	}
}

// TestLanesUseUnknownIsUsageError asserts an unrecognised id exits 2 rather
// than crashing.
func TestLanesUseUnknownIsUsageError(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)

	_, err := runLanes(t, root, "use", "nope")
	if err == nil {
		t.Fatal("expected an error for an unknown lane id")
	}
	var ce *codedError
	if !errors.As(err, &ce) {
		t.Fatalf("error is not a codedError: %v", err)
	}
	if ce.code != ExitUsage {
		t.Errorf("code = %d, want %d", ce.code, ExitUsage)
	}
}

// TestLanesPublishWritesUnderIdentitySlug asserts 'lanes publish <id>' writes
// into .jaira/shared/<slug>/, stamping the acting identity as creator — the
// same call the lane settings screen's 'p' key makes.
func TestLanesPublishWritesUnderIdentitySlug(t *testing.T) {
	t.Setenv("JAIRA_USER", "Alex Doe")
	catalogue := lanesTestCatalogue(t)
	root := lanesTestProject(t)
	// A custom lane with no creator: line, since the built-in lanes default to
	// creator "jaira" (see parse()) and would never show the stamp.
	if err := os.WriteFile(filepath.Join(catalogue, "custom.md"), []byte(
		"---\nid: custom\nname: Custom\nafter: human\nprecedence: 41\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// publish hands a board lane to teammates, so the catalogue lane goes onto
	// the board first — the catalogue is an offer, not part of the board.
	if out, err := runLanes(t, root, "add", "custom"); err != nil {
		t.Fatalf("lanes add custom: %v\n%s", err, out)
	}
	out, err := runLanes(t, root, "publish", "custom")
	if err != nil {
		t.Fatalf("lanes publish custom: %v\n%s", err, out)
	}
	dst := filepath.Join(root, ".jaira", "shared", "alex-doe", "custom.md")
	got, statErr := os.ReadFile(dst)
	if statErr != nil {
		t.Fatalf("expected %s to exist: %v", dst, statErr)
	}
	if !strings.Contains(string(got), "creator: alex-doe") {
		t.Errorf("published file missing a stamped creator, got:\n%s", got)
	}
}

// TestLanesPublishRefusesWithoutForce mirrors the 'use' overwrite refusal.
func TestLanesPublishRefusesWithoutForce(t *testing.T) {
	t.Setenv("JAIRA_USER", "alex")
	lanesTestCatalogue(t)
	root := lanesTestProject(t)

	if _, err := runLanes(t, root, "publish", "review"); err != nil {
		t.Fatalf("first publish: %v", err)
	}
	_, err := runLanes(t, root, "publish", "review")
	if err == nil {
		t.Fatal("expected a second 'publish' of the same lane to refuse")
	}
	if _, err := runLanes(t, root, "publish", "review", "--force"); err != nil {
		t.Fatalf("publish --force: %v", err)
	}
}

// TestLanesAdoptCopiesSharedLaneIntoCatalogue asserts 'lanes adopt <path>'
// takes the path 'lanes shared' prints and copies it into the catalogue.
func TestLanesAdoptCopiesSharedLaneIntoCatalogue(t *testing.T) {
	catalogue := lanesTestCatalogue(t)
	root := lanesTestProject(t)
	sharedDir := filepath.Join(root, ".jaira", "shared", "sam")
	if err := os.MkdirAll(sharedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(sharedDir, "hitl.md")
	if err := os.WriteFile(src, []byte(
		"---\nid: hitl\nname: HITL\nafter: human\nprecedence: 41\ncreator: sam\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runLanes(t, root, "adopt", src)
	if err != nil {
		t.Fatalf("lanes adopt: %v\n%s", err, out)
	}
	dst := filepath.Join(catalogue, "hitl.md")
	if _, statErr := os.Stat(dst); statErr != nil {
		t.Errorf("expected %s to exist: %v", dst, statErr)
	}
}

// TestLanesAdoptRefusesThenOverwritesWithForce mirrors the collision handling
// the lane settings screen gives, minus the two-press confirmation (the CLI
// has --force instead).
func TestLanesAdoptRefusesThenOverwritesWithForce(t *testing.T) {
	catalogue := lanesTestCatalogue(t)
	root := lanesTestProject(t)
	if err := os.WriteFile(filepath.Join(catalogue, "hitl.md"), []byte(
		"---\nid: hitl\nname: Existing\nafter: human\nprecedence: 41\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sharedDir := filepath.Join(root, ".jaira", "shared", "sam")
	if err := os.MkdirAll(sharedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(sharedDir, "hitl.md")
	if err := os.WriteFile(src, []byte(
		"---\nid: hitl\nname: Sam's HITL\nafter: human\nprecedence: 41\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := runLanes(t, root, "adopt", src)
	if err == nil {
		t.Fatal("expected adopt to refuse an existing catalogue id without --force")
	}
	var ce *codedError
	if !errors.As(err, &ce) {
		t.Fatalf("error is not a codedError: %v", err)
	}
	if ce.code != ExitValidation {
		t.Errorf("code = %d, want %d", ce.code, ExitValidation)
	}

	if _, err := runLanes(t, root, "adopt", src, "--force"); err != nil {
		t.Fatalf("adopt --force: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(catalogue, "hitl.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "Sam's HITL") {
		t.Errorf("adopt --force did not overwrite the catalogue file, got:\n%s", got)
	}
}

// TestLanesAdoptUnknownPathIsErrorNotCrash asserts a path that does not exist
// fails cleanly.
func TestLanesAdoptUnknownPathIsErrorNotCrash(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)
	_, err := runLanes(t, root, "adopt", filepath.Join(root, "nope.md"))
	if err == nil {
		t.Fatal("expected an error for a nonexistent path")
	}
}

// TestLanesDefaultPrintsBuiltinsWhenAbsent asserts reading an absent default
// board prints the built-in state rather than failing.
func TestLanesDefaultPrintsBuiltinsWhenAbsent(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_DEFAULT_BOARD", filepath.Join(t.TempDir(), "default-board.md"))

	out, err := runLanes(t, t.TempDir(), "default")
	if err != nil {
		t.Fatalf("lanes default: %v\n%s", err, out)
	}
	if !strings.Contains(out, "backlog") {
		t.Errorf("lanes default = %q, want it to list the built-in lanes", out)
	}

	jout, err := runLanes(t, t.TempDir(), "default", "--json")
	if err != nil {
		t.Fatalf("lanes default --json: %v\n%s", err, jout)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(jout), &payload); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, jout)
	}
	if payload["using_builtins"] != true {
		t.Errorf("using_builtins = %v, want true", payload["using_builtins"])
	}
}

// TestLanesDefaultRoundTrips asserts writing then reading the default board
// carries the selection back.
func TestLanesDefaultRoundTrips(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_DEFAULT_BOARD", filepath.Join(t.TempDir(), "default-board.md"))
	dir := t.TempDir()

	out, err := runLanes(t, dir, "default", "--lanes", "backlog,todo", "--options", "brainstorm")
	if err != nil {
		t.Fatalf("lanes default --lanes: %v\n%s", err, out)
	}

	jout, err := runLanes(t, dir, "default", "--json")
	if err != nil {
		t.Fatalf("lanes default --json: %v\n%s", err, jout)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(jout), &payload); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, jout)
	}
	if payload["using_builtins"] != false {
		t.Errorf("using_builtins = %v, want false after setting --lanes", payload["using_builtins"])
	}
	lanesGot, _ := payload["lanes"].([]any)
	if len(lanesGot) != 2 || lanesGot[0] != "backlog" || lanesGot[1] != "todo" {
		t.Errorf("lanes = %v, want [backlog todo]", lanesGot)
	}
	optsGot, _ := payload["options"].([]any)
	if len(optsGot) != 1 || optsGot[0] != "brainstorm" {
		t.Errorf("options = %v, want [brainstorm]", optsGot)
	}
}

// TestLanesDefaultRefusesUnknownLane asserts an id nothing installed claims
// is refused rather than written.
func TestLanesDefaultRefusesUnknownLane(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_DEFAULT_BOARD", filepath.Join(t.TempDir(), "default-board.md"))

	_, err := runLanes(t, t.TempDir(), "default", "--lanes", "nosuchlane")
	if err == nil {
		t.Fatal("expected an error for an unknown lane id")
	}
	var ce *codedError
	if !errors.As(err, &ce) {
		t.Fatalf("error is not a codedError: %v", err)
	}
	if ce.code != ExitUsage {
		t.Errorf("code = %d, want %d", ce.code, ExitUsage)
	}
}

// TestLanesDefaultRefusesUnknownOption asserts an option name nothing
// installed requires is refused rather than written.
func TestLanesDefaultRefusesUnknownOption(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_DEFAULT_BOARD", filepath.Join(t.TempDir(), "default-board.md"))

	_, err := runLanes(t, t.TempDir(), "default", "--options", "nosuchoption")
	if err == nil {
		t.Fatal("expected an error for an unknown option name")
	}
	var ce *codedError
	if !errors.As(err, &ce) {
		t.Fatalf("error is not a codedError: %v", err)
	}
	if ce.code != ExitUsage {
		t.Errorf("code = %d, want %d", ce.code, ExitUsage)
	}
}

// TestLanesDefaultClearRemovesFile asserts --clear removes a written default
// board and is idempotent when there is nothing to remove.
func TestLanesDefaultClearRemovesFile(t *testing.T) {
	lanesTestCatalogue(t)
	board := filepath.Join(t.TempDir(), "default-board.md")
	t.Setenv("JAIRA_DEFAULT_BOARD", board)

	if _, err := runLanes(t, t.TempDir(), "default", "--lanes", "backlog"); err != nil {
		t.Fatalf("lanes default --lanes: %v", err)
	}
	if _, err := os.Stat(board); err != nil {
		t.Fatalf("setup: expected %s to exist: %v", board, err)
	}

	if _, err := runLanes(t, t.TempDir(), "default", "--clear"); err != nil {
		t.Fatalf("lanes default --clear: %v", err)
	}
	if _, err := os.Stat(board); !os.IsNotExist(err) {
		t.Errorf("expected %s to be removed, stat err = %v", board, err)
	}

	// Idempotent: clearing an already-absent default board is a no-op
	// success, not an error, matching the concurrency-safe-retry convention.
	if _, err := runLanes(t, t.TempDir(), "default", "--clear"); err != nil {
		t.Fatalf("lanes default --clear (already absent): %v", err)
	}
}

// pathLines splits 'lanes path' human output into its Catalogue and Project
// lines.
func pathLines(t *testing.T, out string) (catalogueLine, projectLine string) {
	t.Helper()
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "Catalogue:"):
			catalogueLine = line
		case strings.HasPrefix(line, "Project:"):
			projectLine = line
		}
	}
	return catalogueLine, projectLine
}

// TestLanesTemplateParses asserts 'lanes template' prints a lane file the
// loader accepts without complaint, so the template cannot rot away from the
// parser it feeds.
func TestLanesTemplateParses(t *testing.T) {
	catalogue := lanesTestCatalogue(t)
	dir := t.TempDir()

	out, err := runLanes(t, dir, "template")
	if err != nil {
		t.Fatalf("lanes template: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(catalogue, "from-template.md"), []byte(out), 0o644); err != nil {
		t.Fatal(err)
	}

	set, err := lane.Load("")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set.Get("my-lane"); !ok {
		t.Fatalf("template's own id %q did not load: ids=%v warnings=%v", "my-lane", set.IDs(), set.Warnings)
	}
	for _, w := range set.Warnings {
		if strings.Contains(w, "from-template.md") {
			t.Errorf("template produced a load warning: %s", w)
		}
	}
}

// TestLanesPathNamesDefaultBoard asserts 'lanes path' names the default
// board file in both output modes, in and out of a project — task 3 only
// required the two directories.
func TestLanesPathNamesDefaultBoard(t *testing.T) {
	lanesTestCatalogue(t)
	board := filepath.Join(t.TempDir(), "default-board.md")
	t.Setenv("JAIRA_DEFAULT_BOARD", board)

	outside := t.TempDir()
	out, err := runLanes(t, outside, "path")
	if err != nil {
		t.Fatalf("lanes path: %v\n%s", err, out)
	}
	if !strings.Contains(out, board) {
		t.Errorf("lanes path outside a project = %q, want it to name the default board file", out)
	}
	if !strings.Contains(out, "not written yet") {
		t.Errorf("lanes path = %q, want it to say the default board has not been written", out)
	}

	jout, err := runLanes(t, outside, "path", "--json")
	if err != nil {
		t.Fatalf("lanes path --json: %v\n%s", err, jout)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(jout), &payload); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, jout)
	}
	if payload["default_board"] != board {
		t.Errorf("lanes path --json default_board = %v, want %q", payload["default_board"], board)
	}
	if payload["default_board_exists"] != false {
		t.Errorf("lanes path --json default_board_exists = %v, want false", payload["default_board_exists"])
	}

	if err := os.WriteFile(board, []byte("---\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	jout2, err := runLanes(t, outside, "path", "--json")
	if err != nil {
		t.Fatalf("lanes path --json (board exists): %v\n%s", err, jout2)
	}
	var payload2 map[string]any
	if err := json.Unmarshal([]byte(jout2), &payload2); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, jout2)
	}
	if payload2["default_board_exists"] != true {
		t.Errorf("lanes path --json default_board_exists = %v, want true once written", payload2["default_board_exists"])
	}
}

// TestLanesTemplateBoardParses asserts 'lanes template --board' prints a
// file LoadDefaultBoard accepts.
func TestLanesTemplateBoardParses(t *testing.T) {
	lanesTestCatalogue(t)
	board := filepath.Join(t.TempDir(), "default-board.md")
	t.Setenv("JAIRA_DEFAULT_BOARD", board)

	out, err := runLanes(t, t.TempDir(), "template", "--board")
	if err != nil {
		t.Fatalf("lanes template --board: %v\n%s", err, out)
	}
	if err := os.WriteFile(board, []byte(out), 0o644); err != nil {
		t.Fatal(err)
	}
	db, err := lane.LoadDefaultBoard()
	if err != nil {
		t.Fatal(err)
	}
	if len(db.Warnings) != 0 {
		t.Errorf("template --board output produced warnings: %v", db.Warnings)
	}
	if len(db.Lanes) == 0 {
		t.Errorf("expected the template to name at least one lane, got none")
	}
}

// TestLanesWarnsOnBadDefaultBoardLaneAndOption asserts a default board naming
// an uninstalled lane and an unclaimed option are both warned about, on
// stderr in human mode and in the warnings array under --json, and the
// command still exits 0.
func TestLanesWarnsOnBadDefaultBoardLaneAndOption(t *testing.T) {
	lanesTestCatalogue(t)
	board := filepath.Join(t.TempDir(), "default-board.md")
	if err := os.WriteFile(board, []byte("---\nlanes: [backlog, nosuchlane]\noptions: [nosuchoption]\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JAIRA_DEFAULT_BOARD", board)

	// The warning line goes straight to os.Stderr (see captureStdio), not
	// through the cobra command's own writers, so it has to be captured at
	// the file-descriptor level rather than via runLanes' buffer.
	dir := t.TempDir()
	var out string
	var err error
	_, stderr := captureStdio(t, func() {
		out, err = runLanes(t, dir)
	})
	if err != nil {
		t.Fatalf("lanes must exit 0 even with a bad default board: %v\n%s", err, out)
	}
	if !strings.Contains(stderr, "nosuchlane") {
		t.Errorf("lanes stderr = %q, want a warning naming nosuchlane", stderr)
	}
	if !strings.Contains(stderr, "nosuchoption") {
		t.Errorf("lanes stderr = %q, want a warning naming nosuchoption", stderr)
	}

	jout, err := runLanes(t, t.TempDir(), "--json")
	if err != nil {
		t.Fatalf("lanes --json must exit 0 even with a bad default board: %v\n%s", err, jout)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(jout), &payload); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, jout)
	}
	warnings, _ := payload["warnings"].([]any)
	found := map[string]bool{}
	for _, w := range warnings {
		s, _ := w.(string)
		if strings.Contains(s, "nosuchlane") {
			found["lane"] = true
		}
		if strings.Contains(s, "nosuchoption") {
			found["option"] = true
		}
	}
	if !found["lane"] || !found["option"] {
		t.Errorf("lanes --json warnings = %v, want both the lane and option warnings", warnings)
	}
}

// TestLanesSharedListsPublishedLanes covers the CLI half of criterion 8: an
// agent has no way to press the TUI's adopt key, so 'lanes shared' is the
// read path.
func TestLanesSharedListsPublishedLanes(t *testing.T) {
	lanesTestCatalogue(t)
	root := t.TempDir()
	s, err := ticket.At(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	sharedDir := filepath.Join(root, ".jaira", "shared", "sam")
	if err := os.MkdirAll(sharedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sharedDir, "hitl.md"), []byte(
		"---\nid: hitl\nname: HITL\nafter: human\nprecedence: 41\ncreator: sam\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runLanes(t, root, "shared")
	if err != nil {
		t.Fatalf("lanes shared: %v\n%s", err, out)
	}
	if !strings.Contains(out, "hitl") || !strings.Contains(out, "sam") {
		t.Errorf("lanes shared = %q, want it to name the lane, folder and creator", out)
	}

	jout, err := runLanes(t, root, "shared", "--json")
	if err != nil {
		t.Fatalf("lanes shared --json: %v\n%s", err, jout)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(jout), &payload); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, jout)
	}
	arr, ok := payload["shared"].([]any)
	if !ok || len(arr) != 1 {
		t.Fatalf("lanes shared --json = %v, want exactly one shared lane", payload)
	}
	entry := arr[0].(map[string]any)
	if entry["id"] != "hitl" || entry["folder"] != "sam" || entry["creator"] != "sam" {
		t.Errorf("lanes shared --json entry = %v", entry)
	}
}

// TestLanesSharedOutsideProjectSaysSo asserts the command does not crash or
// misreport when there is no project to look inside.
func TestLanesSharedOutsideProjectSaysSo(t *testing.T) {
	lanesTestCatalogue(t)
	out, err := runLanes(t, t.TempDir(), "shared")
	if err != nil {
		t.Fatalf("lanes shared (outside a project): %v\n%s", err, out)
	}
	if !strings.Contains(out, "not in a project directory") {
		t.Errorf("lanes shared outside a project = %q, want it to say there is no project", out)
	}
}

// TestLanesRemoveMaterialisesWorkingSetOnFirstChange is the failure mode
// D-03 exists to prevent, run against the real CLI: a project with no lane
// directory of its own must never end up dropping every other lane because
// one lane was removed from it. 'remove', not 'add', is the operation that
// can actually exercise this against a fresh project: before any project
// lane directory exists, every built-in and catalogue lane is already
// showing (D-03's fallback), so nothing is ever "addable" until something
// has first been removed.
func TestLanesRemoveMaterialisesWorkingSetOnFirstChange(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)

	if lane.ProjectLanesActive(root) {
		t.Fatalf("precondition: project must start with no lane directory")
	}
	before, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	out, err := runLanes(t, root, "remove", "blocked")
	if err != nil {
		t.Fatalf("lanes remove blocked: %v\n%s", err, out)
	}

	if !lane.ProjectLanesActive(root) {
		t.Fatal("removing a lane from a project with no lane directory must materialise one")
	}
	after, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range before.Lanes {
		if l.ID == "blocked" {
			continue
		}
		if _, ok := after.Get(l.ID); !ok {
			t.Errorf("lane %q present before 'remove' is missing after it: %v", l.ID, after.IDs())
		}
	}
	if _, ok := after.Get("blocked"); ok {
		t.Error("removed lane is still present after materialising")
	}
}

// TestLanesAddAfterRemoveLandsAfterItsAnchor asserts a lane made addable by a
// prior removal comes back in via 'add' where its after: field points, not
// wherever the order happens to end. 'blocked' lands last here because its
// anchor is 'done' and 'done' is the final lane — the same placement appending
// would have produced, for a different reason. Asserting the position is still
// the point: were the anchor ignored, the anchor-less fallback would park
// 'blocked' before the terminal lane, which is 'done', and it would no longer
// be last.
func TestLanesAddAfterRemoveLandsAfterItsAnchor(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)
	if out, err := runLanes(t, root, "remove", "blocked"); err != nil {
		t.Fatalf("lanes remove blocked: %v\n%s", err, out)
	}

	out, err := runLanes(t, root, "add", "blocked")
	if err != nil {
		t.Fatalf("lanes add blocked: %v\n%s", err, out)
	}
	set, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	ids := set.IDs()
	if len(ids) == 0 || ids[len(ids)-1] != "blocked" {
		t.Errorf("re-added lane did not land after its anchor 'done': %v", ids)
	}
}

// TestLanesAddRefusesAlreadyPresent asserts adding a lane already part of
// this project is refused rather than silently re-exported.
func TestLanesAddRefusesAlreadyPresent(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)
	out, err := runLanes(t, root, "add", "backlog")
	if err == nil {
		t.Fatalf("expected 'add' of an already-present lane to fail; got %s", out)
	}
}

// TestLanesRemoveTakesLaneOutOfProjectOnly asserts 'remove' drops a lane from
// this project's order without touching the catalogue.
func TestLanesRemoveTakesLaneOutOfProjectOnly(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)

	out, err := runLanes(t, root, "remove", "blocked")
	if err != nil {
		t.Fatalf("lanes remove blocked: %v\n%s", err, out)
	}
	set, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set.Get("blocked"); ok {
		t.Errorf("removed lane still present: %v", set.IDs())
	}
	// The catalogue's / built-in's own copy is untouched.
	builtins, err := lane.Builtins()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, l := range builtins {
		if l.ID == "blocked" {
			found = true
		}
	}
	if !found {
		t.Error("'remove' must not delete the lane from the catalogue/built-ins")
	}
}

// TestLanesRemoveDropsALaneHeldByAnotherFileName: the lane file is found by
// the id inside it, so the lane does not come back on the next command.
func TestLanesRemoveDropsALaneHeldByAnotherFileName(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)
	if _, err := lane.Load(root); err != nil {
		t.Fatal(err)
	}
	dir := lane.ProjectLanesDir(root)
	if err := os.Rename(filepath.Join(dir, "blocked.md"), filepath.Join(dir, "my.md")); err != nil {
		t.Fatal(err)
	}
	if out, err := runLanes(t, root, "remove", "blocked"); err != nil {
		t.Fatalf("remove: %v\n%s", err, out)
	}
	set, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set.Get("blocked"); ok {
		t.Error("blocked is back on the board")
	}
}

// TestLanesRemoveRefusesWhenTicketPresentNamingIt asserts a lane holding a
// ticket cannot be removed, and the refusal names the ticket.
func TestLanesRemoveRefusesWhenTicketPresentNamingIt(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)
	s, err := ticket.At(root)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Create(map[string]string{
		ticket.FieldID:     ticket.NewID(time.Now()),
		ticket.FieldTitle:  "in blocked",
		ticket.FieldStatus: "blocked",
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}

	out, err := runLanes(t, root, "remove", "blocked")
	if err == nil {
		t.Fatalf("expected removing an occupied lane to fail; got %s", out)
	}
	if !strings.Contains(err.Error(), ticket.Handle(tk.ID)) {
		t.Errorf("refusal %q does not name the occupying ticket %s", err.Error(), ticket.Handle(tk.ID))
	}
	// The lane must still be part of the project after the refusal.
	set, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set.Get("blocked"); !ok {
		t.Error("a refused removal must leave the lane in place")
	}
}

// TestLanesMoveWritesOrderFile asserts 'move --left'/'--right' swap the
// named lane with its neighbour and persist it to the order file.
func TestLanesMoveWritesOrderFile(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)
	before, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	// Move the second lane one step left; it should swap with the first.
	target := before.IDs()[1]
	firstBefore := before.IDs()[0]

	out, err := runLanes(t, root, "move", target, "--left")
	if err != nil {
		t.Fatalf("lanes move --left: %v\n%s", err, out)
	}

	after, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if after.IDs()[0] != target || after.IDs()[1] != firstBefore {
		t.Fatalf("after move --left, IDs = %v, want %s first and %s second", after.IDs(), target, firstBefore)
	}

	ids, err := lane.LoadOrder(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) == 0 {
		t.Fatal("lanes move did not write an order file")
	}
}

// TestLanesMoveRequiresExactlyOneDirection asserts the command refuses when
// neither or both of --left/--right are given.
func TestLanesMoveRequiresExactlyOneDirection(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)
	if out, err := runLanes(t, root, "move", "backlog"); err == nil {
		t.Fatalf("expected 'move' with neither direction to fail; got %s", out)
	}
	if out, err := runLanes(t, root, "move", "backlog", "--left", "--right"); err == nil {
		t.Fatalf("expected 'move' with both directions to fail; got %s", out)
	}
}

// 'lanes use --force' exists to refresh a project's copy of a lane after an
// upgrade changed the built-in. It used to resolve the id through the project's
// own lane set, where the stale copy shadows the built-in — so it copied the
// stale file onto itself and reported success. The id must resolve through the
// catalogue instead.
func TestLanesUseForceRefreshesAStaleProjectCopy(t *testing.T) {
	lanesTestCatalogue(t)
	dir := lanesTestProject(t)

	// A project copy of the implementing lane from before the commits
	// contract: same id, older output-produces.
	projDir := filepath.Join(dir, ".jaira", "lanes")
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatal(err)
	}
	stale := `---
id: in-progress
name: Implementing
after: pre-process
precedence: 30
agentic: true
model-tier: cheap
input-requires: [goal, definition-of-done, context, plan]
output-produces: [outcome-what, outcome-why, outcome-resolves]
description: Carrying out the plan.
---
# Prompt

Old copy.
`
	path := filepath.Join(projDir, "in-progress.md")
	if err := os.WriteFile(path, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}

	if out, err := runLanes(t, dir, "use", "in-progress", "--force"); err != nil {
		t.Fatalf("lanes use --force: %v\n%s", err, out)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "commits") {
		t.Errorf("the project copy was not refreshed from the built-in; output-produces still lacks commits:\n%s", b)
	}
}

// Without --force the same call must keep refusing, so a refresh is always a
// deliberate act — the board's copy may carry local edits.
func TestLanesUseStillRefusesToOverwriteWithoutForce(t *testing.T) {
	lanesTestCatalogue(t)
	dir := lanesTestProject(t)

	if _, err := runLanes(t, dir, "use", "in-progress"); err == nil {
		t.Error("use without --force overwrote the board's copy")
	}
}

// TestLanesAddInstallsTheReviewLoopWithoutNetwork is DoD 3: critique, optimize
// and testing travel inside the binary, so getting the review loop onto a
// board must not touch GitHub at all. JAIRA_MARKET_API points at a port
// nothing listens on — any call to the catalogue would fail there — and
// 'lanes add' still installs all three, in the order that puts them between
// in-progress and human, where their after: field says they belong.
func TestLanesAddInstallsTheReviewLoopWithoutNetwork(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_MARKET_API", "http://127.0.0.1:1/contents/lanes")
	root := lanesTestProject(t)

	for _, id := range []string{"critique", "optimize", "testing"} {
		if out, err := runLanes(t, root, "add", id); err != nil {
			t.Fatalf("lanes add %s with no network: %v\n%s", id, err, out)
		}
	}

	set, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"critique", "optimize", "testing"} {
		if _, ok := set.Get(id); !ok {
			t.Fatalf("lane %q did not reach the board: %v", id, set.IDs())
		}
	}
	if got := set.Index("critique"); got != set.Index("in-progress")+1 {
		t.Errorf("critique must sit right after in-progress: %v", set.IDs())
	}
	if set.Index("critique") >= set.Index("optimize") ||
		set.Index("optimize") >= set.Index("testing") ||
		set.Index("testing") >= set.Index("human") {
		t.Errorf("the loop must run critique, optimize, testing and then human: %v", set.IDs())
	}
	// And the loop is a loop: each of the three sends work back to in-progress.
	for _, id := range []string{"critique", "optimize", "testing"} {
		l, _ := set.Get(id)
		if len(l.RejectsTo) == 0 || l.RejectsTo[0] != "in-progress" {
			t.Errorf("lane %q must send work back to in-progress, got %v", id, l.RejectsTo)
		}
	}
}

// TestLanesNamesTheShippedLanesThisBoardLacks is DoD 2: a board set up by
// 'jaira init' must learn the review loop exists without anyone knowing the
// catalogue. The table lists what is installed; this foot lists what the
// binary carries and this board does not, with the line that installs it.
// The market API points nowhere, because the answer comes out of the binary.
func TestLanesNamesTheShippedLanesThisBoardLacks(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_MARKET_API", "http://127.0.0.1:1/contents/lanes")
	root := lanesTestProject(t)

	out, err := runLanes(t, root)
	if err != nil {
		t.Fatalf("lanes: %v\n%s", err, out)
	}
	for _, want := range []string{"critique", "optimize", "testing", "jaira lanes add"} {
		if !strings.Contains(out, want) {
			t.Errorf("'jaira lanes' does not mention %q:\n%s", want, out)
		}
	}
}

// TestLanesJSONCarriesAvailable asserts the same answer reaches an agent:
// the foot is prose, and a session reading --json must not have to parse it.
func TestLanesJSONCarriesAvailable(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_MARKET_API", "http://127.0.0.1:1/contents/lanes")
	root := lanesTestProject(t)

	out, err := runLanes(t, root, "--json")
	if err != nil {
		t.Fatalf("lanes --json: %v\n%s", err, out)
	}
	var got struct {
		Available []struct {
			ID          string `json:"id"`
			Description string `json:"description"`
			Add         string `json:"add"`
		} `json:"available"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("lanes --json is not JSON: %v\n%s", err, out)
	}
	byID := map[string]string{}
	for _, a := range got.Available {
		if a.Description == "" {
			t.Errorf("available lane %q carries no description; it is what says whether to add it", a.ID)
		}
		byID[a.ID] = a.Add
	}
	for _, id := range []string{"critique", "optimize", "testing"} {
		if byID[id] != "jaira lanes add "+id {
			t.Errorf("available[%s].add = %q, want the command that installs it", id, byID[id])
		}
	}
}

// TestLanesSaysNothingWhenTheBoardHasEverything asserts the foot is silent
// once there is nothing to offer. A permanent advertisement under every
// listing is noise, and noise under a command people run constantly is read
// as "jaira always prints this", which is how the one time it matters gets
// missed.
func TestLanesSaysNothingWhenTheBoardHasEverything(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_MARKET_API", "http://127.0.0.1:1/contents/lanes")
	root := lanesTestProject(t)
	for _, id := range []string{"critique", "optimize", "testing"} {
		if out, err := runLanes(t, root, "add", id); err != nil {
			t.Fatalf("lanes add %s: %v\n%s", id, err, out)
		}
	}

	out, err := runLanes(t, root)
	if err != nil {
		t.Fatalf("lanes: %v\n%s", err, out)
	}
	if strings.Contains(out, "not on this board") {
		t.Errorf("the foot must be silent when nothing is missing:\n%s", out)
	}

	jsonOut, err := runLanes(t, root, "--json")
	if err != nil {
		t.Fatalf("lanes --json: %v\n%s", err, jsonOut)
	}
	var got struct {
		Available []map[string]any `json:"available"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Available) != 0 {
		t.Errorf("available = %v, want empty when the board has every shipped lane", got.Available)
	}
}

// TestLanesAddFollowsTheChainPastARemovedAnchor covers the path the loop test
// cannot: a board whose in-progress lane is gone, so critique's after: names a
// lane that is not there. Appending would put the review loop behind done and
// blocked, where no ticket ever reaches it — the lane would be installed and
// unreachable, which is the failure DoD 3 is about. The chain answers it
// instead: in-progress is still in the offer and names pre-process, which this
// board has, so critique lands there — in the flow, and with nothing assumed,
// so nothing to warn about.
func TestLanesAddFollowsTheChainPastARemovedAnchor(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_MARKET_API", "http://127.0.0.1:1/contents/lanes")
	root := lanesTestProject(t)

	if out, err := runLanes(t, root, "remove", "in-progress"); err != nil {
		t.Fatalf("lanes remove in-progress: %v\n%s", err, out)
	}
	out, err := runLanes(t, root, "add", "critique")
	if err != nil {
		t.Fatalf("lanes add critique: %v\n%s", err, out)
	}
	if strings.Contains(out, "terminal") {
		t.Errorf("the chain resolved, so nothing was assumed and nothing is warned:\n%s", out)
	}

	set, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set.Get("critique"); !ok {
		t.Fatalf("critique did not reach the board: %v", set.IDs())
	}
	if set.Index("critique") != set.Index("pre-process")+1 {
		t.Errorf("critique must follow its chain to pre-process: %v", set.IDs())
	}
	if set.Index("critique") >= set.Index("done") || set.Index("critique") >= set.Index("blocked") {
		t.Errorf("critique must stay before the terminal lanes: %v", set.IDs())
	}
}

// TestLanesAddWithAnAnchorNowhereStaysBeforeTheTerminalLane is the end of that
// chain: an after: naming a lane neither the board nor the offer has. Nothing
// can resolve it, so the placement is the one order() makes for the same case
// — before the terminal lane — and it says so, because where the lane landed
// is then an assumption and not the file's instruction.
func TestLanesAddWithAnAnchorNowhereStaysBeforeTheTerminalLane(t *testing.T) {
	cat := lanesTestCatalogue(t)
	t.Setenv("JAIRA_MARKET_API", "http://127.0.0.1:1/contents/lanes")
	root := lanesTestProject(t)

	lane1 := "---\nid: hover\nname: Hover\nafter: nowhere\n---\n\n# Prompt\n\nhover.\n"
	if err := os.WriteFile(filepath.Join(cat, "hover.md"), []byte(lane1), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runLanes(t, root, "add", "hover")
	if err != nil {
		t.Fatalf("lanes add hover: %v\n%s", err, out)
	}
	if !strings.Contains(out, "nowhere") || !strings.Contains(out, "terminal") {
		t.Errorf("an anchor nothing can resolve must say so, got:\n%s", out)
	}

	set, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if set.Index("hover") >= set.Index("done") {
		t.Errorf("hover must stay before the terminal lane: %v", set.IDs())
	}
}

// TestLanesDoesNotOfferBackALaneTheBoardRemoved is the other half of the foot:
// it holds back what a board decided against. A lane every
// fresh board starts with is on the board unless somebody removed it, and
// offering it back under every 'jaira lanes' turns a deliberate removal into a
// standing reminder. Builtin alone cannot tell the two apart — Default is the
// bit that says "this is in the fresh-board selection", which is exactly the
// set that must stay out of the offer.
func TestLanesDoesNotOfferBackALaneTheBoardRemoved(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_MARKET_API", "http://127.0.0.1:1/contents/lanes")
	root := lanesTestProject(t)

	if out, err := runLanes(t, root, "remove", "signoff"); err != nil {
		t.Fatalf("lanes remove signoff: %v\n%s", err, out)
	}

	out, err := runLanes(t, root)
	if err != nil {
		t.Fatalf("lanes: %v\n%s", err, out)
	}
	_, foot, ok := strings.Cut(out, "not on this board")
	if !ok {
		t.Fatalf("the foot is missing; the three shipped lanes are still absent:\n%s", out)
	}
	if strings.Contains(foot, "signoff") {
		t.Errorf("the foot offers back signoff, which this board removed:\n%s", out)
	}

	jsonOut, err := runLanes(t, root, "--json")
	if err != nil {
		t.Fatalf("lanes --json: %v\n%s", err, jsonOut)
	}
	var got struct {
		Available []struct {
			ID string `json:"id"`
		} `json:"available"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &got); err != nil {
		t.Fatal(err)
	}
	for _, a := range got.Available {
		if a.ID == "signoff" {
			t.Errorf("available carries signoff, which this board removed: %v", got.Available)
		}
	}
}

// TestLanesAddFollowsAnAnchorThatIsItselfUninstalled is the case the loop test
// hides by installing the three in order: the foot offers them one at a time,
// so 'jaira lanes add testing' on a fresh board is the normal way in. testing's
// anchor is optimize, optimize's is critique, and neither is on the board yet —
// stopping at the first missing name parks testing before the terminal lane,
// which on a default board means behind signoff: a test lane after the human
// has accepted the work. Following the chain through the offer lands it after
// in-progress, in the flow, and with nothing to warn about.
func TestLanesAddFollowsAnAnchorThatIsItselfUninstalled(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_MARKET_API", "http://127.0.0.1:1/contents/lanes")
	root := lanesTestProject(t)

	out, err := runLanes(t, root, "add", "testing")
	if err != nil {
		t.Fatalf("lanes add testing: %v\n%s", err, out)
	}
	if strings.Contains(out, "terminal") {
		t.Errorf("the anchor chain resolves, so nothing is assumed and nothing is warned:\n%s", out)
	}

	set, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set.Get("testing"); !ok {
		t.Fatalf("testing did not reach the board: %v", set.IDs())
	}
	if set.Index("testing") <= set.Index("in-progress") {
		t.Errorf("testing must follow its chain down to in-progress: %v", set.IDs())
	}
	for _, after := range []string{"human", "signoff", "done", "blocked"} {
		if i := set.Index(after); i >= 0 && set.Index("testing") > i {
			t.Errorf("testing landed behind %s, where no ticket reaches it: %v", after, set.IDs())
		}
	}
}

// TestLanesAddSaysWhichLaneItLandedAfter holds the success line to the one
// thing the caller cannot work out for themselves. 'lanes add testing'
// resolves testing -> optimize -> critique -> in-progress through lanes this
// board has not installed, and does it silently, because warning on the path
// the foot of 'jaira lanes' advertises would teach people to skip warnings.
// Silent must not mean unsaid: the column the lane ended up in is a result,
// and the line that reports the add is where it belongs.
func TestLanesAddSaysWhichLaneItLandedAfter(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_MARKET_API", "http://127.0.0.1:1/contents/lanes")
	root := lanesTestProject(t)

	out, err := runLanes(t, root, "add", "testing")
	if err != nil {
		t.Fatalf("lanes add testing: %v\n%s", err, out)
	}
	if !strings.Contains(out, "after in-progress") {
		t.Errorf("the add must say which lane testing landed after, got:\n%s", out)
	}

	root2 := lanesTestProject(t)
	jsonOut, err := runLanes(t, root2, "--json", "add", "testing")
	if err != nil {
		t.Fatalf("lanes add testing --json: %v\n%s", err, jsonOut)
	}
	var got struct {
		After string `json:"after"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &got); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, jsonOut)
	}
	if got.After != "in-progress" {
		t.Errorf("after = %q, want in-progress — a session reading JSON needs the placement too", got.After)
	}
}

// TestLanesAddWarnsWithTheAnchorTheLaneNames pins the name in the warning to
// the one the lane's own after: carries. The chain walk moves a variable from
// link to link, and reporting where it stopped names something the user never
// wrote — for brainstorm -> backlog, where backlog is in the offer and anchors
// nothing, that is the empty string, and 'anchor ""' reads as a bug in jaira
// rather than as a lane this board does not have.
func TestLanesAddWarnsWithTheAnchorTheLaneNames(t *testing.T) {
	lanesTestCatalogue(t)
	t.Setenv("JAIRA_MARKET_API", "http://127.0.0.1:1/contents/lanes")
	root := lanesTestProject(t)

	for _, id := range []string{"brainstorm", "backlog"} {
		if out, err := runLanes(t, root, "remove", id); err != nil {
			t.Fatalf("lanes remove %s: %v\n%s", id, err, out)
		}
	}

	out, err := runLanes(t, root, "add", "brainstorm")
	if err != nil {
		t.Fatalf("lanes add brainstorm: %v\n%s", err, out)
	}
	if strings.Contains(out, `anchor ""`) {
		t.Errorf("the warning names the end of the chain instead of the lane's own anchor:\n%s", out)
	}
	if !strings.Contains(out, `anchor "backlog"`) {
		t.Errorf("the warning must name backlog, which brainstorm's after: carries, got:\n%s", out)
	}
}
