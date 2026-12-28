package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/board"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// What --hook takes: the git hook it runs in.
const (
	hookPreCommit  = "pre-commit"
	hookPostCommit = "post-commit"
)

type exported struct {
	ID     string `json:"id"`
	Handle string `json:"handle"`
	Path   string `json:"path"`
}

func newExportCmd() *cobra.Command {
	var hook string
	cmd := &cobra.Command{
		Use:   "export [id...]",
		Short: "Write a ticket's file from its ref and stage it for the next commit",
		Long: `Writes .jaira/tickets/<ticket>.md as the ticket's ref has it now, and stages it.

A ticket lives on its ref. The file in a commit is a copy of it, so a pull
request shows what the change was for; nobody edits it. The pre-commit hook
jaira installs with 'jaira claim', 'pull', 'take' and 'share' runs this by
itself for every commit that carries code. It takes the ticket the branch is
named after (feat/a3k9qp) and every ticket file staged for the commit.

By hand it is for the rest: a second ticket worked on the same branch, a clone
whose pre-commit hook is not jaira's, a file the CI says was never a state of
its ref. Without an id it takes what the hook would.

A file that holds something its ref never had is kept beside the board first,
and stderr says where.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if hook != "" {
				// A commit is never stopped for its ticket file.
				if err := runCommitHook(hook, cmd.ErrOrStderr()); err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "jaira: warning: the ticket file is not in this commit: %v\n", err)
				}
				return nil
			}
			s, err := openTreeStore()
			if err != nil {
				return err
			}
			if err := refs.Usable(); err != nil {
				return fail(ExitError, "no_remote", "this board does not carry tickets on refs, the files are the tickets: %v", err)
			}
			if by, err := board.GitIgnores(s.Root, ticketsRel+"/"); err == nil && by != "" {
				return fail(ExitValidation, "private_board", "git ignores this board, so no commit carries its tickets: 'jaira share' publishes it")
			}
			var ids []string
			for _, a := range args {
				t, err := s.Load(a)
				if err != nil {
					return err
				}
				ids = append(ids, t.ID)
			}
			if len(args) == 0 {
				ids = ticketsOfCommit(s)
			}
			out, err := exportTickets(s, refs, ids, len(args) > 0)
			if err != nil {
				return err
			}
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{"exported": out})
			}
			for _, e := range out {
				fmt.Fprintf(cmd.OutOrStdout(), "Staged %s: %s\n", e.Handle, e.Path)
			}
			if len(out) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "Nothing to export: the branch names no ticket and no ticket file is staged. Name one: jaira export <id>")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&hook, "hook", "", "run as this git hook")
	_ = cmd.Flags().MarkHidden("hook")
	return cmd
}

// ticketsOfCommit is the tickets the next commit here carries: the one the branch
// is named after, and those whose file is staged - but in a merge, which stages the
// files of other people's tickets. One filed away here is left out, its file is
// the one in the logbook.
func ticketsOfCommit(s *ticket.Store) []string {
	var ids []string
	if id, _ := gitrepo.BranchTicket(s); id != "" {
		ids = append(ids, id)
	}
	repo := &gitrepo.Repo{Dir: s.Root}
	var staged []string
	if !repo.Merging() {
		staged = repo.Staged(ticketsRel)
	}
	for _, f := range staged {
		if id := ticket.IDFromFilename(filepath.Base(f)); id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	filed := s.FiledAwayIDs()
	return slices.DeleteFunc(ids, func(id string) bool { return filed[id] != "" })
}

var ticketsRel = ticket.DirName + "/" + ticket.TicketsSubdir

// exportTickets writes and stages the files of ids. A ticket without a ref, or
// rejected on it, has none to write: named by the caller that is an error, else
// it is passed by.
func exportTickets(s *ticket.Store, y *refsync.Syncer, ids []string, named bool) ([]exported, error) {
	out := []exported{}
	repo := &gitrepo.Repo{Dir: s.Root}
	for _, id := range ids {
		path, err := y.Export(id)
		if !named && (errors.Is(err, gitref.ErrNoRef) || errors.Is(err, ticket.ErrRejected)) {
			continue
		}
		if err != nil {
			return out, fmt.Errorf("%s: %w", ticket.Handle(id), err)
		}
		if err := repo.Stage(path); err != nil {
			return out, fmt.Errorf("%s: %w", ticket.Handle(id), err)
		}
		out = append(out, exported{ID: id, Handle: ticket.Handle(id), Path: path})
	}
	return out, nil
}

// runCommitHook is 'jaira export' inside a git hook. It opens the board without
// what openStore does beside it: a commit is no moment to refresh lanes or to
// start a fetch.
func runCommitHook(hook string, errw io.Writer) error {
	// Git names the index of this very commit relative to where the hook starts.
	// The repository it names by GIT_DIR would make every directory git is asked
	// in the top of the working tree; without, git finds it by itself.
	if hook == hookPostCommit {
		// After 'git commit <path>' it names the index of that commit, gone by now.
		os.Unsetenv("GIT_INDEX_FILE")
	} else if f := os.Getenv("GIT_INDEX_FILE"); f != "" {
		abs, err := filepath.Abs(f)
		if err != nil {
			return err
		}
		os.Setenv("GIT_INDEX_FILE", abs)
	}
	for _, k := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_PREFIX"} {
		os.Unsetenv(k)
	}
	s, err := ticket.Discover(g.dir)
	if err != nil {
		return nil // a branch without a board
	}
	if s = s.InTree(); s.WorkTree() != s.Root {
		return nil // a private board in the main checkout
	}
	if by, err := board.GitIgnores(s.Root, ticketsRel+"/"); err != nil || by != "" {
		return nil // a private board
	}
	repo := &gitrepo.Repo{Dir: s.Root}
	if hook == hookPostCommit {
		// 'git commit <path>' commits from an index of its own, and what the
		// pre-commit hook staged there is missing in the real one.
		return repo.Unstage(repo.InHead(ticketsRel))
	}
	if !repo.StagesOutside(ticket.DirName) {
		return nil
	}
	me := coreidentity.Aliases(g.dir)
	s.Actor = me[0]
	y := newSyncer(s, me, shownName)
	if y.Usable() != nil {
		return nil // the files are the tickets here
	}
	out, err := exportTickets(s, y, ticketsOfCommit(s), false)
	for _, e := range out {
		fmt.Fprintf(errw, "jaira: %s goes with this commit\n", e.Handle)
	}
	return err
}

// hookExe is the program the hooks start. None from a test binary: it has no such
// command and would run its own suite in every commit.
var hookExe = func() string {
	exe, err := os.Executable()
	if err != nil || testing.Testing() {
		return ""
	}
	return exe
}

// hookCall starts the line of a hook that serves one board of the repository.
const hookCall = "\"$j\" -C "

// hookScript is the hook for the board in dir, and for those the hook that is
// there serves already: a repository can hold several, and has one place for it.
func hookScript(hook, exe, dir, have string) string {
	call := hookCall + shQuote("./"+dir) + " export --hook " + hook
	calls := hookCalls(hook, have)
	if !slices.Contains(calls, call) {
		calls = append(calls, call)
	}
	return hookText(hook, shQuote(filepath.ToSlash(exe)), calls)
}

func hookCalls(hook, script string) (calls []string) {
	for _, l := range strings.Split(script, "\n") {
		if strings.HasPrefix(l, hookCall) && strings.HasSuffix(l, " export --hook "+hook) {
			calls = append(calls, l)
		}
	}
	return calls
}

// hookIsOurs says whether a hook is as jaira wrote it, for whatever program and
// boards. One line changed or added by a person makes it theirs: git keeps no copy
// of a hook, so what is written over is gone.
func hookIsOurs(hook, have string) bool {
	_, rest, _ := strings.Cut(have, "\nj=")
	exe, _, _ := strings.Cut(rest, "\n")
	bare := strings.TrimSuffix(strings.TrimPrefix(exe, "'"), "'")
	return exe == shQuote(strings.ReplaceAll(bare, `'\''`, "'")) && have == hookText(hook, exe, hookCalls(hook, have))
}

// hookServes says whether a hook that is not jaira's calls export for the board in
// dir. A folder the hook works out itself is taken for the right one.
func hookServes(hook, have, dir string) bool {
	for _, l := range strings.Split(have, "\n") {
		call, _, found := strings.Cut(l, "export --hook "+hook)
		if !found || strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		_, at, _ := strings.Cut(call, "-C ")
		at = strings.Trim(strings.ReplaceAll(at, `'\''`, "'"), ` '"`)
		if strings.Contains(at, "$") || path.Clean(at) == path.Clean(dir) {
			return true
		}
	}
	return false
}

