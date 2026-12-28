package cli

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// core/gate words a refusal for the command. On the page the same refusal names
// what to do there; a terminal command stays only where the page has no way.

const pageForce = "drag the card there and press Move anyway"

// writesFile is a command in a refusal that needs a current file here.
var writesFile = regexp.MustCompile(`'jaira (dod|set|receipt) `)

// pageAt is what the words depend on beside the ticket.
type pageAt struct {
	// onRef: no current file here, so the page cannot tick the checklists or
	// move the card.
	onRef bool
	// theirs: only on its ref and somebody else's, so a pull needs --steal.
	theirs bool
	// noRemote: there is nowhere to push a branch.
	noRemote bool
	// owed is the place whose work has no hunt, nil when no place was asked;
	// served is the directory of the served checkout.
	served string
	owed   *gitrepo.Repo
}

// pageWords is vs as the page says it, t being the refused ticket.
func pageWords(vs gate.Violations, lanes *lane.Set, t *ticket.Ticket, at pageAt) gate.Violations {
	onRef := at.onRef
	h := ticket.Handle(t.ID)
	from, ok := lanes.Get(t.Status)
	signoff := ok && from.RequiresHumanExit
	// Such a card cannot be dragged: it has to be pulled first.
	pull, force := "'jaira pull "+h, pageForce
	if at.theirs {
		pull += " --steal"
	}
	pull += "'"
	if onRef {
		force = pull + ", then " + pageForce
	}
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
			swap(" — ask them", " — ask them, set the assignee in the panel, or "+force)
		case gate.CodeStepNotChosen:
			if !onRef {
				swap(". Skip to the next step", ". Skip to the next step, or tick the option in the panel")
			}
		case gate.CodeNeedsReason:
			if onRef {
				swap(": pass --reason", ": "+pull+", then drag the card there and give the reason")
			} else {
				swap(": pass --reason", ": give the reason when you move it, or set waiting-on in the panel")
			}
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
			msg := fmt.Sprintf("%s yet. Commit the change with %s in the message, %s, then press again. To record them by hand instead: 'jaira set %s commits=<sha>[,<sha>]'", head, h, bring(own), h)
			if elsewhere {
				other := "that branch"
				if at.noRemote {
					_, other, _ = strings.Cut(named, " sit on ")
				}
				msg += ". Commits naming " + named + ": " + bring(other) + ", then press again"
			}
			out[i].Message = msg
		case gate.CodeNeedsSignal:
			switch {
			// A criterion: the accept dialog or the panel's checklist ticks it.
			case signoff:
				swap(". Satisfy it", ". Tick it in the Accept dialog once you have checked it")
			case !onRef:
				swap(". Satisfy it", ". Tick it in the panel once it is met")
			}
			if onRef {
				// The panel of such a ticket is read-only.
				swap(", or pass --force", fmt.Sprintf(" ('jaira dod %s --add <criterion>'), or %s", h, force))
			} else {
				swap(". Add one to the body", ". Add one in the panel, or "+force)
			}
		case gate.CodePlanIncomplete:
			if !onRef {
				swap(". Do that work", ". Do that work and tick the step in the panel")
			}
		case gate.CodeVerdictSendBack:
			swap("pass --force", force)
		case gate.CodeNeedsBughunt, gate.CodeHuntUncommitted:
			const or = " — or, as the person deciding, "
			switch {
			case at.owed == nil:
			case len(at.owed.Revs) > 0:
				swap(or, ". The work without a hunt is on a remote branch: if it is hunted here, push the hunted branch, then press again"+or+force)
			case at.owed.Dir != at.served:
				swap(or, ". The work without a hunt is in "+at.owed.Dir+or+force)
			}
			swap("pass --force", force)
		}
		if onRef {
			// These write a current file only, and refuse without one.
			out[i].Message = writesFile.ReplaceAllString(out[i].Message, pull+", then $0")
		}
	}
	return out
}

// pageErr says on the page what a write refused for the file's sake: the
// command's words for it name a pull or a restore.
func pageErr(t *ticket.Ticket, err error) error {
	h := ticket.Handle(t.ID)
	switch {
	case errors.Is(err, ticket.ErrStale):
		return fmt.Errorf("%s changed on the remote meanwhile; nothing was written — press again: %w", h, ticket.ErrStale)
	case errors.Is(err, ticket.ErrLeftBehind):
		return fmt.Errorf("%s is filed away, and this card is a copy left behind; nothing was written — remove the file %s by hand: %w", h, t.Path, ticket.ErrLeftBehind)
	case errors.Is(err, refsync.ErrUnsent):
		return fmt.Errorf("%s: a write here has not been sent; nothing was written — it is being sent now; press again: %w", h, refsync.ErrUnsent)
	}
	return err
}
