package cli

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/edit"
	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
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

// workPlace is one checkout that can hold a ticket's code, or the
// remote-tracking branches, the ticket's file there ("" where it has none) and
// the ticket's commits it reaches (their patch ids once the hunt compares).
type workPlace struct {
	repo *gitrepo.Repo
	file string
	shas []string
	// passed says a hunt judged here covers them.
	passed bool
}

// holds says p reaches every commit q does.
func (p workPlace) holds(q workPlace) bool {
	return !slices.ContainsFunc(q.shas, func(sha string) bool { return !slices.Contains(p.shas, sha) })
}

// inOwnTree reads a ticket's commits and bug hunt in every place that can hold
// its code: the served checkout, which does not reach the branch of a ticket
// worked elsewhere, each worktree of the ticket, and the remote-tracking
// branches, where work merged on the server is. A worktree that cannot be
// read — deleted and not pruned, no repository any more — has no commits, and
// so counts for nothing. Places are compared by patch, so a branch rebased here
// and the old copy still on the remote are the same work.
//
// at, when not nil, learns which place still owes a hunt.
func (w *webSource) inOwnTree(env gate.Env, at *pageAt) gate.Env {
	trees := worktrees(w.s.Root)
	served := &gitrepo.Repo{Dir: w.s.WorkTree()}
	places := func(t *ticket.Ticket) []workPlace {
		var out []workPlace
		add := func(repo *gitrepo.Repo, file string) {
			shas, _ := repo.CommitsForTicket(file, t.ID) // best effort, as edit.DeriveCommits
			out = append(out, workPlace{repo: repo, file: file, shas: shas})
		}
		for _, tree := range trees {
			if !tree.isFor(ticket.Handle(t.ID)) {
				continue
			}
			file := ""
			if m, _ := filepath.Glob(filepath.Join(tree.dir, ticket.DirName, ticket.TicketsSubdir, t.ID+"*.md")); len(m) > 0 {
				file = m[0]
			}
			add(&gitrepo.Repo{Dir: tree.dir}, file)
		}
		add(served, t.Path)
		// Last: a copy of a patch listed before it is left out.
		add(&gitrepo.Repo{Dir: served.Dir, Revs: []string{"--remotes"}}, t.Path)
		return out
	}
	patches := func(all []workPlace) map[string]string {
		var shas []string
		for _, p := range all {
			shas = ticket.MergeCommits(shas, p.shas)
		}
		return served.PatchIDs(shas)
	}
	env.DeriveCommits = func(t *ticket.Ticket) []string {
		all := places(t)
		keys := patches(all)
		var shas []string
		listed := map[string]bool{}
		for _, p := range all {
			for _, sha := range p.shas {
				// A checkout's own history is listed whole, as ever.
				if len(p.repo.Revs) > 0 && listed[keys[sha]] || slices.Contains(shas, sha) {
					continue
				}
				listed[keys[sha]] = true
				shas = append(shas, sha)
			}
		}
		return shas
	}
	// Every place owes a hunt, unless another holds all of its work and more;
	// of places with the same commits one passing hunt is enough. The answer is
	// the first place that has none, else a passing one. Merges are no work of
	// their own here: a named merge would make its checkout owe a hunt that
	// could never cover the branch's later commits.
	env.Hunt = func(t *ticket.Ticket) gate.HuntReport {
		all := places(t)
		reports := make([]gitrepo.HuntReport, len(all))
		for i, p := range all {
			all[i].shas = p.repo.NoMerges(p.shas)
		}
		keys := patches(all)
		for i := range all {
			for j, sha := range all[i].shas {
				all[i].shas[j] = keys[sha]
			}
		}
		for i, p := range all {
			if slices.ContainsFunc(all, func(q workPlace) bool { return q.holds(p) && !p.holds(q) }) {
				continue
			}
			tk := *t
			tk.Path = p.file
			reports[i] = p.repo.HuntCheck(&tk)
			all[i].passed = reports[i].State == gitrepo.HuntOK || reports[i].State == gitrepo.HuntSkipped
		}
		var answer gitrepo.HuntReport
		for i, rep := range reports {
			switch {
			case !rep.CodeChanged:
			case all[i].passed:
				answer = rep
			case !slices.ContainsFunc(all, func(q workPlace) bool {
				return q.passed && q.holds(all[i]) && all[i].holds(q)
			}):
				if at != nil {
					at.served, at.owed = served.Dir, all[i].repo
				}
				return gate.HuntReport(rep)
			}
		}
		return gate.HuntReport(answer)
	}
	return env
}

