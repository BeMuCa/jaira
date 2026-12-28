package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/settings"
)

// The fallback chain matters here: EDITOR is unset on plenty of machines,
// including the one this was written on, and "no editor configured" is a worse
// answer than "we found vi".
func TestEditorCommandFallback(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")

	t.Setenv("EDITOR", "nano")
	if got := editorCommand(); got[0] != "nano" {
		t.Errorf("EDITOR ignored: %v", got)
	}

	// VISUAL wins over EDITOR, matching git and every other tool that reads both.
	t.Setenv("VISUAL", "vim")
	if got := editorCommand(); got[0] != "vim" {
		t.Errorf("VISUAL did not take precedence: %v", got)
	}

	// An editor with arguments must not be treated as one long filename.
	t.Setenv("VISUAL", "code --wait")
	got := editorCommand()
	if got[0] != "code" || len(got) != 2 || got[1] != "--wait" {
		t.Errorf("editor arguments were not split: %v", got)
	}
}

func TestEditorFallsBackWhenUnset(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	got := editorCommand()
	if len(got) == 0 || got[0] == "" {
		t.Fatal("no fallback editor was chosen")
	}
}

// The editor in settings.json wins over the environment, and an empty one leaves
// the environment's order as it was.
func TestEditorInSettingsWinsOverTheEnvironment(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("VISUAL", "vim")
	t.Setenv("EDITOR", "nano")
	if _, err := settings.Update(func(cur *settings.Settings) { cur.Editor = " nvim  --clean " }); err != nil {
		t.Fatal(err)
	}
	if got := editorCommand(); !slices.Equal(got, []string{"nvim", "--clean"}) {
		t.Errorf("settings editor ignored: %v", got)
	}
	if _, err := settings.Update(func(cur *settings.Settings) { cur.Editor = "" }); err != nil {
		t.Fatal(err)
	}
	if got := editorCommand(); got[0] != "vim" {
		t.Errorf("empty settings editor did not fall back to VISUAL: %v", got)
	}
}

// Editing must go through the store's write path, not write the file directly:
// the atomic write and the lock are what make concurrent sessions safe, and an
// editor that bypassed them would be the one writer that can corrupt a ticket.
func TestApplyExternalEditWritesThroughTheStore(t *testing.T) {
	m := newTestModel(t, 120, 32)
	m.laneIdx, m.cardIdx = 0, 0
	m.key(key("enter"))
	id := m.detail.ID

	tmp, err := os.CreateTemp(t.TempDir(), "*.md")
	if err != nil {
		t.Fatal(err)
	}
	original := m.detail.Doc().Body()
	if _, err := tmp.WriteString(original + "\n## Plan\n\n- [~] rewritten by the editor\n"); err != nil {
		t.Fatal(err)
	}
	tmp.Close()

	if err := m.applyExternalEdit(id, tmp.Name(), original); err != nil {
		t.Fatalf("applyExternalEdit: %v", err)
	}

	reloaded, err := m.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reloaded.Body, "rewritten by the editor") {
		t.Errorf("the edited body was not written back: %q", reloaded.Body)
	}
	if len(reloaded.PlanItems) != 1 || reloaded.PlanItems[0].State.String() != "doing" {
		t.Errorf("the new checklist was not parsed: %+v", reloaded.PlanItems)
	}
	// Frontmatter must survive untouched — only the body is handed to the editor.
	if reloaded.Title != m.detail.Title {
		t.Errorf("title changed: %q -> %q", m.detail.Title, reloaded.Title)
	}
}

// An editor that exits without saving, or on an empty file, must not wipe the
// ticket body.
func TestEmptyExternalEditIsRefused(t *testing.T) {
	m := newTestModel(t, 120, 32)
	m.laneIdx, m.cardIdx = 0, 0
	m.key(key("enter"))
	id := m.detail.ID
	before, err := m.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}

	empty, err := os.CreateTemp(t.TempDir(), "*.md")
	if err != nil {
		t.Fatal(err)
	}
	empty.Close()

	if err := m.applyExternalEdit(id, empty.Name(), before.Doc().Body()); err == nil {
		t.Error("an empty edit was accepted")
	}
	after, err := m.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if after.Body != before.Body {
		t.Error("the body changed despite the edit being refused")
	}
}

// An escape code in the editor's file (pasted coloured test output) or a form
// feed already in the ticket is dropped, and the rest of the edit is written;
// refusing it would throw the whole edit away.
func TestExternalEditHoldingAControlCharacterIsWrittenWithoutIt(t *testing.T) {
	m := newTestModel(t, 120, 32)
	m.laneIdx, m.cardIdx = 0, 0
	m.key(key("enter"))
	id := m.detail.ID

	path := filepath.Join(t.TempDir(), "edit.md")
	if err := os.WriteFile(path, []byte(m.detail.Doc().Body()+"\nran \x1b[31mred\x1b[0m and\x0c a page\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.applyExternalEdit(id, path, m.detail.Doc().Body()); err != nil {
		t.Fatalf("applyExternalEdit: %v", err)
	}
	got, err := m.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Body, "ran [31mred[0m and a page") {
		t.Errorf("the edit was not written: %q", got.Body)
	}
}

// The edit is the only copy of what was typed: a write that fails leaves its
// file where it is and says where.
func TestFailedExternalEditKeepsItsFile(t *testing.T) {
	m := newTestModel(t, 120, 32)
	m.laneIdx, m.cardIdx = 0, 0
	m.key(key("enter"))
	dir := t.TempDir()
	path := filepath.Join(dir, "edit.md")
	if err := os.WriteFile(path, []byte("   \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.Update(editorDoneMsg{id: m.detail.ID, path: path, dir: dir, body: m.detail.Doc().Body()})
	if _, err := os.Stat(path); err != nil {
		t.Errorf("the refused edit's file is gone: %v", err)
	}
}

// A paste into the field editor and a value already holding a form feed are
// saved without the control characters instead of being refused and lost.
func TestFieldEditorDropsControlCharactersInsteadOfLosingTheEdit(t *testing.T) {
	m := newTestModel(t, 150, 32)
	openFirstTicket(t, m)
	id := m.detail.ID
	m.key(key("e"))
	m.editBuf = ""
	pasteInto(m, "red \x1b[31mtext\x1b[0m")
	m.key(save())

	got, err := m.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Goal != "red [31mtext[0m" {
		t.Errorf("goal = %q; want the paste kept, without its escape bytes", got.Goal)
	}
}
