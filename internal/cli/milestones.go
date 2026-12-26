package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
)

// milestoneLockName keys the store lock a milestone file is written under; the
// name lives in core/milestone, where the shared write path takes it, and the
// commands that still lock by hand (logbook, restore, fetch) read it from there.
const milestoneLockName = milestone.LockName

// milestoneIndex is the one place a milestone index is built for the CLI, so
// the board's filter and 'jaira list --milestone' cannot disagree about what
// belonging to a milestone means. The TUI builds the same index from the same
// call in its reload.
//
// A board with no milestones is the common case and costs one failed readdir,
// which is why this is called on the list path without a flag guarding it.
func milestoneIndex(root string) (milestone.Index, error) {
	all, err := milestone.LoadAll(root)
	if err != nil {
		return nil, err
	}
	return milestone.Build(all), nil
}

func newMilestoneCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "milestone",
		Short: "Group tickets into a round of work",
		Long: `A milestone is the set of tickets that belong to one round of work, kept in its
own file under ` + "`.jaira/milestones/<name>-<ID>.md`" + `. The six characters after
the last dash are its ID, which stays when the name changes: the ref it travels
on is named after the ID, and every command takes a milestone as its name, its
ID or ` + "`<name>-<ID>`" + ` — a name two milestones carry is refused (exit 3) with
both forms to run it again with.

It is a file rather than a field on each ticket because of what happens at the
end of a round: the work that did not finish has to appear in the next one, and
a per-ticket marker means touching every ticket one at a time. Here you open
the next milestone's file and move the unfinished lines into it — one edit
instead of twenty.

The file is hand-editable and reads in a diff, like a ticket. The file name IS
the milestone's name — ` + "`jaira milestone rename <old> <new>`" + ` renames it, since
renaming the file by hand leaves its ref behind and the next fetch writes the
old file back; the frontmatter carries its colour and when it was created, and
below it one ticket id per line. jaira keeps every other line exactly as it
found it, so comments, blank lines and an order you chose all survive.

Each milestone is given a random free colour, which its cards then show as a
bar down their RIGHT edge — the left edge belongs to the tags. On the board, M
opens the picker and narrows everything to the milestones ticked in it.

A milestone leaves the board only when somebody says so: ` + "`jaira logbook <name>`" + `
files it once all its tickets are finished, and ` + "`jaira restore <file>`" + ` — the
file name the logbook shows — brings it back. Emptying one with ` + "`rm`" + ` leaves it standing.

Two milestones that share a name are warned about on stderr by every milestone
command (--json: milestones_twins), with the rename that ends it. Nothing is
refused for it, but a command given the bare name exits 3.`,
		// ls says it in its own report, where --json has a field to put it in.
		PersistentPostRun: func(cmd *cobra.Command, _ []string) {
			if cmd.Name() != "ls" && openedStore != nil {
				reportTwins(openedStore.Root)
			}
		},
	}
	cmd.AddCommand(
		newMilestoneCreateCmd(),
		newMilestoneAddCmd(),
		newMilestoneRmCmd(),
		newMilestoneSetCmd(),
		newMilestoneRenameCmd(),
		newMilestoneLsCmd(),
		newMilestoneAssignCmd(),
	)
	return cmd
}

