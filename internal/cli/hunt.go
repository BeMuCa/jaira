package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/ticket"
)

// huntBrief is all a bug hunter learns about a ticket (PX0WQ0): what to read
// and what counts as a blocker. No title, goal, context or note goes in here —
// a hunter who knows what the change is for reads it the way its author did.
type huntBrief struct {
	Handle string `json:"handle"`
	gitrepo.Plan
	BlockerRule string `json:"blocker_rule"`
	// ClosingLine is the note the hunter ends with, its findings left to fill in.
	ClosingLine string `json:"closing_line,omitempty"`
}

var huntNames = map[string]string{
	gitrepo.ReadFirst:   "first hunt",
	gitrepo.ReadFix:     "fix check",
	gitrepo.ReadClosing: "closing hunt",
}

func newHuntCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "hunt <id>",
		Short: "What a bug hunter reads of a ticket's change: files and commits, not the ticket",
		Long: `Says which reading of the change is due and names its files and commits. It shows
nothing the ticket says about itself, so the hunter reads the code with fresh
eyes. It writes nothing.

read is one of:
  first     nobody has read the change yet: read every file whole
  fix       only what changed since the last reading, and new files whole
  closing   a hunt found a blocker, and its correction is read: read the whole
            change once more
  blocker   the last reading found a blocker that is not corrected yet
  limit     blockers are still found after ` + fmt.Sprint(gitrepo.MaxHuntReads) + ` readings: the teamlead or a person
            decides first, with a note 'decision (<who> <date>): hunt: ...',
            <who> starting with teamlead or with a person's name
  commit    a file of the change is edited and not committed, and only commits
            are read: commit it first
  missing   no commit of the ticket in this checkout changes code: it is not
            committed, on another branch or in another repository, or the ticket
            changes none
  nothing   everything is read

Files changed and not committed are listed apart: no reading covers them.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			t, _, err := s.LoadAnywhere(args[0])
			if err != nil {
				return err
			}
			mates, err := shipMates(s, t)
			if err != nil {
				return err
			}
			plan, err := (&gitrepo.Repo{Dir: s.WorkTree()}).HuntPlan(t, mates...)
			if err != nil {
				return err
			}
			b := huntBrief{Handle: ticket.Handle(t.ID), Plan: plan, BlockerRule: ticket.BlockerRule(t)}
			if name := huntNames[plan.Read]; name != "" {
				b.ClosingLine = fmt.Sprintf("bughunt: done at %s - %s, <n> findings (<n> change, <n> of them blockers, <n> pre-existing); concurrency, error paths, input, permissions checked; files: %s",
					plan.Head[:min(9, len(plan.Head))], name, gitrepo.JoinHuntFiles(plan.Files))
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), b)
			}
			printHunt(cmd.OutOrStdout(), b)
			return nil
		},
	}
}

func printHunt(w io.Writer, b huntBrief) {
	fmt.Fprintf(w, "read: %s\nreadings so far: %d\nblocker rule: %s\n", b.Read, b.Reads, b.BlockerRule)
	list := func(head string, items []string) {
		if len(items) == 0 {
			return
		}
		fmt.Fprintf(w, "\n%s\n", head)
		for _, i := range items {
			fmt.Fprintf(w, "  %s\n", i)
		}
	}
	list("read whole:", b.Whole)
	list(fmt.Sprintf("read what changed (git diff %s -- ':(top)<file>'):", b.Since), b.Diff)
	list("deleted by the change (git log -p --format=%H -- ':(top)<file>'):", b.Deleted)
	list("commits of the change:", b.Commits)
	list("not committed, so not read:", b.Uncommitted)
	if b.ClosingLine != "" {
		fmt.Fprintf(w, "\nyour last note, filled in:\n  %s\n", b.ClosingLine)
	}
}
