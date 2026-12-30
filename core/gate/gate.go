// Package gate holds the rules about when a ticket may move.
//
// These are pure functions over already-loaded state, deliberately separated
// from the store. Two reasons: they can be unit-tested without touching a
// filesystem, and there is exactly one file to change when a rule changes — the
// CLI and the TUI both call in here rather than each carrying their own copy,
// which is the only way "enforced identically by both interfaces" is true rather
// than merely intended.
package gate

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Violation codes. Agents branch on these, so they are stable strings rather
// than prose that might be reworded.
const (
	CodeMissingField   = "missing_field"
	CodeBlocked        = "blocked"
	CodeUnknownLane    = "unknown_lane"
	CodeNoSuchLane     = "no_such_lane"
	CodeMissingOutcome = "missing_outcome"
	CodeNeedsSignal    = "needs_nonmodel_signal"
	CodeNeedsQuestion  = "needs_question"
	CodeNeedsReason    = "needs_blocked_reason"
	CodeNeedsCommits   = "needs_commits"
	CodeSelfBlock      = "self_block"
	// CodeWaitsOnPR: a pull request in blocked-by (pr#<n>) has not merged.
	CodeWaitsOnPR       = "waits_on_pr"
	CodeMissingProduces = "missing_lane_output"
	CodePlanIncomplete  = "plan_incomplete"
	CodeNeedsHuman      = "needs_human"
	CodeStepNotChosen   = "step_not_chosen"
	CodeNotOwner        = "not_owner"
	CodeNeedsReceipt    = "needs_receipt"
	CodeMaxRounds       = "max_rounds"
	CodeVerdictSendBack = "verdict_sends_back"
	CodeNeedsBughunt    = "needs_bughunt"
	CodeHuntUncommitted = "hunt_uncommitted"
	CodeNeedsClosing    = "needs_closing_hunt"
	CodeOpenBlocker     = "open_blocker"
	// CodeNeedsApproval: the lane requires-approval of a lane the ticket
	// was never let out of by a person.
	CodeNeedsApproval = "needs_approval"
	// CodeNeedsRedTest and CodeShortPathJump: the short path leaves lanes out,
	// and what is left of it is walked in full.
	CodeNeedsRedTest  = "needs_red_test"
	CodeShortPathJump = "short_path_jump"
)

