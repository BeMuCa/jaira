package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/queue"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Each of the things a watch ends on, and each that keeps it quiet.
func TestWhatAWatchedWorkerShows(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	now := time.Now()
	worker := func(change func(*workerRow)) []workerRow {
		r := workerRow{Worker: "p1", Ticket: "AB12CD", Role: "worker", Lane: "in-progress", State: "idle", agentic: true, since: now.Add(-time.Hour)}
		if change != nil {
			change(&r)
		}
		return []workerRow{r}
	}
	for name, c := range map[string]struct {
		rows []workerRow
		kind string
	}{
		"asks":                      {worker(func(r *workerRow) { r.State, r.Question = "question", "which?" }), "question"},
		"asks though halted":        {worker(func(r *workerRow) { r.Question, r.halted = "which?", true }), "question"},
		"with a person":             {worker(func(r *workerRow) { r.State, r.Lane, r.over = "done", "signoff", true }), "person"},
		"at a dialog":               {worker(func(r *workerRow) { r.State = "dialog" }), "dialog"},
		"tab gone":                  {worker(func(r *workerRow) { r.State = "gone" }), "gone"},
		"stands still":              {worker(nil), "idle"},
		"at work":                   {worker(func(r *workerRow) { r.State = "working" }), ""},
		"halted":                    {worker(func(r *workerRow) { r.halted = true }), ""},
		"halted, its tab gone":      {worker(func(r *workerRow) { r.State, r.halted = "gone", true }), ""},
		"said it waits":             {worker(func(r *workerRow) { r.waiting, r.since = true, now.Add(-19*time.Minute) }), ""},
		"waited too long":           {worker(func(r *workerRow) { r.waiting, r.since = true, now.Add(-21*time.Minute) }), "idle"},
		"its ticket moved just now": {worker(func(r *workerRow) { r.updated = now.Add(-time.Minute) }), ""},
		"its lane's agent works":    {append(worker(nil), workerRow{Worker: "p2", Ticket: "AB12CD", Role: "review", State: "working"}), ""},
	} {
		if got := ticketStands(c.rows, time.Time{}, now); got.kind != c.kind {
			t.Errorf("%s: %q (%s), want %q", name, got.kind, got.line, c.kind)
		}
	}
	// Idle for a moment only, as far as the watch saw: not yet.
	if got := ticketStands(worker(nil), now.Add(-time.Second), now); got.kind != "" {
		t.Errorf("idle for a second: %q", got.kind)
	}
}

// A worker whose run stands in 'jaira queue' waits for that, and stands not still.
func TestAWorkerWaitingInTheQueueDoesNotStandStill(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	slot, err := queue.Acquire(settings.QueueDir(), queue.Entry{PID: os.Getpid(), Ticket: "AB12CD", Command: "go test", Queued: time.Now()},
		func(queue.Entry) {}, func(queue.Entry, []queue.Entry, int) {}, func(queue.Entry, time.Duration) {})
	if err != nil {
		t.Fatal(err)
	}
	row := []workerRow{{Worker: "p1", Ticket: "AB12CD", Role: "worker", State: "idle", agentic: true, since: time.Now().Add(-time.Hour)}}
	if got := ticketStands(row, time.Time{}, time.Now()); got.kind != "" {
		t.Errorf("in the queue: %q", got.line)
	}
	slot.Release()
	if got := ticketStands(row, time.Time{}, time.Now()); got.kind != "idle" {
		t.Errorf("out of it: %q", got.kind)
	}
}

// The command ends with one line, says the same state once, and a 'halt:' note
// keeps it quiet.
func TestWorkerWatchEndsWithALine(t *testing.T) {
	skipOnWindows(t)
	t.Setenv("JAIRA_USER", "berk")
	dir, _ := dodTestStore(t)
	id := createTicket(t, dir, "Login form")
	handle := ticket.Handle(id)
	gitRun(t, dir, "init", "--quiet")
	recordWorker(t, dir, handle, "idle")
	if out, err := runCLI(t, dir, "set", id, "question=which way?"); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	out, err := runCLI(t, dir, "worker", "watch", handle)
	if err != nil || !strings.HasPrefix(out, "needs you: "+handle+" asks: which way?") || strings.Count(out, "\n") != 1 {
		t.Fatalf("watch: %v\n%s", err, out)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	cmd := newWorkerWatchCmd()
	cmd.SetArgs([]string{handle, "--every", "100ms"})
	var again strings.Builder
	cmd.SetOut(&again)
	cmd.SetErr(&again)
	if err := cmd.ExecuteContext(ctx); err == nil || strings.Contains(again.String(), "asks") {
		t.Errorf("said twice: %v\n%s", err, again.String())
	}
	// A look that cannot be made keeps what was said.
	if out, err := runCLI(t, dir, "set", id, "question="); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	recordWorker(t, dir, handle, "")
	unsure, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	cmd = newWorkerWatchCmd()
	cmd.SetArgs([]string{handle, "--every", "100ms"})
	cmd.SetOut(&again)
	cmd.SetErr(&again)
	_ = cmd.ExecuteContext(unsure)
	if _, err := os.Stat(filepath.Join(dir, ".git", "jaira", "watch-said", handle)); err != nil {
		t.Errorf("what was said is forgotten: %v", err)
	}
	if out, err := runCLI(t, dir, "note", id, "halt: the person wants to look first"); err != nil {
		t.Fatalf("note: %v\n%s", err, out)
	}
	halted := func() string {
		out, err := runCLI(t, dir, "worker", "stands", handle, "--halted")
		if err != nil {
			t.Fatalf("stands: %v\n%s", err, out)
		}
		return strings.TrimSpace(out)
	}
	if got := halted(); got != "halt" {
		t.Errorf("after halt: %q", got)
	}
	// The stopped worker's own note does not end it; 'resume:' does.
	for _, step := range [][2]string{{"report: stopped", "halt"}, {"resume: go on", ""}} {
		note, want := step[0], step[1]
		if out, err := runCLI(t, dir, "note", id, note); err != nil {
			t.Fatalf("note: %v\n%s", err, out)
		}
		if got := halted(); got != want {
			t.Errorf("after %q: %q, want %q", note, got, want)
		}
	}
}
