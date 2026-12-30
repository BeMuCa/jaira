package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/queue"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/worker"
)

// How long a worker may stand still, the same as the cockpit's STALLED_MS and
// WAITS_MS. stallSettle is how long a watch has to have seen it idle itself: a
// worker between two turns is idle for a moment, however long ago it wrote.
var (
	stalledAfter   = 5 * time.Minute
	waitsAfter     = 20 * time.Minute
	stallSettle    = time.Minute
	watchHereEvery = 15 * time.Second
)

// haltedAt is when the ticket's newest note said 'halt:', as whoever stops a
// worker on purpose writes: a standstill then is nobody's news. Any later note
// ends it, and it says nothing of a worker started afterwards.
func haltedAt(t *ticket.Ticket) (time.Time, bool) {
	notes := ticket.Notes(t.Doc().Body())
	if len(notes) == 0 || !strings.HasPrefix(strings.TrimSpace(notes[len(notes)-1].Text), "halt:") {
		return time.Time{}, false
	}
	return notes[len(notes)-1].At, true
}

// standing is what a watched ticket shows. kind "" is nothing to say; key tells
// one occurrence from the next, so that each is said once.
type standing struct{ kind, key, line string }

// ticketStands judges the agents of one ticket, rows newest first. idleSince is
// when its worker was first seen idle, zero where nobody knows.
func ticketStands(rows []workerRow, idleSince, now time.Time) standing {
	// The one that carries the ticket; a lane's own agent counts where no other is.
	var carrier *workerRow
	isBusy, atDialog := false, (*workerRow)(nil)
	for i := range rows {
		r := &rows[i]
		if r.replaced {
			continue
		}
		isBusy = isBusy || r.State == "working" || r.State == "starting"
		if r.State == "dialog" {
			atDialog = r
		}
		if carrier == nil || !carries(carrier.Role) && carries(r.Role) {
			carrier = r
		}
	}
	if carrier == nil {
		return standing{}
	}
	id, lane := carrier.Ticket, carrier.Lane
	switch {
	case carrier.Question != "":
		return standing{"question", "question " + carrier.Question, fmt.Sprintf("needs you: %s asks: %s (jaira show %s)", id, carrier.Question, id)}
	case carrier.over:
		return standing{"person", "person " + lane, fmt.Sprintf("%s is in %s", id, lane)}
	case carrier.halted:
		return standing{}
	case atDialog != nil:
		return standing{"dialog", "dialog " + atDialog.Worker, fmt.Sprintf("needs you: %s waits at a dialog in %s, which only a person answers", id, atDialog.Worker)}
	case isBusy:
		return standing{}
	case carrier.State == "gone":
		return standing{"gone", "gone " + carrier.Worker, fmt.Sprintf("%s: the tab of its worker %s is gone, or claude in it, while it is in %s", id, carrier.Worker, lane)}
	case carrier.State != "idle" || !carrier.agentic || queued(id):
		return standing{}
	}
	moved := carrier.since
	for _, t := range []time.Time{carrier.updated, filesMoved(carrier.Worktree)} {
		if t.After(moved) {
			moved = t
		}
	}
	limit := stalledAfter
	if carrier.waiting {
		limit = waitsAfter
	}
	if now.Sub(moved) < limit || !idleSince.IsZero() && now.Sub(idleSince) < stallSettle {
		return standing{}
	}
	return standing{"idle", "idle " + strconv.FormatInt(moved.Unix(), 10), fmt.Sprintf("%s: its worker %s stands still in %s for %d minutes: neither the ticket, nor its files, nor the queue move", id, carrier.Worker, lane, int(now.Sub(moved).Minutes()))}
}

func carries(role string) bool { return role == "worker" || role == "dispatch" }

// queued says whether a run of the ticket stands or runs in 'jaira queue': its
// worker waits for that, idle or not.
func queued(handle string) bool {
	line, _ := queue.List(settings.QueueDir())
	return slices.ContainsFunc(line, func(e queue.Entry) bool { return strings.EqualFold(e.Ticket, handle) })
}

// filesMoved is when something in the worktree last changed: a changed or new
// file, or a commit.
func filesMoved(dir string) time.Time {
	var last time.Time
	if dir == "" {
		return last
	}
	git := func(args ...string) string {
		out, err := exec.Command("git", append([]string{"-C", dir, "--no-optional-locks"}, args...)...).Output()
		if err != nil {
			return ""
		}
		return string(out)
	}
	if sec, err := strconv.ParseInt(strings.TrimSpace(git("log", "-1", "--format=%ct")), 10, 64); err == nil {
		last = time.Unix(sec, 0)
	}
	top := strings.TrimSpace(git("rev-parse", "--show-toplevel"))
	entries := strings.Split(git("status", "--porcelain", "-z", "--untracked-files=all"), "\x00")
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		if len(e) < 4 {
			continue
		}
		if e[0] == 'R' || e[0] == 'C' {
			i++ // the old name follows
		}
		if info, err := os.Lstat(filepath.Join(top, e[3:])); err == nil && info.ModTime().After(last) {
			last = info.ModTime()
		}
	}
	return last
}

