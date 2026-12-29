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
	To string
	// From is the lane the caller saw the ticket in. A ticket that is elsewhere
	// is refused with ErrElsewhere and nothing is written, checked inside each
	// write's own lock; Force does not reach it, as it overrides gates and not
	// another session's move. Stage then writes together with the move or the
	// refusal, never ahead of the check. Empty is not checked.
	From         string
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
	// Force writes despite refusals; what was overridden is returned, the
	// caller says it out loud. Nothing marks the ticket itself (deliberate).
	Force bool
	// Question and Reason ride into the gate check: entering a question lane
	// or a parking lane is judged on what the move brings along.
	Question string
	Reason   string
	// Note is appended to the ticket's progress notes in the same write as
	// the move, so a person's send-back and the reason for it land together
	// or not at all. Empty writes none. A move out of a lane that requires a
	// question appends the question's text to it, or writes that alone.
	Note string
	// Answers is the question Note answers: the same write empties it, unless it
	// reads differently by then. Empty empties none, except on a move out of a
	// lane that requires a question, which empties the one Shown or else the one
	// Move read.
	Answers string
	// Shown is the question the screen the person decided on showed, "" for
	// none. A move out of a lane that requires a question empties no other one.
	// nil: the caller shows no screen, or an older one that does not say.
	Shown *string
	// Stage is applied and PERSISTED before the gate runs — the CLI stages
	// outcome, question and commits this way, and a refused move keeps them:
	// requiring two commands to satisfy one move would be a poor contract for
	// an agent. nil skips it.
	Stage func(*ticket.Ticket) error
	// Check refuses a ticket the caller's screen no longer matches, as From
	// does: inside each write, ahead of Stage and the gate.
	Check func(*ticket.Ticket) error
	// Write, when set, is the whole write of a ticket with no file here
	// (edit.Write): it runs change on the ticket it writes and writes nothing
	// when change returns an error. From, Check, Stage, the gate, the commits
	// and the move then all run on that ticket in this one write, so a refused
	// move leaves nothing behind, not even what was staged.
	Write func(id string, change func(*ticket.Ticket) error) (*ticket.Ticket, error)
	// Reload re-reads the gate env after Stage wrote to the board. nil keeps
	// the env the caller passed. Unused with Write.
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

// ErrElsewhere refuses a move made From a lane the ticket has left.
var ErrElsewhere = errors.New("the ticket was moved meanwhile")

// CheckFrom refuses with ErrElsewhere when t is not in the lane from; an empty
// from is not checked.
func CheckFrom(t *ticket.Ticket, from string) error {
	if from != "" && t.Status != from {
		return fmt.Errorf("%w: it is in %s now, not %s; nothing was written", ErrElsewhere, t.Status, from)
	}
	return nil
}

// Answered empties t's question where it still reads as the one answered: a
// newer one stays.
func Answered(t *ticket.Ticket, question string) error {
	if question == "" || t.Question != question {
		return nil
	}
	if err := t.Doc().SetScalar(ticket.FieldQuestion, ""); err != nil {
		return err
	}
	t.Question = ""
	return nil
}

// closeQuestion empties the question field where the move answers it and
// returns the note the move has to write. Leaving a lane that requires a
// question closes the one that was open there; a question the move brings
// along, or a target that asks too, keeps the field. The text of a question
// that no longer stands in the field goes into the note, once, on one line.
func closeQuestion(t *ticket.Ticket, lanes *lane.Set, req Request, asked string) (string, error) {
	note := strings.TrimSpace(req.Note)
	if l, ok := lanes.Get(t.Status); !ok || !l.RequiresQuestion {
		return note, Answered(t, req.Answers)
	}
	// Empty here means somebody else closed it, and recorded what they chose to.
	was := t.Question
	if dst, ok := lanes.Get(req.To); req.Question == "" && !(ok && dst.RequiresQuestion) {
		if err := Answered(t, asked); err != nil {
			return "", err
		}
	}
	one := strings.Join(strings.Fields(asked), " ")
	if one == "" || was == "" || t.Question == asked {
		return note, nil
	}
	line := "Question was: " + one
	for _, l := range strings.Split(note, "\n") {
		if strings.Join(strings.Fields(l), " ") == line {
			return note, nil
		}
	}
	return strings.TrimSpace(note + "\n\n" + line), nil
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
}

// Moved, when set, is called after every move that wrote: the CLI's, the
// TUI's and any later caller's alike, so a plugin subscribed to moves hears
// about each of them however it was made. from is the lane the ticket left.
// It is set once at startup by the binary (internal/cli), which owns what a
// plugin is told; a nil Moved calls nothing.
var Moved func(s *ticket.Store, t *ticket.Ticket, from string, lanes *lane.Set)

