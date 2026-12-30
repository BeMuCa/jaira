// Package move is the one place a ticket changes lanes. Four write-sites grew
// up around the board — the CLI's move, the TUI's gated and forced moves, and
// the sign-off accept — and every rule that had to run "after a move" needed
// all four found by hand; a review caught the fourth only by searching. The
// gate check, the claim-on-pull, the status write and the lane's settle now
// run here, and the callers keep what is genuinely theirs: flags, staging,
// wording, and the pending/confirm dance.
package move

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Request carries one lane change. The zero value of every optional field
// means "not this caller's behaviour": Stage is the CLI's persisted pre-gate
// write, ClaimOnPull is the TUI's in-memory claim, Reload refreshes the env
// after staging changed the board.
type Request struct {
	To           string
	Actor        string
	ActorAliases []string
	// Interactive marks a human pressing a key — the one thing an agent
	// cannot claim, and the signal requires-human-exit listens for.
	Interactive bool
	// ByPerson marks a move a person made in the board, whatever lane it
	// leaves: a send-back is recorded as theirs (back-by: person) and never
	// counts toward a loop lane's third return, and the gate never refuses
	// it for a lane's max-rounds. Unlike Interactive it opens no other gate.
	ByPerson bool
	// ByMandate reports whether the teamlead makes this move for a person who is away
	// and let it accept for them; nil is no. It is asked again as the move is
	// written, for they may be back by then. A move with Force is never one: it
	// needs no mandate, and it is how a person's own decision is carried out.
	ByMandate func() bool
	// OwnNames is as in gate.Request.
	OwnNames []string
	// ForPerson is called with a ticket accepted that way as soon as it is written,
	// before anything slow.
	ForPerson func(*ticket.Ticket)
	// Force writes despite refusals; what was overridden is returned, the
	// caller says it out loud. Nothing marks the ticket itself (deliberate).
	Force bool
	// Question and Reason ride into the gate check: entering a question lane
	// or a parking lane is judged on what the move brings along.
	Question string
	Reason   string
	// Note is appended to the ticket's progress notes in the same write as
	// the move, so a person's send-back and the reason for it land together
	// or not at all. Empty writes none.
	Note string
	// Answers is the ticket as the person saw it when they dealt with its question (Note
	// says how): the question is taken off in the same write. A ticket that asks
	// something else by then is not moved, see ErrAsksElse.
	Answers *ticket.Ticket
	// Stage is applied and PERSISTED before the gate runs — the CLI stages
	// outcome, question and commits this way, and a refused move keeps them:
	// requiring two commands to satisfy one move would be a poor contract for
	// an agent. nil skips it.
	Stage func(*ticket.Ticket) error
	// Reload re-reads the gate env after Stage wrote to the board. nil keeps
	// the env the caller passed.
	Reload func() (gate.Env, error)
	// ClaimOnPull stages assignee=Actor in memory for the gate and writes it
	// in the move when the ticket is unassigned — capture belongs to nobody,
	// the pull claims (invariant 12). The CLI claims inside Stage instead.
	ClaimOnPull bool
	// Folder is the logbook folder a settle files into (initials-date).
	Folder string
	// Prepare runs on each ticket a doorway files — the callers stamp commits
	// there. nil skips it.
	Prepare func(*ticket.Ticket) error
}

// Result reports what happened. Refused non-empty means nothing was written
// (and Force was off); everything else describes the write that landed.
type Result struct {
	Ticket   *ticket.Ticket
	Refused  gate.Violations
	Overrode gate.Violations
	Claimed  bool
	// The lane's settle, straight from lane.Settle: what left for the
	// logbook, whether the doorway (true) or the cap ran, the cap's size for
	// the caller's wording, what it kept on purpose, and the never-silent
	// partial error.
	Trimmed   []ticket.Trimmed
	Kept      []string
	Filed     bool
	Holds     int
	SettleErr error
	// DoDUnticked is the size of a definition of done not one item of which
	// is ticked, when the move left the implementing lane forward; 0 when
	// there is nothing to warn about. The move lands regardless — the caller
	// says it out loud. See untickedDoD.
	DoDUnticked int
	// LeftShortPath is why the ticket is on the full path since this move, ""
	// when nothing changed. It may have landed in another lane than the one
	// asked for: Ticket.Status says where.
	LeftShortPath string
	// ForPerson says that the teamlead accepted the ticket under the mandate of a
	// person who is away.
	ForPerson bool
}

