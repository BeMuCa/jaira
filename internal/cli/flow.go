package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/move"
	"github.com/BeMuCa/jaira/core/role"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

func newMoveCmd() *cobra.Command {
	var (
		to, question, executedBy string
		reason                   string
		what, why, resolves      string
		commits                  []string
		commitsFrom              string
		force                    bool
		dryRun                   bool
		noContinue               bool
		fromLane                 string
	)
	cmd := &cobra.Command{
		Use:     "move <id>",
		Aliases: []string{"advance"},
		Short:   "Move a ticket to another lane",
		Long: `Moves a ticket, applying the gates for the lane being left and the lane
being entered.

The gates are checked here, at the moment of mutation, rather than only when work
is discovered. An agent that skips 'jaira next' and calls this directly is held
to exactly the same rules.

Moving to a lane the ticket is already in succeeds and changes nothing, so this
command is safe to retry.

Moved back out of a lane a person owns into one an agent works, the ticket's
worker goes on, on whichever computer it runs, as with 'jaira worker continue'.
Only where jaira started one for it; --no-continue leaves it alone. When that
computer does not answer within two minutes, stderr says how to go on here.

--dry-run answers "would this be refused, and why" without writing anything: the
same fields are staged in memory, the same gates run, and the exit code is the
one the real move would have returned.`,
		Args:    exactArgs(1),
		PostRun: warnNewerRelease,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			if to == "" {
				return fail(ExitUsage, "usage", "--to is required")
			}
			t, err := s.Load(args[0])
			if err != nil {
				return err
			}
			env, err := envFor(s, t)
			if err != nil {
				return err
			}

			// The ticket's code may live in a second repository, one this
			// board's git cannot see. Its commits are found there by the same
			// message search and recorded as "<repo>@<sha>" — the directory is
			// asked at this one call and never written onto the ticket, which
			// every teammate shares and on whose machine it means nothing.
			if commitsFrom != "" {
				found, err := (&gitrepo.Repo{Dir: commitsFrom}).CommitsElsewhere(s.WorkTree(), t.ID)
				switch {
				case errors.Is(err, gitrepo.ErrSameRepository):
					return fail(ExitUsage, "same_repository",
						"--commits-from %s: that is the board's own repository, whose commits are found without the flag", commitsFrom)
				case err != nil:
					return fail(ExitUsage, "commits_from", "--commits-from %s: %v", commitsFrom, err)
				case len(found) == 0:
					return fail(ExitValidation, "no_commits_there",
						"--commits-from %s: no commit there names %s; name it in the commit message, as in 'fix(%s): ...'",
						commitsFrom, ticket.Handle(t.ID), ticket.Handle(t.ID))
				}
				commits = append(commits, found...)
			}

			// A lane's agent returns structured output; the tool validates it
			// against what the lane declared it produces, and rejects malformed
			// output with a reason the agent can read and retry against.
			if fromLane != "" {
				l, ok := env.Lanes.Get(fromLane)
				if !ok {
					return fail(ExitUsage, "no_such_lane", "no lane %q is installed", fromLane)
				}
				out, missing, err := readLaneOutput(cmd.InOrStdin(), l.Owes(t))
				if err != nil {
					return fail(ExitValidation, "bad_lane_output", "%v", err)
				}
				if len(missing) > 0 {
					return &codedError{
						code:   ExitValidation,
						reason: "incomplete_lane_output",
						message: fmt.Sprintf("lane %q requires %s in its output",
							l.ID, strings.Join(missing, ", ")),
					}
				}
				if what == "" {
					what = out.Outcome.What
				}
				if why == "" {
					why = out.Outcome.Why
				}
				if resolves == "" {
					resolves = out.Outcome.Resolves
				}
				if question == "" {
					question = out.Question
				}
				if executedBy == "" {
					executedBy = out.ExecutedBy
				}
				commits = append(commits, out.Commits...)
			}

			// Idempotent: re-running a satisfied move is a no-op success rather
			// than an error, because parallel agents retry.
			if t.Status == to && question == "" && reason == "" && what == "" && why == "" && resolves == "" && len(commits) == 0 {
				if g.jsonOut {
					return emit(cmd.OutOrStdout(), map[string]any{
						"ticket": ticketJSON(t, env.Lanes), "moved": false, "reason": "already_in_lane",
					})
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s is already in %s\n", ticket.Handle(t.ID), to)
				return nil
			}

			// The outcome is the output of the lane that produces it, and every
			// later lane reads it as input. A move out of another lane may fill
			// an empty field but not replace what is there: on 2026-10-11 review
			// agents passing --what wiped the implementer's account. Replacing
			// it on purpose is a 'jaira set', which says so.
			if err := guardOutcome(t, env.Lanes, map[string]string{
				ticket.FieldOutcomeWhat: what, ticket.FieldOutcomeWhy: why, ticket.FieldOutcomeResolves: resolves,
			}); err != nil {
				return err
			}

			// Apply the outcome and question fields first: a gate may require
			// them, and requiring two commands to satisfy one move would be a
			// poor contract for an agent.
			byMandate := func() bool { return !force && actsForPerson(s) }
			staged := func(t *ticket.Ticket) error {
				set := func(field, val string) error {
					if val == "" {
						return nil
					}
					return t.Doc().SetScalar(field, val)
				}
				if err := set(ticket.FieldQuestion, question); err != nil {
					return err
				}
				if err := set(ticket.FieldBlockedReason, reason); err != nil {
					return err
				}
				if err := set(ticket.FieldOutcomeWhat, what); err != nil {
					return err
				}
				if err := set(ticket.FieldOutcomeWhy, why); err != nil {
					return err
				}
				if err := set(ticket.FieldOutcomeResolves, resolves); err != nil {
					return err
				}
				if err := set(ticket.FieldExecutedBy, executedBy); err != nil {
					return err
				}
				// Moving an unassigned ticket claims it: capture leaves the
				// assignee empty, and pulling the ticket into work is the act
				// that makes it yours. Staged before the gate so the promotion
				// gate's assignee requirement is satisfied by the pull itself.
				// No move of an agent claims one that waits for acceptance, whatever
				// lane it names and even when it is refused: the mandate covers the
				// person's own tickets, and only they can say that it is theirs.
				if strings.TrimSpace(t.Assignee) == "" && (byPerson() || !gate.AwaitsAcceptance(env.Lanes, t.Status)) {
					if err := t.Doc().SetScalar(ticket.FieldAssignee, identity()); err != nil {
						return err
					}
				}
				if len(commits) > 0 {
					// Same union as everywhere else: what the ticket already
					// records first, the incoming shas appended if new. This
					// hand-rolled its own copy of the loop before
					// ticket.MergeCommits existed to share.
					merged := ticket.MergeCommits(t.Commits, commits)
					if err := t.Doc().SetList(ticket.FieldCommits, merged); err != nil {
						return err
					}
				}
				return nil
			}

			// A dry run stages the same fields the real move would, in memory,
			// and re-decodes so the gate sees exactly the ticket it would have
			// seen. Nothing reaches the disk. This exists because the only way
			// to ask "would this be refused, and why" used to be to try it: an
			// agent created and deleted a throwaway ticket to find out, and one
			// of the user's tickets was moved by accident probing a gate that
			// turned out not to refuse.
			if dryRun {
				if err := staged(t); err != nil {
					return err
				}
				if t, err = ticket.Decode(t.Doc(), t.Path); err != nil {
					return err
				}
				landed := false
				left, landing, err := move.LeavesShortPath(env, t, move.Request{To: to, Force: force})
				if err != nil {
					return err
				}
				if left != "" {
					fmt.Fprintf(cmd.ErrOrStderr(), "%s would leave the short path: %s; it would go to %s\n", ticket.Handle(t.ID), left, landing)
					t.ShortPath, t.ShortPathWhy = "", ""
					landed, to = landing != to, landing
				}
				req := gate.Request{
					Landed: landed,
					To:     to, Question: question, Reason: reason,
					Actor: identity(), ActorAliases: identityAliases(),
					ByPerson:  atATerminal(),
					ByMandate: byMandate(), OwnNames: coreidentity.Own(g.dir),
				}
				return reportDryRun(cmd, env, t, to, gate.CheckAdvance(env, t, req), force)
			}

			// The field holds the last run only; the notes keep every lane's,
			// which is what one model is compared with another by.
			worked := ""
			from, known := env.Lanes.Get(t.Status)
			if by := strings.Join(strings.Fields(executedBy), " "); by != "" && known && from.Agentic && t.Status != to {
				worked = fmt.Sprintf("worked: %s on %s%s", t.Status, by, workedMark)
			}
			res, err := move.Move(s, env, t.ID, move.Request{
				To:           to,
				Note:         worked,
				Actor:        identity(),
				ActorAliases: identityAliases(),
				Force:        force,
				Question:     question,
				Reason:       reason,
				Stage:        staged,
				Reload: func() (gate.Env, error) {
					return envFor(s, t)
				},
				ByPerson:  atATerminal(),
				ByMandate: byMandate, OwnNames: coreidentity.Own(g.dir),
				ForPerson: func(t *ticket.Ticket) {
					if err := journalAccepted(s, t); err != nil {
						fmt.Fprintf(cmd.ErrOrStderr(), "warning: the summary for the person will miss %s, for the journal could not be written: %v\n", ticket.Handle(t.ID), err)
					}
				},
				ShowHandovers: true,
				ClaimOnPull:   false,
				Folder:        logbookFolder(),
				Prepare: func(tk *ticket.Ticket) error {
					_, err := s.StampCommits(tk, env.DeriveCommits, ticket.StillIn(tk.Status))
					return err
				},
			})
			if err != nil {
				return err
			}
			if len(res.Refused) > 0 {
				return &codedError{
					code:       refusalCode(res.Refused),
					reason:     "gate_refused",
					message:    fmt.Sprintf("cannot move %s to %s:\n%s", ticket.Handle(t.ID), to, bullets(res.Refused)),
					violations: res.Refused,
				}
			}
			// A move is the event the other side wants to hear about now
			// rather than at their next fetch, so the user's own script gets
			// called with it.
			fireHook("move", s, res.Ticket)
			t = res.Ticket
			if res.LeftShortPath != "" {
				asked := to
				to = t.Status
				fmt.Fprintf(cmd.ErrOrStderr(), "%s left the short path: %s. It is in %s", ticket.Handle(t.ID), res.LeftShortPath, to)
				if to != asked {
					fmt.Fprintf(cmd.ErrOrStderr(), ", not in %s", asked)
				}
				fmt.Fprintln(cmd.ErrOrStderr(), ", and every lane counts again.")
			}
			// On stderr in both modes: --json keeps stdout to the data, and the
			// warning is for whoever drives the move, not for a parser.
			if res.DoDUnticked > 0 {
				fmt.Fprintf(cmd.ErrOrStderr(),
					"warning: Definition of Done: 0 of %d ticked — the terminal lane reads this list, not the plan. "+
						"Tick each with 'jaira dod %s <n> --done --proof \"<file:line or test>\"'.\n",
					res.DoDUnticked, ticket.Handle(t.ID))
			}
			// On stderr for the same reason: a handover that came in while the
			// lane was worked was never in its input, and this is the last
			// moment before the next lane builds on what it replaced.
			for _, h := range res.NewHandovers {
				fmt.Fprintf(cmd.ErrOrStderr(), "new handover from %s%s (%s, %s): %s\n",
					h.From, unverified(h), h.By, h.At.Format("2006-01-02 15:04"), h.Text)
			}

			// Not from the board or the page: both have their own way to the worker.
			var goesOn *continued
			if known && !noContinue && env.Lanes.GivesBack(from.ID, t.Status) {
				goesOn = continueAfterMove(cmd.Context(), t.ID, false, cmd.ErrOrStderr())
			}

			if g.jsonOut {
				out := map[string]any{
					"ticket": ticketJSON(t, env.Lanes), "moved": true,
					"overridden": force && len(res.Overrode) > 0,
					"trimmed":    trimmedJSON(res.Trimmed),
				}
				if res.LeftShortPath != "" {
					out["left_short_path"] = res.LeftShortPath
				}
				if goesOn != nil {
					out["worker"] = goesOn
				}
				if res.Filed {
					out["filed_on_entry"] = true
				}
				if len(res.NewHandovers) > 0 {
					out["new_handovers"] = handoversJSON(res.NewHandovers, nil)
				}
				if len(res.Kept) > 0 {
					out["kept"] = res.Kept
				}
				if res.SettleErr != nil {
					out["trim_error"] = res.SettleErr.Error()
				}
				return emit(cmd.OutOrStdout(), out)
			}
			if force && len(res.Overrode) > 0 {
				// Refusals first, success last: a trailing bullet reads like a
				// refusal, and 'move --force | tail -1' once cost a day that way
				// (BDV0HM, 31.08.). The last line of a successful move is the move.
				fmt.Fprintf(cmd.OutOrStdout(), "Overrode %d gate refusal(s):\n%s\n", len(res.Overrode), bullets(res.Overrode))
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s → %s\n", ticket.Handle(t.ID), to)
			if res.ForPerson {
				fmt.Fprintln(cmd.OutOrStdout(), "Accepted for the person, who is away; the ticket says so.")
			}
			for _, tr := range res.Trimmed {
				if res.Filed {
					fmt.Fprintf(cmd.OutOrStdout(), "%s filed to the logbook — restore it with 'jaira restore %s'.\n",
						ticket.Handle(tr.ID), filepath.Base(tr.Path))
					continue
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s left for the logbook (%s holds %d) — restore it with 'jaira restore %s'.\n",
					ticket.Handle(tr.ID), to, res.Holds, filepath.Base(tr.Path))
			}
			for _, k := range res.Kept {
				fmt.Fprintf(cmd.OutOrStdout(), "kept in %s: %s\n", to, k)
			}
			if res.SettleErr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "trimming the %s lane failed: %v\n", to, res.SettleErr)
			}
			fmt.Fprint(cmd.OutOrStdout(), nextStepLine(env.Lanes, t.ID, to))
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&to, "to", "", "target lane (required)")
	f.StringVar(&question, "question", "", "the question blocking progress, for the human lane")
	f.StringVar(&reason, "reason", "", "what the ticket is waiting on, for the blocked lane")
	f.StringVar(&executedBy, "executed-by", "", "model and effort that worked the lane being left, e.g. \"sonnet-5-6 high\": the last one stays in the field, each is a note \"worked: <lane> on ...\"; ownership stays with the assignee")
	f.StringVar(&what, "what", "", "outcome: what was changed")
	f.StringVar(&why, "why", "", "outcome: why it was needed")
	f.StringVar(&resolves, "resolves", "", "outcome: how the change satisfies the definition of done")
	f.StringSliceVar(&commits, "commits", nil, "commit SHAs produced for this ticket")
	f.StringVar(&commitsFrom, "commits-from", "",
		"a directory in another git repository holding this ticket's code: record its commits naming the ticket as <repo>@<sha>")
	f.BoolVar(&force, "force", false, "override gate refusals; recorded in the output")
	f.BoolVar(&noContinue, "no-continue", false, "do not have the ticket's worker go on after a move back out of a person's lane")
	f.BoolVar(&dryRun, "dry-run", false, "run the gates and report, writing nothing")
	f.StringVar(&fromLane, "from-lane", "",
		"read this lane's structured output as JSON on stdin and validate it against the lane's contract")
	return cmd
}

