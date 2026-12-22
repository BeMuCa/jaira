package edit

import (
	"bytes"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// movedBack is a recorder that moves the ticket back to todo as the commit
// stamp is recorded: after Logbook's own check, before the file moves.
type movedBack struct{ path *string }

func (m movedBack) Record(string, []byte) error {
	raw, err := os.ReadFile(*m.path)
	if err != nil {
		return err
	}
	return os.WriteFile(*m.path, bytes.Replace(raw, []byte("status: done"), []byte("status: todo"), 1), 0o644)
}
func (movedBack) RecordFiled(string, []byte) error { return nil }
func (movedBack) RecordDelete(string) error        { return nil }

func TestLogbookChecksTheLaneAsItFiles(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", t.TempDir())
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	tk, err := s.Create(map[string]string{
		ticket.FieldID:     ticket.NewID(time.Now()),
		ticket.FieldTitle:  "t",
		ticket.FieldStatus: "done",
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	s.Recorder = movedBack{path: &tk.Path}
	_, err = Logbook(s, tk.ID, "as-20261222")
	var r *Refusal
	if !errors.As(err, &r) || r.Reason != "not_terminal" {
		t.Errorf("Logbook = %v, want the not_terminal refusal", err)
	}
	if _, err := os.Stat(tk.Path); err != nil {
		t.Errorf("the ticket left the board: %v", err)
	}
}
