package tui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// The board queues every write it makes, and used to have no moment to send
// them: Flush ran only after a CLI command. Somebody working a whole day in the
// board left the team looking at yesterday's tickets, and their own accepted
// work came back as a card because the ref still said what it said that
// morning.
func TestTheBoardSendsWhatItQueuedWithoutACommand(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))

	bare := filepath.Join(root, "board.git")
	run(t, root, "git", "init", "--bare", "--quiet", bare)
	clone := filepath.Join(root, "ada")
	run(t, root, "git", "clone", "--quiet", bare, clone)
	run(t, clone, "git", "config", "user.name", "ada")
	run(t, clone, "git", "config", "user.email", "ada@example.test")

	s, err := ticket.At(clone)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.Actor = "ada"
	y := refsync.New(s, "origin", "ada")
	s.Recorder = y
	s.Source = y

	id := ticket.NewID(time.Now())
	if _, err := s.Create(map[string]string{
		ticket.FieldID: id, ticket.FieldTitle: "written in the board",
		ticket.FieldStatus: "backlog", ticket.FieldCreator: "ada",
	}, nil, "# written in the board\n"); err != nil {
		t.Fatalf("create: %v", err)
	}

	// Nothing has been sent yet: this is the state the board used to sit in
	// for as long as it stayed open.
	repo := &gitref.Repo{Dir: clone, Remote: "origin", AuthorName: "ada"}
	if _, err := repo.SHA(id); err == nil {
		t.Fatal("the write reached the remote before anything sent it")
	}

	// What the board's own background run does, with no command in sight.
	msg := fetchRefs(y)()
	if got, ok := msg.(refFetchedMsg); ok && got.err != nil {
		t.Fatalf("background run: %v", got.err)
	}

	if _, err := repo.SHA(id); err != nil {
		t.Errorf("the board's background run did not send the queued write: %v", err)
	}
	if _, ok := y.Pending(id); ok {
		t.Error("the write is still queued after the board ran")
	}
}

// The board's own fetch brings in a teammate's milestone, as 'jaira fetch'
// does, and says so on its status line: nobody should have to run a command
// beside the board to see the team's plan.
func TestTheBoardFetchBringsInMilestones(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	bare := filepath.Join(root, "board.git")
	run(t, root, "git", "init", "--bare", "--quiet", bare)
	open := func(who string) (*ticket.Store, *refsync.Syncer, *gitref.Repo) {
		clone := filepath.Join(root, who)
		run(t, root, "git", "clone", "--quiet", bare, clone)
		run(t, clone, "git", "config", "user.name", who)
		run(t, clone, "git", "config", "user.email", who+"@example.test")
		s, err := ticket.At(clone)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Init(); err != nil {
			t.Fatal(err)
		}
		s.Actor = who
		y := refsync.New(s, "origin", who)
		s.Recorder = y
		s.Source = y
		return s, y, &gitref.Repo{Dir: clone, Remote: "origin", AuthorName: who}
	}
	_, _, adaRepo := open("ada")
	bobStore, bobSync, _ := open("bob")

	ms := milestone.New("backend", 45, nowish())
	ms.ID = "K3F9QZ"
	if _, err := adaRepo.WriteMilestone(ms.ID, ms.FileName(), ms.Bytes(), ""); err != nil {
		t.Fatal(err)
	}

	m, err := New(bobStore)
	if err != nil {
		t.Fatal(err)
	}
	msg := fetchRefs(bobSync)()
	if got, ok := msg.(refFetchedMsg); !ok || got.err != nil {
		t.Fatalf("background run: %#v", msg)
	}
	m.Update(msg)

	if _, err := os.Stat(filepath.Join(milestone.Dir(bobStore.Root), ms.FileName())); err != nil {
		t.Errorf("the milestone did not arrive on disk: %v", err)
	}
	if line := m.flashLine(); !strings.Contains(line, "milestones updated: backend") {
		t.Errorf("status line is %q", line)
	}
}

func run(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=ada", "GIT_AUTHOR_EMAIL=ada@example.test",
		"GIT_COMMITTER_NAME=ada", "GIT_COMMITTER_EMAIL=ada@example.test",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
}