// workedMark ends the note a move leaves about which model worked a lane, and
// workedNote is that note whole, one line from its first word to the mark: what
// a brief leaves out, and nothing a person writes in words of their own.
const workedMark = " (by jaira move)"

var workedNote = regexp.MustCompile(`^worked: \S+ on .+` + regexp.QuoteMeta(workedMark) + `$`)

// nextStepLine names the command that works the lane a ticket has just landed
// in, so the move itself says what to do next.
//
// The lane's own prompt already ends by saying where the ticket goes, and the
// agent block in AGENTS.md/CLAUDE.md already says to work a lane to empty. Both
// were in place and measured not to be enough: the block is read once, at the
// start of a session, and the moment a session should carry on is the move —
// tickets sat unworked in critique on two boards until somebody told a session
// to pick them up.
//
// Only an agentic lane gets the line. A lane with no prompt has no step to run,
// and the human lanes are the ones a session must not work at all, so naming a
// command for them would invite exactly the wrong thing.
func nextStepLine(lanes *lane.Set, id, to string) string {
	l, ok := lanes.Get(to)
	if !ok || !l.Agentic {
		return ""
	}
	return fmt.Sprintf("%s is an agentic lane. Next: jaira show %s --for-lane %s --json, then jaira move.\n",
		to, ticket.Handle(id), to)
}

