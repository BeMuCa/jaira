package board

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareMakesANewBoardPrivateAndAnnounced(t *testing.T) {
	root := t.TempDir()

	p := Prepare(root, nil)
	if !p.Ignored {
		t.Errorf("Ignored = false, want true on a fresh board")
	}
	if p.IgnoreErr != nil {
		t.Errorf("IgnoreErr = %v, want nil", p.IgnoreErr)
	}
	if p.NoteErr != nil {
		t.Errorf("NoteErr = %v, want nil", p.NoteErr)
	}
	if len(p.Notes) != 2 {
		t.Errorf("Notes = %v, want two entries", p.Notes)
	}

	gi, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatalf("reading .gitignore: %v", err)
	}
	if !strings.Contains(string(gi), IgnoreLine) {
		t.Errorf(".gitignore = %q, want it to contain %q", gi, IgnoreLine)
	}

	for _, name := range []string{"AGENTS.md", "CLAUDE.md"} {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		if !strings.Contains(string(b), "<!-- jaira:start -->") {
			t.Errorf("%s does not contain the jaira marker", name)
		}
	}

	// Preparing an already-prepared board is a no-op: nothing new is ignored,
	// nothing new is announced, and the gitignore entry does not duplicate.
	p2 := Prepare(root, nil)
	if p2.Ignored {
		t.Errorf("Ignored = true on a second Prepare, want false")
	}
	if len(p2.Notes) != 0 {
		t.Errorf("Notes = %v on a second Prepare, want none", p2.Notes)
	}

	gi2, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatalf("reading .gitignore: %v", err)
	}
	if n := strings.Count(string(gi2), IgnoreLine); n != 1 {
		t.Errorf(".gitignore contains %s %d times, want exactly 1: %q", IgnoreLine, n, gi2)
	}
}

// oldLanesLine writes the entry 'jaira share' put into .gitignore up to 0.7.0.
func oldLanesLine(t *testing.T, root, rest string) {
	t.Helper()
	body := rest + "\n# this project's lane files are this machine's, not the team's\n" + LanesIgnoreLine + "\n"
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The line an older share wrote goes, with its comment and nothing else.
func TestRemoveLanesIgnoreDropsTheLine(t *testing.T) {
	root := t.TempDir()
	if LanesIgnored(root) {
		t.Error("LanesIgnored = true without a .gitignore")
	}
	oldLanesLine(t, root, "/bin/\n")
	if !LanesIgnored(root) {
		t.Error("LanesIgnored = false with the line there")
	}
	if changed, err := RemoveLanesIgnore(root); err != nil || !changed {
		t.Fatalf("RemoveLanesIgnore = %v, %v; want true, nil", changed, err)
	}
	gi, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(gi)) != "/bin/" {
		t.Errorf(".gitignore = %q, want the project's own line alone", gi)
	}
	if LanesIgnored(root) {
		t.Error("LanesIgnored = true once the line is gone")
	}
	if changed, err := RemoveLanesIgnore(root); err != nil || changed {
		t.Errorf("second RemoveLanesIgnore = %v, %v; want false, nil", changed, err)
	}
}

// TestIgnoredNotFooledByLanesLine asserts Ignored(root) reports true only for
// the whole-board entry. isShared and bindDriverIfShared both branch on this,
// so a false positive would silently disable the merge driver on a shared
// board an older jaira shared without its lanes.
func TestIgnoredNotFooledByLanesLine(t *testing.T) {
	root := t.TempDir()

	oldLanesLine(t, root, "")
	if Ignored(root) {
		t.Errorf("Ignored(root) = true with only the lanes-only line present, want false")
	}

	if _, err := AddIgnore(root); err != nil {
		t.Fatalf("AddIgnore: %v", err)
	}
	if !Ignored(root) {
		t.Errorf("Ignored(root) = false once the whole-board line is present, want true")
	}
}
