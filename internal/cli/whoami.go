package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitref"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// newWhoamiCmd exists because the ownership rail compares strings and a person
// is several. When a move is refused with "belongs to <someone>" and that
// someone is you under another name, nothing else on the board would tell you
// which name jaira thinks you have.
//
// It answers the git half of the same question too — which remote this board
// uses, whether tickets travel on refs at all, and how many are lying on this
// disk only. Both halves are "what does jaira think about this environment
// before I start": the identity decides whose tickets these are, the remote
// decides where they go. Keeping them in one command is also what keeps this
// tool small; a second 'status' would be a second place to look for one answer.
func newWhoamiCmd() *cobra.Command {
	var names nameFlags
	cmd := &cobra.Command{
		Use:   "whoami",
		Short: "Show the identity jaira acts as, and the state of this board; --set chooses your name",
		Long: `Prints the name jaira attributes work to, followed by every other string it
treats as the same person: git's user.email as well as user.name, plus anything
listed in the alias file. With JAIRA_USER set, only that name and its names
in the board's people list count: git's email and the alias file belong to the
checkout's owner, who may be somebody else.

A ticket assigned under a name that is not in this list is somebody else's as
far as the gates are concerned, and moving it will be refused. Add the name to
the alias file rather than passing --force to every move — under JAIRA_USER,
with 'jaira people alias'.

--set <name> chooses the name jaira shows for you: on your tickets, in the chat
and in 'jaira people'. You choose it once per computer and it holds in every
repository on it; git's user.name is only offered. It is kept in ~/.jaira/name.
The board's people list gets it too, with a random user id of this computer
(~/.jaira/user-id), by which the list knows you again under any git name, and
with git's user.name as an alias. Tickets written before are shown under the new
name without being rewritten.

Where a board's list already has that name, --set exits 3 and says so: --join
says that person is you, for a second computer, and --here <name> gives you
another name on this board only. --here also keeps the name you have here after
you changed the one of the computer.

The message key of this computer goes to that line with you. Keys of other
computers stay where they are, and the answer names them: only a command on the
computer a key belongs to takes it to another line. While your key stands on a
line with somebody else's user id, jaira asks whether that is you, and you go on
under that line until you say.

The user id proves nothing: whoever may push to the repository can write any id
into the list. jaira allows nothing because of one.

At a terminal, 'jaira', 'jaira board' and 'jaira init' ask what is open about
your name, and an empty answer goes on and is asked again next time. An agent is
never asked: 'jaira next', 'resume' and 'claim' print a line on stderr telling it
to ask you.

Inside a board it also prints where tickets go: the remote this board uses and
where that name came from, the remotes this repository actually has, whether
tickets travel on refs or stay as files, and how many tickets exist on this disk
only. A board that has quietly stopped carrying tickets on refs says so here,
before a ticket is written rather than after.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if names.given(cmd) {
				return names.run(cmd)
			}
			// A store is a bonus, never a requirement: whoami has always
			// answered outside a board and must keep doing so. Opened before
			// the names are read: in a fresh clone that brings the people list.
			st := boardState(cmd.ErrOrStderr())

			me := identity()
			aliases := coreidentity.Aliases(g.dir)
			path := coreidentity.AliasesPath()

			if g.jsonOut {
				payload := map[string]any{
					"identity": me, "aliases": aliases, "alias_file": path,
					"alias_file_read": !coreidentity.ByEnv(),
					"name":            coreidentity.MachineName(), "name_file": coreidentity.NamePath(),
				}
				if st != nil {
					payload["board"] = st.Root
					// Outside a git repository there is no remote to name, so
					// the JSON names none either — the text above this dropped
					// the same two rows, and one command must not answer the
					// question two ways. "remotes" stays, always as a list: a
					// consumer iterating it would break on a null.
					if st.InRepo {
						payload["remote"] = st.Remote
						payload["remote_source"] = st.Source
					}
					payload["remotes"] = st.Remotes
					payload["ref_mode"] = st.RefMode
					if st.Reason != "" {
						payload["ref_mode_reason"] = st.Reason
					}
					payload["file_only"] = st.FileOnly
				}
				return emit(cmd.OutOrStdout(), payload)
			}
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "Acting as:   %s\n", me)
			for i, a := range aliases {
				if i == 0 {
					continue // the canonical name, already printed above
				}
				fmt.Fprintf(w, "Also me:     %s\n", a)
			}
			if path != "" && coreidentity.ByEnv() {
				path += " (not read under JAIRA_USER)"
			}
			fmt.Fprintf(w, "Alias file:  %s\n", dash(path))
			if name := coreidentity.MachineName(); name != "" {
				fmt.Fprintf(w, "Chosen name: %s (%s)\n", name, coreidentity.NamePath())
				switch q := askedHere(g.dir); q.Ask {
				case askIfLine:
					fmt.Fprintf(w, "             not used here: your message key is on the line %q of this board's people list%s. Is that you?\n", q.Here, alsoCalled(g.dir, q.Here))
					fmt.Fprintf(w, "             %s\n", lineAnswers(q))
				case askIfYou:
					fmt.Fprintf(w, "             not used here: %q is on this board's people list%s. Is that you?\n", q.Here, alsoCalled(g.dir, q.Here))
					fmt.Fprintf(w, "             yes: jaira whoami --join, no: jaira whoami --here <another name>\n")
				}
			}
			if !coreidentity.ByEnv() {
				list, git := coreidentity.Lookup(g.dir)
				for _, name := range list.Elsewhere(git) {
					fmt.Fprintf(w, "Your key:    %s\n", elsewhereLine(name))
				}
			}
			if st == nil {
				return nil
			}
			fmt.Fprintf(w, "Board:       %s\n", st.Root)
			// A directory that is no git repository has no remote and no list
			// of remotes, and printing 'origin' and '—' there invents a missing
			// remote as the problem. 'jaira create' stopped naming one here
			// after the same finding; these two rows are the other half of it.
			if st.InRepo {
				fmt.Fprintf(w, "Remote:      %s (%s)\n", st.Remote, st.Source)
				fmt.Fprintf(w, "Remotes:     %s\n", dash(strings.Join(st.Remotes, ", ")))
			}
			if st.RefMode {
				fmt.Fprintf(w, "Ref mode:    yes — new tickets travel on their refs\n")
			} else {
				fmt.Fprintf(w, "Ref mode:    no — new tickets stay as files here\n")
				fmt.Fprintf(w, "             %s\n", st.Reason)
			}
			fmt.Fprintf(w, "File only:   %d %s on this disk and on no ref\n", st.FileOnly, plural(st.FileOnly, "ticket"))
			return nil
		},
	}
	cmd.Flags().StringVar(&names.set, "set", "", "the name jaira shows for you on every board of this computer")
	cmd.Flags().StringVar(&names.here, "here", "", "your name on this board only")
	cmd.Flags().BoolVar(&names.join, "join", false, "the person this board's people list has under your name is you")
	cmd.Flags().BoolVar(&names.ask, "ask", false, "ask for the name at the terminal, as the installer does; without one, say how to set it")
	cmd.MarkFlagsMutuallyExclusive("set", "here", "ask")
	cmd.MarkFlagsMutuallyExclusive("join", "here", "ask")
	return cmd
}

// boardGit is the git side of this board, gathered in one place so the text and
// the JSON cannot disagree about it.
type boardGit struct {
	Root     string
	InRepo   bool
	Remote   string
	Source   string
	Remotes  []string
	RefMode  bool
	Reason   string
	FileOnly int
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// boardState collects the four facts, or nil when there is no board here.
func boardState(errw io.Writer) *boardGit {
	s, err := openStore()
	if err != nil {
		return nil
	}
	// The name comes off the repo this process actually talks to, never from a
	// second walk down the ladder: whoami exists to say which remote is used,
	// and a command that re-derived it could name a different one than the code
	// that fails. Only the step of the ladder that answered is asked for
	// separately, because the resolved Repo does not carry it.
	_, source := settings.Load().RemoteSourceFor(s.Root)
	name := gitref.DefaultRemote
	if refs != nil && refs.Repo != nil {
		name = refs.Repo.RemoteName()
	}
	st := &boardGit{
		Root:   s.Root,
		InRepo: true,
		Remote: name,
		Source: source,
		// Never nil: this list is printed and handed out as JSON, and a null
		// where a list belongs breaks the consumer that iterates it.
		Remotes: append([]string{}, gitref.Remotes(s.Root)...),
	}
	if err := refs.Usable(); err != nil {
		st.Reason = noRefReason(err)
		// canReachARef is the same question 'jaira create' asks before it
		// advises a way back: false means no repository here at all, or no git
		// to ask — and then there is no remote and no list of remotes to
		// report, only invented ones.
		st.InRepo = canReachARef(err)
	} else {
		st.RefMode = true
	}
	st.FileOnly = fileOnlyCount(s, st.RefMode, errw)
	return st
}

// fileOnlyCount counts the tickets that exist as a file here and on no ref.
//
// Counted from the files rather than from the board, because that is the number
// that matters: on a board carrying tickets on refs a file is a ticket somebody
// pulled into work, and on a board that lost its remote every file is a ticket
// nobody else can see.
// onRefs comes from the caller rather than being asked for again: boardState
// has just decided it, and one command answering "does this board carry tickets
// on refs" twice is one command that can answer it two ways.
func fileOnlyCount(s *ticket.Store, onRefs bool, errw io.Writer) int {
	paths, err := s.Paths()
	if err != nil {
		return 0
	}
	onRef := map[string]bool{}
	if onRefs {
		ids, err := refs.Repo.List()
		if err != nil {
			// Read as "no refs", every file here would count as file-only.
			// The count reads 0 then, and the warning is what says it is not
			// a real answer.
			fmt.Fprintf(errw, "jaira: warning: could not count the tickets that are on no ref: %v\n", err)
			return 0
		}
		for _, id := range ids {
			onRef[id] = true
		}
	}
	n := 0
	for _, p := range paths {
		if !onRef[ticket.IDFromFilename(filepath.Base(p))] {
			n++
		}
	}
	return n
}