func newMilestoneCreateCmd() *cobra.Command {
	var colour int
	var goal, after string
	cmd := &cobra.Command{
		Use:   "create <name> [id...]",
		Short: "Start a milestone, optionally with its first tickets",
		Long: `Creates ` + "`.jaira/milestones/<name>-<ID>.md`" + `, with a random ID that no milestone on
this disk or ref in this clone has, and puts any tickets named after the name
into it.

The colour is picked for you, at random from the colours no other milestone on
this board is using: concurrent milestones are never many, so a clash once the
palette is spent is survivable, and nobody should have to choose one. --color
<1-255> overrides it; 0 is not black here but "no colour", and would paint no
cell on any card.

A name a milestone on the board has is refused (exit 3). A filed milestone, or
one a teammate made that no ` + "`jaira fetch`" + ` has written here yet, does not hold its
name: the ID tells them apart, and two with one name show as <name>-<ID>.

Names are lowercase kebab, the same rule tags follow — the name is part of the
file name, so it has to be safe in a path. "Round One" is filed as "round-one"
and you are told so.

--goal <text> says in one line what the milestone is for, and --after <a,b>
puts it on the Milestone Roadmap (L on the board) under those milestones; the first one
decides its swimlane. --after "" makes it the top of a swimlane of its own.
Without --after the milestone stays off the roadmap. A predecessor has to be
a milestone on this board, and the arrows may not form a loop.`,
		Args: minArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			if err := migrateMilestones(s); err != nil {
				return err
			}
			name, changed, err := milestone.NormalizeName(args[0])
			if err != nil {
				return fail(ExitUsage, "bad_milestone", "%v", err)
			}
			ids, err := resolveAll(s, args[1:])
			if err != nil {
				return err
			}
			var preds []string
			if cmd.Flags().Changed("after") {
				if preds, err = parseMilestoneNames(after); err != nil {
					return err
				}
			}

			ms, err := milestone.Create(s.Root, s, refs, func(existing []*milestone.Milestone) (*milestone.Milestone, error) {
				var ee *milestone.ExistsError
				switch err := milestone.CheckFree(s.Root, name); {
				case errors.As(err, &ee):
					// A name two milestones carry is refused by 'add' as ambiguous, so
					// the hint spells the <name>-<ID> forms it accepts.
					labels := milestone.Labels(existing)
					var forms []string
					for _, m := range existing {
						if m.Name == name {
							forms = append(forms, labels[m.ID])
						}
					}
					target := strings.Join(forms, "|")
					if len(forms) > 1 {
						target = "<" + target + ">"
					}
					return nil, fail(ExitValidation, "milestone_exists",
						"milestone %q already exists at %s — 'jaira milestone add %s <id>' puts tickets in it",
						name, filepath.Join(milestone.Dir(s.Root), ee.File), target)
				case err != nil:
					return nil, err
				}
				c := colour
				if !cmd.Flags().Changed("color") {
					c = milestone.AssignColour(existing, name)
				} else if !tag.ValidColour(c) || c == 0 {
					// 0 is not black here, it is "no colour": a milestone given it
					// would paint nothing on any card, which is not a thing to be
					// asked for by hand.
					return nil, fail(ExitUsage, "bad_color", "--color takes an ANSI-256 value, 1-255; got %d", c)
				}
				ms := milestone.New(name, c, time.Now())
				for _, id := range ids {
					ms.Add(id)
				}
				if goal != "" {
					ms.SetGoal(goal)
				}
				if cmd.Flags().Changed("after") {
					ids, err := resolvePredecessors(existing, ms.ID, preds)
					if err != nil {
						return nil, err
					}
					ms.SetAfter(ids)
				}
				return ms, nil
			})
			if err := warnIfRecordOnly(err); err != nil {
				return err
			}

			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, milestoneJSON(ms, s.Root, nil))
			}
			if changed {
				fmt.Fprintf(w, "Filed %q as %q.\n", args[0], name)
			}
			fmt.Fprintf(w, "Milestone %q created with %d ticket(s): %s\n",
				name, len(ms.Members()), ms.Path(s.Root))
			if !cmd.Flags().Changed("after") {
				fmt.Fprintf(w, "It is in the milestone picker (M), not on the roadmap (L): 'jaira milestone set %s --after <a,b>' puts it there; the first milestone has nothing to follow, so '--after \"\"' makes it a swimlane of its own.\n", name)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&colour, "color", -1, "ANSI-256 colour (1-255; 0 paints no cell) instead of a random free one")
	cmd.Flags().StringVar(&goal, "goal", "", "one line saying what the milestone is for")
	cmd.Flags().StringVar(&after, "after", "", "comma-separated milestones this one follows, placing it on the Milestone Roadmap; \"\" makes it a swimlane top")
	return cmd
}

func newMilestoneAddCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "add <name> <id>...",
		Short: "Put tickets into a milestone",
		Long: `Adds one line per ticket to the milestone's file.

Every id given is added in one write, which is the whole point: grouping twenty
tickets is one edit of one file, not twenty edits of twenty ticket files each
travelling on its own ref.

A ticket already in the milestone is left where it is rather than moved to the
end — re-adding must not reorder a list somebody arranged by hand.`,
		Args: minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return editMembers(cmd, args, true)
		},
	}
}

func newMilestoneRmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <name> <id>...",
		Short: "Take tickets out of a milestone",
		Long: `Removes one line per ticket from the milestone's file, in one write, leaving
every other line exactly where it was. A line whose ticket no longer exists
goes the same way, named by its id or handle — also when another ticket
carries the same handle — and the output says the ticket was missing. A
ticket file that is there but cannot be read is not missing: rm names the read
error and leaves its line.

The milestone itself stays standing, even when its last ticket leaves. A
milestone goes away on command and never on its own — an empty one is still a
plan, and a milestone that deleted itself when emptied would take a freshly
created one with it the moment you changed your mind about its first ticket.

` + "`jaira logbook <name>`" + ` is the command that takes a milestone off the board,
and ` + "`jaira restore <file>`" + ` brings it back.`,
		Args: minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return editMembers(cmd, args, false)
		},
	}
}