// A milestone edit made in the board whose send is refused, because a teammate
// wrote the ref first, must survive: the board's next fetch used to replace the
// file with the teammate's version and the edit was gone. It is merged into the
// teammate's version instead (base: the ref as the edit was leased on) and goes
// out with the next send.
func TestARejectedMilestoneFlushKeepsTheLocalEdit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	bare := filepath.Join(root, "board.git")
	run(t, root, "git", "init", "--bare", "--quiet", bare)
	open := func(who string) (*ticket.Store, *refsync.Syncer, *gitref.Repo) {
		clone := filepath.Join(root, who)
		run(t, root, "git", "clone", "--quiet", bare, clone)
		run(t, clone, "git", "config", "user.name", who)
		run(t, clone, "git", "config", "user.email", who+"@example.test")
		s, err := ticket.At(clone)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Init(); err != nil {
			t.Fatal(err)
		}
		s.Actor = who
		y := refsync.New(s, "origin", who)
		s.Recorder = y
		s.Source = y
		return s, y, &gitref.Repo{Dir: clone, Remote: "origin", AuthorName: who}
	}
	_, _, adaRepo := open("ada")
	bobStore, bobSync, _ := open("bob")

	ms := milestone.New("backend", 45, nowish())
	ms.ID = "K3F9QZ"
	if _, err := adaRepo.WriteMilestone(ms.ID, ms.FileName(), ms.Bytes(), ""); err != nil {
		t.Fatal(err)
	}
	m, err := New(bobStore)
	if err != nil {
		t.Fatal(err)
	}
	m.Update(fetchRefs(bobSync)())

	// bob edits the goal in the board: written to the file, queued.
	if _, err := milestone.Edit(bobStore.Root, bobStore, bobSync, "backend", func(ms *milestone.Milestone) error {
		ms.SetGoal("bob's goal")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// ada writes the ref first: another field.
	lease, err := adaRepo.MilestoneSHA(ms.ID)
	if err != nil {
		t.Fatal(err)
	}
	theirs := milestone.FromBytes(ms.FileName(), ms.Bytes())
	theirs.SetColour(46)
	if _, err := adaRepo.WriteMilestone(ms.ID, ms.FileName(), theirs.Bytes(), lease); err != nil {
		t.Fatal(err)
	}

	msg := fetchRefs(bobSync)()
	if got, ok := msg.(refFetchedMsg); !ok || got.err != nil {
		t.Fatalf("background run: %#v", msg)
	}
	m.Update(msg)

	got, err := milestone.Load(bobStore.Root, "backend")
	if err != nil {
		t.Fatal(err)
	}
	if got.Goal != "bob's goal" || got.Colour != 46 {
		t.Errorf("goal %q colour %d: bob's edit and ada's must both be there", got.Goal, got.Colour)
	}
	if line := m.flashLine(); !strings.Contains(line, "backend") || !strings.Contains(line, "merged") {
		t.Errorf("status line is %q, want it to say bob's edit was merged into the teammate's version", line)
	}
	// and it goes out with the next send
	m.Update(fetchRefs(bobSync)())
	adaRepo.Fetch()
	_, content, _, err := adaRepo.ReadMilestone(ms.ID)
	if err != nil || !strings.Contains(string(content), "goal: bob's goal") {
		t.Errorf("the merged edit did not reach the remote (%v):\n%s", err, content)
	}
}

// A teammate's rename arrives with the board's background fetch: the open
// board then shows and filters under the new names without being restarted.
func TestTheBoardFetchBringsInThePeopleList(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	t.Setenv("JAIRA_USER", "")
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	bare := filepath.Join(root, "board.git")
	run(t, root, "git", "init", "--bare", "--quiet", bare)
	clone := filepath.Join(root, "bob")
	run(t, root, "git", "clone", "--quiet", bare, clone)
	run(t, clone, "git", "config", "user.name", "bob")
	run(t, clone, "git", "config", "user.email", "bob@example.test")
	s, err := ticket.At(clone)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	y := refsync.New(s, "origin", "bob")
	s.Recorder, s.Source = y, y
	m, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	if m.me != "bob" {
		t.Fatalf("before: me = %q", m.me)
	}

	// Somebody else names bob, straight on the remote.
	other := filepath.Join(root, "ada")
	run(t, root, "git", "clone", "--quiet", bare, other)
	adaRepo := &gitref.Repo{Dir: other, Remote: "origin", AuthorName: "ada", AuthorEmail: "ada@example.test"}
	if _, err := adaRepo.WritePeople([]byte("Robert: bob\n"), ""); err != nil {
		t.Fatal(err)
	}

	msg := fetchRefs(y)()
	if got, ok := msg.(refFetchedMsg); !ok || got.err != nil {
		t.Fatalf("background run: %#v", msg)
	}
	m.Update(msg)
	// Who the board acts as stays what it was at open: store, syncer and
	// commits keep naming one person one way, and "bob" is still Robert's.
	if m.me != "bob" || s.Actor != "bob" || y.Actor != "bob" {
		t.Fatalf("after the fetch: me = %q, actor = %q, syncer = %q", m.me, s.Actor, y.Actor)
	}
	if boardPeople.Load().Canonical("BOB") != "Robert" {
		t.Fatal("the board's people list was not read again")
	}
}

// A filed ticket the remote took is not told as one to send again.
func TestAFiledTicketThatWasSentIsNotToldAsUnsent(t *testing.T) {
	r := refsync.Report{Taken: true, Winner: &refsync.Winner{UpdatedBy: "ada"},
		Result: outbox.Result{ID: "01MASY05X6P152ZGE0N8MHERA9", Kind: outbox.KindTicket, Op: outbox.OpWrite}}
	got := refusedLine([]refsync.LostRace{{Report: r}}, nil)
	if !strings.Contains(got, "MHERA9 (ada)") || strings.Contains(got, "not sent") || strings.Contains(got, "first") {
		t.Errorf("got %q", got)
	}
}

// The word about the published key is said once, so a failure later in the same
// fetch must not swallow it, and it leaves the key hints their width.
func TestThePublishedKeyIsToldBesideAFailure(t *testing.T) {
	for _, err := range []error{nil, errors.New("later")} {
		for _, w := range []int{40, 80, 100} {
			m := newTestModel(t, w, 30)
			hints := strings.Count(m.statusBar(m.height), "\n")
			m.Update(refFetchedMsg{keyed: true, err: err})
			bar := stripANSI(m.statusBar(m.height))
			if words := strings.Join(strings.Fields(bar), " "); !strings.Contains(words, inbox.KeyPublished) {
				t.Errorf("%d wide, %v: the bar says\n%s", w, err, bar)
			}
			if n := strings.Count(bar, "\n"); n > hints+4 {
				t.Errorf("%d wide: the bar grew from %d to %d lines", w, hints+1, n+1)
			}
			for _, l := range strings.Split(bar, "\n") {
				if lipgloss.Width(l) > w {
					t.Errorf("%d wide: %q is wider", w, l)
				}
			}
		}
	}
}