// ticketRows are the agents of the ticket, newest first.
func ticketRows(ctx context.Context, s *ticket.Store, handle string) ([]workerRow, error) {
	recs, err := workerRecords(g.dir)
	if err != nil {
		return nil, err
	}
	recs = slices.DeleteFunc(recs, func(r worker.Record) bool { return !strings.EqualFold(r.Handle(), handle) })
	if len(recs) == 0 {
		return nil, nil
	}
	return workerRows(ctx, s, recs, true, 0)
}

// watchHere waits until one of the tickets has something to say, prints a line
// each and returns.
func watchHere(ctx context.Context, cmd *cobra.Command, s *ticket.Store, ids []string, every time.Duration) error {
	common, err := gitCommonDir(g.dir)
	if err != nil {
		return err
	}
	said := filepath.Join(common, "jaira", "watch-said")
	var handles []string
	for _, id := range ids {
		t, err := s.Load(id)
		if err != nil {
			return err
		}
		h := ticket.Handle(t.ID)
		rows, err := ticketRows(ctx, s, h)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return fail(ExitNotFound, "no_worker", "no worker jaira started for %s runs in this repository; one on another computer: server.sh watch", h)
		}
		handles = append(handles, h)
	}
	idle := map[string]time.Time{}
	for {
		var news []string
		// Kept as said only once printed: a look that fails or is cut off loses nothing.
		toKeep := map[string]string{}
		for _, h := range handles {
			rows, err := ticketRows(ctx, s, h)
			if err != nil {
				return err
			}
			now := time.Now()
			if !slices.ContainsFunc(rows, func(r workerRow) bool { return r.State == "idle" }) {
				delete(idle, h)
			} else if idle[h].IsZero() {
				idle[h] = now
			}
			st := ticketStands(rows, idle[h], now)
			if len(rows) == 0 {
				st = standing{"gone", "gone", h + ": no worker of it is known here any more"}
			}
			path := filepath.Join(said, h)
			if st.kind == "" {
				// A look that could not be made says nothing about what was said.
				if slices.ContainsFunc(rows, func(r workerRow) bool { return !r.replaced && r.State == "unknown" }) {
					continue
				}
				// Over: the next of the same kind is news again.
				if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
				continue
			}
			if before, _ := os.ReadFile(path); string(before) == st.key {
				continue
			}
			toKeep[path] = st.key
			news = append(news, st.line)
		}
		if len(news) > 0 {
			w := cmd.OutOrStdout()
			if g.jsonOut {
				err = emit(w, map[string]any{"lines": news})
			} else {
				_, err = fmt.Fprintln(w, strings.Join(news, "\n"))
			}
			if err != nil {
				return err
			}
			if err := os.MkdirAll(said, 0o755); err != nil {
				return err
			}
			for path, key := range toKeep {
				if err := os.WriteFile(path, []byte(key), 0o644); err != nil {
					return err
				}
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(every):
		}
	}
}

// newWorkerStandsCmd is the same judgement for server.sh, which asks on the
// machine a worker runs on.
func newWorkerStandsCmd() *cobra.Command {
	var since int64
	var halted bool
	cmd := &cobra.Command{
		Use:    "stands <id>",
		Short:  "Say whether an idle worker of the ticket stands still, for server.sh",
		Hidden: true,
		Args:   exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			t, err := s.Load(args[0])
			if err != nil {
				return err
			}
			if halted {
				if _, ok := haltedAt(t); ok {
					fmt.Fprintln(cmd.OutOrStdout(), "halt")
				}
				return nil
			}
			rows, err := ticketRows(cmd.Context(), s, ticket.Handle(t.ID))
			if err != nil {
				return err
			}
			// The caller saw its tab idle since then; here it may only be
			// known by its record.
			for i := range rows {
				if carries(rows[i].Role) && rows[i].State != "question" && rows[i].State != "done" {
					rows[i].State = "idle"
				}
			}
			var from time.Time
			if since > 0 {
				from = time.Unix(since, 0)
			}
			if ticketStands(rows, from, time.Now()).kind == "idle" {
				fmt.Fprintln(cmd.OutOrStdout(), "idle")
			}
			return nil
		},
	}
	cmd.Flags().Int64Var(&since, "since", 0, "since when the tab is idle, in seconds since 1970")
	cmd.Flags().BoolVar(&halted, "halted", false, "say whether the ticket was stopped on purpose")
	return cmd
}
