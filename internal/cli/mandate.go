package cli

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/away"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

func newMandateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mandate [on|off]",
		Short: "Let the teamlead accept and merge your tickets while you are away",
		Long: `Says for this project whether the teamlead may finish work for you while you are
away: accept a ticket (signoff to done), open its pull request and merge it, none
of it with --force. Off unless you turn it on; without on or off it is only read.

  jaira mandate on     may accept and merge while you are away
  jaira mandate off    waits for you, as without it

It acts only while you are away by your own word: 'jaira away' typed at a
terminal, pressed in the cockpit, written there as a message of its own ("I'm
away"), or set on an unlocked device in 'jaira web'. An 'away' an agent set keeps
the teamlead quiet and allows nothing. You are back, and it is over; the setting
stays for the next time.

Still asked of every ticket: a definition of done that is met, a review by a
fresh agent without a blocker, no open question, and at the merge a green CI on
the last commit. Tickets of somebody else are not touched; the
shared people list adds no names to yours here. The ticket says
"` + ticket.AcceptedAwayText + `", and 'jaira back' names them all.

Only a person turns it on, at a terminal, in the cockpit or on an unlocked device;
an agent is refused. Anybody may turn it off. It lies beside 'jaira away', on this
computer alone.`,
		Args: maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := awayProject()
			if len(args) == 1 {
				if args[0] != "on" && args[0] != "off" {
					return fail(ExitUsage, "usage", "mandate: %q is neither on nor off", args[0])
				}
				if args[0] == "on" && !byPerson() {
					return fail(ExitValidation, "person_only",
						"only the person turns the mandate on: 'jaira mandate on' at a terminal, the cockpit's Overview, or an unlocked device in 'jaira web'")
				}
				if err := away.SetMandate(settings.Home(), root, args[0] == "on"); err != nil {
					return err
				}
			}
			s, err := away.Of(settings.Home(), root)
			if err != nil {
				return err
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{"project": root, "mandate": s.Mandate, "acts": s.IsActing()})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", web.ProjectNames([]string{root})[0], mandateLine(s))
			return nil
		},
	}
}

// mandateLine says for a person whether the mandate counts now, and if not, why.
func mandateLine(s away.Stand) string {
	switch {
	case !s.Mandate:
		return "The teamlead accepts nothing for you."
	case s.IsActing():
		return "The teamlead accepts and merges your tickets until you are back."
	case s.State == away.Away:
		return "The teamlead may accept for you, but an agent set 'away': it counts once you say so yourself."
	}
	return "The teamlead may accept for you once you are away."
}

// pressedEnv is what the cockpit sets on a command the person's own press or message
// started: it has no terminal to show for it.
const pressedEnv = "JAIRA_PRESSED_BY_PERSON"

// byPerson reports whether the person runs this command. Agent and person are one
// user of this computer, so this keeps out an agent that does what agents do, not
// one that forges its environment: that one could as well edit the file.
func byPerson() bool {
	return !forAgent() && (atATerminal() || os.Getenv(pressedEnv) == "1")
}

// actsForPerson reports whether a move or a merge made here is the teamlead's under
// the mandate. A person at the keyboard decides by their own hand, as ever.
func actsForPerson(s *ticket.Store) bool {
	if byPerson() {
		return false
	}
	now, err := away.Of(settings.Home(), project.Board(s.Root))
	return err == nil && now.IsActing()
}

// keepsOwner refuses an agent, while the mandate is on, to take a ticket off somebody
// else, onto the person or onto nobody: the mandate would then accept it for them.
// isPerson says whether the write is the person's own.
func keepsOwner(s *ticket.Store, isPerson func() bool) func(before, after string) error {
	return func(before, after string) error {
		if strings.TrimSpace(before) == "" || isPerson() {
			return nil
		}
		own := coreidentity.Own(s.Root)
		isOwn := func(name string) bool {
			return slices.ContainsFunc(own, func(n string) bool { return coreidentity.Same(n, name) })
		}
		if isOwn(before) || strings.TrimSpace(after) != "" && !isOwn(after) && !coreidentity.IsMe(s.Root, after) {
			return nil
		}
		now, err := away.Of(settings.Home(), project.Board(s.Root))
		if err != nil || !now.Mandate {
			return nil // unreadable is no mandate either
		}
		return fail(ExitValidation, "not_owner",
			"the ticket belongs to %s, and while 'jaira mandate' is on no agent takes a ticket off somebody else: the person does it at a terminal or on the page of an unlocked device, or turns the mandate off first; if %s is a name of theirs too, they add it as a line to ~/.jaira/identity",
			shownName(before), strings.TrimSpace(before))
	}
}

// journalAccepted keeps for the person's return that the teamlead accepted t.
func journalAccepted(s *ticket.Store, t *ticket.Ticket) error {
	j, err := journal.Of(s)
	if err != nil {
		return err
	}
	return j.Add(journal.Entry{At: t.AcceptedAway, Kind: journal.Accepted, Tickets: []string{ticket.Handle(t.ID)}, Text: t.Title, By: s.Actor})
}
