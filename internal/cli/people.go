package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitref"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/ticket"
)

// newPeopleCmd exists because one human used to appear on a board under every
// name their git configurations carried, and nothing could say that two of
// those names were one person. The list it writes is shared on a ref, so the
// answer is the same on every clone that fetches.
func newPeopleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "people",
		Short: "List who is who on this board: each person's jaira name and the names that mean them",
		Long: `Prints every person the board knows: the jaira name it shows and writes for
them, and every other name that means them — a git user.name from another
machine, a git user.email, an old name.

jaira acts as the person your git user.name or user.email is a name of, and
writes their jaira name into creator, assignee, claims and notes. Tickets
written under an older name are shown under the jaira name without being
rewritten. A name the list does not know is used as it is, as before.

The list lives on ` + gitref.PeopleRef + `, one file, one person a line:
"<jaira name>: <alias>, <alias>". Every write fetches it first and pushes at
once, so it needs the board's remote; two people writing at once both arrive.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			r, err := peopleRepo()
			if err != nil {
				return err
			}
			l, err := people.Load(r)
			if err != nil {
				return fail(ExitError, "error", "%v", err)
			}
			s, err := openStore()
			if err != nil {
				return err
			}
			active, err := activePeople(s, l)
			if err != nil {
				return fail(ExitError, "error", "%v", err)
			}
			return printPeople(cmd, l, active)
		},
	}
	cmd.AddCommand(newPeopleAliasCmd(), newPeopleUnaliasCmd(), newPeopleRenameCmd(), newPeopleTrustCmd(), newPeopleDistrustCmd())
	return cmd
}

func newPeopleAliasCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "alias <name> <other-name>...",
		Short: "Record that other names — a git user.name, an email — mean the person <name>",
		Long: `Adds each <other-name> to the person <name> means. <name> may be their jaira
name or any name they already have; a name nobody has yet starts a new person
under it.

A name that already means somebody else is refused with exit 3. One line is
taken over: a name that stands there with message keys and no other name, which
is what jaira lists by itself for a computer whose git name it does not know. Its
keys count for others again once they confirm them.`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			l, changed, err := updatePeople(func(l *people.List) (bool, error) {
				did := false
				for _, a := range args[1:] {
					c, err := l.Alias(args[0], a)
					if err != nil {
						return false, err
					}
					did = did || c
				}
				return did, nil
			})
			if err != nil {
				return err
			}
			// nil when nothing changed for a name nobody has: "alias zed zed"
			// names nobody new, so there is no person to show.
			p := l.Find(args[0])
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{"person": p, "changed": changed})
			}
			if !changed {
				fmt.Fprintf(cmd.OutOrStdout(), "Nothing to change: %s already goes by %s.\n", strings.TrimSpace(args[0]), strings.Join(args[1:], ", "))
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s now also goes by %s, on %s.\n", p.Name, strings.Join(args[1:], ", "), gitref.PeopleRef)
			return nil
		},
	}
}

func newPeopleUnaliasCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "unalias <name> <other-name>...",
		Short: "Take names off a person again, such as one mistyped in 'alias'",
		Long: `Takes each <other-name> off the person <name> means; nothing else on their line
changes. <name> may be their jaira name or any name they have.

Tickets are not rewritten: one that carries the name as assignee or creator is
nobody's on the list afterwards, and the answer says how many there are.

Message keys stay on the line too, also one that came with the name when 'alias'
took over a line of keys: the list does not say whose a key is. The answer says
how many there are; whoever holds one can read what is sent to <name>.

