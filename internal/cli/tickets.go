package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/board"
	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/release"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Prepare this repository for jaira",
		Long: `Creates .jaira/ with a tickets directory. Safe to run more than once.

A new board is private: .jaira/ is excluded in .git/info/exclude, which every
worktree of the repository shares and which never shows up in a diff, so
init leaves the tracked .gitignore alone. Outside a git repository the entry
goes into .gitignore instead. 'jaira share' publishes the board.

A board that is already in git — a fresh clone of a shared board — is set up
on this machine and keeps its .gitignore exactly as it is: it stays shared.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := ticket.At(g.dir)
			if err != nil {
				return err
			}
			created, err := s.Init()
			if err != nil {
				return err
			}
			// Register the board here as well as on first open, so the switcher
			// knows about a project before anyone has launched the TUI in it.
			project.Remember(s.Root)

			// The board's lanes: loading the board just created writes its first
			// lane directory (see lane.Load) — the default board's selection, or
			// the built-ins — so init needs nothing more than to load it. A board
			// that already has lanes of its own is left exactly as it is: init
			// must be safe to run more than once.
			alreadyScoped := lane.ProjectLanesActive(s.Root)
			db, _ := lane.LoadDefaultBoard()
			boardLanes, err := lane.Load(s.Root)
			if err != nil {
				return err
			}

			// A new board is private: the tickets stay out of git until the user
			// decides to publish them with 'jaira share'. Tell the agent the board
			// is here too. The skill's description already says to use jaira in a
			// repository that has one, but that relies on the model noticing a
			// directory; a line in the file it is handed at the start of every
			// session does not.
			// The board's own lanes go into the note, so the agent that opens this
			// repository next reads the route it is actually on rather than a
			// generic description of what a lane is.
			//
			// A board that is already in git is shared, and stays shared. That is
			// a decision taken before — typically a teammate running init in a
			// fresh clone — and re-adding the ignore entry would silently stop
			// their new tickets reaching anyone. "Already here" is not the test:
			// 'jaira fetch' and lane loading create .jaira/ before any init, on
			// boards that were never shared and must still start private.
			shared := hasAttributes(s) || (&gitrepo.Repo{Dir: s.Root}).Tracks(ticket.DirName)
			var p board.Prepared
			var msIgnored bool
			var msIgnoreErr error
			if !shared {
				p = board.Prepare(s.Root, boardLanes.Facts())
			} else {
				p.Notes, p.NoteErr = board.AnnounceInAgentFiles(s.WorkTree(), boardLanes.Facts())
				// A board 'share --undo' made private again is in git and
				// excluded: its /.jaira/ covers the milestones already.
				if !board.Ignored(s.Root) {
					msIgnored, msIgnoreErr = board.AddMilestonesIgnore(s.Root, false)
				}
			}
			// A board just prepared by this binary must not immediately be
			// nagged about being out of date.
			_ = release.Stamp(s.StateDir())

			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{
					"root": s.Root, "tickets_dir": s.TicketsDir(), "created": created,
					"private": board.Ignored(s.Root), "gitignore_written": p.Ignored,
					"milestones_ignored": msIgnored, "lanes_ignored": lanesStillIgnored(s),
					"state_dir":     s.SessionsDir(),
					"agent_notes":   p.Notes,
					"default_board": db.Path, "lanes": boardLanes.IDs(),
					"lane_warnings": db.Warnings,
				})
			}
			if created {
				fmt.Fprintf(cmd.OutOrStdout(), "Initialized jaira in %s\n", filepath.Join(s.Root, ticket.DirName))
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "jaira already initialized in %s\n", filepath.Join(s.Root, ticket.DirName))
			}
			switch {
			case alreadyScoped:
				fmt.Fprintf(cmd.OutOrStdout(), "This board already has its own lanes; the default board was not applied.\n")
			case len(db.Lanes) > 0:
				fmt.Fprintf(cmd.OutOrStdout(), "Wrote %d lane file(s) from your default board into %s.\n", len(boardLanes.Lanes), lane.ProjectLanesDir(s.Root))
			default:
				fmt.Fprintf(cmd.OutOrStdout(), "Wrote the %d built-in lanes into %s — this board's lanes are its own; 'jaira lanes' lists them.\n", len(boardLanes.Lanes), lane.ProjectLanesDir(s.Root))
			}
			for _, w := range db.Warnings {
				fmt.Fprintf(os.Stderr, "jaira: warning: %s\n", w)
			}
			if p.IgnoreErr != nil {
				fmt.Fprintf(os.Stderr, "jaira: warning: could not write %s: %v\n", board.IgnoreFileName(s.Root), p.IgnoreErr)
			} else if p.Ignored {
				fmt.Fprintf(cmd.OutOrStdout(), "This board is private: .jaira/ is excluded in %s, so nobody else sees it.\n", board.IgnoreFileName(s.Root))
			}
			if msIgnoreErr != nil {
				fmt.Fprintf(os.Stderr, "jaira: warning: could not write .gitignore: %v\n", msIgnoreErr)
			} else if msIgnored {
				fmt.Fprintf(cmd.OutOrStdout(), "Added %s to .gitignore: milestone files travel on their refs and stay out of git.\n", board.MilestonesIgnoreLine)
			}
			if p.NoteErr != nil {
				fmt.Fprintf(os.Stderr, "jaira: warning: could not update an agent instruction file: %v\n", p.NoteErr)
			} else if line := announceLine(p.Notes); line != "" {
				fmt.Fprint(cmd.OutOrStdout(), line)
			}
			fmt.Fprint(cmd.OutOrStdout(), lanesIgnoredLine(lanesStillIgnored(s)))
			// Said from the ignore files, not from why init left it alone: a board in
			// git can still be ignored — after 'share --undo', or in a clone of
			// one whose ignore line was committed. Neither applies when writing
			// the ignore entry failed; the warning above already says so.
			switch {
			case board.Ignored(s.Root):
				fmt.Fprintf(cmd.OutOrStdout(), "\nRun 'jaira share' when you want your team to have it.\n")
			case shared:
				fmt.Fprintf(cmd.OutOrStdout(), "\nThis board is shared: it is already in git, so it was not made private.\n")
			}
			return nil
		},
	}
}

// followsNone is the --follows value that turns the branch default off.
const followsNone = "none"

// branchTicket is the ticket the checked-out branch is named after, and the
// branch: work runs on one branch per ticket (feat/f914qh), so a ticket filed
// there without --follows was found while working that one. Agents filed such
// tickets without the link and they dropped out of every epic; reading it off
// the branch makes the link the default rather than a discipline.
//
// A segment of the branch name counts when it resolves to exactly one ticket
// on the board by its handle. On master, or on a branch naming no ticket,
// nothing is set.
func branchTicket(s *ticket.Store) (id, branch string) {
	branch = (&gitrepo.Repo{Dir: s.WorkTree()}).Branch()
	if branch == "" {
		return "", ""
	}
	for _, seg := range strings.FieldsFunc(branch, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
	}) {
		if len(seg) != 6 { // a handle's length; anything else is a word
			continue
		}
		if t, err := s.Load(seg); err == nil && ticket.Handle(t.ID) == strings.ToUpper(seg) {
			return t.ID, branch
		}
	}
	return "", ""
}

// followsAcrossBoards says that t was filed on another board than the ticket
// it follows, or nothing. A follow-up does not inherit the board, since its
// subject decides that, but a wrong one runs through lanes written for other
// work, and nobody notices until they look at that board.
func followsAcrossBoards(s *ticket.Store, t *ticket.Ticket, chosen bool) string {
	if t.Follows == "" || len(lane.Boards(s.Root)) == 0 {
		return ""
	}
	board := lane.BoardOf(t)
	src, err := s.Load(t.Follows)
	if err != nil {
		return ""
	}
	src = s.Newest(src)
	there := lane.BoardOf(src)
	if there == board {
		return ""
	}
	why := ""
	if board == "" && !chosen {
		why = " because no --board was given"
	}
	return fmt.Sprintf("jaira: %s is on board %s%s; %s, which it follows, is on %s",
		ticket.Handle(t.ID), cmp.Or(board, lane.DefaultBoardName), why, ticket.Handle(src.ID), cmp.Or(there, lane.DefaultBoardName))
}

func newCreateCmd() *cobra.Command {
	var (
		title, goalV, contextV, assignee, laneID, tier, body, follows, parent, board string
		blockedBy, tags, related, dods                                               []string
		ready                                                                        bool
		mine                                                                         bool
	)
	cmd := &cobra.Command{
		Use:   "create <title>",
		Short: "Create a ticket",
		Long: `Creates a ticket in the backlog, or in another lane that takes new tickets.

The board says which lanes take them and what a ticket needs there: ideas, for
which the context is enough, and the backlog, unless .jaira/lanes/new-tickets
says otherwise (S on the board edits it, 'jaira lanes --json' lists it as
takes_new). Any other lane refuses the ticket, and no flag overrides that.

Only a title is required — capture should be cheap. A ticket cannot leave the
backlog until it has a goal, a definition of done, the context it came from, and
an assignee, so supplying those now saves a round trip later.

The context is the only record of why this ticket exists — there is no separate
description. Write it for someone who was not in the conversation, reading it
weeks from now: what is wrong today, what triggered it, and what is already known
or already ruled out. Write it as if that reader has mild ADHD and knows none of
what you know — what is wrong first, short concrete lines with one point each,
names and paths rather than adjectives, no jargon and no preamble.
If acting on it would need a question answered first, it is not finished. It can
span several lines; they are stored readably, and someone should be able to act
after the first two.

A new ticket belongs to nobody. Capturing and claiming are two acts, and the
claim is what happens when someone pulls the ticket into work — moving an
unassigned ticket assigns the mover. --mine is the opt-in for the case where you
already know it is yours; --assignee wins over it.

What create sets can be changed later: 'jaira set <id> goal=... context=...'
rewrites the goal and the context, 'jaira dod <id> --add <criterion>' appends a
definition-of-done item without renumbering the ones already there.

