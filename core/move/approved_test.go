package move

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// approvalBoard is the shipped board with a person's approval lane after todo
// and a lane behind it that needs that approval, as a video board has
// script-approval -> build.
func approvalBoard(t *testing.T) (*ticket.Store, gate.Env) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(dir, "no-lanes"))
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	if _, err := lane.Load(dir); err != nil {
		t.Fatal(err)
	}
	lanesDir := lane.ProjectLanesDir(dir)
	files := map[string]string{
		"script-approval.md": "---\nid: script-approval\nname: Script approval\nafter: todo\nagentic: false\nrequires-human-exit: true\ndescription: A person approves the script.\n---\n",
		"build.md":           "---\nid: build\nname: Build\nafter: script-approval\nagentic: true\nmodel-tier: cheap\nrequires-approval: script-approval\ndescription: Builds what was approved.\n---\nBuild it.\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(lanesDir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	order := "backlog\nbrainstorm\ntodo\nscript-approval\nbuild\npre-process\nin-progress\nhuman\nreview\nsignoff\ndone\nblocked\n"
	if err := os.WriteFile(filepath.Join(lanesDir, "order"), []byte(order), 0o644); err != nil {
		t.Fatal(err)
	}
	lanes, err := lane.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := lanes.Get("build"); !ok {
		t.Fatalf("build lane not installed: %v %v", lanes.IDs(), lanes.Warnings)
	}
	all, _ := s.List()
	return s, gate.Env{Lanes: lanes, All: all}
}

func inApproval(t *testing.T, s *ticket.Store) *ticket.Ticket {
	t.Helper()
	return mk(t, s, map[string]string{
		ticket.FieldStatus: "script-approval", ticket.FieldGoal: "g", ticket.FieldContext: "c",
		ticket.FieldDoD: "d", ticket.FieldAssignee: "Jürgen Müller",
	})
}

func mustMove(t *testing.T, s *ticket.Store, env gate.Env, id string, req Request) *Result {
	t.Helper()
	res, err := Move(s, env, id, req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// The whole ticket in one: a person's accept out of the approval lane
// writes approved, and the lane behind it, whose gate reads that field,
// takes the ticket instead of sending it back.
func TestAcceptedTicketPassesTheApprovalGate(t *testing.T) {
	s, env := approvalBoard(t)
	tk := inApproval(t, s)
	res := mustMove(t, s, env, tk.ID, Request{To: "build", Actor: "Jürgen Müller", Interactive: true})
	if len(res.Refused) > 0 {
		t.Fatalf("the person's accept was refused: %v", res.Refused.Err())
	}
	got, _ := s.Load(tk.ID)
	if got.Status != "build" || !slices.Equal(got.Approved, []string{"script-approval by Jürgen Müller"}) {
		t.Fatalf("status %q approved %q", got.Status, got.Approved)
	}
	// The gate of the next lane reads it on any later entry too: sent back to
	// todo-side work after build and returned, nothing asks for it again
	// unless the approval lane itself was redone.
	if vs := gate.CheckAdvance(env, got, gate.Request{To: "build", Actor: "agent"}); hasCode(vs, gate.CodeNeedsApproval) {
		t.Fatalf("an approved ticket is refused by build: %v", vs.Err())
	}
}

// The cockpit accepts with --force (the human exit is all it overrides):
// that path records the approval the same way.
func TestForcedAcceptRecordsTheApproval(t *testing.T) {
	s, env := approvalBoard(t)
	tk := inApproval(t, s)
	res := mustMove(t, s, env, tk.ID, Request{To: "build", Actor: "Jürgen Müller", Force: true})
	if !hasCode(res.Overrode, gate.CodeNeedsHuman) || hasCode(res.Overrode, gate.CodeNeedsApproval) {
		t.Fatalf("overrode %v", res.Overrode)
	}
	if got, _ := s.Load(tk.ID); !got.ApprovedIn("script-approval") {
		t.Fatalf("approved %q", got.Approved)
	}
}

// Without the approval, the lane refuses: a ticket that skipped the approval
// lane, and an agent's move out of it.
func TestApprovalGateRefusesWithoutAnApproval(t *testing.T) {
	s, env := approvalBoard(t)
	skipped := mk(t, s, map[string]string{
		ticket.FieldStatus: "todo", ticket.FieldGoal: "g", ticket.FieldContext: "c", ticket.FieldDoD: "d", ticket.FieldAssignee: "a",
	})
	res := mustMove(t, s, env, skipped.ID, Request{To: "build", Actor: "a"})
	if !hasCode(res.Refused, gate.CodeNeedsApproval) {
		t.Fatalf("a ticket nobody approved entered build: %v", res.Refused)
	}
	tk := inApproval(t, s)
	res = mustMove(t, s, env, tk.ID, Request{To: "build", Actor: "Jürgen Müller"})
	if !hasCode(res.Refused, gate.CodeNeedsHuman) {
		t.Fatalf("an agent's move out of the approval lane: %v", res.Refused)
	}
	if got, _ := s.Load(tk.ID); len(got.Approved) != 0 {
		t.Fatalf("a refused move wrote approved %q", got.Approved)
	}
}

// A send-back to the approval lane, or before it, takes the approval off:
// the work it approved is being redone. One after it keeps it.
func TestSendBackDropsTheApproval(t *testing.T) {
	s, env := approvalBoard(t)
	tk := inApproval(t, s)
	mustMove(t, s, env, tk.ID, Request{To: "build", Actor: "Jürgen Müller", Interactive: true})
	mustMove(t, s, env, tk.ID, Request{To: "pre-process", Actor: "Jürgen Müller", Force: true})
	mustMove(t, s, env, tk.ID, Request{To: "build", Actor: "Jürgen Müller"})
	if got, _ := s.Load(tk.ID); !got.ApprovedIn("script-approval") {
		t.Fatalf("a send-back after the approval lane dropped it: %q", got.Approved)
	}
	if res := mustMove(t, s, env, tk.ID, Request{To: "script-approval", Actor: "Jürgen Müller"}); len(res.Refused) > 0 {
		t.Fatalf("send-back refused: %v", res.Refused.Err())
	}
	got, _ := s.Load(tk.ID)
	if len(got.Approved) != 0 || got.Doc().Has(ticket.FieldApproved) {
		t.Fatalf("back in the approval lane, approved stays %q", got.Approved)
	}
}

// Two approval lanes keep one entry each; approving the same lane again
// replaces its entry. A lane a person need not release writes none.
func TestApprovalsPerLane(t *testing.T) {
	s, env := approvalBoard(t)
	tk := inApproval(t, s)
	mustMove(t, s, env, tk.ID, Request{To: "build", Actor: "Jürgen Müller", Interactive: true})
	mustMove(t, s, env, tk.ID, Request{To: "pre-process", Actor: "Jürgen Müller", Force: true})
	mustMove(t, s, env, tk.ID, Request{To: "signoff", Actor: "Jürgen Müller", Force: true})
	mustMove(t, s, env, tk.ID, Request{To: "done", Actor: "B", Force: true})
	got, _ := s.Load(tk.ID)
	want := []string{"script-approval by Jürgen Müller", "signoff by B"}
	if !slices.Equal(got.Approved, want) {
		t.Fatalf("approved %q, want %q", got.Approved, want)
	}
}

func hasCode(vs gate.Violations, code string) bool {
	for _, v := range vs {
		if v.Code == code {
			return true
		}
	}
	return false
}
