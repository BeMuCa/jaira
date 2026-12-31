// Package cli implements the jaira command surface.
//
// The CLI is the only write path into the store. Everything — the TUI, an agent
// working the board, a shell script — goes through the same core calls, so no
// caller can invent its own idea of what a valid ticket is. It is also designed
// to be driven by an agent over bash rather than by a human alone: read commands
// speak JSON on request, errors are machine-readable, and exit codes are a
// documented contract rather than an accident.
package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/release"
	"github.com/BeMuCa/jaira/core/shortpath"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Exit codes are part of the contract with any agent driving this tool.
// Changing one is a breaking change.
const (
	ExitOK         = 0
	ExitError      = 1 // unexpected failure
	ExitUsage      = 2 // bad flags or arguments (cobra's own convention)
	ExitValidation = 3 // a gate refused the operation
	ExitBlocked    = 4 // unresolved dependencies
	ExitNotFound   = 5 // no such ticket, or an ambiguous prefix
)

// codedError carries an exit code and a machine-readable reason.
type codedError struct {
	code       int
	reason     string
	message    string
	violations gate.Violations
}

func (e *codedError) Error() string { return e.message }

func fail(code int, reason, format string, args ...any) error {
	return &codedError{code: code, reason: reason, message: fmt.Sprintf(format, args...)}
}

// exactArgs and minArgs mirror cobra's validators but report a usage error, so a
// wrong argument count exits 2 like a bad flag does rather than 1. Agents branch
// on these codes, so "usage mistake" and "something went wrong" must not collide.
func exactArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) != n {
			return fail(ExitUsage, "usage", "%s accepts %d argument(s), received %d\n\nUsage: %s",
				cmd.Name(), n, len(args), cmd.UseLine())
		}
		return nil
	}
}

func minArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) < n {
			return fail(ExitUsage, "usage", "%s needs at least %d argument(s), received %d\n\nUsage: %s",
				cmd.Name(), n, len(args), cmd.UseLine())
		}
		return nil
	}
}

func maxArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) > n {
			return fail(ExitUsage, "usage", "%s accepts at most %d argument(s), received %d\n\nUsage: %s",
				cmd.Name(), n, len(args), cmd.UseLine())
		}
		return nil
	}
}

func noArgs() cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			return fail(ExitUsage, "usage", "%s takes no arguments, received %d\n\nUsage: %s",
				cmd.Name(), len(args), cmd.UseLine())
		}
		return nil
	}
}

// globals are flags shared by every subcommand.
type globals struct {
	jsonOut bool
	dir     string
	// dryRun is whether the running command was given --dry-run, whatever
	// that command calls the variable behind it.
	dryRun bool
}

var g globals

// Execute runs the CLI and returns the process exit code.
func Execute(version string) int {
	// The TUI creates boards too, and stamps them the same way, so this is set
	// once here rather than threaded as a parameter through every call that
	// might need it.
	release.Current = version
	root := newRoot(version)
	if code, ok := runPlugin(root, os.Args[1:]); ok {
		return code
	}
	err := root.Execute()
	// After the command, not during it: sending happens once, and it happens
	// even when the command failed, because a ticket that was written is a
	// ticket the team should see.
	afterCommand()
	if err == nil {
		return ExitOK
	}
	var ran commandExit
	if errors.As(err, &ran) {
		return int(ran)
	}
	return report(err)
}

// classify maps an error to its exit code and machine-readable reason.
func classify(err error) (code int, reason string) {
	var ce *codedError
	if errors.As(err, &ce) {
		return ce.code, ce.reason
	}
	var twin *milestone.TwinFilesError
	switch {
	case errors.As(err, &twin):
		// One milestone in two files: a refusal that names both, and the
		// person picks one.
		return ExitValidation, "milestone_twin_files"
	case errors.Is(err, ticket.ErrNotFound), errors.Is(err, ticket.ErrAmbiguous):
		return ExitNotFound, "not_found"
	case errors.Is(err, ticket.ErrRejected):
		return ExitValidation, "rejected"
	case errors.Is(err, ticket.ErrChanged):
		return ExitValidation, "changed"
	case errors.Is(err, ticket.ErrLeftBehind):
		// Refused the same way: the ticket is filed away, and the copy here
		// is not what the board shows.
		return ExitValidation, "left_behind"
	case errors.Is(err, ticket.ErrStale):
		// The same kind of refusal: a write here would go over something that
		// was not seen yet, and 'jaira fetch' says what.
		return ExitValidation, "stale_file"
	case errors.Is(err, ticket.ErrHomeInCheck):
		return ExitValidation, "home_in_review_check"
	case errors.Is(err, ticket.ErrNoStore):
		return ExitError, "no_store"
	case errors.Is(err, ticket.ErrUnsafeYAML):
		return ExitValidation, "unsafe_yaml"
	}
	return ExitError, "error"
}

