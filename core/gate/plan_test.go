package gate

import (
	"fmt"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

func testEnv(t *testing.T) Env {
	t.Helper()
	lanes, err := lane.Load("")
	if err != nil {
		t.Fatalf("lane.Load: %v", err)
	}
	return Env{Lanes: lanes}
}

func ticketWith(body string) *ticket.Ticket {
	tk := &ticket.Ticket{
		ID:       "01KZTT3XZ2YQBX93TTSR7BVRCT",
		Title:    "t",
		Status:   "review",
		Goal:     "g",
		Context:  "c",
		Assignee: "a",
		Body:     body,
		Outcome:  ticket.Outcome{What: "w", Why: "y", Resolves: "r"},
	}
	tk.DoDItems = ticket.ParseDoDItems(body)
	tk.PlanItems = ticket.ParsePlanItems(body)
	return tk
}

// The plan is the method and the definition of done is the criteria, but they are
// not independent: the criteria cannot have been met while the work that meets
// them is still in progress. A ticket accepted with an unfinished plan is the
// "I thought it was built, only the design was done" failure this board exists to
// prevent, so it is refused rather than merely noted.
func TestUnfinishedPlanBlocksTerminalLane(t *testing.T) {
	tk := ticketWith(`## Plan

- [x] write the spec
- [~] implement

## Definition of Done

- [x] the criterion
`)
	vs := CheckAdvance(testEnv(t), tk, Request{To: "done"})
	var found *Violation
	for i := range vs {
		if vs[i].Code == CodePlanIncomplete {
			found = &vs[i]
		}
	}
	if found == nil {
		t.Fatalf("expected a plan violation, got %v", vs)
	}
	if !strings.Contains(found.Message, "implement") {
		t.Errorf("message %q does not name the unfinished step", found.Message)
	}
}

// Before 6XEGVB any '#' line holding the name of Plan or Definition of Done
// opened that section. However such a line is typed and whatever stands above it,
// an open box below it still refuses the last lane.
func TestAnOpenBoxBelowAPlanOrDoneLineAlwaysBlocks(t *testing.T) {
	env := testEnv(t)
	for name, body := range map[string]string{
		"glued":                    "- [x] a\n#Plan\n- [ ] open\n",
		"glued with a colon":       "- [x] a\n##Plan:\n- [ ] open\n",
		"glued longer name":        "## Notes\n##our definition of done\n- [ ] open\n",
		"longer name, fenced":      "## Notes\n```\n### Plan (revised)\n- [ ] open\n```\n",
		"a number before the name": "- [x] a\n#79 blocks the plan\n- [ ] open\n",
		"between two fence signs":  "- [x] a\n```\n### Plan\n```\n- [ ] open\n",
		"non-breaking space":       "- [x] a\n```\n##\u00a0Plan\n```\n- [ ] open\n",
		"in a list fence":          "- [x] a\n- ```\n  ### Plan\n- [ ] open\n  ```\n",
		"below the notes":          "## Notes\n##Plan\n- [ ] open\n## Definition of Done\n- [x] a\n",
		"below the options":        "## Options\n### Implementation plan\n- [ ] open\n",
		"below after done":         "## After done\n##Definition-of-Done:\n- [ ] open\n",
		"below a title with plan":  "# Explain the plan\n## Notes\n##Plan:\n- [ ] open\n",
		"right under such a title": "# Explain the plan\n- [ ] open\n",
	} {
		if vs := CheckAdvance(env, ticketWith(body), Request{To: "done"}); !strings.Contains(fmt.Sprint(vs), `"open"`) {
			t.Errorf("%s: move to done not refused for the open box: %v", name, vs)
		}
	}
}

// A plan is optional. Tickets that do not carry one must be unaffected.
func TestAbsentPlanDoesNotBlock(t *testing.T) {
	tk := ticketWith("## Definition of Done\n\n- [x] the criterion\n")
	for _, v := range CheckAdvance(testEnv(t), tk, Request{To: "done"}) {
		if v.Code == CodePlanIncomplete {
			t.Errorf("a ticket with no plan was blocked: %v", v)
		}
	}
}

func TestCompletePlanDoesNotBlock(t *testing.T) {
	tk := ticketWith(`## Plan

- [x] write the spec
- [x] implement

## Definition of Done

- [x] the criterion
`)
	for _, v := range CheckAdvance(testEnv(t), tk, Request{To: "done"}) {
		if v.Code == CodePlanIncomplete {
			t.Errorf("a complete plan was blocked: %v", v)
		}
	}
}

// The plan governs acceptance, not movement through the pipeline. An agent must
// still be able to move a ticket into review while its plan is in progress.
func TestUnfinishedPlanDoesNotBlockNonTerminalLanes(t *testing.T) {
	tk := ticketWith("## Plan\n\n- [~] implement\n\n## Definition of Done\n\n- [ ] c\n")
	tk.Status = "in-progress"
	for _, v := range CheckAdvance(testEnv(t), tk, Request{To: "review"}) {
		if v.Code == CodePlanIncomplete {
			t.Errorf("moving to a non-terminal lane was blocked: %v", v)
		}
	}
}

// A ticket sitting in a lane this installation does not know about has no
// contract to enforce, so moving it out is refused rather than guessed at.
func TestMoveOutOfUnrecognizedLaneRefused(t *testing.T) {
	tk := ticketWith("")
	tk.Status = "some-uninstalled-lane"
	vs := CheckAdvance(testEnv(t), tk, Request{To: "todo"})
	found := false
	for _, v := range vs {
		if v.Code == CodeUnknownLane {
			found = true
			if !strings.Contains(v.Message, "some-uninstalled-lane") {
				t.Errorf("message %q does not name the unrecognized lane", v.Message)
			}
		}
	}
	if !found {
		t.Fatalf("expected a %s violation, got %v", CodeUnknownLane, vs)
	}
}

// Moving a ticket into an id no lane claims is refused with CodeNoSuchLane.
func TestMoveIntoNoSuchLaneRefused(t *testing.T) {
	tk := ticketWith("")
	tk.Status = "backlog"
	vs := CheckAdvance(testEnv(t), tk, Request{To: "not-a-real-lane"})
	found := false
	for _, v := range vs {
		if v.Code == CodeNoSuchLane {
			found = true
			if !strings.Contains(v.Message, "not-a-real-lane") {
				t.Errorf("message %q does not name the target lane", v.Message)
			}
		}
	}
	if !found {
		t.Fatalf("expected a %s violation, got %v", CodeNoSuchLane, vs)
	}
}

// The refusal's enable command must paste as written: an option with a space
// comes back as one quoted word.
func TestStepNotChosenQuotesAnOptionWithASpace(t *testing.T) {
	env := testEnv(t)
	l, _ := env.Lanes.Get("pre-process")
	l.RequiresOption = "deep plan"
	tk := ticketWith("")
	tk.Status = "todo"
	for _, v := range CheckAdvance(env, tk, Request{To: "pre-process"}) {
		if v.Code == CodeStepNotChosen {
			if !strings.Contains(v.Message, "--option 'deep plan'") {
				t.Errorf("message %q does not quote the option", v.Message)
			}
			return
		}
	}
	t.Fatal("expected a step-not-chosen violation")
}

// The class: a check that stands only at the terminal lane refuses the person
// pressing accept, not the agent that left the work unfinished. The plan check
// therefore also stands on an agent's move into the lane a person releases,
// and nowhere a plan is still expected to be under way — not the lane that
// takes questions mid-work, not a person's own move, not the lanes between.
func TestUnfinishedPlanRefusedBeforeThePersonsLane(t *testing.T) {
	body := "## Plan\n\n- [x] write the spec\n- [ ] implement\n\n## Definition of Done\n\n- [x] the criterion\n"
	cases := []struct {
		name    string
		req     Request
		refused bool
	}{
		{"terminal lane", Request{To: "done"}, true},
		{"agent into signoff", Request{To: "signoff"}, true},
		{"person into signoff in the board", Request{To: "signoff", Interactive: true}, false},
		{"person into signoff on the command line", Request{To: "signoff", ByPerson: true}, false},
		{"question lane", Request{To: "human", Question: "which?"}, false},
		{"agentic lane", Request{To: "critique"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := false
			for _, v := range CheckAdvance(testEnv(t), ticketWith(body), c.req) {
				if v.Code == CodePlanIncomplete {
					got = true
				}
			}
			if got != c.refused {
				t.Errorf("move to %s: plan refusal %v, want %v", c.req.To, got, c.refused)
			}
		})
	}
}

// A person's checkpoint with agent work still after it — a plan approval
// before the work — sees the plan open by design, and is not refused.
func TestUnfinishedPlanPassesAnEarlierCheckpoint(t *testing.T) {
	env := testEnv(t)
	todo, ok := env.Lanes.Get("todo")
	if !ok {
		t.Fatal("no todo lane")
	}
	todo.RequiresHumanExit = true
	tk := ticketWith("## Plan\n\n- [ ] implement\n")
	tk.Status = "brainstorm"
	for _, v := range CheckAdvance(env, tk, Request{To: "todo"}) {
		if v.Code == CodePlanIncomplete {
			t.Errorf("a checkpoint before the work refused the open plan: %v", v)
		}
	}
	if vs := CheckAdvance(env, ticketWith("## Plan\n\n- [ ] implement\n"), Request{To: "signoff"}); !hasCode(vs, CodePlanIncomplete) {
		t.Errorf("signoff no longer refuses the open plan: %v", vs)
	}
}

func hasCode(vs []Violation, code string) bool {
	for _, v := range vs {
		if v.Code == code {
			return true
		}
	}
	return false
}
