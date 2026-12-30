package gate_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/ticket"
)

// A blocker is finished by the lanes of the board it runs on, not by those of
// the ticket waiting on it — asked of the index and of the gate.
func TestBlockerIsJudgedByItsOwnBoard(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	docs := filepath.Join(dir, ticket.DirName, "boards", "docs", "lanes")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	published := "---\nid: published\nname: Published\nterminal: true\n---\n"
	if err := os.WriteFile(filepath.Join(docs, "published.md"), []byte(published), 0o644); err != nil {
		t.Fatal(err)
	}
	blocker := func(board, status string) string {
		fields := map[string]string{
			ticket.FieldID:     ticket.NewID(time.Now()),
			ticket.FieldTitle:  "blocker",
			ticket.FieldStatus: status,
		}
		if board != "" {
			fields[ticket.FieldBoard] = board
		}
		tk, err := s.Create(fields, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		return tk.ID
	}

	for _, c := range []struct {
		name, blockerBoard, status, askingBoard string
		done                                    bool
	}{
		{"done there, unknown here", "", "done", "docs", true},
		{"done on a named board, unknown here", "docs", "published", "", true},
		{"open there, terminal here", "", "published", "docs", false},
		{"open on a named board, terminal here", "docs", "done", "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dep := blocker(c.blockerBoard, c.status)
			asking, err := lane.LoadBoard(dir, c.askingBoard)
			if err != nil {
				t.Fatal(err)
			}
			all, err := s.List()
			if err != nil {
				t.Fatal(err)
			}
			ix := link.Build(s, asking, all)
			if got := ix.Satisfied(dep); got != c.done {
				t.Errorf("link.Index.Satisfied = %v, want %v", got, c.done)
			}
			env := gate.Env{Lanes: asking, All: all, Satisfied: ix.Satisfied}
			waiting := gate.Waiting(env, &ticket.Ticket{ID: "waiting", BlockedBy: []string{dep}})
			if got := len(waiting) == 0; got != c.done {
				t.Errorf("gate.Waiting = %v, want done = %v", waiting, c.done)
			}
		})
	}
}