// report renders an error in the requested format and maps it to an exit code.
func report(err error) int {
	var ce *codedError
	errors.As(err, &ce)
	code, reason := classify(err)

	if g.jsonOut {
		// Structured errors on stderr so an agent never has to regex a sentence
		// to find out why something failed.
		payload := map[string]any{
			"error": map[string]any{
				"reason":  reason,
				"code":    code,
				"message": err.Error(),
			},
		}
		var warned *warnedError
		if errors.As(err, &warned) {
			payload["error"].(map[string]any)["warnings"] = warned.warnings
		}
		if ce != nil && len(ce.violations) > 0 {
			payload["error"].(map[string]any)["violations"] = ce.violations
		}
		enc := json.NewEncoder(os.Stderr)
		enc.SetIndent("", "  ")
		_ = enc.Encode(payload)
	} else {
		fmt.Fprintf(os.Stderr, "jaira: %v\n", err)
	}
	return code
}

func newRoot(version string) *cobra.Command {
	root := &cobra.Command{
		Use:   "jaira",
		Short: "A git-native kanban board for work done with coding agents",
		Long: `jaira tracks the tasks a coding agent generates, as markdown files
committed inside your repository.

Because the tickets are files in the repo, the board needs no server and no
accounts: a teammate clones and runs jaira, and sees the same board. Each lane
can bind a prompt and a model tier, which turns the board into a pipeline you
can watch rather than one opaque agent run.

Exit codes:
  0  success
  1  unexpected error
  2  usage error
  3  a gate refused the operation
  4  unresolved dependencies
  5  no such ticket, or an ambiguous id prefix

'jaira queue run' passes on the exit code of the command it ran instead.`,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			// Bare `jaira` opens the launcher, so one window oversees every board
			// rather than only the one you happen to be standing in. `jaira board`
			// is the direct route when you already know where you are.
			return runHome(cmd)
		},
	}
	// A command run with --dry-run promised to write nothing, so the automatic
	// lane refresh in openStore holds off for it (nudgeIfStale).
	root.PersistentPreRun = func(cmd *cobra.Command, _ []string) {
		f := cmd.Flags().Lookup("dry-run")
		g.dryRun = f != nil && f.Value.String() == "true"
		peopleCache = nil
		saidNotFetched = false
	}
	root.PersistentFlags().BoolVar(&g.jsonOut, "json", false, "emit JSON on stdout and structured errors on stderr")
	root.PersistentFlags().StringVarP(&g.dir, "dir", "C", ".", "run as if jaira was started in this directory")

	root.AddCommand(
		newInitCmd(),
		newCreateCmd(),
		newListCmd(),
		newShowCmd(),
		newLinksCmd(),
		newSetCmd(),
		newTagsCmd(),
		newBoardsCmd(),
		newTagCmd(),
		newMilestoneCmd(),
		newEpicCmd(),
		newShipCmd(),
		newRoadCmd(),
		newDoDCmd(),
		newValidateCmd(),
		newArchiveCmd(),
		newRestoreCmd(),
		newDeleteCmd(),
		newRejectCmd(),
		newLogbookCmd(),
		newNoteCmd(),
		newHuntCmd(),
		newReceiptCmd(),
		newResumeCmd(),
		newJournalCmd(),
		newAwayCmd(),
		newBackCmd(), newMandateCmd(),
		newMoveCmd(),
		newNextCmd(),
		newLanesCmd(),
		newRolesCmd(),
		newGuideCmd(),
		newJSONCmd(),
		newBoardCmd(),
		newMergeDriverCmd(),
		newResolveCmd(),
		newSyncTasksCmd(),
		newTasksCmd(),
		newCheckpointCmd(),
		newSessionsCmd(),
		newClaimCmd(),
		newProjectsCmd(),
		newWhoamiCmd(),
		newPeopleCmd(),
		newInboxCmd(),
		newQuestionsCmd(),
		newMsgCmd(),
		newAnsweringCmd(),
		newMessagesCmd(),
		newHandoverCmd(),
		newTakeCmd(),
		newShareCmd(),
		newUpdateCmd(),
		newSelfCmd(),
		newHookCmd(),
		newFetchCmd(),
		newPullCmd(),
		newExportCmd(),
		newReleaseCmd(),
		newSnapshotCmd(),
		newWebCmd(),
		newPRCmd(),
		newQueueCmd(),
		newWorkerCmd(),
	)
	// Usage errors must exit 2 rather than 1.
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return fail(ExitUsage, "usage", "%v", err)
	})
	return root
}