Where the repository has several boards, the confirmation names the one the
ticket is on. --follows does not carry the board over: without --board a
follow-up lands on today's board, and create says on stderr when the ticket it
follows is on another one.`,
		Args: minArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			if title == "" {
				title = strings.Join(args, " ")
			}
			tplBody, tplFields, tplLists, hasTemplate := templateBody(s, title)
			// A template may name the board. Taken here rather than with its
			// other fields, because the board decides which lanes there are.
			if !cmd.Flags().Changed("board") && body == "" {
				board = tplFields[ticket.FieldBoard]
			}
			delete(tplFields, ticket.FieldBoard)
			lanes, err := boardLanes(s, board)
			if err != nil {
				return err
			}
			board, _ = lane.NormalizeBoard(board)
			target := laneID
			if target == "" {
				target = lanes.NewTicketLane()
			}
			if _, ok := lanes.Get(target); !ok {
				return fail(ExitUsage, "no_such_lane", "no lane %q is installed; available: %s", target, strings.Join(lanes.IDs(), ", "))
			}

			// A follows: link is only worth writing if it resolves: a dead
			// reference is worse than none, because it looks like a trail exists.
			// Load accepts an unambiguous prefix, so a handle works here, and it
			// is normalised to the full id so the link matches on both sides.
			followsID, fromBranch := "", ""
			switch strings.TrimSpace(follows) {
			case followsNone:
			case "":
				followsID, fromBranch = branchTicket(s)
			default:
				src, err := s.Load(follows)
				if err != nil {
					return err
				}
				followsID = src.ID
			}
			// Same rule for parent and related: a link is worth writing only
			// once it resolves, and it is stored as the full id so both sides
			// match however it was typed.
			// Resolved through the same path 'jaira set' uses, which reaches
			// past the board: a finished epic is in the logbook, and being
			// unable to file a child under it there would make the parent
			// link useless exactly when the work grows.
			parentID := ""
			if strings.TrimSpace(parent) != "" {
				full, err := resolveRef(s, parent)
				if err != nil {
					return err
				}
				parentID = full
			}
			// blocked-by is resolved like every other link: a handle stored
			// as typed matched nothing and blocked forever.
			blockerIDs := make([]string, 0, len(blockedBy))
			for _, ref := range blockedBy {
				if strings.TrimSpace(ref) == "" {
					continue
				}
				full, err := resolveBlocker(s, ref)
				if err != nil {
					return err
				}
				blockerIDs = append(blockerIDs, full)
			}
			relatedIDs := make([]string, 0, len(related))
			for _, ref := range related {
				if strings.TrimSpace(ref) == "" {
					continue
				}
				full, err := resolveRef(s, ref)
				if err != nil {
					return err
				}
				relatedIDs = append(relatedIDs, full)
			}

			now := time.Now()
			me := identity()
			// A captured ticket belongs to nobody: capturing and claiming are two
			// acts, and the claim happens when someone pulls the ticket into work
			// (the move assigns the mover, see the move command). A board template
			// naming an assignee is an explicit choice and still wins here, as
			// does an explicit --assignee.
			if assignee == "" {
				if v, ok := tplFields[ticket.FieldAssignee]; ok && strings.TrimSpace(v) != "" {
					assignee = v
				}
			}
			// --mine is the opt-in, and it stays an opt-in: it says "I am taking
			// this one", which is a claim, and a claim is exactly what capture is
			// not. An explicit --assignee still wins, since naming someone is
			// more specific than naming yourself.
			if assignee == "" && mine {
				assignee = me
			}
			// A person is stored under their jaira name, whichever of their
			// names the caller typed, so the file says what the board shows.
			assignee = peopleList().Canonical(assignee)

			// The frontmatter field is one string and the body checklist is the
			// list: core/gate reads DoDItems when there are any and only falls
			// back to the scalar when there are none (core/gate/gate.go,
			// fieldFilled). So the first criterion goes in the field to keep a
			// one-line summary where every reader of the frontmatter looks, and
			// every criterion goes in the checklist, which is what the gate
			// actually counts. No new field, no list frontmatter.
			dod := ""
			if len(dods) > 0 {
				dod = dods[0]
			}
			fields := map[string]string{
				ticket.FieldID:        ticket.NewID(now),
				ticket.FieldTitle:     title,
				ticket.FieldStatus:    target,
				ticket.FieldCreator:   me,
				ticket.FieldAssignee:  assignee,
				ticket.FieldGoal:      goalV,
				ticket.FieldContext:   contextV,
				ticket.FieldDoD:       dod,
				ticket.FieldFollows:   followsID,
				ticket.FieldParent:    parentID,
				ticket.FieldModelTier: tier,
				ticket.FieldCreatedAt: ticket.FormatTime(now),
				ticket.FieldUpdatedAt: ticket.FormatTime(now),
			}
			// Today's board writes no board: line, so a ticket created on it
			// is the same file it always was.
			if board != "" {
				fields[ticket.FieldBoard] = board
			}
			// Tags are normalized before they are written, so the board never
			// carries "UI" and "ui" as two subjects, and registered before the
			// ticket exists — a name typed here is a name the vocabulary now has,
			// exactly as if 'jaira tag' had been used.
			tagNames, tagNotes, err := normalizeTags(tags)
			if err != nil {
				return err
			}
			lists := map[string][]string{
				ticket.FieldBlockedBy: blockerIDs,
				ticket.FieldTags:      tagNames,
				ticket.FieldRelated:   relatedIDs,
				ticket.FieldCommits:   nil,
			}
			// `ready` is a derived convenience recording whether the promotion
			// gate is satisfied, so the board can render without re-deriving. It
			// is written up front to keep field order canonical; the gate itself
			// remains the authority on every move.
			// Readiness is recomputed from the written file below; this initial
			// value only avoids an extra write for the common fully-specified case.
			fields[ticket.FieldReady] = fmt.Sprintf("%t",
				goalV != "" && dod != "" && contextV != "" && assignee != "")

			// A new ticket is born with the section headings a human will fill in.
			// The definition of done is a checklist rather than a sentence because
			// that is how acceptance criteria are actually written — and because a
			// ticked box is a human act, which is what lets the terminal lane
			// require evidence a model cannot manufacture.
			if body == "" {
				if hasTemplate {
					body = tplBody
					for k, v := range tplFields {
						// An explicit flag always beats a template default.
						if cur, set := fields[k]; !set || strings.TrimSpace(cur) == "" {
							fields[k] = v
						}
					}
					for k, v := range tplLists {
						if _, set := lists[k]; !set {
							lists[k] = v
						}
					}
				} else {
					db, _ := lane.LoadDefaultBoard()
					body = ticket.NewBody(title, dods, lane.ResolveOptions(lanes, db))
				}
			}
			t, err := gate.Create(s, lanes, fields, lists, body)
			if err != nil {
				return createRefused(err)
			}
			added, _, err := registerTags(s, tagNames, -1)
			if err != nil {
				return err
			}
			// On a board with a remote the ticket travels on its ref and the
			// file stays away until somebody pulls it into work. See
			// fileOnRefOnly for why.
			onRefOnly, why := fileOnRefOnly(t)
			firePlugins("create", s, t, "", lanes)
			targetLane, _ := lanes.Get(target)
			skipped, emptyInputs := skippedByCreate(lanes, t, targetLane)
			// On stderr, so an agent reading --json is told as well.
			if note := followsAcrossBoards(s, t, cmd.Flags().Changed("board")); note != "" {
				fmt.Fprintln(cmd.ErrOrStderr(), note)
			}
			if g.jsonOut {
				payload := ticketJSON(t, lanes)
				payload["on-ref-only"] = onRefOnly
				if fromBranch != "" {
					payload["follows_from_branch"] = fromBranch
				}
				// Only when --lane went past something, so an ordinary
				// create's payload is unchanged.
				if len(skipped) > 0 {
					payload["skipped_lanes"] = skipped
				}
				if len(emptyInputs) > 0 {
					payload["empty_inputs"] = emptyInputs
				}
				// Both modes are named, and the file mode says why. An agent
				// that only sees "on-ref-only": false learns nothing it can act
				// on, which is how seventeen tickets went to disk unnoticed.
				if !onRefOnly && why != nil {
					payload["file-only-reason"] = noRefReason(why)
				}
				return emit(cmd.OutOrStdout(), payload)
			}
			for _, n := range tagNotes {
				fmt.Fprintln(cmd.OutOrStdout(), n)
			}
			onBoard := ""
			if len(lane.Boards(s.Root)) > 0 {
				onBoard = "  [board " + cmp.Or(board, lane.DefaultBoardName) + "]"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created %s  %s%s\n", ticket.Handle(t.ID), t.Title, onBoard)
			if fromBranch != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Follows %s, from branch %s; --follows %s leaves it off\n",
					ticket.Handle(followsID), fromBranch, followsNone)
			}
			// Creating straight into a later lane is a legitimate shortcut on a
			// board that opened it, so this says what it cost: without it a
			// ticket sat in Implementing with a placeholder for a plan and
			// nobody was told.
			if len(skipped) > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "Skipped on the way to %s: %s\n", target, strings.Join(skipped, ", "))
			}
			if len(emptyInputs) > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "Empty, though %s takes it as input: %s\n", target, strings.Join(emptyInputs, ", "))
			}
			if len(added) > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "New on this board: %s. Run 'jaira tags' before naming a tag, and reuse one for the same subject.\n",
					strings.Join(added, ", "))
			}
			if onRefOnly {
				fmt.Fprintf(cmd.OutOrStdout(), "On its ref, not on your disk: whoever works it runs 'jaira pull %s'\n", ticket.Handle(t.ID))
			} else if why != nil {
				// The other mode says so too. Silence here is what cost an hour:
				// the board had quietly stopped carrying tickets on refs and the
				// only command that said so ran at the end of the chain.
				fmt.Fprintf(cmd.OutOrStdout(), "as a file on your disk, not on a ref: %s\n", noRefReason(why))
				// The way back is only advice where it can be taken. Not in a
				// git repository, 'jaira release' can never work; and on a
				// ticket that already has an assignee it would undo the
				// '--mine' or '--assignee' of this very command, because
				// clearing the holder is what release means. It says "works"
				// rather than "is there" because the remote may well be there
				// and the push the thing that failed.
				if canReachARef(why) {
					clears := ""
					if holder := strings.TrimSpace(t.Assignee); holder != "" {
						clears = fmt.Sprintf(" — and clears %s as its assignee", holder)
					}
					fmt.Fprintf(cmd.OutOrStdout(), "  once the remote works, 'jaira release %s' puts it on its ref%s\n",
						ticket.Handle(t.ID), clears)
				}
			}
			if !gate.Ready(t) {
				missing := gate.Violations(nil)
				fmt.Fprintf(cmd.OutOrStdout(), "In %s. Still needed before it can start: %s\n",
					t.Status, strings.Join(missingFields(t), ", "))
				_ = missing
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&title, "title", "", "ticket title (defaults to the positional arguments)")
	f.StringVar(&goalV, "goal", "", "what this ticket is for")
	f.StringArrayVar(&dods, "dod", nil, "definition of done: one checkable criterion; repeat for several")
	f.StringVar(&contextV, "context", "", "why this ticket exists: what is wrong now, what triggered it, what is already known")
	f.StringVar(&assignee, "assignee", "", "human who owns the outcome (otherwise set when someone pulls the ticket into work)")
	f.BoolVar(&mine, "mine", false, "assign the ticket to you now; --assignee wins over it")
	f.StringVar(&laneID, "lane", "", "lane to create in; only lanes the board opened for new tickets (default: backlog)")
	f.StringVar(&board, "board", "", boardFlagUsage)
	f.StringVar(&tier, "tier", "", "model tier alias for agentic lanes")
	f.StringVar(&body, "body", "", "markdown body")
	f.StringSliceVar(&blockedBy, "blocked-by", nil, "ticket ids that must finish first, or pr#<n>: a pull request that must be merged first")
	f.StringArrayVar(&tags, "tag", nil, "topic tag; repeat for several. Run 'jaira tags' first and reuse an existing name")
	f.StringVar(&follows, "follows", "", "id of the ticket this one follows on from (default: the ticket the branch is named after; 'none' for no link)")
	f.StringVar(&parent, "parent", "", "id of the ticket this one is a part of")
	f.StringSliceVar(&related, "related", nil, "ticket ids this one merely has to do with")
	f.BoolVar(&ready, "ready", false, "unused; readiness is derived from the gate")
	_ = f.MarkHidden("ready")
	return cmd
}

// templateBody returns the board's own ticket template if it has one.
//
// A board that already has a house style for tickets — a Jira export, a team
// convention, a different language — should keep it. jaira only requires the
// frontmatter it manages and a recognisable definition-of-done heading, so the
// rest of the shape is the board's business, not the tool's.
//
// The title placeholder is the first level-one heading, which is also what jaira
// falls back to when a ticket has no title field.
func templateBody(s *ticket.Store, title string) (string, map[string]string, map[string][]string, bool) {
	for _, name := range []string{"template.md", "TEMPLATE.md"} {
		raw, err := os.ReadFile(filepath.Join(s.Root, ticket.DirName, name))
		if err != nil {
			continue
		}
		body := string(raw)
		// A template's frontmatter is the board's defaults — a Jira export's
		// type, labels and epic link, say. Keys jaira manages itself are ignored;
		// everything else is copied onto the new ticket, which is the only reason
		// a template with frontmatter is worth having.
		defaults := map[string]string{}
		listDefaults := map[string][]string{}
		if d, err := ticket.ParseDoc(raw); err == nil {
			body = d.Body()
			for _, k := range d.Keys() {
				if managedField(k) {
					continue
				}
				if v, ok, err := d.Scalar(k); err == nil && ok && strings.TrimSpace(v) != "" {
					defaults[k] = v
					continue
				}
				// Labels and similar collections are as much a board default as
				// a scalar is, and dropping them would lose exactly the fields a
				// Jira export exists to carry.
				if items, err := d.List(k); err == nil && len(items) > 0 {
					listDefaults[k] = items
				}
			}
		}
		out := make([]string, 0, 32)
		replaced := false
		for _, line := range strings.Split(body, "\n") {
			if !replaced && strings.HasPrefix(line, "# ") {
				out = append(out, "# "+title)
				replaced = true
				continue
			}
			out = append(out, line)
		}
		if !replaced {
			out = append([]string{"# " + title, ""}, out...)
		}
		return strings.TrimLeft(strings.Join(out, "\n"), "\n"), defaults, listDefaults, true
	}
	return "", nil, nil, false
}

// managedField reports whether jaira writes this key itself, in which case a
// template must not be able to preset it — an id or a status from a template
// would be wrong on every ticket made from it.
func managedField(k string) bool {
	switch k {
	case ticket.FieldID, ticket.FieldStatus, ticket.FieldReady,
		ticket.FieldCreatedAt, ticket.FieldUpdatedAt, ticket.FieldTitle,
		ticket.FieldCreator, ticket.FieldClaimedBy, ticket.FieldClaimedAt,
		// An approval preset by a template would let every new ticket
		// through a requires-approval gate no person opened.
		ticket.FieldApproved:
		return true
	}
	return false
}

// skippedByCreate reports what creating a ticket straight into a later lane
// costs it: the lanes on this ticket's path that it never passed through, and
// the inputs the target lane declares that are empty because of that.
//
// A lane only counts as skipped when the ticket would have visited it —
// Lane.OnPath, the rule set.Next walks by — so a parking or question lane is not reported as
// something the shortcut took away. A lane whose option is left unticked is
// the one exception: it counts when it produces one of the empty inputs, or
// "plan is empty" would stand beside a list that leaves out pre-process, the
// lane that writes it. An empty input counts only when no flag on create could
// have filled it (ticket.SuppliedFields): those are what a skipped lane would
// have produced, and they are already reported as "still needed" when they
// are missing.
func skippedByCreate(set *lane.Set, t *ticket.Ticket, target *lane.Lane) (skipped, empty []string) {
	if target.RequiresBlockedReason {
		return nil, nil
	}
	from, to := set.Index(set.Default().ID), set.Index(target.ID)
	// A lane that ranks before the default one, ideas say, skips nothing
	// wherever its column stands.
	if to <= from || target.Precedence < set.Default().Precedence {
		return nil, nil
	}
	empty = gate.InputMissing(target, t)
	for _, l := range set.Lanes[from:to] {
		writesEmpty := slices.ContainsFunc(l.OutputProduces, func(f string) bool { return slices.Contains(empty, f) })
		if l.OnPath(t) || (writesEmpty && !l.RequiresBlockedReason && !l.RequiresQuestion) {
			skipped = append(skipped, l.ID)
		}
	}
	return skipped, empty
}

// createRefused words gate.Create's refusal for the command line; any other
// error passes through.
func createRefused(err error) error {
	var no *gate.NotCreated
	if !errors.As(err, &no) {
		return err
	}
	if len(no.Missing) == 0 {
		return fail(ExitValidation, "lane_takes_no_new_tickets", "%v. Nothing was written", no)
	}
	return fail(ExitValidation, "new_ticket_incomplete", "%v: add --%s. Nothing was written", no, strings.Join(no.Missing, ", --"))
}

func missingFields(t *ticket.Ticket) []string {
	var out []string
	for _, f := range gate.PromotionFields {
		switch f {
		case ticket.FieldGoal:
			if strings.TrimSpace(t.Goal) == "" {
				out = append(out, f)
			}
		case ticket.FieldDoD:
			if !t.HasDoD() {
				out = append(out, f)
			}
		case ticket.FieldContext:
			if strings.TrimSpace(t.Context) == "" {
				out = append(out, f)
			}
		case ticket.FieldAssignee:
			if strings.TrimSpace(t.Assignee) == "" {
				out = append(out, f)
			}
		}
	}
	return out
}

func newListCmd() *cobra.Command {
	var laneFilter, assigneeFilter, query, tagFilter, milestoneFilter, externalKey, board string
	var actionableOnly bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List tickets",
		Long: `Lists the tickets of a board, grouped by lane. Every flag narrows the list
