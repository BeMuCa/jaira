package gate

import (
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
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

// Walking past a person's lane is leaving it without them: an agent is refused,
// --force included; a person is not.
func TestHumanExitLaneIsNotWalkedPast(t *testing.T) {
	env := testEnv(t)
	for name, c := range map[string]struct {
		status, parkedFrom, to string
		refused                bool
	}{
		"past signoff":            {"review", "", "done", true},
		"into signoff":            {"review", "", "signoff", false},
		"parking":                 {"review", "", "blocked", false},
		"from parking":            {"blocked", "review", "done", true},
		"parked in signoff":       {"blocked", "signoff", "done", true},
		"parked from nobody":      {"blocked", "", "done", true},
		"from parking, not ahead": {"blocked", "review", "in-progress", false},
	} {
		tk := ticketWith("")
		tk.Status = c.status
		if c.parkedFrom != "" {
			d := ticket.NewDoc(map[string]string{ticket.FieldID: tk.ID, ticket.FieldTitle: tk.Title, ticket.FieldStatus: c.status}, nil, "")
			decoded, err := ticket.Decode(d, "")
			if err != nil {
				t.Fatal(err)
			}
			*tk = *decoded
			if err := tk.Doc().SetScalar(ticket.FieldParkedFrom, c.parkedFrom); err != nil {
				t.Fatal(err)
			}
		}
		vs := CheckAdvance(env, tk, Request{To: c.to, Reason: "r"})
		if got := findViolation(vs, CodeNeedsHuman) != nil; got != c.refused {
			t.Errorf("%s: refused %v, want %v: %v", name, got, c.refused, vs)
		}
		for _, r := range []Request{{To: c.to, Reason: "r", ByPerson: true}, {To: c.to, Reason: "r", Interactive: true}} {
			if vs := CheckAdvance(env, tk, r); c.status == "review" && findViolation(vs, CodeNeedsHuman) != nil {
				t.Errorf("%s: a person was refused: %v", name, vs)
			}
		}
	}

	held := Violations{{Code: CodeNeedsHuman}}
	open := Violations{{Code: CodeNeedsSignal}}
	if !held.Holds(true, false) || held.Holds(true, true) || open.Holds(true, false) || !open.Holds(false, true) {
		t.Error("--force must override everything but a person's checkpoint for an agent")
	}
}

// A lane a person approved is passed again, and one not on the ticket's path
// holds nothing.
func TestHumanExitLaneApprovedOrLeftOutIsPassed(t *testing.T) {
	env := testEnv(t)
	tk := ticketWith("")
	tk.Status = "review"
	tk.Approved = []string{ticket.ApprovalEntry("signoff", "alex")}
	if vs := CheckAdvance(env, tk, Request{To: "done"}); findViolation(vs, CodeNeedsHuman) != nil {
		t.Errorf("approved: %v", vs)
	}
	tk.Approved = nil
	l, _ := env.Lanes.Get("signoff")
	l.RequiresOption = "acceptance"
	if vs := CheckAdvance(env, tk, Request{To: "done"}); findViolation(vs, CodeNeedsHuman) != nil {
		t.Errorf("unchosen: %v", vs)
	}
}
