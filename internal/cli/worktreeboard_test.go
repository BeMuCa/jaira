package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A worktree cut before 'jaira share' - or of a board never shared - has no
// .jaira of its own. Commands run there work on the main checkout's board, as
// the cockpit's Accept does when it moves a ticket inside the ticket's worktree.
func TestWorktreeWithoutBoardUsesTheMainCheckouts(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := repoWithCommit(t)
	if out, err := runCLI(t, dir, "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "create", "from main", "--goal", "g", "--context", "c", "--dod", "d"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	ts, err := s.List()
	if err != nil || len(ts) != 1 {
		t.Fatalf("List = %v, %v", ts, err)
	}
	id := ticket.Handle(ts[0].ID)

	wt := filepath.Join(t.TempDir(), "wt")
	gitRun(t, dir, "worktree", "add", "--quiet", "-b", "feat/x", wt)
	if _, err := os.Stat(filepath.Join(wt, ticket.DirName)); !os.IsNotExist(err) {
		t.Fatalf("the worktree has a .jaira already (%v): the test needs one without", err)
	}

	if out, err := runCLI(t, wt, "list"); err != nil || !strings.Contains(out, id) {
		t.Fatalf("list in the worktree: %v\n%s", err, out)
	}
	if out, err := runCLI(t, wt, "show", id); err != nil || !strings.Contains(out, "from main") {
		t.Fatalf("show in the worktree: %v\n%s", err, out)
	}
	if out, err := runCLI(t, wt, "move", id, "--to", "blocked", "--reason", "r"); err != nil {
		t.Fatalf("move in the worktree: %v\n%s", err, out)
	}
	got, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "blocked" {
		t.Fatalf("status on the main checkout's board = %q, want blocked", got.Status)
	}
	if _, err := os.Stat(filepath.Join(wt, ticket.DirName)); !os.IsNotExist(err) {
		t.Fatalf("the worktree grew a .jaira: %v", err)
	}
}

// The board is the main checkout's, but git questions - the branch, its
// commits, its diff - are the worktree's. With the main checkout on another
// ticket's branch, a ticket filed in the worktree follows the worktree's
// ticket, and the worktree's commit is the one a review lane is shown.
func TestWorktreeWithoutBoardAsksGitAboutItself(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := repoWithCommit(t)
	if out, err := runCLI(t, dir, "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	handle := func(title string) string {
		t.Helper()
		out, err := runCLI(t, dir, "create", title, "--goal", "g", "--context", "c", "--dod", "d")
		if err != nil {
			t.Fatalf("create: %v\n%s", err, out)
		}
		f := strings.Fields(out)
		if len(f) < 2 {
			t.Fatalf("create printed no handle:\n%s", out)
		}
		return f[1]
	}
	mainID, wtID := handle("main's"), handle("worktree's")
	gitRun(t, dir, "checkout", "--quiet", "-b", "feat/"+strings.ToLower(mainID))

	wt := filepath.Join(t.TempDir(), "wt")
	gitRun(t, dir, "worktree", "add", "--quiet", "-b", "feat/"+strings.ToLower(wtID), wt, "HEAD")

	out, err := runCLI(t, wt, "create", "found on the way", "--goal", "g", "--context", "c", "--dod", "d")
	if err != nil {
		t.Fatalf("create in the worktree: %v\n%s", err, out)
	}
	if !strings.Contains(out, wtID) || strings.Contains(out, mainID) {
		t.Fatalf("create in the worktree on feat/%s should follow %s, not %s:\n%s", strings.ToLower(wtID), wtID, mainID, out)
	}

	if err := os.WriteFile(filepath.Join(wt, "work.txt"), []byte("work\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, wt, "add", "work.txt")
	gitRun(t, wt, "commit", "--quiet", "-m", "fix("+wtID+"): work")
	out, err = runCLI(t, wt, "show", wtID, "--for-lane", "review", "--json")
	if err != nil {
		t.Fatalf("show --for-lane review: %v\n%s", err, out)
	}
	if !strings.Contains(out, "work.txt") {
		t.Fatalf("the review payload does not carry the worktree's commit:\n%s", out)
	}
}

// sharedBoardWorktree is a repository whose board is committed - the private
// entry gone from info/exclude, .jaira in git - with a linked worktree cut
// from it. Its tickets directory is empty when the board is committed, as a
// shared board's is once its tickets travel on their refs, so git leaves it
// out and the worktree has .jaira but no .jaira/tickets.
func sharedBoardWorktree(t *testing.T) (dir, wt string) {
	t.Helper()
	t.Setenv("JAIRA_USER", "berk")
	dir = repoWithCommit(t)
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("# Project\n\nOwn rules.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, dir, "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	common := strings.TrimSpace(gitOut(t, dir, "rev-parse", "--path-format=absolute", "--git-common-dir"))
	if err := os.WriteFile(filepath.Join(common, "info", "exclude"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "--quiet", "-m", "share the board")

	wt = filepath.Join(t.TempDir(), "wt")
	gitRun(t, dir, "worktree", "add", "--quiet", "-b", "feat/x", wt)
	if _, err := os.Stat(filepath.Join(wt, ticket.DirName)); err != nil {
		t.Fatalf("the worktree has no .jaira (%v): the test needs a committed board", err)
	}
	if _, err := os.Stat(filepath.Join(wt, ticket.DirName, ticket.TicketsSubdir)); !os.IsNotExist(err) {
		t.Fatalf("the worktree has a tickets directory already (%v): the test needs one without", err)
	}
	return dir, wt
}

// A worktree of a shared board whose tickets directory git left out stays on
// the main checkout's board, but 'jaira logbook' files into the worktree, so
// the ticket's branch carries the logbook file, and the main checkout keeps
// no copy of it.
func TestLogbookInWorktreeOfSharedBoardWritesThere(t *testing.T) {
	dir, wt := sharedBoardWorktree(t)
	path := logbookFrom(t, wt)
	wtLogbook := filepath.Join(wt, ticket.DirName, "logbook")
	if !isUnder(t, wtLogbook, path) {
		t.Fatalf("logbook filed to %s, want under %s", path, wtLogbook)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("logbook file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ticket.DirName, "logbook")); !os.IsNotExist(err) {
		t.Fatalf("the main checkout grew a logbook: %v", err)
	}
	if st := gitOut(t, dir, "status", "--porcelain"); strings.TrimSpace(st) != "" {
		t.Fatalf("the main checkout changed:\n%s", st)
	}
	// Every reader of the logbook finds the file where it was filed.
	id := ticket.Handle(strings.SplitN(filepath.Base(path), "-", 2)[0])
	if out, err := runCLI(t, wt, "show", id); err != nil || !strings.Contains(out, "worked in the worktree") {
		t.Fatalf("show of the filed ticket in the worktree: %v\n%s", err, out)
	}
	if out, err := runCLI(t, wt, "restore", filepath.Base(path)); err != nil {
		t.Fatalf("restore in the worktree: %v\n%s", err, out)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("restore left the logbook file behind: %v", err)
	}
}

// 'jaira update --agent-file agents' in such a worktree moves the note into
// the worktree's AGENTS.md and imports it from the worktree's CLAUDE.md; the
// main checkout's CLAUDE.md is neither rewritten nor deleted.
func TestUpdateAgentFileInWorktreeOfSharedBoardWritesThere(t *testing.T) {
	dir, wt := sharedBoardWorktree(t)
	mainClaude, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, wt, "update", "--agent-file", "agents"); err != nil {
		t.Fatalf("update --agent-file agents in the worktree: %v\n%s", err, out)
	}
	got, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatalf("the main checkout's CLAUDE.md: %v", err)
	}
	if string(got) != string(mainClaude) {
		t.Fatalf("the main checkout's CLAUDE.md changed:\n%s", got)
	}
	if st := gitOut(t, dir, "status", "--porcelain"); strings.TrimSpace(st) != "" {
		t.Fatalf("the main checkout changed:\n%s", st)
	}
	wtClaude, err := os.ReadFile(filepath.Join(wt, "CLAUDE.md"))
	if err != nil {
		t.Fatalf("the worktree's CLAUDE.md: %v", err)
	}
	if !strings.Contains(string(wtClaude), "@AGENTS.md") || !strings.Contains(string(wtClaude), "Own rules.") {
		t.Fatalf("the worktree's CLAUDE.md does not import AGENTS.md beside its own rules:\n%s", wtClaude)
	}
	if b, err := os.ReadFile(filepath.Join(wt, "AGENTS.md")); err != nil || !strings.Contains(string(b), "jaira") {
		t.Fatalf("the worktree's AGENTS.md has no jaira note: %v\n%s", err, b)
	}
}

// A private board leaves no .jaira in a worktree: 'jaira logbook' run there
// files into the main checkout's logbook, which outlives the worktree, and
// grows no .jaira in the worktree.
func TestLogbookInWorktreeOfPrivateBoardStaysOnMain(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := repoWithCommit(t)
	if out, err := runCLI(t, dir, "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	wt := filepath.Join(t.TempDir(), "wt")
	gitRun(t, dir, "worktree", "add", "--quiet", "-b", "feat/x", wt)
	path := logbookFrom(t, wt)
	mainLogbook := filepath.Join(dir, ticket.DirName, "logbook")
	if !isUnder(t, mainLogbook, path) {
		t.Fatalf("logbook filed to %s, want under %s", path, mainLogbook)
	}
	if _, err := os.Stat(filepath.Join(wt, ticket.DirName)); !os.IsNotExist(err) {
		t.Fatalf("the worktree grew a .jaira: %v", err)
	}
}

// A board made private again with 'share --undo' but still in the index
// leaves a .jaira in every worktree, and git ignores what is written there: a
// logbook file filed into it never reaches the branch, and 'git worktree
// remove' deletes it. It stays on the main checkout, as on a private board.
func TestLogbookInWorktreeOfUnsharedBoardStaysOnMain(t *testing.T) {
	dir, wt := sharedBoardWorktree(t)
	if out, err := runCLI(t, dir, "share", "--undo"); err != nil {
		t.Fatalf("share --undo: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(wt, ticket.DirName)); err != nil {
		t.Fatalf("the worktree lost its .jaira (%v): the test needs a board still in the index", err)
	}
	path := logbookFrom(t, wt)
	mainLogbook := filepath.Join(dir, ticket.DirName, "logbook")
	if !isUnder(t, mainLogbook, path) {
		t.Fatalf("logbook filed to %s, want under %s", path, mainLogbook)
	}
}

// logbookFrom creates a ticket from the checkout wt, puts it in done
// with a commit naming it, runs 'jaira logbook' in wt and returns the path the
// file was filed to.
func logbookFrom(t *testing.T, wt string) string {
	t.Helper()
	if out, err := runCLI(t, wt, "create", "worked in the worktree", "--goal", "g", "--context", "c", "--dod", "d", "--follows", "none"); err != nil {
		t.Fatalf("create in the worktree: %v\n%s", err, out)
	}
	s, err := ticket.Discover(wt)
	if err != nil {
		t.Fatal(err)
	}
	ts, err := s.List()
	if err != nil || len(ts) != 1 {
		t.Fatalf("List in the worktree = %v, %v", ts, err)
	}
	id := ticket.Handle(ts[0].ID)
	// Bypasses the gate: these tests are about where logbook writes, not
	// about the pipeline into the terminal lane.
	if _, err := s.Mutate(id, func(tk *ticket.Ticket) error { return tk.Doc().SetScalar(ticket.FieldStatus, "done") }); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt, "work.txt"), []byte("work\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, wt, "add", "work.txt")
	gitRun(t, wt, "commit", "--quiet", "-m", "fix("+id+"): work")

	out, err := runCLI(t, wt, "logbook", id, "--json")
	if err != nil {
		t.Fatalf("logbook in the worktree: %v\n%s", err, out)
	}
	var payload struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("unmarshal %q: %v", out, err)
	}
	return payload.Path
}

// Known limit, decided on APQM4Y: a worktree of a shared board reads the
// logbook of its own branch, the view git gives. A ticket filed in the main
// checkout after the branch was cut is listed there and shows up in the
// worktree only once the branches are merged.
func TestWorktreeOfSharedBoardReadsItsOwnBranchLogbook(t *testing.T) {
	dir, wt := sharedBoardWorktree(t)
	path := logbookFrom(t, dir)
	id := ticket.Handle(strings.SplitN(filepath.Base(path), "-", 2)[0])

	if out, err := runCLI(t, dir, "logbook", "--since", "0"); err != nil || !strings.Contains(out, id) {
		t.Fatalf("logbook in the main checkout does not list %s: %v\n%s", id, err, out)
	}
	if out, err := runCLI(t, wt, "logbook", "--since", "0"); err != nil || strings.Contains(out, id) {
		t.Fatalf("logbook in the worktree lists %s, filed only in the main checkout: %v\n%s", id, err, out)
	}
}

// isUnder reports whether path lies inside base. Both sides go through
// EvalSymlinks first: on Windows the temp directory comes back once as the
// 8.3 short form (RUNNER~1) and once as the long one, and on macOS /var is a
// link to /private/var, so a plain filepath.Rel would call one directory two.
func isUnder(t *testing.T, base, path string) bool {
	t.Helper()
	b, err := filepath.EvalSymlinks(base)
	if err != nil {
		t.Fatalf("resolve %s: %v", base, err)
	}
	p, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("resolve %s: %v", path, err)
	}
	rel, err := filepath.Rel(b, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