Either all the names go or none. The jaira name itself is refused with exit 3
('jaira people rename' changes it), a name the person does not have with exit 5,
and the id or message key of a computer with exit 2.`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			// The line itself, not its name: a hand edit can leave two lines of one name.
			var p *people.Person
			var gone []string
			l, _, err := updatePeople(func(l *people.List) (bool, error) {
				p = l.Find(args[0])
				var err error
				gone, err = l.Unalias(args[0], args[1:]...)
				return len(gone) > 0, err
			})
			if err != nil {
				return err
			}
			// The names are gone by now, so a count that fails is told and is
			// no failure of the command.
			carried, countErr := ticketsUnder(l, gone)
			if countErr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "jaira: not every ticket could be checked for these names: %v\n", countErr)
			}
			keys := 0
			for _, k := range p.Keys {
				if strings.HasPrefix(k, people.KeyPrefix) {
					keys++
				}
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, map[string]any{"person": p, "removed": gone, "tickets": carried, "keys_left": keys, "changed": true})
			}
			fmt.Fprintf(w, "%s no longer goes by %s, on %s.\n", p.Name, strings.Join(gone, ", "), gitref.PeopleRef)
			for _, a := range gone {
				if n := carried[a]; n > 0 {
					fmt.Fprintf(w, "Tickets that still carry %s as assignee or creator: %d. They belong to nobody on the list now.\n", a, n)
				}
			}
			if keys > 0 {
				fmt.Fprintf(w, "Message keys still on the line of %s: %d. If one came with a name taken off, its computer can read messages to %s: "+
					"'jaira people trust <name>' lists them, and only an edit of %s takes one off.\n", p.Name, keys, p.Name, gitref.PeopleRef)
			}
			return nil
		},
	}
}

// ticketsUnder counts, for each name, the tickets of the board that carry it as
// assignee or creator. A name that still means somebody on the list counts none:
// their tickets are not nobody's. With an error, a name that is missing was not
// counted.
func ticketsUnder(l *people.List, names []string) (map[string]int, error) {
	n := map[string]int{}
	s, err := openStore()
	if err != nil {
		return n, err
	}
	tickets, err := s.List()
	var partial *ticket.PartialError
	if err != nil && !errors.As(err, &partial) {
		return n, err
	}
	for _, name := range names {
		n[name] = 0
		if l.Find(name) != nil {
			continue
		}
		for _, t := range tickets {
			if l.Same(t.Assignee, name) || l.Same(t.Creator, name) {
				n[name]++
			}
		}
	}
	// Tickets that cannot be read may carry the name too, so err stays.
	return n, err
}

func newPeopleTrustCmd() *cobra.Command {
	var own bool
	cmd := &cobra.Command{
		Use:   "trust <name> [<fingerprint>]",
		Short: "List a person's message keys, or confirm a new one",
		Long: `Without a fingerprint, lists the message keys on <name>'s line of the people
list, one per computer, and which of them count here.

The first keys seen for a person count. A key that appears later does not until
you confirm it: whoever may push here can edit the list, and a message encrypted
to a stranger's key is read by the stranger. Ask the person another way whether
the fingerprint is theirs - they see it with 'jaira people trust <own name>' -
and then run this with the fingerprint. It confirms the key for the name you
give. Where the line has a second name with keys of its own, the answer names it,
and the key counts once it is confirmed for that name too. From then on it counts
for every name on the line, and those names lose the keys that are not on it.

Under your own name no other computer's key counts by itself, not even the first
one. For another computer of your own, run this with --own on the computer you
already used: it signs the new key as well, so nobody else has to confirm it. On the
new one, run it once, with --own too, for the key of the old one.

