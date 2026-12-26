package tui

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// The board's own send loses to a teammate. It says so on the board itself, on
// every reload until somebody deals with it, and leaves the refusal on file.
func TestTheBoardShowsAWriteATeammateBeat(t *testing.T) {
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
	s.Recorder, s.Source = y, y
	id := "01AAAAAAAAAAAAAAAAAAAAAAAB"
	if _, err := s.Create(map[string]string{
		ticket.FieldID: id, ticket.FieldTitle: "shared", ticket.FieldStatus: "backlog", ticket.FieldCreator: "ada",
	}, nil, "# shared\n"); err != nil {
		t.Fatal(err)
	}
	m, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	m.refSync, m.width, m.height = y, 100, 30
	m.Update(fetchRefs(y)())
	if m.refused != "" {
		t.Fatalf("nothing was refused yet: %q", m.refused)
	}

	if _, err := s.Mutate(id, func(tk *ticket.Ticket) error { return tk.Doc().SetScalar(ticket.FieldGoal, "ada's") }); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, "grace")
	run(t, root, "git", "clone", "--quiet", bare, other)
	grace := &gitref.Repo{Dir: other, Remote: "origin", AuthorName: "grace"}
	if err := grace.Fetch(); err != nil {
		t.Fatal(err)
	}
	content, sha, err := grace.Read(id)
	if err != nil {
		t.Fatal(err)
	}
	theirs := strings.Replace(string(content), "title: shared", "title: shared by grace\nupdated-by: grace", 1)
	if _, err := grace.Write(id, []byte(theirs), sha); err != nil {
		t.Fatal(err)
	}

	m.Update(fetchRefs(y)())
	for _, width := range []int{100, 60} {
		m.width = width
		if err := m.reload(); err != nil {
			t.Fatal(err)
		}
		if out := m.render(); !strings.Contains(out, "not sent, run 'jaira fetch' and repeat: AAAAAB") {
			t.Fatalf("the board does not say it:\n%s", out)
		}
	}
	lost := y.LostRaces()
	if len(lost) != 1 {
		t.Fatalf("%d on file, want 1: the board only shows it", len(lost))
	}
	y.Told(lost)
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	if m.refused != "" {
		t.Errorf("dealt with and still shown: %q", m.refused)
	}
}