further.

--external <key> keeps the tickets of every epic that carries that key of a
task in another system — the members and every ticket that follows on from
one — open or closed epic alike. The key is on the epic only, never on the
ticket.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			env, all, err := loadBoardEnv(s, board)
			if err != nil {
				return err
			}
			all = onBoard(all, board)
			// The index is built whether or not --milestone was given, so the
			// JSON rows can say which milestones a ticket is in — an agent
			// reading the board needs that as much as a person looking at the
			// right edge of a card.
			ms, err := milestoneIndex(s.Root)
			if err != nil {
				return err
			}
			var forKey map[string]bool
			if externalKey != "" {
				if forKey, err = ticketsForKey(s, externalKey); err != nil {
					return err
				}
			}
			var out []*ticket.Ticket
			for _, t := range all {
				if forKey != nil && !forKey[t.ID] {
					continue
				}
				if laneFilter != "" && t.Status != laneFilter {
					continue
				}
				if assigneeFilter != "" && !peopleList().Same(t.Assignee, assigneeFilter) {
					continue
				}
				if tagFilter != "" && !tag.Matches(t.Tags, tagFilter) {
					continue
				}
				// Exact on the name, like --tag: a milestone is a name from a
				// closed set, so "q4" answering for "q4-cleanup" would be a
				// wrong answer rather than a loose one — and it would make
				// this disagree with the board's own filter.
				if milestoneFilter != "" && !ms.Matches(t.ID, milestoneFilter) {
					continue
				}
				if query != "" && !matches(t, query) {
					continue
				}
				if actionableOnly && !gate.Actionable(env, t) {
					continue
				}
				out = append(out, t)
			}
			if g.jsonOut {
				arr := make([]map[string]any, 0, len(out))
				for _, t := range out {
					row := ticketJSON(t, env.Lanes)
					row["milestones"] = strOrEmpty(ms.Names(t.ID))
					row["waiting_on"] = gate.Waiting(env, t)
					arr = append(arr, row)
				}
				return emit(cmd.OutOrStdout(), map[string]any{"tickets": arr, "count": len(arr)})
			}
			if len(out) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No tickets match.")
				return nil
			}
			printTable(cmd.OutOrStdout(), out, env)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&laneFilter, "lane", "", "only tickets in this lane")
	f.StringVar(&assigneeFilter, "assignee", "", "only tickets assigned to this person")
	f.StringVar(&tagFilter, "tag", "", "only tickets carrying this tag")
	f.StringVar(&milestoneFilter, "milestone", "", "only tickets in this milestone")
	f.StringVar(&externalKey, "external", "", "only tickets of the epics carrying this key of a task in another system")
	f.StringVarP(&query, "query", "q", "", "substring match over title, goal and id")
	f.BoolVar(&actionableOnly, "actionable", false, "only tickets that could be started right now")
	f.StringVar(&board, "board", "", boardFlagUsage)
	return cmd
}