Without --own a key is only ever confirmed as somebody else's, and one on your own
line is refused with exit 3; so is --own for a line that is not yours, and the key of
a computer of yours for somebody else. Yours is the
line called by a name this computer holds itself: the one you chose with 'jaira
whoami --set' or '--here', git's, or one in ~/.jaira/identity. Its other names do
not count. This computer's own key is refused with exit 3.`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := peopleRepo(); err != nil {
				return err
			}
			box := refs.Mail()
			if box == nil {
				return fail(ExitError, "no_home", "there is no home directory to keep message keys in")
			}
			// The newest list, where there is a remote to ask.
			if err := refs.Repo.Fetch(); err != nil && !errors.Is(err, gitref.ErrOffline) && !errors.Is(err, gitref.ErrNoRepo) {
				return fail(ExitError, "error", "%v", err)
			}
			peopleCache = nil
			name := shownName(args[0])
			w := cmd.OutOrStdout()
			if len(args) == 1 {
				if own {
					return fail(ExitUsage, "usage", "--own needs the fingerprint of the key")
				}
				keys, err := box.Keys(name)
				if err != nil {
					return fail(ExitError, "error", "%v", err)
				}
				if g.jsonOut {
					return emit(w, map[string]any{"person": name, "keys": keys})
				}
				if len(keys) == 0 {
					fmt.Fprintf(w, "%s has no message key yet. Opening the board or 'jaira inbox' makes one.\n", name)
				}
				for _, k := range keys {
					state := "confirmed"
					if !k.Confirmed {
						state = "NOT CONFIRMED: nothing is encrypted to it"
					}
					if k.Here {
						state += ", this computer (" + inbox.Clean(hostName()) + ")"
					}
					fmt.Fprintf(w, "%s  %s\n", k.Fingerprint, state)
				}
				return nil
			}
			done, err := box.Confirm(args[0], args[1], own, func(person string) {
				switch {
				case g.jsonOut:
				case own:
					fmt.Fprintf(w, "Confirming key %s as ANOTHER COMPUTER OF YOUR OWN, on your line %s.\n", args[1], inbox.Written(person))
				default:
					fmt.Fprintf(w, "Confirming key %s as a key of ANOTHER PERSON: %s.\n", args[1], inbox.Written(person))
				}
			})
			switch {
			case errors.Is(err, inbox.ErrOwnLine):
				return fail(ExitValidation, "own_line", "%v; nothing was confirmed. If the key is of another computer of yours, run: %s. "+
					"If not, do not confirm it: somebody put it, or your name, there ('jaira people' shows the names, 'jaira people unalias' takes one off)", err, inbox.TrustOwnCommand(args[0], args[1]))
			case errors.Is(err, inbox.ErrOwnKey):
				return fail(ExitValidation, "own_key", "%v; nothing was confirmed for another person. If the line is yours too, %s. If the key is of no computer of yours, say so first: jaira people distrust <fingerprint>", err, tellName())
			case errors.Is(err, inbox.ErrThisComputer) && own:
				return fail(ExitValidation, "this_computer", "%v (%s); nothing was confirmed. Run the command on the other computer: %s",
					err, inbox.Clean(hostName()), inbox.TrustOwnCommand(args[0], args[1]))
			case errors.Is(err, inbox.ErrThisComputer):
				return fail(ExitValidation, "this_computer", "%v (%s); nothing was confirmed for another person. If the line is yours too, %s", err, inbox.Clean(hostName()), tellName())
			case errors.Is(err, inbox.ErrNotOwnLine):
				return fail(ExitValidation, "not_own_line", "%v; nothing was confirmed. For another person's key leave --own out: %s. "+
					"If the line is yours, %s", err, inbox.TrustCommand(args[0], args[1]), tellName())
			case errors.Is(err, people.ErrUnknown):
				return fail(ExitNotFound, "no_such_person", "%v - 'jaira people' lists them", err)
			case errors.Is(err, inbox.ErrNoSuchKey):
				return fail(ExitNotFound, "no_such_key", "%v - the same command without a fingerprint lists them", err)
			case err != nil && !errors.Is(err, inbox.ErrNotSigned):
				return fail(ExitError, "error", "%v", err)
			case err != nil:
				return fail(ExitError, "error", "the key counts here now, but the signature that tells the others did not go out: %v - run it again", err)
			}
			if g.jsonOut {
				return emit(w, map[string]any{"person": name, "fingerprint": args[1], "confirmed": len(done.Against) == 0, "own": own, "signed": done.Signed, "against": done.Against})
			}
			if len(done.Against) > 0 {
				var against []string
				for _, n := range done.Against {
					against = append(against, inbox.Written(n))
				}
				fmt.Fprintf(w, "Key %s does not count for %s yet: their line on the people list also has the name %s, for which this key is not confirmed. "+
					"If that is the same person, confirm the key for that name too. If not, somebody put the name there: do not write to %s before it is gone.\n",
					args[1], inbox.Clean(args[0]), strings.Join(against, ", "), inbox.Clean(args[0]))
				if own {
					// --own does not add a key to a name with somebody else's, held or not.
					// The names are anybody's who may push: none goes into a command to paste.
					fmt.Fprintln(w, "To make this key count, take that name off your line with 'jaira people unalias <your name> <that name>', and run this again.")
				}
				return nil
			}
			fmt.Fprintf(w, "Key %s of %s counts now.\n", args[1], inbox.Clean(args[0]))
			if done.Signed {
				fmt.Fprintln(w, "This computer signed it, so nobody else has to confirm it.")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&own, "own", false, "the key is of another computer of your own: this one signs it")
	return cmd
}

