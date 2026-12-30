package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// holdsFixture builds a board with inDone tickets already accepted (updated a
// minute apart, oldest first) and one mover in todo, and returns everything a
// test needs to push the mover over the done lane's cap.
func holdsFixture(t *testing.T, inDone int) (string, *ticket.Store, []*ticket.Ticket, *ticket.Ticket) {
	t.Helper()
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(dir, "no-lanes"))
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	// These tests pin the holds mechanics, but the builtin done is a doorway
	// (logbook-on-entry) — materialise the board's lane files and give done a
	// cap instead.
	if out, err := runCLI(t, dir, "list"); err != nil {
		t.Fatalf("materialise lanes: %v\n%s", err, out)
	}
	laneFile := filepath.Join(dir, ".jaira", "lanes", "done.md")
	if _, err := os.Stat(laneFile); err != nil {
		t.Fatalf("lane files not materialised: %v", err)
	}
	capped := "---\nid: done\nname: Done\nafter: signoff\nprecedence: 60\nagentic: false\nterminal: true\nrequires-outcome: true\nrequires-nonmodel-signal: true\nrequires-commits: true\nholds: 10\ndescription: capped for these tests\n---\n"
	if err := os.WriteFile(laneFile, []byte(capped), 0o644); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	var done []*ticket.Ticket
	for i := 0; i < inDone; i++ {
		stamp := base.Add(time.Duration(i) * time.Minute)
		tk, err := s.Create(map[string]string{
			ticket.FieldID:        ticket.NewID(stamp),
			ticket.FieldTitle:     fmt.Sprintf("t%02d", i),
			ticket.FieldStatus:    "done",
			ticket.FieldCreatedAt: ticket.FormatTime(stamp),
			ticket.FieldUpdatedAt: ticket.FormatTime(stamp),
		}, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		done = append(done, tk)
	}
	stamp := base.Add(time.Duration(inDone) * time.Minute)
	mover, err := s.Create(map[string]string{
		ticket.FieldID:        ticket.NewID(stamp),
		ticket.FieldTitle:     "mover",
		ticket.FieldStatus:    "todo",
		ticket.FieldCreatedAt: ticket.FormatTime(stamp),
		ticket.FieldUpdatedAt: ticket.FormatTime(stamp),
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	return dir, s, done, mover
}

func countInLane(t *testing.T, s *ticket.Store, lane string) int {
	t.Helper()
	ts, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	n := 0
	for _, tk := range ts {
		if tk.Status == lane {
			n++
		}
	}
	return n
}

// The eleventh arrival pushes the oldest out: done holds ten, and the move that
// lands a ticket there says which ticket left and how to get it back.
func TestMoveIntoACappedLaneTrimsTheOldest(t *testing.T) {
	pressed(t)
	dir, s, done, mover := holdsFixture(t, 10)
	out, err := runCLI(t, dir, "move", ticket.Handle(mover.ID), "--to", "done", "--force")
	if err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	if !strings.Contains(out, "left for the logbook") || !strings.Contains(out, "jaira restore") {
		t.Errorf("move output does not report the trim:\n%s", out)
	}
	if !strings.Contains(out, ticket.Handle(done[0].ID)) {
		t.Errorf("move output does not name the oldest ticket %s:\n%s", ticket.Handle(done[0].ID), out)
	}
	if _, err := os.Stat(done[0].Path); !os.IsNotExist(err) {
		t.Errorf("oldest ticket %s is still on the board", ticket.Handle(done[0].ID))
	}
	if n := countInLane(t, s, "done"); n != 10 {
		t.Errorf("done holds %d tickets after the move, want 10", n)
	}
}

// Exactly at the cap nothing moves: ten in done is the promise, not nine.
func TestMoveUpToTheCapTrimsNothing(t *testing.T) {
	pressed(t)
	dir, s, _, mover := holdsFixture(t, 9)
	out, err := runCLI(t, dir, "move", ticket.Handle(mover.ID), "--to", "done", "--force")
	if err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	if strings.Contains(out, "logbook") {
		t.Errorf("a move up to the cap reported a trim:\n%s", out)
	}
	if n := countInLane(t, s, "done"); n != 10 {
		t.Errorf("done holds %d tickets after the move, want 10", n)
	}
}

func TestMoveJSONCarriesTheTrim(t *testing.T) {
	pressed(t)
	dir, _, done, mover := holdsFixture(t, 10)
	out, err := runCLI(t, dir, "move", ticket.Handle(mover.ID), "--to", "done", "--force", "--json")
	if err != nil {
		t.Fatalf("move --json: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"trimmed"`) || !strings.Contains(out, ticket.Handle(done[0].ID)) {
		t.Errorf("--json output lacks the trimmed ticket %s:\n%s", ticket.Handle(done[0].ID), out)
	}
}

// A failed trim must not fail a move that landed: exit stays 0, the success
// line and next step survive, and the failure is named on stderr. A non-zero
// exit would send an agent into a retry that short-circuits already-in-lane
// and never trims — the lane would stay over cap for good.
func TestMoveSurvivesATrimFailureAndSaysSo(t *testing.T) {
	pressed(t)
	dir, s, _, mover := holdsFixture(t, 10)
	// One unreadable ticket makes List refuse, so the trim aborts by design.
	if err := os.WriteFile(filepath.Join(s.TicketsDir(), "broken.md"), []byte("not frontmatter at all"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, dir, "move", ticket.Handle(mover.ID), "--to", "done", "--force")
	if err != nil {
		t.Fatalf("a trim failure failed the move: %v\n%s", err, out)
	}
	if !strings.Contains(out, "→ done") {
		t.Errorf("the move's success line is missing:\n%s", out)
	}
	if !strings.Contains(out, "trimming the done lane failed") {
		t.Errorf("the trim failure is not reported:\n%s", out)
	}
	after, err := s.Load(mover.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != "done" {
		t.Errorf("mover is in %q, want done", after.Status)
	}
}

func TestMoveJSONCarriesTheTrimError(t *testing.T) {
	pressed(t)
	dir, s, _, mover := holdsFixture(t, 10)
	if err := os.WriteFile(filepath.Join(s.TicketsDir(), "broken.md"), []byte("not frontmatter at all"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, dir, "move", ticket.Handle(mover.ID), "--to", "done", "--force", "--json")
	if err != nil {
		t.Fatalf("move --json: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"trim_error"`) || !strings.Contains(out, `"moved"`) {
		t.Errorf("--json output lacks trim_error next to the successful move:\n%s", out)
	}
}

// A capped lane that keeps a ticket still owing an after-done step says so
// plainly: the move reports it as kept, never as a failed trim, in text and
// in --json alike.
func TestMoveIntoACappedLaneNamesWhatItKeepsWithoutAFailure(t *testing.T) {
	pressed(t)
	for _, asJSON := range []bool{false, true} {
		dir, s, done, mover := holdsFixture(t, 10)
		// Appended to the file, not through the CLI: a write would make the
		// oldest ticket the newest and take it out of the overflow.
		f, err := os.OpenFile(done[0].Path, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString("\n## After done\n\n- [ ] upload the video\n"); err != nil {
			t.Fatal(err)
		}
		f.Close()
		args := []string{"move", ticket.Handle(mover.ID), "--to", "done", "--force"}
		if asJSON {
			args = append(args, "--json")
		}
		out, err := runCLI(t, dir, args...)
		if err != nil {
			t.Fatalf("move: %v\n%s", err, out)
		}
		if strings.Contains(out, "lane failed") || strings.Contains(out, "trim_error") {
			t.Errorf("a ticket kept on purpose is reported as a failure:\n%s", out)
		}
		want := "kept in done: " + ticket.Handle(done[0].ID)
		if asJSON {
			want = `"kept"`
		}
		if !strings.Contains(out, want) || !strings.Contains(out, "upload the video") {
			t.Errorf("output does not name the kept ticket and its step (want %q):\n%s", want, out)
		}
		if _, err := s.Load(done[0].ID); err != nil {
			t.Errorf("the owing ticket left the board: %v", err)
		}
	}
}

// Finishing a ticket files nothing, and cutting files the lot. The two halves
// are one test because the point is the order: tickets pile up in done while
// people work, and one person decides, once, to account for them.
//
// It used to be one act. A move into done filed everything standing there, so
// somebody finishing their own ticket swept forty-nine of other people's into a
// commit named after a single handle, and undoing it was all or nothing.
func TestFinishingFilesNothingAndCuttingFilesTheLot(t *testing.T) {
	pressed(t)
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(dir, "no-lanes"))
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		stamp := base.Add(time.Duration(i) * time.Minute)
		if _, err := s.Create(map[string]string{
			ticket.FieldID: ticket.NewID(stamp), ticket.FieldTitle: fmt.Sprintf("t%02d", i),
			ticket.FieldStatus: "done", ticket.FieldCreatedAt: ticket.FormatTime(stamp),
			ticket.FieldUpdatedAt: ticket.FormatTime(stamp),
		}, nil, ""); err != nil {
			t.Fatal(err)
		}
	}
	stamp := base.Add(time.Hour)
	mover, err := s.Create(map[string]string{
		ticket.FieldID: ticket.NewID(stamp), ticket.FieldTitle: "mover",
		ticket.FieldStatus: "todo", ticket.FieldCreatedAt: ticket.FormatTime(stamp),
		ticket.FieldUpdatedAt: ticket.FormatTime(stamp),
	}, map[string][]string{ticket.FieldCommits: {"deadbeef"}}, "")
	if err != nil {
		t.Fatal(err)
	}

	out, err := runCLI(t, dir, "move", ticket.Handle(mover.ID), "--to", "done", "--force")
	if err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	if got := strings.Count(out, "filed to the logbook"); got != 0 {
		t.Errorf("the move filed %d ticket(s); finishing work files nothing:\n%s", got, out)
	}
	if n := countInLane(t, s, "done"); n != 4 {
		t.Errorf("done holds %d tickets, want 4 — three residents and the one just finished", n)
	}

	// The cut: one person, one command, today's folder, the whole set.
	out, err = runCLI(t, dir, "logbook", "--all")
	if err != nil {
		t.Fatalf("logbook --all: %v\n%s", err, out)
	}
	if !strings.Contains(out, "filed 4 ticket(s)") {
		t.Errorf("the cut did not report four filings:\n%s", out)
	}
	if n := countInLane(t, s, "done"); n != 0 {
		t.Errorf("done still holds %d tickets after the cut", n)
	}
	// The mover's commits survived the filing, stamped onto the filed copy.
	matches, err := filepath.Glob(filepath.Join(s.LogbookDir(), "*", filepath.Base(mover.Path)))
	if err != nil || len(matches) != 1 {
		t.Fatalf("mover not found in the logbook: %v (%d matches)", err, len(matches))
	}
	filed, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(filed), "deadbeef") {
		t.Errorf("the filed ticket lost its commits:\n%s", filed)
	}
}

// The doorway must not jam: with an unreadable ticket on the board the sweep
// reports it — and still files the arriving ticket. Before this, the arrival
// stayed in done and every later landing failed identically.
func TestTheCutKeepsFilingPastAProblem(t *testing.T) {
	pressed(t)
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(dir, "no-lanes"))
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	mover, err := s.Create(map[string]string{
		ticket.FieldID: ticket.NewID(stamp), ticket.FieldTitle: "mover",
		ticket.FieldStatus: "todo", ticket.FieldCreatedAt: ticket.FormatTime(stamp),
		ticket.FieldUpdatedAt: ticket.FormatTime(stamp),
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.TicketsDir(), "broken.md"), []byte("not frontmatter at all"), 0o644); err != nil {
		t.Fatal(err)
	}

	if out, err := runCLI(t, dir, "move", ticket.Handle(mover.ID), "--to", "done", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	out, err := runCLI(t, dir, "logbook", "--all")
	if err != nil {
		t.Fatalf("logbook --all: %v\n%s", err, out)
	}
	if !strings.Contains(out, "filed 1 ticket(s)") {
		t.Errorf("the arriving ticket was not filed:\n%s", out)
	}
	if !strings.Contains(out, "broken.md") || !strings.Contains(out, "not filed") {
		t.Errorf("the unreadable file was not reported:\n%s", out)
	}
	if _, statErr := os.Stat(mover.Path); !os.IsNotExist(statErr) {
		t.Errorf("the finished ticket is still on the board — one bad file jammed the cut")
	}
}

// Same cut, read by a machine. An agent running the cut with --json parses one
// object and nothing else: a skipped ticket reported only as prose on stderr is
// a skipped ticket it never hears about, and it would report the cut as whole.
func TestTheCutJSONCarriesWhatItSkipped(t *testing.T) {
	pressed(t)
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(dir, "no-lanes"))
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	mover, err := s.Create(map[string]string{
		ticket.FieldID: ticket.NewID(stamp), ticket.FieldTitle: "mover",
		ticket.FieldStatus: "todo", ticket.FieldCreatedAt: ticket.FormatTime(stamp),
		ticket.FieldUpdatedAt: ticket.FormatTime(stamp),
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.TicketsDir(), "broken.md"), []byte("not frontmatter at all"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, dir, "move", ticket.Handle(mover.ID), "--to", "done", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}

	out, err := runCLI(t, dir, "logbook", "--all", "--json")
	if err != nil {
		t.Fatalf("logbook --all --json: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"trim_error"`) || !strings.Contains(out, `"count": 1`) {
		t.Errorf("--json output lacks trim_error next to the successful cut:\n%s", out)
	}
}

// TestTheCutJSONNamesEachHandle pins the handle in the --all entries: the cut
// is what an agent runs, and the commit message it writes next names tickets
// by handle, not by id. 'jaira logbook <id> --json' has always carried it.
func TestTheCutJSONNamesEachHandle(t *testing.T) {
	pressed(t)
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(dir, "no-lanes"))
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	mover, err := s.Create(map[string]string{
		ticket.FieldID: ticket.NewID(stamp), ticket.FieldTitle: "mover",
		ticket.FieldStatus: "todo", ticket.FieldCreatedAt: ticket.FormatTime(stamp),
		ticket.FieldUpdatedAt: ticket.FormatTime(stamp),
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, dir, "move", ticket.Handle(mover.ID), "--to", "done", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}

	out, err := runCLI(t, dir, "logbook", "--all", "--json")
	if err != nil {
		t.Fatalf("logbook --all --json: %v\n%s", err, out)
	}
	// Not a bare handle search: the handle is the id's own tail, so looking
	// for it alone passes on the id field and pins nothing.
	if !strings.Contains(out, `"handle": "`+ticket.Handle(mover.ID)+`"`) {
		t.Errorf("--json entry does not name the handle a commit message needs:\n%s", out)
	}
	// The cut and the sweep 'move' reports render a filed ticket through the
	// same helper, so the title comes along. Pinning it here is what says the
	// two shapes are one shape and not a coincidence.
	if !strings.Contains(out, `"title": "mover"`) {
		t.Errorf("--json entry does not carry the title that 'move' reports for a swept ticket:\n%s", out)
	}
}
