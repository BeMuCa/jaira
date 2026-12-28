package tui

import (
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

func TestAShortPathShowsEverywhere(t *testing.T) {
	m := newTestModel(t, 150, 60)
	all, err := lane.Builtins()
	if err != nil {
		t.Fatal(err)
	}
	m.lanes.Lanes = all
	tk := &ticket.Ticket{ID: "01MAY8X26VZYCYV52FXF52P4MZ", Title: "typo", Status: "signoff", ShortPath: "bugfix", ShortPathWhy: "one word", RedTest: "TestX: got 1"}
	m.detail = tk
	if out := stripANSI(m.renderCard(tk, 40, false)); !strings.Contains(out, "» bugfix") {
		t.Errorf("card:\n%s", out)
	}
	for name, out := range map[string]string{"detail": stripANSI(m.renderDetail()), "sign-off": stripANSI(m.renderSignOff())} {
		for _, want := range []string{"bugfix: one word", "critique, optimize, bug hunt", "TestX: got 1"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s lacks %q:\n%s", name, want, out)
			}
		}
	}

	full := &ticket.Ticket{ID: tk.ID, Title: "typo", Status: "signoff"}
	m.detail = full
	if out := stripANSI(m.renderCard(full, 40, false) + m.renderDetail() + m.renderSignOff()); strings.Contains(out, "short path") || strings.Contains(out, "»") {
		t.Errorf("a ticket on the full path shows one:\n%s", out)
	}
}
