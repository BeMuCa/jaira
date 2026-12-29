package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/edit"
	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// core/gate words a refusal for the command. On the page the same refusal names
// what to do there; a terminal command stays only where the page has no way.

const pageForce = "drag the card there and press Move anyway"

// pageAt is what the words depend on beside the ticket.
type pageAt struct {
	// onRef: no current file here, so 'jaira set' and 'jaira receipt' refuse.
	onRef bool
	// noRemote: there is nowhere to push a branch.
	noRemote bool
	// owed is the place whose work has no hunt, nil when no place was asked;
	// served is the directory of the served checkout.
	served string
	owed   *gitrepo.Repo
}

// pageWords is vs as the page says it, t being the refused ticket.
func pageWords(vs gate.Violations, lanes *lane.Set, t *ticket.Ticket, at pageAt) gate.Violations {
	h := ticket.Handle(t.ID)
	from, ok := lanes.Get(t.Status)
	signoff := ok && from.RequiresHumanExit
	out := slices.Clone(vs)
	for i, v := range out {
		// swap replaces the message from marker on.
		swap := func(marker, then string) {
			if head, _, ok := strings.Cut(out[i].Message, marker); ok {
				out[i].Message = head + then
			}
		}
		switch v.Code {
		case gate.CodeNotOwner:
			swap(" — ask them", " — ask them, set the assignee in the panel, or "+pageForce)
		case gate.CodeStepNotChosen:
			swap(". Skip to the next step", ". Skip to the next step, or tick the option in the panel under Edit body")
		case gate.CodeNeedsReason:
			swap(": pass --reason", ": give the reason when you move it, or set waiting-on in the panel")
		case gate.CodeNeedsCommits:
			head, branches, elsewhere := strings.Cut(v.Message, ". Commits naming ")
			head, _, cut := strings.Cut(head, " yet. ")
			if !cut {
				break
			}
			named, _, _ := strings.Cut(branches, ": run the move")
			// How the commits of a branch get to where the page reads them.
			bring := func(branch string) string {
				if at.noRemote {
					return "merge " + branch + " into the served checkout, or check it out in a worktree of the ticket"
				}
				return "push " + branch
			}
			own := "its branch"
			if at.noRemote {
				own = "the ticket's branch"
			}
			msg := fmt.Sprintf("%s yet. Commit the change with %s in the message, %s, then press again", head, h, bring(own))
			if !at.onRef {
				msg += fmt.Sprintf(". To record them by hand instead: 'jaira set %s commits=<sha>[,<sha>]'", h)
			} else {
				msg += fmt.Sprintf(". If it is already committed without %s, %s; no commits are recorded then", h, pageForce)
			}
			if elsewhere {
				other := "that branch"
				if at.noRemote {
					_, other, _ = strings.Cut(named, " sit on ")
				}
				msg += ". Commits naming " + named + ": " + bring(other) + ", then press again"
			}
			out[i].Message = msg
		case gate.CodeNeedsReceipt:
			// 'jaira receipt' writes a file, so it refuses without a current one.
			if at.onRef {
				for _, how := range []string{": once its script has run", ": move it back to"} {
					swap(how, ": once its script has run, "+pageForce)
				}
			}
		case gate.CodeNeedsSignal:
			switch {
			// A criterion: the accept dialog or the panel's checklist ticks it.
			case signoff:
				swap(". Satisfy it", ". Tick it in the Accept dialog once you have checked it")
			default:
				swap(". Satisfy it", ". Tick it in the panel once it is met")
			}
			swap(". Add one to the body", ". Add one in the panel, or "+pageForce)
		case gate.CodePlanIncomplete:
			swap(". Do that work", ". Do that work and tick the step in the panel")
		case gate.CodeVerdictSendBack:
			swap("pass --force", pageForce)
		case gate.CodeNeedsBughunt, gate.CodeNeedsClosing, gate.CodeHuntUncommitted:
			const or = " — or, as the person deciding, "
			switch {
			case at.owed == nil:
			case len(at.owed.Revs) > 0:
				swap(or, ". The work without a hunt is on a remote branch: if it is hunted here, push the hunted branch, then press again"+or+pageForce)
			case at.owed.Dir != at.served:
				swap(or, ". The work without a hunt is in "+at.owed.Dir+or+pageForce)
			}
			swap("pass --force", pageForce)
		}
	}
	return out
}

// pageErr says on the page what a write refused for the file's sake: the
// command's words for it name a pull or a restore.
func pageErr(t *ticket.Ticket, err error) error {
	h := ticket.Handle(t.ID)
	var r *edit.Refusal
	switch {
	// The panel ticks on every card; 'jaira dod' refuses one without a current
	// file.
	case errors.As(err, &r) && r.Reason == "after_done_open":
		head, _, _ := strings.Cut(r.Message, " — tick each")
		return &edit.Refusal{Reason: r.Reason, Kind: r.Kind, Message: head + " — tick each step in the panel"}
	case errors.Is(err, ticket.ErrStale), errors.Is(err, ticket.ErrMoved), errors.Is(err, ticket.ErrChanged):
		return fmt.Errorf("%s changed on the remote meanwhile; nothing was written — press again: %w", h, ticket.ErrStale)
	case errors.Is(err, ticket.ErrLeftBehind):
		return fmt.Errorf("%s is filed away, and this card is a copy left behind; nothing was written — remove the file %s by hand: %w", h, t.Path, ticket.ErrLeftBehind)
	case errors.Is(err, refsync.ErrUnsent):
		return fmt.Errorf("%s: a write here has not been sent; nothing was written — it is being sent now; press again: %w", h, refsync.ErrUnsent)
	}
	return err
}
