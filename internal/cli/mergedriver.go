package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/merge"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
)

const mergeDriverName = ticket.MergeDriverName

func newMergeDriverCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:    "merge-driver <base> <ours> <theirs>",
		Short:  "Internal: three-way merge for ticket files, invoked by git",
		Hidden: true,
		Args:   exactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			basePath, oursPath, theirsPath := args[0], args[1], args[2]

			read := func(p string) ([]byte, error) {
				b, err := os.ReadFile(p)
				if err != nil {
					return nil, fmt.Errorf("merge-driver: %w", err)
				}
				return b, nil
			}
			base, err := read(basePath)
			if err != nil {
				return err
			}
			ours, err := read(oursPath)
			if err != nil {
				return err
			}
			theirs, err := read(theirsPath)
			if err != nil {
				return err
			}

			// Git invokes the merge driver with the working tree as cwd, but there
			// is no Store here — only three file paths — so the root has to be
			// discovered rather than taken from one already in hand.
			// Progress is measured in the ticket's own board's lanes: a lane
			// of another board is unknown to today's, and an id both boards
			// carry may sit in a different place on each.
			lanes, err := lane.LoadBoard(bestEffortRoot(), merge.BoardOf(ours))
			if err != nil {
				return err
			}
			res, err := merge.Merge(base, ours, theirs, lanes)
			if err != nil {
				// A merge driver that errors makes git fall back to reporting a
				// conflict, which is the safe outcome — but say why on stderr.
				fmt.Fprintf(os.Stderr, "jaira merge-driver: %v\n", err)
				return &codedError{code: 1, reason: "merge_failed", message: err.Error()}
			}

			// Git takes the merged result from the "ours" path.
			if err := os.WriteFile(oursPath, res.Merged, 0o644); err != nil {
				return err
			}
			for _, n := range res.Notes {
				fmt.Fprintf(os.Stderr, "jaira: merged %s\n", n)
			}
			if !res.Clean() {
				fmt.Fprintf(os.Stderr, "jaira: %s\n", merge.RenderConflicts(res.Conflicts))
				// A non-zero exit tells git the merge is unresolved.
				return &codedError{
					code:    1,
					reason:  "merge_conflict",
					message: fmt.Sprintf("%d field(s) need manual resolution", len(res.Conflicts)),
				}
			}
			return nil
		},
	}
	return cmd
}

// ensureMergeDriver registers the driver for this clone if it is not already
// registered, and reports whether it did.
//
// Registration cannot travel with the repository: git deliberately does not let a
// clone configure an executable that the cloning user has not opted into. The
// pattern in .gitattributes is committed, but pointing that pattern at a program
// is a local decision — so the tool makes it on first use and says so out loud
// rather than modifying git configuration silently.
func ensureMergeDriver(root string) (installed bool, err error) {
	key := "merge." + mergeDriverName + ".driver"
	out, err := exec.Command("git", "-C", root, "config", "--local", "--get", key).Output()
	if err == nil && strings.TrimSpace(string(out)) != "" {
		return false, nil
	}

	self, err := os.Executable()
	if err != nil || self == "" {
		self = "jaira"
	}
	driver := fmt.Sprintf("%q merge-driver %%O %%A %%B", self)
	if err := exec.Command("git", "-C", root, "config", "--local", key, driver).Run(); err != nil {
		return false, fmt.Errorf("could not register the git merge driver: %w", err)
	}
	if err := exec.Command("git", "-C", root, "config", "--local",
		"merge."+mergeDriverName+".name", "jaira field-aware ticket merge").Run(); err != nil {
		return true, nil // cosmetic only
	}
	return true, nil
}

// tagsUnionLine merges the tag registry with git's own union driver rather than
// jaira's: the file is one independent line per tag, so keeping both sides is
// always the right answer and needs no field awareness.
//
// Union can leave two lines for one tag when both sides recolour it. That is
// harmless by construction: Load reads the file top to bottom and lets the last
// entry win, and Set rewrites that same last line — so the duplicate resolves
// itself the next time anybody touches the tag, and until then the file says one
// colour.
//
// The pattern is anchored with a leading slash. Unanchored, "tags" is a
// gitattributes glob that matches a file called tags at any depth below the
// file's directory — so .jaira/tickets/tags and .jaira/logbook/<any>/tags would
// have claimed union too, which git check-attr confirms.
var tagsUnionLine = fmt.Sprintf("/%s merge=union\n", tag.FileName)

