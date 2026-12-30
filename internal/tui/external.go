package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// editorCommand resolves the editor to launch.
func editorCommand() []string {
	argv, _ := editorChoice(settings.Load())
	return argv
}

// editorChoice resolves the editor to launch, and says where it came from in
// words a person can read for the settings screen.
//
// The editor in settings.json wins. Without one, VISUAL before EDITOR is the
// convention every tool that reads both follows, and git's own core.editor is
// consulted next because a user who configured one there has already stated a
// preference. The final fallbacks exist because "no editor configured" is a
// worse answer than a working one — EDITOR is unset on plenty of machines.
func editorChoice(cur settings.Settings) (argv []string, source string) {
	if f := strings.Fields(cur.Editor); len(f) > 0 {
		return f, "from settings.json"
	}
	if f := strings.Fields(os.Getenv("VISUAL")); len(f) > 0 {
		return f, "from $VISUAL"
	}
	if f := strings.Fields(os.Getenv("EDITOR")); len(f) > 0 {
		return f, "from $EDITOR"
	}
	if out, err := exec.Command("git", "config", "--get", "core.editor").Output(); err == nil {
		if f := strings.Fields(strings.TrimSpace(string(out))); len(f) > 0 {
			return f, "from git core.editor"
		}
	}
	for _, candidate := range []string{"nano", "vim", "vi"} {
		if _, err := exec.LookPath(candidate); err == nil {
			return []string{candidate}, "found on PATH"
		}
	}
	return []string{"vi"}, "the last resort"
}

// openInEditor suspends the board, hands the ticket's body to $EDITOR, and
// writes the result back when the editor exits.
//
// Only the body is handed over. The frontmatter stays under the tool's control,
// because a hand-edited field would bypass the gates and the derived readiness
// flag — and because the fields are already editable in place with e.
func (m *Model) openInEditor() (tea.Model, tea.Cmd) {
	if m.detail == nil || m.refuseLogged(m.detail) {
		return m, nil
	}
	id := m.detail.ID
	dir, err := os.MkdirTemp("", "jaira-edit-")
	if err != nil {
		m.notify(err.Error(), true)
		return m, nil
	}
	path, body := filepath.Join(dir, ticket.Handle(id)+".md"), m.detail.Doc().Body()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		m.notify(err.Error(), true)
		return m, nil
	}

	argv := append(editorCommand(), path)
	cmd := exec.Command(argv[0], argv[1:]...)
	return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
		return editorDoneMsg{id: id, path: path, dir: dir, body: body, err: err}
	})
}

type editorDoneMsg struct {
	id, path, dir string
	// body is the text the editor was opened on.
	body string
	err  error
}

// applyExternalEdit writes an edited body back through the store.
//
// It goes through store.Mutate rather than writing the file directly: the atomic
// write and the lock are what make concurrent sessions safe, and an editor that
// bypassed them would be the one writer able to corrupt a ticket.
//
// was is the body the editor was opened on. The edit replaces the whole body, so
// it is refused when somebody else has written that since, a note among it.
func (m *Model) applyExternalEdit(id, path, was string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	// An editor quit without saving, or one that truncated the file, must not be
	// able to erase a ticket's contents.
	if strings.TrimSpace(string(b)) == "" {
		return fmt.Errorf("the edited body was empty, so nothing was written")
	}
	body := string(b)
	if _, err := m.store.Mutate(id, func(t *ticket.Ticket) error {
		if t.Doc().Body() != was {
			m.detail = t.Clone()
			return fmt.Errorf("somebody else changed the text of %s while you edited it; nothing was written", ticket.Handle(id))
		}
		t.Doc().SetBody(body)
		return nil
	}); err != nil {
		return err
	}
	// The definition of done lives in the body, and readiness depends on whether
	// there is one, so it has to be recomputed after an edit.
	if _, err := m.store.Mutate(id, func(t *ticket.Ticket) error {
		return ticket.SetReady(t.Doc(), gate.Ready(t))
	}); err != nil {
		return err
	}
	if err := m.reload(); err != nil {
		return err
	}
	if t, err := m.store.Load(id); err == nil {
		m.detail = t
	}
	return nil
}
