package gitrepo

import (
	"fmt"
	"os"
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
			{notes: []string{"decision (worker 2026-12-28): once more"}, want: ReadLimit},
			{commit: "a.go", want: ReadLimit},
			{notes: []string{"decision (teamlead 2026-12-28): this fix"}, want: ReadFix, diff: []string{"a.go"}},
			{notes: []string{blocker, done}, want: ReadLimit}}},
		"the fourth reading is clean: the closing hunt is not lost to the limit": {steps: []step{
			first, blocked, fix, blocked, fix, blocked, fix, closingDue, {notes: []string{closing}, want: ReadNothing}}},
		"a blocker left as a known limit": {steps: []step{
			first, blocked, {notes: []string{"decision (worker 2026-12-28): no defect, the caller checks"}, want: ReadClosing, whole: []string{"a.go"}}}},
		"stop-after-fix does not skip the closing hunt": {skipFixes: true, steps: []step{
			first, blocked, {commit: "a.go", want: ReadClosing, whole: []string{"a.go"}}, {notes: []string{closing}, want: ReadNothing}}},
		"a note that quotes the lines is none": {steps: []step{
			first, {notes: []string{"testing: waits for 'bughunt: done at 1234567 - closing hunt'"}, want: ReadFirst, whole: []string{"a.go"}}}},
	} {
		t.Run(name, func(t *testing.T) {
			at := time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
			dir, repo := fixtureRepo(t)
			tk := &ticket.Ticket{ID: id, StopAfterFix: tc.skipFixes, Body: ticket.NoteHeading + "\n"}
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
						n = "bughunt: done at " + p.Head[:9] + " - " + kind + ", 0 findings; files:"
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

// A rebased branch has no commit to compare with: the change is read whole. A
// change not committed yet is part of it, a deleted file is not.
func TestHuntPlanRebasedAndUncommitted(t *testing.T) {
	const id = "01MAY9HGH2NHQPDDJY8PESGK5H"
	at := time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
	dir, repo := fixtureRepo(t)
	fixtureCommit(t, dir, map[string]string{"a.go": "a", "gone.go": "g"}, "feat(ESGK5H): start", at)
	line := func(kind string) *ticket.Ticket {
		return &ticket.Ticket{ID: id, Body: ticket.NoteHeading + "\n\n- **2026-12-28 08:00 · t** — " + kind + "\n" +
			"\n- **2026-12-28 08:01 · t** — bughunt: done at 1234567 - first hunt, 1 finding; files: a.go gone.go\n"}
	}
	for path, text := range map[string]string{"new.go": "n", ".jaira/tags": "x"} {
		path = filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Join(dir, "gone.go")); err != nil {
		t.Fatal(err)
	}
	for note, want := range map[string]string{"bughunt: change: a.go:1 - small": ReadFirst, "bughunt: change: blocker: a.go:1 - wrong": ReadClosing} {
		p, err := repo.HuntPlan(line(note))
		if err != nil {
			t.Fatal(err)
		}
		if p.Read != want || !slices.Equal(p.Whole, []string{"a.go", "new.go"}) {
			t.Errorf("%s: read %s %v, want %s [a.go new.go]", note, p.Read, p.Whole, want)
		}
	}
}
