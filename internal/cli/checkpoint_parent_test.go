package cli

import (
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
)

// --parent and --role land on the session file, and a parent given as the raw
// value of the parent's JAIRA_SESSION_ID is stored as that session's id, so the
// two match on the board.
func TestCheckpointRecordsParentAndRole(t *testing.T) {
	initTestHome(t)
	dir := t.TempDir()
	if out, err := runInit(t, dir); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	t.Setenv("JAIRA_SESSION_ID", "lead.one")
	root := newRoot("test")
	var out strings.Builder
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"-C", dir, "checkpoint", "--session", "child", "--parent", "lead.one", "--role", "worker"})
	if err := root.Execute(); err != nil {
		t.Fatalf("checkpoint: %v\n%s", err, out.String())
	}
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := session.Read(s, "child")
	if want := session.DefaultID(); got.Parent != want || got.Role != "worker" {
		t.Errorf("parent %q role %q, want parent %q (the parent's own id) and role worker", got.Parent, got.Role, want)
	}
}