// lanesEOLLine keeps the lane files LF in every clone. Git on Windows checks
// text out with CRLF by default, and jaira tells a lane it shipped from one a
// person edited byte by byte: with CRLF every lane would count as edited and
// 'jaira update --lanes' would leave it behind for good.
const lanesEOLLine = "lanes/* text eol=lf\n"

// writeGitAttributes points the committed attributes file at the driver, so a
// teammate's clone knows which files want structural merging.
//
// The lines are checked for separately. A board set up before the tag
// registry existed already names the ticket driver, and a single "is anything
// configured" test would leave it without the union line for good.
func writeGitAttributes(s *ticket.Store) (changed bool, err error) {
	path := filepath.Join(s.Root, ticket.DirName, ".gitattributes")
	want := fmt.Sprintf("%s/*.md merge=%s\n", ticket.TicketsSubdir, mergeDriverName)
	header := "# Ticket files are merged field by field by the jaira merge driver.\n" +
		"# Without it, two people moving the same ticket collide on the status line.\n" +
		"# The tag registry is one line per tag, so union — keeping both sides — is\n" +
		"# always right there.\n" +
		"# Lane files stay LF everywhere: jaira compares them byte by byte.\n"

	existing, readErr := os.ReadFile(path)
	if readErr != nil {
		if err := os.WriteFile(path, []byte(header+want+tagsUnionLine+lanesEOLLine), 0o644); err != nil {
			return false, err
		}
		return true, nil
	}

	// Normalised before it is tested, not after. A hand-edited file whose last
	// line is the one we are looking for but carries no trailing newline still
	// contains it — and appending to that file, which is where the newline used
	// to be added, wrote the same line a second time.
	body := string(existing)
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}

	var missing string
	// The driver name rather than the whole line: a board may have written a
	// different path pattern for it, and re-adding ours would leave two rules
	// where one is already doing the job. The union line has no such history,
	// so it is matched exactly — an unanchored one is a different rule, not
	// this one.
	if !strings.Contains(body, "merge="+mergeDriverName) {
		missing += want
	}
	// Without its line ending: a clone on Windows holds this file with CRLF.
	for _, line := range []string{tagsUnionLine, lanesEOLLine} {
		if !strings.Contains(body, strings.TrimSuffix(line, "\n")) {
			missing += line
		}
	}
	if missing == "" {
		return false, nil
	}
	if err := os.WriteFile(path, []byte(body+missing), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

// conflictsOf reads the open conflicts of a ticket. A merge-conflicts value
// that is not a list still marks it (outbox.Held holds it); the parked keys
// then say which fields are open.
func conflictsOf(d *ticket.Doc) (fields []string, marked, unreadable bool) {
	fields, err := d.List(merge.FieldConflicts)
	if err == nil {
		return fields, len(fields) > 0, false
	}
	for _, k := range d.Keys() {
		if f, ok := strings.CutPrefix(k, "conflict-theirs-"); ok {
			fields = append(fields, f)
		}
	}
	return fields, true, true
}

func newResolveCmd() *cobra.Command {
	var takeOurs, takeTheirs bool
	cmd := &cobra.Command{
		Use:   "resolve <id>",
		Short: "Settle the fields a merge could not resolve",
		Long: `Shows the fields git could not merge, and can settle them.

Most concurrent edits never reach this command: lanes, dependencies and commit
lists are merged structurally. What lands here is the case no rule can settle —
two people rewriting the same prose or the same body.

The ticket stays valid YAML while a conflict is outstanding, so the board keeps
working. The losing value is parked in a conflict-theirs-<field> key
(conflict-theirs-body for the body) rather than being discarded. While a
conflict is open the ticket is not sent to the remote; settling it releases it.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if takeOurs && takeTheirs {
				return fail(ExitUsage, "usage", "--take-ours and --take-theirs keep different values; pass one")
			}
			s, err := openStore()
			if err != nil {
				return err
			}
			t, err := s.Load(args[0])
			if err != nil {
				return err
			}
			h := ticket.Handle(t.ID)
			fields, marked, unreadable := conflictsOf(t.Doc())
			if !marked && refs != nil {
				// Marks taken out by hand: the queued write still has them
				// and holds the ticket until the file is recorded again.
				if e, ok := refs.Pending(t.ID); ok && len(e.Held()) > 0 {
					if _, err := s.Mutate(t.ID, func(t *ticket.Ticket) error {
						if _, marked, _ := conflictsOf(t.Doc()); marked {
							return fmt.Errorf("%s got a conflict while being released; nothing was released, run resolve again", h)
						}
						return nil
					}); err != nil {
						return err
					}
					if g.jsonOut {
						return emit(cmd.OutOrStdout(), map[string]any{"resolved": true, "took": "file", "fields": e.Held()})
					}
					fmt.Fprintf(cmd.OutOrStdout(), "%s: taken as the file has it; the ticket is no longer held.\n", h)
					return nil
				}
			}
			none := func() error {
				if g.jsonOut {
					return emit(cmd.OutOrStdout(), map[string]any{"conflicted": false, "id": t.ID})
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s has no outstanding conflicts.\n", h)
				return nil
			}
			if !marked {
				return none()
			}

			if takeOurs || takeTheirs {
				_, err := s.Mutate(t.ID, func(t *ticket.Ticket) error {
					d := t.Doc()
					// Read again under the lock: a background merge may have
					// added a conflict, which must not be released unseen.
					fields, marked, unreadable = conflictsOf(d)
					if !marked {
						return nil
					}
					if takeTheirs && unreadable && len(fields) == 0 {
						return fmt.Errorf("%s: %s is not a list and nothing of theirs is parked; nothing was released, --take-ours keeps the file as it is", h, merge.FieldConflicts)
					}
					for _, f := range fields {
						key := "conflict-theirs-" + f
						theirs, ok, _ := d.Scalar(key)
						if takeTheirs && ok {
							if f == "body" {
								d.SetBody(theirs)
							} else if merge.ParkedEntry(d, f, theirs) {
								// Parked as the whole entry, not its value.
								if err := d.SetEntry(f, theirs); err != nil {
									return err
								}
							} else if err := d.SetScalar(f, theirs); err != nil {
								return err
							}
						}
						// Either way the parked value is no longer needed.
						if err := d.Remove(key); err != nil {
							return err
						}
					}
					return d.Remove(merge.FieldConflicts)
				})
				if err != nil {
					return err
				}
				if !marked {
					return none()
				}
				side := "ours"
				if takeTheirs {
					side = "theirs"
				}
				if g.jsonOut {
					return emit(cmd.OutOrStdout(), map[string]any{"resolved": true, "took": side, "fields": fields})
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Resolved %d field(s) in favour of %s.\n", len(fields), side)
				return nil
			}
			if unreadable && !g.jsonOut {
				fmt.Fprintf(cmd.OutOrStdout(), "%s is not a list, so the ticket stays held. What is parked is below.\n", merge.FieldConflicts)
			}

			type row struct {
				Field  string `json:"field"`
				Ours   string `json:"ours"`
				Theirs string `json:"theirs"`
			}
			var rows []row
			for _, f := range fields {
				ours := fieldValue(t, f)
				if f == "body" {
					ours = t.Doc().Body()
				}
				theirs, _, _ := t.Doc().Scalar("conflict-theirs-" + f)
				rows = append(rows, row{Field: f, Ours: ours, Theirs: theirs})
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{
					"conflicted": true, "id": t.ID, "fields": rows,
				})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s has %d unresolved field(s):\n\n", ticket.Handle(t.ID), len(rows))
			for _, r := range rows {
				fmt.Fprintf(cmd.OutOrStdout(), "  %s\n    ours:   %s\n    theirs: %s\n\n", r.Field, r.Ours, r.Theirs)
			}
			fmt.Fprintf(cmd.OutOrStdout(),
				"Edit %s directly, or run this command with --take-ours or --take-theirs.\n", t.Path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&takeOurs, "take-ours", false, "keep this side's values")
	cmd.Flags().BoolVar(&takeTheirs, "take-theirs", false, "adopt the incoming values")
	return cmd
}
