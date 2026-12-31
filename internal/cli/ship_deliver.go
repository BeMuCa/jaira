package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/ship"
	"github.com/BeMuCa/jaira/core/ticket"
)

// shipNamed reads one shipment by the name a person typed.
func shipNamed(s *ticket.Store, raw string) (ship.Shipment, error) {
	name, err := shipName(raw)
	if err != nil {
		return ship.Shipment{}, err
	}
	ix, _, err := boardIndex(s)
	if err != nil {
		return ship.Shipment{}, err
	}
	sh, ok := ship.ByName(ix)[name]
	if !ok {
		return sh, fail(ExitNotFound, "no_such_ship", "no shipment %q: 'jaira ship ls' lists them", name)
	}
	return sh, nil
}

func newShipBranchCmd() *cobra.Command {
	var base string
	cmd := &cobra.Command{
		Use:   "branch <name>",
		Short: "Put the branches of a shipment into one, without squash",
		Long: `Writes the one branch a shipment's pull request is opened from. Each member's
branch is merged into jaira-ship-<name> with a merge commit, so every commit
keeps its author and its ticket id. Nothing is checked out. Where one branch
already holds all members, its name is printed and nothing is written.

Two branches that do not merge stop it with exit 3, reason ship_conflict,
naming both tickets: the worker of the second one merges the other side into
its branch, commits, and the command runs again.

Where the base holds the work already, its name is printed, with arrived in
--json, and there is nothing to open.

A result that lacks any commit naming a member, on whichever local or remote
branch it sits, is refused with exit 3, reason ship_missing, naming them.

--base is what the pull request goes into, as <remote>/<branch>; without it
the default branch here.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			sh, err := shipNamed(s, args[0])
			if err != nil {
				return err
			}
			repo := &gitrepo.Repo{Dir: s.WorkTree()}
			if base == "" {
				if base = repo.Base(); base == "" {
					return fail(ExitUsage, "no_such_ref", "ship branch: no default branch here; pass --base <remote>/<branch>")
				}
			}
			var members []string
			for _, m := range sh.Tickets {
				members = append(members, m.Handle)
			}
			got, err := combineShip(repo, "branch", sh.Name, base, members)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, got)
			}
			fmt.Fprintln(w, got.Branch)
			if got.Arrived {
				fmt.Fprintf(w, "%s holds the work already: nothing to open.\n", got.Branch)
			}
			if len(got.Without) > 0 {
				fmt.Fprintf(w, "No branch holds commits of %s.\n", strings.Join(got.Without, ", "))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&base, "base", "", "what the pull request goes into, as <remote>/<branch>")
	return cmd
}

// combineShip is gitrepo's Combine with its refusals as 'jaira ship <verb>'
// says them.
func combineShip(repo *gitrepo.Repo, verb, name, base string, members []string) (gitrepo.Combined, error) {
	got, err := repo.Combine(name, base, members)
	var conflict *gitrepo.ErrConflict
	var missing *gitrepo.ErrMissing
	switch {
	case errors.Is(err, gitrepo.ErrNoSuchRef):
		return got, fail(ExitUsage, "no_such_ref", "ship %s: %q is no commit here — fetch the remote first", verb, base)
	case errors.As(err, &missing):
		return got, fail(ExitValidation, "ship_missing", "%v", missing)
	case errors.As(err, &conflict):
		return got, fail(ExitValidation, "ship_conflict", "%v", conflict)
	}
	return got, err
}

func newShipAcceptCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "accept <name>",
		Short: "Accept every open ticket of a shipment",
		Long: `Names every open ticket of the shipment with its title and the review's open
notes. With --yes it then moves each into its board's last lane, through the
same gates and the same rules as 'jaira move': what a person alone may accept,
an agent cannot accept this way either; a person at a terminal of their own
accepts from signoff without --force. Every ticket's gates are asked first, and
one refusal means nothing moves. The gates want each ticket's commits in the
checkout: run it on the shipment's branch ('jaira ship branch <name>').`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			sh, err := shipNamed(s, args[0])
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			// --json is one document: what is said along the way is dropped.
			w := out
			if g.jsonOut {
				w = io.Discard
			}
			type open struct {
				id, to string
				force  bool
				// The members it waits for, by handle.
				after []string
			}
			type named struct {
				Handle   string   `json:"handle"`
				Title    string   `json:"title"`
				Lane     string   `json:"lane"`
				Question string   `json:"question,omitempty"`
				Notes    []string `json:"notes"`
			}
			var todo []open
			listed := []named{}
			var waiting []string
			for _, m := range sh.Tickets {
				if m.Done {
					continue
				}
				t, err := s.Load(m.ID)
				if err != nil {
					return err
				}
				lanes, err := boardLanes(s, t.Board)
				if err != nil {
					return err
				}
				term := lanes.Terminal()
				if term == nil {
					return fail(ExitValidation, "no_terminal_lane", "%s: its board has no terminal lane", m.Handle)
				}
				// Only work that waits to be accepted: a shipment is not a way
				// past the lanes a ticket still has to go through.
				switch {
				case !gate.AwaitsAcceptance(lanes, t.Status):
					waiting = append(waiting, m.Handle+" ("+m.Lane+")")
				case t.Question != "":
					waiting = append(waiting, m.Handle+" (asks a question; once it is answered, 'jaira set "+m.Handle+" question=')")
				}
				todo = append(todo, open{id: t.ID, to: term.ID, after: t.BlockedBy})
				n := named{Handle: m.Handle, Title: m.Title, Lane: m.Lane, Question: t.Question, Notes: openNotes(t)}
				listed = append(listed, n)
				fmt.Fprintf(w, "%s  %-12s %s\n", n.Handle, n.Lane, n.Title)
				if n.Question != "" {
					fmt.Fprintf(w, "    question: %s\n", n.Question)
				}
				for _, line := range n.Notes {
					fmt.Fprintf(w, "    %s\n", line)
				}
			}
			if !yes {
				fmt.Fprintf(w, "%s: nothing moved. 'jaira ship accept %s --yes' accepts these %d.\n", sh.Label(), sh.Name, len(todo))
				if g.jsonOut {
					return emit(out, map[string]any{"name": sh.Name, "tickets": listed, "accepted": []string{}})
				}
				return nil
			}
			if len(waiting) > 0 {
				return fail(ExitValidation, "not_waiting", "%s: not every ticket waits to be accepted — %s; nothing moved ('jaira ship rm %s <id>' lets the others go)",
					sh.Name, strings.Join(waiting, ", "), sh.Name)
			}
			move := func(o open, out io.Writer, extra ...string) error {
				c := newMoveCmd()
				c.SetArgs(append([]string{o.id, "--to", o.to, "--no-continue"}, extra...))
				c.SetOut(out)
				c.SetErr(cmd.ErrOrStderr())
				c.SilenceErrors, c.SilenceUsage = true, true
				return c.ExecuteContext(cmd.Context())
			}
			// A member that blocks another is accepted before it.
			members := map[string]bool{}
			for _, o := range todo {
				members[ticket.Handle(o.id)] = true
			}
			for i := range todo {
				todo[i].after = slices.DeleteFunc(slices.Clone(todo[i].after), func(dep string) bool { return !members[ticket.Handle(dep)] })
			}
			placed := map[string]bool{}
			order := make([]open, 0, len(todo))
			for len(order) < len(todo) {
				before := len(order)
				for _, o := range todo {
					if !placed[ticket.Handle(o.id)] && !slices.ContainsFunc(o.after, func(dep string) bool { return !placed[ticket.Handle(dep)] }) {
						placed[ticket.Handle(o.id)] = true
						order = append(order, o)
					}
				}
				if len(order) == before {
					// They block each other in a circle: the gate says so.
					for _, o := range todo {
						if !placed[ticket.Handle(o.id)] {
							o.after = nil
							order = append(order, o)
						}
					}
				}
			}
			todo = order
			// Every gate is asked before the first move: a shipment is accepted
			// as one. A person's own acceptance is the one refusal --force
			// answers, as in the cockpit, and only where it is the only one.
			for i, o := range todo {
				err := move(o, io.Discard, "--dry-run")
				if err == nil {
					continue
				}
				// The members before it are still where they were: one refusal
				// for each of them is answered by the order.
				var refused *codedError
				waits, needsPerson, other := len(o.after), false, false
				if errors.As(err, &refused) {
					for _, v := range refused.violations {
						switch {
						case v.Code == gate.CodeBlocked && waits > 0:
							waits--
						case v.Code == gate.CodeNeedsHuman && byPerson():
							needsPerson = true
						default:
							other = true
						}
					}
				}
				if refused == nil || len(refused.violations) == 0 || other {
					return fmt.Errorf("%s: nothing moved: %w", ticket.Handle(o.id), err)
				}
				todo[i].force = needsPerson
			}
			for _, o := range todo {
				var extra []string
				if o.force {
					extra = []string{"--force"}
				}
				if err := move(o, w, extra...); err != nil {
					return fmt.Errorf("%s: %w", ticket.Handle(o.id), err)
				}
			}
			if g.jsonOut {
				accepted := []string{}
				for _, o := range todo {
					accepted = append(accepted, ticket.Handle(o.id))
				}
				return emit(out, map[string]any{"name": sh.Name, "tickets": listed, "accepted": accepted})
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "accept them; without it they are only listed")
	return cmd
}

// openNotes are the review's notes, one a line.
func openNotes(t *ticket.Ticket) []string {
	out := []string{}
	for _, line := range strings.Split(cmp.Or(t.ReviewVerdictGaps, t.ReviewGaps), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}