func contains(xs []string, v string) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// reportDryRun says what the move would have done. The refusal is byte-identical
// to the real one, down to the exit code, so a caller branches on a dry run
// exactly as it branches on the move itself — the only difference is the line
// saying nothing was written.
func reportDryRun(cmd *cobra.Command, env gate.Env, t *ticket.Ticket, to string, vs gate.Violations, force bool) error {
	if len(vs) > 0 && !force {
		return &codedError{
			code:       refusalCode(vs),
			reason:     "gate_refused",
			message:    fmt.Sprintf("cannot move %s to %s:\n%s\n\nnothing was written (--dry-run)", ticket.Handle(t.ID), to, bullets(vs)),
			violations: vs,
		}
	}
	if g.jsonOut {
		return emit(cmd.OutOrStdout(), map[string]any{
			"ticket": ticketJSON(t, env.Lanes), "moved": false, "reason": "dry_run",
			"would_move": true, "overridden": force && len(vs) > 0,
		})
	}
	w := cmd.OutOrStdout()
	fmt.Fprintf(w, "%s → %s would be allowed; nothing was written (--dry-run)\n", ticket.Handle(t.ID), to)
	if force && len(vs) > 0 {
		fmt.Fprintf(w, "It would override %d gate refusal(s):\n%s\n", len(vs), bullets(vs))
	}
	return nil
}

// refusalCode maps a refusal to its exit code, so a dry run and the move it
// stands in for cannot report different ones.
func refusalCode(vs gate.Violations) int {
	for _, v := range vs {
		if v.Code == gate.CodeBlocked || v.Code == gate.CodeSelfBlock || v.Code == gate.CodeWaitsOnPR {
			return ExitBlocked
		}
	}
	return ExitValidation
}

func bullets(vs gate.Violations) string {
	parts := make([]string, 0, len(vs))
	for _, v := range vs {
		parts = append(parts, "  - "+v.Message)
	}
	return strings.Join(parts, "\n")
}

