package gate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BeMuCa/jaira/core/lane"
)

// Sending work back from the sign-off lane decides nothing: it is the opposite
// of accepting it. Refusing it made every send-back a --force, and --force
// silences every other refusal on the move along with this one.
func TestHumanExitLaneSendsBackWithoutForce(t *testing.T) {
	tk := ticketWith("")
	tk.Status = "signoff"

	vs := CheckAdvance(testEnv(t), tk, Request{To: "in-progress"})
	if findViolation(vs, CodeNeedsHuman) != nil {
		t.Errorf("an agent was refused sending work back from signoff: %v", vs)
	}
}

// Forward out of the lane is the acceptance itself, and stays a person's.
func TestHumanExitLaneStillRefusesForward(t *testing.T) {
	for _, to := range []string{"done", "blocked"} {
		tk := ticketWith("")
		tk.Status = "signoff"

		vs := CheckAdvance(testEnv(t), tk, Request{To: to, Reason: "r"})
		if findViolation(vs, CodeNeedsHuman) == nil {
			t.Errorf("an agent was allowed from signoff to %s: %v", to, vs)
		}
	}
}

// The rule follows the lane contract, not the name signoff: a board may put a
// person's checkpoint anywhere in its order.
func TestHumanExitRuleFollowsTheContract(t *testing.T) {
	env := testEnv(t)
	l, ok := env.Lanes.Get("testing")
	if !ok {
		t.Fatal("the shipped board has no testing lane")
	}
	l.RequiresHumanExit = true

	tk := ticketWith("")
	tk.Status = "testing"

	if vs := CheckAdvance(env, tk, Request{To: "in-progress"}); findViolation(vs, CodeNeedsHuman) != nil {
		t.Errorf("an agent was refused sending work back from a human-exit lane: %v", vs)
	}
	if vs := CheckAdvance(env, tk, Request{To: "review"}); findViolation(vs, CodeNeedsHuman) == nil {
		t.Errorf("an agent was allowed forward out of a human-exit lane: %v", vs)
	}
}

// Stepping over a person's checkpoint is the acceptance without the step: on
// a project-idea board an agent cannot take an idea from cut or human into
// done past signoff, nor on from signoff; a person in the board can, and an
// idea needs no commits for it.
func TestAgentCannotStepOverAHumanExitLane(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira", "tickets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := lane.CreateBoard(root, "ideas", "project-idea", "Ideas"); err != nil {
		t.Fatal(err)
	}
	lanes, err := lane.LoadBoard(root, "ideas")
	if err != nil {
		t.Fatal(err)
	}
	env := Env{Lanes: lanes}
	for _, from := range []string{"cut", "human", "signoff"} {
		tk := ticketWith("## Definition of Done\n\n- [x] checked: a\n")
		tk.Status = from
		if vs := CheckAdvance(env, tk, Request{To: "done", Actor: "a"}); findViolation(vs, CodeNeedsHuman) == nil {
			t.Errorf("an agent moved an idea from %s to done: %v", from, vs)
		}
	}
	tk := ticketWith("## Definition of Done\n\n- [x] checked: a\n")
	tk.Status = "signoff"
	if vs := CheckAdvance(env, tk, Request{To: "done", Actor: "a", Interactive: true}); len(vs) != 0 {
		t.Errorf("a person's acceptance of an idea without commits was refused: %v", vs)
	}

	// The shipped board: review past signoff to done is refused too, while
	// parking passes everything by and is not.
	def := testEnv(t)
	tk = ticketWith("")
	tk.Status = "review"
	if vs := CheckAdvance(def, tk, Request{To: "done"}); findViolation(vs, CodeNeedsHuman) == nil {
		t.Errorf("an agent stepped from review over signoff to done: %v", vs)
	}
	if vs := CheckAdvance(def, tk, Request{To: "blocked", Reason: "r"}); findViolation(vs, CodeNeedsHuman) != nil {
		t.Errorf("parking from review was refused as stepping over signoff: %v", vs)
	}
}
