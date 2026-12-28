package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// newLanesDiffCmd shows what the shipped version of a lane gained since the
// version this board's copy was made from. It leaves the person's own edits
// out: a diff of the file on disk against the shipped one would show both
// mixed, and nobody could tell which side a line is missing from.
func newLanesDiffCmd() *cobra.Command {
	var boardName string
	cmd := &cobra.Command{
		Use:   "diff <id>",
		Short: "Show what changed in the shipped version of a lane since the one this board's copy was made from",
		Long: `Prints, as a patch, what jaira changed in the named lane since the version
this board's copy was made from. Your own edits are not in it. No lane is
written; the patch is also kept in a file outside the repository.

The copy records no version, so it is taken to come from the release whose text
is closest to it. With nothing newer to show, the command says so on stderr and
prints no patch.

To take the change over and keep your edits, paste the git apply command printed
on stderr; it reads that file. Where the file cannot be written, a warning takes
the command's place and the patch is printed all the same. Where git refuses
because you edited the same lines, copy the lines by hand.
'jaira lanes use <id> --force' replaces the whole copy on today's board instead,
your edits included.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			lanes, err := boardLanes(s, boardName)
			if err != nil {
				return err
			}
			// boardLanes has refused a malformed name already.
			boardName, _ = lane.NormalizeBoard(boardName)
			shown := boardName
			if shown == "" {
				shown = lane.DefaultBoardName
			}
			l, ok := lanes.Get(args[0])
			if !ok {
				return fail(ExitUsage, "no_such_lane", "no lane %q on board %s; it has: %v", args[0], shown, lanes.IDs())
			}
			have, err := lane.Bytes(l)
			if err != nil {
				return err
			}
			want, err := lane.ShippedVersion(l.ID)
			if err != nil {
				return err
			}
			if want == nil {
				return fail(ExitUsage, "not_shipped", "lane %q is not one jaira ships, so there is nothing to compare it with", l.ID)
			}
			from, err := lane.Origin(l.ID, have, want)
			if err != nil {
				return err
			}
			var patch, file string
			var keepErr error
			root, path, inGit := gitrepo.Locate(l.Source)
			if !inGit {
				root, path = s.Root, l.ID+".md"
				if rel, err := filepath.Rel(s.Root, l.Source); err == nil {
					path = filepath.ToSlash(rel)
				}
			}
			if from != nil {
				// git apply matches line ends, so the patch carries the file's.
				if mostlyCRLF(have) {
					from, want = toCRLF(from), toCRLF(want)
				}
				if patch, err = gitrepo.TextDiff(path, from, want); err != nil {
					return err
				}
				file, keepErr = keepPatch(s, shown, l.ID, patch)
			}
			w := cmd.OutOrStdout()
			if !g.jsonOut {
				fmt.Fprint(w, patch)
			}
			switch {
			case keepErr != nil:
				// The patch is what was asked for; a state directory that
				// cannot be written costs only the command that reads it there.
				fmt.Fprintf(os.Stderr, "jaira: warning: the patch could not be kept in a file, so there is no git apply command to paste: %v\n", keepErr)
			case g.jsonOut:
			case from == nil:
				fmt.Fprintf(os.Stderr, "jaira: no newer version ships for lane %s of board %s\n", l.ID, shown)
			default:
				// From the file, not through a pipe: Windows PowerShell re-encodes
				// what it pipes, and a dash would reach the lane as "???". With -C:
				// git apply leaves out paths outside its directory and still exits
				// 0. Double quotes are the ones sh, cmd.exe and PowerShell share; a
				// path with a double quote, $ or backtick in it has to be quoted by
				// hand.
				fmt.Fprintf(os.Stderr, "jaira: to take this over and keep your edits: git -C \"%s\" apply \"%s\"\n", filepath.ToSlash(root), file)
			}
			if g.jsonOut {
				return emit(w, map[string]any{"lane": l.ID, "board": boardName, "path": l.Source, "newer": from != nil, "diff": patch, "patch_file": file})
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&boardName, "board", "", boardFlagUsage)
	return cmd
}

// keepPatch writes the patch beside this working tree's other state, outside
// the repository, one file per lane, and returns its absolute path with slashes,
// which git reads on every system.
func keepPatch(s *ticket.Store, board, id, patch string) (string, error) {
	file, err := filepath.Abs(filepath.Join(s.StateDir(), "lanes-diff", board+"."+id+".patch"))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return "", err
	}
	if err := ticket.WriteAtomic(file, []byte(patch)); err != nil {
		return "", err
	}
	return filepath.ToSlash(file), nil
}

// mostlyCRLF goes by the line end most lines have: one stray CR must not turn
// the whole patch.
func mostlyCRLF(b []byte) bool {
	return 2*bytes.Count(b, []byte("\r\n")) > bytes.Count(b, []byte("\n"))
}

func toCRLF(b []byte) []byte {
	return bytes.ReplaceAll(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")), []byte("\n"), []byte("\r\n"))
}
