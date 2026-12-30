package cli

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/ticket"
)

func newDeleteCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Remove a ticket's file for good",
		Long: `Deletes a ticket. The file is removed, not moved.

Archive is almost always what you want: it takes a ticket off the board and
'jaira restore' brings it back. This is for a ticket that should never have
existed — a mistyped create, a throwaway probe — where there is nothing worth
keeping and archiving would only file it somewhere.

It asks for the ticket's handle typed back, not a yes. Deletion is the one
irreversible thing this tool does, and a board whose whole promise is that
nothing is lost should make it cost a moment's attention. On a private board the
file is not in git history to recover from either.

--force skips the question, for scripts.

A ticket other tickets still point at is refused: a dangling 'blocked-by' is an
error 'jaira validate' reports and a dependency that can never clear. Delete or
repair those first, or pass --force and accept the board it leaves.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			t, err := s.Load(args[0])
			if err != nil {
				return err
			}
			handle := ticket.Handle(t.ID)

			unreferenced := func() error {
				refs, err := s.ReferencesTo(t.ID)
				if err != nil || len(refs) == 0 {
					return err
				}
				return &codedError{
					code:   ExitValidation,
					reason: "referenced",
					message: fmt.Sprintf("%s is still referenced by %s; delete or repair those first, or pass --force",
						handle, strings.Join(refs, ", ")),
				}
			}

			// A deleted ticket leaves the board of whoever holds it, so under the
			// mandate it is asked like 'reject', again on the state that goes.
			holder := func(t *ticket.Ticket) error { return s.MayReassign(t.Assignee, "") }
			if err := holder(t); err != nil {
				return err
			}
			still := []func(*ticket.Ticket) error{holder}
			if !force {
				if err := unreferenced(); err != nil {
					return err
				}
				// Confirmed for the ticket as it is now, not for what somebody
				// writes while the handle is typed.
				still = append(still, ticket.Unchanged(t))
				// The prompt goes to stderr so --json on stdout stays parseable,
				// and the answer is read from stdin: a caller with nothing to say
				// gets EOF, which is not the handle, which deletes nothing.
				fmt.Fprintf(cmd.ErrOrStderr(), "Delete %s — %s\nThis cannot be undone. Type the handle to confirm: ", handle, t.Title)
				line, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				if !strings.EqualFold(strings.TrimSpace(line), handle) {
					return &codedError{
						code:    ExitValidation,
						reason:  "not_confirmed",
						message: fmt.Sprintf("that is not %s; nothing was deleted", handle),
					}
				}
				// Again: somebody may have linked to it while the handle was typed.
				if err := unreferenced(); err != nil {
					return err
				}
			}

			path, err := s.Delete(t.ID, still...)
			if err != nil {
				return err
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{
					"deleted": true, "id": t.ID, "handle": handle, "path": path, "title": t.Title,
				})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted %s  %s\n", handle, t.Title)
			if path != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "%s is gone.\n", path)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "skip the confirmation, for scripts")
	return cmd
}
