package gitrepo

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Which reading of a change is due (ESGK5H). Each step commits a file, writes
// notes or both, and names the reading that is due after it and its files.
func TestHuntPlan(t *testing.T) {
	const id = "01MAY9HGH2NHQPDDJY8PESGK5H"
	const blocker, edge = "bughunt: change: blocker: a.go:1 - wrong", "bughunt: change: a.go:1 - small"
	type step struct {
		commit  string   // a file this ticket commits
		notes   []string // DONE and CLOSING are closing lines at HEAD
		want    string
		whole   []string
		diff    []string
		foreign bool // the commit names another ticket
	}
	const done, closing = "DONE", "CLOSING"
	first := step{commit: "a.go", want: ReadFirst, whole: []string{"a.go"}}
	blocked := step{notes: []string{blocker, done}, want: ReadBlocked}
	fix := step{commit: "a.go", want: ReadFix, diff: []string{"a.go"}}
	closingDue := step{notes: []string{done}, want: ReadClosing, whole: []string{"a.go"}}
	for name, tc := range map[string]struct {
		skipFixes bool
		steps     []step
	}{
		"nothing found": {steps: []step{first, {notes: []string{done}, want: ReadNothing}}},
		"an edge is corrected: only the correction is read, and no closing hunt": {steps: []step{
			first, {notes: []string{edge, done}, want: ReadNothing}, fix, {notes: []string{done}, want: ReadNothing}}},
		"a blocker: the correction, then the whole change once": {steps: []step{
			first, blocked, fix, closingDue, {notes: []string{closing}, want: ReadNothing}, fix, {notes: []string{done}, want: ReadNothing}}},
		"a new file is read whole": {steps: []step{
			first, {notes: []string{done}, want: ReadNothing},
			{commit: "new/b.go", want: ReadFix, whole: []string{"new/b.go"}},
			{commit: "a.go", want: ReadFix, whole: []string{"new/b.go"}, diff: []string{"a.go"}}}},
		"somebody else's commit is no correction": {steps: []step{
			first, {notes: []string{done}, want: ReadNothing}, {commit: "a.go", foreign: true, want: ReadNothing}}},
		"the closing hunt finds a blocker: no second one": {steps: []step{
			first, blocked, fix, closingDue, {notes: []string{blocker, closing}, want: ReadBlocked}, fix, {notes: []string{done}, want: ReadNothing}}},
		"the fourth reading finds a blocker": {steps: []step{
			first, blocked, fix, blocked, fix, blocked, fix,
			{notes: []string{blocker, done}, want: ReadLimit},
			{notes: []string{"decision (teamlead 2026-12-28): the button is blue"}, want: ReadLimit},
			{notes: []string{"decision (jaira-worker 2026-12-28): hunt: once more", "decision (worker2 2026-12-28): hunt: once more"}, want: ReadLimit},
			{commit: "a.go", want: ReadLimit},
			{notes: []string{"decision (teamlead 2026-12-28): hunt: this fix"}, want: ReadFix, diff: []string{"a.go"}},
			{notes: []string{blocker, done}, want: ReadLimit},
			{notes: []string{"decision (James Hunter 2026-12-28): hunt: a known limit"}, want: ReadClosing, whole: []string{"a.go"}}}},
		"the fourth reading is clean: the closing hunt is not lost to the limit": {steps: []step{
			first, blocked, fix, blocked, fix, blocked, fix, closingDue, {notes: []string{closing}, want: ReadNothing}}},
		"a blocker left as a known limit": {steps: []step{
			first, blocked, {notes: []string{"decision (worker 2026-12-28): hunt: no defect, the caller checks"}, want: ReadClosing, whole: []string{"a.go"}}}},
		"stop-after-fix does not skip the closing hunt": {skipFixes: true, steps: []step{
			first, blocked, {commit: "a.go", want: ReadClosing, whole: []string{"a.go"}}, {notes: []string{closing}, want: ReadNothing}}},
		"a note that quotes the lines is none": {steps: []step{
			first, {notes: []string{"testing: waits for 'bughunt: done at 1234567 - closing hunt'"}, want: ReadFirst, whole: []string{"a.go"}}}},
	} {
		t.Run(name, func(t *testing.T) {
			at := time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
			dir, repo := fixtureRepo(t)
			tk := &ticket.Ticket{ID: id, Assignee: "James Hunter", StopAfterFix: tc.skipFixes, Body: ticket.NoteHeading + "\n"}
			fixtureCommit(t, dir, map[string]string{"other.go": "x"}, "start", at)
			for i, s := range tc.steps {
				at = at.Add(time.Minute)
				if s.commit != "" {
					msg := "fix(ESGK5H): step"
					if s.foreign {
						msg = "fix(AAAAAA): step"
					}
					fixtureCommit(t, dir, map[string]string{s.commit: fmt.Sprint(i)}, msg, at)
				}
				for _, n := range s.notes {
					if n == done || n == closing {
						p, err := repo.HuntPlan(tk)
						if err != nil {
							t.Fatal(err)
						}
						kind := map[string]string{done: "fix check", closing: "closing hunt"}[n]
						count := "0 findings"
						if slices.Contains(s.notes, blocker) {
							count = "1 findings (1 change, 1 of them blockers, 0 pre-existing)"
						}
						n = "bughunt: done at " + p.Head[:9] + " - " + kind + ", " + count + "; files:"
						for _, f := range p.Files {
							n += " " + f
						}
					}
					tk.Body += "\n- **" + at.Format("2006-01-02 15:04") + " · t** — " + n + "\n"
				}
				p, err := repo.HuntPlan(tk)
				if err != nil {
					t.Fatal(err)
				}
				if p.Read != s.want || !slices.Equal(p.Whole, append([]string{}, s.whole...)) || !slices.Equal(p.Diff, append([]string{}, s.diff...)) {
					t.Fatalf("step %d: read %s, whole %v, diff %v; want %s, %v, %v", i, p.Read, p.Whole, p.Diff, s.want, s.whole, s.diff)
				}
			}
		})
	}
}

