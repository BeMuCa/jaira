package board

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAnnounceRegeneratesByteForByteWithNoLocalMarker pins the exact rebuilt
// block for a file with no local marker: it must be byte-for-byte identical
// to what announceInAgentFile produces today, not merely "contains the note".
func TestAnnounceRegeneratesByteForByteWithNoLocalMarker(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "AGENTS.md")
	original := "# My project\n\nSome notes.\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, action, err := announceInAgentFile(root, "AGENTS.md", nil, false); err != nil {
		t.Fatalf("announceInAgentFile: %v", err)
	} else if action != "appended" {
		t.Fatalf("action = %q, want appended", action)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := original + "\n" + jairaMarkerStart + "\n" + agentNote + "\n" + jairaMarkerEnd + "\n"
	if string(got) != want {
		t.Errorf("announceInAgentFile() produced:\n%s\nwant exactly:\n%s", got, want)
	}
}

// TestAnnounceSurvivesLocalMarkerVerbatim asserts everything from
// jaira:local to the end marker — including blank lines and arbitrary
// markdown — survives regeneration unchanged, and that regenerating twice in
// a row is idempotent.
func TestAnnounceSurvivesLocalMarkerVerbatim(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "AGENTS.md")
	local := "\n" + jairaMarkerLocal + "\n\n" +
		"## Project rules\n\n- always run `task test`\n- never touch vendor/\n\n"
	original := jairaMarkerStart + "\nstale note\n" + local + jairaMarkerEnd + "\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, action, err := announceInAgentFile(root, "AGENTS.md", nil, false); err != nil {
		t.Fatalf("announceInAgentFile: %v", err)
	} else if action != "updated" {
		t.Fatalf("action = %q, want updated", action)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "## Project rules") ||
		!strings.Contains(string(got), "always run `task test`") ||
		!strings.Contains(string(got), "never touch vendor/") {
		t.Errorf("regenerated file = %q, lost the project's own rules from the local area", got)
	}
	if strings.Contains(string(got), "stale note") {
		t.Errorf("regenerated file = %q, the note above the local marker should have been refreshed", got)
	}

	// A second regeneration is idempotent.
	_, action2, err := announceInAgentFile(root, "AGENTS.md", nil, false)
	if err != nil {
		t.Fatalf("announceInAgentFile (second): %v", err)
	}
	if action2 != "unchanged" {
		t.Errorf("second regeneration action = %q, want unchanged", action2)
	}
}

// TestAnnounceCreatesFreshFileWithoutLocalMarker asserts a brand new file is
// created exactly as before this feature existed — no local marker present.
func TestAnnounceCreatesFreshFileWithoutLocalMarker(t *testing.T) {
	root := t.TempDir()

	path, action, err := announceInAgentFile(root, "CLAUDE.md", nil, false)
	if err != nil {
		t.Fatalf("announceInAgentFile: %v", err)
	}
	if action != "created" {
		t.Errorf("action = %q, want created", action)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := jairaMarkerStart + "\n" + agentNote + "\n" + jairaMarkerEnd + "\n"
	if string(got) != want {
		t.Errorf("created file = %q, want exactly %q", got, want)
	}
	if strings.Contains(string(got), jairaMarkerLocal) {
		t.Errorf("a brand new file must not contain the local marker, got %q", got)
	}
}

// TestAnnounceIgnoresLocalMarkerOutsideBlock asserts a jaira:local marker
// written before the start marker, or after the end marker, is left alone as
// ordinary user text rather than treated as the boundary.
func TestAnnounceIgnoresLocalMarkerOutsideBlock(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "AGENTS.md")
	original := "before " + jairaMarkerLocal + " text\n" +
		jairaMarkerStart + "\nstale note\n" + jairaMarkerEnd + "\n" +
		"after " + jairaMarkerLocal + " text\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, _, err := announceInAgentFile(root, "AGENTS.md", nil, false); err != nil {
		t.Fatalf("announceInAgentFile: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "before "+jairaMarkerLocal+" text") {
		t.Errorf("regenerated file = %q, lost the text before the start marker", got)
	}
	if !strings.Contains(string(got), "after "+jairaMarkerLocal+" text") {
		t.Errorf("regenerated file = %q, lost the text after the end marker", got)
	}
	// The block itself was rebuilt as if no local marker were present, since
	// the two occurrences found are both outside [start, end).
	want := jairaMarkerStart + "\n" + agentNote + "\n" + jairaMarkerEnd
	if !strings.Contains(string(got), want) {
		t.Errorf("regenerated file = %q, want the managed block rebuilt without a local area", got)
	}
}

// TestAgentNoteExplainsTheLocalArea asserts the generated note itself tells a
// reader the local area exists and how to open one.
func TestAgentNoteExplainsTheLocalArea(t *testing.T) {
	if !strings.Contains(agentNote, "jaira:local") {
		t.Errorf("agentNote does not mention the jaira:local marker")
	}
	if !strings.Contains(agentNote, "jaira logbook") {
		t.Errorf("agentNote does not mention 'jaira logbook'")
	}
}

