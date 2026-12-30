package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/people"
)

func newMailboxCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mailbox [on|off]",
		Short: "Create your mailbox on this board, or switch it off; without an argument, say how it stands",
		Long: inbox.MailboxUse + `

Nobody gets one unasked. 'jaira mailbox on' creates yours, as the Chat tab of the
board (i, then C) and the question of 'jaira init' do: it puts this computer's
public message key on your line of the board's people list. Where that is not
possible yet, without a remote, offline, or before the first ticket of the board was
sent, it is done with the next fetch that can, unless you switched the mailbox off on
another computer since. An agent runs it only when the
person said so.

The mailbox is yours, not the computer's: another computer of yours joins it by
itself once 'jaira whoami' there knows that you are that person ('--join'), and
'jaira people trust' confirms its key. A name alone is not enough: two people can
have the same git name, and one could then read what is meant for the other. Only
JAIRA_USER, which says who is acting, is taken at its word.

'jaira mailbox off' switches it off, on all your computers:
- New messages to you are refused, and the sender is told. Nothing is kept for
  later. jaira 0.8 does not know the switch and still sends; such a message arrives
  as usual.
- What was sent to you before stays: you can read it, in the chat too, and it leaves
  the remote as always.
- Your keys stay on the people list, so that messages you sent before are still
  proven to be yours. You cannot send new ones.
'jaira mailbox on' switches it on again, with the same key.

Assignments, questions, acceptances and everything else in 'jaira inbox' work
without a mailbox.`,
		ValidArgs: []string{"on", "off"},
		Args:      cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := openStore(); err != nil {
				return err
			}
			box := refs.Mail()
			if box == nil {
				return fail(ExitError, "no_home", "there is no home directory to keep a message key in")
			}
			var stands inbox.Mailbox
			var err error
			switch strings.Join(args, "") {
			case "on":
				if stands, err = box.OpenMailbox(); err != nil {
					return peopleFailure(err)
				}
			case "off":
				if err := box.CloseMailbox(); err != nil {
					return peopleFailure(err)
				}
				fallthrough
			default:
				// The newest list, where there is a remote to ask.
				if err := refs.Repo.Fetch(); err != nil && !errors.Is(err, gitref.ErrOffline) && !errors.Is(err, gitref.ErrNoRepo) && !errors.Is(err, gitref.ErrNoGitRepo) {
					return peopleFailure(err)
				}
				publishedKey(refs.PublishKey())
				l, err := people.Load(box.Repo)
				if err != nil {
					return peopleFailure(err)
				}
				stands = box.Mailbox(l)
			}
			peopleCache = nil
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{"mailbox": stands, "person": shownName(identity())})
			}
			fmt.Fprintln(cmd.OutOrStdout(), mailboxLine(stands))
			return nil
		},
	}
}

// unsureText is inbox.ErrOtherLine as a sentence.
var unsureText = "You have no mailbox here yet: " + inbox.ErrOtherLine.Error() + "."

func mailboxLine(m inbox.Mailbox) string {
	switch m {
	case inbox.MailboxOn:
		return "Your mailbox on this board is on: others can write to you, and you to them."
	case inbox.MailboxOff:
		return "Your mailbox on this board is off: nobody can write to you. 'jaira mailbox on' switches it on."
	case inbox.MailboxWanted:
		return inbox.MailboxLater
	case inbox.MailboxUnsure:
		return unsureText
	}
	return "You have no mailbox on this board. " + inbox.MailboxUse + "\n'jaira mailbox on' creates it."
}

// offerMailbox is the question of 'jaira init': a person who has no mailbox on this
// board is asked whether to create one. Every answer but yes is "later". Somebody who
// has one, asked for one or switched it off is not asked, and like a name it is a
// nicety: nothing that goes wrong here stops the command.
func offerMailbox(a asker) {
	if !personAsks() {
		return
	}
	s, err := openStore()
	if err != nil {
		return
	}
	box := refs.Mail()
	if box == nil {
		return
	}
	if err := refs.Usable(); errors.Is(err, gitref.ErrNoGitRepo) || errors.Is(err, gitref.ErrNoGit) {
		return // messages travel in git, and there is none here
	}
	fetchPeople(s.Root) // they may have one from another computer
	l, err := people.Load(box.Repo)
	if err == nil && box.Mailbox(l) == inbox.MailboxUnsure {
		a.say("\n%s", unsureText)
	}
	if err != nil || box.Mailbox(l) != inbox.NoMailbox {
		return
	}
	a.say("\n%s\nNotifications work without one.", inbox.MailboxUse)
	switch answer, _ := a.line("Create your mailbox now? [yes/later]: "); strings.ToLower(answer) {
	case "y", "yes":
	default:
		a.say("Later, then: in the board press i, then C, or run 'jaira mailbox on'.")
		return
	}
	stands, err := box.OpenMailbox()
	peopleCache = nil
	if err != nil {
		a.say("jaira: no mailbox was created: %v. 'jaira mailbox on' tries again.", err)
		return
	}
	a.say("%s", mailboxLine(stands))
}
