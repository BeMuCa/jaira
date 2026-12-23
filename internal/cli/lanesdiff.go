package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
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
this board's copy was made from. Your own edits are not in it. Nothing is
written.

The copy records no version, so it is taken to come from the release whose text
is closest to it. With nothing newer to show, the command says so on stderr and
prints no patch.

To take the change over and keep your edits, pipe it into git apply at the root
of the repository; the command to paste is printed on stderr. Where git refuses because you edited the same lines, copy the lines by hand.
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
			var patch string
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
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, map[string]any{"lane": l.ID, "board": boardName, "path": l.Source, "newer": from != nil, "diff": patch})
			}
			if from == nil {
				fmt.Fprintf(os.Stderr, "jaira: no newer version ships for lane %s of board %s\n", l.ID, shown)
				return nil
			}
			fmt.Fprint(w, patch)
			// Both halves with -C: pasted elsewhere, jaira would read another
			// board, and git apply leaves out paths outside its directory and
			// still exits 0.
			flag := ""
			if boardName != "" {
				flag = " --board " + boardName
			}
			fmt.Fprintf(os.Stderr, "jaira: to take this over and keep your edits: jaira -C %s lanes diff %s%s | git -C %s apply\n",
				singleQuote(s.Root), l.ID, flag, singleQuote(root))
			return nil
		},
	}
	cmd.Flags().StringVar(&boardName, "board", "", boardFlagUsage)
	return cmd
}

// mostlyCRLF goes by the line end most lines have: one stray CR must not turn
// the whole patch.
func mostlyCRLF(b []byte) bool {
	return 2*bytes.Count(b, []byte("\r\n")) > bytes.Count(b, []byte("\n"))
}

func toCRLF(b []byte) []byte {
	return bytes.ReplaceAll(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")), []byte("\n"), []byte("\r\n"))
}

// singleQuote quotes a path for pasting. Not shellQuote: its $'...' is bash's
// alone, and plain sh and PowerShell take the $ as part of the path.
func singleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