// Violation is one reason a move was refused. Field is set when the fix is to
// supply a value, so an agent can act on it without parsing the message.
type Violation struct {
	Code    string `json:"code"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
	// ByMandate marks a person's checkpoint that --force opens to the teamlead
	// accepting for them.
	ByMandate bool `json:"-"`
}

func (v Violation) String() string { return v.Message }

// Violations is an ordered set of refusals.
type Violations []Violation

func (vs Violations) Err() error {
	if len(vs) == 0 {
		return nil
	}
	parts := make([]string, 0, len(vs))
	for _, v := range vs {
		parts = append(parts, "  - "+v.Message)
	}
	return fmt.Errorf("refused:\n%s", strings.Join(parts, "\n"))
}

// Fields lists the field names that need filling in.
func (vs Violations) Fields() []string {
	var out []string
	for _, v := range vs {
		if v.Field != "" {
			out = append(out, v.Field)
		}
	}
	sort.Strings(out)
	return out
}

// PromotionFields are required before a ticket may leave the backlog.
//
// The point of the gate is that capture should be frictionless while execution
// should not be: anything can be thrown into the backlog, but nothing starts
// without a goal, a definition of done, the context it came from, and a human
// who owns the outcome. Acquiring those is the price of admission to a run.
var PromotionFields = []string{
	ticket.FieldGoal,
	ticket.FieldDoD,
	ticket.FieldContext,
	ticket.FieldAssignee,
}

// Request describes a proposed move.
type Request struct {
	To string

	// Question accompanies a move into a lane that requires one.
	Question string

	// Reason accompanies a move into a lane that will not take a ticket without
	// knowing what it is waiting on.
	Reason string

	// ForAgent marks a move an agent makes, at a terminal or not: ByPerson
	// then only says whom it is recorded as, and no person's checkpoint opens.
	ForAgent bool

	// IsActing reports that the person is away and has the mandate on. ByMandate
	// is the same for a move without --force.
	IsActing bool

	// Actor is who is performing the move.
	Actor string

	// ActorAliases are the other names that mean the same person as Actor: a
	// git user.email as well as a user.name, a work address as well as a
	// personal one. A person is not one string, and the ownership rail below
	// compares strings — without this, your own tickets read as someone
	// else's and every move needs --force, which trains the override rather
	// than protecting anything. Callers fill it from identity.Aliases; empty
	// means "Actor is the only name I go by".
	ActorAliases []string

	// Interactive marks a move a person made by hand, in the board. It is the
	// only distinction available that an agent cannot simply assert: an agent
	// drives the CLI, and cannot press a key in someone's terminal. Lanes that
	// require a human to release a ticket rely on it.
	Interactive bool

	// Landed marks a move core/move put into an earlier lane than the one asked
	// for, because the ticket left the short path. The lane it leaves passed the
	// work, so this is no send-back of that lane and max-rounds does not count it.
	Landed bool

	// ByPerson marks a move a person made — in the board, or typed at a
	// terminal. It opens no gate a person's hand is needed for (Interactive
	// does that); it only exempts the move from a loop lane's max-rounds,
	// because that limit exists to hand the decision to a person, and this
	// move is that person deciding.
	ByPerson bool

	// ByMandate marks the teamlead's move for a person who is away and let it
	// accept for them (core/away). It opens the lane the work is accepted in,
	// into the terminal lane alone, and only for what mandateOwes finds whole.
	ByMandate bool

	// OwnNames are the names whose tickets the mandate covers: identity.Own, for
	// Actor and ActorAliases follow the people list, which others write too. None is
	// empty.
	OwnNames []string

	// NewAssignee accompanies a move that also hands the ticket to someone
	// else. A hand-over is always allowed, regardless of who currently owns
	// the ticket — otherwise an absent owner could freeze it forever.
	NewAssignee string
}

// isActor reports whether who is the person making this request, under any of
// the names they go by.
func (r Request) isActor(who string) bool {
	who = strings.TrimSpace(who)
	if who == "" {
		return false
	}
	if strings.EqualFold(who, strings.TrimSpace(r.Actor)) {
		return true
	}
	for _, a := range r.ActorAliases {
		if strings.EqualFold(who, strings.TrimSpace(a)) {
			return true
		}
	}
	return false
}

// Env is the surrounding state a decision needs.
type Env struct {
	Lanes *lane.Set

	// People is the board's people list. A refusal names a person under the
	// jaira name the list gives them, the name 'jaira list' shows; nil names
	// them as the ticket stores them.
	People *people.List
	// All is every ticket, used to evaluate blockers. Only id and status are read.
	All []*ticket.Ticket

	// DeriveCommits works out which commits carry a ticket, by asking git,
	// when the ticket records none of its own. It is injected rather than
	// this package importing core/gitrepo directly, so gate stays the pure,
	// filesystem-free package its doc comment promises and its tests can keep
	// building Env without a git repository on disk. nil means no derivation
	// is on offer, and the requires-commits refusal below stands exactly as
	// it did before this existed.
	DeriveCommits func(t *ticket.Ticket) []string

	// CommitsElsewhere names the branches holding commits that name the
	// ticket where DeriveCommits, which reads only what HEAD reaches, found
	// none: the refusal then says where the work is instead of telling the
	// person to commit what they already committed. Injected for the same
	// reason DeriveCommits is; nil, or nothing found, leaves the refusal as
	// it read before.
	CommitsElsewhere func(t *ticket.Ticket) []string

	// Satisfied answers whether a ticket that is not in All has nevertheless
	// been finished and filed away — in the logbook, or in the archive in a
	// terminal lane. It is injected for the same reason DeriveCommits is:
	// finding that out means reading directories, and this package stays
	// free of the filesystem.
	//
	// Without it, a dependency that completed and was filed read as "does not
	// exist in this store" and blocked the ticket waiting on it forever —
	// finishing the blocker was the thing that broke the board. nil keeps the
	// old behaviour, which is right for a caller that has no store.
	Satisfied func(id string) bool

	// PR answers a blocked-by entry pr#<n>: whether pull request n is
	// merged, and what the ticket waits on while it is not. Injected for the
	// same reason DeriveCommits is — answering it means asking gh or glab.
	// nil leaves every pr#<n> waiting: starting work before its pull request
	// merged is worse than waiting a round longer.
	PR func(n int) PRWait

	// Hunt reports whether a ticket changed code and what its newest bug
	// hunt says about HEAD. Injected for the same reason DeriveCommits is:
	// answering it means asking git. It is called only for a move into a
	// lane a person releases, on a board that runs hunts; nil means no
	// check, which is right for a caller without a repository.
	Hunt func(t *ticket.Ticket) HuntReport

	// Outgrown says why a ticket's change is no longer one for the short
	// path, "" while it is. core/move asks it, not CheckAdvance: a change that
	// outgrew the path is no refusal, the ticket goes on along the full one.
	// nil means no check, which is right for a caller without a repository.
	Outgrown func(t *ticket.Ticket) (string, error)
}

// HuntReport is what Env.Hunt answers. State is the newest finished hunt's
// state as 'jaira show --brief' reports it (ok, fail, unknown, skipped), and
// empty when no hunt finished.
type HuntReport struct {
	CodeChanged bool
	State       string
	At          string
	Head        string
	// ClosingDue: a hunt found a blocker and no closing hunt ran since.
	ClosingDue bool
	// Open: the newest hunt found a blocker nobody settled.
	Open bool
}

// IsPersons reports a move a person makes, the only one that may go past a
// person's checkpoint.
func (r Request) IsPersons() bool { return r.Interactive || r.ByPerson && !r.ForAgent }

// owns reports a ticket of the person themselves, by the names this computer
// holds for them: the mandate covers no other.
func (r Request) owns(t *ticket.Ticket) bool {
	return slices.ContainsFunc(r.OwnNames, func(n string) bool {
		return strings.EqualFold(strings.TrimSpace(n), strings.TrimSpace(t.Assignee))
	})
}

// CheckAdvance decides whether t may move to req.To.
func CheckAdvance(env Env, t *ticket.Ticket, req Request) Violations {
	var vs Violations

	target, ok := env.Lanes.Get(req.To)
	if !ok {
		return append(vs, Violation{
			Code:    CodeNoSuchLane,
			Message: fmt.Sprintf("no lane %q is installed; available lanes: %s", req.To, strings.Join(env.Lanes.IDs(), ", ")),
		})
	}

	// A ticket sitting in a lane this installation does not know about has no
	// contract to enforce, so moving it either way is refused rather than
	// guessed at. Obtaining the lane file is the fix.
	if _, known := env.Lanes.Get(t.Status); !known && t.Status != "" {
		vs = append(vs, Violation{
			Code:    CodeUnknownLane,
			Message: fmt.Sprintf("ticket is in unrecognized lane %q; install that lane file before moving it", t.Status),
		})
		return vs
	}

	from := env.Lanes.Index(t.Status)
	to := env.Lanes.Index(req.To)

	// A ticket belongs to its assignee: two teammates working the same board
	// should almost never edit the same ticket. This is a client-side guard
	// rail, not a lock — it refuses a write here, in this binary, but does not
	// touch the merge rules, which still apply once a file has more than one
	// version.
	//
	// Three things make it not a trap: the human checkpoint lanes are exempt,
	// since reviewing and signing off someone else's work is their entire
	// purpose; a hand-over (NewAssignee) is always allowed, so a ticket is
	// never frozen by an owner who no longer answers; and a ticket with no
	// assignee belongs to nobody and is writable by anyone.
	if owner := strings.TrimSpace(t.Assignee); owner != "" &&
		!req.isActor(owner) &&
		strings.TrimSpace(req.NewAssignee) == "" {
		checkpoint := false
		if cur, ok := env.Lanes.Get(t.Status); ok && (cur.RequiresQuestion || cur.RequiresHumanExit) {
			checkpoint = true
		}
		if !checkpoint {
			vs = append(vs, Violation{
				Code: CodeNotOwner,
				Message: fmt.Sprintf(
					"%s belongs to %s — ask them, take it over with 'jaira set %s assignee=<you>', or override with --force",
					ticket.Handle(t.ID), env.People.Canonical(owner), ticket.Handle(t.ID)),
			})
		}
	}

	// enteringSpecifiedZone is the moment work becomes real: a ticket crossing
	// from a lane where specification is optional into the first lane that
	// requires it. It fires once per crossing, not on every move inside the
	// zone, because re-running it there would start refusing moves that work
	// today.
	//
	// boundary is the display position of the first installed lane that
	// declares requires-specified. If no installed lane declares one — an old
	// or hand-built lane set — the gate fails closed rather than open: it falls
	// back to today's rule, leaving a lane literally named "backlog", so an
	// unspecified ticket still cannot walk into a working lane.
	boundary := specifiedBoundary(env.Lanes.Lanes)
	var enteringSpecifiedZone bool
	if boundary >= 0 {
		enteringSpecifiedZone = from < boundary && to >= boundary
	} else {
		enteringSpecifiedZone = t.Status == "backlog" && req.To != "backlog"
	}
	// The dependency check guards starting work, and parking a ticket is the
	// opposite of that: a lane that demands a blocked reason exists to hold
	// tickets whose blockers are unresolved, so refusing entry on those very
	// blockers would lock the one ticket the lane is for out of it.
	parking := target.RequiresBlockedReason

	if enteringSpecifiedZone {
		vs = append(vs, missingPromotionFields(t)...)
		if !parking {
			vs = append(vs, blockedBy(env, t)...)
		}
	}

	// Any move that starts work also respects dependencies, not just the first.
	if to > from && !enteringSpecifiedZone && !parking {
		vs = append(vs, blockedBy(env, t)...)
	}

	// A step a ticket did not opt into is not part of its path. Moving into it is
	// refused rather than silently allowed, because a ticket sitting in a step it
	// was never meant to enter is exactly the confusion the board exists to
	// prevent — and moving past it is free, which is the point.
	if target.RequiresOption != "" && !t.OptionSet(target.RequiresOption) {
		vs = append(vs, Violation{
			Code: CodeStepNotChosen,
			Message: fmt.Sprintf(
				"this ticket does not use the %q step: its Options checklist does not tick %q. Skip to the next step, or tick the option with 'jaira dod %s --option %s'",
				target.ID, target.RequiresOption, ticket.Handle(t.ID), ticket.ShellWord(target.RequiresOption)),
		})
	}

	if target.LeftOut(t) {
		vs = append(vs, Violation{
			Code: CodeStepNotChosen,
			Message: fmt.Sprintf(
				"%s is on the short path (%s), which leaves %q out: go on to the next lane, or put the ticket back on the full path with 'jaira set %s %s='",
				ticket.Handle(t.ID), t.ShortPath, target.ID, ticket.Handle(t.ID), ticket.FieldShortPath),
		})
	}

	// A lane that needs a person's approval reads it off the ticket, where
	// the move out of the approving lane wrote it. This very move counts when
	// it is that exit: leaving the approving lane forward, which needs_human
	// below holds to a person's hand.
	if a := target.RequiresApproval; a != "" && !t.ApprovedIn(a) {
		src, ok := env.Lanes.Get(a)
		exiting := ok && src.RequiresHumanExit && t.Status == a && to > from
		if !exiting {
			vs = append(vs, Violation{
				Code:  CodeNeedsApproval,
				Field: ticket.FieldApproved,
				Message: fmt.Sprintf(
					"lane %q needs a person's approval from %q, and %s has none: a person accepts it there, which writes 'approved: %s by <person>'",
					target.ID, a, ticket.Handle(t.ID), a),
			})
		}
	}

	if target.RequiresQuestion && strings.TrimSpace(req.Question) == "" && strings.TrimSpace(t.Question) == "" {
		vs = append(vs, Violation{
			Code:    CodeNeedsQuestion,
			Field:   ticket.FieldQuestion,
			Message: fmt.Sprintf("lane %q needs the question that is blocking progress", target.ID),
		})
	}

	// Parking a ticket is the cheapest move on the board and the easiest to
	// forget, so the lane that does it is the one that asks why. blocked-by
	// already answers it when the blocker is another ticket, and is accepted
	// here rather than demanding the same thing be typed out twice.
	if target.RequiresBlockedReason && strings.TrimSpace(req.Reason) == "" &&
		strings.TrimSpace(t.BlockedReason) == "" && len(t.BlockedBy) == 0 {
		vs = append(vs, Violation{
			Code:  CodeNeedsReason,
			Field: ticket.FieldBlockedReason,
			Message: fmt.Sprintf(
				"lane %q needs to know what %s is waiting on: pass --reason \"<what>\", or record the blocking ticket with 'jaira set %s blocked-by=<id>'",
				target.ID, ticket.Handle(t.ID), ticket.Handle(t.ID)),
		})
	}

	if target.RequiresOutcome && !t.Outcome.Filled() {
		for _, f := range []struct {
			name, val string
		}{
			{ticket.FieldOutcomeWhat, t.Outcome.What},
			{ticket.FieldOutcomeWhy, t.Outcome.Why},
			{ticket.FieldOutcomeResolves, t.Outcome.Resolves},
		} {
			if strings.TrimSpace(f.val) == "" {
				vs = append(vs, Violation{
					Code:    CodeMissingOutcome,
					Field:   f.name,
					Message: fmt.Sprintf("lane %q requires %s to be filled in", target.ID, f.name),
				})
			}
		}
	}

	// Accepted work must be checkable: a lane that demands commits refuses a
	// ticket that names none, because the diff shown at review and recalled
	// months later is the diff of exactly these commits. The requirement sits
	// here at the accepting lane rather than on the implementing lane's way
	// out, so work can move through review before it is committed.
	//
	// A ticket recording no commits of its own is given one more chance
	// before it is refused: DeriveCommits asks git directly. Explicit always
	// wins over derived, so this only runs when t.Commits is empty, and an
	// empty or nil result — no derivation on offer, or git found nothing —
	// lands on exactly today's refusal with today's message. The gate records
	// nothing on the ticket itself; stamping what was found happens at the
	// moment the ticket actually leaves the board.
	if target.RequiresCommits && len(t.Commits) == 0 {
		var derived []string
		if env.DeriveCommits != nil {
			derived = env.DeriveCommits(t)
		}
		if len(derived) == 0 {
			var elsewhere []string
			if env.CommitsElsewhere != nil {
				elsewhere = env.CommitsElsewhere(t)
			}
			vs = append(vs, Violation{
				Code:  CodeNeedsCommits,
				Field: ticket.FieldCommits,
				// The message leads with the normal path rather than the escape
				// hatch. Now that the list is derived, being told to transcribe
				// shas by hand is the very habit this stopped requiring — and a
				// refusal that names only the manual fix teaches the manual fix.
				// What actually went wrong is that git cannot see this ticket in
				// any commit yet, so that is what is said first.
				Message: fmt.Sprintf(
					"lane %q requires the commits that carry this change, and git has none for %s yet. Commit the change with the ticket file alongside it, or name %s in the commit message, and the list fills itself in. Code in another repository: pass --commits-from <a directory in it> on the move. To record it by hand instead: 'jaira set %s commits=<sha>[,<sha>]', or pass --commits on the move",
					target.ID, ticket.Handle(t.ID), ticket.Handle(t.ID), ticket.Handle(t.ID)) + onBranches(t, elsewhere),
			})
		}
	}

	// A model must not be able to certify its own work as finished on its own
	// say-so, so a terminal lane requires the definition of done to be met.
	//
	// There used to be a --signal escape hatch here that took free text as
	// "evidence" and never checked it, which meant an agent could close any
	// ticket by typing a sentence. It was removed rather than repaired: the
	// review lane is where a human actually looks at the work, and --force
	// remains for a deliberate override, recorded on the ticket.
	if target.RequiresNonModelSignal {
		complete, remaining := t.DoDComplete()
		if !complete {
			if len(remaining) > 0 {
				for i, it := range t.DoDItems {
					// Settled, not Checked: a superseded criterion is retired, and
					// naming it here would ask for work that was explicitly dropped.
					if it.Settled() {
						continue
					}
					vs = append(vs, Violation{
						Code:  CodeNeedsSignal,
						Field: ticket.FieldDoD,
						Message: fmt.Sprintf(
							"the definition of done is not met: criterion %d (%q) is still open. Satisfy it, mark it with 'jaira dod %s %d --done', then try this move again",
							i+1, it.Text, ticket.Handle(t.ID), i+1),
					})
				}
			} else {
				vs = append(vs, Violation{
					Code: CodeNeedsSignal,
					Message: fmt.Sprintf(
						"lane %q cannot be entered on a model's own assessment, and this ticket has no definition-of-done checklist to satisfy. Add one to the body, or pass --force to override deliberately",
						target.ID),
				})
			}
		}
	}

	// A lane that stops for a human stops for a human. Without this the review
	// step is decorative: the agent that did the work would decide its own work
	// passed review, which is the one judgement it is least able to make.
	//
	// Sending work back to an earlier lane decides nothing — it is the opposite
	// of accepting it — so only a move forward is refused. The
	// alternative was --force for every send-back, and --force switches off
	// every other refusal along with this one.
	if cur, ok := env.Lanes.Get(t.Status); ok && cur.RequiresHumanExit && to > from && !req.Interactive {
		if Accepts(env.Lanes, t.Status, target.ID, req.ByMandate) {
			vs = append(vs, mandateOwes(env, t, cur, target, req)...)
		} else {
			v := needsHuman(cur)
			v.ByMandate = req.owns(t) && Accepts(env.Lanes, t.Status, target.ID, req.IsActing)
			vs = append(vs, v)
		}
	}

	// A person's lane holds only if nobody can walk past it either: a move from
	// an earlier lane to a later one would leave it never entered, and so never
	// left by a person.
	if !req.IsPersons() && !parking {
		vs = append(vs, passedHumanLanes(env.Lanes, t, to)...)
	}

	// A loop lane that keeps finding more stops after max-rounds send-backs in
	// a row and hands the next decision on: to the teamlead that started the
	// worker, where there is one, and to a person otherwise or when the
	// teamlead cannot take it. Only a lane's own
	// send-back is counted and refused: a person sending work back is the
	// decision this limit exists to bring about, and so is the hand-off into
	// a lane a person answers in — the very move the refusal prescribes,
	// which on a board drawing that lane earlier is itself a send-back.
	if cur, ok := env.Lanes.Get(t.Status); ok && !req.Interactive && !req.ByPerson &&
		!req.Landed && !target.AsksPerson() && env.Lanes.SendsBack(t.Status, req.To) {
		if left, limited := cur.RoundsLeft(t); limited && left == 0 {
			where := "the lane a person answers in"
			if p := env.Lanes.PersonLane(cur); p != "" {
				where = fmt.Sprintf("%q", p)
			}
			vs = append(vs, Violation{
				Code: CodeMaxRounds,
				Message: fmt.Sprintf(
					"lane %q has sent %s back %d times in a row, its max-rounds: the teamlead decides now, or a person. Started with a parent session, leave it here, set the question with 'jaira set %s question=\"<this round's findings; is the definition of done wrong, or does the loop never end?>\"' and send it to that session; without one, move it to %s with --question and the same text. Whoever decides gives the loop its rounds back with 'jaira set %s back-count=0' and sends it back; --force does not",
					cur.ID, ticket.Handle(t.ID), t.BackCount, ticket.Handle(t.ID), where, ticket.Handle(t.ID)),
			})
		}
	}

	// The plan and the definition of done are not independent. The plan is the
	// method — write the spec, design it, implement it — and the criteria cannot
	// have been met while the work that meets them is still under way. A ticket
	// accepted with "implement" unfinished is the "I thought it was built, only
	// the design was done" failure the board exists to prevent, so a terminal
	// lane refuses it rather than merely noting it.
	//
	// It applies at terminal lanes, and on an agent's move into the lane a
	// person accepts in (signoff): refused only at the terminal lane, the open
	// step reached the person at acceptance — the accept button failed in
	// their hands, for work the agent could still have finished. Only that
	// lane: a person's checkpoint earlier in the order (a plan approval before
	// the work) sees the plan open by design, and a lane that only takes a
	// question is asked mid-work. Before acceptance a plan is expected to be
	// in progress.
	//
	// The refusal names the step and the command that clears it. An agent reads
	// this and can act on it; a message that only states what is wrong leaves it
	// guessing at what to do next.
	if target.Terminal || (acceptsWork(env.Lanes, target) &&
		t.Status != target.ID && !req.Interactive && !req.ByPerson) {
		if complete, _ := t.PlanComplete(); !complete {
			for i, it := range t.PlanItems {
				if it.Settled() {
					continue
				}
				vs = append(vs, Violation{
					Code: CodePlanIncomplete,
					Message: fmt.Sprintf(
						"the plan is not finished: step %d (%q) is still open. Do that work, mark it with 'jaira dod %s %d --done --plan', then try this move again",
						i+1, it.Text, ticket.Handle(t.ID), i+1),
				})
			}
		}
	}

	// The lane being left must have produced what it promised, so a pipeline
	// step cannot be skipped by simply advancing past it. Parking is exempt for
	// the same reason as the dependency check above: a ticket stopped mid-work
	// has not produced its lane's output yet — that is what stopped it — and it
	// returns to the lane it left, so nothing is being skipped.
	if cur, ok := env.Lanes.Get(t.Status); ok && to > from && !parking {
		for _, f := range OutputOwed(cur, t) {
			vs = append(vs, Violation{
				Code:    CodeMissingProduces,
				Field:   f,
				Message: fmt.Sprintf("lane %q declares it produces %s, which is still empty", cur.ID, f),
			})
		}
	}

	// A receipt says a side effect of this round happened, so a lane that
	// sends or uploads holds the ticket until it says so. It is checked per
	// round: last round's receipt does not let this round's send go unrecorded.
	if cur, ok := env.Lanes.Get(t.Status); ok && to > from && !parking && cur.ReceiptRequired && !skipped(cur, t) && !HasReceipt(t, cur.ID) {
		vs = append(vs, Violation{
			Code:    CodeNeedsReceipt,
			Field:   ReceiptField(cur.ID),
			Message: fmt.Sprintf("lane %q needs a receipt for round %d before the ticket can leave it: once its script has run, write 'jaira receipt %s <result>' (key %s)", cur.ID, ticket.CurrentRound(t), ticket.Handle(t.ID), ReceiptKey(t, cur.ID)),
		})
	}

	// A parked ticket goes back to work from the lane it parked from, so the
	// move out of the parking lane is judged against that lane's receipt: else
	// send -> blocked -> human leaves the send unrecorded.
	if cur, ok := env.Lanes.Get(t.Status); ok && cur.RequiresBlockedReason && !parking {
		if pf, ok := env.Lanes.Get(docScalar(t, ticket.FieldParkedFrom)); ok && to > env.Lanes.Index(pf.ID) && pf.ReceiptRequired && !skipped(pf, t) && !HasReceipt(t, pf.ID) {
			vs = append(vs, Violation{
				Code:    CodeNeedsReceipt,
				Field:   ReceiptField(pf.ID),
				Message: fmt.Sprintf("%s was parked from lane %q, which needs a receipt for round %d before the ticket can move past it: move it back to %s, run its script there and write 'jaira receipt %s <result>' (key %s)", ticket.Handle(t.ID), pf.ID, ticket.CurrentRound(t), pf.ID, ticket.Handle(t.ID), ReceiptKey(t, pf.ID)),
			})
		}
	}

	if t.Bugfix() && t.Status != target.ID && !req.Interactive {
		vs = append(vs, shortPathOwes(env.Lanes, t, target)...)
	}

	// A ticket that changed code reaches the lane a person releases only
	// with a bug hunt that covers HEAD. Before this the gate never read the
	// hunt: a commit after the last hunt changed the hunted files and the
	// ticket still landed in sign-off, its hunt reading fail. The human lane
	// is not guarded — it takes questions, testing's max-rounds escape among
	// them — and neither is a board without a lane that owes hunt-verdict:
	// it never runs hunts, and demanding one there would refuse every move.
	if target.RequiresHumanExit && t.Status != target.ID && !req.Interactive &&
		env.Hunt != nil && env.Lanes.RunsHunts(t) {
		vs = append(vs, huntAgainstMove(env.Hunt(t), t, target)...)
	}

	// A verdict says which way the ticket goes, and the move must go that way.
	// Nothing else read the field before: a review that wrote "send back"
	// still saw its ticket land in sign-off, in front of a person, unapproved.
	// Only a lane that declares its words is read, and only its send-back
	// word refuses. A move made in the board is a person deciding.
	if !req.Interactive && !target.RequiresBlockedReason {
		vs = append(vs, verdictAgainstMove(env.Lanes, t, target)...)
	}

	return vs
}

// asAPerson tells a person who is refused all the same what to change: a
// command counts as theirs only with the terminal on both ends and no agent's
// session variables set.
const asAPerson = "A person runs it at a terminal of their own, not inside an agent's session, without a pipe or redirect"

func needsHuman(cur *lane.Lane) Violation {
	return Violation{
		Code: CodeNeedsHuman,
		Message: fmt.Sprintf(
			"lane %q is a human checkpoint: open the board and sign this off, or accept it there. An agent cannot move a ticket on from it, only back to an earlier lane. An agent's --force opens it only while the person is away with 'jaira mandate' on. "+asAPerson+", with --force",
			cur.ID),
	}
}

// passedHumanLanes refuses a move to position to that goes past a lane only a
// person may leave, on the ticket's path and not yet approved. A parked ticket
// counts from the lane it was parked from, that lane included: it has not left
// it. Where nobody knows that lane, every such lane before the target counts.
func passedHumanLanes(lanes *lane.Set, t *ticket.Ticket, to int) Violations {
	came := lanes.CameTo(t)
	start := lanes.Index(came) + 1
	if came != t.Status {
		start = max(lanes.Index(came), 0)
	}
	var vs Violations
	for i := start; i < to; i++ {
		l := lanes.Lanes[i]
		if !l.RequiresHumanExit || !l.OnPath(t) || t.ApprovedIn(l.ID) {
			continue
		}
		vs = append(vs, Violation{
			Code: CodeNeedsHuman,
			Message: fmt.Sprintf(
				"this move goes past lane %q, a human checkpoint: move the ticket into it, and a person moves it on from there. An agent's --force does not change that. "+asAPerson,
				l.ID),
		})
	}
	return vs
}

// Holds reports whether the refusals stop the move. force overrides them all,
// except that a person's checkpoint opens only to a person, and to the teamlead
// accepting while they are away with the mandate on.
func (vs Violations) Holds(force, isPerson bool) bool {
	return len(vs) > 0 && (!force ||
		!isPerson && slices.ContainsFunc(vs, func(v Violation) bool { return v.Code == CodeNeedsHuman && !v.ByMandate }))
}

// Accepts reports whether a move from one lane to another is one the mandate
// covers: out of the lane a person accepts work in, into the terminal one. A
// person's checkpoint before the work, or one that asks, is none.
func Accepts(lanes *lane.Set, from, to string, byMandate bool) bool {
	target, known := lanes.Get(to)
	return byMandate && known && target.Terminal && AwaitsAcceptance(lanes, from)
}

// AwaitsAcceptance reports whether a ticket in the lane id waits for a person to
// accept its work.
func AwaitsAcceptance(lanes *lane.Set, id string) bool {
	l, ok := lanes.Get(id)
	return ok && acceptsWork(lanes, l)
}

// mandateOwes is what keeps the teamlead from accepting t for a person who is
// away. It holds more than a person's own hand has to: nobody looks again. The CI
// is asked where the work arrives, by 'jaira roles pr-gate --merge'.
func mandateOwes(env Env, t *ticket.Ticket, cur, target *lane.Lane, req Request) Violations {
	var vs Violations
	h := ticket.Handle(t.ID)
	owes := func(code, field, format string, args ...any) {
		vs = append(vs, Violation{Code: code, Field: field, Message: fmt.Sprintf(format, args...) + "; it waits for the person"})
	}
	if !req.owns(t) {
		owner := env.People.Canonical(t.Assignee)
		if owner == "" {
			owner = "nobody"
		}
		owes(CodeNotOwner, "", "%s belongs to %s, and the mandate covers only the tickets of the person who gave it (if that is a name of theirs too, they add it as a line to ~/.jaira/identity)", h, owner)
	}
	if strings.TrimSpace(t.Question) != "" {
		owes(CodeNeedsHuman, ticket.FieldQuestion, "%s carries an open question", h)
	}
	if complete, _ := t.DoDComplete(); !complete && !target.RequiresNonModelSignal {
		owes(CodeNeedsSignal, ticket.FieldDoD, "the definition of done of %s is not met", h)
	}
	reviewed := false
	for _, l := range env.Lanes.Lanes[:env.Lanes.Index(cur.ID)] {
		if l.Context != lane.ContextFresh || !l.OnPath(t) {
			continue
		}
		reviewed = true
		for _, f := range OutputOwed(l, t) {
			owes(CodeMissingProduces, f, "lane %q, the review by a fresh agent, still owes %s", l.ID, f)
		}
		if slices.Contains(l.OutputProduces, ticket.FieldReviewVerdict) && t.ReviewVerdict != "" && t.ReviewRound != ticket.CurrentRound(t) {
			owes(CodeMissingProduces, ticket.FieldReviewVerdict, "the verdict of lane %q is not from round %d, the one %s is in", l.ID, ticket.CurrentRound(t), h)
		}
	}
	if !reviewed {
		owes(CodeNeedsHuman, "", "no fresh agent reviews %s on this board", h)
	}
	if NamesBlocker(t) {
		owes(CodeVerdictSendBack, ticket.FieldReviewGaps, "the review of %s names a blocker", h)
	}
	if env.Hunt != nil && env.Lanes.RunsHunts(t) {
		vs = append(vs, huntAgainstMove(env.Hunt(t), t, target)...)
	}
	return vs
}

// NamesBlocker reports a review whose gaps carry a blocker line.
func NamesBlocker(t *ticket.Ticket) bool {
	for _, line := range strings.Split(t.ReviewGaps, "\n") {
		if strings.HasPrefix(strings.ToLower(strings.TrimLeft(line, " \t-*•")), "blocker:") {
			return true
		}
	}
	return false
}

// docScalar reads a field this package does not model off the ticket's
// document; empty when the field is absent or the ticket was built in memory.
func docScalar(t *ticket.Ticket, field string) string {
	if t.Doc() == nil {
		return ""
	}
	raw, _, err := t.Doc().Scalar(field)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(raw)
}

// ReceiptField is the ticket field a lane's receipt is written to.
func ReceiptField(laneID string) string {
	return "receipt-" + laneID
}

// ReceiptKey names this round of this lane. The same key is handed to the
// script as JAIRA_IDEMPOTENCY_KEY, so a provider that receives it can refuse a
// second send. The round is part of the key, so a send-back into the lane is a
// new round and may send again on purpose.
func ReceiptKey(t *ticket.Ticket, laneID string) string {
	return fmt.Sprintf("%s-%s-r%d", t.ID, laneID, ticket.CurrentRound(t))
}

// HasReceipt reports whether the receipt for this lane's current round is
// already written. A receipt from an earlier round carries a different key and
// does not count.
func HasReceipt(t *ticket.Ticket, laneID string) bool {
	first, _, _ := strings.Cut(docScalar(t, ReceiptField(laneID)), " ")
	return first == ReceiptKey(t, laneID)
}

// shortPathOwes holds a ticket on the short path to the steps that are left of
// it. On the full path a lane jumped over is one check of many; here every one
// left is there because nothing else covers it. So nobody judges the work —
// the fresh review, then the person — before each agentic lane in front has
// written what it owes and a red test is named, and the fresh review itself is
// never jumped, not even on the verdict of an earlier round.
func shortPathOwes(set *lane.Set, t *ticket.Ticket, target *lane.Lane) Violations {
	judges := target.Context == lane.ContextFresh || target.RequiresHumanExit
	from, to := set.Index(set.CameTo(t)), set.Index(target.ID)
	if !judges || target.RequiresQuestion || to <= from {
		return nil
	}
	var vs Violations
	h := ticket.Handle(t.ID)
	if !fieldFilled(t, ticket.FieldRedTest) {
		vs = append(vs, Violation{
			Code:  CodeNeedsRedTest,
			Field: ticket.FieldRedTest,
			Message: fmt.Sprintf(
				"%s is on the short path (%s), which needs a test that fails without the change before lane %q: run it once without the change, then 'jaira set %s %s=\"<test>: <how it failed>\"'",
				h, t.ShortPath, target.ID, h, ticket.FieldRedTest),
		})
	}
	for i, l := range set.Lanes[:to] {
		if !l.Agentic || !l.OnPath(t) || l.ID == t.Status {
			continue // the lane being left is asked for its output above
		}
		if i > from && l.Context == lane.ContextFresh {
			vs = append(vs, Violation{
				Code:    CodeShortPathJump,
				Message: fmt.Sprintf("%s is on the short path (%s), which never goes past lane %q: move it there first", h, t.ShortPath, l.ID),
			})
			continue
		}
		for _, f := range OutputOwed(l, t) {
			vs = append(vs, Violation{
				Code:    CodeShortPathJump,
				Field:   f,
				Message: fmt.Sprintf("%s is on the short path (%s), and lane %q still owes %s", h, t.ShortPath, l.ID, f),
			})
		}
	}
	return vs
}

// huntAgainstMove refuses a ticket that changed code and whose newest hunt
// does not cover HEAD: none finished, a commit since touched what it read,
// or a file it read is changed and not committed. ok passes, and so does
// skipped — stop-after-fix is the ticket's own choice to run no more hunts.
func huntAgainstMove(r HuntReport, t *ticket.Ticket, target *lane.Lane) Violations {
	if !r.CodeChanged {
		return nil
	}
	h := ticket.Handle(t.ID)
	head := r.Head
	if head == "" {
		head = "unknown"
	}
	var msg string
	switch r.State {
	case "ok", "skipped":
		if r.Open {
			return Violations{{
				Code: CodeOpenBlocker,
				Message: fmt.Sprintf(
					"the last bug hunt on %s at %s found a blocker that no later hunt read a correction of, so lane %q refuses it: correct it and run /jaira-role-bughunt %s, or have the teamlead or a person settle it with 'jaira note %s \"decision (<who> <date>): hunt: ...\"' — or, as the person deciding, pass --force",
					h, r.At, target.ID, h, h),
			}}
		}
		if !r.ClosingDue {
			return nil
		}
		return Violations{{
			Code: CodeNeedsClosing,
			Message: fmt.Sprintf(
				"a bug hunt found a blocker on %s, and since then only the corrections were read: lane %q needs one closing hunt over the whole change. Run /jaira-role-bughunt %s ('jaira hunt %s' says what it reads; a role that does not know that command is updated by 'jaira update --roles --lanes'), then try this move again — or, as the person deciding, pass --force",
				h, target.ID, h, h),
		}}
	case "unknown":
		return Violations{{
			Code: CodeHuntUncommitted,
			Message: fmt.Sprintf(
				"lane %q needs a bug hunt that covers HEAD, and %s has uncommitted changes in files its last hunt at %s read (HEAD %s), or git could not answer: commit them first, then run /jaira-role-bughunt %s if they changed code — or, as the person deciding, pass --force",
				target.ID, h, r.At, head, h),
		}}
	case "":
		msg = fmt.Sprintf("lane %q needs a bug hunt that covers HEAD, and %s changed code but no bug hunt finished on it (HEAD %s)", target.ID, h, head)
	default:
		msg = fmt.Sprintf("lane %q needs a bug hunt that covers HEAD, and %s committed changes to hunted files after its last hunt at %s (HEAD %s)", target.ID, h, r.At, head)
	}
	return Violations{{
		Code:    CodeNeedsBughunt,
		Message: msg + fmt.Sprintf(": run /jaira-role-bughunt %s, then try this move again — or, as the person deciding, pass --force", h),
	}}
}

// verdictAgainstMove refuses a move that lands past a lane whose verdict sent
// the work back — from that lane, or around it: blocked is drawn last, so
// blocked → signoff is not even a forward move, and a ticket parked from
// review would otherwise walk into sign-off past its own send-back. Any other
// verdict passes, free text included: only the send-back word is a rail.
func verdictAgainstMove(set *lane.Set, t *ticket.Ticket, target *lane.Lane) Violations {
	to := set.Index(target.ID)
	for i, cur := range set.Lanes {
		if !cur.DeclaresVerdicts() || to <= i {
			continue
		}
		if word, back := cur.SendsBackBy(t.ReviewVerdict); back {
			return Violations{{
				Code:  CodeVerdictSendBack,
				Field: ticket.FieldReviewVerdict,
				Message: fmt.Sprintf(
					"%s says %q: lane %q sent %s back, so it may not go on to %q. Move it back to %s — or, as the person deciding, pass --force",
					ticket.FieldReviewVerdict, word, cur.ID, ticket.Handle(t.ID), target.ID, sendBackTo(set, cur)),
			}}
		}
	}
	return nil
}

// sendBackTo names where a sent-back ticket goes from cur: its declared back
// edges, else the last earlier lane that produces the outcome — the lane the
// work was done in, in-progress on the default board — else "an earlier lane".
func sendBackTo(set *lane.Set, cur *lane.Lane) string {
	if len(cur.RejectsTo) > 0 {
		return quoteAll(cur.RejectsTo)
	}
	at := set.Index(cur.ID)
	for i := at - 1; i >= 0; i-- {
		if slices.Contains(set.Lanes[i].OutputProduces, ticket.FieldOutcomeWhat) {
			return fmt.Sprintf("%q", set.Lanes[i].ID)
		}
	}
	return "an earlier lane"
}

func quoteAll(ws []string) string {
	q := make([]string, len(ws))
	for i, w := range ws {
		q[i] = fmt.Sprintf("%q", w)
	}
	return strings.Join(q, " or ")
}

// OutputOwed lists the fields lane l declares it produces that ticket t has not
// filled in yet — in other words, what the lane still owes before the ticket may
// advance past it.
//
// This is the same computation that refuses a forward move above, exported
// because it answers a second question the board needs: whether the lane has
// been run on this ticket at all. Nine tickets once sat in a critique lane
// uncritiqued and looked exactly like the two that had been through it, because
// nothing but the empty field said so.
//
// A lane the ticket has opted out of owes nothing, for the same reason the move
// is not refused: the step does not apply to this ticket.
func OutputOwed(l *lane.Lane, t *ticket.Ticket) []string {
	if l == nil || t == nil || skipped(l, t) {
		return nil
	}
	var owed []string
	for _, f := range l.Owes(t) {
		if !fieldFilled(t, f) {
			owed = append(owed, f)
		}
	}
	return owed
}

// InputMissing names the inputs a lane declares that this ticket has not
// filled and that no earlier lane could be skipped for — fields in
// ticket.SuppliedFields are left out, because the ticket carries those from
// creation and their absence is reported as a promotion field instead. What
// remains is what an earlier lane was meant to produce: a ticket created
// straight into in-progress has no plan, and this is what says so.
func InputMissing(l *lane.Lane, t *ticket.Ticket) []string {
	if l == nil || t == nil {
		return nil
	}
	var missing []string
	for _, f := range l.InputRequires {
		if slices.Contains(ticket.SuppliedFields, f) || fieldFilled(t, f) {
			continue
		}
		missing = append(missing, f)
	}
	return missing
}

// specifiedBoundary returns the display-order position of the first lane that
// declares requires-specified, or -1 if no installed lane does.
func specifiedBoundary(lanes []*lane.Lane) int {
	for i, l := range lanes {
		if l.RequiresSpecified {
			return i
		}
	}
	return -1
}

// missingPromotionFields reports which gate fields are absent.
func missingPromotionFields(t *ticket.Ticket) Violations {
	var vs Violations
	for _, f := range PromotionFields {
		if !fieldFilled(t, f) {
			vs = append(vs, Violation{
				Code:  CodeMissingField,
				Field: f,
				// Not "before it can leave the backlog": a board may have several
				// lanes before the specified zone, and a ticket refused here is
				// often sitting in one of them rather than in the backlog.
				Message: fmt.Sprintf("%s is required before this ticket can be worked on", f),
			})
		}
	}
	return vs
}

func fieldFilled(t *ticket.Ticket, field string) bool {
	var v string
	switch field {
	case ticket.FieldGoal:
		v = t.Goal
	case ticket.FieldDoD:
		// Either form counts: a checklist in the body, or a one-line scalar. The
		// checklist is the form humans actually write, so it is checked first.
		if len(t.DoDItems) > 0 {
			return true
		}
		v = t.DoD
	case ticket.FieldContext:
		v = t.Context
	case ticket.FieldAssignee:
		v = t.Assignee
	case ticket.FieldTitle:
		v = t.Title
	case ticket.FieldQuestion:
		v = t.Question
	case ticket.FieldOutcomeWhat:
		v = t.Outcome.What
	case ticket.FieldOutcomeWhy:
		v = t.Outcome.Why
	case ticket.FieldOutcomeResolves:
		v = t.Outcome.Resolves
	case "diff", ticket.FieldCommits:
		return len(t.Commits) > 0
	case ticket.FieldTags:
		// A list, so "filled" is "has a member" — the same rule commits and the
		// plan follow. A lane that declares it produces tags is otherwise owed a
		// field the gate can never see satisfied.
		return len(t.Tags) > 0
	case "plan":
		// The plan lives in the body as a checklist, so it is satisfied by having
		// steps at all — the same way diff is satisfied by having commits.
		return len(t.PlanItems) > 0
	case ticket.FieldReviewVerdict:
		v = t.ReviewVerdict
	case ticket.FieldReviewSummary:
		v = t.ReviewSummary
	case ticket.FieldReviewGaps:
		v = t.ReviewGaps
	case ticket.FieldReviewCheck:
		v = t.ReviewCheck
	case ticket.FieldFollows:
		v = t.Follows
	case ticket.FieldBlockedReason:
		v = t.BlockedReason
	default:
		// Falling back to the raw document covers fields this package does not
		// model. A ticket built in memory rather than loaded from disk has no
		// document, and dereferencing it there is a crash rather than a missing
		// value — which is what happened the first time a lane declared an
		// unmodelled field as its output.
		if t.Doc() == nil {
			return false
		}
		s, _, err := t.Doc().Scalar(field)
		if err != nil {
			return false
		}
		v = s
	}
	return strings.TrimSpace(v) != ""
}

// PRWait is what a pull request in blocked-by stands at. Why is the reason
// it still blocks, shown as "waits for PR #12: <Why>"; empty when Merged.
type PRWait struct {
	Merged bool
	Why    string
}

// blockedBy reports unresolved dependencies.
func blockedBy(env Env, t *ticket.Ticket) Violations {
	if len(t.BlockedBy) == 0 {
		return nil
	}
	byID := map[string]*ticket.Ticket{}
	for _, o := range env.All {
		byID[o.ID] = o
	}
	var vs Violations
	for _, dep := range t.BlockedBy {
		if n, isPR, err := ticket.ParsePRRef(dep); isPR {
			why := ""
			switch {
			case err != nil:
				why = err.Error()
			case env.PR == nil:
				why = "not asked here"
			default:
				w := env.PR(n)
				if w.Merged {
					continue
				}
				why = w.Why
			}
			label := dep
			if err == nil {
				label = fmt.Sprintf("PR #%d", n)
			}
			vs = append(vs, Violation{
				Code:    CodeWaitsOnPR,
				Message: fmt.Sprintf("waits for %s: %s", label, why),
			})
			continue
		}
		if dep == t.ID {
			vs = append(vs, Violation{
				Code:    CodeSelfBlock,
				Message: "ticket lists itself in blocked-by",
			})
			continue
		}
		// Asked first, and for every dependency rather than only for one
		// that is missing from All. A ticket filed into the logbook here
		// still travels on its own ref, so All can carry a stale copy of it
		// with the lane it sat in before it was finished — and that copy
		// would go on blocking work that is done. Whoever answers this
		// knows which of the two is the live one; All does not.
		if env.Satisfied != nil && env.Satisfied(dep) {
			continue
		}
		other, ok := byID[dep]
		if !ok {
			vs = append(vs, Violation{
				Code:    CodeBlocked,
				Message: fmt.Sprintf("blocked by %s, which does not exist in this store", ticket.Handle(dep)),
			})
			continue
		}
		// env.Lanes is the waiting ticket's board and says nothing about a
		// blocker on another one: where Satisfied answered, its no is final.
		if l, ok := env.Lanes.Get(other.Status); env.Satisfied != nil || !ok || !l.Terminal {
			vs = append(vs, Violation{
				Code:    CodeBlocked,
				Message: fmt.Sprintf("blocked by %s (%s) which is in %q, not a terminal lane", ticket.Handle(dep), other.Title, other.Status),
			})
		}
	}
	return vs
}

// Waiting is what a ticket still waits on, one line per blocked-by entry
// that has not cleared — "waits for PR #12: open", "blocked by A3K9QP ...".
// Empty when nothing in blocked-by holds it back.
func Waiting(env Env, t *ticket.Ticket) []string {
	vs := blockedBy(env, t)
	out := make([]string, 0, len(vs))
	for _, v := range vs {
		out = append(out, v.Message)
	}
	return out
}

// WaitingOnPR is the part of Waiting that names a pull request in
// blocked-by: "waits for PR #12: open".
func WaitingOnPR(env Env, t *ticket.Ticket) []string {
	var out []string
	for _, v := range blockedBy(env, t) {
		if v.Code == CodeWaitsOnPR {
			out = append(out, v.Message)
		}
	}
	return out
}

// Ready reports whether a ticket satisfies the promotion gate, without
// reference to any particular target lane.
func Ready(t *ticket.Ticket) bool {
	return len(missingPromotionFields(t)) == 0
}

// Actionable reports whether a ticket could be picked up right now.
func Actionable(env Env, t *ticket.Ticket) bool {
	if l, ok := env.Lanes.Get(t.Status); ok && l.Terminal {
		return false
	}
	if !Ready(t) {
		return false
	}
	return len(blockedBy(env, t)) == 0
}

// skipped reports whether a lane is not part of this ticket's path, so its
// output contract does not apply to a ticket passing through.
func skipped(l *lane.Lane, t *ticket.Ticket) bool {
	return l.LeftOut(t) || l.RequiresOption != "" && !t.OptionSet(l.RequiresOption)
}

// DeclaredBy answers which installed lanes declare each producible field, in
// board order. It is what a renderer labels a FILLED value with, so it must
// not assert more than the frontmatter can back: the declaration is the only
// provenance the file carries — which lane actually wrote the latest value is
// the History's job once the schema grows one. That is why EVERY declarer is
// returned rather than the first: on a board where critique and review both
// produce review-summary, labelling a review-written value "(critique)" is a
// lie on the one screen where a person accepts work, while
// "(critique/review)" is true in every configuration.
func DeclaredBy(set *lane.Set) map[string][]string {
	if set == nil {
		return nil
	}
	src := map[string][]string{}
	for _, l := range set.Lanes {
		for _, f := range l.OutputProduces {
			src[f] = append(src[f], l.ID)
		}
	}
	return src
}

// OwedBy answers, for every field an installed lane declares it produces and
// this ticket has not filled in, which lane still owes it. It is the display
// side of OutputOwed: a renderer showing a field's value has to decide what to
// put there when the value is empty, and "nothing" is the wrong answer — a
// ticket that reached review without its outcome fields then looks exactly
// like one that was worked, which is the state a reviewer most needs to see.
//
// Lanes are walked in board order and the first producer of a field wins, the
// same precedence checkContracts uses when it names a producer, so a field two
// lanes declare is attributed to the one that should have written it first. A
// lane the ticket has opted out of owes nothing, because OutputOwed says so.
//
// Some declared fields live in the body as a checklist rather than as one
// frontmatter value — plan is the one shipped lane contract that does — and
// they have no label-and-value row for a caller to stand a debt in. They are
// reported here all the same, because the question "which lane owes this" has
// the same answer either way; a renderer showing rows is expected to skip
// them and let the empty checklist say it, rather than print a second, worse
// version of the same fact.
func OwedBy(set *lane.Set, t *ticket.Ticket) map[string]string {
	if set == nil || t == nil {
		return nil
	}
	owed := map[string]string{}
	for _, l := range set.Lanes {
		for _, f := range OutputOwed(l, t) {
			if _, exists := owed[f]; !exists {
				owed[f] = l.ID
			}
		}
	}
	return owed
}

// onBranches is what the requires-commits refusal adds when commits naming
// the ticket exist, only on branches this checkout's HEAD does not reach.
func onBranches(t *ticket.Ticket, branches []string) string {
	if len(branches) == 0 {
		return ""
	}
	return fmt.Sprintf(". Commits naming %s sit on %s: run the move in the worktree of the branch that carries the work, or merge it first",
		ticket.Handle(t.ID), strings.Join(branches, ", "))
}

// acceptsWork reports whether l is the lane a person accepts work in: a lane
// a person releases, not one that only takes a question, with no agentic lane
// left between it and the terminal lane. A person's checkpoint with agent work
// still after it is not acceptance.
func acceptsWork(lanes *lane.Set, l *lane.Lane) bool {
	if !l.RequiresHumanExit || l.RequiresQuestion {
		return false
	}
	term := lanes.Terminal()
	if term == nil {
		return false
	}
	from, to := lanes.Index(l.ID), lanes.Index(term.ID)
	if from < 0 || from >= to {
		return false
	}
	for _, between := range lanes.Lanes[from+1 : to] {
		if between.Agentic {
			return false
		}
	}
	return true
}
