package cli

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/edit"
	"github.com/BeMuCa/jaira/core/gate"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/move"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// The lane change of the page. It is the terminal board's move, not the
// command's: a person drags the card, so it is a person's move (ByPerson,
// claim on pull, a note when work leaves a person's lane for an earlier one),
// and a forward move out of a lane only a person may leave into the terminal
// lane is the board's accept (Interactive). The gates, the write and the
// lane's settle are core/move's, as for both of them.

// needsOf names the request fields that would satisfy the violations: what a
// page has to ask the person for before it tries again.
func needsOf(vs gate.Violations) []string {
	asks := map[string]string{
		ticket.FieldQuestion: "question", ticket.FieldBlockedReason: "reason",
		ticket.FieldOutcomeWhat: "what", ticket.FieldOutcomeWhy: "why", ticket.FieldOutcomeResolves: "resolves",
	}
	needs := []string{}
	for _, v := range vs {
		if n, ok := asks[v.Field]; ok && !slices.Contains(needs, n) {
			needs = append(needs, n)
		}
	}
	return needs
}

// moveGateEnv is the gates' environment for t's board, with nothing of the
// process shared: the page's people, the page's store.
func (w *webSource) moveGateEnv(t *ticket.Ticket) (gate.Env, error) {
	env, _, _, err := edit.GateEnv(w.s, t.Board, coreidentity.People(w.root), prWaiter(w.s))
	return env, err
}

// moveOne is 'jaira move' for one ticket, with w.mu held. A ticket that landed
// is appended to landed, for the caller to run the hook for once the lock is
// gone.
func (w *webSource) moveOne(id string, in web.MoveInput, landed *[]*ticket.Ticket) (res web.MoveResult, err error) {
	res.ID = id
	w.late.wrote = nil
	defer func() { res.Recorded = w.late.recorded() }()
	if w.beforeMove != nil {
		w.beforeMove()
	}
	to := strings.TrimSpace(in.To)
	if to == "" {
		return res, invalid("to names the lane to move to")
	}
	texts := []struct {
		what string
		in   string
		out  string
		note bool
	}{
		{what: "the question", in: in.Question}, {what: "the reason", in: in.Reason},
		{what: "the note", in: in.Note, note: true}, {what: "the outcome (what)", in: in.What},
		{what: "the outcome (why)", in: in.Why}, {what: "the outcome (resolves)", in: in.Resolves},
	}
	for i := range texts {
		clean := edit.CleanText
		if texts[i].note {
			clean = edit.CleanNote
		}
		c, err := clean(texts[i].what, texts[i].in)
		if err != nil {
			return res, webErr(err)
		}
		texts[i].out = strings.TrimSpace(c)
	}
	question, reason, noteText := texts[0].out, texts[1].out, texts[2].out
	what, why, resolves := texts[3].out, texts[4].out, texts[5].out

	t, err := w.s.Load(id)
	if err != nil {
		return res, webErr(err)
	}
	res.ID = t.ID
	// Before anything is judged by the lane the ticket is in now; move.Move
	// asks again inside the write.
	if err := move.CheckFrom(t, in.From); err != nil {
		return res, webErr(err)
	}
	env, err := w.moveGateEnv(t)
	if err != nil {
		return res, webErr(err)
	}
	target, ok := env.Lanes.Get(to)
	if !ok {
		return res, invalid("no lane %q on this board; the lanes are %s", to, strings.Join(env.Lanes.IDs(), ", "))
	}
	if t.Status == target.ID {
		res.Unchanged = true
		return res, nil
	}

	// Work a person sends back out of their own lane leaves with the reason, as
	// in the terminal board; no override reaches it, since the gate does not
	// know about it.
	note := noteText
	if env.Lanes.PersonSendBack(t.Status, target.ID) {
		if noteText == "" {
			return res, &web.MoveRefusal{
				Refused: []gate.Violation{{Code: "needs_note", Field: "note",
					Message: fmt.Sprintf("work sent back from %s to %s needs a note saying what is still open", t.Status, target.ID)}},
				Needs: []string{"note"},
			}
		}
		note = lane.SendBackNote(target.ID, t.Status, noteText)
	}

	// The outcome is the output of the lane that produces it, as in the command.
	if err := guardOutcome(t, env.Lanes, map[string]string{
		ticket.FieldOutcomeWhat: what, ticket.FieldOutcomeWhy: why, ticket.FieldOutcomeResolves: resolves,
	}); err != nil {
		return res, fmt.Errorf("%w: %w", err, web.ErrConflict)
	}

	// What the person typed is written before the gate runs and a refused move
	// keeps it, as the command's staging does: one request, one move.
	stage := edit.StageMoveFields(question, reason, what, why, resolves)

	req := move.Request{
		To: target.ID, From: in.From, Actor: w.s.Actor, ActorAliases: coreidentity.Aliases(w.root),
		Force: in.Force, Question: question, Reason: reason, Note: note,
		Stage:  stage,
		Reload: func() (gate.Env, error) { return w.moveGateEnv(t) },
		Folder: coreidentity.LogbookFolder(w.s.Actor, time.Now()),
		Prepare: func(tk *ticket.Ticket) error {
			_, err := w.s.StampCommits(tk, env.DeriveCommits)
			return err
		},
	}
	if from, ok := env.Lanes.Get(t.Status); ok && from.RequiresHumanExit && target.Terminal &&
		env.Lanes.Index(target.ID) > env.Lanes.Index(t.Status) {
		// The board's accept: a person pressing the key. The page cannot tell a
		// person from another local process (any request that reaches 127.0.0.1
		// with a JSON body counts), so any such request can accept from signoff.
		// That is intended: the spec makes a web write a person's write, and the
		// accept path is what DoD 4 asks of the API. TestWebAcceptIsAnyLocalRequests.
		req.Interactive = true
	} else {
		req.ByPerson, req.ClaimOnPull = true, true
	}

	r, err := move.Move(w.s, env, t.ID, req)
	if err != nil {
		return res, webErr(err)
	}
	if len(r.Refused) > 0 {
		return res, &web.MoveRefusal{Refused: r.Refused, ForceAllowed: true, Needs: needsOf(r.Refused)}
	}
	res.Moved = true
	res.Overrode, res.DoDUnticked = r.Overrode, r.DoDUnticked
	if r.SettleErr != nil {
		res.TrimError = r.SettleErr.Error()
	}
	*landed = append(*landed, r.Ticket)
	return res, nil
}

