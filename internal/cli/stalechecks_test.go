package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// staleBoard pulls a fresh ticket and returns what a stale checkout holds: the
// ticket's file, and a function that puts the file's earlier bytes back —
// after edit has changed them — stamped well before the ref's last write, so a
// test does not hinge on two writes landing in different seconds.
func staleBoard(t *testing.T) (clone, h, path string, putBack func(edit func(line string) string)) {
	t.Helper()
	t.Setenv("JAIRA_USER", "ada")
	clone = cloneWithRemotes(t, "origin")
	h = ticketIn(t, clone, "stale checks")
	if out, err := runCLI(t, clone, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	s, err := ticket.At(clone)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	path = tk.Path
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	putBack = func(edit func(line string) string) {
		t.Helper()
		var lines []string
		for _, line := range strings.Split(string(old), "\n") {
			if strings.HasPrefix(line, "updated-at:") {
				line = "updated-at: 2026-09-10T08:00:00Z"
			}
			lines = append(lines, edit(line))
		}
		if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return clone, h, path, putBack
}

func refBytes(t *testing.T, clone, path string) string {
	t.Helper()
	raw, _, err := (&gitref.Repo{Dir: clone}).Read(ticket.IDFromFilename(filepath.Base(path)))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func setStatusLine(to string) func(string) string {
	return func(line string) string {
		if strings.HasPrefix(line, "status:") {
			return "status: " + to
		}
		return line
	}
}

// The file says done, the ref says todo. The done check read the file, so the
// ticket was filed with a lane it never reached; it reads the ref's lane now
// and files nothing.
func TestLogbookOnADoneFileWhoseRefIsNotDoneRefusesAndFilesNothing(t *testing.T) {
	clone, h, path, putBack := staleBoard(t)
	if out, err := runCLI(t, clone, "move", h, "--to", "todo", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	flushRefs()
	putBack(setStatusLine("done"))

	out, err := runCLI(t, clone, "logbook", h)
	if err == nil {
		t.Fatalf("logbook filed a ticket whose ref is in todo:\n%s", out)
	}
	if !strings.Contains(err.Error(), "todo") {
		t.Errorf("the refusal does not name the ref's lane: %v", err)
	}
	if _, serr := os.Stat(path); serr != nil {
		t.Errorf("the ticket left the board: %v", serr)
	}
	if m, _ := filepath.Glob(filepath.Join(clone, ".jaira", "logbook", "*", "*")); len(m) != 0 {
		t.Errorf("something was filed: %v", m)
	}
	flushRefs()
	if !strings.Contains(refBytes(t, clone, path), "status: todo") {
		t.Error("the ref no longer says todo")
	}
}

// Filing picks a ticket by the lane its file is in — logbook --all, a trim. If
// the ref has it elsewhere, Store.Logbook refuses and names the lane.
func TestStoreLogbookRefusesATicketWhoseRefIsInAnotherLane(t *testing.T) {
	clone, h, path, putBack := staleBoard(t)
	if out, err := runCLI(t, clone, "move", h, "--to", "todo", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	flushRefs()
	putBack(setStatusLine("done"))
	prev := g.dir
	g.dir = clone
	t.Cleanup(func() { g.dir = prev })
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	if tk.Status != "done" {
		t.Fatalf("setup: the file says %q", tk.Status)
	}
	if _, err := s.Logbook(tk.ID, "ada-test"); err == nil || !strings.Contains(err.Error(), "todo") {
		t.Fatalf("Logbook on a ticket moved on its ref: %v", err)
	}
	if _, serr := os.Stat(path); serr != nil {
		t.Errorf("the ticket left the board: %v", serr)
	}
}

// The file holds no claim, the ref holds another session's. Reading the file
// gave session B the claim without --steal; it reads the ref's claim now.
func TestClaimOnAFileWithoutAClaimWhoseRefIsClaimedRefusesWithoutSteal(t *testing.T) {
	clone, h, path, putBack := staleBoard(t)
	if out, err := runCLI(t, clone, "claim", h, "--session", "session-a"); err != nil {
		t.Fatalf("claim: %v\n%s", err, out)
	}
	flushRefs()
	putBack(func(line string) string { return line })

	out, err := runCLI(t, clone, "claim", h, "--session", "session-b")
	if err == nil {
		t.Fatalf("session b took session a's claim:\n%s", out)
	}
	if !strings.Contains(err.Error(), "session-a") {
		t.Errorf("the refusal does not name the holder: %v", err)
	}
	flushRefs()
	if got := refBytes(t, clone, path); !strings.Contains(got, "claimed-by: session-a") {
		t.Errorf("the ref lost session a's claim:\n%s", got)
	}
}

// The file is an in-progress ticket without an outcome, the ref has it in
// critique with the implementer's. A reviewer's --what must not replace it, and
// the refusal must come before the staging that would write it onto the ref.
func TestMoveWhatOnAStaleInProgressFileKeepsTheOutcomeOnTheRef(t *testing.T) {
	clone, h, path, putBack := staleBoard(t)
	if out, err := runCLI(t, clone, "move", h, "--to", "in-progress", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	flushRefs()
	s, err := ticket.At(clone)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	inProgress, err := os.ReadFile(tk.Path)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, clone, "move", h, "--to", "critique", "--force",
		"--what", "IMPLEMENTER-WHAT", "--why", "IMPLEMENTER-WHY", "--resolves", "IMPLEMENTER-RES"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	flushRefs()
	if err := os.WriteFile(path, inProgress, 0o644); err != nil {
		t.Fatal(err)
	}
	putBack(setStatusLine("in-progress"))

	out, err := runCLI(t, clone, "move", h, "--to", "optimize", "--what", "REVIEWER-WHAT")
	if err == nil {
		t.Fatalf("the reviewer's --what was accepted:\n%s", out)
	}
	if !strings.Contains(err.Error(), "outcome-what") {
		t.Errorf("the refusal is not the outcome guard's: %v", err)
	}
	flushRefs()
	got := refBytes(t, clone, path)
	if !strings.Contains(got, "IMPLEMENTER-WHAT") || strings.Contains(got, "REVIEWER-WHAT") {
		t.Errorf("the implementer's outcome did not survive on the ref:\n%s", got)
	}
}

// The board reads a file behind its ref as the ref's state (K6BGB0), so
// logbook --all never sees this ticket in done: it stays where the board shows
// it, in todo, and nothing is filed.
func TestLogbookAllOnADoneFileWhoseRefIsNotDoneFilesNothing(t *testing.T) {
	clone, h, path, putBack := staleBoard(t)
	if out, err := runCLI(t, clone, "move", h, "--to", "todo", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	flushRefs()
	putBack(setStatusLine("done"))

	out, err := runCLI(t, clone, "logbook", "--all")
	if _, serr := os.Stat(path); serr != nil {
		t.Errorf("the ticket left the board: %v\n%s", serr, out)
	}
	if m, _ := filepath.Glob(filepath.Join(clone, ".jaira", "logbook", "*", "*")); len(m) != 0 {
		t.Errorf("logbook --all filed a ticket whose ref is in todo: %v", m)
	}
	if err != nil {
		t.Errorf("logbook --all: %v\n%s", err, out)
	}
}

// staleSyncedTicket opens the store on a ticket sync owns, whose file is stamped
// behind a ref that has since gained a goal, and returns the file's bytes.
// putBack cannot build it: the bytes it keeps predate the source field.
func staleSyncedTicket(t *testing.T) (s *ticket.Store, h string, stale []byte) {
	t.Helper()
	clone, h, path, _ := staleBoard(t)
	prev := g.dir
	g.dir = clone
	t.Cleanup(func() { g.dir = prev })
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Mutate(h, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(sourceField, sourceAgentTask)
	}); err != nil {
		t.Fatal(err)
	}
	flushRefs()
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Mutate(h, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldGoal, "the ref's goal")
	}); err != nil {
		t.Fatal(err)
	}
	flushRefs()
	var lines []string
	for _, line := range strings.Split(string(old), "\n") {
		if strings.HasPrefix(line, "updated-at:") {
			line = "updated-at: 2026-09-10T08:00:00Z"
		}
		lines = append(lines, line)
	}
	stale = []byte(strings.Join(lines, "\n"))
	if err := os.WriteFile(path, stale, 0o644); err != nil {
		t.Fatal(err)
	}
	return s, h, stale
}

func TestSyncUpdateOnAStaleFileWithoutGoalKeepsTheRefsGoal(t *testing.T) {
	s, h, _ := staleSyncedTicket(t)
	tk, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	m := &taskMap{ByTaskID: map[string]string{}, ByHash: map[string]string{}}
	if _, err := m.update(s, tk.ID, Task{ID: "1", Subject: tk.Title, Description: "from the task list"}); err != nil {
		t.Fatal(err)
	}
	after, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	if after.Goal != "the ref's goal" {
		t.Errorf("sync replaced the ref's goal: %q", after.Goal)
	}
}

func TestStampCommitsFromAStaleFileKeepsACommitOnlyTheRefHas(t *testing.T) {
	clone, h, path, putBack := staleBoard(t)
	prev := g.dir
	g.dir = clone
	t.Cleanup(func() { g.dir = prev })
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Mutate(h, func(tk *ticket.Ticket) error {
		return tk.Doc().SetList(ticket.FieldCommits, []string{"abc1234"})
	}); err != nil {
		t.Fatal(err)
	}
	flushRefs()
	putBack(func(l string) string { return l })
	tk, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	if len(tk.Commits) != 0 {
		t.Fatalf("setup: the stale file already has commits %v (%s)", tk.Commits, path)
	}
	if _, err := s.StampCommits(tk, nil); err != nil {
		t.Fatal(err)
	}
	after, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Commits) != 1 || after.Commits[0] != "abc1234" {
		t.Errorf("stamp from a stale file lost the ref's commit: %v", after.Commits)
	}
}

// A task gaining a blocked-by on a file that is behind its ref and holds an
// unsent write: bringing it up is refused, and the sync says so instead of
// skipping the link without a word.
func TestSyncLinkDependenciesOnAFileWithAnUnsentWriteRefuses(t *testing.T) {
	s, h, stale := staleSyncedTicket(t)
	tk, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	if err := refs.Box.Queue(tk.ID, outbox.OpWrite, stale, "", "ada"); err != nil {
		t.Fatal(err)
	}
	m := &taskMap{ByTaskID: map[string]string{"1": tk.ID, "2": "BLOCKR"}, ByHash: map[string]string{}}
	err = m.linkDependencies(s, []Task{{ID: "1", Subject: tk.Title, BlockedBy: []string{"2"}}})
	if err == nil {
		t.Fatal("linkDependencies skipped the link silently")
	}
	if !errors.Is(err, refsync.ErrUnsent) || !strings.Contains(err.Error(), "not been sent") {
		t.Errorf("the error does not name the unsent write: %v", err)
	}
}

// The file is behind its ref and holds a merge conflict: the parked
// conflict-theirs value is something the ref never had. Bringing the file up
// first dropped it and then printed "Resolved 1 field(s)"; the write is
// refused now, with the file and its parked value untouched.
func TestResolveTakeTheirsOnAStaleFileWithConflictsRefusesAndKeepsTheParkedValue(t *testing.T) {
	clone, h, path, putBack := staleBoard(t)
	if out, err := runCLI(t, clone, "move", h, "--to", "todo", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	flushRefs()
	putBack(func(line string) string {
		if strings.HasPrefix(line, "title:") {
			return line + "\nmerge-conflicts: [title]\nconflict-theirs-title: parked value"
		}
		return line
	})

	out, err := runCLI(t, clone, "resolve", h, "--take-theirs")
	if err == nil {
		t.Fatalf("resolve wrote on a stale file with conflicts:\n%s", out)
	}
	if !errors.Is(err, refsync.ErrMergeConflicts) || !strings.Contains(err.Error(), "move the file aside and pull again") {
		t.Errorf("the refusal does not say why or what to do: %v", err)
	}
	if got := report(err); got != ExitValidation {
		t.Errorf("exit code %d, want %d", got, ExitValidation)
	}
	raw, rerr := os.ReadFile(path)
	if rerr != nil {
		t.Fatal(rerr)
	}
	if !strings.Contains(string(raw), "conflict-theirs-title: parked value") || !strings.Contains(string(raw), "merge-conflicts") {
		t.Errorf("the parked value or the conflict list is gone:\n%s", raw)
	}
}