// boardFlagUsage is the one wording of --board on every command that takes it.
const boardFlagUsage = "the board to use, a directory under .jaira/boards/ (default: today's board, .jaira/lanes/)"

func matches(t *ticket.Ticket, q string) bool {
	q = strings.ToLower(q)
	for _, field := range []string{t.ID, t.Title, t.Goal, t.Context, t.DoD, t.Assignee, t.Status} {
		if strings.Contains(strings.ToLower(field), q) {
			return true
		}
	}
	return false
}

// settledCount counts checklist items that are no longer outstanding — done or
// superseded — matching the gate and the board's own counter.
func settledCount(items []ticket.DoDItem) (done, total int) {
	for _, it := range items {
		if it.Settled() {
			done++
		}
	}
	return done, len(items)
}

func printTable(w io.Writer, ts []*ticket.Ticket, env gate.Env) {
	// Group by lane in board order so the text output reads like the board.
	byLane := map[string][]*ticket.Ticket{}
	for _, t := range ts {
		byLane[t.Status] = append(byLane[t.Status], t)
	}
	statuses := make([]string, 0, len(byLane))
	for k := range byLane {
		statuses = append(statuses, k)
	}
	for _, l := range env.Lanes.Columns(statuses) {
		group := byLane[l.ID]
		if len(group) == 0 {
			continue
		}
		label := l.Name
		if l.Unknown {
			label += "  (unrecognized lane)"
		}
		fmt.Fprintf(w, "\n%s\n", label)
		sort.Slice(group, func(i, j int) bool { return group[i].ID < group[j].ID })
		for _, t := range group {
			flags := ""
			// How much of the definition of done is settled, which is the one
			// thing this listing was missing that the board already showed: a
			// row said who owns a ticket and nothing about how far it had got.
			if done, total := settledCount(t.DoDItems); total > 0 {
				flags += fmt.Sprintf(" [DoD %d/%d]", done, total)
			}
			if !gate.Ready(t) {
				flags += " [needs spec]"
			}
			// A pull request it waits on is named, so the row says what
			// clears it; a ticket blocker is in show.
			if waits := gate.Waiting(env, t); len(waits) > 0 {
				flags += " [blocked]"
				for _, w := range gate.WaitingOnPR(env, t) {
					flags += " [" + w + "]"
				}
			}
			// On its ref and not on this disk: it can be read and it cannot be
			// written, so the row says which command changes that rather than
			// letting the next write fail to explain it.
			if t.ReadOnly {
				flags += " [pull it]"
			}
			// The file here is older than its ref: the row shows the ref's
			// state, and a write is refused until the file is pulled up.
			if t.BehindRef {
				flags += " [behind ref: pull it]"
			}
			fmt.Fprintf(w, "  %-10s %-52s %s%s\n", ticket.Handle(t.ID), truncate(t.Title, 52), shownName(t.Assignee), flags)
		}
	}
	fmt.Fprintln(w)
}

