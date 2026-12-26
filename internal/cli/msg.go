package cli

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

func newMsgCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "msg <person|id> <text...>",
		Short: "Send a message to a person, or to the assignee of a ticket",
		Long: `Writes a message into the inbox of a person, so it shows in their
'jaira inbox' the next time they fetch.

The first argument is a person's name, or a ticket id: a ticket sends to its
assignee, and the message says which ticket it is about. The text is kept as
written; a reader sees it with control characters removed.

Sending needs the remote. A message that cannot be pushed is not kept to be
sent later, so the command fails and nothing is written.

Messages travel on a git ref that every clone fetches, so anyone with this
repository can read them.`,
		Args: minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			text := strings.TrimSpace(strings.Join(args[1:], " "))
			if text == "" {
				return fail(ExitUsage, "empty_message", "a message needs text")
			}
			s, err := openStore()
			if err != nil {
				return err
			}
			who, ticketID := args[0], ""
			if t, err := s.Load(args[0]); err == nil {
				if t.Assignee == "" {
					return fail(ExitValidation, "no_assignee",
						"%s has no assignee to write to; name a person instead", ticket.Handle(t.ID))
				}
				who, ticketID = t.Assignee, t.ID
			}
			to := shownName(who)
			listed := peopleList().Find(to) != nil
			if ticketID == "" && !listed {
				// A name nobody here works under would fill an inbox nobody opens.
				active, err := activePeople(s, peopleList())
				if err != nil {
					return err
				}
				if !slices.ContainsFunc(active, func(n string) bool { return peopleList().Same(n, to) }) {
					return fail(ExitValidation, "unknown_person",
						"%s is not on this board's people list and nobody here works under that name; nothing was sent", to)
				}
			}
			if !listed {
				fmt.Fprintf(os.Stderr, "jaira: %s is not on this board's people list; the message is sent anyway\n", to)
			}
			if refs == nil || refs.Repo == nil {
				return fail(ExitValidation, "no_refs", "messages travel on a git ref, and this board has no repository")
			}
			from := shownName(identity())
			mail := inbox.Mail{At: time.Now().UTC(), From: from, Ticket: ticketID, Text: text}
			if err := inbox.Send(refs.Repo, inbox.Slug(to), inbox.Slug(from), mail); err != nil {
				return err
			}
			if g.jsonOut {
				out := map[string]any{"to": to, "sent": true}
				if ticketID != "" {
					out["ticket"] = ticket.Handle(ticketID)
				}
				return emit(cmd.OutOrStdout(), out)
			}
			if ticketID != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Sent to %s about %s.\n", to, ticket.Handle(ticketID))
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "Sent to %s.\n", to)
			}
			return nil
		},
	}
}
