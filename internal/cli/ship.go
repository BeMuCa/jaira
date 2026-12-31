package cli

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/ship"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/worker"
)

func newShipCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ship",
		Short: "Tickets that are tested, accepted and merged together",
		Long: `A shipment is a name on the tickets that go out together: tested, accepted and
merged in one go. It says more than related (no consequence) or a milestone (a
topic): one of them does not arrive without the others.

The name is the ships-with field of each ticket, so a ticket is in one shipment
at most, two clones adding to one shipment lose nothing, and there is no list of
its own to keep in step. A bug hunt over a member reads the change of all open
members, and its notes are written on each of them.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error { return listShips(cmd) },
	}
	cmd.AddCommand(newShipCreateCmd(), newShipAddCmd(), newShipRmCmd(), newShipLsCmd(), newShipShowCmd(), newShipBranchCmd(), newShipTestCmd(), newShipAcceptCmd())
	return cmd
}

func newShipCreateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "create <name> <id>...",
		Short: "Start a shipment with these tickets",
		Args:  minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return shipPut(cmd, args[0], args[1:], true)
		},
	}
}

func newShipAddCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "add <name> <id>...",
		Short: "Put tickets into a shipment",
		Args:  minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return shipPut(cmd, args[0], args[1:], false)
		},
	}
}

func shipName(raw string) (string, error) {
	name, err := ship.NormalizeName(raw)
	if err != nil {
		return "", fail(ExitUsage, "usage", "%v", err)
	}
	return name, nil
}

// shipPut writes name onto the tickets. Every one is checked before the first
// is written, and again under its lock: another session may have put it
// elsewhere in between.
func shipPut(cmd *cobra.Command, raw string, ids []string, create bool) error {
	s, err := openStore()
	if err != nil {
		return err
	}
	name, err := shipName(raw)
	if err != nil {
		return err
	}
	ix, _, err := boardIndex(s)
	if err != nil {
		return err
	}
	_, exists := ship.ByName(ix)[name]
	switch {
	case create && exists:
		return fail(ExitValidation, "ship_exists", "a shipment %q exists: 'jaira ship add %s <id>' puts tickets in", name, name)
	case !create && !exists:
		return fail(ExitNotFound, "no_such_ship", "no shipment %q: 'jaira ship create %s <id>...' starts it", name, name)
	}
	var full []string
	for _, ref := range ids {
		t, err := s.Load(ref)
		if err != nil {
			return err
		}
		if err := shipFree(t, name); err != nil {
			return err
		}
		if !slices.Contains(full, t.ID) {
			full = append(full, t.ID)
		}
	}
	if err := writeShip(s, full, name, func(t *ticket.Ticket) error { return shipFree(t, name) }); err != nil {
		return err
	}
	return printShip(cmd, s, name)
}

// shipFree refuses a ticket that is in another shipment.
func shipFree(t *ticket.Ticket, name string) error {
	if t.ShipsWith != "" && t.ShipsWith != name {
		return fail(ExitValidation, "in_other_ship", "%s is in the shipment %q: 'jaira ship rm %s %s' takes it out first",
			ticket.Handle(t.ID), t.ShipsWith, t.ShipsWith, ticket.Handle(t.ID))
	}
	return nil
}

// writeShip sets ships-with on each ticket, an empty name taking it out. A
// ticket in a lane this installation does not have is read-only: all are asked
// before the first is written.
func writeShip(s *ticket.Store, ids []string, name string, check func(*ticket.Ticket) error) error {
	for _, id := range ids {
		cur, err := s.Load(id)
		if err != nil {
			return err
		}
		lanes, err := boardLanes(s, cur.Board)
		if err != nil {
			return err
		}
		if _, known := lanes.Get(cur.Status); !known && cur.Status != "" {
			return fail(ExitValidation, "unknown_lane", "%s sits in unrecognized lane %q and is read-only; install that lane file first",
				ticket.Handle(cur.ID), cur.Status)
		}
	}
	for _, id := range ids {
		if _, err := s.Mutate(id, func(t *ticket.Ticket) error {
			if check != nil {
				if err := check(t); err != nil {
					return err
				}
			}
			return t.Doc().SetScalar(ticket.FieldShipsWith, name)
		}); err != nil {
			return err
		}
	}
	return nil
}

func newShipRmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <name> <id>...",
		Short: "Take tickets out of a shipment, with those that cannot go without them",
		Long: `Takes tickets out of a shipment: the one that hangs or came back, so the others