func newMilestoneSetCmd() *cobra.Command {
	var goal, after string
	var noRoadmap bool
	cmd := &cobra.Command{
		Use:   "set <name> [--goal <text>] [--after <a,b>] [--no-roadmap]",
		Short: "Change a milestone's goal or its place on the Milestone Roadmap",
		Long: `Rewrites the ` + "`goal:`" + ` and ` + "`after:`" + ` lines of the milestone's file and nothing else.

--goal <text> sets the one-line goal; --goal "" removes it.
--after <a,b> places the milestone on the Milestone Roadmap (L on the board) under those
milestones. The first one decides its swimlane, every further one is an extra
arrow. --after "" makes it the top of a swimlane of its own.
--no-roadmap takes it off the roadmap again; its tickets stay where they are,
and what came after it now comes after what came before it, as x on the
roadmap does.

At least one flag is needed, and --after and --no-roadmap exclude each other. A
predecessor has to be a milestone on this board (exit 5 otherwise), and an
arrow that would close a loop is refused (exit 3) with the loop named. A
filed milestone is refused like everywhere else.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			setGoal, setAfter := cmd.Flags().Changed("goal"), cmd.Flags().Changed("after")
			if !setGoal && !setAfter && !noRoadmap {
				return fail(ExitUsage, "usage", "milestone set needs at least one of --goal, --after, --no-roadmap")
			}
			if setAfter && noRoadmap {
				return fail(ExitUsage, "usage", "--after places the milestone on the roadmap and --no-roadmap takes it off; give one")
			}
			s, err := openStore()
			if err != nil {
				return err
			}
			if err := migrateMilestones(s); err != nil {
				return err
			}
			name, err := milestoneKey(args[0])
			if err != nil {
				return err
			}
			var preds []string
			if setAfter {
				if preds, err = parseMilestoneNames(after); err != nil {
					return err
				}
			}

			var before []byte
			ms, err := milestone.Edit(s.Root, s, refs, name, func(ms *milestone.Milestone) error {
				before = ms.Bytes()
				if setAfter {
					all, err := milestone.LoadAll(s.Root)
					if err != nil {
						return err
					}
					ids, err := resolvePredecessors(all, ms.ID, preds)
					if err != nil {
						return err
					}
					ms.SetAfter(ids)
				}
				if noRoadmap {
					ms.Unplace()
				}
				if setGoal {
					ms.SetGoal(goal)
				}
				return nil
			})
			if err := editRefusal(s, name, err, ", and then it can be changed again"); err != nil {
				return err
			}

			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, milestoneJSON(ms, s.Root, nil))
			}
			label := milestoneLabel(s.Root, ms)
			if string(before) == string(ms.Bytes()) {
				fmt.Fprintf(w, "Nothing to do: milestone %q is already as asked.\n", label)
				return nil
			}
			fmt.Fprintf(w, "Milestone %q updated: %s\n", label, ms.Path(s.Root))
			return nil
		},
	}
	cmd.Flags().StringVar(&goal, "goal", "", "one line saying what the milestone is for (\"\" removes it)")
	cmd.Flags().StringVar(&after, "after", "", "comma-separated milestones this one follows; \"\" makes it a swimlane top")
	cmd.Flags().BoolVar(&noRoadmap, "no-roadmap", false, "take the milestone off the Milestone Roadmap")
	return cmd
}

func newMilestoneRenameCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rename <old> <new>",
		Short: "Give a milestone a new name",
		Long: `Changes the name of a milestone and nothing else: the file becomes
` + "`.jaira/milestones/<new>-<ID>.md`" + ` on the same ref, so it is one write, and the ID,
the tickets, the goal, the colour, the place on the Milestone Roadmap and the
` + "`after:`" + ` lines of the milestones that follow it (they name the ID) all stay as
they were. A clone that has the milestone gets the file under its new name on its
next ` + "`jaira fetch`" + `.

<old> is the milestone's name, ID or <name>-<ID>. The new name follows the rules
of ` + "`create`" + `: lowercase kebab, and you are told when it was changed. A name a
milestone on the board has is refused (exit 3); an old name that is not on the
board exits 5, or 3 when it was filed.`,
		Args: exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			if err := migrateMilestones(s); err != nil {
				return err
			}
			from, err := milestoneKey(args[0])
			if err != nil {
				return err
			}
			to, changed, err := milestone.NormalizeName(args[1])
			if err != nil {
				return fail(ExitUsage, "bad_milestone", "%v", err)
			}

			fromName, fromLabel := from, from
			if old, lerr := milestone.Load(s.Root, from); lerr == nil {
				fromName, fromLabel = old.Name, milestoneLabel(s.Root, old)
			}
			ms, err := milestone.Rename(s.Root, s, refs, from, to)
			var ee *milestone.ExistsError
			if errors.As(err, &ee) {
				return fail(ExitValidation, "milestone_exists",
					"milestone %q already exists at %s — a rename needs a name no milestone on the board has", to, filepath.Join(milestone.Dir(s.Root), ee.File))
			}
			if err := editRefusal(s, from, err, ", and then it can be renamed"); err != nil {
				return err
			}

			w := cmd.OutOrStdout()
			if g.jsonOut {
				out := milestoneJSON(ms, s.Root, nil)
				out["renamed_from"] = fromName
				return emit(w, out)
			}
			if to == fromName {
				fmt.Fprintf(w, "Nothing to do: milestone %q already has that name.\n", fromName)
				return nil
			}
			if changed {
				fmt.Fprintf(w, "Filed %q as %q.\n", args[1], to)
			}
			fmt.Fprintf(w, "Milestone %q renamed to %q: %s\n", fromLabel, to, ms.Path(s.Root))
			return nil
		},
	}
}

// parseMilestoneNames is milestone.ParseNames with the CLI's exit code. The
// empty string is the empty list, which --after reads as "a swimlane of its
// own".
func parseMilestoneNames(raw string) ([]string, error) {
	names, err := milestone.ParseNames(raw)
	if err != nil {
		return nil, fail(ExitUsage, "bad_milestone", "%v", err)
	}
	return names, nil
}

// resolvePredecessors reads what --after was given as IDs and checks them
// against the board, with the CLI's exit codes: an unknown predecessor is not
// found (5), a name two milestones carry or an arrow that closes a loop is a
// validation error (3).
func resolvePredecessors(all []*milestone.Milestone, id string, preds []string) ([]string, error) {
	ids, err := milestone.ResolveRefs(all, id, preds)
	var amb *milestone.AmbiguousError
	if errors.As(err, &amb) {
		return nil, fail(ExitValidation, "milestone_ambiguous", "%v", amb)
	}
	var pe *milestone.PredecessorError
	if !errors.As(err, &pe) {
		return ids, err
	}
	if pe.Cycle != nil {
		return nil, fail(ExitValidation, "milestone_cycle", "%v", pe)
	}
	return nil, fail(ExitNotFound, "no_such_milestone",
		"%v — 'jaira milestone ls' lists them, 'jaira milestone create %s' starts it", pe, pe.Pred)
}

// editMembers is add and rm, which differ only in which way the lines move.
// One implementation because the locking, the resolving and the reporting are
// the whole of both.
func editMembers(cmd *cobra.Command, args []string, add bool) error {
	s, err := openStore()
	if err != nil {
		return err
	}
	if err := migrateMilestones(s); err != nil {
		return err
	}
	name, err := milestoneKey(args[0])
	if err != nil {
		return err
	}
	// add refuses a name that is no ticket: the line would point at nothing.
	// rm is the way such a line goes again, so there a name that is no ticket
	// is matched against the milestone's own lines instead. A ticket that is
	// there but cannot be read is not gone: rm names the read error.
	var ids []string
	type rmName struct{ arg, id string } // id empty: no ticket answers to arg
	var names []rmName
	for _, a := range args[1:] {
		if add {
			id, err := resolveRef(s, a)
			if err != nil {
				return err
			}
			ids = append(ids, id)
			continue
		}
		t, _, err := s.LoadAnywhere(a)
		switch {
		case err == nil:
			names = append(names, rmName{a, t.ID})
		case errors.Is(err, ticket.ErrNotFound) || errors.Is(err, ticket.ErrAmbiguous):
			names = append(names, rmName{a, ""})
		default:
			return unreadableTicket(a, err)
		}
	}

	var touched, missing []string
	ms, err := milestone.Edit(s.Root, s, refs, name, func(ms *milestone.Milestone) error {
		for _, n := range names {
			// A name whose ticket is no line here may still be the handle of a
			// line whose own ticket is gone: that line is what rm was asked for.
			if n.id != "" && ms.Has(n.id) {
				ids = append(ids, n.id)
				continue
			}
			id, ok := memberNamed(ms, n.arg)
			if !ok {
				if n.id != "" {
					ids = append(ids, n.id) // a ticket, just not in here
					continue
				}
				return fail(ExitValidation, "no_such_ticket",
					"%q names no ticket here and no single line of milestone %q", n.arg, ms.Name)
			}
			gone, err := ticketGone(s, id)
			if err != nil {
				return unreadableTicket(ticket.Handle(id), err)
			}
			ids = append(ids, id)
			if gone && !slices.Contains(missing, id) {
				missing = append(missing, id)
			}
		}
		for _, id := range ids {
			changed := false
			if add {
				changed = ms.Add(id)
			} else {
				changed = ms.Remove(id)
			}
			if changed {
				touched = append(touched, id)
			}
		}
		return nil
	})
	if err := editRefusal(s, name, err, ", and then tickets can go in and out of it again"); err != nil {
		return err
	}

	w := cmd.OutOrStdout()
	if g.jsonOut {
		out := milestoneJSON(ms, s.Root, nil)
		out["changed"] = strOrEmpty(touched)
		if len(missing) > 0 {
			out["missing"] = missing
		}
		return emit(w, out)
	}
	label := milestoneLabel(s.Root, ms)
	verb := "added to"
	if !add {
		verb = "removed from"
	}
	if len(touched) == 0 {
		fmt.Fprintf(w, "Nothing to do: milestone %q is already as asked.\n", label)
		return nil
	}
	for _, id := range touched {
		note := ""
		if slices.Contains(missing, id) {
			note = " (its ticket is missing: no file, no ref, not filed)"
		}
		fmt.Fprintf(w, "%s %s %q%s\n", ticket.Handle(id), verb, label, note)
	}
	fmt.Fprintf(w, "%s now holds %d ticket(s).\n", label, len(ms.Members()))
	return nil
}

func newMilestoneAssignCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "assign <name> <person>",
		Short: "Assign every open ticket of a milestone to a person",
		Long: `Sets the assignee of every open ticket in the milestone to the person, in one
command: the same write as 'jaira set <id> assignee=<person>', once per ticket.

A done ticket is left alone, and one already assigned to that person is not
written again. A ticket on its ref and not on this disk stops the command before
anything is written: pull it first.

The person's next 'jaira fetch' brings all of these assignments at once, so
'jaira inbox' shows them as one row for the milestone.`,
		Args: exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			if err := migrateMilestones(s); err != nil {
				return err
			}
			name, err := milestoneKey(args[0])
			if err != nil {
				return err
			}
			ms, err := milestone.Load(s.Root, name)
			var amb *milestone.AmbiguousError
			if errors.As(err, &amb) {
				return refuseAmbiguous(amb)
			}
			if err != nil {
				return err
			}
			who := peopleList().Canonical(args[1])

			var open []*ticket.Ticket
			boards := map[string]*lane.Set{}
			for _, id := range ms.Members() {
				t, err := s.Load(id)
				if errors.Is(err, ticket.ErrNotFound) {
					continue
				}
				if err != nil {
					return err
				}
				lanes, ok := boards[t.Board]
				if !ok {
					if lanes, err = boardLanes(s, t.Board); err != nil {
						return err
					}
					boards[t.Board] = lanes
				}
				if term := lanes.Terminal(); term != nil && t.Status == term.ID {
					continue
				}
				if t.ReadOnly {
					return fail(ExitValidation, "on_ref_only",
						"%s is on its ref and not on your disk; pull it first, nothing was assigned", ticket.Handle(t.ID))
				}
				if peopleList().Same(t.Assignee, who) {
					continue
				}
				open = append(open, t)
			}

			for _, t := range open {
				if _, err := s.Mutate(t.ID, func(tk *ticket.Ticket) error {
					return tk.Doc().SetScalar(ticket.FieldAssignee, who)
				}); err != nil {
					return err
				}
			}

			label := milestoneLabel(s.Root, ms)
			w := cmd.OutOrStdout()
			if g.jsonOut {
				handles := make([]string, 0, len(open))
				for _, t := range open {
					handles = append(handles, ticket.Handle(t.ID))
				}
				return emit(w, map[string]any{"milestone": label, "assignee": who, "changed": strOrEmpty(handles)})
			}
			if len(open) == 0 {
				fmt.Fprintf(w, "Nothing to do: no open ticket in %s is left for %s.\n", label, who)
				return nil
			}
			fmt.Fprintf(w, "Assigned %d ticket(s) in %s to %s.\n", len(open), label, who)
			for _, t := range open {
				fmt.Fprintf(w, "%s assigned to %s\n", ticket.Handle(t.ID), who)
			}
			return nil
		},
	}
}

func newMilestoneLsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ls",
		Short: "List this board's milestones",
		Long: `Lists every milestone on the board with its colour and how many tickets it
holds.

Read it before creating one, for the same reason 'jaira tags' is read before
tagging: "q4" and "quarter-four" on one board are two names for one round of
work and each filters to half of it.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			all, err := milestone.LoadAll(s.Root)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				arr := make([]map[string]any, 0, len(all))
				for _, ms := range all {
					arr = append(arr, milestoneJSON(ms, s.Root, all))
				}
				return emit(w, map[string]any{
					"milestones": arr, "count": len(arr), "dir": milestone.Dir(s.Root),
					"milestones_twins": twinsJSON(milestone.Twins(all)),
				})
			}
			if len(all) == 0 {
				fmt.Fprintf(w, "No milestones on this board yet. 'jaira milestone create <name>' starts one.\n")
				return nil
			}
			colours := colourable(w)
			labels := milestone.Labels(all)
			fmt.Fprintln(w)
			for _, ms := range all {
				known := ms.HasColour()
				value := "  -"
				if known {
					value = fmt.Sprintf("%3d", ms.Colour)
				}
				goal := ""
				if ms.Goal != "" {
					goal = "  " + truncate(ms.Goal, 50)
				}
				fmt.Fprintf(w, "  %s %-24s %s  %3d ticket(s)%s\n",
					swatch(ms.Colour, known, colours), labels[ms.ID], value, len(ms.Members()), goal)
			}
			fmt.Fprintf(w, "\nFiles: %s\n", milestone.Dir(s.Root))
			printTwins(milestone.Twins(all))
			return nil
		},
	}
}