// ErrAsksElse refuses a move with Request.Answers of a ticket whose question changed.
var ErrAsksElse = errors.New("the ticket asks something else now, so it was not moved")

// Moved, when set, is called after every move that wrote: the CLI's, the
// TUI's and any later caller's alike, so a plugin subscribed to moves hears
// about each of them however it was made. from is the lane the ticket left.
// It is set once at startup by the binary (internal/cli), which owns what a
// plugin is told; a nil Moved calls nothing.
var Moved func(s *ticket.Store, t *ticket.Ticket, from string, lanes *lane.Set)

// Move performs one lane change: optional persisted staging, the gate, the
// write, the settle — in that order, the same order every caller ran alone.
func Move(s *ticket.Store, env gate.Env, id string, req Request) (*Result, error) {
	t, err := s.Load(id)
	if err != nil {
		return nil, err
	}
	if req.Stage != nil {
		if _, err := s.Mutate(t.ID, req.Stage); err != nil {
			return nil, err
		}
		if t, err = s.Load(t.ID); err != nil {
			return nil, err
		}
		if req.Reload != nil {
			if env, err = req.Reload(); err != nil {
				return nil, err
			}
		}
	}

	// Somebody else can write the ticket between the gate and the move. What the
	// gate said holds for the state it was asked about, so it is asked again.
	for tries := 1; ; tries++ {
		res, err := judgeAndMove(s, env, t.ID, req)
		if !errors.Is(err, ticket.ErrChanged) || tries == 5 {
			return res, err
		}
	}
}