// A rebased branch has no commit to compare with: the change is read whole, a
// deleted file is no part of it.
func TestHuntPlanRebased(t *testing.T) {
	dir, repo := fixtureRepo(t)
	fixtureCommit(t, dir, map[string]string{"a.go": "a", "gone.go": "g"}, "feat(ESGK5H): start", time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC))
	git(t, dir, "rm", "-q", "gone.go")
	git(t, dir, "commit", "-q", "-m", "fix(ESGK5H): gone")
	for note, want := range map[string]string{"bughunt: change: a.go:1 - small": ReadFirst, "bughunt: change: blocker: a.go:1 - wrong": ReadClosing} {
		p, err := repo.HuntPlan(huntTicket(note, "bughunt: done at 1234567 - first hunt, 1 finding; files: a.go gone.go"))
		if err != nil {
			t.Fatal(err)
		}
		if p.Read != want || !slices.Equal(p.Whole, []string{"a.go"}) {
			t.Errorf("%s: read %s %v, want %s [a.go]", note, p.Read, p.Whole, want)
		}
		if !slices.Equal(p.Deleted, []string{"gone.go"}) {
			t.Errorf("deleted %v, want [gone.go]", p.Deleted)
		}
	}
}

func huntTicket(notes ...string) *ticket.Ticket {
	tk := &ticket.Ticket{ID: "01MAY9HGH2NHQPDDJY8PESGK5H", Path: ".jaira/tickets/x.md", Body: ticket.NoteHeading + "\n"}
	for _, n := range notes {
		tk.Body += "\n- **2026-12-28 08:00 · t** — " + n + "\n"
	}
	return tk
}

