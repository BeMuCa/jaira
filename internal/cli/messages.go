package cli

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/inbox"
)

// newMessagesCmd reads this computer's own copy of the messages. It outlives the
// refs they travelled on, so it is the only way to an old one.
func newMessagesCmd() *cobra.Command {
	var with, rm string
	cmd := &cobra.Command{
		Use:   "messages [<word>...] [--with <person>] [--rm <key>]",
		Short: "Search the messages you sent and received, or delete one from this computer",
		Long: `Lists this computer's copy of the messages of this repository, oldest first:
the ones sent from here and the ones every fetch brought. With words, only the
messages that contain all of them, in the text, a name or what it is about.

The copy is ~/.jaira/` + inbox.ArchiveFile + `, readable by you alone. jaira never deletes
from it by itself, also not when a message leaves the remote. --rm <key> deletes
one message here; a copy on another computer, and one still on the remote, stay
as they are, and it does not come back here with the next fetch.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			box := refs.Mail()
			if box == nil {
				return fail(ExitValidation, "no_refs", "messages need a git repository and a home directory; one is missing here")
			}
			w := cmd.OutOrStdout()
			if rm != "" {
				if len(args) > 0 || with != "" {
					return fail(ExitUsage, "usage", "--rm takes one key and nothing beside it")
				}
				found, err := inbox.Forget(box.Home, rm)
				if err != nil {
					return fail(ExitError, "error", "%v", err)
				}
				if !found {
					return fail(ExitNotFound, "not_found", "no message %q is kept here", rm)
				}
				// The inbox holds the text as well while it waits there.
				if err := inbox.Ack(s.RepoStateDir(), rm); err != nil {
					return fail(ExitError, "error", "the copy is deleted, but the message still waits in the inbox: %v", err)
				}
				if g.jsonOut {
					return emit(w, map[string]any{"deleted": rm})
				}
				fmt.Fprintf(w, "Deleted %s from this computer.\n", rm)
				return nil
			}
			all, err := inbox.History(box.Home, box.Repo.Board())
			if err != nil {
				return fail(ExitError, "error", "%v", err)
			}
			sort.SliceStable(all, func(i, j int) bool { return all[i].At.Before(all[j].At) })
			out := []map[string]any{}
			for _, m := range all {
				other := m.From
				if m.Out {
					other = m.To
				}
				if with != "" && !peopleList().Same(other, with) || !m.Matches(strings.Join(args, " ")) {
					continue
				}
				if g.jsonOut {
					out = append(out, map[string]any{
						"unproven": m.Unproven,
						"key":      m.Key, "at": m.At.Format(time.RFC3339), "from": shownName(m.From), "to": shownName(m.To), "sent": m.Out,
						"message_kind": string(m.Ask), "about": m.About, "lang": m.Lang, "text": m.Text,
						"written_by": "human", "note": messageNote,
					})
					continue
				}
				out = append(out, nil)
				if m.Unproven {
					fmt.Fprintf(w, "%s  %s  %s -> %s  NOT PROVEN, came in plain text and unsigned: %s\n", m.At.Local().Format("2006-01-02 15:04"), m.Key,
						inbox.Clean(shownName(m.From)), inbox.Clean(shownName(m.To)), inbox.Clean(m.Text))
					continue
				}
				fmt.Fprintf(w, "%s  %s  %s -> %s  %s about %s: %s\n", m.At.Local().Format("2006-01-02 15:04"), m.Key,
					inbox.Clean(shownName(m.From)), inbox.Clean(shownName(m.To)), m.Ask, inbox.Clean(m.About), inbox.Clean(m.Text))
			}
			if g.jsonOut {
				return emit(w, map[string]any{"messages": out})
			}
			if len(out) == 0 {
				fmt.Fprintln(w, "No messages.")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&with, "with", "", "only messages with this person")
	cmd.Flags().StringVar(&rm, "rm", "", "delete the message with this key from this computer")
	return cmd
}
