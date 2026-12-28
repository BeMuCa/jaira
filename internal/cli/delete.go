package cli

import (
	"bufio"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/edit"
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
			t, path, err := edit.Delete(s, args[0], force, func(t *ticket.Ticket) string {
				// The prompt goes to stderr so --json on stdout stays parseable,
				// and the answer is read from stdin: a caller with nothing to say
				// gets EOF, which is not the handle, which deletes nothing.
				fmt.Fprintf(cmd.ErrOrStderr(), "Delete %s — %s\nThis cannot be undone. Type the handle to confirm: ", ticket.Handle(t.ID), t.Title)
				line, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
				return line
			})
			if err != nil {
				// Only the command has --force, so only it offers it.
				var r *edit.Refusal
				if errors.As(err, &r) && r.Reason == "referenced" {
					r.Message += ", or pass --force"
				}
				return err
			}
			handle := ticket.Handle(t.ID)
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