func newNextCmd() *cobra.Command {
	var laneFilter, assigneeFilter, board string
	var all, perLane bool
	cmd := &cobra.Command{
		Use:   "next",
		Short: "Show the next actionable ticket",
		Long: `Reports work that could be started right now: past the promotion gate, not
in a terminal lane, and not waiting on an unresolved dependency.

This is a convenience for the happy path. It is not the enforcement point —
'jaira move' re-checks everything, because nothing prevents a caller from
skipping this command.`,
		Args:    noArgs(),
		PostRun: startsSession,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			env, tickets, err := loadBoardEnv(s, board)
			if err != nil {
				return err
			}
			tickets = onBoard(tickets, board)
			var ready, onPR []*ticket.Ticket
			for _, t := range tickets {
				if laneFilter != "" && t.Status != laneFilter {
					continue
				}
				if assigneeFilter != "" && !peopleList().Same(t.Assignee, assigneeFilter) {
					continue
				}
				if !gate.Actionable(env, t) {
					if waitsOnPR(env, t) {
						onPR = append(onPR, t)
					}
					continue
				}
				// Skip work another live session has claimed, so two sessions are
				// not handed the same ticket. Stale claims are ignored.
				if _, active := ClaimActive(t, session.DefaultID()); active {
					continue
				}
				ready = append(ready, t)
			}
			// Order by how far along the work already is, so in-flight tickets
			// are finished before new ones are started.
			sortByProgress(ready, env)

			if perLane {
				return emitPerLane(cmd, env, ready)
			}

			if !all && len(ready) > 1 {
				ready = ready[:1]
			}
			warnStaleClaims(cmd, ready)
			if g.jsonOut {
				arr := make([]map[string]any, 0, len(ready))
				for _, t := range ready {
					arr = append(arr, ticketJSON(t, env.Lanes))
				}
				waiting := make([]map[string]any, 0, len(onPR))
				for _, t := range onPR {
					waiting = append(waiting, map[string]any{"id": t.ID, "handle": ticket.Handle(t.ID),
						"title": t.Title, "status": t.Status, "waiting_on": gate.Waiting(env, t)})
				}
				return emit(cmd.OutOrStdout(), map[string]any{"tickets": arr, "count": len(arr), "waiting_on_pr": waiting})
			}
			if len(ready) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "Nothing is actionable. Either everything is done, blocked, or still needs a spec.")
			}
			for _, t := range ready {
				printDetail(cmd.OutOrStdout(), t, env, 0)
			}
			if len(onPR) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "\nWaiting on a pull request:")
				for _, t := range onPR {
					fmt.Fprintf(cmd.OutOrStdout(), "  %s  %s — %s\n", ticket.Handle(t.ID), t.Title,
						strings.Join(gate.Waiting(env, t), "; "))
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&laneFilter, "lane", "", "only consider this lane")
	cmd.Flags().StringVar(&assigneeFilter, "assignee", "", "only consider this assignee")
	cmd.Flags().BoolVar(&all, "all", false, "list every actionable ticket instead of just the next one")
	cmd.Flags().BoolVar(&perLane, "per-lane", false,
		"one ticket per lane that has work waiting, in pipeline order")
	cmd.Flags().StringVar(&board, "board", "", boardFlagUsage)
	return cmd
}

// waitsOnPR reports whether a ticket that is not actionable would be, but for
// a pull request in its blocked-by that has not merged: specified, not in a
// terminal lane, and held back by at least one pr#<n>.
func waitsOnPR(env gate.Env, t *ticket.Ticket) bool {
	if l, ok := env.Lanes.Get(t.Status); (ok && l.Terminal) || !gate.Ready(t) {
		return false
	}
	return len(gate.WaitingOnPR(env, t)) > 0
}

// emitPerLane answers "where is work waiting", one line per lane, instead of
// "what is the single furthest-along ticket".
//
// Both questions are real and they have different answers. A board with a deep
// queue in a late lane starves every earlier lane under the default ordering: an
// agent driving 'jaira next' is handed the late ticket every time, and a step
// inserted in the middle of the pipeline never sees traffic until the queue
// ahead of it drains. Measured on a real board: 28 tickets waiting in one lane
// hid two waiting in another entirely.
//
// Lanes are reported in pipeline order, not by how far along they are, because
// this is a map of the front line rather than a recommendation. Each entry
// carries the lane's own agentic flag, so the caller can tell which of them it
// is allowed to work at all.
func emitPerLane(cmd *cobra.Command, env gate.Env, ready []*ticket.Ticket) error {
	byLane := map[string][]*ticket.Ticket{}
	for _, t := range ready {
		byLane[t.Status] = append(byLane[t.Status], t)
	}

	type entry struct {
		lane    *lane.Lane
		waiting int
		first   *ticket.Ticket
	}
	var entries []entry
	for _, l := range env.Lanes.Lanes {
		ts := byLane[l.ID]
		if len(ts) == 0 {
			continue
		}
		entries = append(entries, entry{lane: l, waiting: len(ts), first: ts[0]})
	}

	firsts := make([]*ticket.Ticket, 0, len(entries))
	for _, e := range entries {
		firsts = append(firsts, e.first)
	}
	warnStaleClaims(cmd, firsts)

	if g.jsonOut {
		out := make([]map[string]any, 0, len(entries))
		for _, e := range entries {
			out = append(out, map[string]any{
				"lane": e.lane.ID, "name": e.lane.Name, "agentic": e.lane.Agentic,
				"model_tier": e.lane.ModelTier, "waiting": e.waiting,
				"ticket": ticketJSON(e.first, env.Lanes),
			})
		}
		return emit(cmd.OutOrStdout(), map[string]any{"lanes": out, "count": len(out)})
	}

	w := cmd.OutOrStdout()
	if len(entries) == 0 {
		fmt.Fprintln(w, "Nothing is actionable. Either everything is done, blocked, or still needs a spec.")
		return nil
	}
	fmt.Fprintf(w, "%-14s %-7s %8s  %s\n", "LANE", "AGENTIC", "WAITING", "NEXT")
	for _, e := range entries {
		fmt.Fprintf(w, "%-14s %-7v %8d  %s  %s\n", e.lane.ID, e.lane.Agentic, e.waiting,
			ticket.Handle(e.first.ID), e.first.Title)
	}
	return nil
}

