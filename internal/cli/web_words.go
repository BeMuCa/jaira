package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// core/gate words a refusal for the command. On the page the same refusal names
// what to do there; a terminal command stays only where the page has no way.

const pageForce = "drag the card there and press Move anyway"

// pageWords is vs as the page says it. t is the refused ticket, onRef a ticket
// with no current file here, whose checklists the page cannot tick.
func pageWords(vs gate.Violations, lanes *lane.Set, t *ticket.Ticket, onRef bool) gate.Violations {
	h := ticket.Handle(t.ID)
	from, ok := lanes.Get(t.Status)
	signoff := ok && from.RequiresHumanExit
	out := slices.Clone(vs)
	for i, v := range out {
		// swap replaces the message from marker on.
		swap := func(marker, then string) {
			if head, _, ok := strings.Cut(v.Message, marker); ok {
				out[i].Message = head + then
			}
		}
		switch v.Code {
		case gate.CodeNotOwner:
			swap(" — ask them", " — ask them, set the assignee in the panel, or "+pageForce)
		case gate.CodeStepNotChosen:
			if !onRef {
				swap(". Skip to the next step", ". Skip to the next step, or tick the option in the panel")
			}
		case gate.CodeNeedsReason:
			swap(": pass --reason", ": give the reason when you move it, or set waiting-on in the panel")
		case gate.CodeNeedsCommits:
			head, branches, elsewhere := strings.Cut(v.Message, ". Commits naming ")
			head, _, cut := strings.Cut(head, " yet. ")
			if !cut {
				break
			}
			msg := fmt.Sprintf("%s yet. Commit the change with %s in the message, push its branch and press again. To record them by hand instead: 'jaira set %s commits=<sha>[,<sha>]'", head, h, h)
			if elsewhere {
				named, _, _ := strings.Cut(branches, ": run the move")
				msg += ". Commits naming " + named + ": push that branch, then press again"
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
			swap(". Add one to the body", ". Add one in the panel, or "+pageForce)
		case gate.CodePlanIncomplete:
			if !onRef {
				swap(". Do that work", ". Do that work and tick the step in the panel")
			}
		case gate.CodeVerdictSendBack, gate.CodeNeedsBughunt, gate.CodeHuntUncommitted:
			swap("pass --force", pageForce)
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
