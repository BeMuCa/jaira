package cli

import (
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