// tellName is how a person makes this computer hold the name of a line of theirs.
func tellName() string {
	how := "tell this computer the name of the line: jaira whoami --set <name> (--here instead of --set for this board only), or add it to ~/.jaira/identity"
	if coreidentity.ByEnv() {
		return "unset JAIRA_USER, which hides your other names, and " + how
	}
	return how
}

func newPeopleDistrustCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "distrust <fingerprint>",
		Short: "Say that a key is of no computer of yours",
		Long: `Takes a key out of the ones that count as your own computers': here, off your
line of the people list, and out of 'jaira worker allow'. No signature brings it
back; only 'jaira people trust --own' does.

Run it on each of your computers, and in each clone, where the key counts: each
keeps its own record. Somebody else's key on their own line is left alone. A key
that is not among yours is refused with exit 5, this computer's with exit 3.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := peopleRepo(); err != nil {
				return err
			}
			box := refs.Mail()
			if box == nil {
				return fail(ExitError, "no_home", "there is no home directory to keep message keys in")
			}
			if err := refs.Repo.Fetch(); err != nil && !errors.Is(err, gitref.ErrOffline) && !errors.Is(err, gitref.ErrNoRepo) {
				return fail(ExitError, "error", "%v", err)
			}
			peopleCache = nil
			off, left, signed, err := box.Disown(args[0])
			if err == nil || errors.Is(err, inbox.ErrNotSigned) {
				if _, err := refs.Remote().Allow(args[0], false); err != nil && !errors.Is(err, remote.ErrNoPeer) {
					return fail(ExitError, "error", "the key counts as yours no more, but it may still start workers here: %v - run it again", err)
				}
			}
			switch {
			case errors.Is(err, inbox.ErrThisComputer):
				return fail(ExitValidation, "this_computer", "%v (%s); nothing was changed. 'jaira people trust <your name>' lists the keys of your other computers", err, inbox.Clean(hostName()))
			case errors.Is(err, inbox.ErrNoSuchKey):
				return fail(ExitNotFound, "no_such_key", "%v - 'jaira people trust <your name>' lists them. If your line is called by a name this computer does not know, tell it: jaira whoami --set <name> (--here instead of --set for this board only)", err)
			case errors.Is(err, inbox.ErrNotSigned):
				return fail(ExitError, "error", "the key counts as yours no more here, but it is still on the people list: %v - run it again", err)
			case err != nil:
				return fail(ExitError, "error", "%v", err)
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, map[string]any{"fingerprint": args[0], "off_the_list": off, "still_on": strOrEmpty(left), "signed_by_it": strOrEmpty(signed)})
			}
			fmt.Fprintf(w, "Key %s is no computer of yours any more, here. Run the same on your other computers and clones.\n", args[0])
			for _, name := range left {
				fmt.Fprintf(w, "It still stands on the line of %s. If that line is yours, %s, and run this again. If not, confirm it there again only once they told you another way that it is theirs: "+
					"'jaira people trust <their name> <fingerprint>'.\n", inbox.Written(name), tellName())
			}
			if len(signed) > 0 {
				fmt.Fprintf(w, "It has signed these keys, which may count only because of it: %s. Check each on its computer; for one that is not yours, run: jaira people distrust <fingerprint>\n", strings.Join(signed, ", "))
			}
			return nil
		},
	}
}

func newPeopleRenameCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rename <old> <new>",
		Short: "Give a person a new jaira name; the old one stays theirs as an alias",
		Long: `Makes <new> the jaira name of the person <old> means. The old name becomes one
of their aliases, so every ticket written under it is shown under <new>, is
found by 'list --assignee <new>' and stays theirs — no ticket file is rewritten.

