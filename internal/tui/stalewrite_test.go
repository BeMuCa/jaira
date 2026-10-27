package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// staleModel is a board whose open ticket was read from a file that is behind
// its ref: the ref says refStatus and holds a body line the file never had.
func staleModel(t *testing.T, fileStatus, refStatus string, gated bool) (*Model, *ticket.Store, string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(root, "no-lanes"))
	bare := filepath.Join(root, "board.git")
	run(t, root, "git", "init", "--bare", "--quiet", bare)
	s, y := refClone(t, root, bare, "ada")
	id := createTicket(t, s, "stale in the board", fileStatus, "")
	if gated {
		// Fully gated, so accept is not stopped before it writes.
		t.Setenv("JAIRA_USER", "ada")
		if _, err := s.Mutate(id, func(t *ticket.Ticket) error {
			for k, v := range map[string]string{
				ticket.FieldAssignee: "ada", ticket.FieldGoal: "g", ticket.FieldContext: "c",
				ticket.FieldDoD: "it works", "outcome-what": "w", "outcome-why": "y", "outcome-resolves": "r",
				"review-summary": "s", "review-gaps": "none", "review-verdict": "v", "review-check": "c",
			} {
				if err := t.Doc().SetScalar(k, v); err != nil {
					return err
				}
			}
			if err := t.Doc().SetList(ticket.FieldCommits, []string{"deadbeef"}); err != nil {
				return err
			}
			t.Doc().SetBody("# x\n\n## Definition of Done\n\n- [x] it works\n  proof: shipped\n")
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := y.Flush(); err != nil {
			t.Fatal(err)
		}
	}
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	old, err := os.ReadFile(tk.Path)
	if err != nil {
		t.Fatal(err)
	}
	// The ref moves on: another lane, and a line only it has.
	if _, err := s.Mutate(id, func(t *ticket.Ticket) error {
		t.Doc().SetBody(t.Doc().Body() + "REFONLY\n")
		return t.Doc().SetScalar(ticket.FieldStatus, refStatus)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := y.Flush(); err != nil {
		t.Fatal(err)
	}
	// Back to the file an older branch would hold, stamped well before the ref.
	var lines []string
	for _, line := range strings.Split(string(old), "\n") {
		if strings.HasPrefix(line, "updated-at:") {
			line = "updated-at: 2026-09-10T08:00:00Z"
		}
		lines = append(lines, line)
	}
	if err := os.WriteFile(tk.Path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	if m.detail, err = s.Load(id); err != nil {
		t.Fatal(err)
	}
	return m, s, id
}

func requireRefused(t *testing.T, m *Model, s *ticket.Store, id, wantStatus string) {
	t.Helper()
	if !m.isErr || !strings.Contains(m.message, "brought up to it; nothing was changed") {
		t.Errorf("the refusal is not on the status line: %q", m.message)
	}
	got, err := s.Load(id)
	if err != nil {
		t.Fatalf("the ticket left the board: %v", err)
	}
	if !strings.Contains(got.Doc().Body(), "REFONLY") {
		t.Error("what the ref had was lost")
	}
	if got.Status != wantStatus {
		t.Errorf("status is %q, want the ref's %q", got.Status, wantStatus)
	}
	if m.detail != nil && !strings.Contains(m.detail.Doc().Body(), "REFONLY") {
		t.Error("the board still shows the old state")
	}
}

func TestStaleFileExternalEditIsRefusedAndKeepsTheRefsState(t *testing.T) {
	m, s, id := staleModel(t, "todo", "todo", false)
	path := filepath.Join(t.TempDir(), "edit.md")
	if err := os.WriteFile(path, []byte("# stale in the board\nEDITED\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.Update(editorDoneMsg{id: id, path: path, dir: filepath.Dir(path)})
	requireRefused(t, m, s, id, "todo")
	if got, _ := s.Load(id); strings.Contains(got.Doc().Body(), "EDITED") {
		t.Error("the stale edit landed on top of the ref's state")
	}
	if _, err := os.Stat(path); err != nil || !strings.Contains(m.message, path) {
		t.Errorf("the edited text was not kept and named: %v / %q", err, m.message)
	}
}

func TestStaleFileAcceptIsRefusedAndKeepsTheRefsState(t *testing.T) {
	m, s, id := staleModel(t, "signoff", "todo", true)
	m.accept()
	requireRefused(t, m, s, id, "todo")
}

func TestStaleFileRejectIsRefusedAndKeepsTheRefsState(t *testing.T) {
	m, s, id := staleModel(t, "todo", "done", false)
	m.rejecting, m.input = m.detail, "not wanted"
	m.confirmReject()
	requireRefused(t, m, s, id, "done")
}

func TestStaleFileMoveIsRefusedAndKeepsTheRefsState(t *testing.T) {
	m, s, id := staleModel(t, "todo", "todo", false)
	m.laneIdx, m.cardIdx = laneIndex(t, m, "todo"), 0
	m.moveTarget = lanesPos(t, m, "backlog")
	m.applyMove()
	requireRefused(t, m, s, id, "todo")
}

func TestStaleFileForceMoveIsRefusedAndKeepsTheRefsState(t *testing.T) {
	m, s, id := staleModel(t, "todo", "todo", false)
	m.pending = &pendingMove{ticketID: id, target: m.lanes.Lanes[lanesPos(t, m, "backlog")], actor: "ada"}
	m.forceMove()
	requireRefused(t, m, s, id, "todo")
}

func TestStaleFileArchiveIsRefusedAndKeepsTheRefsState(t *testing.T) {
	m, s, id := staleModel(t, "todo", "todo", false)
	m.laneIdx, m.cardIdx = laneIndex(t, m, "todo"), 0
	m.archiveSelected()
	requireRefused(t, m, s, id, "todo")
}

func lanesPos(t *testing.T, m *Model, name string) int {
	t.Helper()
	for i, l := range m.lanes.Lanes {
		if l.ID == name {
			return i
		}
	}
	t.Fatalf("no lane %q", name)
	return 0
}
