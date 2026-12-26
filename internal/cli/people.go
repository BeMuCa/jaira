package cli

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/people"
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
	cmd.AddCommand(newPeopleAliasCmd(), newPeopleRenameCmd(), newPeopleTrustCmd())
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

func newPeopleTrustCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "trust <name> [<fingerprint>]",
		Short: "List a person's message keys, or confirm a new one",
		Long: `Without a fingerprint, lists the message keys on <name>'s line of the people
list, one per computer, and which of them count here.

The first keys seen for a person count. A key that appears later does not until
you confirm it: whoever may push here can edit the list, and a message encrypted
to a stranger's key is read by the stranger. Ask the person another way whether
the fingerprint is theirs - they see it with 'jaira people trust <own name>' -
and then run this with the fingerprint. It confirms the key for the name you
give and for no other: where the line has a second name with keys of its own, the
answer names it, and the key counts once it is confirmed for that name too.

For another computer of your own, run it on the computer you already used. It
signs the new key as well, so nobody else has to confirm it.`,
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
						state += ", this computer"
					}
					fmt.Fprintf(w, "%s  %s\n", k.Fingerprint, state)
				}
				return nil
			}
			done, err := box.Confirm(args[0], args[1])
			switch {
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
				return emit(w, map[string]any{"person": name, "fingerprint": args[1], "confirmed": len(done.Against) == 0, "signed": done.Signed, "against": done.Against})
			}
			if len(done.Against) > 0 {
				fmt.Fprintf(w, "Key %s is confirmed for %s, but does not count yet: their line on the people list also has the name %s, whose keys are others. "+
					"If that is the same person, confirm the key for that name too. If not, somebody put the name there: do not write to %s before it is gone.\n",
					args[1], inbox.Clean(args[0]), inbox.Clean(strings.Join(done.Against, ", ")), inbox.Clean(args[0]))
				return nil
			}
			fmt.Fprintf(w, "Key %s of %s counts now.\n", args[1], inbox.Clean(args[0]))
			if done.Signed {
				fmt.Fprintln(w, "This computer signed it, so nobody else has to confirm it.")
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
	case errors.Is(err, gitref.ErrNoRepo), errors.Is(err, gitref.ErrNoGitRepo):
		return nil, false, fail(ExitValidation, "no_refs", "%v — the people list lives on a git ref and needs the board's remote; 'jaira share' sets one up", err)
	case errors.Is(err, gitref.ErrOffline):
		return nil, false, fail(ExitError, "offline", "%v — nothing was written; run it again once the remote is reachable", err)
	}
	return nil, false, fail(ExitError, "error", "%v", err)
}

// activePeople names who this board is working with now, as the list gives them:
// whoever is assigned to or created a ticket here, and whoever committed to the
// repository in the last 30 days. A name the list does not know is kept as it
// is. A git author counts by email only when the list knows that email.
func activePeople(s *ticket.Store, l *people.List) ([]string, error) {
	tickets, err := s.List()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var names []string
	add := func(name string) {
		name = l.Canonical(name)
		key := strings.ToLower(name)
		if name == "" || seen[key] {
			return
		}
		seen[key] = true
		names = append(names, name)
	}
	for _, t := range tickets {
		add(t.Assignee)
		add(t.Creator)
	}
	repo := gitrepo.Repo{Dir: s.Root}
	for _, a := range repo.RecentAuthors("30.days") {
		add(a.Name)
		if l.Find(a.Email) != nil {
			add(a.Email)
		}
	}
	sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
	return names, nil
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