// These are the refusals a filed milestone raises, each written in one place.
// Which one a reader gets depends on the state they are in and not on the
// command they typed: create, add/rm and logbook all stand in front of the
// same milestone and owe the reader the same facts. The last clause is what
// differs, so the caller passes it: it says what THIS command would have done
// instead.
//
// Written once because they were written four times, and a refusal that drifts
// between doors teaches the reader that the doors are different problems.
// Modelled on refusePull (pull.go) — the refusal is a validation error, so a
// script sees exit 3 and a reason it can branch on.
//
// The split that matters is WHERE THE WAY BACK RUNS. refuseFiledElsewhere is
// for a filing that happened in another tree — the copy 'jaira restore' needs
// is over there, whether the mark reached us as a marked file or as a marked
// ref — and refuseFiledInLogbook is the one case where the copy is here.
// Naming the wrong one sends the reader to a restore that answers "not in the
// archive".
//
// `carries` names the thing that holds the mark, in the reader's terms.
func refuseFiledElsewhere(name, file, carries, instead string) error {
	return fail(ExitValidation, "milestone_filed",
		"milestone %q has been filed: %s is marked %q, which is what keeps it off the board — 'jaira restore %s' in the tree that filed it puts it back, and %s",
		name, carries, milestone.StatusFiled, file, instead)
}