// openStore finds the store for the current directory.
//
// Opening a store is also where a shared board gets its merge driver bound, and
// where a stale board is nudged toward 'jaira update', since this is the one
// path every command goes through — including the first command a teammate
// runs after cloning.
//
// In a clone that has never fetched the board it also does that, once.
func openStore() (*ticket.Store, error) {
	s, err := openStoreAsIs()
	if err == nil {
		firstFetch(s)
	}
	return s, err
}

// openStoreAsIs is openStore for 'jaira fetch', which fetches by itself.
func openStoreAsIs() (*ticket.Store, error) {
	s, err := ticket.Discover(g.dir)
	if err != nil {
		return nil, err
	}
	me := setActor(s)
	s.Reassign = keepsOwner(s, byPerson)
	// Every write through this store is also queued for the ticket's own ref,
	// so a ticket reaches whoever it was assigned to without a shared branch.
	attachRefs(s, me)
	bindDriverIfShared(s)
	nudgeIfStale(s, g.jsonOut)
	nudgeSkillsIfStale()
	return s, nil
}

// setActor sets who acts through s and gives back every name the refs are read
// for. Every mutation through the store records who made it. Set here rather
// than per command, because "who is writing" is a property of the process, and
// a command that forgot to set it would silently write anonymously.
func setActor(s *ticket.Store) (me []string) {
	me = coreidentity.Aliases(g.dir)
	s.Actor = me[0]
	// In the board's own directory that is also who the refs are read for.
	// Elsewhere, in another worktree or a repository inside this one, git may
	// know the user under another name.
	if dir, err := filepath.Abs(g.dir); err != nil || dir != s.Root {
		me = coreidentity.Aliases(s.Root)
	}
	return me
}

// openTreeStore is openStore for a command that puts a ticket file into the
// checkout it runs in.
func openTreeStore() (*ticket.Store, error) {
	s, err := openStore()
	if err != nil {
		return nil, err
	}
	if in := s.InTree(); in != s {
		attachRefs(in, refs.Me)
		return in, nil
	}
	return s, nil
}

// bestEffortRoot returns the board root for the current directory, or "" if
// there is none. It is for callers that want to scope lane loading to a
// project when one is in hand (jaira lanes, the merge driver) but must still
// work — catalogue only — outside any board, unlike openStore which requires
// one.
func bestEffortRoot() string {
	s, err := ticket.Discover(g.dir)
	if err != nil {
		return ""
	}
	return s.Root
}

// loadEnv assembles the state gates need, against today's board.
func loadEnv(s *ticket.Store) (gate.Env, []*ticket.Ticket, error) {
	return loadBoardEnv(s, "")
}

// envFor is loadEnv against the board t runs on: a command on one ticket
// judges it by its own board's lanes, whatever board it was typed on.
func envFor(s *ticket.Store, t *ticket.Ticket) (gate.Env, error) {
	env, _, err := loadBoardEnv(s, t.Board)
	return env, err
}

