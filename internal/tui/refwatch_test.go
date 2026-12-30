package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/road"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// watchedBoard is an open board in a linked working tree, and a store in the main
// one that writes the ticket sharedID the way another worker's command does. The
// ticket has no file where the board is: only its ref tells of it.
func watchedBoard(t *testing.T, initArgs ...string) (m *Model, main *ticket.Store) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	clone, tree := filepath.Join(root, "main"), filepath.Join(root, "tree")
	run(t, root, "git", append([]string{"init", "--quiet"}, append(initArgs, clone)...)...)
	run(t, clone, "git", "config", "user.name", "ada")
	run(t, clone, "git", "config", "user.email", "ada@example.test")
	run(t, clone, "git", "remote", "add", "origin", filepath.Join(root, "nowhere.git"))
	run(t, clone, "git", "commit", "--quiet", "--allow-empty", "-m", "init")
	run(t, clone, "git", "worktree", "add", "--quiet", tree)
	open := func(dir string) *ticket.Store {
		s, err := ticket.At(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Init(); err != nil {
			t.Fatal(err)
		}
		return s
	}
	main = open(clone)
	y := refsync.New(main, "origin", "ada")
	main.Recorder, main.Source = y, y
	if _, err := main.Create(map[string]string{
		ticket.FieldID: sharedID, ticket.FieldTitle: "shared", ticket.FieldStatus: "backlog", ticket.FieldCreator: "ada",
	}, nil, "# shared\n"); err != nil {
		t.Fatal(err)
	}
	m, err := New(open(tree))
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 100, 30
	t.Cleanup(m.Close)
	if got := byID(t, m, sharedID).Status; got != "backlog" {
		t.Fatalf("the board starts with the ticket in %q", got)
	}
	return m, main
}

// needsReftable skips the test where git does not know that ref format yet.
func needsReftable(t *testing.T) {
	t.Helper()
	if out, err := exec.Command("git", "init", "--quiet", "--ref-format=reftable", t.TempDir()).CombinedOutput(); err != nil {
		t.Skipf("this git has no reftable: %s", out)
	}
}

// workerMoves is a worker's move in the main working tree.
func workerMoves(t *testing.T, s *ticket.Store, status string) {
	t.Helper()
	if _, err := s.Mutate(sharedID, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldStatus, status)
	}); err != nil {
		t.Fatal(err)
	}
}

// awaitEvent hands the board what its watcher reports, and nothing else — no
// tick — until the ticket shows in status.
func awaitEvent(t *testing.T, m *Model, status string) {
	t.Helper()
	deadline := time.After(30 * time.Second)
	for byID(t, m, sharedID).Status != status {
		select {
		case paths := <-m.watch:
			m.Update(changeMsg{paths: paths})
		case <-deadline:
			t.Fatalf("no event brought the move to %s; the board shows %s", status, byID(t, m, sharedID).Status)
		}
	}
}

// drain takes the events that are still under way, so that the next one is of
// what the test does next.
func drain(m *Model) {
	for {
		select {
		case paths := <-m.watch:
			m.Update(changeMsg{paths: paths})
		case <-time.After(time.Second):
			return
		}
	}
}

// A move in another working tree shows through the event of its ref, also after
// git has packed the refs and deleted the folders they lay in — more than once,
// since each time the watches on those folders go with them.
func TestRefMoveInAnotherWorktreeShowsByEvent(t *testing.T) {
	for _, c := range []struct {
		name string
		init []string
		pack []string
	}{
		{name: "pack-refs", pack: []string{"pack-refs", "--all", "--prune"}},
		{name: "gc", pack: []string{"gc", "--quiet"}},
		{name: "reftable", init: []string{"--ref-format=reftable"}, pack: []string{"pack-refs", "--all"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if len(c.init) > 0 {
				needsReftable(t)
			}
			m, main := watchedBoard(t, c.init...)
			m.startWatching()
			if m.closer == nil {
				t.Skip("no file watcher on this platform")
			}
			workerMoves(t, main, "todo")
			awaitEvent(t, m, "todo")
			for _, moves := range [][]string{{"in-progress", "human"}, {"backlog", "todo"}} {
				run(t, main.Root, "git", c.pack...)
				if _, err := os.Stat(filepath.Join(main.Root, ".git", "refs", "jaira-local", "tickets")); err == nil {
					t.Fatal("git left the folder of the refs: this test packs nothing")
				}
				// The first move makes the folders again, which their parent
				// tells; the second one only a watch on the new folder.
				for _, status := range moves {
					drain(m)
					workerMoves(t, main, status)
					awaitEvent(t, m, status)
				}
			}
		})
	}
}

// What moves a branch or this checkout's HEAD is an event too: the open ticket's
// diff and commit list come from there.
func TestBranchAndHeadAreEvents(t *testing.T) {
	t.Run("files", func(t *testing.T) { branchAndHeadAreEvents(t) })
	t.Run("reftable", func(t *testing.T) {
		needsReftable(t)
		branchAndHeadAreEvents(t, "--ref-format=reftable")
	})
}