// judgeAndMove asks the gate and writes the move on the very state the gate was
// asked about, or fails with ticket.ErrChanged and has written nothing.
func judgeAndMove(s *ticket.Store, env gate.Env, id string, req Request) (*Result, error) {
	// A ticket no write may go to has no gaps to list.
	t, err := s.Writable(id)
	if err != nil {
		return nil, err
	}
	unchanged := ticket.Unchanged(t)

	claiming := req.ClaimOnPull && strings.TrimSpace(t.Assignee) == ""
	gated := t
	if claiming {
		// The gate judges the pull as if the claim had happened — staged in
		// memory, written only if the move lands.
		copy := *t
		copy.Assignee = req.Actor
		gated = &copy
	}
	// Before the gate, which then judges the ticket as one of the full path.
	left, to, err := LeavesShortPath(env, t, req)
	if err != nil {
		return nil, err
	}
	// The lane it leaves passed the work: landing in front of it is no send-back.
	landed := left != "" && to != req.To
	if left != "" {
		req.To = to
		copy := *gated
		copy.ShortPath, copy.ShortPathWhy = "", ""
		gated = &copy
	}
	byMandate := !req.Force && req.ByMandate != nil && req.ByMandate()
	vs := gate.CheckAdvance(env, gated, gate.Request{
		Landed: landed,
		To:     req.To, Question: req.Question, Reason: req.Reason,
		Actor: req.Actor, ActorAliases: req.ActorAliases,
		Interactive: req.Interactive, ByPerson: req.ByPerson, ByMandate: byMandate, OwnNames: req.OwnNames,
	})
	if len(vs) > 0 && !req.Force {
		return &Result{Ticket: t, Refused: vs}, nil
	}

	// A lane that requires commits gets them written in the move itself, from
	// the very derivation its gate just accepted: same function, same HEAD.
	// Before this only a doorway's settle stamped, so a plain move into done
	// passed the gate on derived commits and recorded none — and the logbook
	// that stamped later often ran from a checkout that no longer reached the
	// ticket's branch, and wrote an empty list.
	var derived []string
	if l, ok := env.Lanes.Get(req.To); ok && l.RequiresCommits && env.DeriveCommits != nil {
		derived = env.DeriveCommits(t)
	}

	from := t.Status
	isForPerson := len(vs) == 0 && !req.Interactive && gate.Accepts(env.Lanes, from, req.To, byMandate)
	note := strings.TrimSpace(req.Note)
	t, err = s.Mutate(t.ID, func(t *ticket.Ticket) error {
		if err := unchanged(t); err != nil {
			return err
		}
		if isForPerson && !req.ByMandate() {
			return ticket.ErrChanged // judged again, now without it
		}
		if len(derived) > 0 {
			merged := ticket.MergeCommits(derived, t.Commits)
			if err := t.Doc().SetList(ticket.FieldCommits, merged); err != nil {
				return err
			}
			t.Commits = merged
		}
		if claiming {
			if err := t.Doc().SetScalar(ticket.FieldAssignee, req.Actor); err != nil {
				return err
			}
			t.Assignee = req.Actor
		}
		if err := recordApproval(t, env, req, isForPerson); err != nil {
			return err
		}
		if err := recordForPerson(t, env.Lanes, req, isForPerson); err != nil {
			return err
		}
		if left != "" {
			if err := clearShortPath(t, left, req.Actor); err != nil {
				return err
			}
		}
		if !landed && env.Lanes.SendsBack(t.Status, req.To) {
			// Asked in the round that ends here, before the count goes on.
			lacks := lacksGivenBack(t, env.Lanes)
			// On the struct too: what this move writes below belongs to the new
			// round.
			t.Round = ticket.CurrentRound(t) + 1
			if err := t.Doc().SetRaw(ticket.FieldRound, strconv.Itoa(t.Round)); err != nil {
				return err
			}
			byPerson := req.Interactive || req.ByPerson
			if err := recordBack(t, env.Lanes, t.Status, byPerson); err != nil {
				return err
			}
			if note == "" && byPerson && lacks {
				note = "Given back from " + t.Status + noReason
			}
		}
		if parksFrom(env.Lanes, t.Status, req.To) {
			if err := t.Doc().SetScalar(ticket.FieldParkedFrom, t.Status); err != nil {
				return err
			}
		}
		if a := req.Answers; a != nil {
			if t.Question != a.Question || t.QuestionKind != a.QuestionKind {
				return ErrAsksElse
			}
			if err := t.Doc().Remove(ticket.FieldQuestion); err != nil {
				return err
			}
		}
		if err := recordAsking(t, env.Lanes, req.To); err != nil {
			return err
		}
		if err := t.Doc().SetScalar(ticket.FieldStatus, req.To); err != nil {
			return err
		}
		if err := recordEntry(t, env.Lanes, req.To); err != nil {
			return err
		}
		if note != "" {
			if err := ticket.AppendNote(t.Doc(), note, time.Now(), req.Actor); err != nil {
				return err
			}
		}
		return ticket.SetReady(t.Doc(), gate.Ready(t))
	})
	if err != nil {
		return nil, err
	}

	if isForPerson && req.ForPerson != nil {
		req.ForPerson(t)
	}

	res := &Result{Ticket: t, Claimed: claiming, DoDUnticked: untickedDoD(env.Lanes, t, from, req.To), LeftShortPath: left, ForPerson: isForPerson}
	if req.Force && len(vs) > 0 {
		res.Overrode = vs
	}
	if l, ok := env.Lanes.Get(req.To); ok {
		res.Holds = l.Holds
		res.Trimmed, res.Kept, res.Filed, res.SettleErr = lane.Settle(s, l, req.Folder, t.ID, req.Prepare)
	}
	if Moved != nil {
		Moved(s, t, from, env.Lanes)
	}
	return res, nil
}

