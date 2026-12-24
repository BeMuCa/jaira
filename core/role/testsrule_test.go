package role

import (
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/lane"
)

// Every prompt that starts tests or judges a missing run follows the board's
// choice (.jaira/tests), and jaira-role-pr is who runs the whole suite under
// affected: over the stack's last state, and nobody is done without it.
func TestPromptsFollowTheBoardsTestsRule(t *testing.T) {
	for id, wants := range map[string][]string{
		"jaira-worker":       {"`tests_rule`", "never start the whole suite", "call\nnothing finished"},
		"jaira-dispatcher":   {"`tests: affected`", "never as finished"},
		"jaira-role-tester":  {"`tests_rule`", "`whole suite: not run`", "\"tests pass\" item open"},
		"jaira-teamlead":     {"`tests: affected`", "stack's top branch, reaches signoff", "tick the items that waited", "nobody the work is finished"},
		"jaira-role-signoff": {"`whole suite: green at <sha>`", "never recommend accept before the run is green"},
		"jaira-role-pr":      {"`tests: affected`", "run it on the top one", "only where `HEAD`\n   is an ancestor of it", "ready without this run, or a CI run of the same commit, green", "exit 0 at <the commit it ran on>"},
	} {
		body, err := File(id, "SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range wants {
			if !strings.Contains(string(body), want) {
				t.Errorf("%s does not say %q", id, want)
			}
		}
	}
	builtins, err := lane.Builtins()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"testing": "`tests: affected`", "review": "`tests: affected`", "optimize": "`tests: affected`"}
	for _, l := range builtins {
		if w := want[l.ID]; w != "" {
			if !strings.Contains(l.Prompt, w) {
				t.Errorf("lane %s does not say %q", l.ID, w)
			}
			delete(want, l.ID)
		}
	}
	if len(want) > 0 {
		t.Errorf("no such builtin lanes: %v", want)
	}
}