// TestAgentNoteSaysTheGoalStandsOnItsOwn guards the rule for the goal, with an example of
// each kind: a goal that read "same as ticket 8" was understood by nobody.
func TestAgentNoteSaysTheGoalStandsOnItsOwn(t *testing.T) {
	for _, want := range []string{"the goal stands on its own", "Bad: \"Same as ticket 8", "Good: \""} {
		if !strings.Contains(agentNote, want) {
			t.Errorf("agentNote does not say %q", want)
		}
	}
}

// TestAgentNoteNamesTheConversationalMode guards the one line that tells an
// agent on a foreign board that the key exists at all. jaira ships no role
// prompts to that board, so this block is the only place `mode` is ever
// named there — a `--for-lane` payload carrying a key nothing describes is a
// key nobody reads.
func TestAgentNoteNamesTheConversationalMode(t *testing.T) {
	if !strings.Contains(agentNote, "`mode`") {
		t.Errorf("agentNote does not name the mode key in the --for-lane payload")
	}
	if !strings.Contains(agentNote, "conversational") {
		t.Errorf("agentNote names mode but not the one value it takes")
	}
}

// TestAgentNoteNamesTheMilestoneCommands guards the entry that tells an agent
// milestones exist at all. Before it, the commands were only in --help and
// docs/COMMANDS.md, and an agent asked to group tickets did not know it could.
// Like `jaira tags`, the listing is named as the thing to read before creating.
func TestAgentNoteNamesTheMilestoneCommands(t *testing.T) {
	for _, want := range []string{
		"`jaira milestone ls`",
		"**Read it before you create one**",
		"`jaira milestone create <name> [id...]`",
		"`add`/`rm <milestone> <id>...`",
		"`<name>-<ID>`",
		"`rename <old> <new>`",
		"`jaira logbook <milestone>`",
		"`jaira milestone create|set <name> --after <a,b>`",
		"`jaira milestone set <name> --no-roadmap`",
	} {
		if !strings.Contains(agentNote, want) {
			t.Errorf("agentNote does not contain %s", want)
		}
	}
}

// TestAgentNoteTellsAgentsToAskAboutANewerRelease guards the line that makes
// an agent act on the stderr line 'jaira next', 'resume', 'claim' and 'move'
// print: show the user both previews, ask, and only on a yes run the upgrade
// and the setup after it.
func TestAgentNoteTellsAgentsToAskAboutANewerRelease(t *testing.T) {
	for _, want := range []string{
		"newer release", "`jaira self upgrade --check`", "`jaira update --roles --lanes --dry-run`", "show the user",
		"ask the user", "Only on a yes", "`jaira self upgrade`", "`jaira update --roles --lanes`",
	} {
		if !strings.Contains(agentNote, want) {
			t.Errorf("agentNote does not mention %q", want)
		}
	}
}

// TestAgentNoteNamesTheBoards guards the entry that tells an agent outside the
// roles that a repository can have more than one board: without it, it files
// every ticket on today's board and runs it through lanes not meant for it.
func TestAgentNoteNamesTheBoards(t *testing.T) {
	for _, want := range []string{
		"`jaira boards`",
		"`jaira create --board <name>`",
		"`--board <name>`",
		"board=<name>`",
	} {
		if !strings.Contains(agentNote, want) {
			t.Errorf("agentNote does not contain %s", want)
		}
	}
}

// TestAgentNoteNamesReject guards the entry that tells an agent a ticket that
// will not be done is rejected by a person, and how it asks for that instead.
func TestAgentNoteNamesReject(t *testing.T) {
	for _, want := range []string{
		"`jaira reject <id> --why <text>`",
		"exit 3",
		"--question \"reject? reason:",
	} {
		if !strings.Contains(agentNote, want) {
			t.Errorf("agentNote does not contain %s", want)
		}
	}
}

// TestAgentNoteNamesProofAndTheUnsharedBoardCaveat guards the two rules
// an agent on a private board cannot follow as written. The block tells it to
// verify a ticked item with --proof and says the ticket file goes into the commit
// with the code; on a board 'jaira init' keeps out of git there is none, and
// without this caveat the agent reads the rule as broken rather than as not
// meant for its board.
func TestAgentNoteNamesProofAndTheUnsharedBoardCaveat(t *testing.T) {
	flat := strings.Join(strings.Fields(agentNote), " ")
	for _, want := range []string{
		"--done --proof",
		"On a board not shared yet",
		"there is no ticket file in a commit, and the handle in its subject is the whole link",
		"Never write, stage or repair that file yourself",
		"`jaira export <id>` writes and stages the file",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("agentNote does not contain %q", want)
		}
	}
	// The jaira role states the same rule at greater length; a session that
	// reads the role and not the block must meet the same caveat.
	skill, err := os.ReadFile(filepath.Join("..", "role", "jaira", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	flatSkill := strings.Join(strings.Fields(string(skill)), " ")
	for _, want := range []string{
		"On a board not shared yet",
		"no commit carries a ticket file, and the handle in its subject is the whole link",
		"Never write, stage or repair that file yourself",
		"run `jaira export <id>`: it writes and stages the file",
	} {
		if !strings.Contains(flatSkill, want) {
			t.Errorf("core/role/jaira/SKILL.md does not contain %q", want)
		}
	}
}