func hookText(hook, exe string, calls []string) string {
	return "#!/bin/sh\n# installed by jaira: a commit that carries code carries its ticket file, as the\n" +
		"# ticket's ref has it. It never stops a commit. A " + hook + " hook of your own in\n" +
		"# this place, an empty one too, is left alone, and so is this one once you\n" +
		"# change it: keep the line that calls export.\n" +
		"j=" + exe + "\n" +
		"[ -x \"$j\" ] || j=jaira\n" +
		"command -v \"$j\" >/dev/null 2>&1 || exit 0\n" +
		strings.Join(calls, "\n") + "\n" +
		"exit 0\n"
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// ensureCommitHooks installs the hooks in this clone, as ensureMergeDriver binds
// the merge driver: git takes neither from a repository somebody clones. It runs
// where a ticket is taken into work, not on every command, which would cost each
// one a git process. It says on errw what it did, or what is left to do where the
// hook is somebody else's.
func ensureCommitHooks(s *ticket.Store, errw io.Writer) {
	exe := hookExe()
	if exe == "" || !hasAttributes(s) || refs.Usable() != nil {
		return
	}
	if by, err := board.GitIgnores(s.Root, ticketsRel+"/"); err != nil || by != "" {
		return
	}
	repo := &gitrepo.Repo{Dir: s.Root}
	dir, own, err := repo.HooksDir()
	if err != nil {
		return
	}
	if !own && filepath.Base(dir) == "_" {
		// husky writes the hooks in .husky/_ anew at every install. The person's
		// own, which those call, are beside it.
		dir = filepath.Dir(dir)
	}
	rel, err := repo.Prefix()
	if err != nil {
		return
	}
	at := ""
	if rel != "" {
		at = "-C " + shQuote("./"+rel) + " "
	}
	var installed []string
	for _, hook := range []string{hookPreCommit, hookPostCommit} {
		file := filepath.Join(dir, hook)
		have, err := os.ReadFile(file)
		_, lerr := os.Lstat(file)
		want, ours := hookScript(hook, exe, rel, string(have)), hookIsOurs(hook, string(have))
		switch {
		case !ours && hookServes(hook, string(have), rel):
			continue // called from a hook of their own, or from ours with lines of theirs
		case !own || lerr == nil && !ours:
			fmt.Fprintf(errw, "jaira: this clone's %s hook is not jaira's, so commits do not carry the ticket file by themselves\n"+
				"  add this line to %s: jaira %sexport --hook %s || true\n", hook, file, at, hook)
			continue
		case err == nil && string(have) == want:
			continue
		}
		if werr := errors.Join(os.MkdirAll(dir, 0o755), ticket.WriteAtomicExecutable(file, []byte(want))); werr != nil {
			fmt.Fprintf(errw, "jaira: warning: could not install the %s hook: %v\n", hook, werr)
			continue
		}
		if err != nil {
			installed = append(installed, hook)
		}
	}
	if len(installed) > 0 {
		fmt.Fprintf(errw, "jaira: installed the %s hook in this clone: a commit that carries code carries its ticket file\n",
			strings.Join(installed, " and "))
	}
}
