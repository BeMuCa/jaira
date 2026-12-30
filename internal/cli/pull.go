package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// newPullCmd takes a ticket off its ref and onto this machine.
func newPullCmd() *cobra.Command {
	var steal bool
	var message string
	cmd := &cobra.Command{
		Use:   "pull <id>",
		Short: "Take a ticket that lives on its ref and start working it here",
		Long: `Takes a ticket over on its ref and writes it here as a file.

A captured ticket belongs to nobody. Pulling it is what makes it yours: this
records you as its assignee on the ref, and only then puts the file in
.jaira/tickets/ — in that order, so that losing the race leaves you with no
file rather than with a ticket somebody else is working.

Two things can refuse it, and they mean different things:

  taken     somebody else already pulled it; the message names them, and
            --steal takes it anyway, and --message tells them why
  race      two clones pulled in the same instant and the other one landed
            first; re-read and decide

Pulling a ticket you already have is a successful no-op, so this is safe to
repeat — unless the file here is older than the ticket's ref, as a file on a
branch that missed the lanes which commit nothing is. Then the file is brought
up to the ref, and the output names both states. The claim on the ref stays as
it was. A file holding a write that has not been sent is left alone.

This is the one command that needs the network. That is not an exception to
working offline but a consequence of it: with no route to the remote there is
no ref to read, so there is nothing to take over.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if message != "" && !steal {
				return fail(ExitUsage, "usage", "--message is for the person a ticket is taken from: it goes with --steal")
			}
			s, err := openTreeStore()
			if err != nil {
				return err
			}
			if err := refs.Usable(); err != nil {
				return fail(ExitError, "no_remote",
					"this board does not carry tickets on refs: %v", err)
			}
			// A handle is resolved against the local refs, and a ticket created
			// in another clone since the last fetch is not among them yet —
			// the id would go on as the bare handle and find no ref.
			if _, lerr := s.Load(args[0]); errors.Is(lerr, ticket.ErrNotFound) {
				_ = refs.Repo.Fetch()
			}
			id := resolveID(s, args[0])
			tellLostRaces(true)
			var got *refsync.Pulled
			if steal {
				got, err = refs.Take(id, message)
			} else {
				got, err = refs.Pull(id, false)
			}

			switch {
			case errors.Is(err, refsync.ErrTaken):
				return refusePull(got, "taken",
					"%s is not yours to pull: %s\n  pass --steal to take it anyway",
					ticket.Handle(id), holder(got))
			case errors.Is(err, gitref.ErrRaceLost):
				return refusePull(got, "race",
					"%s was taken while you were pulling it: %s\n  nothing was written here; run 'jaira fetch' and decide",
					ticket.Handle(id), describe(got))
			case errors.Is(err, refsync.ErrUnsent):
				return refusePull(got, "unsent",
					"%s: %v\n  the file here is not lost; to take the ref's state instead, move the file aside and pull again",
					ticket.Handle(id), err)
			case err != nil:
				return err
			}

			ensureCommitHooks(s, cmd.ErrOrStderr())
			// A file that was here already is only brought up to the ref: --steal takes the
			// ticket all the same. A rejected one is not taken; what is printed below says
			// how it comes back.
			if steal && !got.RefGone && (got.AlreadyHere || got.Was != "") {
				t, err := s.Load(id)
				if err != nil {
					return err
				}
				if t.Rejected.Kind == "" {
					prev, taken, err := takeHere(s, t, message)
					if err != nil {
						return err
					}
					if taken {
						got = &refsync.Pulled{ID: id, Title: t.Title, Path: t.Path, TakenFrom: shownName(prev), Kept: got.Kept}
					}
				}
			}
			tellUnwritten(cmd.ErrOrStderr(), message, got.TakenFrom)
			if wt := pullWorktree(s, id, false); wt != "" && !g.jsonOut {
				fmt.Fprintln(cmd.OutOrStdout(), wt)
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), got)
			}
			if got.Was != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "%s was behind its ref and is up to date now: %s\n", ticket.Handle(got.ID), got.Path)
				fmt.Fprintf(cmd.OutOrStdout(), "  was: %s\n  now: %s\n", got.Was, got.Now)
				if got.Kept != "" {
					fmt.Fprintf(cmd.OutOrStdout(), "  your version, which was never sent, is kept in %s\n", got.Kept)
				}
				if tk, lerr := s.Load(got.ID); lerr == nil && tk.Rejected.Kind != "" {
					// The board no longer shows it; say why, and the way back.
					fmt.Fprintf(cmd.OutOrStdout(), "  rejected by %s (%s: %s) — it is off the board; to work it after all, delete this file and pull again\n",
						tk.Rejected.By, tk.Rejected.Kind, tk.Rejected.Why)
				}
				return nil
			}
			if got.RefGone {
				fmt.Fprintln(cmd.OutOrStdout(), refGoneLine(got.ID))
				return nil
			}
			if got.AlreadyHere {
				fmt.Fprintf(cmd.OutOrStdout(), "%s is already here: %s\n", ticket.Handle(got.ID), got.Path)
				return nil
			}
			if got.TakenFrom != "" {
				if got.Kept != "" {
					fmt.Fprintf(cmd.OutOrStdout(), "your version of the file, which was never sent, is kept in %s\n", got.Kept)
				}
				// Loud on purpose: the other person's board still says the
				// ticket is theirs until they fetch, and the only record of
				// why it stopped being is the note this wrote on the ticket.
				fmt.Fprintf(cmd.OutOrStdout(), "%s taken over from %s — a note on the ticket says so\n",
					ticket.Handle(got.ID), got.TakenFrom)
				fmt.Fprintf(cmd.OutOrStdout(), "  tell them: their board still shows it as theirs until they run 'jaira fetch'\n")
			}
			if r := got.Unrejected; r != nil {
				fmt.Fprintf(cmd.OutOrStdout(), "%s was rejected by %s (%s: %s) — the rejection is taken off, a note on the ticket says so\n",
					ticket.Handle(got.ID), r.By, r.Kind, r.Why)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s is yours: %s\n", ticket.Handle(got.ID), got.Title)
			fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", got.Path)
			fmt.Fprintf(cmd.OutOrStdout(), "  a commit that carries code takes it along, so the change and what it was for arrive together\n")
			return nil
		},
	}
	cmd.Flags().BoolVar(&steal, "steal", false, "take a ticket somebody else has pulled")
	cmd.Flags().StringVar(&message, "message", "", "with --steal: why, for the person who holds it now")
	return cmd
}

// pullWorktree checks out the branch a ticket's work is on, in a worktree beside
// this one. The branch is the one the ticket was handed with. Without one, guess
// makes it the single remote branch whose name carries the handle (only 'jaira
// take' guesses; a plain pull never does), and several such branches mean none
// is picked. A branch some worktree already has is left alone. It returns what
// it did for the person to read, or "" for nothing.
func pullWorktree(s *ticket.Store, id string, guess bool) string {
	repo := gitrepo.Repo{Dir: s.Root}
	if !repo.IsRepo() {
		return ""
	}
	handle := ticket.Handle(id)
	branch := ""
	if t, err := s.Load(id); err == nil {
		branch = t.HandoverBranch
	}
	if branch == "" && guess {
		var named []string
		for _, b := range repo.RemoteBranches(refs.Repo.RemoteName()) {
			if strings.Contains(strings.ToLower(b), strings.ToLower(handle)) {
				named = append(named, b)
			}
		}
		if len(named) != 1 {
			return ""
		}
		branch = named[0]
	}
	if branch == "" {
		return ""
	}
	if err := repo.CheckBranch(branch); err != nil {
		return fmt.Sprintf("%s: %v", handle, err)
	}
	if repo.CheckedOut(branch) {
		return ""
	}
	root, err := repo.Root()
	if err != nil {
		return ""
	}
	path := filepath.Join(filepath.Dir(root), filepath.Base(root)+"-"+handle)
	if _, err := os.Stat(path); err == nil {
		return fmt.Sprintf("%s: %s already exists, so no worktree was made for %s", handle, path, branch)
	}
	if err := repo.AddWorktree(path, refs.Repo.RemoteName(), branch); err != nil {
		return fmt.Sprintf("%s: could not make a worktree for %s: %v", handle, branch, err)
	}
	return fmt.Sprintf("%s: %s is checked out in %s", handle, branch, path)
}

// holder names who the ticket belongs to, for the refusal that is about
// ownership rather than about a lost push.
func holder(got *refsync.Pulled) string {
	if got != nil && got.Winner != nil {
		return got.Winner.Holds()
	}
	return "somebody else has it"
}

// describe renders the other side of a refusal, or says plainly that we could
// not find out — never a blank where a name should be.
func describe(got *refsync.Pulled) string {
	if got != nil && got.Winner != nil {
		return got.Winner.Describe()
	}
	return "somebody else has it"
}

// refusePull returns the refusal as a validation error, so a script sees exit 3
// and, with --json, a reason it can branch on rather than a sentence.
func refusePull(got *refsync.Pulled, reason, format string, args ...any) error {
	err := &codedError{
		code:    ExitValidation,
		reason:  reason,
		message: fmt.Sprintf(format, args...),
	}
	if got != nil && got.Winner != nil {
		err.violations = gate.Violations{{Message: got.Winner.Describe()}}
	}
	return err
}