<new> may be one of their own aliases. A name of anybody else is refused with
exit 3, and an <old> nobody goes by with exit 5.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			l, changed, err := updatePeople(func(l *people.List) (bool, error) {
				before := l.Canonical(args[0])
				if err := l.Rename(args[0], args[1]); err != nil {
					return false, err
				}
				return before != l.Canonical(args[1]), nil
			})
			if err != nil {
				return err
			}
			p := l.Find(args[1])
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{"person": p, "changed": changed})
			}
			if !changed {
				fmt.Fprintf(cmd.OutOrStdout(), "Nothing to change: %s is already called that.\n", p.Name)
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s is now %s; %s stays theirs as an alias, on %s.\n", args[0], p.Name, args[0], gitref.PeopleRef)
			return nil
		},
	}
}

// peopleRepo is the repository the list travels in: the board's, with the
// remote it uses.
func peopleRepo() (*gitref.Repo, error) {
	if _, err := openStore(); err != nil {
		return nil, err
	}
	if refs == nil || refs.Repo == nil {
		return nil, fail(ExitValidation, "no_refs", "the people list lives on a git ref, and this board has no repository")
	}
	return refs.Repo, nil
}

// updatePeople runs one change against the newest list and turns the
// package's errors into exit codes a script branches on.
func updatePeople(change func(*people.List) (bool, error)) (*people.List, bool, error) {
	r, err := peopleRepo()
	if err != nil {
		return nil, false, err
	}
	l, changed, err := people.Update(r, change)
	switch {
	case err == nil:
		return l, changed, nil
	case errors.Is(err, people.ErrBadName):
		return nil, false, fail(ExitUsage, "bad_name", "%v", err)
	case errors.Is(err, people.ErrTaken):
		return nil, false, fail(ExitValidation, "name_taken", "%v — 'jaira people' lists who has which name", err)
	case errors.Is(err, people.ErrUnknown):
		return nil, false, fail(ExitNotFound, "no_such_person", "%v — 'jaira people' lists them", err)
	case errors.Is(err, people.ErrJairaName):
		return nil, false, fail(ExitValidation, "jaira_name", "%v — 'jaira people rename' changes it", err)
	case errors.Is(err, people.ErrNotTheirs):
		return nil, false, fail(ExitNotFound, "no_such_alias", "%v — 'jaira people' lists who has which name", err)
	case errors.Is(err, gitref.ErrNoRepo), errors.Is(err, gitref.ErrNoGitRepo):
		return nil, false, fail(ExitValidation, "no_refs", "%v — the people list lives on a git ref and needs the board's remote; 'jaira share' sets one up", err)
	case errors.Is(err, gitref.ErrOffline):
		return nil, false, fail(ExitError, "offline", "%v — nothing was written; run it again once the remote is reachable", err)
	}
	return nil, false, fail(ExitError, "error", "%v", err)
}

// activePeople is identity.Active for this board: its tickets and the
// repository's commits of the last 30 days.
func activePeople(s *ticket.Store, l *people.List) ([]string, error) {
	tickets, err := s.List()
	if err != nil {
		return nil, err
	}
	return coreidentity.Active(tickets, coreidentity.RecentAuthors(s.Root), l), nil
}

func printPeople(cmd *cobra.Command, l *people.List, active []string) error {
	sorted := l.Sorted()
	if active == nil {
		active = []string{}
	}
	if g.jsonOut {
		if sorted == nil {
			sorted = []people.Person{}
		}
		for i := range sorted {
			if sorted[i].Aliases == nil {
				sorted[i].Aliases = []string{}
			}
		}
		return emit(cmd.OutOrStdout(), map[string]any{"people": sorted, "active": active, "ref": gitref.PeopleRef})
	}
	w := cmd.OutOrStdout()
	if len(sorted) == 0 {
		fmt.Fprintln(w, "Nobody is named yet: everybody acts under their git user.name.")
		fmt.Fprintln(w, "'jaira people alias <name> <git-name|email>' starts the list.")
	}
	for _, p := range sorted {
		if len(p.Aliases) == 0 {
			fmt.Fprintln(w, p.Name)
			continue
		}
		fmt.Fprintf(w, "%s — also %s\n", p.Name, strings.Join(p.Aliases, ", "))
	}
	if len(active) > 0 {
		fmt.Fprintf(w, "\nactive (assigned, created or committed in the last 30 days): %s\n", strings.Join(active, ", "))
	}
	return nil
}
