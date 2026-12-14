package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/board"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/release"
	"github.com/BeMuCa/jaira/core/ticket"
)

// updateInProgress suppresses nudgeIfStale while 'jaira update' itself is
// running: it is the fix the nudge points at, so it must not nag about
// itself.
var updateInProgress bool

// nudgeIfStale prints one line on stderr, once per board and binary version,
// when the running binary is newer than the version stamped on this board.
// The "nudged" marker beside the version stamp remembers it was shown; after
// that the staleness surfaces only through 'jaira update' itself, which
// reports the previous version and what changed. It is the same hook
// bindDriverIfShared (internal/cli/share.go) uses for "this clone needs
// one-time setup" on the one path every command takes.
//
// A dev build's version says nothing about what is actually in it, so it
// never nudges: nagging a developer about their own build on every invocation
// would be pure noise. This writes to os.Stderr directly rather than through
// cmd's streams, matching bindDriverIfShared, because it must reach the
// terminal and keep stdout free for the payload an agent parses. A --json
// call (quiet) is a program, not a person: it neither prints the hint nor
// marks it shown, so the next plain call still shows it.
//
// Whether a newer *release* is published is a separate question this
// function deliberately does not answer: that lives in the TUI's persistent
// version indicator (internal/tui) instead, so CLI commands — the surface
// agents and scripts drive — stay silent about it. See core/selfupdate/
// cache.go for the cache both surfaces would read if a CLI-side nudge were
// ever wanted again.
func nudgeIfStale(s *ticket.Store, quiet bool) {
	if release.Current == "dev" || updateInProgress || quiet {
		return
	}
	dir := s.StateDir()
	if _, err := os.ReadDir(dir); err != nil && !os.IsNotExist(err) {
		// A state directory that exists but cannot be read (permissions) must
		// not turn every command into a failure over a nudge that is not
		// itself the point. A directory that simply does not exist yet is a
		// normal, unstamped board and still falls through to nudge below.
		return
	}
	if release.Stamped(dir) == release.Current {
		return
	}
	if release.Nudged(dir) == release.Current {
		return
	}
	fmt.Fprintf(os.Stderr, "jaira: this board was set up by an older version of jaira — run 'jaira update' to bring it up to date\n")
	// A marker that cannot be written only means the hint shows again.
	_ = release.MarkNudged(dir)
}

func newUpdateCmd() *cobra.Command {
	var agentFile string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Re-apply this repository's jaira setup",
		Long: `Regenerates the jaira section in AGENTS.md/CLAUDE.md for this board's
current lanes, and prints what changed since the version that last ran it
here.

--agent-file picks where that section lives: agents (AGENTS.md), claude
(CLAUDE.md) or both. The section is taken out of the other file, and the
choice holds from then on, because jaira writes only into the files that
already carry the section. Claude Code reads AGENTS.md only where there is no
CLAUDE.md, so 'agents' deletes a CLAUDE.md left empty and puts an
'@AGENTS.md' import into one that still holds anything else.

It does not touch .gitignore. 'jaira init' makes a new board private; whether
this board is shared is a decision already taken, and re-adding the ignore
entry to a shared board would silently stop new tickets reaching teammates.

This neither downloads anything nor upgrades the jaira binary itself; it
brings a board's own setup up to date with whichever binary you already have
installed.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			switch agentFile {
			case "", board.AgentFileAgents, board.AgentFileClaude, board.AgentFileBoth:
			default:
				return fail(ExitValidation, "bad_agent_file",
					"--agent-file %q: want agents, claude or both", agentFile)
			}
			updateInProgress = true
			defer func() { updateInProgress = false }()
			s, err := openStore()
			if err != nil {
				return err
			}

			previous := release.Stamped(s.StateDir())
			notes := release.Since(previous)

			// Re-generated with this board's current lanes: adopting a lane is
			// exactly when the note stops matching the board.
			boardLanes, _ := lane.Load(s.Root)
			var notesWritten []string
			var noteErr error
			if agentFile != "" {
				notesWritten, noteErr = board.ChooseAgentFiles(s.Root, agentFile, boardLanes.Facts())
			} else {
				notesWritten, noteErr = board.AnnounceInAgentFiles(s.Root, boardLanes.Facts())
			}
			if noteErr != nil {
				return fail(ExitError, "prepare_failed", "could not update an agent instruction file: %v", noteErr)
			}
			// Stamp last: if the note had failed, the board would not actually
			// be prepared by this version, and must not claim to be.
			if err := release.Stamp(s.StateDir()); err != nil {
				return err
			}

			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, map[string]any{
					"root": s.Root, "version": release.Current, "previous": previous,
					"agent_notes": notesWritten,
					"notes":       entriesJSON(notes),
				})
			}

			if line := announceLine(notesWritten); line != "" {
				fmt.Fprint(w, line)
			}
			if len(notes) == 0 {
				fmt.Fprintf(w, "\nNothing has changed since the version that last set this board up.\n")
				return nil
			}
			fmt.Fprintf(w, "\nWhat's changed since then:\n")
			for _, e := range notes {
				fmt.Fprintf(w, "\n%s\n", e.Version)
				for _, c := range e.Changes {
					fmt.Fprintf(w, "  - %s\n", c)
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&agentFile, "agent-file", "", "where the jaira section lives: agents (AGENTS.md), claude (CLAUDE.md) or both")
	return cmd
}

// entriesJSON renders release entries as the plain maps emit() serializes,
// rather than exporting release.Entry's field names into the JSON contract.
func entriesJSON(entries []release.Entry) []map[string]any {
	out := make([]map[string]any, 0, len(entries))
	for _, e := range entries {
		out = append(out, map[string]any{"version": e.Version, "changes": e.Changes})
	}
	return out
}
