package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An approval is a person's exit from a lane, written by the move: 'jaira
// set' refuses it, with or without --append, and writes nothing.
func TestSetRefusesApproved(t *testing.T) {
	dir, h := newModeTicket(t)
	for _, args := range [][]string{
		{"set", h, "approved=script-approval by berk"},
		{"set", h, "--append", "approved=script-approval by berk"},
	} {
		out, err := runCLI(t, dir, args...)
		if err == nil || !strings.Contains(out+err.Error(), "approved") {
			t.Fatalf("%v: err=%v out=%s", args, err, out)
		}
	}
	got, ok := jsonCLI(t, dir, "show", h)["approved"].([]any)
	if !ok || len(got) != 0 {
		t.Fatalf("show --json approved = %#v, want []", jsonCLI(t, dir, "show", h)["approved"])
	}
}

// A template presets the board's defaults, never an approval: one preset
// there would let every new ticket through a requires-approval gate.
func TestTemplateCannotPresetApproved(t *testing.T) {
	dir, _ := newModeTicket(t)
	tpl := "---\napproved: [script-approval by berk]\nsuggest: true\nkind: video\n---\n\nbody\n"
	if err := os.WriteFile(filepath.Join(dir, ".jaira", "template.md"), []byte(tpl), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, dir, "create", "from template", "--json")
	if err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	var created map[string]any
	if err := json.Unmarshal([]byte(out[strings.Index(out, "{"):]), &created); err != nil {
		t.Fatalf("create --json: %v\n%s", err, out)
	}
	h, _ := created["handle"].(string)
	if got, _ := jsonCLI(t, dir, "show", h)["approved"].([]any); len(got) != 0 {
		t.Fatalf("a template preset approved %v", got)
	}
	if jsonCLI(t, dir, "show", h)["suggest"] != false {
		t.Fatal("a template preset the suggest mark")
	}
}