// refuseFiledOnDisk: the file is lying here and carries the mark, which is
// what a fetch of somebody else's filing leaves behind.
func refuseFiledOnDisk(root, name, file, instead string) error {
	return refuseFiledElsewhere(name, file, "its file at "+filepath.Join(milestone.Dir(root), file), instead)
}

// refuseFiledInLogbook is the other state: the file is not on disk any more
// because this very tree filed it, so the way back runs here. `where` is the
// logbook folder the copy lies in, and `then` is the caller's closing clause,
// punctuation included — it follows the colour with no separator of its own.
func refuseFiledInLogbook(name, file, where, then string) error {
	return fail(ExitValidation, "milestone_filed",
		"milestone %q has been filed into the logbook (%s) — 'jaira restore %s' brings it back with its ticket list and its colour%s",
		name, where, file, then)
}

// refuseIfFiled is the door itself: it asks whether the name is filed in this
// tree's logbook and hands back the refusal that owes the reader, or nil when
// it is not and the caller may carry on. Every door into a filed milestone —
// add/rm/set/rename and 'jaira logbook <name>' — stands in front of the same
// state and differs only in its closing clause, so each one passes the clause
// and is a single `if err := ...; err != nil`.
//
// `inLogbook` is the caller's closing clause, punctuation included, exactly as
// refuseFiledInLogbook takes it.
//
// Only the logbook is asked. A milestone filed in another tree reaches this
// one as a marked file or not at all, and the marked file is answered by
// refuseFiledOnDisk; a name that is filed holds nothing against a new
// milestone, which is told from it by its ID.
func refuseIfFiled(s *ticket.Store, name, inLogbook string) error {
	if where, file, ok := s.FiledMilestone(milestone.FileNamed(name)); ok {
		return refuseFiledInLogbook(name, file, where, inLogbook)
	}
	return nil
}

