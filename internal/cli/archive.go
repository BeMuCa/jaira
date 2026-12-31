package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/spf13/cobra"
)

func newArchiveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive [id]",
		Short: "Take a ticket off the board, or list what has been taken off",
		Long: `Moves a ticket into .jaira/archive/. With no argument, lists the archive.

The file is moved, not deleted. The board exists so you can still answer what a
task was for months later, and on a private board a deleted file is not in git
history to recover from — so this command removes nothing, ever. 'jaira restore'
moves a ticket back.

Before the move, every commit git can find for the ticket is stamped onto it,
best-effort: a ticket with no commits is archived all the same. This works
from any lane; for finished work, 'jaira logbook' files the ticket under the
day it was finished and refuses one that has not reached the terminal lane.

'jaira delete' is the one command that does remove a file, for a ticket that
should never have existed. It asks for the handle typed back first.`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return fail(ExitUsage, "usage", "archive takes at most one ticket id, received %d", len(args))
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()

			if len(args) == 0 {
				names, err := archivedNames(s)
				if err != nil {
					return err
				}
				rejected := archivedRejections(s, names)
				if g.jsonOut {
					// rejected is keyed by file and holds only the rejected
					// ones, so archived stays the list of names it always was.
					byFile := map[string]map[string]string{}
					for n, r := range rejected {
						byFile[n] = rejectionJSON(r)
					}
					return emit(w, map[string]any{"archived": names, "count": len(names), "rejected": byFile})
				}
				if len(names) == 0 {
					fmt.Fprintf(w, "The archive is empty.\n")
					return nil
				}
				for _, n := range names {
					if r, ok := rejected[n]; ok {
						fmt.Fprintf(w, "%s\n    rejected %s\n", n, rejectionLine(r))
						continue
					}
					fmt.Fprintf(w, "%s\n", n)
				}
				fmt.Fprintf(w, "\n%d archived. Bring one back with 'jaira restore <file>'.\n", len(names))
				return nil
			}

			t, err := s.Load(args[0])
			if err != nil {
				return err
			}
			// An archived ticket leaves the board of whoever holds it, so under the
			// mandate it is asked like 'reject'.
			// Asked again on the state that goes.
			holder := func(t *ticket.Ticket) error { return s.MayReassign(t.Assignee, "") }
			if err := holder(t); err != nil {
				return err
			}
			// Stamp what git can find before the ticket leaves the board —
			// the same moment 'jaira logbook' stamps at. Best-effort here:
			// archive has never required commits and must not start
			// refusing because a derivation found nothing.
			if env, _, envErr := loadEnv(s); envErr == nil {
				_, _ = s.StampCommits(t, env.DeriveCommits)
			}
			dst, err := s.ArchiveIf(args[0], holder)
			if err != nil {
				return err
			}
			if g.jsonOut {
				return emit(w, map[string]any{
					"archived": true, "id": t.ID, "handle": ticket.Handle(t.ID),
					"path": dst, "file": filepath.Base(dst),
				})
			}
			fmt.Fprintf(w, "Archived %s  %s\n", ticket.Handle(t.ID), t.Title)
			fmt.Fprintf(w, "Moved to %s — restore it with 'jaira restore %s'.\n",
				filepath.Join(ticket.DirName, ticket.ArchiveSubdir), filepath.Base(dst))
			return nil
		},
	}
	return cmd
}

func newRestoreCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "restore <file>",
		Short: "Put an archived ticket, or a filed milestone, back on the board",
		Long: `Moves a file out of .jaira/archive/ or .jaira/logbook/ and back onto the board,
named by its filename.

A milestone filed with 'jaira logbook <name>' comes back the same way, with its
ticket list and its colour as they were. The "filed" line comes off the file —
that line, not where the file lies, is what keeps a milestone off the board —
and the unmarked file goes back on its ref in the same breath, because until
that happens every other clone goes on hiding it. If either half fails the
restore fails with it rather than reporting a milestone nobody can see.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			// The milestone lock covers the whole restore, not just the
			// unfiling: s.Restore moves the file into .jaira/milestones/
			// itself, and a concurrent 'jaira milestone add' read-modify-
			// writes that same file. A ticket restore takes the lock too —
			// which of the two this is only becomes clear once the file has
			// moved, and ordering a ticket restore behind a milestone write
			// costs nothing.
			unlock, err := s.Lock(milestoneLockName)
			if err != nil {
				return err
			}
			defer unlock()

			if s.RestoresMilestone(args[0]) {
				if err := checkMilestoneRestore(s, args[0]); err != nil {
					return err
				}
			}
			src, dst, err := s.RestoreFrom(args[0])
			if errors.Is(err, ticket.ErrNotLocked) {
				return err
			}
			if err != nil {
				return &codedError{code: ExitNotFound, reason: "not_archived", message: err.Error()}
			}
			restored, err := unfileMilestone(s, src, dst)
			if err != nil {
				return err
			}
			if filepath.Dir(dst) == s.TicketsDir() {
				if err := dropSuggest(s, ticket.IDFromFilename(filepath.Base(dst))); err != nil {
					return fmt.Errorf("%s is back on the board, but its suggest mark could not be taken off: %w", filepath.Base(dst), err)
				}
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{"restored": true, "path": dst, "milestone": restored})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Restored %s to the board.\n", filepath.Base(dst))
			return nil
		},
	}
}

// checkMilestoneRestore refuses a milestone restore before the file leaves
// the logbook, so a refusal has nothing to put back (8TT890). The catch-up
// runs first, as in every milestone write: it clears a stale copy beside a
// renamed file itself. Then one ID in two files on the board refuses, and so
// does a board file that already carries the restored file's ID under any
// name — the restore would make that pair itself, or Migrate would drop an
// old-format file as the older side of it.
//
// The caller holds milestoneLockName.
func checkMilestoneRestore(s *ticket.Store, name string) error {
	if err := refs.CatchUpMilestones(s.Root); err != nil {
		return err
	}
	if err := milestone.CheckTwinFiles(s.Root); err != nil {
		return err
	}
	// By file name, as CheckTwinFiles looks: a file that cannot be read is
	// still a file of that ID, and the pair it makes would refuse only after
	// the move.
	base := filepath.Base(name)
	_, id, _ := milestone.FileIdentity(strings.TrimSuffix(base, ".md"))
	entries, err := os.ReadDir(milestone.Dir(s.Root))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, e := range entries {
		b, ok := strings.CutSuffix(e.Name(), ".md")
		if !ok || e.IsDir() {
			continue
		}
		// An old-format file (<name>.md) counts with the ID its name gives:
		// Migrate would keep the restored copy and drop it.
		_, other, idNamed := milestone.FileIdentity(b)
		if other != id {
			continue
		}
		// A `renamed-to:` marker does not: it is no milestone, and Migrate
		// only deletes it.
		if !idNamed {
			c, err := os.ReadFile(filepath.Join(milestone.Dir(s.Root), e.Name()))
			if err == nil && milestone.RenamedTo(c) != "" {
				continue
			}
		}
		return &codedError{code: ExitNotFound, reason: "not_archived",
			message: fmt.Sprintf("%s is already on the board as %s", base, e.Name())}
	}
	return nil
}

// unfileMilestone takes the "filed" line back off a milestone that has just
// been restored and puts the unmarked file on its ref again, reporting the
// milestone's name if that is what was restored.
//
// Both halves are needed. Without the line removed the milestone is not on the
// board at all — the line is what LoadAll reads; without the ref rewritten the
// ref still says "filed", so every other clone keeps hiding it from the person
// who just asked for it back.
//
// A failure here fails the restore rather than being swallowed: the file has
// been moved back by then, so reporting success would put a milestone nobody
// can see on a board and call it restored.
//
// The caller holds milestoneLockName. It is not taken here because the move
// that puts the file in place happens before this runs and belongs under the
// same lock.
func unfileMilestone(s *ticket.Store, src, dst string) (string, error) {
	if filepath.Base(filepath.Dir(dst)) != ticket.MilestonesSubdir {
		return "", nil
	}
	name, id, _ := milestone.FileIdentity(strings.TrimSuffix(filepath.Base(dst), ".md"))
	moved, err := migrateHeld(s)
	reportMigrated(moved)
	if err != nil {
		return "", err
	}
	ms, err := milestone.Load(s.Root, id)
	if err != nil {
		return "", fmt.Errorf("%s was moved back to %s but could not be read, so it is still filed: %w",
			filepath.Base(dst), milestone.Dir(s.Root), err)
	}
	if ms.Filed() {
		ms.SetStatus("")
		if err := ms.Save(s.Root); err != nil {
			return name, fmt.Errorf("%s was moved back to %s but the %q line could not be taken off it, so it stays off the board: %w",
				filepath.Base(dst), milestone.Dir(s.Root), milestone.StatusFiled, err)
		}
	}
	// Without the unmarked file on its ref every other clone still hides the
	// milestone, and the next write here would take the ref's filed state
	// for the newer one and mark the file again — on no board and in no
	// logbook. So it goes back where it came from, marked, as logbook takes
	// its mark back off when it cannot queue it.
	if err := recordMilestone(ms); err != nil {
		ms.SetStatus(milestone.StatusFiled)
		back := ms.Save(s.Root)
		if back == nil {
			back = os.Rename(ms.Path(s.Root), src)
		}
		if back != nil {
			err = errors.Join(err, back)
		}
		return name, fail(ExitError, "record_failed", "milestone %q was not restored: its ref could not be queued for the remote, so it stays in %s: %v",
			name, filepath.Dir(src), err)
	}
	return name, nil
}

func archivedNames(s *ticket.Store) ([]string, error) {
	entries, err := os.ReadDir(s.ArchiveDir())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// archivedRejections reads the rejection off every archived file that carries
// one. A file that will not parse is listed without one rather than failing
// the listing: the archive is where damaged tickets end up, too.
func archivedRejections(s *ticket.Store, names []string) map[string]ticket.Rejection {
	out := map[string]ticket.Rejection{}
	for _, n := range names {
		t, err := ticket.LoadHeader(filepath.Join(s.ArchiveDir(), n))
		if err != nil || t.Rejected.Kind == "" {
			continue
		}
		out[n] = t.Rejected
	}
	return out
}
