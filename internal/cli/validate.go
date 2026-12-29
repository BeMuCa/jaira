package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/board"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/road"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/shortpath"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/validate"
)

func newValidateCmd() *cobra.Command {
	var strict bool
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Check every ticket on the board for damage",
		Long: `Reads every ticket and reports what is wrong with it.

The lane gates fire when a ticket moves. This checks the board at rest, which is
where damage from a hand edit, a bad merge, or an agent writing something
unexpected actually shows up — a ticket with an unparseable id, a lane that is
not installed, a dependency on something that is not there, a file under
.jaira/ whose name is not valid UTF-8 (macOS cannot check it out; the line
quotes its exact name for a shell), a .jaira/tests that says neither all,
affected nor ci, or ci where no CI runs on pull requests, a .jaira/tests-always that cannot be read, or a line of
.jaira/models, or an entry under "models" in ~/.jaira/settings.json, that names
no kind of agent, no model or no effort.

Errors exit 3. Warnings — a backlog ticket that is not specified yet — exit 0,
because capture is meant to be cheap. Use --strict to fail on those too.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			lanes, err := lane.Load(s.Root)
			if err != nil {
				return err
			}
			tickets, err := s.List()
			if err != nil {
				// A ticket that cannot be read at all is the most severe finding
				// there is, so it is reported rather than aborting the run.
				pe, ok := err.(*ticket.PartialError)
				if !ok {
					return err
				}
				for _, p := range pe.Problems {
					fmt.Fprintf(cmd.ErrOrStderr(), "jaira: unreadable: %s\n", p)
				}
			}

			// Known reaches past the board into the logbook and the archive:
			// a dependency that finished and was filed is satisfied, not
			// dangling, and reporting it as an error made finishing work look
			// like breaking it.
			ix := link.Build(s, lanes, tickets)
			// Each ticket is checked against its own board's lanes.
			problems := validate.TicketsOnBoards(tickets, lane.LanesOf(s.Root), ix.Known)
			// A lane whose context: nobody can read is the one lane-file
			// mistake reported here: it decides which agent judges the work,
			// and it fails quietly — the lane still loads and runs fresh.
			for _, l := range lanes.Lanes {
				if l.ContextInvalid != "" {
					problems = append(problems, validate.Problem{
						Code: "lane_context", Severity: validate.SeverityError,
						Path: l.Source, Message: lane.ContextInvalidMessage(l),
					})
				}
			}

			// A milestone in two roads is what a git merge leaves behind: a
			// second listing is refused at the command. The older road draws it.
			if roads, err := road.LoadAll(roadRefs()); err == nil {
				names := roadMilestoneNames(s)
				for _, d := range road.Duplicates(roads) {
					problems = append(problems, validate.Problem{
						Code: "road_duplicate", Severity: validate.SeverityWarning,
						ID: d.Milestone, Path: gitref.RoadRefName(d.Roads[0]),
						Message: fmt.Sprintf("milestone %s is in roads %s; %s (older) draws it",
							roadMemberLabel(names, d.Milestone), strings.Join(d.Roads, " and "), d.Roads[0]),
					})
				}
			} else if !errors.Is(err, road.ErrNoRefs) {
				problems = append(problems, validate.Problem{
					Code: "road_unreadable", Severity: validate.SeverityWarning, Message: err.Error(),
				})
			}

			// Milestone files in a commit come back in every merge: they
			// travel on their refs and are kept in step with them.
			if milestonesTracked(s.Root) {
				problems = append(problems, validate.Problem{
					Code: "milestones_tracked", Severity: validate.SeverityWarning,
					Path: milestonesPath, Message: trackedMilestonesMessage,
				})
			}

			// A typo here runs the whole suite in every ticket, and nothing
			// else on the board would say why.
			if _, source, invalid := settings.TestsFor(s.Root); invalid {
				problems = append(problems, validate.Problem{
					Code: "bad_tests", Severity: validate.SeverityWarning,
					Path: settings.BoardTestsPath(s.Root), Message: "which tests the lanes run: " + source,
				})
			}

			// Every move of a ticket on the short path fails on this file.
			if _, err := shortpath.Load(s.Root); err != nil {
				problems = append(problems, validate.Problem{
					Code: "bad_bugfix_rules", Severity: validate.SeverityError,
					Path: shortpath.Path(s.Root), Message: "what the short path allows: " + err.Error(),
				})
			}

			// An entry of .jaira/models or settings.json that does not count
			// starts an agent on another model than was asked for.
			noteModels := func(path string, bad []string) {
				for _, p := range bad {
					problems = append(problems, validate.Problem{
						Code: "bad_models", Severity: validate.SeverityWarning,
						Path: path, Message: "which models the agents start on: " + p,
					})
				}
			}
			_, badModels := settings.BoardModels(s.Root)
			noteModels(settings.BoardModelsPath(s.Root), badModels)
			_, badModels = settings.Load().MachineModels()
			noteModels(settings.Path(), badModels)
			if why := settings.LoadProblem(); why != "" {
				noteModels(settings.Path(), []string{why})
			}

			problems = append(problems, invalidNames(s.Root)...)

			// The board at rest includes what it tells its agents. A lane file
			// edited by hand changes the pipeline without going through any
			// command that would regenerate the note — which is exactly how a
			// board ends up handing an agent a route that no longer exists.
			noteStale := []string{}
			if current, stale := board.NoteIsCurrent(s.Root, lanes.Facts()); !current {
				noteStale = stale
			}

			// The boards on which agents judge their own work, by name.
			noFresh := []string{}
			if lanes.LacksFreshLane() {
				noFresh = append(noFresh, lane.DefaultBoardName)
			}
			for _, name := range lane.Boards(s.Root) {
				if set, err := lane.LoadBoard(s.Root, name); err == nil && set.LacksFreshLane() {
					noFresh = append(noFresh, name)
				}
			}

			// A ticket somebody else has taken off the board while a file for
			// it is still here. Reported by validate as well as by fetch,
			// because this is the one check somebody runs when the board looks
			// wrong and they do not know why.
			departed := departedHere(cmd.ErrOrStderr())
			stranded := strandedHere()

			if g.jsonOut {
				out := make([]map[string]any, 0, len(problems))
				for _, p := range problems {
					out = append(out, map[string]any{
						"code": p.Code, "severity": p.Severity, "handle": p.Handle,
						"id": p.ID, "path": p.Path, "field": p.Field, "message": p.Message,
					})
				}
				if err := emit(cmd.OutOrStdout(), map[string]any{
					"checked": len(tickets), "problems": out,
					"errors": validate.HasErrors(problems), "agent_note_stale": noteStale,
					"no_fresh_lane": noFresh,
					"departed":      departed, "stranded": stranded,
				}); err != nil {
					return err
				}
			} else {
				w := cmd.OutOrStdout()
				for _, p := range problems {
					label := "warning"
					if p.Severity == validate.SeverityError {
						label = "error"
					}
					where := p.Handle
					if where == "" {
						where = p.Path
					}
					if p.Field != "" {
						fmt.Fprintf(w, "%-7s %s  %s: %s\n", label, where, p.Field, p.Message)
					} else {
						fmt.Fprintf(w, "%-7s %s  %s\n", label, where, p.Message)
					}
				}
				if len(problems) == 0 {
					fmt.Fprintf(w, "%d ticket(s) checked, nothing wrong.\n", len(tickets))
				} else {
					fmt.Fprintf(w, "\n%d ticket(s) checked, %d problem(s).\n", len(tickets), len(problems))
				}
				printDeparted(w, departed)
				printStranded(w, stranded)
				// A warning, not an error: a stale note misleads an agent, it
				// does not damage a ticket, and 'jaira update' fixes it.
				if len(noteStale) > 0 {
					fmt.Fprintf(w, "\nwarning the jaira block in %s no longer matches this board's lanes or its .jaira/pr; run 'jaira update'\n",
						strings.Join(noteStale, " and "))
				}
				// Not a problem either, so --strict passes: a board may have
				// chosen it with context: shared.
				if len(noFresh) > 0 {
					fmt.Fprintf(w, "\nwarning board %s: %s\n", strings.Join(noFresh, ", "), lane.NoFreshLaneMessage)
				}
			}

			if validate.HasErrors(problems) || (strict && len(problems) > 0) {
				return &codedError{code: ExitValidation, reason: "invalid_tickets",
					message: fmt.Sprintf("%d problem(s) found", len(problems))}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&strict, "strict", false, "fail on warnings as well as errors")
	return cmd
}

// invalidNames reports every file and directory under .jaira/ whose name is
// not valid UTF-8. An older jaira cut ticket slugs at byte 48 even inside a
// letter (BWT53T); git on Linux and Windows takes such a name, macOS refuses
// to check it out. It names them and renames nothing: a rename here would
// collide with every branch that touches the same file, and the slug is a
// hint nobody reads the title from.
func invalidNames(root string) []validate.Problem {
	var out []validate.Problem
	_ = filepath.WalkDir(filepath.Join(root, ticket.DirName), func(p string, d fs.DirEntry, err error) error {
		if err != nil || utf8.ValidString(d.Name()) {
			return nil // an unreadable corner is not this check's business
		}
		out = append(out, validate.Problem{
			Code: "invalid_name", Severity: validate.SeverityError,
			Path: strings.ToValidUTF8(p, "\uFFFD"),
			// The exact name, not a rename command: every target jaira could
			// propose may already exist (two broken names cleaning up to one,
			// or the file the fixed slug writes), and mv would overwrite it.
			Message: fmt.Sprintf("name is not valid UTF-8, macOS cannot check it out — give %s a valid name", shellQuote(p)),
		})
		return nil
	})
	return out
}

// shellQuote writes s as bash's $'...', which reads back the \xNN escapes
// strconv.Quote writes for broken bytes, so the name can be pasted into mv;
// a plain "..." would pass them on literally.
func shellQuote(s string) string {
	q := strconv.Quote(s)
	q = strings.ReplaceAll(q[1:len(q)-1], `\"`, `"`)
	return "$'" + strings.ReplaceAll(q, "'", `\'`) + "'"
}