// recordMilestone queues the file for its ref for the commands that write a
// milestone themselves (logbook, restore, fetch); create, add and rm go through
// milestone.Create and milestone.Edit, which record it. Best effort, see
// warnIfRecordOnly.
func recordMilestone(ms *milestone.Milestone) error {
	return refs.RecordMilestone(ms.ID, ms.FileName(), ms.Bytes())
}

// migrateHeld moves milestone files written before IDs existed to their ID
// names, for a command that already holds the milestone lock and writes a
// milestone outside milestone.Edit and milestone.Create (logbook, restore; a
// fetch moves them in refs.FetchMilestones). It returns what moved.
func migrateHeld(s *ticket.Store) ([]string, error) {
	// First the files that fell behind their refs, as milestone.Edit does:
	// logbook's gate and restore's write read the file next.
	if err := refs.CatchUpMilestones(s.Root); err != nil {
		return nil, err
	}
	// One ID in two files is a person's to sort out, not a file for logbook
	// or restore to pick (8TT890). It refuses after the catch-up, which
	// clears a stale copy beside a renamed file itself, and before Migrate,
	// which could move an old-format file a refused restore has to put back.
	// Migrate makes no pair: it only removes an old file whose ID file is there.
	if err := milestone.CheckTwinFiles(s.Root); err != nil {
		return nil, err
	}
	res, err := milestone.Migrate(s.Root, refs)
	err = warnIfRecordOnly(err)
	reportConflicts(res.Conflicts)
	return res.Moved, err
}

// reportConflicts tells, on stderr in the shape the caller asked for, the edits
// an older build made that this side's did not take.
func reportConflicts(conflicts []milestone.Conflict) {
	for _, c := range conflicts {
		warnRef(map[string]any{"milestones_conflicts": []milestone.Conflict{c}}, "jaira: %s", c)
	}
}