func branchAndHeadAreEvents(t *testing.T, initArgs ...string) {
	t.Helper()
	m, main := watchedBoard(t, initArgs...)
	run(t, m.store.Root, "git", "branch", "other")
	m.startWatching()
	if m.closer == nil {
		t.Skip("no file watcher on this platform")
	}
	for _, c := range []struct {
		name, dir string
		git       []string
	}{
		{"a branch in a new folder, elsewhere", main.Root, []string{"checkout", "--quiet", "-b", "feat/new/folder"}},
		{"a commit on it", main.Root, []string{"commit", "--quiet", "--allow-empty", "-m", "work"}},
		{"another branch here", m.store.Root, []string{"checkout", "--quiet", "other"}},
		{"a detached HEAD here", m.store.Root, []string{"checkout", "--quiet", "--detach"}},
		{"a commit on that", m.store.Root, []string{"commit", "--quiet", "--allow-empty", "-m", "work"}},
	} {
		drain(m)
		m.diffFor, m.derivedFor = sharedID, sharedID
		run(t, c.dir, "git", c.git...)
		select {
		case paths := <-m.watch:
			m.Update(changeMsg{paths: paths})
		case <-time.After(30 * time.Second):
			t.Fatalf("%s: no event", c.name)
		}
		if m.diffFor != "" || m.derivedFor != "" {
			t.Errorf("%s: the open ticket's diff and commits were not asked for again", c.name)
		}
	}
}

// A git that failed gave no answer: the board asks again at the next tick, for
// the roads as for the refs, and shows what it had until then.
func TestFailedGitIsAskedAgain(t *testing.T) {
	m, main := watchedBoard(t)
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is not on PATH")
	}
	bin := t.TempDir()
	fail := func(pattern string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\ncase \"$*\" in "+pattern+") exit 1;; esac\nexec '"+real+"' \"$@\"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if runtime.GOOS == "windows" {
		t.Skip("the fake git is a shell script")
	}
	path := os.Getenv("PATH")

	m.roads = []*road.Road{{Name: "kept"}}
	fail("*refs/jaira/roads*")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+path)
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	if len(m.roads) != 1 || !m.refsAt.IsZero() {
		t.Errorf("roads that could not be read: %d shown, asked again at the next tick: %v", len(m.roads), m.refsAt.IsZero())
	}

	s, err := ticket.At(main.Root)
	if err != nil {
		t.Fatal(err)
	}
	s.EnableCache()
	fail("*--git-common-dir*")
	if got := s.CommonGitDir(); got != "" {
		t.Fatalf("the fake git answered %q", got)
	}
	t.Setenv("PATH", path)
	if got, want := s.RepoStateDir(), main.RepoStateDir(); got != want {
		t.Errorf("after one failure the board keeps its state in %s, the CLI in %s", got, want)
	}
}

// Without a single event — nothing is watched here — the board shows the move
// with the first tick that is due to ask git, and that comes within 30 seconds.
func TestRefMoveShowsWithoutEvents(t *testing.T) {
	m, main := watchedBoard(t)
	workerMoves(t, main, "todo")

	m.Update(tickMsg(time.Now()))
	if got := byID(t, m, sharedID).Status; got != "backlog" {
		t.Fatalf("a tick before the time asked git: the board shows %q", got)
	}
	if refReadEvery()+interval(settings.EveryBoardFiles) > 30*time.Second {
		t.Fatalf("a change can take %s to show", refReadEvery()+interval(settings.EveryBoardFiles))
	}
	m.refsAt = time.Now().Add(-refReadEvery())
	m.Update(tickMsg(time.Now()))
	if got := byID(t, m, sharedID).Status; got != "todo" {
		t.Fatalf("the tick that is due did not ask git: the board shows %q", got)
	}
}

// An idle tick starts no git process: git is off the PATH for it, and nothing
// the board shows of the refs is lost.
func TestIdleTickStartsNoGit(t *testing.T) {
	m, _ := watchedBoard(t)
	log := filepath.Join(t.TempDir(), "log")
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\necho \"$*\" >> '"+log+"'\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	for range 3 {
		m.Update(tickMsg(time.Now()))
	}
	if b, err := os.ReadFile(log); err == nil {
		t.Errorf("an idle tick ran git:\n%s", b)
	}
	if got := byID(t, m, sharedID).Status; got != "backlog" {
		t.Errorf("the ticket without a file shows as %q", got)
	}

	// A git that fails when the board does ask keeps the last reading.
	m.refsAt = time.Time{}
	m.Update(tickMsg(time.Now()))
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), "for-each-ref") {
		t.Skip("the fake git is not run on this platform")
	}
	byID(t, m, sharedID)
	if !m.refsAt.IsZero() {
		t.Error("a failed reading counts as one, so the next tick will not try again")
	}
}
