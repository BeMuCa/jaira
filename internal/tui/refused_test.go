package tui

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

const sharedID = "01AAAAAAAAAAAAAAAAAAAAAAAB"

// twoWriters is ada's board after she changed the goal of a shared ticket and
// grace, from the same state, changed what fields says. Ada's board has sent
// nothing yet and knows nothing of grace's write.
func twoWriters(t *testing.T, fields map[string]string) (m *Model, y *refsync.Syncer, bare string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	bare = filepath.Join(root, "board.git")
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
	y = refsync.New(s, "origin", "ada")
	s.Recorder, s.Source = y, y
	if _, err := s.Create(map[string]string{
		ticket.FieldID: sharedID, ticket.FieldTitle: "shared", ticket.FieldStatus: "backlog", ticket.FieldCreator: "ada",
	}, nil, "# shared\n"); err != nil {
		t.Fatal(err)
	}
	m, err = New(s)
	if err != nil {
		t.Fatal(err)
	}
	m.refSync, m.width, m.height = y, 100, 30
	m.Update(fetchRefs(y)())
	if m.refused != "" {
		t.Fatalf("nothing was refused yet: %q", m.refused)
	}

	if _, err := s.Mutate(sharedID, func(tk *ticket.Ticket) error { return tk.Doc().SetScalar(ticket.FieldGoal, "ada's goal") }); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, "grace")
	run(t, root, "git", "clone", "--quiet", bare, other)
	grace := &gitref.Repo{Dir: other, Remote: "origin", AuthorName: "grace"}
	if err := grace.Fetch(); err != nil {
		t.Fatal(err)
	}
	content, sha, err := grace.Read(sharedID)
	if err != nil {
		t.Fatal(err)
	}
	d, err := ticket.ParseDoc(content)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range fields {
		err = errors.Join(err, d.SetScalar(k, v))
	}
	if err := errors.Join(err, ticket.TouchBy(d, "grace")); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.Write(sharedID, d.Bytes(), sha); err != nil {
		t.Fatal(err)
	}
	return m, y, bare
}

// The board's own send meets a teammate who changed the same field. The board
// names the ticket and what settles it, until somebody does.
func TestTheBoardShowsAWriteATeammateBeat(t *testing.T) {
	m, y, _ := twoWriters(t, map[string]string{ticket.FieldGoal: "grace's goal"})
	m.Update(fetchRefs(y)())
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	if out := m.render(); !strings.Contains(out, "held, 'jaira resolve <id>' settles what both sides changed: AAAAAB (goal)") {
		t.Fatalf("the board does not say it:\n%s", out)
	}
	if lost := y.LostRaces(); len(lost) != 1 {
		t.Fatalf("%d on file, want 1: the board only shows it", len(lost))
	}
}

// A teammate took the ticket off the board before this board's own send. It says
// so on the board itself, on every reload until somebody deals with it, and
// leaves the refusal on file.
func TestTheBoardShowsAWriteThatWasNotSent(t *testing.T) {
	m, y, bare := twoWriters(t, nil)
	run(t, bare, "git", "update-ref", "-d", gitref.RefName(sharedID))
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

// A fetch in the background may have met the conflict; the board says so even
// where its own send reaches nothing, and until it is settled.
func TestTheBoardNamesAHeldTicketWithoutARemote(t *testing.T) {
	held := []refsync.Report{{Result: outbox.Result{ID: "01AAAAAAAAAAAAAAAAAAAAAAAB", Kind: outbox.KindTicket, Outcome: outbox.Held, Fields: []string{"goal"}}}}
	got := refusedLine(nil, held)
	if !strings.Contains(got, "AAAAAB (goal)") || !strings.Contains(got, "jaira resolve") || strings.Contains(got, "jaira fetch") {
		t.Errorf("the board says %q", got)
	}
}

// A teammate who changed another field beats nobody: both changes are on the
// remote and the board has nothing to say, whoever wrote later.
func TestTheBoardIsSilentAboutAWriteThatWasMerged(t *testing.T) {
	for _, stamp := range []string{"", "2000-01-01T00:00:00Z", "2099-01-01T00:00:00Z"} { // "": grace leaves it as it was
		fields := map[string]string{ticket.FieldTitle: "shared by grace"}
		if stamp != "" {
			fields[ticket.FieldUpdatedAt] = stamp
		}
		m, y, bare := twoWriters(t, fields)
		m.Update(fetchRefs(y)())
		if err := m.reload(); err != nil {
			t.Fatal(err)
		}
		if out := m.render(); m.refused != "" || !strings.Contains(out, "shared by grace") {
			t.Errorf("stamp %q: refused %q on the board:\n%s", stamp, m.refused, out)
		}
		if lost := y.LostRaces(); len(lost) != 0 {
			t.Errorf("stamp %q: a merged write is on file as lost: %+v", stamp, lost)
		}
		b, err := exec.Command("git", "-C", bare, "show", gitref.RefName(sharedID)+":"+sharedID+".md").CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, b)
		}
		now := string(b)
		if !strings.Contains(now, "shared by grace") || !strings.Contains(now, "ada's goal") {
			t.Errorf("stamp %q: a change is missing on the remote:\n%s", stamp, now)
		}
	}
}
