package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/ticket"
)

func newHandoverCmd() *cobra.Command {
	var message string
	cmd := &cobra.Command{
		Use:   "handover <id> <person>",
		Short: "Hand a ticket and the branch its work is on to another person",
		Long: `Makes <person> the assignee of a ticket and pushes the branch the ticket's
work is on, so they can pick it up where it stands.

The branch is the one checked out here. Uncommitted changes to tracked files
are committed first as "wip(<ID>): hand over to <person>". Untracked files are
not committed and not pushed; they are listed as "not handed over". The branch
is pushed before the ticket changes, so a push that fails leaves the ticket
with its old assignee and exits non-zero. The ticket records the branch and the commit that was
pushed; the person's next 'jaira fetch' shows them the handover with both.

--message <text> attaches a note for the receiver, shown with the handover. It
is kept on one line, with its whitespace collapsed. A handover without it clears
the note of the one before.

Refused on a detached HEAD and on the remote's default branch: neither is a
branch a person can take over.`,
		Args: exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			if err := refs.Usable(); err != nil {
				return fail(ExitError, "no_remote",
					"a handover pushes the branch and writes the ticket to its ref, and this board has no remote: %v", err)
			}
			id := resolveID(s, args[0])
			// Before the commit and the push below: neither is of any use on a
			// ticket that then takes no write.
			held, err := s.Writable(id)
			if err != nil {
				return err
			}
			who := peopleList().Canonical(args[1])
			if err := s.MayReassign(held.Assignee, who); err != nil {
				return err
			}
			repo := gitrepo.Repo{Dir: s.Root}
			branch := repo.Branch()
			if branch == "" {
				return fail(ExitValidation, "no_branch",
					"%s: this checkout is on no branch; check out the branch the ticket's work is on", ticket.Handle(id))
			}
			if remoteDefault := strings.TrimPrefix(refs.Repo.RemoteHead(), refs.Repo.RemoteName()+"/"); remoteDefault == branch { //wintrap:ok a git refname
				return fail(ExitValidation, "default_branch",
					"%s: %s is the remote's default branch; hand over a branch of its own", ticket.Handle(id), branch)
			}
			dirty, err := repo.Dirty()
			if err != nil {
				return err
			}
			if dirty {
				if err := repo.CommitTracked(fmt.Sprintf("wip(%s): hand over to %s", ticket.Handle(id), who)); err != nil {
					return err
				}
			}
			head, err := repo.HeadSHA()
			if err != nil {
				return err
			}
			untracked := repo.Untracked(".")
			if err := repo.Push(refs.Repo.RemoteName(), branch); err != nil {
				return fail(ExitError, "push_failed",
					"%s: the branch %s did not reach the remote, so the ticket still belongs to its old assignee: %v",
					ticket.Handle(id), branch, err)
			}
			note := strings.Join(strings.Fields(message), " ")
			if _, err := s.Mutate(id, func(tk *ticket.Ticket) error {
				d := tk.Doc()
				if err := d.SetScalar(ticket.FieldAssignee, who); err != nil {
					return err
				}
				if err := d.SetScalar(ticket.FieldHandoverBranch, branch); err != nil {
					return err
				}
				if err := d.SetScalar(ticket.FieldHandoverCommit, head); err != nil {
					return err
				}
				if note != "" {
					if err := d.SetScalar(ticket.FieldHandoverMessage, note); err != nil {
						return err
					}
				} else if err := d.Remove(ticket.FieldHandoverMessage); err != nil {
					return err
				}
				return ticket.AppendNote(d, fmt.Sprintf("%s handed this ticket to %s on %s at %s", s.Actor, who, branch, gitrepo.ShortSHA(head)), time.Now(), s.Actor)
			}); err != nil {
				return err
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{
					"id": ticket.Handle(id), "to": who, "branch": branch, "commit": head,
					"not_handed_over": untracked,
				})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Handed %s to %s on %s at %s.\n", ticket.Handle(id), who, branch, gitrepo.ShortSHA(head))
			if len(untracked) > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "not handed over: %s\n", strings.Join(untracked, ", "))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&message, "message", "", "a note for the receiver, shown with the handover")
	return cmd
}

func newTakeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "take <id>",
		Short: "Make yourself the assignee of a ticket, whoever holds it now",
		Long: `Takes a ticket over from whoever holds it. Unlike 'jaira pull', this never
refuses for an existing assignee: the previous one is told so on their next
'jaira fetch', and the ticket notes who took it from whom.

A ticket that is on your disk changes in place. One that is only on its ref
is taken the way 'jaira pull --steal' takes it, and is written here as a file.
Taking a ticket you already hold does nothing.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openTreeStore()
			if err != nil {
				return err
			}
			if err := refs.Usable(); err != nil {
				return fail(ExitError, "no_remote",
					"taking a ticket goes through its ref, and this board has no remote: %v", err)
			}
			// As in 'jaira pull': a ticket this clone has not seen yet resolves
			// to its bare handle until the refs are fetched.
			if _, lerr := s.Load(args[0]); errors.Is(lerr, ticket.ErrNotFound) {
				_ = refs.Repo.Fetch()
			}
			id := resolveID(s, args[0])
			me := s.Actor
			var prev string
			// A file here can be behind its ref: another clone may have taken the
			// ticket since. Bring it up to the ref first, so the check below reads
			// what the ref names, not this file.
			if f, lerr := s.Load(id); lerr == nil && !f.RefOnly {
				if _, err := refs.Pull(id, true); err != nil {
					return err
				}
			}
			if t, lerr := s.Load(id); lerr == nil && !t.RefOnly {
				if peopleList().Same(t.Assignee, me) {
					fmt.Fprintf(cmd.OutOrStdout(), "%s is already yours\n", ticket.Handle(id))
					return nil
				}
				if _, err := s.Mutate(id, func(tk *ticket.Ticket) error {
					prev = tk.Assignee
					if err := tk.Doc().SetScalar(ticket.FieldAssignee, me); err != nil {
						return err
					}
					// The work stays where the last handover left it: the pull after this
					// checks out that branch, and Mutate would otherwise drop it.
					if tk.HandoverBranch != "" {
						if err := tk.Doc().SetScalar(ticket.FieldHandoverBranch, tk.HandoverBranch); err != nil {
							return err
						}
						if err := tk.Doc().SetScalar(ticket.FieldHandoverCommit, tk.HandoverCommit); err != nil {
							return err
						}
					}
					return ticket.AppendNote(tk.Doc(), fmt.Sprintf("%s took this ticket over from %s", me, shownName(prev)), time.Now(), me)
				}); err != nil {
					return err
				}
			} else {
				got, pullErr := refs.Pull(id, true)
				switch {
				case errors.Is(pullErr, gitref.ErrRaceLost):
					return refusePull(got, "race",
						"%s was taken while you were taking it: %s\n  nothing was written here; run 'jaira fetch' and decide",
						ticket.Handle(id), describe(got))
				case pullErr != nil:
					return pullErr
				}
				if got != nil {
					prev = got.TakenFrom
				}
			}
			ensureCommitHooks(s, cmd.ErrOrStderr())
			wt := pullWorktree(s, id, true)
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{"id": ticket.Handle(id), "assignee": me, "from": shownName(prev)})
			}
			if wt != "" {
				fmt.Fprintln(cmd.OutOrStdout(), wt)
			}
			if prev != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "%s taken over from %s\n", ticket.Handle(id), shownName(prev))
				fmt.Fprintf(cmd.OutOrStdout(), "  they see it as taken on their next 'jaira fetch'\n")
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s is yours\n", ticket.Handle(id))
			return nil
		},
	}
}
