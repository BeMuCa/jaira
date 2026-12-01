package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A handover-branch is read from the ticket ref. One that git would take for an
// option is refused by pull before any git command runs with it.
func TestPullRefusesAHandoverBranchThatIsAnOption(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _, h, _ := handOverSetup(t)
	marker := filepath.Join(filepath.Dir(ada), "ran")
	s, err := ticket.At(ada)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Mutate(h, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldHandoverBranch, "--upload-pack=touch "+marker)
	}); err != nil {
		t.Fatal(err)
	}

	out := pullWorktree(s, h, false)
	if !strings.Contains(out, "is not a branch name; nothing was checked out") {
		t.Errorf("pullWorktree = %q, want the refusal that says it is not a branch name", out)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Errorf("the option-shaped handover-branch ran its command: %s exists", marker)
	}
}

// A take changes the assignee and must leave the handed branch on the ticket,
// because the pull that follows a take checks that branch out.
func TestTakeKeepsTheHandedBranchForThePullThatFollows(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, grace, h, branch := handOverSetup(t)
	if out, err := runAndSend(t, ada, "handover", h, "grace"); err != nil {
		t.Fatalf("handover: %v\n%s", err, out)
	}
	if out, err := runAndSend(t, ada, "take", h); err != nil {
		t.Fatalf("take: %v\n%s", err, out)
	}
	s, err := ticket.At(ada)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	if tk.HandoverBranch != branch {
		t.Errorf("handover-branch %q after take, want %q so the pull after a take finds it (grace %s)", tk.HandoverBranch, branch, grace)
	}
}