// LeavesShortPath reports why this move ends t's short path, "" when it does
// not, and the lane the ticket goes to then.
//
// Two things end it. The review by a fresh agent found a blocker: that is the
// proof that the change was not the small one it was taken for, and it goes
// back where the caller sends it. Or the change outgrew the path (env.Outgrown),
// asked on every move past the work: the ticket then goes to the first lane after the
// work that was to be left out, not to the one asked for, or the lanes in
// between would stay unchecked after all. Parking it, asking a question and a
// person accepting the work are none of these, and --force overrides the size.
func LeavesShortPath(env gate.Env, t *ticket.Ticket, req Request) (why, to string, err error) {
	cur, ok := env.Lanes.Get(t.Status)
	target, known := env.Lanes.Get(req.To)
	if !t.Bugfix() || !ok || !known {
		return "", req.To, nil
	}
	// Parked in between, a send-back is one all the same; parked from nobody knows
	// where, it may have been the review.
	came := env.Lanes.CameTo(t)
	for _, l := range env.Lanes.Lanes {
		if l.Context == lane.ContextFresh && (came == l.ID || came == "") && env.Lanes.SendsBack(l.ID, req.To) && foundBlocker(l, t) {
			return "the review found a blocker", req.To, nil
		}
	}
	if env.Lanes.SendsBack(came, req.To) {
		return "", req.To, nil
	}
	if t.Status == req.To || !env.Lanes.PastWork(req.To) || env.Outgrown == nil || req.Interactive || req.Force ||
		cur.RequiresHumanExit || target.RequiresBlockedReason || target.RequiresQuestion {
		return "", req.To, nil
	}
	why, err = env.Outgrown(t)
	if err != nil {
		return "", "", fmt.Errorf("%s is on the short path (%s), and whether its change is still small enough cannot be told: %w — fix that, or put it on the full path with 'jaira set %s %s='",
			ticket.Handle(t.ID), t.ShortPath, err, ticket.Handle(t.ID), ticket.FieldShortPath)
	}
	if l := env.Lanes.FullPathFrom(t); why != "" && l != nil && env.Lanes.Index(l.ID) < env.Lanes.Index(req.To) {
		return why, l.ID, nil
	}
	return why, req.To, nil
}

// foundBlocker reports a review that sent the work back for a blocker rather
// than for small edges: by its verdict where the lane declares the words, and
// by a blocker line in its gaps.
func foundBlocker(l *lane.Lane, t *ticket.Ticket) bool {
	if _, back := l.SendsBackBy(t.ReviewVerdict); back {
		return true
	}
	return gate.NamesBlocker(t)
}

// clearShortPath puts the ticket on the full path and says why on it.
func clearShortPath(t *ticket.Ticket, why, actor string) error {
	note := fmt.Sprintf("full path: %s, so %s=%s is off and every lane counts again (it was set because: %s)",
		why, ticket.FieldShortPath, t.ShortPath, t.ShortPathWhy)
	for _, f := range []string{ticket.FieldShortPath, ticket.FieldShortPathWhy} {
		if err := t.Doc().Remove(f); err != nil {
			return err
		}
	}
	t.ShortPath, t.ShortPathWhy = "", ""
	return ticket.AppendNote(t.Doc(), note, time.Now(), actor)
}

// untickedDoD returns the number of definition-of-done items when a move out
// of the implementing lane goes on with none of them ticked, and 0 otherwise.
//
// The terminal lane's gate reads the definition of done, not the plan, and an
// agent once carried a ticket through eight lanes ticking only the plan: the
// nine refusals arrived at once, at signoff, when finding out cost the most.
// The gate stays as strict as it is; this only moves the news to the step
// where the work was supposed to tick them.
//
// The implementing lane is the one whose output names outcome-what. Only a
// move forward counts — a send-back or a parked ticket has not left the work
// behind it. Ticked means settled: a superseded item satisfies the gate too.
func untickedDoD(lanes *lane.Set, t *ticket.Ticket, from, to string) int {
	l, ok := lanes.Get(from)
	if !ok || !slices.Contains(l.OutputProduces, ticket.FieldOutcomeWhat) || len(t.DoDItems) == 0 {
		return 0
	}
	dst, ok := lanes.Get(to)
	if !ok || dst.RequiresBlockedReason || lanes.Index(to) <= lanes.Index(from) {
		return 0
	}
	for _, it := range t.DoDItems {
		if it.Settled() {
			return 0
		}
	}
	return len(t.DoDItems)
}

