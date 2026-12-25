package cli

import (
	"fmt"
	"github.com/BeMuCa/jaira/core/board"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// isShared reports whether the board is committed rather than local-only.
func isShared(s *ticket.Store) bool {
	return !board.Ignored(s.Root) && hasAttributes(s)
}

func hasAttributes(s *ticket.Store) bool {
	return ticket.Shared(s.Root)
}

func newShareCmd() *cobra.Command {
	var undo bool
	cmd := &cobra.Command{
		Use:   "share",
		Short: "Publish the board so everyone with the repository can see it",
		Long: `Makes the board part of the repository.

A board starts private: 'jaira init' excludes it in .git/info/exclude, so
your tickets are yours alone until you decide otherwise. Publishing is a
decision, not a default — the tool cannot know whether these notes are ready
to be read by whoever can clone this repository.

Publishing stops ignoring .jaira/ (in .git/info/exclude, and in .gitignore
where an older jaira put the entry), writes the .gitattributes that tells git
to merge tickets field by field, and registers the merge driver for this
clone. The tickets themselves are unchanged, so this is a decision you can
reverse with --undo rather than a migration.

The lanes go with the board: the files in .jaira/lanes/, their order and your
edits to them, so a clone runs the lanes you run. Up to 0.7.0 share kept them
out of git with a line in .gitignore. On a board shared back then, run 'jaira
share' once more to publish them, in the clone whose lanes the team should
have: a teammate's own lane files are replaced by them on the next pull, and
'jaira update' there names those that are left over.

You still have to commit. jaira does not commit on your behalf.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()

			// Sharing is a git operation. Saying "the board is now part of the
			// repository" where there is no repository is worse than refusing:
			// it reports a state that does not exist and hands out git commands
			// that cannot work.
			if !(&gitrepo.Repo{Dir: s.Root}).IsRepo() {
				return &codedError{code: ExitValidation, reason: "not_a_repo",
					message: "this directory is not inside a git repository, so there is nothing to share the board through. Run 'git init' first, or keep using the board privately"}
			}

			if undo {
				changed, err := board.AddIgnore(s.Root)
				if err != nil {
					return err
				}
				lanesRemoved, err := board.RemoveLanesIgnore(s.Root)
				if err != nil {
					return err
				}
				milestonesRemoved, err := board.RemoveMilestonesIgnore(s.Root)
				if err != nil {
					return err
				}
				if g.jsonOut {
					return emit(w, map[string]any{"shared": false, "changed": changed, "lanes_ignore_removed": lanesRemoved, "milestones_ignore_removed": milestonesRemoved})
				}
				fmt.Fprintf(w, "The board is private again.\n")
				if changed {
					fmt.Fprintf(w, "Excluded .jaira/ in %s.\n", board.IgnoreFileName(s.Root))
				}
				fmt.Fprintf(w, "\nTickets and lane files already committed stay in history. To take them out of git:\n"+
					"  git rm -r --cached .jaira && git commit -m \"make jaira board private\"\n")
				// info/exclude belongs to this clone. A teammate who pulls that
				// commit has no exclude entry of their own until jaira writes one.
				fmt.Fprintf(w, "\nThe exclude entry is this clone's only. A teammate who keeps the board\n"+
					"runs 'jaira update' once after pulling that commit, or their tickets\n"+
					"show up as untracked files. The pull also deletes the committed files, the\n"+
					"lanes among them, from their clone: they copy .jaira/lanes/ away before it\n"+
					"and back after it, or jaira sets up lanes anew.\n")
				return nil
			}

			// Loaded first: a board that has no lane files yet gets them here,
			// or a clone would set up lanes of its own.
			lanes, err := lane.Load(s.Root)
			if err != nil {
				return err
			}
			// .gitignore before the exclude: one jaira cannot write stops share
			// while the board is still excluded, not halfway with the exclude
			// gone.
			lanesUnignored, err := board.RemoveLanesIgnore(s.Root)
			if err != nil {
				if board.Ignored(s.Root) {
					return fmt.Errorf("the board stays private: %w", err)
				}
				return err
			}
			milestonesIgnored, err := board.AddMilestonesIgnore(s.Root, false)
			if err != nil {
				if board.Ignored(s.Root) {
					return fmt.Errorf("the board stays private: %w", err)
				}
				return err
			}
			unignored, err := board.RemoveIgnore(s.Root)
			if err != nil {
				return err
			}
			attrs, err := writeGitAttributes(s)
			if err != nil {
				return err
			}
			installed, driverErr := ensureMergeDriver(s.Root)
			// RemoveIgnore takes out jaira's own entries only. A rule a person
			// wrote, such as an unanchored .jaira/ in info/exclude that covers
			// every board in the repository, stays, and keeps this one out of git.
			ignoredBy, ignoreErr := board.GitIgnores(s.Root, ".jaira/")
			// The lanes file by file: a rule may name a single one of them.
			keptOut, keptErr := ignoredLaneFiles(s.Root)
			if ignoreErr != nil {
				keptErr = ignoreErr
			}

			// What cannot be told is "unknown", never "not ignored": the key
			// is null then, and ignore_unknown says why.
			var stillIgnored, lanesStill any = ignoredBy != "", len(keptOut) > 0
			unknown := ""
			if ignoreErr != nil {
				stillIgnored = nil
			}
			if keptErr != nil {
				lanesStill, unknown = nil, keptErr.Error()
			}
			lanesGo := keptErr == nil && len(keptOut) == 0
			if g.jsonOut {
				return emit(w, map[string]any{
					"shared": true, "unignored": unignored, "lanes": lanes.IDs(),
					"lanes_ignore_removed": lanesUnignored, "lanes_still_ignored": lanesStill,
					"milestones_ignored":    milestonesIgnored,
					"gitattributes_written": attrs, "merge_driver_installed": installed,
					"still_ignored": stillIgnored, "ignore_unknown": unknown,
				})
			}
			if ignoreErr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "jaira: warning: git could not say whether .jaira/ is still ignored (%s)\n", unknown)
			} else if keptErr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "jaira: warning: a clone may not get this project's lanes (%s)\n", unknown)
			}
			if ignoredBy != "" {
				fmt.Fprintf(cmd.ErrOrStderr(), "jaira: warning: a rule jaira did not write still ignores .jaira/ (%s); "+
					"git will not see the tickets until you remove it by hand\n", ignoredBy)
			} else if len(keptOut) > 0 {
				rule, _ := board.GitIgnores(s.Root, keptOut[0])
				fmt.Fprintf(cmd.ErrOrStderr(), "jaira: warning: a rule jaira did not write keeps lane files out of git (%s): %s; "+
					"a clone does not run the lanes you run until you remove it by hand\n", rule, strings.Join(keptOut, ", "))
			}
			fmt.Fprintf(w, "The board is now part of the repository.\n")
			if unignored {
				fmt.Fprintf(w, "Stopped ignoring .jaira/.\n")
			}
			if lanesUnignored {
				fmt.Fprintf(w, "Took %s out of .gitignore: an older jaira kept the lanes out of git there.\n", board.LanesIgnoreLine)
			}
			if lanesGo {
				fmt.Fprintf(w, "This project's lanes go with the board: %d lane(s) in .jaira/lanes/, with their order and your edits.\n", len(lanes.Lanes))
				if lanesUnignored {
					fmt.Fprintf(w, "Publish them from the clone whose lanes the team should have: %s.\n", lanesReplaceNote)
				}
			}
			fmt.Fprintf(w, "Milestone files stay out of git: %s is ignored, they travel on their refs.\n", board.MilestonesIgnoreLine)
			if attrs {
				fmt.Fprintf(w, "Wrote .jaira/.gitattributes so git merges tickets field by field.\n")
			}
			if driverErr != nil {
				fmt.Fprintf(os.Stderr, "jaira: warning: %v\n", driverErr)
			} else if installed {
				fmt.Fprintf(w, "Registered the merge driver in .git/config for this clone.\n")
			}
			count := 0
			if paths, err := s.Paths(); err == nil {
				count = len(paths)
			}
			publish := fmt.Sprintf("%d ticket(s)", count)
			if lanesGo {
				publish += " and the lanes"
			}
			fmt.Fprintf(w, "\nCommit to publish %s:\n"+
				"  git add .jaira .gitignore && git commit -m \"share jaira board\"\n", publish)
			fmt.Fprintf(w, "\nTeammates then clone, and jaira binds the merge driver on their first command.\n")
			return nil
		},
	}
	cmd.Flags().BoolVar(&undo, "undo", false, "make the board private again")
	return cmd
}

// bindDriverIfShared registers the merge driver whenever the board is a committed,
// shared one and this clone has not bound it yet.
//
// This runs on every command rather than only at init, because the machine that
// needs the driver most is a teammate's: they clone a repository that already
// contains .gitattributes, never run init, and would otherwise get git's
// line-based merge with no indication anything was missing. The committed
// attributes file is the signal that the board is shared, so its presence is what
// triggers binding.
func bindDriverIfShared(s *ticket.Store) {
	if !hasAttributes(s) {
		return
	}
	// Without a repository there is nothing to merge and nothing to configure.
	// Warning about a merge driver on every single command in a directory that
	// is not under git is noise about a feature that cannot apply. Probe asks
	// git both things in one process: this runs on every command.
	if inRepo, ignored := board.Probe(s.Root); ignored || !inRepo {
		return
	}
	installed, err := ensureMergeDriver(s.Root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "jaira: warning: %v\n", err)
		fmt.Fprintf(os.Stderr, "jaira: ticket merges will fall back to git's line-based merge\n")
		return
	}
	if installed {
		fmt.Fprintf(os.Stderr, "jaira: registered the field-aware merge driver for this clone\n")
	}
}
