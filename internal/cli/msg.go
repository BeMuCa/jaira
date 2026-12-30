package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

func newMsgCmd() *cobra.Command {
	var kind, about, lang string
	cmd := &cobra.Command{
		Use:   "msg <person|id> [<text...>]",
		Short: "Send an encrypted message to a person, or to the assignee of a ticket",
		Long: `Writes a message into the inbox of a person, so it shows in their
'jaira inbox' the next time they fetch.

The first argument is a person's name, or a ticket id: a ticket sends to its
assignee, and the message says which ticket it is about. The text is kept as
written; a reader sees it with control characters removed. With - as the text it is
read from stdin: use that for a text that quotes a command, since in double quotes
the shell runs what stands in backticks or $(...).

Without a text it asks for one at the terminal. Only what you write there, or in
the Chat tab of the board, says that a person wrote it: with 'jaira steer --direct'
on your other computer that alone is carried out there without asking.

Every message says what it wants (--kind question, answer, info or request),
which ticket or branch it is about (--about) and the language of its text
(--lang). Without them: a text that ends in a question mark is a question and
any other one info; it is about the ticket or branch you have checked out; and
the language is guessed from the text.

The message is encrypted for the computers of the recipient and your own, and
signed. The recipient needs a mailbox, and so do you: each person creates their
own ('jaira mailbox'), and without one nothing is sent. Others with
this repository can see who writes to whom and when, but not the text. It leaves
the remote 7 days after it was acknowledged, and after 28 days in any case.

At most ` + fmt.Sprint(inbox.MaxText) + ` characters, and ` + fmt.Sprint(inbox.MaxWaiting) + ` messages waiting for one person. A text that
looks like it holds a password, a token or a private key is refused.

Sending needs the remote. A message that cannot be pushed is not kept to be
sent later, so the command fails and nothing is written.`,
		Args: minArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			text := strings.Join(args[1:], " ")
			isTyped := len(args) == 1
			inbox.TypedHere = isTyped
			if isTyped && !typedByPerson() {
				return fail(ExitUsage, "usage", "the text is missing: jaira msg %s <text>, or - to read it from stdin", args[0])
			}
			if text == "-" {
				raw, err := io.ReadAll(cmd.InOrStdin())
				if err != nil {
					return err
				}
				text = string(raw)
			}
			text = strings.TrimSpace(text)
			if text == "" && !isTyped {
				return fail(ExitUsage, "empty_message", "a message needs text")
			}
			if kind != "" && !slices.Contains(inbox.Asks, inbox.Ask(kind)) {
				return fail(ExitUsage, "usage", "--kind is one of question, answer, info, request; not %q", kind)
			}
			s, err := openStore()
			if err != nil {
				return err
			}
			mail := inbox.Mail{Ask: inbox.Ask(kind), Lang: lang}
			who, toAssignee := args[0], false
			if t, err := s.Load(args[0]); err == nil {
				if t.Assignee == "" {
					return fail(ExitValidation, "no_assignee",
						"%s has no assignee to write to; name a person instead", ticket.Handle(t.ID))
				}
				who, toAssignee, mail.About, mail.Ticket = t.Assignee, true, ticket.Handle(t.ID), t.ID
			}
			box := refs.Mail()
			if box == nil {
				return fail(ExitValidation, "no_refs", "messages travel on a git ref and need a home directory for the key; this board has no repository, or this computer no home")
			}
			switch {
			case about != "":
				if mail.About, mail.Ticket, err = aboutWhat(s, about); err != nil {
					return err
				}
			case mail.About == "":
				if mail.About, mail.Ticket = gitrepo.WorkingOn(s); mail.About == "" {
					return fail(ExitUsage, "usage", "no branch is checked out here; say what the message is about with --about <id|branch>")
				}
			}
			mail.To = shownName(who)
			if peopleList().Find(mail.To) == nil {
				// They may have joined since the last fetch. Offline, Send says so.
				_ = refs.Repo.Fetch()
				peopleCache = nil
				mail.To = shownName(who)
			}
			if !toAssignee && peopleList().Find(mail.To) == nil {
				// A misspelt name should be told so, not that it has no key.
				active, err := activePeople(s, peopleList())
				if err != nil {
					return err
				}
				if !slices.ContainsFunc(active, func(n string) bool { return peopleList().Same(n, mail.To) }) {
					return fail(ExitValidation, "unknown_person",
						"%s is not on this board's people list and nobody here works under that name; nothing was sent", mail.To)
				}
			}
			// Last, so that nobody writes a message that is refused for something else.
			if isTyped {
				if text, err = typedText(cmd, mail.To); err != nil {
					return err
				}
			}
			mail.Text = text
			mail.Ask, mail.Lang = cmp.Or(mail.Ask, inbox.GuessAsk(text)), cmp.Or(mail.Lang, inbox.GuessLang(text))
			sent, err := box.Send(mail)
			publishedKey(sent.Published, nil)
			if err != nil {
				return sendFailure(mail.To, sent, err)
			}
			for _, fp := range sent.Unconfirmed {
				fmt.Fprintf(os.Stderr, "jaira: %s has a new key %s that you have not confirmed; the message was not encrypted to it. Ask them whether it is theirs, then: %s\n", mail.To, fp, inbox.TrustCommand(mail.To, fp))
			}
			if sent.NoCopy != "" {
				fmt.Fprintln(os.Stderr, "jaira: "+sent.NoCopy)
			}
			if g.jsonOut {
				out := map[string]any{"to": mail.To, "sent": true, "key": sent.Key,
					"message_kind": string(mail.Ask), "about": mail.About, "lang": mail.Lang,
					"unconfirmed_keys": strOrEmpty(sent.Unconfirmed)}
				if mail.Ticket != "" {
					out["ticket"] = ticket.Handle(mail.Ticket)
				}
				return emit(cmd.OutOrStdout(), out)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Sent to %s about %s (%s, %s).\n", mail.To, mail.About, mail.Ask, mail.Lang)
			return nil
		},
	}
	cmd.Flags().StringVar(&kind, "kind", "", "question, answer, info or request")
	cmd.Flags().StringVar(&about, "about", "", "the ticket or branch it is about (default: the one checked out)")
	cmd.Flags().StringVar(&lang, "lang", "", "the language of the text, as in de or en (default: guessed)")
	return cmd
}