// errGated leaves a write whose ticket the gate refused.
var errGated = errors.New("move: refused by the gates")

// Move performs one lane change: optional persisted staging, the gate, the
// write, the settle — in that order, the same order every caller ran alone.
func Move(s *ticket.Store, env gate.Env, id string, req Request) (*Result, error) {
	if req.Write != nil {
		return moveThrough(s, env, id, req)
	}
	t, err := s.Load(id)
	if err != nil {
		return nil, err
	}
	asked := req.asked(t)
	// The staged fields of a checked move are written only by a write that has
	// checked the ticket.
	later := (req.From != "" || req.Check != nil) && req.Stage != nil
	if req.Stage != nil && !later {
		if _, err := s.Mutate(t.ID, req.Stage); err != nil {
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
		res, err := judgeAndMove(s, env, t.ID, req, asked, later)
		if !errors.Is(err, ticket.ErrChanged) || tries == 5 {
			return res, err
		}
	}
}

// judgeAndMove asks the gate and writes the move on the very state the gate was
// asked about, or fails with ticket.ErrChanged and has written nothing. later says
// that what Stage sets is written by the move, or with its refusal.
func judgeAndMove(s *ticket.Store, env gate.Env, id string, req Request, asked string, later bool) (*Result, error) {
	// A ticket no write may go to has no gaps to list.
	t, err := s.Writable(id)
	if err != nil {
		return nil, err
	}
	unchanged := ticket.Unchanged(t)
	// Asked before anything is judged from the wrong lane.
	if err := req.check(t); err != nil {
		return nil, err
	}
	if later {
		if err := req.stage(t); err != nil {
			return nil, err
		}
	}

	j, err := judge(env, t, req)
	if err != nil {
		return nil, err
	}
	req.To = j.to
	if len(j.refused) > 0 && !req.Force {
		if later {
			// A refused move keeps what was typed, unless the ticket left.
			if t, err = s.Mutate(t.ID, func(t *ticket.Ticket) error {
				if err := req.check(t); err != nil {
					return err
				}
				return req.stage(t)
			}); err != nil {
				return nil, err
			}
		}
		return &Result{Ticket: t, Refused: j.refused}, nil
	}

	from := t.Status
	t, err = s.Mutate(t.ID, func(t *ticket.Ticket) error {
		if err := unchanged(t); err != nil {
			return err
		}
		if later {
			if err := req.stage(t); err != nil {
				return err
			}
		}
		return apply(t, env, req, j, asked)
	})
	if err != nil {
		return nil, err
	}
	return landed(s, env, req, t, from, j), nil
}

// moveThrough is Move for a Write: everything is judged and applied on the one
// ticket it hands over.
func moveThrough(s *ticket.Store, env gate.Env, id string, req Request) (*Result, error) {
	var j judgement
	var from string
	var judged *ticket.Ticket
	t, err := req.Write(id, func(t *ticket.Ticket) error {
		if err := req.check(t); err != nil {
			return err
		}
		asked := req.asked(t)
		if req.Stage != nil {
			if err := req.stage(t); err != nil {
				return err
			}
		}
		var err error
		judged, from = t, t.Status
		if j, err = judge(env, t, req); err != nil {
			return err
		}
		if len(j.refused) > 0 && !req.Force {
			return errGated
		}
		req := req // this may run again, on the lane asked for
		req.To = j.to
		return apply(t, env, req, j, asked)
	})
	if errors.Is(err, errGated) {
		return &Result{Ticket: judged, Refused: j.refused}, nil
	}
	if err != nil {
		return nil, err
	}
	req.To = j.to
	return landed(s, env, req, t, from, j), nil
}

// check is CheckFrom and the caller's own Check.
func (req *Request) check(t *ticket.Ticket) error {
	if err := CheckFrom(t, req.From); err != nil {
		return err
	}
	if req.Check != nil {
		return req.Check(t)
	}
	return nil
}

// asked is the question this move may close, read before Stage can replace it.
func (req *Request) asked(t *ticket.Ticket) string {
	switch {
	case req.Answers != "":
		return req.Answers
	case req.Shown != nil:
		return *req.Shown
	}
	return t.Question
}

// stage runs Stage and reads t again from what it wrote.
func (req *Request) stage(t *ticket.Ticket) error {
	if err := req.Stage(t); err != nil {
		return err
	}
	d, err := ticket.Decode(t.Doc(), t.Path)
	if err != nil {
		return err
	}
	*t = *d
	return nil
}

// judgement is what the gate made of a move, and what the write takes from it.
type judgement struct {
	refused  gate.Violations
	claiming bool
	derived  []string
	// left is why the ticket leaves the short path, "" when it does not, and to
	// the lane it goes to then: the one asked for otherwise.
	left, to string
	// ahead says that to lies in front of the lane asked for. The lane the ticket
	// leaves passed the work, so that is no send-back.
	ahead bool
}

func judge(env gate.Env, t *ticket.Ticket, req Request) (judgement, error) {
	j := judgement{claiming: req.ClaimOnPull && strings.TrimSpace(t.Assignee) == ""}
	gated := t
	if j.claiming {
		// The gate judges the pull as if the claim had happened — staged in
		// memory, written only if the move lands.
		copy := *t
		copy.Assignee = req.Actor
		gated = &copy
	}
	// Before the gate, which then judges the ticket as one of the full path.
	var err error
	if j.left, j.to, err = LeavesShortPath(env, t, req); err != nil {
		return j, err
	}
	j.ahead = j.left != "" && j.to != req.To
	req.To = j.to
	if j.left != "" {
		copy := *gated
		copy.ShortPath, copy.ShortPathWhy = "", ""
		gated = &copy
	}
	j.refused = gate.CheckAdvance(env, gated, gate.Request{
		Landed: j.ahead,
		To:     req.To, Question: req.Question, Reason: req.Reason,
		Actor: req.Actor, ActorAliases: req.ActorAliases,
		Interactive: req.Interactive, ByPerson: req.ByPerson,
	})
	if len(j.refused) > 0 && !req.Force {
		return j, nil
	}
	// A lane that requires commits gets them written in the move itself, from
	// the very derivation its gate just accepted: same function, same HEAD.
	// Before this only a doorway's settle stamped, so a plain move into done
	// passed the gate on derived commits and recorded none — and the logbook
	// that stamped later often ran from a checkout that no longer reached the
	// ticket's branch, and wrote an empty list.
	if l, ok := env.Lanes.Get(req.To); ok && l.RequiresCommits && env.DeriveCommits != nil {
		j.derived = env.DeriveCommits(t)
	}
	return j, nil
}

// apply is the move's whole change to the document.
func apply(t *ticket.Ticket, env gate.Env, req Request, j judgement, asked string) error {
	if len(j.derived) > 0 {
		merged := ticket.MergeCommits(j.derived, t.Commits)
		if err := t.Doc().SetList(ticket.FieldCommits, merged); err != nil {
			return err
		}
		t.Commits = merged
	}
	if j.claiming {
		if err := t.Doc().SetScalar(ticket.FieldAssignee, req.Actor); err != nil {
			return err
		}
		t.Assignee = req.Actor
	}
	if err := recordApproval(t, env, req); err != nil {
		return err
	}
	// Before the status is written: it judges the lane being left.
	note, err := closeQuestion(t, env.Lanes, req, asked)
	if err != nil {
		return err
	}
	if j.left != "" {
		if err := clearShortPath(t, j.left, req.Actor); err != nil {
			return err
		}
	}
	if !j.ahead && env.Lanes.SendsBack(t.Status, req.To) {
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
}

// landed is what follows a write: the warning, the lane's settle, the plugins.
func landed(s *ticket.Store, env gate.Env, req Request, t *ticket.Ticket, from string, j judgement) *Result {
	res := &Result{Ticket: t, Claimed: j.claiming, DoDUnticked: untickedDoD(env.Lanes, t, from, req.To), LeftShortPath: j.left}
	if req.Force && len(j.refused) > 0 {
		res.Overrode = j.refused
	}
	if l, ok := env.Lanes.Get(req.To); ok {
		res.Holds = l.Holds
		res.Trimmed, res.Kept, res.Filed, res.SettleErr = lane.Settle(s, l, req.Folder, t.ID, req.Prepare)
	}
	if Moved != nil {
		Moved(s, t, from, env.Lanes)
	}
	return res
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
	for _, line := range strings.Split(t.ReviewGaps, "\n") {
		if strings.HasPrefix(strings.ToLower(strings.TrimLeft(line, " \t-*•")), "blocker:") {
			return true
		}
	}
	return false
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

// recordApproval keeps the ticket's approved list in step with the move,
// written by the move itself so every path - the board, the cockpit's Accept,
// a person's --force at a terminal - records it the same way, and no 'jaira
// set' can. A forward move out of a lane only a person may leave, and that
// a lane's requires-approval names, adds "<lane> by <actor>", replacing that
// lane's older entry - parking the ticket is no approval, and an exit no
// gate reads (signoff into done) writes nothing; a move back to an
// approved lane or before it takes that approval off, since the work it
// approved is being redone.
func recordApproval(t *ticket.Ticket, env gate.Env, req Request) error {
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