// warnStaleClaims says, on stderr, when a ticket being handed out still carries
// a claim that has expired.
//
// 'next' skips a ticket another live session holds and steps straight over an
// abandoned one, which is the behaviour that keeps a dead session from wedging
// the board. It used to do it in silence, so two sessions could work the same
// ticket with nothing anywhere saying the second had walked over the first.
// Stderr, so it cannot corrupt --json on stdout.
//
// The line names the command that clears the claim: a warning that repeats on
// every 'next' with nothing to do about it is one people learn to ignore. The
// hint lives here and not in staleClaimLine, because 'claim' prints that same
// line after it has already taken the claim over, where releasing is wrong.
func warnStaleClaims(cmd *cobra.Command, ts []*ticket.Ticket) {
	id := session.DefaultID()
	for _, t := range ts {
		if line := staleClaimLine(t, id); line != "" {
			fmt.Fprintf(cmd.ErrOrStderr(), "%s; clear it with: jaira claim %s --release\n", line, ticket.Handle(t.ID))
		}
	}
}

func sortByProgress(ts []*ticket.Ticket, env gate.Env) {
	prec := func(t *ticket.Ticket) int { return env.Lanes.Precedence(t.Status) }
	// Within one lane, a ticket that still owes the lane's declared output is
	// the one waiting to be worked; one that has produced it is waiting to be
	// *moved*, and handing it back means doing the lane's work twice. Across
	// lanes this changes nothing — precedence still finishes in-flight work
	// first — so it only decides who goes first inside a single lane, which is
	// what lets 'next --lane <id>' drain one.
	owes := func(t *ticket.Ticket) bool {
		l, ok := env.Lanes.Get(t.Status)
		return ok && l.Agentic && len(gate.OutputOwed(l, t)) > 0
	}
	// Later keys only break ties in the earlier ones: lane precedence, then
	// unworked before worked, then oldest first.
	ahead := func(b, a *ticket.Ticket) bool {
		switch {
		case prec(b) != prec(a):
			return prec(b) > prec(a)
		case owes(b) != owes(a):
			return owes(b)
		default:
			return b.ID < a.ID
		}
	}
	for i := 1; i < len(ts); i++ {
		for j := i; j > 0; j-- {
			a, b := ts[j-1], ts[j]
			if ahead(b, a) {
				ts[j-1], ts[j] = b, a
				continue
			}
			break
		}
	}
}

// laneRun is the skill, script and receipt a lane declares, worked out for this
// ticket. Only what the lane declares is set, so a lane with none of them adds
// none of the keys to the payload.
type laneRun struct {
	skillPath  string
	run, key   string
	receipt    string
	scriptDone bool
	missing    []string
}

// laneRunFor reads what the agent needs to run a lane's skill and script. jaira
// runs neither: the run line is for the agent, and the key in it is what a
// provider can use to refuse a second send. Once the receipt for this round is
// written, the run line is empty, so a fresh agent does not send again.
func laneRunFor(root string, t *ticket.Ticket, l *lane.Lane) laneRun {
	var r laneRun
	if l.Skill != "" {
		r.skillPath = role.FindSkill(root, l.Skill)
		if r.skillPath == "" {
			r.missing = append(r.missing, fmt.Sprintf("skill %s (no SKILL.md found in the skills directories jaira roles install into)", l.Skill))
		}
	}
	if l.Script != "" || l.ReceiptRequired {
		r.key = gate.ReceiptKey(t, l.ID)
	}
	if l.ReceiptRequired {
		r.receipt = fieldValue(t, gate.ReceiptField(l.ID))
	}
	if l.Script != "" {
		r.scriptDone = gate.HasReceipt(t, l.ID)
		if _, err := os.Stat(filepath.Join(root, l.Script)); err != nil {
			r.missing = append(r.missing, fmt.Sprintf("script %s (not found under the repository root)", l.Script))
		}
		if !r.scriptDone {
			r.run = fmt.Sprintf("JAIRA_IDEMPOTENCY_KEY=%s JAIRA_TICKET=%s JAIRA_LANE=%s %s", r.key, ticket.Handle(t.ID), l.ID, shellWord("./"+l.Script))
		}
	}
	return r
}