// recordBack writes who sent the ticket back: the lane it leaves, whether a
// person or a lane sent it — a person's lane, or a person at the board
// (byPerson) — and how many returns in a row came from that lane. A person's return, or one from another lane, starts the count again:
// the third-return stop is about a loop lane that keeps finding more, and a
// person's wish is not a loop. Written by the move itself, so every path that
// sends work back — the CLI, the cockpit, --force — records it the same way.
func recordBack(t *ticket.Ticket, lanes *lane.Set, from string, byPerson bool) error {
	by := ticket.BackByLane
	if l, ok := lanes.Get(from); byPerson || !ok || isPersons(l) {
		by = ticket.BackByPerson
	}
	n := 1
	if by == ticket.BackByLane && t.BackFrom == from && t.BackBy == ticket.BackByLane {
		n = t.BackCount + 1
	}
	d := t.Doc()
	if err := d.SetScalar(ticket.FieldBackFrom, from); err != nil {
		return err
	}
	if err := d.SetScalar(ticket.FieldBackBy, by); err != nil {
		return err
	}
	return d.SetRaw(ticket.FieldBackCount, strconv.Itoa(n))
}

// lacksGivenBack reports a ticket a person takes back out of a lane only a
// person may leave, with no note of this return yet. How often a ticket was
// given back is read off those notes (turnOf in the cockpit's board.ts): the
// cockpit and jaira-role-signoff write theirs, a bare 'jaira move' typed at a
// terminal writes none, and that return would not count.
func lacksGivenBack(t *ticket.Ticket, lanes *lane.Set) bool {
	if l, ok := lanes.Get(t.Status); !ok || !l.RequiresHumanExit {
		return false
	}
	notes := ticket.Notes(t.Doc().Body())
	if before, ok := atEntry(t); ok {
		return givenBack(notes, t.Status) <= before
	}
	// A jaira from before the field moved it in: only the newest note can
	// tell, and one a bare move wrote belongs to that move.
	if len(notes) == 0 {
		return true
	}
	last := notes[len(notes)-1:]
	return givenBack(last, t.Status) == 0 || strings.HasSuffix(strings.TrimSpace(last[0].Text), noReason)
}

// givenBack counts the notes of a return out of the lane from, by the same
// reading as PERSON_BACK in board.ts: whatever follows the lane's whole name.
func givenBack(notes []ticket.Note, from string) int {
	n := 0
	for _, note := range notes {
		rest, ok := strings.CutPrefix(strings.TrimSpace(note.Text), "Given back from "+from)
		if ok && (rest == "" || strings.ContainsAny(rest[:1], " \t\r\n:(),")) {
			n++
		}
	}
	return n
}

const entryFormat = "%d before round %d"

// atEntry is what givenBack was when the ticket came into its lane; false
// where no move wrote it for the round the ticket is in.
func atEntry(t *ticket.Ticket) (int, bool) {
	raw, _, _ := t.Doc().Scalar(ticket.FieldGivenBack)
	var n, round int
	if _, err := fmt.Sscanf(raw, entryFormat, &n, &round); err != nil {
		return 0, false
	}
	return n, round == ticket.CurrentRound(t)
}

// recordEntry keeps atEntry for a ticket that comes into the lane to.
func recordEntry(t *ticket.Ticket, lanes *lane.Set, to string) error {
	if l, ok := lanes.Get(to); !ok || !l.RequiresHumanExit {
		return nil
	}
	n := givenBack(ticket.Notes(t.Doc().Body()), to)
	return t.Doc().SetScalar(ticket.FieldGivenBack, fmt.Sprintf(entryFormat, n, ticket.CurrentRound(t)))
}

const noReason = ": no reason was typed"