// loadBoardEnv is loadEnv against board's lanes. The tickets it returns are
// every board's: a blocker or a parent may sit on another board, and the
// link index has to find it. Commands that show one board filter with
// onBoard.
func loadBoardEnv(s *ticket.Store, board string) (gate.Env, []*ticket.Ticket, error) {
	lanes, err := boardLanes(s, board)
	if err != nil {
		return gate.Env{}, nil, err
	}
	all, err := s.List()
	if err != nil {
		var pe *ticket.PartialError
		if !errors.As(err, &pe) {
			return gate.Env{}, nil, err
		}
		// Unreadable tickets are surfaced but must not stop the command.
		if !g.jsonOut {
			fmt.Fprintf(os.Stderr, "jaira: warning: %v\n", pe)
		}
	}
	for _, w := range lanes.Warnings {
		if !g.jsonOut {
			fmt.Fprintf(os.Stderr, "jaira: warning: %s\n", w)
		}
	}
	repo := &gitrepo.Repo{Dir: s.WorkTree()}
	// The index knows the logbook and the archive as well as the board, which
	// is what keeps a blocker from blocking forever once it is finished and
	// filed.
	ix := link.Build(s, lanes, all)
	return gate.Env{
		People:    peopleList(),
		Lanes:     lanes,
		All:       all,
		Satisfied: ix.Satisfied,
		// Reaches git only when the gate actually needs it: CheckAdvance calls
		// this closure only for a ticket recording no commits of its own, at
		// the requires-commits lane, never merely to render the board.
		DeriveCommits: func(t *ticket.Ticket) []string {
			shas, err := repo.CommitsForTicket(t.Path, t.ID)
			if err != nil {
				return nil
			}
			return shas
		},
		// Asked only once DeriveCommits found nothing, at the same lane.
		CommitsElsewhere: func(t *ticket.Ticket) []string {
			branches, _ := repo.BranchesNamingTicket(t.ID)
			return branches
		},
		// Asks the forge only for a ticket whose blocked-by names a pull
		// request, once per number and process, and not at all while the
		// shared cache holds a fresh answer.
		PR: prWaiter(s),
		// Asks git only for a move into a lane a person releases.
		Hunt: func(t *ticket.Ticket) gate.HuntReport {
			return gate.HuntReport(repo.HuntCheck(t))
		},
		// Asks git only for a ticket on the short path that is moved on.
		Outgrown: func(t *ticket.Ticket) (string, error) {
			return shortpath.Outgrown(s.Root, s.WorkTree(), t, true)
		},
	}, all, nil
}

// emit writes a value as JSON.
func emit(w io.Writer, v any) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	_, err := io.WriteString(w, escapeControls(b.String()))
	return err
}

// escapeControls writes as \u escapes the control and reordering characters that
// encoding/json leaves as they are (DEL, C1, bidi marks). They stand only inside
// strings, so the JSON reads back the same and no longer steers a terminal.
func escapeControls(text string) string {
	var b strings.Builder
	for _, r := range text {
		if r >= 0x7f && unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			fmt.Fprintf(&b, `\u%04x`, r)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// identity determines who is acting, preferring git's configured name so tickets
// are attributed the same way commits are.
func identity() string {
	return coreidentity.Current(g.dir)
}

// peopleList is the board's people list, read once per command: a listing
// asks it for every row it prints. newRoot forgets it, so a process running
// several commands — the tests — reads the ref each one finds.
func peopleList() *people.List {
	if peopleCache == nil {
		peopleCache = coreidentity.People(g.dir)
	}
	return peopleCache
}

var peopleCache *people.List

// shownName is the name a ticket's person field is shown under: the jaira name
// of the person it means, so a ticket written under an older name is shown
// under the one they go by now without its file being rewritten.
func shownName(name string) string { return peopleList().Canonical(name) }

// identityAliases are the other names that mean the same person, so the
// ownership rail does not refuse a move on your own ticket because the assignee
// carries your email and git carries your name.
func identityAliases() []string {
	return coreidentity.Aliases(g.dir)
}

// boardLanes is lane.LoadBoard for a command: a board name that is malformed
// or has nothing behind it is a usage error, exit 2.
func boardLanes(s *ticket.Store, board string) (*lane.Set, error) {
	if _, err := lane.NormalizeBoard(board); err != nil {
		return nil, fail(ExitUsage, "usage", "%v", err)
	}
	lanes, err := lane.LoadBoard(s.Root, board)
	if errors.Is(err, lane.ErrNoSuchBoard) {
		return nil, fail(ExitUsage, "no_such_board", "%v", err)
	}
	return lanes, err
}

// onBoard keeps the tickets of board — "" or "default" for today's — so a
// ticket of another board never shows up in a lane its board does not have.
// board has been through loadBoardEnv, which refuses a malformed name.
func onBoard(ts []*ticket.Ticket, board string) []*ticket.Ticket {
	board, _ = lane.NormalizeBoard(board)
	out := ts[:0:0]
	for _, t := range ts {
		if lane.BoardOf(t) == board {
			out = append(out, t)
		}
	}
	return out
}