// fireMoved runs the user's hook for each ticket that landed. It runs after
// the lock is released: a script may take its five seconds.
func fireMoved(root, actor string, landed []*ticket.Ticket) {
	for _, t := range landed {
		fireHookAs("move", root, actor, t)
	}
}

func (w *webSource) Move(id string, in web.MoveInput) (web.MoveNotes, error) {
	var landed []*ticket.Ticket
	var res web.MoveResult
	var err error
	var actor string
	func() {
		defer w.begin()() // a panic in the move must not leave the write lock held
		res, err = w.moveOne(id, in, &landed)
		actor = w.s.Actor
	}()
	fireMoved(w.root, actor, landed)
	return res.MoveNotes, err
}

// byTicket names ids and the keys of from by the ticket they resolve to, so
// that no spelling of an id slips past its lane check: the distinct tickets in
// the order of ids, the lane each was shown in, and those from gives two lanes.
// An id that resolves to nothing stands for itself.
func (w *webSource) byTicket(ids []string, from map[string]string) (tickets []string, lanes map[string]string, clash map[string]bool, err error) {
	key := func(id string) string {
		if t, err := w.s.Load(id); err == nil {
			return t.ID
		}
		return id
	}
	named := map[string]bool{}
	for _, id := range ids {
		if k := key(id); !named[k] {
			named[k] = true
			tickets = append(tickets, k)
		}
	}
	lanes, clash = map[string]string{}, map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(from)) {
		k := key(id)
		if !named[k] {
			return nil, nil, nil, invalid("from names %q, which ids does not", id)
		}
		if first, ok := lanes[k]; ok && first != from[id] {
			clash[k] = true
		}
		lanes[k] = from[id]
	}
	return tickets, lanes, clash, nil
}

func (w *webSource) MoveMany(ids []string, in web.MoveInput, from map[string]string) ([]web.MoveResult, error) {
	var landed []*ticket.Ticket
	results := make([]web.MoveResult, 0, len(ids))
	var actor string
	var err error
	func() {
		defer w.begin()() // a panic in the move must not leave the write lock held
		tickets, lanes, clash, e := w.byTicket(ids, from)
		if err = e; err != nil {
			return
		}
		for _, id := range tickets {
			res := web.MoveResult{ID: id}
			var moveErr error
			if clash[id] {
				moveErr = invalid("from names two lanes for %s; nothing was written", id)
			} else {
				in.From = lanes[id]
				res, moveErr = w.moveOne(id, in, &landed)
			}
			if moveErr != nil {
				res.Fail(moveErr)
				res.Elsewhere = errors.Is(moveErr, move.ErrElsewhere)
			}
			results = append(results, res)
		}
		actor = w.s.Actor
	}()
	fireMoved(w.root, actor, landed)
	return results, err
}