// recordForPerson writes on the ticket that the teamlead accepted it for a person
// who was away, and takes that off again when the work goes back.
func recordForPerson(t *ticket.Ticket, lanes *lane.Set, req Request, isForPerson bool) error {
	if !isForPerson {
		if t.AcceptedAway.IsZero() || lanes.Index(req.To) >= lanes.Index(t.Status) {
			return nil
		}
		t.AcceptedAway = time.Time{}
		return t.Doc().Remove(ticket.FieldAcceptedAway)
	}
	t.AcceptedAway = time.Now().UTC().Truncate(time.Second)
	if err := t.Doc().SetScalar(ticket.FieldAcceptedAway, t.AcceptedAway.Format(time.RFC3339)); err != nil {
		return err
	}
	return ticket.AppendNote(t.Doc(), ticket.AcceptedAwayText, time.Now(), req.Actor)
}

// recordApproval keeps the ticket's approved list in step with the move,
// written by the move itself so every path - the board, the cockpit's Accept,
// a person's --force at a terminal - records it the same way, and no 'jaira
// set' can. A forward move out of a lane only a person may leave, and that
// a lane's requires-approval names, adds "<lane> by <actor>", replacing that
// lane's older entry - parking the ticket is no approval, and an exit no
// gate reads (signoff into done) writes nothing; a move back to an
// approved lane or before it takes that approval off, since the work it
// approved is being redone.
func recordApproval(t *ticket.Ticket, env gate.Env, req Request, isForPerson bool) error {
	from, to := env.Lanes.Index(t.Status), env.Lanes.Index(req.To)
	if from < 0 || to < 0 {
		return nil
	}
	entries := t.Approved
	if to > from {
		if l, ok := env.Lanes.Get(t.Status); ok && l.RequiresHumanExit && approvalRead(env.Lanes, l.ID) {
			if dst, ok := env.Lanes.Get(req.To); !ok || !dst.RequiresBlockedReason {
				who := env.People.Canonical(req.Actor)
				if who == "" {
					who = "unknown"
				}
				if isForPerson {
					who = "the teamlead for " + who + ", who was away"
				}
				entries = ticket.WithApproval(entries, t.Status, ticket.ApprovalEntry(t.Status, who))
			}
		}
	} else if to < from {
		entries = ticket.WithoutApprovals(entries, func(lane string) bool {
			i := env.Lanes.Index(lane)
			return i >= to
		})
	}
	if slices.Equal(entries, t.Approved) {
		return nil
	}
	t.Approved = entries
	if len(entries) == 0 {
		return t.Doc().Remove(ticket.FieldApproved)
	}
	return t.Doc().SetList(ticket.FieldApproved, entries)
}

// approvalRead reports whether a lane of the set requires-approval of id.
func approvalRead(lanes *lane.Set, id string) bool {
	for _, l := range lanes.Lanes {
		if l.RequiresApproval == id {
			return true
		}
	}
	return false
}

// isPersons reports a lane whose work a person does: one no agent steps
// through, or one only a person may leave or enter with a question.
func isPersons(l *lane.Lane) bool {
	return !l.Agentic || l.RequiresHumanExit || l.RequiresQuestion
}

// recordAsking keeps the lane a ticket asks a person from: written when it goes into
// a lane that takes a question, taken off when it goes on from there. One that was
// parked asks from the lane it parked from, and parking a ticket that asks changes
// nothing.
func recordAsking(t *ticket.Ticket, lanes *lane.Set, to string) error {
	target, ok := lanes.Get(to)
	if !ok || target.RequiresBlockedReason {
		return nil
	}
	if !target.RequiresQuestion {
		return t.Doc().Remove(ticket.FieldAskedFrom)
	}
	from, ok := lanes.Get(lanes.CameTo(t))
	if !ok || from.RequiresQuestion {
		return nil
	}
	return t.Doc().SetScalar(ticket.FieldAskedFrom, from.ID)
}

// parksFrom reports a move from a working lane into a parking lane, the one
// that records where the ticket left from. A move between two parking lanes
// keeps the lane recorded first.
func parksFrom(lanes *lane.Set, from, to string) bool {
	t, ok := lanes.Get(to)
	if !ok || !t.RequiresBlockedReason {
		return false
	}
	f, ok := lanes.Get(from)
	return ok && !f.RequiresBlockedReason
}