// Only commits are read. A file that is no part of the change never makes a
// reading due, or a stray one would make it due for ever; an edit of a file
// that is has to be committed first.
func TestHuntPlanUncommitted(t *testing.T) {
	dir, repo := fixtureRepo(t)
	plan := func(want string, uncommitted []string, notes ...string) Plan {
		t.Helper()
		p, err := repo.HuntPlan(huntTicket(notes...))
		if err != nil {
			t.Fatal(err)
		}
		if p.Read != want || !slices.Equal(p.Uncommitted, uncommitted) {
			t.Errorf("read %s, uncommitted %v; want %s, %v", p.Read, p.Uncommitted, want, uncommitted)
		}
		return p
	}
	at := time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
	fixtureCommit(t, dir, map[string]string{"other.go": "o"}, "start", at)
	plan(ReadMissing, nil)
	write(t, dir, "scratch.txt", "s")
	plan(ReadMissing, []string{"scratch.txt"})
	head := fixtureCommit(t, dir, map[string]string{"a.go": "a"}, "feat(ESGK5H): a", at)
	write(t, dir, "scratch.txt", "s2")
	if p := plan(ReadFirst, []string{"scratch.txt"}); !slices.Equal(p.Files, []string{"a.go"}) {
		t.Errorf("files %v, want a.go alone", p.Files)
	}
	done := "bughunt: done at " + head + " - first hunt, 0 findings; files: a.go"
	plan(ReadNothing, []string{"scratch.txt"}, done)
	write(t, dir, "a.go", "a2")
	plan(ReadCommit, []string{"a.go", "scratch.txt"}, done)
}

// Whatever makes the gate demand a hunt has one due here (ESGK5H): a commit
// that only took the ticket file along, and a merge whose conflict was solved.
func TestHuntPlanCountsWhatTheGateCounts(t *testing.T) {
	at := time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
	for name, change := range map[string]func(t *testing.T, dir string){
		"another ticket's commit with this ticket's file": func(t *testing.T, dir string) {
			fixtureCommit(t, dir, map[string]string{"f.go": "z", ".jaira/tickets/x.md": "t"}, "feat(ZZZZZZ): z", at)
		},
		"a merge": func(t *testing.T, dir string) {
			git(t, dir, "checkout", "-q", "-b", "side")
			fixtureCommit(t, dir, map[string]string{"f.go": "side"}, "side", at)
			git(t, dir, "checkout", "-q", "-")
			fixtureCommit(t, dir, map[string]string{"f.go": "main"}, "main", at)
			git(t, dir, "merge", "-q", "--no-commit", "-s", "ours", "side")
			write(t, dir, "f.go", "both")
			git(t, dir, "add", "f.go")
			git(t, dir, "commit", "-q", "-m", "chore(ESGK5H): merge side")
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir, repo := fixtureRepo(t)
			fixtureCommit(t, dir, map[string]string{"f.go": "0"}, "start", at)
			change(t, dir)
			tk := huntTicket()
			tk.Path = filepath.Join(dir, tk.Path)
			p, err := repo.HuntPlan(tk)
			if err != nil {
				t.Fatal(err)
			}
			if gate := repo.HuntCheck(tk); !gate.CodeChanged || p.Read != ReadFirst || !slices.Equal(p.Whole, []string{"f.go"}) {
				t.Fatalf("gate %+v, read %s %v; want both to see f.go", gate, p.Read, p.Whole)
			}
			tk.Body += "\n- **2026-12-28 08:00 · t** — bughunt: done at " + p.Head + " - first hunt, 0 findings; files: f.go\n"
			if p, err = repo.HuntPlan(tk); err != nil || p.Read != ReadNothing {
				t.Errorf("after the hunt: %s, %v; want nothing", p.Read, err)
			}
			// Master merged in moves HEAD and makes nothing due.
			git(t, dir, "checkout", "-q", "-b", "master2", "HEAD~1")
			fixtureCommit(t, dir, map[string]string{"up.go": "u"}, "feat(YYYYYY): up", at)
			git(t, dir, "checkout", "-q", "-")
			git(t, dir, "merge", "-q", "--no-ff", "-m", "chore(ESGK5H): merge master", "master2")
			if p, err = repo.HuntPlan(tk); err != nil || p.Read != ReadNothing {
				t.Errorf("after a merge from master: %s, %v; want nothing", p.Read, err)
			}
		})
	}
}