// shellWord makes s one word for a POSIX shell: a script path may hold
// spaces or shell metacharacters, and the run line is pasted into bash as is.
func shellWord(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_./-") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// showForLane assembles the bounded input a lane's agent should receive.
//
// The tool builds this, not the agent: if the agent decided what context it
// needed, the lane's declared contract would be a suggestion. Here it is the
// definition — the agent gets the fields the lane asked for and nothing else.
func showForLane(cmd *cobra.Command, s *ticket.Store, env gate.Env, t *ticket.Ticket, laneID string) error {
	l, ok := env.Lanes.Get(laneID)
	if !ok {
		return fail(ExitUsage, "no_such_lane", "no lane %q is installed", laneID)
	}

	fields := map[string]string{}
	var missing []string
	var diff string
	// The uncommitted half, kept apart from the committed one. Appending it to
	// diff behind the line "uncommitted work in the working tree" made the
	// boundary a string a reader had to search for, and that string occurs in
	// any patch that quotes it — nine times on this ticket's own payload, the
	// first of them 900 lines above the real boundary. A key cannot be
	// misread that way.
	var worktreeDiff string
	// The shas the diff was actually built from, and where they came from.
	// They ride in the payload so a reader can count them against the branch
	// instead of trusting the diff to be whole.
	var shas []string
	var shasFrom string
	// Shas whose patch git could not produce, and the reason the working tree
	// is absent. Both ride in the payload rather than staying here: a lane
	// that cannot tell "nothing was uncommitted" from "the worktree could not
	// be read" is back to trusting a fraction.
	var unavailable []string
	var worktreeErr string
	for _, want := range l.InputRequires {
		switch want {
		case ticket.FieldDoD:
			// The checklist in the body is the definition of done whenever
			// there is one; the frontmatter scalar holds only the first item
			// 'jaira create --dod' was given, and a lane handed that alone
			// judges against a fraction of the criteria. Proofs stay out: they
			// are the implementer's account, which a lane such as review is
			// meant to judge the code without.
			if len(t.DoDItems) == 0 {
				if strings.TrimSpace(t.DoD) == "" {
					missing = append(missing, want)
					continue
				}
				fields[want] = t.DoD
				continue
			}
			var items []string
			for i, it := range t.DoDItems {
				items = append(items, fmt.Sprintf("%d. [%s] %s", i+1, it.State.Marker(), it.Text))
			}
			fields[want] = strings.Join(items, "\n")
		case "plan":
			if len(t.PlanItems) == 0 {
				missing = append(missing, "plan (the ticket has no Plan checklist)")
				continue
			}
			var steps []string
			for i, it := range t.PlanItems {
				steps = append(steps, fmt.Sprintf("%d. [%s] %s", i+1, it.State.Marker(), it.Text))
			}
			fields["plan"] = strings.Join(steps, "\n")
		case "notes":
			// The ticket's Progress entries: dead ends, findings, and — on a
			// loop board — the testing/critique handover for the implementer.
			// A journal is not a promise, so an empty one is omitted rather
			// than reported missing: a fresh ticket legitimately has none.
			if ns := progressNotes(t.Body); len(ns) > 0 {
				fields["notes"] = "- " + strings.Join(ns, "\n- ")
			}
		case "diff":
			repo := &gitrepo.Repo{Dir: s.WorkTree()}
			// Always derived, never the field alone. commits: is a snapshot —
			// 'move --out --commits' writes it once and no later commit ever
			// joins it — so a lane handed the field as the answer judged three
			// commits of twenty-one and was told complete:true. A partial diff
			// that looks whole is the exact failure the review lane exists to
			// prevent, so the field is unioned with git's account rather than
			// believed: a recorded sha the derivation cannot find (rebased,
			// cherry-picked) still survives into the list.
			var derived []string
			if env.DeriveCommits != nil {
				derived = env.DeriveCommits(t)
			}
			shas = ticket.MergeCommits(derived, t.Commits)
			shasFrom = ticket.CommitsSource(derived, shas)
			if len(shas) > 0 {
				diff, unavailable = repo.Diff(shas)
			}
			// Uncommitted work counts. A lane judges what is in front of it,
			// and the rule "a lane that changed no code commits nothing"
			// leaves the implementer's work lying in the worktree on an
			// autonomous board, and a conversational ticket keeps the lane's
			// work uncommitted until the lane ends. Left out, the payload is a fraction reported complete —
			// the same silent failure the commit list above was fixed for,
			// one step further along. A failure to read it is not fatal: the
			// commits are still worth judging, and the source token stays
			// silent about a worktree nobody could look at.
			wt, err := repo.WorktreeDiff()
			switch {
			case err != nil:
				// Not fatal, and not silent either. Dropping the error left
				// the payload identical to one built over a clean tree, so a
				// lane judging half the work had no way to know — which is the
				// failure this ticket exists to end, one step further along.
				worktreeErr = err.Error()
			case strings.TrimSpace(wt) != "":
				worktreeDiff = wt
				shasFrom = ticket.WithWorktree(shasFrom)
			}
			if diff == "" && worktreeDiff == "" {
				// Both halves are accounted for, because "no commits" alone
				// would read as "the worktree was not looked at".
				// Commits that touched nothing but the ticket file leave no
				// text in the diff, which leaves .jaira/tickets out; saying
				// "no commits" about them would be false.
				commits := "git has no commits for this ticket yet"
				if len(shas) > 0 {
					commits = fmt.Sprintf("the ticket's %d commit(s) change nothing but ticket files", len(shas))
				}
				m := fmt.Sprintf("diff (%s, and nothing is uncommitted)", commits)
				if worktreeErr != "" {
					m = fmt.Sprintf("diff (%s, and the working tree could not be read: %s)", commits, worktreeErr)
				}
				missing = append(missing, m)
				continue
			}
		default:
			v := fieldValue(t, want)
			if strings.TrimSpace(v) == "" {
				missing = append(missing, want)
				continue
			}
			fields[want] = v
		}
	}

	// Beside mode rather than through input-requires, for the reason mode
	// is: every lane's worker has to see what another ticket handed it, and
	// an input key would mean editing every board's lane files.
	handovers, seen := s.Senders(ticket.Handovers(t.Body), t.ID), ticket.HandoversSeen(t.Doc())
	run := laneRunFor(s.Root, t, l)
	missing = append(missing, run.missing...)
	tests, testsSource, testsRule := settings.TestsHere(s.Root)
	// The model a tier runs on is the board's or the machine's setting, not
	// the ticket's, so it is read here and carried beside the tier. A lane with
	// no tier has no model to carry.
	var model settings.AgentModel
	var modelSource string
	if l.ModelTier != "" {
		model, modelSource = settings.Load().ModelFor(s.Root, l.ModelTier)
	}

	if g.jsonOut {
		payload := map[string]any{
			"ticket_id":  t.ID,
			"lane":       l.ID,
			"model_tier": l.ModelTier,
			"agents":     l.Agents,
			// mode sits beside model_tier rather than inside input, because
			// this half of the payload says HOW the lane is to be run and
			// input says what with. Routing it through a lane's
			// input-requires would mean editing every lane file and widening
			// ticket.SuppliedFields, whose comment explains why that list
			// stays narrow.
			"mode": t.Mode,
			// context sits beside mode for the same reason: it says who runs
			// the lane. "fresh" means not the session that carried the ticket
			// here — a new agent that has seen none of its work.
			"context": l.Context,
			// The loop brake, beside mode for the same reason: it says how
			// the lane judges, not what with. Every lane gets it — testing,
			// review and the bug hunt testing starts read it — rather than
			// through input-requires, which would mean editing every board's
			// lane files before an older board could hand it on.
			"blocker_rule":   ticket.BlockerRule(t),
			"stop_after_fix": t.StopAfterFix,
			// Which tests this board's lanes run (.jaira/tests), beside
			// blocker_rule for the same reason: every lane gets it, one with
			// a prompt of the board's own included.
			"tests":        tests,
			"tests_rule":   testsRule,
			"tests_source": testsSource,
			"back":         backJSON(t),
			// The approvals a person gave, "<lane> by <person>": a lane
			// whose own check needs one reads it here, not off a file.
			"approved": append([]string{}, t.Approved...),
			"round":    ticket.CurrentRound(t),
			"prompt":   l.Prompt,
			"input":    fields,
			"diff":     diff,
			"produces": append([]string{}, l.Owes(t)...),
			// Beside blocker_rule for the same reason: the short path the
			// ticket is on, and what nobody checks on it.
			"short_path":     shortPathJSON(t),
			"short_path_why": t.ShortPathWhy,
			"red_test":       t.RedTest,
			"not_checked":    env.Lanes.NotChecked(t),
			"missing":        missing,
			"complete":       len(missing) == 0,
		}
		// Only when there are any, as worktree_diff below.
		if len(handovers) > 0 {
			fresh := 0
			for _, h := range handovers {
				if !seen[h.ID] {
					fresh++
				}
			}
			payload["handovers"] = handoversJSON(handovers, seen)
			payload["handovers_new"] = fresh
		}
		// Only for a lane that declares max-rounds: a "rounds_left" beside a
		// lane with no limit would read as a limit of zero.
		if left, limited := l.RoundsLeft(t); limited {
			payload["max_rounds"] = l.MaxRounds
			payload["rounds_left"] = left
		}
		// Only for a lane that declares its verdict words: the words
		// review-verdict must start with, and which way each sends the
		// ticket. The move reads the same lists, so what the lane is told
		// here is what it is held to.
		if l.DeclaresVerdicts() {
			payload["verdicts"] = map[string][]string{
				"accept":    l.VerdictAccept,
				"send_back": l.VerdictSendBack,
			}
		}
		if l.ModelTier != "" {
			payload["model"] = model.Model
			payload["effort"] = model.Effort
			payload["model_source"] = modelSource
		}
		// The uncommitted half rides in a key of its own, and only when there
		// is one: a key that is always there is read as a field, and an empty
		// one beside every payload trains the reader to skip it.
		if worktreeDiff != "" {
			payload["worktree_diff"] = worktreeDiff
		}
		// Only for a lane that asked for a diff, and only once there is a
		// diff to account for. A commit list beside a lane that never declared
		// one would read as a claim about the ticket rather than as the
		// provenance of what is on screen — and so would one standing beside a
		// diff that failed to build, where nothing is on screen at all.
		if diff != "" || worktreeDiff != "" {
			payload["commits"] = shas
			payload["commits_source"] = shasFrom
			// Only when there are any, for the same reason worktree_diff
			// above is left out when it is empty.
			if len(unavailable) > 0 {
				payload["commits_unavailable"] = unavailable
			}
		}
		// Outside the guard above: the case worth reporting loudest is the one
		// where the worktree was the only thing there was to show.
		if worktreeErr != "" {
			payload["worktree_error"] = worktreeErr
		}
		// Keys only for what the lane declares. skill_path is left out when no
		// SKILL.md was found, so a path that is not there is never printed.
		if l.Skill != "" {
			payload["skill"] = l.Skill
		}
		if run.skillPath != "" {
			payload["skill_path"] = run.skillPath
		}
		if run.key != "" {
			payload["idempotency_key"] = run.key
		}
		if l.Script != "" {
			payload["script"] = l.Script
			payload["script_done"] = run.scriptDone
			payload["run"] = run.run
		}
		if l.ReceiptRequired {
			payload["receipt_required"] = true
			payload["receipt"] = run.receipt
		}
		return emit(cmd.OutOrStdout(), payload)
	}

	w := cmd.OutOrStdout()
	// The mode rides in the header beside the tier, because a worker that
	// reads the plain-text lane prompt rather than --json learns how to run
	// the lane from this line and nowhere else.
	head := fmt.Sprintf("tier: %s", dash(l.ModelTier))
	if model.Model != "" {
		head = fmt.Sprintf("tier: %s (%s)", l.ModelTier, model)
	}
	if t.Mode != "" {
		head += fmt.Sprintf(", mode: %s", t.Mode)
	}
	if l.Context != "" {
		head += fmt.Sprintf(", context: %s", l.Context)
	}
	fmt.Fprintf(w, "# Lane: %s   (%s)\n\n", l.Name, head)
	// The loop brake under the header, for a lane read as plain text.
	fmt.Fprintf(w, "blockers: %s\n", ticket.BlockerRule(t))
	fmt.Fprintf(w, "tests: %s (%s) — %s\n", tests, testsSource, testsRule)
	if t.StopAfterFix {
		fmt.Fprintf(w, "stop-after-fix: a round after a fix runs the tests only, no new bug hunt\n")
	}
	if t.Bugfix() {
		fmt.Fprintf(w, "short path: %s, because %s; not checked: %s\n", t.ShortPath, t.ShortPathWhy, strings.Join(env.Lanes.NotChecked(t), ", "))
		fmt.Fprintf(w, "red test: %s\n", dash(t.RedTest))
	}
	if t.BackFrom != "" {
		fmt.Fprintf(w, "round %d, sent back from %s (%s), %d in a row from that lane\n", ticket.CurrentRound(t), t.BackFrom, t.BackBy, t.BackCount)
	}
	if left, limited := l.RoundsLeft(t); limited {
		fmt.Fprintf(w, "max-rounds %d: %d send-back(s) left from this lane before the teamlead decides, or a person\n", l.MaxRounds, left)
	}
	// Only above 1: a lane that says nothing runs one agent, as it always did.
	if l.Agents > 1 {
		fmt.Fprintf(w, "agents: %d — if this lane changes code, run them one after another (1, then 2, then 3), each on the previous one's result; if it only reads, run them in parallel and unite their findings into one result and one verdict\n", l.Agents)
	}
	fmt.Fprintln(w)
	if l.Prompt != "" {
		fmt.Fprintf(w, "%s\n\n", l.Prompt)
	}
	fmt.Fprintf(w, "## Ticket %s — %s\n\n", ticket.Handle(t.ID), t.Title)
	if len(handovers) > 0 {
		fmt.Fprintf(w, "## Handovers\n\n")
		for _, h := range handovers {
			mark := ""
			if !seen[h.ID] {
				mark = " (new since this lane started)"
			}
			fmt.Fprintf(w, "- from %s%s (%s, %s)%s: %s\n", h.From, unverified(h), h.By, h.At.Format("2006-01-02 15:04"), mark, h.Text)
		}
		fmt.Fprintln(w)
	}
	for _, want := range l.InputRequires {
		if v, ok := fields[want]; ok {
			fmt.Fprintf(w, "**%s**\n%s\n\n", want, v)
		}
	}
	// Above the diff, not below it, and only beside one: the sentence says the
	// uncommitted half is not in what follows, so it has to stand before what
	// follows. And where there is no diff at all the missing line below already
	// carries this same error text — printed here as well, a reader would be
	// told the same thing twice and left to wonder whether it happened twice.
	if worktreeErr != "" && diff != "" {
		fmt.Fprintf(w, "The working tree could not be read, so nothing uncommitted is below: %s\n\n", worktreeErr)
	}
	if diff != "" {
		// The provenance rides above the diff for the same reason it rides in
		// the payload: a reader who can count the shas can check the diff is
		// whole instead of trusting it.
		fmt.Fprintf(w, "## Diff\n\n%d commit(s), from %s:\n%s\n\n", len(shas), shasFrom, strings.Join(shas, " "))
		if len(unavailable) > 0 {
			fmt.Fprintf(w, "git could not show %d of them: %s\n\n", len(unavailable), strings.Join(unavailable, " "))
		}
		fmt.Fprintf(w, "```diff\n%s```\n\n", diff)
	}
	// Its own heading, not a line inside the block above: a reader who has to
	// find a boundary by matching a string finds it wherever the patch happens
	// to quote it.
	if worktreeDiff != "" {
		fmt.Fprintf(w, "## Worktree diff (not committed yet)\n\n```diff\n%s```\n\n", worktreeDiff)
	}
	if l.Skill != "" || l.Script != "" || l.ReceiptRequired {
		fmt.Fprintf(w, "## Skill / script\n\n")
		if l.Skill != "" {
			fmt.Fprintf(w, "- skill %s: %s\n", l.Skill, dash(run.skillPath))
		}
		switch {
		case l.Script == "":
		case run.scriptDone:
			fmt.Fprintf(w, "- script %s already ran for key %s: do not run it again\n", l.Script, run.key)
		default:
			// Run from the repository root; the key is what a provider can use to refuse a second send.
			fmt.Fprintf(w, "- script, run from the repository root: %s\n", run.run)
		}
		if l.ReceiptRequired {
			fmt.Fprintf(w, "- once its side effect has happened, write the receipt: jaira receipt %s <result> (key %s); the ticket does not leave this lane without it\n", ticket.Handle(t.ID), run.key)
		}
		fmt.Fprintln(w)
	}
	if owed := l.Owes(t); len(owed) > 0 {
		fmt.Fprintf(w, "## Must produce\n\n")
		for _, p := range owed {
			fmt.Fprintf(w, "- %s\n", p)
		}
		fmt.Fprintln(w)
	}
	if len(missing) > 0 {
		fmt.Fprintf(w, "## Missing required input\n\n")
		for _, m := range missing {
			fmt.Fprintf(w, "- %s\n", m)
		}
	}
	return nil
}

// unverified is the word beside a sender that is no ticket this checkout
// can find: the handover is shown, and the reader is told whom it cannot
// vouch for.
func unverified(h ticket.Handover) string {
	if h.Known {
		return ""
	}
	return " [unverified: no such ticket here]"
}

// handoversJSON is the shape a handover has in every payload: the lane
// input's, against the ticket's handovers-seen, and a move's, whose handovers
// are all new — a nil seen says so.
func handoversJSON(hs []ticket.Handover, seen map[string]bool) []map[string]any {
	var list []map[string]any
	for _, h := range hs {
		list = append(list, map[string]any{
			"from": h.From, "known": h.Known, "by": h.By, "at": ticket.FormatTime(h.At), "text": h.Text, "new": !seen[h.ID],
		})
	}
	return list
}

// guardOutcome refuses a move that would replace an outcome field the lane
// being left does not produce. An empty field, the same value again, and the
// producing lane rewriting its own output on a later round all pass.
func guardOutcome(t *ticket.Ticket, lanes *lane.Set, incoming map[string]string) error {
	var produces []string
	if l, ok := lanes.Get(t.Status); ok {
		produces = l.OutputProduces
	}
	for _, field := range []string{ticket.FieldOutcomeWhat, ticket.FieldOutcomeWhy, ticket.FieldOutcomeResolves} {
		val, have := incoming[field], fieldValue(t, field)
		// The store holds ~ where the same text was typed with the home path.
		if val == "" || have == "" || val == have || ticket.HideHomeIn(val) == have || slices.Contains(produces, field) {
			continue
		}
		return &codedError{
			code:   ExitValidation,
			reason: "outcome_not_yours",
			message: fmt.Sprintf("%s already holds the account of the lane that produces it, and %s does not; "+
				"move without --what/--why/--resolves and put this lane's findings in its own fields, "+
				"or replace it on purpose with 'jaira set %s %s=...'",
				field, t.Status, ticket.Handle(t.ID), field),
		}
	}
	return nil
}

func fieldValue(t *ticket.Ticket, field string) string {
	switch field {
	case ticket.FieldGoal:
		return t.Goal
	case ticket.FieldDoD:
		return t.DoD
	case ticket.FieldContext:
		return t.Context
	case ticket.FieldTitle:
		return t.Title
	case ticket.FieldAssignee:
		return t.Assignee
	case ticket.FieldQuestion:
		return t.Question
	case ticket.FieldOutcomeWhat:
		return t.Outcome.What
	case ticket.FieldOutcomeWhy:
		return t.Outcome.Why
	case ticket.FieldOutcomeResolves:
		return t.Outcome.Resolves
	case ticket.FieldStatus:
		return t.Status
	default:
		v, _, err := t.Doc().Scalar(field)
		if err != nil {
			return ""
		}
		return v
	}
}

// laneOf is a small helper used by the board.
func laneOf(set *lane.Set, id string) *lane.Lane {
	if l, ok := set.Get(id); ok {
		return l
	}
	return lane.Passthrough(id)
}

var _ = laneOf
var _ = time.Now

// trimmedJSON renders what a lane cap moved out, for the move's --json output.
// The key is always present so the schema is stable: empty means nothing left.
func trimmedJSON(ts []ticket.Trimmed) []map[string]any {
	out := make([]map[string]any, 0, len(ts))
	for _, tr := range ts {
		out = append(out, map[string]any{
			"id": tr.ID, "handle": ticket.Handle(tr.ID),
			"title": tr.Title, "file": filepath.Base(tr.Path),
		})
	}
	return out
}

// atATerminal reports a move typed at a terminal: stdin and stdout both a
// TTY. An agent's shell has neither (Claude Code, Codex and the Herdr tabs
// run their commands through pipes), so such a move is a person's and a
// send-back from a loop lane is recorded as theirs. The rule errs only one
// way that matters: a person's move without a terminal — `! jaira move` in a
// Claude session, a script — is still recorded as the lane's, as before.
// ByPerson opens no gate a person's hand is needed for, so an agent that
// fakes a terminal escapes only its own loop count and a lane's max-rounds —
// no more than --force already lets it. A variable so tests can stand in for a terminal.
var atATerminal = func() bool {
	return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
}
