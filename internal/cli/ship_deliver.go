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
			var members []gitrepo.Member
			for _, m := range sh.Tickets {
				members = append(members, gitrepo.Member{ID: m.ID, Handle: m.Handle})
			}
			got, err := repo.Combine(sh.Name, base, members)
			var conflict *gitrepo.ErrConflict
			switch {
			case errors.Is(err, gitrepo.ErrNoSuchRef):
				return fail(ExitUsage, "no_such_ref", "ship branch: %q is no commit here — fetch the remote first", base)
			case errors.As(err, &conflict):
				return fail(ExitValidation, "ship_conflict", "%v", conflict)
			case err != nil:
				return err
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, got)
			}
			fmt.Fprintln(w, got.Branch)
			if len(got.Without) > 0 {
				fmt.Fprintf(w, "No branch holds commits of %s.\n", strings.Join(got.Without, ", "))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&base, "base", "", "what the pull request goes into, as <remote>/<branch>")
	return cmd
}

func newShipAcceptCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "accept <name>",
		Short: "Accept every open ticket of a shipment",
		Long: `Names every open ticket of the shipment with its title and the review's open
notes. With --yes it then moves each into its board's last lane, through the
same gates and the same rules as 'jaira move': what a person alone may accept,
an agent cannot accept this way either. A ticket that is refused stops the run;
those accepted before stay accepted.`,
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
			w := cmd.OutOrStdout()
			type open struct{ id, to string }
			var todo []open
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
				if !gate.AwaitsAcceptance(lanes, t.Status) {
					waiting = append(waiting, m.Handle+" ("+m.Lane+")")
				}
				todo = append(todo, open{t.ID, term.ID})
				fmt.Fprintf(w, "%s  %-12s %s\n", m.Handle, m.Lane, m.Title)
				writeOpenNotes(w, t)
			}
			if !yes {
				fmt.Fprintf(w, "%s: nothing moved. 'jaira ship accept %s --yes' accepts these %d.\n", sh.Label(), sh.Name, len(todo))
				return nil
			}
			if len(waiting) > 0 {
				return fail(ExitValidation, "not_waiting", "%s: not every ticket waits to be accepted — %s; nothing moved ('jaira ship rm %s <id>' lets the others go)",
					sh.Name, strings.Join(waiting, ", "), sh.Name)
			}
			for _, o := range todo {
				move := newMoveCmd()
				move.SetArgs([]string{o.id, "--to", o.to, "--no-continue"})
				move.SetOut(w)
				move.SetErr(cmd.ErrOrStderr())
				move.SilenceErrors, move.SilenceUsage = true, true
				if err := move.ExecuteContext(cmd.Context()); err != nil {
					return fmt.Errorf("%s: %w", ticket.Handle(o.id), err)
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "accept them; without it they are only listed")
	return cmd
}

// writeOpenNotes prints the review's notes, one a line.
func writeOpenNotes(w io.Writer, t *ticket.Ticket) {
	for _, line := range slices.DeleteFunc(strings.Split(cmp.Or(t.ReviewVerdictGaps, t.ReviewGaps), "\n"), func(l string) bool { return strings.TrimSpace(l) == "" }) {
		fmt.Fprintf(w, "    %s\n", strings.TrimSpace(line))
	}
}