// typedText has the person write the text here. It is read to its end, so that nothing of
// a text with many lines that is pasted here is left for the shell to run.
func typedText(cmd *cobra.Command, to string) (string, error) {
	end := "Ctrl-D"
	if runtime.GOOS == "windows" {
		end = "Ctrl-Z and enter" // a console there knows no Ctrl-D
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "Message to %s, %s on a line of its own sends it, Ctrl-C drops it:\n", inbox.Clean(to), end)
	raw, err := io.ReadAll(cmd.InOrStdin())
	if err != nil {
		return "", err
	}
	for _, l := range strings.Split(string(raw), "\n") {
		if len(l) >= terminalLine {
			return "", fail(ExitUsage, "bad_message", "a line is too long for a terminal, which cuts it off; nothing was sent. Break it up, or write it in the Chat tab of the board")
		}
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return "", fail(ExitUsage, "empty_message", "a message needs text; nothing was sent")
	}
	return text, nil
}

// terminalLine is how many bytes of one line a terminal hands on.
const terminalLine = 4095

// aboutWhat reads --about: a ticket on this board, else a branch of this
// repository.
func aboutWhat(s *ticket.Store, about string) (name, ticketID string, err error) {
	if t, err := s.Load(about); err == nil {
		return ticket.Handle(t.ID), t.ID, nil
	}
	remote := refs.Repo.RemoteName()
	for _, ref := range []string{"refs/heads/" + about, "refs/remotes/" + remote + "/" + about} {
		if refs.Repo.Rev(ref) != "" {
			return about, "", nil
		}
	}
	return "", "", fail(ExitNotFound, "not_found", "--about %q is neither a ticket on this board nor a branch here; nothing was sent", about)
}

// publishedKey says that this computer's key went onto the shared people list, or why
// the mailbox the user asked for is not there yet.
func publishedKey(did bool, err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "jaira: "+err.Error())
	}
	if did {
		fmt.Fprintln(os.Stderr, "jaira: "+inbox.KeyPublished)
	}
}

// sendFailure gives every reason a message was not sent its exit code and says
// what to do.
func sendFailure(to string, sent inbox.Sent, err error) error {
	switch {
	case errors.Is(err, inbox.ErrNoKey):
		return fail(ExitValidation, "no_key",
			"%s has no mailbox on this board yet, so nothing was sent. Each person creates their own: in the Chat tab of the board (i, then C) or with 'jaira mailbox on'", to)
	case errors.Is(err, inbox.ErrMailboxOff):
		return fail(ExitValidation, "mailbox_off", "%v, so nothing was sent; only they can switch it on again", err)
	case errors.Is(err, inbox.ErrNoMailbox):
		return fail(ExitValidation, "no_mailbox", "%v. Nothing was sent. An agent asks the person first", err)
	case errors.Is(err, inbox.ErrOtherLine):
		return fail(ExitValidation, "whose_line", "nothing was sent, as it would go out under a name that may be somebody else's: %v", err)
	case errors.Is(err, inbox.ErrUnconfirmed):
		return fail(ExitValidation, "unconfirmed_key",
			"%s has only a new key %s that you have not confirmed, so nothing was sent. Ask them whether it is theirs, then: %s",
			to, strings.Join(sent.Unconfirmed, ", "), inbox.TrustCommand(to, sent.Unconfirmed[0]))
	case errors.Is(err, inbox.ErrSecret):
		return fail(ExitValidation, "secret", "%v; nothing was sent. Take it out and pass it on another way", err)
	case errors.Is(err, inbox.ErrBadMail):
		return fail(ExitUsage, "bad_message", "%v; nothing was sent", err)
	case errors.Is(err, inbox.ErrFull):
		return fail(ExitValidation, "inbox_full", "%v; nothing was sent", err)
	case errors.Is(err, people.ErrBadName):
		return fail(ExitValidation, "bad_name", "your name cannot stand on the people list: %v", err)
	case errors.Is(err, gitref.ErrNoRepo), errors.Is(err, gitref.ErrNoGitRepo):
		return fail(ExitValidation, "no_refs", "%v - messages travel on a git ref and need the board's remote", err)
	case errors.Is(err, gitref.ErrOffline):
		return fail(ExitError, "offline", "%v - nothing was sent; run it again once the remote is reachable", err)
	}
	if errors.Is(err, gitref.ErrRefused) {
		return fail(ExitError, "refused", "%v - nothing was sent", err)
	}
	return fail(ExitError, "error", "%v", err)
}