func newShowCmd() *cobra.Command {
	var forLane string
	var notesLast int
	var brief bool
	cmd := &cobra.Command{
		Use:   "show <id>",
		Short: "Show one ticket in full",
		Long: `Prints one ticket: its fields, its checklists, and its body.

Notes append without bound, and the body is printed last, so on a long-running
ticket the note that says where the work stands ends up furthest down the page.
--notes-last <n> keeps the newest n and says how many it hid. Nothing is removed
from the ticket, and the count is always printed, so a reader is never left
thinking they have seen everything.

--brief prints one line of JSON with only what a chat about the ticket needs:
id, title, goal, question, review, the newest finished bug hunt as bughunt
(at: its commit; state: ok when no commit naming the ticket since touched
the files it read, fail when one did, unknown when a file it read is changed
and not committed - committing the hunted work after the hunt turns it fail
until the next hunt - and skipped on a stop-after-fix
ticket whose hunt does not cover HEAD; null without a finished hunt, except
on a stop-after-fix ticket, where it is skipped with an empty at), the newest four notes as notes_last (without the "worked:" notes of a move) and how many
there are as notes_total.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			// Past the board on purpose: a link followed to a finished
			// ticket used to answer "not found" for a file sitting in plain
			// sight under .jaira/logbook/.
			t, path, err := s.LoadAnywhere(args[0])
			if err != nil {
				return err
			}
			// On the board, the newest state: a file older than its ref shows
			// what the ref says, marked, the way list and the board do.
			if filedAway(t, path) == "" {
				t = s.Newest(t)
			}
			env, err := envFor(s, t)
			if err != nil {
				return err
			}
			if forLane != "" {
				return showForLane(cmd, s, env, t, forLane)
			}
			if brief {
				line, err := compactJSON(ticketBrief(ticketJSON(t, env.Lanes), t.Body, (&gitrepo.Repo{Dir: s.WorkTree()}).LastHunt(t)))
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), line)
				return nil
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), showJSON(t, env.Lanes, path))
			}
			if where := filedAway(t, path); where != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "off the board: %s\n", where)
			}
			printDetail(cmd.OutOrStdout(), t, env, notesLast, children(s, env, t)...)
			return nil
		},
	}
	cmd.Flags().StringVar(&forLane, "for-lane", "", "assemble the bounded input a lane's agent should receive")
	cmd.Flags().IntVar(&notesLast, "notes-last", 0, "show only the newest n progress notes (0 shows all)")
	cmd.Flags().BoolVar(&brief, "brief", false, "one line of JSON: title, goal, question, review, the newest bug hunt and the newest notes")
	return cmd
}

// showJSON is what 'show --json' prints for t, loaded from path: the ticket,
// its body, and where it lives. A plugin's event gets the same object.
func showJSON(t *ticket.Ticket, lanes *lane.Set, path string) map[string]any {
	j := ticketJSON(t, lanes)
	j["body"] = t.Body
	j["path"] = path
	j["filed_away"] = filedAway(t, path)
	return j
}

// briefNotes is how many of the newest notes a brief carries.
const briefNotes = 4

// ticketBrief is the part of a ticket the cockpit's explain and discuss chats
// are handed in their prompt instead of reading all of it: every note and every
// proof is most of a chat's context for nothing. spawn.sh used to build it with
// python3, which a Windows machine may not have (issue #79); notes split where
// ticket.Notes splits them, at a dated heading, and the fields keep its order.
func ticketBrief(j map[string]any, body string, hunt *gitrepo.Hunt) any {
	// What a move noted about the model says nothing about the work.
	said := slices.DeleteFunc(ticket.Notes(body), func(n ticket.Note) bool {
		return workedNote.MatchString(n.Text)
	})
	last := []string{}
	for _, n := range said[max(0, len(said)-briefNotes):] {
		last = append(last, n.Raw)
	}
	return struct {
		ID         any           `json:"id"`
		Title      any           `json:"title"`
		Goal       any           `json:"goal"`
		Question   any           `json:"question"`
		Review     any           `json:"review"`
		Bughunt    *gitrepo.Hunt `json:"bughunt"`
		NotesLast  []string      `json:"notes_last"`
		NotesTotal int           `json:"notes_total"`
	}{j["handle"], j["title"], j["goal"], j["question"], j["review"], hunt, last, len(ticket.Notes(body))}
}

// printDetail renders one ticket for a person. notesLast caps how many Progress
// entries the body carries — 0 means all of them, which is the default
// everywhere: this board's promise is that nothing is lost, so hiding a note
// happens only when the reader asks for it.
// children lists what this ticket contains, at every depth. It is derived
// from the parent field on each child rather than stored, so it has to be
// asked for; a ticket cannot tell you its children by reading it alone.
func children(s *ticket.Store, env gate.Env, t *ticket.Ticket) []link.Entry {
	all := env.All
	if len(all) == 0 {
		return nil
	}
	var out []link.Entry
	for _, e := range link.Build(s, env.Lanes, all).Relations(t.ID) {
		if e.Kind == link.KindChild {
			out = append(out, e)
		}
	}
	return out
}

// printDetail renders one ticket. kids is what it contains, passed in because
// it is derived from other tickets rather than read off this one.
func printDetail(w io.Writer, t *ticket.Ticket, env gate.Env, notesLast int, kids ...link.Entry) {
	fmt.Fprintf(w, "%s  %s\n", ticket.Handle(t.ID), t.Title)
	fmt.Fprintf(w, "%s\n", strings.Repeat("─", 64))
	row := func(k, v string) {
		if strings.TrimSpace(v) == "" {
			return
		}
		fmt.Fprintf(w, "%-10s %s\n", k, v)
	}
	// Only a ticket off today's board says so: row() skips the empty value.
	row("board", t.Board)
	row("lane", t.Status)
	if t.BehindRef {
		row("behind", "the file here is older than its ref; this is the ref's state — run 'jaira pull "+ticket.Handle(t.ID)+"' before writing")
	}
	assignee := shownName(t.Assignee)
	if from := peopleList().Handed(t.AssignedBy, t.Assignee); from != "" {
		assignee = from
	}
	row("assignee", assignee)
	row("creator", shownName(t.Creator))
	row("updated by", shownName(t.UpdatedBy))
	row("executed", t.ExecutedBy)
	row("tier", t.ModelTier)
	// Next to the tier because it is the same kind of statement: how this
	// ticket is to be worked, not what it holds. Whoever set the mode has to
	// be able to see it is still on — that is the whole point of it living on
	// the ticket rather than in a session. row() skips an empty value, so a
	// ticket without a mode costs no line.
	row("mode", t.Mode)
	// Only what differs from the default costs a line: a ticket's own blocker
	// rule, a skipped hunt, a recorded send-back.
	row("blockers", t.BlockerRule)
	if t.StopAfterFix {
		row("after fix", "tests only, no new bug hunt")
	}
	if t.BackFrom != "" {
		row("back", fmt.Sprintf("from %s (%s), %d in a row", t.BackFrom, dash(t.BackBy), t.BackCount))
	}
	row("tags", strings.Join(t.Tags, " "))
	row("goal", t.Goal)
	row("context", t.Context)
	if len(t.DoDItems) > 0 {
		fmt.Fprintf(w, "%-10s\n", "done when")
		for _, it := range t.DoDItems {
			fmt.Fprintf(w, "           [%s] %s\n", it.State.Marker(), it.Text)
		}
	} else {
		row("dod", t.DoD)
	}
	if len(t.BlockedBy) > 0 {
		shorts := make([]string, 0, len(t.BlockedBy))
		for _, b := range t.BlockedBy {
			shorts = append(shorts, ticket.Handle(b))
		}
		row("blocked-by", strings.Join(shorts, ", "))
	}
	if t.Follows != "" {
		row("follows", ticket.Handle(t.Follows))
	}
	if t.Parent != "" {
		row("part of", ticket.Handle(t.Parent))
	}
	if len(kids) > 0 {
		fmt.Fprintf(w, "%-10s\n", "contains")
		for _, e := range kids {
			fmt.Fprintf(w, "           %s%s  — %s\n",
				strings.Repeat("  ", e.Ref.Depth), e.Ref.Label(), e.Ref.Whereabouts())
		}
	}
	if len(t.Related) > 0 {
		shorts := make([]string, 0, len(t.Related))
		for _, r := range t.Related {
			shorts = append(shorts, ticket.Handle(r))
		}
		row("related", strings.Join(shorts, ", "))
	}
	// Shown only while the ticket is parked: after it moves on, yesterday's
	// blocker rendered as "waiting on" would read as today's state. The field
	// itself stays on the ticket as history.
	if l, ok := env.Lanes.Get(t.Status); ok && l.RequiresBlockedReason && t.BlockedReason != "" {
		row("waiting on", t.BlockedReason)
	}
	if t.Question != "" {
		row("question", t.Question)
	}
	if t.Rejected.Kind != "" {
		row("rejected", rejectionLine(t.Rejected))
	}
	if t.Outcome.What != "" || t.Outcome.Why != "" || t.Outcome.Resolves != "" {
		fmt.Fprintf(w, "\nOutcome\n")
		row("  what", t.Outcome.What)
		row("  why", t.Outcome.Why)
		row("  resolves", t.Outcome.Resolves)
	}
	if t.ReviewSummary != "" || t.ReviewGaps != "" || t.ReviewVerdict != "" || t.ReviewCheck != "" {
		fmt.Fprintf(w, "\nReview\n")
		row("  summary", t.ReviewSummary)
		row("  gaps", t.ReviewGaps)
		if t.ReviewVerdictGaps != t.ReviewGaps {
			row("  gaps at verdict", t.ReviewVerdictGaps)
		}
		row("  verdict", t.ReviewVerdict)
		row("  check", t.ReviewCheck)
	}
	if len(t.Commits) > 0 {
		row("commits", strings.Join(t.Commits, " "))
	}
	if miss := missingFields(t); len(miss) > 0 {
		fmt.Fprintf(w, "\nBefore this can leave the backlog: %s\n", strings.Join(miss, ", "))
	}
	if t.Body != "" {
		body, hidden := trimNotes(t.Body, notesLast)
		fmt.Fprintf(w, "\n%s\n", strings.TrimSpace(body))
		if hidden > 0 {
			fmt.Fprintf(w, "\n%d earlier note(s) hidden; drop --notes-last to read them all\n", hidden)
		}
	}
}

// trimNotes keeps the last n entries of the Progress section and reports how
// many it dropped.
//
// Notes append without bound — one real ticket reached 263 lines and 56 KB — and
// the whole body is printed last, so the newest note, the one that says where
// the work actually stands, ends up furthest from the reader's eye.
//
// Only the Progress section is touched. Every other section is criteria, plan or
// outcome: none of it is an append-only log, and losing a line of it would be
// losing the ticket.
func trimNotes(body string, n int) (string, int) {
	if n <= 0 {
		return body, 0
	}
	lines := strings.Split(body, "\n")
	// Collected exactly as progressNotes reads them, so "a note" means the same
	// thing to the reader and to the trimmer.
	in := false
	var entries []int
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			in = strings.EqualFold(trimmed, noteHeading)
			continue
		}
		if in && strings.HasPrefix(trimmed, "- ") {
			entries = append(entries, i)
		}
	}
	if len(entries) <= n {
		return body, 0
	}
	// From the first kept entry, not from the heading: a continuation line under
	// a kept note belongs to it and must travel with it.
	cut := entries[len(entries)-n]
	out := append([]string{}, lines[:entries[0]]...)
	out = append(out, lines[cut:]...)
	return strings.Join(out, "\n"), len(entries) - n
}

func newSetCmd() *cobra.Command {
	var appendVal bool
	cmd := &cobra.Command{
		Use:   "set <id> <field=value>...",
		Short: "Set ticket fields",
		Long: `Sets one or more frontmatter fields.

Writing a field rewrites only that field's bytes: unrelated fields, comments and
blank lines are left exactly as they were, so a change shows up in git as a
one-line diff.

List fields take a comma-separated value, for example blocked-by=01AAA,01BBB.

--append keeps what is already there instead of overwriting it: a scalar gains
the new value on its own line below the old one, a list gains the new items at
its end. Review fields keep their history across loop rounds that way.`,
		Args: minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			id := args[0]
			assignments := args[1:]
			listFields := map[string]bool{ticket.FieldBlockedBy: true, ticket.FieldCommits: true, ticket.FieldTags: true, ticket.FieldRelated: true}

			// A ticket in a lane this installation does not have is read-only, and
			// that has to hold for every mutation path. Enforcing it only in `move`
			// would leave the rule true in name and false in practice.
			cur, err := s.Load(id)
			if err != nil {
				return err
			}
			// A board change is exempt: it is how a ticket whose board went
			// away, or whose lane its board lacks, gets back onto a board.
			changesBoard := false
			for _, a := range assignments {
				if k, _, _ := strings.Cut(a, "="); strings.TrimSpace(k) == ticket.FieldBoard {
					changesBoard = true
				}
			}
			if !changesBoard {
				lanes, err := boardLanes(s, cur.Board)
				if err != nil {
					return err
				}
				if _, known := lanes.Get(cur.Status); !known && cur.Status != "" {
					return &codedError{
						code:   ExitValidation,
						reason: "unknown_lane",
						message: fmt.Sprintf(
							"%s sits in unrecognized lane %q and is read-only; install that lane file first",
							ticket.Handle(cur.ID), cur.Status),
					}
				}
			}

			// landed says where a board change put a ticket whose lane the new
			// board does not have; empty when its lane came along.
			landed := ""
			reviewWritten := false
			t, err := s.Mutate(id, func(t *ticket.Ticket) error {
				for _, a := range assignments {
					k, v, ok := strings.Cut(a, "=")
					if !ok {
						return fail(ExitUsage, "usage", "expected field=value, got %q", a)
					}
					k = strings.TrimSpace(k)
					if k == ticket.FieldID {
						return fail(ExitUsage, "immutable", "id cannot be changed")
					}
					if k == ticket.FieldStatus {
						return fail(ExitUsage, "use_move", "use 'jaira move' to change the lane, so gates are applied")
					}
					// An approval is a person's exit from a lane, written by
					// the move that makes it: one typed here would be no
					// approval at all.
					if k == ticket.FieldApproved {
						return fail(ExitUsage, "approved_by_move",
							"approved is written when a person moves the ticket out of a requires-human-exit lane; it cannot be set")
					}
					if listFields[k] {
						var items []string
						for _, p := range strings.Split(v, ",") {
							if p = strings.TrimSpace(p); p == "" {
								continue
							}
							if k == ticket.FieldBlockedBy {
								full, rerr := resolveBlocker(s, p)
								if rerr != nil {
									return rerr
								}
								p = full
							} else if linkFields[k] {
								full, rerr := resolveRef(s, p)
								if rerr != nil {
									return rerr
								}
								p = full
							}
							items = append(items, p)
						}
						if appendVal {
							if old, err := t.Doc().List(k); err == nil && len(old) > 0 {
								items = append(append([]string{}, old...), items...)
							}
						}
						if err := t.Doc().SetList(k, items); err != nil {
							return err
						}
						continue
					}
					if linkFields[k] && strings.TrimSpace(v) != "" {
						full, rerr := resolveRef(s, v)
						if rerr != nil {
							return rerr
						}
						v = full
					}
					if appendVal {
						if old, _, oldErr := t.Doc().Scalar(k); oldErr == nil && strings.TrimSpace(old) != "" {
							v = old + "\n" + v
						}
					}
					// board is checked against the disk, and a ticket whose
					// lane the new board lacks is put in that board's first
					// lane: a ticket in a lane its board does not have is
					// read-only, and nothing could move it out again.
					if k == ticket.FieldBoard {
						board, err := lane.NormalizeBoard(v)
						if err != nil {
							return fail(ExitUsage, "usage", "%v", err)
						}
						lanes, err := boardLanes(s, board)
						if err != nil {
							return err
						}
						if _, ok := lanes.Get(t.Status); !ok && len(lanes.Lanes) > 0 {
							landed = lanes.Lanes[0].ID
							if err := t.Doc().SetScalar(ticket.FieldStatus, landed); err != nil {
								return err
							}
						}
						v = board
					}
					// mode is the one scalar with a closed set of values, and
					// it is checked here — after --append has folded in what
					// was already there — so that no path can store a value
					// the worker will not recognise. A typo stored silently is
					// worse than no mode at all: the person believes a human
					// is asked before each increment while the worker,
					// comparing against exactly one word, commits as usual.
					if k == ticket.FieldMode {
						canon, ok := ticket.CanonicalMode(v)
						if !ok {
							return fail(ExitUsage, "bad_mode",
								"mode is %q or empty, got %q", ticket.ModeConversational, v)
						}
						v = canon
					}
					// stop-after-fix is read as exactly "true"; checked for
					// the same reason as mode above.
					// a person is stored under their jaira name, as create does.
					if k == ticket.FieldAssignee {
						v = peopleList().Canonical(v)
					}
					if k == ticket.FieldStopAfterFix {
						canon, ok := ticket.CanonicalStopAfterFix(v)
						if !ok {
							return fail(ExitUsage, "bad_stop_after_fix",
								"stop-after-fix is true, false or empty, got %q", v)
						}
						v = canon
					}
					if err := t.Doc().SetScalar(k, v); err != nil {
						return err
					}
					// A verdict says which round it judged, so a reader can
					// tell it from one a later round left standing.
					if k == ticket.FieldReviewVerdict && strings.TrimSpace(v) != "" {
						if err := t.Doc().SetRaw(ticket.FieldReviewRound, strconv.Itoa(ticket.CurrentRound(t))); err != nil {
							return err
						}
					}
					if k == ticket.FieldReviewVerdict || k == ticket.FieldReviewGaps {
						reviewWritten = true
					}
				}
				if reviewWritten {
					return keepVerdictGaps(t)
				}
				return nil
			})
			if err != nil {
				return err
			}
			// Keep the derived readiness flag honest after any edit.
			t, err = s.Mutate(t.ID, func(t *ticket.Ticket) error {
				return ticket.SetReady(t.Doc(), gate.Ready(t))
			})
			if err != nil {
				return err
			}
			env, err := envFor(s, t)
			if err != nil {
				return err
			}
			firePlugins("set", s, t, "", env.Lanes)
			// A board change that put the ticket into another lane is a move
			// as well, and a plugin mirroring lanes has to hear it as one.
			if landed != "" {
				firePlugins("move", s, t, cur.Status, env.Lanes)
			}
			if g.jsonOut {
				j := ticketJSON(t, env.Lanes)
				if landed != "" {
					j["landed_in"] = landed
				}
				return emit(cmd.OutOrStdout(), j)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Updated %s\n", ticket.Handle(t.ID))
			if landed != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Board %s has no lane %q; %s is now in %s, its first lane\n",
					cmp.Or(t.Board, lane.DefaultBoardName), cur.Status, ticket.Handle(t.ID), landed)
			}
			if miss := missingFields(t); len(miss) > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "Still needed before it can start: %s\n", strings.Join(miss, ", "))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&appendVal, "append", false, "append to the field's current value instead of overwriting it")
	return cmd
}

// lanesJSON is what 'lanes --json' prints per lane; the page 'jaira web' serves
// for a phone reads the same.
func lanesJSON(lanes *lane.Set) []map[string]any {
	arr := make([]map[string]any, 0, len(lanes.Lanes))
	for _, l := range lanes.Lanes {
		arr = append(arr, map[string]any{
			"id": l.ID, "name": l.Name, "precedence": l.Precedence,
			"agentic": l.Agentic, "terminal": l.Terminal,
			"model_tier": l.ModelTier, "builtin": l.Builtin,
			"context": l.Context, "context_implied": l.ContextImplied, "context_invalid": l.ContextInvalid,
			// Whose lane it is: human_exit where a person alone moves work
			// out (signoff), requires_question where work waits for a
			// person's answer (human). The cockpit mod's "waiting for you"
			// band reads both rather than knowing lane names.
			"human_exit":        l.RequiresHumanExit,
			"requires_question": l.RequiresQuestion,
			// The lane a person must have approved the ticket out
			// of before it enters this one; "" for none.
			"requires_approval": l.RequiresApproval,
			// Where a loop lane sends work back to: the cockpit's Give
			// back walks back from a person's lane and follows it to
			// the lane that does the work (PGXJG0).
			"rejects_to":     l.RejectsTo,
			"input_requires": l.InputRequires, "output_produces": l.OutputProduces,
			"source": l.Source, "prompt": l.Prompt, "creator": l.Creator,
		})
		// Whether a ticket may be created here, and what it needs then.
		needs, takesNew := lanes.TakesNew(l.ID)
		arr[len(arr)-1]["takes_new"] = takesNew
		arr[len(arr)-1]["new_requires"] = append([]string{}, needs...)
		// Only for a lane that declares its verdict words, as in the
		// --for-lane payload: the cockpit's verdict light reads which
		// way a review-verdict sends the ticket off these, not off
		// words of its own.
		if l.DeclaresVerdicts() {
			arr[len(arr)-1]["verdicts"] = map[string][]string{"accept": l.VerdictAccept, "send_back": l.VerdictSendBack}
		}
	}
	return arr
}

func newLanesCmd() *cobra.Command {
	var board string
	cmd := &cobra.Command{
		Use:   "lanes",
		Short: "List the installed lanes",
		Args:  noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			// jaira lanes must work outside a board too — that is what makes it
			// useful for writing a project's first lane file — so the root is
			// best-effort rather than required.
			lanes, err := lane.Load(bestEffortRoot())
			// Another board's lanes need the board they live in: --board is
			// what lets the cockpit tell whose lane a ticket there sits in.
			if board != "" {
				s, serr := openStore()
				if serr != nil {
					return serr
				}
				lanes, err = boardLanes(s, board)
			}
			if err != nil {
				return err
			}
			// The default board is a fourth source of lane-shaped trouble — a
			// typo'd id or option — that nothing checked before this task. One
			// warning channel: its findings are appended to the loader's own
			// rather than reported through a second path.
			db, _ := lane.LoadDefaultBoard()
			warnings := append(append([]string{}, lanes.Warnings...), lane.Validate(db, lanes)...)
			if lanes.LacksFreshLane() {
				warnings = append(warnings, lane.NoFreshLaneMessage)
			}
			// The lanes this binary carries that this board has not installed.
			// Without this, a board only ever learns of critique, optimize and
			// testing from someone who already knows they exist: the table
			// above lists what is installed, and the catalogue announces
			// itself nowhere. These need no network — they are in the binary
			// — so naming them is honest even with no connection at all.
			//
			// !Default is what keeps it from nagging: a lane every fresh board
			// starts with and this board no longer has was removed on purpose,
			// and offering it back under every 'jaira lanes' is second-guessing
			// that choice. It does not reach further than that: a lane outside
			// the default board keeps being offered after it is removed too, and
			// deliberately so — from here 'never installed' and 'installed and
			// dropped again' look identical, and a catalogue lane is one a board
			// may always take back.
			var available []*lane.Lane
			if installable, err := lane.Installable(lanes); err == nil {
				for _, l := range installable {
					if l.Builtin && !l.Default {
						available = append(available, l)
					}
				}
			}
			if g.jsonOut {
				avail := make([]map[string]any, 0, len(available))
				for _, l := range available {
					avail = append(avail, map[string]any{
						"id": l.ID, "name": l.Name, "description": l.Description,
						"agentic": l.Agentic, "model_tier": l.ModelTier,
						"add": "jaira lanes add " + l.ID,
					})
				}
				return emit(cmd.OutOrStdout(), map[string]any{
					"lanes": lanesJSON(lanes), "available": avail, "warnings": warnings})
			}
			w := cmd.OutOrStdout()
			// CREATOR is not a column here: the table is already six columns wide,
			// and 'lanes show <id>' is where it lives instead.
			// RANK, not PREC: column order follows after:, never this number — it
			// is the rank a merge uses to decide which lane wins, nothing more.
			fmt.Fprintf(w, "%-14s %-16s %-6s %-8s %-8s %-8s %s\n", "ID", "NAME", "RANK", "AGENTIC", "TIER", "CONTEXT", "SOURCE")
			implied, invalid := false, false
			for _, l := range lanes.Lanes {
				src := "built-in"
				if !l.Builtin {
					src = l.Source
				}
				fmt.Fprintf(w, "%-14s %-16s %-6d %-8t %-8s %-8s %s\n", l.ID, l.Name, l.Precedence, l.Agentic, dash(l.ModelTier), laneContext(l), src)
				implied = implied || l.ContextImplied
				invalid = invalid || l.ContextInvalid != ""
			}
			if implied || invalid {
				fmt.Fprintln(w)
			}
			if implied {
				fmt.Fprintf(w, "* %s\n", impliedContextNote)
			}
			if invalid {
				fmt.Fprintf(w, "! %s\n", invalidContextNote)
			}
			takes := lanes.NewTicketLanes()
			for i, id := range takes {
				if needs, _ := lanes.TakesNew(id); len(needs) > 0 {
					takes[i] += " (needs " + strings.Join(needs, ", ") + ")"
				}
			}
			fmt.Fprintf(w, "\nNew tickets: %s\n", strings.Join(takes, ", "))
			if len(available) > 0 {
				fmt.Fprintf(w, "\nShipped with this binary, not on this board — no network needed:\n")
				for _, l := range available {
					fmt.Fprintf(w, "  %-14s %s\n", l.ID, l.Description)
				}
				fmt.Fprintf(w, "  Add one with 'jaira lanes add <id>'.\n")
			}
			for _, warn := range warnings {
				fmt.Fprintf(os.Stderr, "jaira: warning: %s\n", warn)
			}
			return nil
		},
		Long: `Lists the installed lanes.

The loop for building a lane or a default board by hand, no TUI required:
  1. 'jaira lanes path' to find where a file belongs.
  2. 'jaira lanes template' (or 'template --board') for its shape.
  3. Write the file with the tools you already have.
  4. 'jaira lanes' to check the result — a bad id or a bad option is a
     warning here, not a silent failure later.
  5. A file written into this board's lane directory is on the board — that
     directory is the board. A file written into the catalogue is on offer to
     every board; 'jaira lanes add <id>' puts it on this one.`,
	}
	cmd.AddCommand(
		newLanesShowCmd(), newLanesDiffCmd(), newLanesPathCmd(), newLanesTemplateCmd(), newLanesSharedCmd(),
		newLanesUseCmd(), newLanesPublishCmd(), newLanesAdoptCmd(), newLanesDefaultCmd(),
		newLanesAddCmd(), newLanesRemoveCmd(), newLanesMoveCmd(), newLanesMarketCmd(),
	)
	cmd.Flags().StringVar(&board, "board", "", boardFlagUsage)
	return cmd
}

// newLanesSharedCmd lists lanes teammates have published to this project's
// .jaira/shared/ tree. An agent has no way to press the TUI's adopt key, and
// "read what teammates published" is a read operation the CLI already
// promises for everything else.
//
// Shared lanes are never loaded onto the board by this command or by
// lane.Load — listing them is not adopting them.
func newLanesSharedCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "shared",
		Short: "List lanes teammates have published to this project",
		Args:  noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			root := bestEffortRoot()
			shared, warnings, err := lane.Shared(root)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				arr := make([]map[string]any, 0, len(shared))
				for _, sl := range shared {
					arr = append(arr, map[string]any{
						"folder": sl.Folder, "id": sl.Lane.ID, "name": sl.Lane.Name,
						"creator": sl.Lane.Creator, "path": sl.Path,
					})
				}
				return emit(w, map[string]any{"shared": arr, "warnings": warnings})
			}
			if root == "" {
				fmt.Fprintln(w, "not in a project directory; nothing to list")
				return nil
			}
			if len(shared) == 0 {
				fmt.Fprintln(w, "no lanes have been published to this project")
			} else {
				fmt.Fprintf(w, "%-14s %-14s %-16s %s\n", "ID", "FOLDER", "CREATOR", "PATH")
				for _, sl := range shared {
					fmt.Fprintf(w, "%-14s %-14s %-16s %s\n", sl.Lane.ID, sl.Folder, dash(sl.Lane.Creator), sl.Path)
				}
			}
			for _, warn := range warnings {
				fmt.Fprintf(os.Stderr, "jaira: warning: %s\n", warn)
			}
			return nil
		},
	}
}

// newLanesShowCmd prints one lane in full, prompt included — this is the
// surface an agent reads before deciding a lane needs changing, with no
// ticket in hand and nothing to run.
func newLanesShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show one lane's full contract and prompt",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			lanes, err := lane.Load(bestEffortRoot())
			if err != nil {
				return err
			}
			l, ok := lanes.Get(args[0])
			if !ok {
				return fail(ExitUsage, "no_such_lane", "no lane %q is installed; available: %s", args[0], strings.Join(lanes.IDs(), ", "))
			}
			src := "built-in"
			if !l.Builtin {
				src = l.Source
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{
					"id": l.ID, "name": l.Name, "precedence": l.Precedence,
					"agentic": l.Agentic, "terminal": l.Terminal,
					"model_tier": l.ModelTier, "builtin": l.Builtin,
					"input_requires": l.InputRequires, "output_produces": l.OutputProduces,
					"source": src, "prompt": l.Prompt, "creator": l.Creator,
					"after": l.After, "description": l.Description, "overrides": l.Overrides,
					"rejects_to": l.RejectsTo, "max_rounds": l.MaxRounds, "agents": l.Agents, "holds": l.Holds,
					"context": l.Context, "context_implied": l.ContextImplied, "context_invalid": l.ContextInvalid,
					"human_exit": l.RequiresHumanExit, "requires_approval": l.RequiresApproval,
					"skill": l.Skill, "script": l.Script, "receipt_required": l.ReceiptRequired,
				})
			}
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "ID:          %s\n", l.ID)
			fmt.Fprintf(w, "Name:        %s\n", l.Name)
			fmt.Fprintf(w, "Anchor:      %s\n", dash(l.After))
			// The back edge is printed next to the anchor because the two together
			// are the lane's place in the flow: where it sits, and where it sends
			// work that is not good enough yet.
			fmt.Fprintf(w, "Rejects to:  %s\n", dash(board.OrList(l.RejectsTo)))
			if l.MaxRounds > 0 {
				fmt.Fprintf(w, "Max rounds:  %d in a row, then the teamlead decides, or a person\n", l.MaxRounds)
			}
			// Labelled as what it is, not as a position: column order follows
			// Anchor, above, and never this number.
			fmt.Fprintf(w, "Merge rank:  %d\n", l.Precedence)
			fmt.Fprintf(w, "Tier:        %s\n", dash(l.ModelTier))
			if l.Agents > 1 {
				fmt.Fprintf(w, "Agents:      %d — one after another on a lane that changes code, each on the previous one's result; in parallel on a lane that only reads, findings united into one result\n", l.Agents)
			}
			if l.ContextImplied {
				fmt.Fprintf(w, "Context:     fresh — %s\n", impliedContextNote)
			} else if l.ContextInvalid != "" {
				fmt.Fprintf(w, "Context:     fresh — %s\n", lane.ContextInvalidMessage(l))
			} else {
				fmt.Fprintf(w, "Context:     %s\n", dash(l.Context))
			}
			fmt.Fprintf(w, "Input:       %s\n", dash(strings.Join(l.InputRequires, ", ")))
			fmt.Fprintf(w, "Output:      %s\n", dash(strings.Join(l.OutputProduces, ", ")))
			// Only for a lane that declares them, so a plain lane's listing is unchanged.
			if l.Skill != "" {
				fmt.Fprintf(w, "Skill:       %s\n", l.Skill)
			}
			if l.Script != "" {
				fmt.Fprintf(w, "Script:      %s (run by the agent, never by jaira)\n", l.Script)
			}
			if l.ReceiptRequired {
				fmt.Fprintf(w, "Receipt:     required; 'jaira receipt <id> <result>' once its side effect has happened\n")
			}
			if l.Holds > 0 {
				fmt.Fprintf(w, "Holds:       %d (older tickets leave for the logbook)\n", l.Holds)
			}
			fmt.Fprintf(w, "Creator:     %s\n", dash(l.Creator))
			fmt.Fprintf(w, "Source:      %s\n", src)
			if l.Overrides != "" {
				fmt.Fprintf(w, "Overrides:   %s\n", l.Overrides)
			}
			if l.Description != "" {
				fmt.Fprintf(w, "\n%s\n", l.Description)
			}
			if l.Prompt != "" {
				fmt.Fprintf(w, "\n%s\n", l.Prompt)
			}
			return nil
		},
	}
}

// newLanesPathCmd names where a lane file belongs, so writing one is a
// command an agent can run rather than something it has to guess at. It
// names all three locations a lane-shaped file can go: the catalogue, the
// project directory, and the default board — a path command that named only
// two of the three would be a trap for whichever it left out.
func newLanesPathCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Print the catalogue, project and default board locations",
		Args:  noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			catalogue := lane.UserLanesDir()
			root := bestEffortRoot()
			w := cmd.OutOrStdout()
			boardPath := lane.DefaultBoardPath()
			_, statErr := os.Stat(boardPath)
			boardExists := statErr == nil

			if root == "" {
				if g.jsonOut {
					return emit(w, map[string]any{
						"catalogue": catalogue, "project": "", "in_project": false, "active": "catalogue",
						"default_board": boardPath, "default_board_exists": boardExists,
					})
				}
				fmt.Fprintf(w, "Catalogue:     %s (active)\n", catalogue)
				fmt.Fprintf(w, "Project:       not in a project directory\n")
				fmt.Fprintf(w, "Default board: %s%s\n", boardPath, existsMark(boardExists))
				return nil
			}

			projDir := lane.ProjectLanesDir(root)
			active := "catalogue"
			if lane.ProjectLanesActive(root) {
				active = "project"
			}
			if g.jsonOut {
				return emit(w, map[string]any{
					"catalogue": catalogue, "project": projDir, "in_project": true, "active": active,
					"default_board": boardPath, "default_board_exists": boardExists,
				})
			}
			mark := func(which string) string {
				if which == active {
					return " (active)"
				}
				return ""
			}
			fmt.Fprintf(w, "Catalogue:     %s%s\n", catalogue, mark("catalogue"))
			fmt.Fprintf(w, "Project:       %s%s\n", projDir, mark("project"))
			fmt.Fprintf(w, "Default board: %s%s\n", boardPath, existsMark(boardExists))
			return nil
		},
	}
}

// existsMark labels a path that has not been written yet, so 'lanes path'
// doubles as "does my default board exist at all" without a second command.
func existsMark(exists bool) string {
	if exists {
		return ""
	}
	return " (not written yet)"
}

// defaultBoardTemplate is the skeleton 'jaira lanes template --board' prints.
// It states the two rules that are not visible from the fields alone: an
// absent or empty lanes: means the built-ins, and options: names entries a
// ticket's Options checklist already has — from the installed lanes'
// requires-option fields, not a fixed list this file invents.
const defaultBoardTemplate = `---
lanes: [backlog, brainstorm, todo, pre-process, in-progress, human, review, signoff, done, blocked]
                                  # which lanes a freshly initialised board gets.
                                  # absent, or an empty list, means the built-ins — not "no lanes".
options: [brainstorm]            # ticket Options to pre-tick on a new ticket. Names come from the
                                  # installed lanes' requires-option fields, never a fixed list.
---

# Default board

Decides which lanes a freshly initialised board gets, and which ticket
Options start ticked. Edit this file directly, or from jaira's home screen
with 'd'.
`

// newLanesTemplateCmd prints a lane skeleton to stdout and nothing else — no
// file is created, no directory is scaffolded. 'jaira lanes template >
// $(jaira lanes path)/my-lane.md' is the whole workflow; --board does the
// same for the default board file.
func newLanesTemplateCmd() *cobra.Command {
	var board bool
	cmd := &cobra.Command{
		Use:   "template",
		Short: "Print a commented lane skeleton to stdout",
		Args:  noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if board {
				fmt.Fprint(cmd.OutOrStdout(), defaultBoardTemplate)
				return nil
			}
			fmt.Fprint(cmd.OutOrStdout(), lane.Template)
			return nil
		},
	}
	cmd.Flags().BoolVar(&board, "board", false, "print a default board skeleton instead of a lane")
	return cmd
}

func dash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// checklistJSON renders one checklist for machine consumption.
//
// Each item carries the number 'jaira dod' takes, so an agent acting on a gate
// refusal has the argument in hand rather than having to infer it from array
// position. The state is spelled out as a word, and "done" is kept alongside it
// so a consumer can branch on completion without knowing the state vocabulary.
func checklistJSON(items []ticket.DoDItem) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for i, it := range items {
		out = append(out, map[string]any{
			"n":     i + 1,
			"text":  it.Text,
			"state": it.State.String(),
			"done":  it.Checked(),
			"proof": it.Proof,
		})
	}
	return out
}

// nextLaneID is Set.Next as a JSON value: the id, or empty when the ticket has
// nowhere left to go.
func nextLaneID(t *ticket.Ticket, lanes *lane.Set) string {
	if lanes == nil {
		return ""
	}
	if l := lanes.Next(t); l != nil {
		return l.ID
	}
	return ""
}

// unchosenLanesJSON is show --json's unchosen_lanes: never null, so a reader
// can range over it without a nil check.
func unchosenLanesJSON(t *ticket.Ticket, lanes *lane.Set) []map[string]string {
	out := []map[string]string{}
	for _, l := range lanes.UnchosenAhead(t) {
		out = append(out, map[string]string{
			"lane":   l.ID,
			"option": l.RequiresOption,
			"enable": fmt.Sprintf("jaira dod %s --option %s", ticket.Handle(t.ID), ticket.ShellWord(l.RequiresOption)),
		})
	}
	return out
}

// nextLaneIDs is Set.Ahead as a JSON value: next_lane and every lane after it
// on the ticket's path, never null.
func nextLaneIDs(t *ticket.Ticket, lanes *lane.Set) []string {
	ids := []string{}
	if lanes == nil {
		return ids
	}
	for _, l := range lanes.Ahead(t) {
		ids = append(ids, l.ID)
	}
	return ids
}

// backJSON is the last send-back as jaira recorded it, as show --json and
// the --for-lane payload both print it.
func backJSON(t *ticket.Ticket) map[string]any {
	return map[string]any{"from": t.BackFrom, "by": t.BackBy, "count": t.BackCount}
}

func ticketJSON(t *ticket.Ticket, lanes *lane.Set) map[string]any {
	return ticketJSONAs(t, lanes, shownName)
}

// ticketJSONAs is ticketJSON with the people shown by name: 'jaira web' serves
// several boards at once, each with a people list of its own.
func ticketJSONAs(t *ticket.Ticket, lanes *lane.Set, name func(string) string) map[string]any {
	_, known := lanes.Get(t.Status)
	dodComplete, _ := t.DoDComplete()
	planComplete, _ := t.PlanComplete()
	return map[string]any{
		"plan_items":         checklistJSON(t.PlanItems),
		"dod_items":          checklistJSON(t.DoDItems),
		"after_done_items":   checklistJSON(t.AfterDoneItems),
		"plan_complete":      planComplete,
		"dod_complete":       dodComplete,
		"id":                 t.ID,
		"handle":             ticket.Handle(t.ID),
		"title":              t.Title,
		"board":              t.Board,
		"status":             t.Status,
		"status_known":       known,
		"ready":              gate.Ready(t),
		"on-ref-only":        t.ReadOnly,
		"behind-ref":         t.BehindRef,
		"creator":            name(t.Creator),
		"assignee":           name(t.Assignee),
		"executed_by":        t.ExecutedBy,
		"mode":               t.Mode,
		"goal":               t.Goal,
		"context":            t.Context,
		"definition_of_done": t.DoD,
		"blocked_by":         t.BlockedBy,
		"tags":               t.Tags,
		"approved":           append([]string{}, t.Approved...),
		"follows":            t.Follows,
		"parent":             t.Parent,
		"related":            t.Related,
		"blocked_reason":     t.BlockedReason,
		"external":           t.External,
		"commits":            t.Commits,
		"model_tier":         t.ModelTier,
		"question":           t.Question,
		"outcome": map[string]string{
			"what": t.Outcome.What, "why": t.Outcome.Why, "resolves": t.Outcome.Resolves,
		},
		// The review fields were reachable only from the TUI, so an agent asked to
		// hand a reader the review could not read it.
		"review": map[string]string{
			"summary": t.ReviewSummary, "gaps": t.ReviewGaps,
			"verdict": t.ReviewVerdict, "check": t.ReviewCheck,
			// The gaps as they stood beside the verdict, for a verdict a
			// later round left standing (its gaps are the loop lanes' by then).
			"verdict_gaps": t.ReviewVerdictGaps,
		},
		"rejected": rejectionJSON(t.Rejected),
		// Where this goes when the current step is finished, so the route is not
		// re-derived by every caller from the column order and the ticket's
		// Options. Empty when there is nowhere left to go.
		// The round, and the one the verdict was written in (0: unknown),
		// so a reader can tell a verdict from one a later round left standing.
		"round":        ticket.CurrentRound(t),
		"review_round": t.ReviewRound,
		// What sends work back on this ticket — its own rule, else the
		// default — and whether a fix round skips the bug hunt, so the lanes
		// and the bug hunter read one answer instead of each its own guess.
		"blocker_rule":   ticket.BlockerRule(t),
		"stop_after_fix": t.StopAfterFix,
		// The last send-back as jaira recorded it: the lane it came from,
		// "person" or "lane", and how many in a row came from that lane.
		// Empty and 0 until a ticket is first sent back.
		"back":       backJSON(t),
		"next_lane":  nextLaneID(t, lanes),
		"next_lanes": nextLaneIDs(t, lanes),

		// The optional lanes next_lane walks past because this ticket's
		// Options leave them unticked, each with the command that puts it
		// on the path — so a driver chooses a plan step instead of missing it.
		"unchosen_lanes": unchosenLanesJSON(t, lanes),

		"created_at": nonZero(t.CreatedAt),
		"updated_at": nonZero(t.UpdatedAt),
		"updated_by": name(t.UpdatedBy),
	}
}

func nonZero(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return ticket.FormatTime(t)
}

func truncate(s string, n int) string {
	if len([]rune(s)) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

// impliedContextNote says why a lane whose file never mentions context: is
// fresh, in the words both 'jaira lanes' and 'lanes show' print it in.
const impliedContextNote = "no lane on this board declares a valid context:, so the last agentic lane before the first lane a person owns, or before the terminal lane where no person owns one, runs fresh"

// invalidContextNote explains the "!" a lane gets in the CONTEXT column when
// its file sets a value jaira cannot read.
const invalidContextNote = "this lane's context: is neither fresh nor shared, so it runs fresh until the file is fixed; 'jaira validate' fails on it"

// laneContext is the CONTEXT column: the value, with "*" when the board's
// default supplied it rather than the lane's file, and "!" when the file
// says something that is neither value.
func laneContext(l *lane.Lane) string {
	if l.ContextImplied {
		return l.Context + "*"
	}
	if l.ContextInvalid != "" {
		return l.Context + "!"
	}
	return dash(l.Context)
}

// filedAway says where a ticket lives once it has left the board, and nothing
// at all while it is still on it. Printed above the detail so a reader is
// never shown a finished ticket as though it were still in play.
//
// It reads the path LoadAnywhere already returned rather than listing the
// logbook again: the caller has the answer in hand, and asking the
// filesystem twice for one question is how the two answers start to differ.
func filedAway(t *ticket.Ticket, path string) string {
	if t == nil || path == "" {
		return ""
	}
	dir := filepath.Base(filepath.Dir(path))
	switch {
	case strings.Contains(filepath.ToSlash(path), "/"+ticket.ArchiveSubdir+"/"):
		return path
	case strings.Contains(filepath.ToSlash(path), "/"+ticket.LogbookSubdir+"/"+dir+"/"):
		return path
	}
	return ""
}

// linkFields are the fields whose value is another ticket. What is typed at
// the command line is a handle — that is what every other command prints —
// but what has to be stored is the full id, because that is what the other
// end of the link is matched on. Storing the handle wrote a link that looked
// right in the file and resolved to nothing forever after.
var linkFields = map[string]bool{
	ticket.FieldBlockedBy: true,
	ticket.FieldParent:    true,
	ticket.FieldRelated:   true,
	ticket.FieldFollows:   true,
}

// resolveRef turns a handle, a prefix, or a full id into the full id of a
// ticket that exists — on the board, on a ref, or filed away. A reference
// that resolves to nothing is refused rather than written: a dead link is
// worse than no link, because it looks like a trail exists.
// resolveBlocker is resolveRef for a blocked-by entry, which may also be a
// pull request: pr#12, any case, is written as pr#12 and waits for that pull
// request's merge. A malformed one is refused rather than looked up as a
// ticket, so "pr#12a" says what is wrong with it instead of "no such ticket".
func resolveBlocker(s *ticket.Store, ref string) (string, error) {
	n, isPR, err := ticket.ParsePRRef(ref)
	if isPR {
		if err != nil {
			return "", fail(ExitValidation, "bad_pr_ref", "%v", err)
		}
		return ticket.FormatPRRef(n), nil
	}
	return resolveRef(s, ref)
}

func resolveRef(s *ticket.Store, ref string) (string, error) {
	t, _, err := s.LoadAnywhere(ref)
	if err != nil {
		return "", fail(ExitValidation, "no_such_ticket",
			"%q does not name a ticket here, so the link would point at nothing", ref)
	}
	return t.ID, nil
}

// rejectionLine is a rejection on one line — "wontfix: why (by, date)" — the
// way show and the archive listing print it.
func rejectionLine(r ticket.Rejection) string {
	line := r.Kind
	if r.DuplicateOf != "" {
		line += " of " + ticket.Handle(r.DuplicateOf)
	}
	line += ": " + r.Why
	var who []string
	if r.By != "" {
		who = append(who, r.By)
	}
	if !r.At.IsZero() {
		who = append(who, r.At.Format("2006-01-02"))
	}
	if len(who) > 0 {
		line += " (" + strings.Join(who, ", ") + ")"
	}
	return line
}

// rejectionJSON is the rejection for --json; every key is empty on a ticket
// nobody rejected, as the outcome's are on a ticket nobody finished.
func rejectionJSON(r ticket.Rejection) map[string]string {
	at := ""
	if !r.At.IsZero() {
		at = r.At.UTC().Format(time.RFC3339)
	}
	return map[string]string{"kind": r.Kind, "why": r.Why, "by": r.By, "at": at, "duplicate_of": r.DuplicateOf}
}

// keepVerdictGaps copies review-gaps beside the verdict while both belong to
// the verdict's round: written in either order, in one call or two, the copy
// is the review's own findings. From the next round on a loop lane rewrites
// review-gaps and the copy stays as the review left it.
func keepVerdictGaps(t *ticket.Ticket) error {
	d := t.Doc()
	verdict, _, _ := d.Scalar(ticket.FieldReviewVerdict)
	round, _, _ := d.Scalar(ticket.FieldReviewRound)
	if strings.TrimSpace(verdict) == "" || strings.TrimSpace(round) != strconv.Itoa(ticket.CurrentRound(t)) {
		return nil
	}
	gaps, _, _ := d.Scalar(ticket.FieldReviewGaps)
	return d.SetScalar(ticket.FieldReviewVerdictGaps, gaps)
}