// unseen refuses a decision on a file whose queued write the ref has moved
// past: the page shows the file, and the person has not seen what the ref says.
func (w *webSource) unseen(t *ticket.Ticket) error {
	if !w.y.Overtaken(t) {
		return nil
	}
	return fmt.Errorf("%s: a write here has not been sent and the ticket changed on the remote since; nothing was written — it is being sent now; read the ticket and press again: %w",
		ticket.Handle(t.ID), web.ErrConflict)
}

// offRef says the page shows t as its ref has it: no file here, or an older one.
func offRef(t *ticket.Ticket) bool { return t.RefOnly || t.BehindRef }

// unread refuses a decision that names no version for a ticket with no current
// file here: the page names one for what it shows from a ref, so it showed an
// older state.
func unread(t *ticket.Ticket) error {
	return fmt.Errorf("%s: changed since the page read it; nothing was written — read it again: %w",
		ticket.Handle(t.ID), web.ErrConflict)
}

// moveOne is 'jaira move' for one ticket, with w.mu held. A ticket that landed
// is appended to landed, for the caller to run the hook for once the lock is
// gone.
func (w *webSource) moveOne(id string, in web.MoveInput, fetched fetchOutcome, landed *[]*ticket.Ticket) (res web.MoveResult, err error) {
	res.ID = id
	w.late.begin()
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
	}{
		{what: "the question", in: in.Question}, {what: "the reason", in: in.Reason},
		{what: "the note", in: in.Note}, {what: "the outcome (what)", in: in.What},
		{what: "the outcome (why)", in: in.Why}, {what: "the outcome (resolves)", in: in.Resolves},
	}
	for i := range texts {
		c, err := edit.CleanText(texts[i].what, texts[i].in)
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
	if err := w.unseen(t); err != nil {
		return res, webErr(err)
	}
	// Judged as the page shows it, and written where edit.Write writes it.
	onRef := offRef(t)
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
	if onRef && in.Version == "" {
		return res, unread(t)
	}
	// Writing the ref fetches too: refused here, before that one could hang. A copy
	// of the ticket queues its write where the remote only is out of reach.
	if t.RefOnly && fetched.offline {
		return res, fmt.Errorf("%s can only be written on its ref here, and the remote could not be reached for a card before it, so it was not asked again\n  nothing was written; try again when the remote is reachable", ticket.Handle(t.ID))
	}
	if onRef && fetched.noAnswer {
		return res, fmt.Errorf("%s: the branches got %s, and the ticket is written on its ref here, so nothing was written — press again: %w",
			ticket.Handle(t.ID), fetched.problem, web.ErrConflict)
	}
	res.FetchError = fetched.problem

	from, ok := env.Lanes.Get(t.Status)
	// The board's accept: a person pressing the key.
	accept := ok && from.RequiresHumanExit && target.Terminal && env.Lanes.Index(target.ID) > env.Lanes.Index(t.Status)
	if len(in.Confirm) > 0 && (!accept || in.Version == "") {
		return res, invalid("confirm is taken by the accept only, and only with version")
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

	// Asked inside the write, of the ticket that is written.
	check := func(t *ticket.Ticket) error {
		if err := w.unseen(t); err != nil {
			return err
		}
		if err := edit.CheckVersion(t, in.Version); err != nil {
			return err
		}
		// The outcome is the output of the lane that produces it, as in the command.
		if err := guardOutcome(t, env.Lanes, map[string]string{
			ticket.FieldOutcomeWhat: what, ticket.FieldOutcomeWhy: why, ticket.FieldOutcomeResolves: resolves,
		}); err != nil {
			return fmt.Errorf("%w: %w", err, web.ErrConflict)
		}
		return nil
	}

	// What the person typed is written before the gate runs and a refused move
	// keeps it, as the command's staging does: one request, one move.
	stage := edit.StageMoveFields(question, reason, what, why, resolves)
	if len(in.Confirm) > 0 {
		fields := stage
		stage = func(t *ticket.Ticket) error {
			if fields != nil {
				if err := fields(t); err != nil {
					return err
				}
			}
			return confirmItems(t, in.Confirm, w.s.Actor, time.Now())
		}
	}

	req := move.Request{
		To: target.ID, From: in.From, Actor: w.s.Actor, ActorAliases: coreidentity.Aliases(w.root),
		Check: check, Force: in.Force, Question: question, Reason: reason, Note: note, Answers: in.Answers, Shown: in.Shown,
		Stage:  stage,
		Folder: coreidentity.LogbookFolder(w.s.Actor, time.Now()),
		Prepare: func(tk *ticket.Ticket) error {
			_, err := w.s.StampCommits(tk, env.DeriveCommits, ticket.StillIn(tk.Status))
			return err
		},
	}
	if accept {
		// The page cannot tell a
		// person from another local process (any request that reaches 127.0.0.1
		// with a JSON body counts), so any such request can accept from signoff.
		// That is intended: the spec makes a web write a person's write, and the
		// accept path is what DoD 4 asks of the API. TestWebAcceptIsAnyLocalRequests.
		req.Interactive = true
	} else {
		req.ByPerson, req.ClaimOnPull = true, true
	}
	if onRef {
		// Deciding takes nobody's ticket over; taking a card up claims it, as
		// with a file. What was judged above holds for one lane only.
		if ok && personsLane(from) || in.Answers != "" {
			req.ClaimOnPull = false
		}
		req.From = t.Status
	}
	// Ticks and move are one write: a refused move.Move without Write keeps what
	// was staged.
	if onRef || len(in.Confirm) > 0 {
		req.Write = func(id string, change func(*ticket.Ticket) error) (*ticket.Ticket, error) {
			return edit.Write(w.s, w.y, id, "", "moved", "press again", change)
		}
	}
	at := pageAt{onRef: onRef}
	env = w.inOwnTree(env, &at)

	r, err := move.Move(w.s, env, t.ID, req)
	if err != nil {
		return res, webErr(pageErr(t, err))
	}
	if len(r.Refused) > 0 {
		at.noRemote = len(gitref.Remotes(w.s.WorkTree())) == 0
		refused := pageWords(r.Refused, env.Lanes, t, at)
		return res, &web.MoveRefusal{Refused: fetched.say(refused), ForceAllowed: true, Needs: needsOf(r.Refused)}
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

// say adds to the refusals judged by commits that they may be judged on old
// branches.
func (f fetchOutcome) say(vs gate.Violations) gate.Violations {
	if f.problem == "" {
		return vs
	}
	for i := range vs {
		switch vs[i].Code {
		case gate.CodeNeedsCommits, gate.CodeNeedsBughunt, gate.CodeNeedsClosing, gate.CodeHuntUncommitted:
			vs[i].Message += fmt.Sprintf(". The branches could not be fetched (%s), so this was judged on what was fetched last", f.problem)
		}
	}
	return vs
}

// confirmItems ticks what the person confirmed in the accept dialog. An item
// that no longer reads as the page showed it refuses the whole write.
func confirmItems(t *ticket.Ticket, confirm []web.Confirm, actor string, now time.Time) error {
	body := t.Doc().Body()
	seen := map[int]bool{}
	for _, c := range confirm {
		i := c.N - 1
		if i < 0 || i >= len(t.DoDItems) || seen[i] || t.DoDItems[i].Text != c.Text || t.DoDItems[i].Settled() {
			return fmt.Errorf("%s: criterion %d is not as the page showed it; nothing was written — read it again: %w",
				ticket.Handle(t.ID), c.N, web.ErrConflict)
		}
		seen[i] = true
		proof := fmt.Sprintf("confirmed by %s in the web board on %s", actor, now.Format("2006-01-02"))
		if was := t.DoDItems[i].Proof; was != "" {
			proof = was + "; " + proof
		}
		var err error
		if body, err = ticket.SetItemState(body, ticket.SectionDoD, i, ticket.StateDone); err != nil {
			return err
		}
		if body, err = ticket.SetItemProof(body, ticket.SectionDoD, i, proof); err != nil {
			return err
		}
	}
	t.Doc().SetBody(body)
	return nil
}

func (w *webSource) Move(id string, in web.MoveInput) (web.MoveNotes, error) {
	var landed []*ticket.Ticket
	var res web.MoveResult
	var err error
	var actor string
	fetched := w.fetchFor([]string{id}, in.To)
	func() {
		defer w.begin()() // a panic in the move must not leave the write lock held
		res, err = w.moveOne(id, in, fetched, &landed)
		actor = w.s.Actor
	}()
	fireMoved(w.root, actor, landed)
	return res.MoveNotes, err
}

// byTicket names ids and the keys of from by the ticket they resolve to, so
// that no spelling of an id slips past its lane check: the distinct tickets in
// the order of ids, the value each has in from (the lane or the question it was
// shown in), and those from gives two. field is from's name in the request.
// An id that resolves to nothing stands for itself.
func (w *webSource) byTicket(field string, ids []string, from map[string]string) (tickets []string, lanes map[string]string, clash map[string]bool, err error) {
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
			return nil, nil, nil, invalid("%s names %q, which ids does not", field, id)
		}
		if first, ok := lanes[k]; ok && first != from[id] {
			clash[k] = true
		}
		lanes[k] = from[id]
	}
	return tickets, lanes, clash, nil
}

func (w *webSource) MoveMany(ids []string, in web.MoveInput, from, shown, version map[string]string) ([]web.MoveResult, error) {
	var landed []*ticket.Ticket
	results := make([]web.MoveResult, 0, len(ids))
	var actor string
	var err error
	if len(in.Confirm) > 0 {
		return nil, invalid("a bulk move takes no confirm")
	}
	fetched := w.fetchFor(ids, in.To)
	func() {
		defer w.begin()() // a panic in the move must not leave the write lock held
		tickets, lanes, clash, e := w.byTicket("from", ids, from)
		if err = e; err != nil {
			return
		}
		_, asked, unsure, e := w.byTicket("shown", ids, shown)
		if err = e; err != nil {
			return
		}
		_, versions, stale, e := w.byTicket("version", ids, version)
		if err = e; err != nil {
			return
		}
		for _, id := range tickets {
			res := web.MoveResult{ID: id}
			var moveErr error
			switch {
			case clash[id]:
				moveErr = invalid("from names two lanes for %s; nothing was written", id)
			case stale[id]:
				moveErr = invalid("version names two versions for %s; nothing was written", id)
			default:
				in.From, in.Shown, in.Version = lanes[id], nil, versions[id]
				if q, ok := asked[id]; ok {
					if unsure[id] {
						q = "" // two questions for one ticket: empty neither
					}
					in.Shown = &q
				}
				res, moveErr = w.moveOne(id, in, fetched, &landed)
				// An unreachable remote is asked once, not once per card.
				var r *edit.Refusal
				if errors.As(moveErr, &r) && r.Reason == "no_remote" {
					fetched.offline = true
				}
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