// migrateMilestones is migrateHeld for a command that does not hold the lock
// yet: the first milestone command that writes, after an upgrade, moves every
// old file, and says so ('jaira milestone ls' moves nothing).
func migrateMilestones(s *ticket.Store) error {
	// The write that moves old files fetches first, so an edit an older build
	// sent to the old name ref reaches the file before it is moved and the ID
	// ref is born with it. No network means no fetch, and the move goes ahead:
	// the base it records lets the next fetch adopt that edit.
	if milestone.Pending(s.Root) && refs.FetchRefs() {
		res, err := fetchMilestones(s)
		reportMigrated(res.Moved)
		reportConflicts(res.Conflicts)
		return err
	}
	unlock, err := s.Lock(milestoneLockName)
	if err != nil {
		return err
	}
	defer unlock()
	moved, err := migrateHeld(s)
	reportMigrated(moved)
	return err
}

// twinsJSON is the twins as --json gives them: the name, the labels that tell
// its milestones apart, and the command that renames one.
func twinsJSON(twins []milestone.Twin) []map[string]any {
	out := make([]map[string]any, 0, len(twins))
	for _, t := range twins {
		out = append(out, map[string]any{"name": t.Name, "labels": t.Labels, "rename": t.RenameCommand()})
	}
	return out
}

// printTwins is the warning for each name two milestones share, on stderr.
func printTwins(twins []milestone.Twin) {
	for _, t := range twins {
		fmt.Fprintf(os.Stderr, "jaira: warning: %d milestones are named %q: %s - rename one: %s\n",
			len(t.Labels), t.Name, strings.Join(t.Labels, ", "), t.RenameCommand())
	}
}

// reportTwins is the warning a command that has no JSON field of its own
// gives, on stderr in the shape the caller asked for.
func reportTwins(root string) {
	all, err := milestone.LoadAll(root)
	if err != nil {
		return
	}
	twins := milestone.Twins(all)
	if g.jsonOut {
		for _, j := range twinsJSON(twins) {
			warnRef(map[string]any{"milestones_twins": []map[string]any{j}}, "")
		}
		return
	}
	printTwins(twins)
}

// reportMigrated tells what a migration moved. On stderr, in the shape the
// caller asked for, like every other warning a write carries.
func reportMigrated(moved []string) {
	if len(moved) == 0 {
		return
	}
	warnRef(map[string]any{"milestones_migrated": moved},
		"jaira: moved %d milestone file(s) to ID names: %s", len(moved), strings.Join(moved, ", "))
}

// warnIfRecordOnly turns the one failure the write path reports beside a
// successful save — the ref could not be queued — into the warning it has
// always been, and passes every other error on. Best effort, and deliberately:
// a board with no repository or no remote is a supported way to use jaira, and
// refusing to group tickets because there is nowhere to send the grouping would
// break the local case to serve the shared one. The queue is never pushed
// here: the write path must not wait for a network.
func warnIfRecordOnly(err error) error {
	var re *milestone.RecordError
	if !errors.As(err, &re) {
		return err
	}
	warnRef(map[string]any{"milestone": re.Name, "error": re.Err.Error()},
		"jaira: warning: %s", re.Warning())
	return nil
}

// editRefusal words what milestone.Edit refused for a command that changes a
// milestone, and downgrades a ref that could not be queued to its warning.
// inLogbook is the command's closing clause for a name no file carries, as
// refuseIfFiled takes it.
func editRefusal(s *ticket.Store, name string, err error, inLogbook string) error {
	var fe *milestone.FiledError
	var amb *milestone.AmbiguousError
	switch err := warnIfRecordOnly(err); {
	case err == nil:
		return nil
	case errors.As(err, &amb):
		return refuseAmbiguous(amb)
	case errors.As(err, &fe):
		// The second door into a filed milestone's file, after logbook.
		// The write would not lose the mark, but it does not stay local
		// either: the ref write would put it on the ref, so every clone
		// that fetches sees a milestone the filer took off the board
		// being edited. Refuse it the way logbook does.
		return refuseFiledOnDisk(s.Root, fe.Name, fe.File,
			"editing it here instead would push the change onto its ref for everyone who fetches")
	case errors.Is(err, os.ErrNotExist):
		// Filed in this very tree: the file moved to the logbook, so Load
		// answers the same ErrNotExist a name nobody ever used answers
		// with. Saying "create it" here would start a second
		// milestone under the name when the reader means the filed one,
		// so point at restore first.
		if err := refuseIfFiled(s, name, inLogbook); err != nil {
			return err
		}
		return fail(ExitNotFound, "no_such_milestone",
			"no milestone %q on this board — 'jaira milestone ls' lists them, 'jaira milestone create %s' starts it",
			name, name)
	default:
		return err
	}
}

// ticketGone says whether the ticket behind a milestone line is gone: no
// file, no ref, not filed. A ticket file that is there but cannot be read is
// not gone; its read error comes back instead. The board's index skips a file
// whose frontmatter does not parse, so such a file is found by its name, which
// starts with the id.
func ticketGone(s *ticket.Store, id string) (bool, error) {
	_, _, err := s.LoadAnywhere(id)
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, ticket.ErrNotFound) {
		return false, err
	}
	paths, err := s.Paths()
	if err != nil {
		return false, err
	}
	for _, p := range paths {
		if !strings.HasPrefix(filepath.Base(p), id) {
			continue
		}
		if _, err := ticket.LoadHeader(p); err != nil {
			return false, fmt.Errorf("%s: %w", filepath.Base(p), err)
		}
		return false, fmt.Errorf("%s declares no ticket id jaira can read", filepath.Base(p))
	}
	return true, nil
}