go on. A member that is blocked-by one of them, directly or through another
member, cannot go without it: it is taken out too, and said so. A member that is
done stays.`,
		Args: minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			name, err := shipName(args[0])
			if err != nil {
				return err
			}
			var out []string
			for _, ref := range args[1:] {
				t, err := s.Load(ref)
				if err != nil {
					return err
				}
				if t.ShipsWith != name {
					return fail(ExitValidation, "not_in_ship", "%s is not in the shipment %q", ticket.Handle(t.ID), name)
				}
				out = append(out, t.ID)
			}
			ix, _, err := boardIndex(s)
			if err != nil {
				return err
			}
			deps := ship.Dependents(shipOpen(ix, name), out)
			for _, d := range deps {
				out = append(out, d.ID)
			}
			// Asked again under each lock: another session may have moved one.
			stillIn := func(t *ticket.Ticket) error {
				if t.ShipsWith != name {
					return fail(ExitValidation, "not_in_ship", "%s is not in the shipment %q", ticket.Handle(t.ID), name)
				}
				return nil
			}
			if err := writeShip(s, out, "", stillIn); err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, map[string]any{"name": name, "removed": shortHandles(out), "needed_them": shortHandles(idsOf(deps))})
			}
			fmt.Fprintf(w, "Took %s out of %s.\n", strings.Join(shortHandles(out), ", "), name)
			for _, d := range deps {
				fmt.Fprintf(w, "%s is blocked-by one of them, so it cannot go without it.\n", ticket.Handle(d.ID))
			}
			return nil
		},
	}
}

// shipOpen is the members of a shipment that are not done.
func shipOpen(ix *link.Index, name string) []*ticket.Ticket {
	var out []*ticket.Ticket
	for _, t := range ix.All() {
		if t.ShipsWith == name && t.Rejected.Kind == "" && !ix.Satisfied(t.ID) {
			out = append(out, t)
		}
	}
	return out
}

// shipMates is the open members of t's shipment besides t.
func shipMates(s *ticket.Store, t *ticket.Ticket) ([]*ticket.Ticket, error) {
	if t.ShipsWith == "" {
		return nil, nil
	}
	ix, _, err := boardIndex(s)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(shipOpen(ix, t.ShipsWith), func(m *ticket.Ticket) bool { return m.ID == t.ID }), nil
}

// noRestartOfAGroup refuses to restart a worker that carried several tickets:
// a restart for one of them would leave the others with no worker in a folder
// that is still theirs. It names the folder, the branch and the start that
// takes all of them again, the ticket the folder is named after first.
func noRestartOfAGroup(ctx context.Context, rec worker.Record) error {
	if rec.Also == "" {
		return nil
	}
	all := []string{ticket.Handle(strings.ToUpper(cmp.Or(rec.Started, rec.Ticket)))}
	for _, h := range append([]string{rec.Ticket}, strings.Split(rec.Also, ",")...) {
		if h = ticket.Handle(strings.ToUpper(h)); !slices.Contains(all, h) {
			all = append(all, h)
		}
	}
	branch := "<branch>"
	if b, err := exec.CommandContext(ctx, "git", "-C", rec.Worktree, "symbolic-ref", "--short", "-q", "HEAD").Output(); err == nil {
		branch = strings.TrimSpace(string(b))
	}
	return fail(ExitValidation, "group_worker", "its worker carried %s in %s on %s, and such a worker is not restarted for one of them: 'jaira worker start %s --branch %s' starts one for all, leaving out what is finished",
		strings.Join(all, ", "), rec.Worktree, branch, strings.Join(all, " "), branch)
}

// nameOthers says, where this computer has no record of the worker before, which
// tickets ship with t: one worker may have carried them, and the new one is for
// t alone. It is noted on t and said.
func nameOthers(s *ticket.Store, t *ticket.Ticket, say io.Writer) error {
	mates, err := shipMates(s, t)
	if err != nil || len(mates) == 0 {
		return err
	}
	text := fmt.Sprintf("restarted for %s alone. No record of the worker before here; it ships with %s: if one worker carried them, they have none now.",
		ticket.Handle(t.ID), strings.Join(shortHandles(idsOf(mates)), ", "))
	fmt.Fprintln(say, "jaira: "+text)
	_, err = s.Mutate(t.ID, func(t *ticket.Ticket) error {
		return ticket.AppendNote(t.Doc(), text, time.Now(), identity())
	})
	return err
}

func idsOf(ts []*ticket.Ticket) []string {
	out := []string{}
	for _, t := range ts {
		out = append(out, t.ID)
	}
	return out
}

func shortHandles(full []string) []string {
	out := []string{}
	for _, id := range full {
		out = append(out, ticket.Handle(id))
	}
	return out
}

func newShipLsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List the shipments and how far each is",
		Args:    noArgs(),
		RunE:    func(cmd *cobra.Command, _ []string) error { return listShips(cmd) },
	}
}

func listShips(cmd *cobra.Command) error {
	s, err := openStore()
	if err != nil {
		return err
	}
	ix, _, err := boardIndex(s)
	if err != nil {
		return err
	}
	all := ship.All(ix)
	w := cmd.OutOrStdout()
	if g.jsonOut {
		return emit(w, map[string]any{"shipments": all, "count": len(all)})
	}
	if len(all) == 0 {
		fmt.Fprintln(w, "No shipments. 'jaira ship create <name> <id>...' starts one.")
		return nil
	}
	for _, sh := range all {
		fmt.Fprintln(w, sh.Label())
	}
	return nil
}

func newShipShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <name>",
		Short: "Show one shipment and its tickets",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			name, err := shipName(args[0])
			if err != nil {
				return err
			}
			return printShip(cmd, s, name)
		},
	}
}

func printShip(cmd *cobra.Command, s *ticket.Store, name string) error {
	ix, _, err := boardIndex(s)
	if err != nil {
		return err
	}
	sh, ok := ship.ByName(ix)[name]
	if !ok {
		return fail(ExitNotFound, "no_such_ship", "no shipment %q: 'jaira ship ls' lists them", name)
	}
	w := cmd.OutOrStdout()
	if g.jsonOut {
		return emit(w, sh)
	}
	writeShipment(w, sh)
	return nil
}

func writeShipment(w io.Writer, sh ship.Shipment) {
	fmt.Fprintln(w, sh.Label())
	for _, m := range sh.Tickets {
		done := " "
		if m.Done {
			done = "x"
		}
		fmt.Fprintf(w, "  [%s] %s  %-12s %s\n", done, m.Handle, m.Lane, m.Title)
	}
}

// shipmentsOf reads the shipments, only when one of ts is in one: the index
// lists the whole board.
func shipmentsOf(s *ticket.Store, ts []*ticket.Ticket) (map[string]ship.Shipment, error) {
	if !slices.ContainsFunc(ts, func(t *ticket.Ticket) bool { return t.ShipsWith != "" }) {
		return nil, nil
	}
	ix, _, err := boardIndex(s)
	if err != nil {
		return nil, err
	}
	return ship.ByName(ix), nil
}

// freeShipName is base, or base-2 and so on: a new group never joins a
// shipment that happens to carry the name, say one its first ticket left.
func freeShipName(s *ticket.Store, base string) (string, error) {
	ix, _, err := boardIndex(s)
	if err != nil {
		return "", err
	}
	taken := ship.ByName(ix)
	name := base
	for i := 2; ; i++ {
		if _, ok := taken[name]; !ok {
			return name, nil
		}
		name = fmt.Sprintf("%s-%d", base, i)
	}
}

// groupTickets puts the tickets into the one shipment some of them are in
// already, else into one named after the first, and returns its name. Tickets
// of two shipments are refused: jaira does not merge them unasked.
func groupTickets(s *ticket.Store, refs []string) (string, error) {
	var full []string
	name := ""
	for _, ref := range refs {
		t, err := s.Load(ref)
		if err != nil {
			return "", err
		}
		if t.ShipsWith != "" {
			if name != "" && name != t.ShipsWith {
				return "", fail(ExitValidation, "two_ships", "%s is in the shipment %q, another of them in %q: one worker carries one shipment", ticket.Handle(t.ID), t.ShipsWith, name)
			}
			name = t.ShipsWith
		}
		full = append(full, t.ID)
	}
	if name == "" {
		var err error
		if name, err = freeShipName(s, strings.ToLower(ticket.Handle(full[0]))); err != nil {
			return "", err
		}
	}
	return name, writeShip(s, full, name, func(t *ticket.Ticket) error { return shipFree(t, name) })
}
