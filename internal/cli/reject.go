package cli

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/edit"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

func newRejectCmd() *cobra.Command {
	var why, kind, duplicateOf string
	var force bool
	cmd := &cobra.Command{
		Use:   "reject <id> --why <text>",
		Short: "Say why a ticket will not be done, and take it off the board",
		Long: `Writes rejected-kind, rejected-why, rejected-by and rejected-at onto a ticket
and archives it, exactly as 'jaira archive' does. Archived alone, a ticket
looks the same as one merely tidied away; rejected, the archive says why.

--kind is wontfix (the default) or obsolete. --duplicate-of <id> names the
original instead: the kind becomes duplicate, the original goes into
related and into rejected-duplicate-of. 'jaira restore' takes both off again,
but keeps a related link that was there before the rejection.

Rejecting is a person's decision. Without --force the command refuses (exit 3)
and says what an agent does instead: move the ticket to human with
--question "reject? reason: ...", where a person decides. On the board, R
rejects with a one-line reason; in a shell, a person passes --force.

A ticket that lives only on its ref — nobody pulled it here — is rejected
on the ref: the command fetches, writes the rejection there and leaves no
file in this checkout, so no branch carries an archive file for it. Everybody
sees it after their next fetch, and it leaves every board. A ticket with a
file here is archived here, as before.

'jaira restore' brings a rejected ticket back and takes the rejection off it;
for one rejected on its ref, 'jaira pull' does, and says so.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			why, err := edit.RejectWhy(why)
			if err != nil {
				return err
			}
			if duplicateOf != "" && cmd.Flags().Changed("kind") {
				return fail(ExitUsage, "usage", "--duplicate-of sets the kind to duplicate; drop --kind")
			}
			if err := edit.RejectKind(kind); err != nil {
				return err
			}
			s, err := openStore()
			if err != nil {
				return err
			}
			t, err := edit.LoadForReject(s, refs, args[0])
			if err != nil {
				return err
			}
			if !force {
				handle, lane := ticket.Handle(t.ID), questionLane(s, t)
				return &codedError{
					code:   ExitValidation,
					reason: "needs_human",
					message: fmt.Sprintf("rejecting %s is a person's decision. An agent moves it to the %s lane instead: "+
						"jaira move %s --to %s --question \"reject? reason: ...\". "+
						"A person rejects it on the board (R), or here with --force",
						handle, lane, handle, lane),
				}
			}
			res, err := edit.Reject(s, refs, t, kind, why, duplicateOf, time.Now())
			if err != nil {
				return err
			}
			if res.OnRef {
				return reportRefRejection(cmd, res)
			}
			kind, dst := res.Kind, res.Dst
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{
					"rejected": true, "id": t.ID, "handle": ticket.Handle(t.ID),
					"kind": kind, "why": why, "path": dst, "file": filepath.Base(dst),
				})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Rejected %s (%s)  %s\n", ticket.Handle(t.ID), kind, t.Title)
			fmt.Fprintf(cmd.OutOrStdout(), "Moved to %s — restore it with 'jaira restore %s'.\n",
				filepath.Join(ticket.DirName, ticket.ArchiveSubdir), filepath.Base(dst))
			return nil
		},
	}
	cmd.Flags().StringVar(&why, "why", "", "why the ticket will not be done (required)")
	cmd.Flags().StringVar(&kind, "kind", ticket.RejectWontfix, "wontfix or obsolete")
	cmd.Flags().StringVar(&duplicateOf, "duplicate-of", "", "the ticket this one duplicates; sets the kind to duplicate")
	cmd.Flags().BoolVar(&force, "force", false, "you are a person deciding this; an agent asks in the human lane instead")
	return cmd
}

// reportRefRejection says a rejection written to the ticket's ref: no file
// moved here, and everybody sees it after their next fetch.
func reportRefRejection(cmd *cobra.Command, res *edit.RejectResult) error {
	got, h := res.Ticket, ticket.Handle(res.Ticket.ID)
	if g.jsonOut {
		return emit(cmd.OutOrStdout(), map[string]any{
			"rejected": true, "id": got.ID, "handle": h,
			"kind": res.Kind, "why": got.Rejected.Why, "path": "", "file": "", "on-ref-only": true,
		})
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Rejected %s (%s)  %s\n", h, res.Kind, got.Title)
	fmt.Fprintf(cmd.OutOrStdout(), "Written to its ref, not to a file here — everybody sees it after their next 'jaira fetch'.\n")
	if res.HeldBy != "" {
		fmt.Fprintf(cmd.ErrOrStderr(), "jaira: %s\n", refsync.HeldByWarning(h, res.HeldBy))
	}
	return nil
}

// questionLane is the lane on t's board that stops for a person's answer —
// "human" on the shipped board — so the refusal names a lane that exists.
func questionLane(s *ticket.Store, t *ticket.Ticket) string {
	if env, err := envFor(s, t); err == nil && env.Lanes != nil {
		for _, l := range env.Lanes.Lanes {
			if l.RequiresQuestion {
				return l.ID
			}
		}
	}
	return "human"
}