// unreadableTicket refuses rm for a name whose ticket file is there but
// cannot be read: taking its line out as "missing" would say something untrue.
func unreadableTicket(name string, err error) error {
	return fail(ExitValidation, "unreadable_ticket",
		"%q names a ticket jaira cannot read (%v) — fix the file, then run rm again", name, err)
}

// memberNamed finds the one line of ms that ref names, by full id or by
// handle, in any case. It is how rm reaches a line whose ticket is gone: the
// name finds no ticket, or finds another ticket with the same handle that is
// no line of ms.
func memberNamed(ms *milestone.Milestone, ref string) (string, bool) {
	found := ""
	for _, id := range ms.Members() {
		if strings.EqualFold(id, ref) || strings.EqualFold(ticket.Handle(id), ref) {
			if found != "" && found != id {
				return "", false
			}
			found = id
		}
	}
	return found, found != ""
}

// resolveAll turns handles, prefixes and full ids into full ids, refusing the
// whole call if one of them names nothing. A milestone line pointing at no
// ticket is a dead line that looks like a plan.
func resolveAll(s *ticket.Store, args []string) ([]string, error) {
	var out []string
	for _, a := range args {
		id, err := resolveRef(s, a)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// milestoneJSON is one milestone as --json gives it. all is the board's
// milestones when the caller has read them already; nil reads them only when
// a predecessor has to be spelled.
func milestoneJSON(ms *milestone.Milestone, root string, all []*milestone.Milestone) map[string]any {
	members := memberRefs(ms.Members())
	out := map[string]any{
		"id":      ms.ID,
		"name":    ms.Name,
		"color":   ms.Colour,
		"tickets": members,
		"count":   len(members),
		"file":    ms.Path(root),
	}
	if ms.Goal != "" {
		out["goal"] = ms.Goal
	}
	if ms.Placed {
		// Present only when placed, and then even when empty: [] is "top of a
		// swimlane of its own", which a reader must tell from "not in the layer".
		out["after"] = afterIDs(root, ms, all)
	}
	if !ms.CreatedAt.IsZero() {
		out["created_at"] = ms.CreatedAt.UTC().Format(time.RFC3339)
	}
	return out
}

// memberRefs is a member list as --json prints it, for milestones and epics
// alike: the full id and the handle a person types back.
func memberRefs(ids []string) []map[string]string {
	out := make([]map[string]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, map[string]string{"id": id, "handle": ticket.Handle(id)})
	}
	return out
}

// afterIDs is a milestone's predecessors as IDs. A token a hand wrote as a
// name is spelled as the ID it names, and one that names nothing as it stands.
func afterIDs(root string, ms *milestone.Milestone, all []*milestone.Milestone) []string {
	if len(ms.After) == 0 {
		return []string{}
	}
	if all == nil {
		all, _ = milestone.LoadAll(root)
	}
	return milestone.SpellAsIDs(all, ms.After)
}

// milestoneLabel is what a message calls ms: its name, or <name>-<ID> where two
// share the name, as everywhere else.
func milestoneLabel(root string, ms *milestone.Milestone) string {
	if all, err := milestone.LoadAll(root); err == nil {
		if l, ok := milestone.Labels(all)[ms.ID]; ok {
			return l
		}
	}
	return ms.Name
}

// milestoneKey is a milestone argument as typed: an ID, a <name>-<ID> or a name,
// which milestone.Load reads in that order. It is refused when it could not be
// any of them; it is not lower-cased, because an ID is upper case.
func milestoneKey(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if _, _, err := milestone.NormalizeName(raw); err != nil {
		return "", fail(ExitUsage, "bad_milestone", "%v", err)
	}
	return raw, nil
}

// refuseAmbiguous is a name two milestones carry: nothing was written, and the
// refusal names both <name>-<ID> forms to say again.
func refuseAmbiguous(amb *milestone.AmbiguousError) error {
	return fail(ExitValidation, "milestone_ambiguous",
		"%v — nothing was written; run it again with one of them", amb)
}

// milestonesPath is where a board keeps its milestone files, relative to its root.
var milestonesPath = filepath.ToSlash(filepath.Join(ticket.DirName, milestone.Subdir))

// trackedMilestonesMessage is what update and validate say about
// milestone files somebody committed.
var trackedMilestonesMessage = "milestone files are committed under " + milestonesPath + "/: they travel on their refs, and a committed copy only adds commits and merge conflicts; " +
	"take them out of git with: git rm -r --cached " + milestonesPath + " && git commit -m \"stop committing jaira milestones\""

// milestonesTracked reports whether git tracks a file under the board's
// milestone directory.
func milestonesTracked(root string) bool {
	return (&gitrepo.Repo{Dir: root}).Tracks(milestonesPath)
}
