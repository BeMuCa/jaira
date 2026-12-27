package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitwt"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
	"github.com/BeMuCa/jaira/core/worker"
)

func newWorkerOverviewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "overview",
		Short: "Show every worker of yours: all projects, all your computers",
		Long: `Lists the workers of every project 'jaira projects' knows, on this computer and
on your others, those that wait for you first: computer, project, ticket, lane,
state as in 'jaira worker ls', and since when it runs. It starts in any folder.

Another computer is one whose key you confirmed with 'jaira people trust', here
and there. It tells about its workers while 'jaira worker listen' runs on it, for
a project that has a clone on both. It writes only when something changes, so one
that wrote nothing for ` + fmt.Sprint(int(remote.QuietAfter.Minutes())) + ` minutes is shown as last heard at that time:
whether its workers still run is not known then. The lines are encrypted; nobody
else with the repository can read them.

--json prints at, quiet_after_minutes, workers (each with computer,
this_computer, project, ticket, title, lane, role, since, state, question,
waits_for_person, heard, quiet), computers (computer, fingerprint, project,
heard, quiet) and problems.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			start := ""
			s, err := openStore()
			switch {
			case err == nil:
				start = project.Board(s.Root)
			case !errors.Is(err, ticket.ErrNoStore):
				return err
			}
			got := workersOverview(cmd.Context(), projectRoots(start), true)
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), got)
			}
			printOverview(cmd.OutOrStdout(), got)
			return nil
		},
	}
}

func printOverview(w io.Writer, got web.Workers) {
	stamp := func(at time.Time) string { return at.Local().Format("2006-01-02 15:04") }
	if len(got.Workers) == 0 {
		fmt.Fprintln(w, "No workers.")
	} else {
		fmt.Fprintf(w, "%-16s %-16s %-8s %-12s %-9s %-16s %s\n", "COMPUTER", "PROJECT", "TICKET", "LANE", "STATE", "SINCE", "")
	}
	for _, r := range got.Workers {
		var about []string
		if r.Waits {
			about = append(about, "waits for you")
		}
		if r.Quiet {
			about = append(about, "last heard "+stamp(r.Heard))
		}
		fmt.Fprintln(w, strings.TrimRight(fmt.Sprintf("%-16s %-16s %-8s %-12s %-9s %-16s %s", r.Computer, r.Project, r.Ticket,
			cmp.Or(r.Lane, "-"), r.State, stamp(r.Since), strings.Join(about, ", ")), " "))
		if r.Question != "" {
			fmt.Fprintf(w, "    %s\n", r.Question)
		}
	}
	for _, c := range got.Computers {
		switch {
		case c.Heard.IsZero():
			fmt.Fprintf(w, "%s, %s: nothing heard. Does 'jaira worker listen' run there?\n", c.Computer, c.Project)
		case c.Quiet:
			fmt.Fprintf(w, "%s, %s: last heard %s\n", c.Computer, c.Project, stamp(c.Heard))
		}
	}
	for _, p := range got.Problems {
		fmt.Fprintf(w, "Not known: %s\n", p)
	}
}

// waits says whether the worker needs a person: at a dialog, with a question, or with
// its ticket in a person's lane.
func (r workerRow) waits() bool {
	atWork := r.State == "working" || r.State == "starting"
	return r.State == "dialog" || r.person || r.Question != "" && !atWork
}

// overviewWorkers are the rows that belong into an overview, as another computer is
// told them. One that is gone only does where its ticket was left in the middle.
func overviewWorkers(rows []workerRow) []remote.Worker {
	var out []remote.Worker
	for _, r := range rows {
		if r.State == "gone" && (r.over || r.replaced) {
			continue
		}
		out = append(out, remote.Worker{Ticket: r.Ticket, Lane: r.Lane, Role: r.Role, State: r.State,
			Question: r.Question, Waits: r.waits(), Since: r.since.UTC()})
	}
	return out
}

// projectWorkers is what one project knows of the workers.
type projectWorkers struct {
	common   string // the git directory its records of workers lie in
	here     []remote.Worker
	others   []remote.Computer
	titles   map[string]string
	board    string // the repository behind the remote, "" for none
	problems []string
}

// workersOverview looks at every project at roots, each on its own: what cannot be
// read is named and hides nothing else. With fetch the remotes are asked first, where
// the person has another computer. It reads nothing the process keeps for its own
// command (g.dir, refs): 'jaira web' calls it too.
func workersOverview(ctx context.Context, roots []string, fetch bool) web.Workers {
	now := time.Now().UTC()
	out := web.Workers{At: now, QuietAfter: int(remote.QuietAfter.Minutes()), Workers: []web.WorkerRow{}, Computers: []web.Computer{}, Problems: []string{}}
	found := make([]projectWorkers, len(roots))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	for i, root := range roots {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			found[i] = workersOf(ctx, root, fetch)
		}()
	}
	wg.Wait()

	names := web.ProjectNames(roots)
	// Two clones of one repository here read the same lines: the one that has the
	// newer ones counts.
	type of struct{ board, id string }
	newest := map[of]int{}
	key := func(i int, c remote.Computer) of { return of{cmp.Or(found[i].board, roots[i]), c.ID} }
	at := func(i int, id string) time.Time {
		for _, c := range found[i].others {
			if c.ID == id {
				return c.Heard
			}
		}
		return time.Time{}
	}
	called := map[string]map[string]bool{hostName(): {"": true}} // name to the ids that have it
	for i := range found {
		for _, c := range found[i].others {
			if was, ok := newest[key(i, c)]; !ok || c.Heard.After(at(was, c.ID)) {
				newest[key(i, c)] = i
			}
			if called[c.Called()] == nil {
				called[c.Called()] = map[string]bool{}
			}
			called[c.Called()][c.ID] = true
		}
	}
	counted := map[string]bool{}
	for i, f := range found {
		if f.common != "" && counted[f.common] {
			f.here = nil // two boards in one repository have the same workers
		}
		counted[f.common] = true
		for _, p := range f.problems {
			out.Problems = append(out.Problems, names[i]+": "+p)
		}
		add := func(w remote.Worker, row web.WorkerRow) {
			row.Project, row.Ticket, row.Title = names[i], inbox.Clean(w.Ticket), f.titles[w.Ticket]
			row.Lane, row.Role, row.State = inbox.Clean(w.Lane), inbox.Clean(w.Role), inbox.Clean(w.State)
			row.Question, row.Waits, row.Since = inbox.Clean(w.Question), w.Waits, w.Since
			out.Workers = append(out.Workers, row)
		}
		for _, w := range f.here {
			add(w, web.WorkerRow{Computer: hostName(), Here: true, Heard: now})
		}
		for _, c := range f.others {
			if newest[key(i, c)] != i {
				continue
			}
			name := c.Called()
			if len(called[name]) > 1 && name != c.Fingerprint {
				name += " (" + c.Fingerprint + ")"
			}
			out.Computers = append(out.Computers, web.Computer{Computer: name, Fingerprint: c.Fingerprint, Project: names[i], Heard: c.Heard, Quiet: c.Quiet})
			if c.Problem != "" {
				out.Problems = append(out.Problems, names[i]+": "+name+": "+c.Problem)
			}
			for _, w := range c.Workers {
				add(w, web.WorkerRow{Computer: name, Heard: c.Heard, Quiet: c.Quiet})
			}
		}
	}
	rank := func(r web.WorkerRow) int {
		switch {
		case r.Waits:
			return 0
		case !r.Quiet:
			return 1
		}
		return 2
	}
	slices.SortStableFunc(out.Workers, func(a, b web.WorkerRow) int {
		return cmp.Or(rank(a)-rank(b), b.Since.Compare(a.Since))
	})
	return out
}

func workersOf(ctx context.Context, root string, fetch bool) (out projectWorkers) {
	problem := func(err error) { out.problems = append(out.problems, inbox.Clean(err.Error())) }
	s, err := ticket.At(root)
	if err == nil {
		err = boardReadable(s)
	}
	if err != nil {
		problem(err)
		return out
	}
	if gitwt.Top(root) == "" {
		return out // no repository: no worker has a worktree there
	}
	me := coreidentity.Aliases(root)
	s.Actor = me[0]
	y := newSyncer(s, me, nil)

	if out.common, err = gitCommonDir(root); err != nil {
		problem(err)
		return out
	}
	recs, err := worker.Records(out.common)
	if err == nil && len(recs) > 0 {
		var rows []workerRow
		rows, err = workerRows(ctx, s, recs, true)
		out.here = overviewWorkers(rows)
	}
	if err != nil {
		problem(fmt.Errorf("the workers on this computer: %w", err))
	}

	if node := y.Remote(); node != nil && y.Usable() == nil {
		peers, err := node.Peers()
		if fetch && len(peers) > 1 {
			if err := y.Repo.Fetch(); err != nil {
				problem(fmt.Errorf("the remote was not reached, so this may be old: %w", err))
			}
		}
		if len(peers) > 1 {
			out.board = y.Repo.Board()
			out.others, err = node.Computers()
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) { // no key yet: no other computer knows this one
			problem(fmt.Errorf("your other computers: %w", err))
		}
	}

	if len(out.here) == 0 && !slices.ContainsFunc(out.others, func(c remote.Computer) bool { return len(c.Workers) > 0 }) {
		return out
	}
	list, err := s.List()
	var partial *ticket.PartialError
	if err != nil && !errors.As(err, &partial) {
		problem(err)
	}
	out.titles = map[string]string{}
	for _, t := range list {
		out.titles[ticket.Handle(t.ID)] = inbox.Clean(t.Title)
	}
	return out
}
