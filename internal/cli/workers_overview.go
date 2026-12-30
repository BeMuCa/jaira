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
	"github.com/BeMuCa/jaira/core/refsync"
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

Another computer is one whose key you confirmed with 'jaira people trust --own', here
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
			ctx, cancel := context.WithTimeout(cmd.Context(), time.Minute)
			defer cancel()
			got := (&overview{fetch: 10 * time.Second}).workers(ctx, projectRoots(start))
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
// told them. One that is gone only does where its ticket was left in the middle, and
// one nobody answers for not once its ticket is finished or it was started again.
func overviewWorkers(rows []workerRow) []remote.Worker {
	var out []remote.Worker
	for _, r := range rows {
		finished := r.over && !r.person
		if r.State == "gone" && (r.over || r.replaced) || r.State == "unknown" && (finished || r.replaced) {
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
	here     []workerRow
	others   []remote.Computer
	titles   map[string]string
	board    string // the repository behind the remote, "" for none
	problems []string
}

const (
	// looksWithin bounds the questions to Herdr and Claude Code about one project.
	looksWithin = 10 * time.Second
	// fetchesAtOnce keeps many projects on one server from being turned away there.
	fetchesAtOnce = 6
	// lookAfter is what of the time stays for the look once the remotes were asked.
	lookAfter = 20 * time.Second
)

// overview looks at the workers of all projects. A look that hangs is joined by the
// next one, so 'jaira web' keeps one of them.
type overview struct {
	// fetch asks the remotes first and waits this long for each; 0 asks none.
	fetch time.Duration

	mu      sync.Mutex
	running map[string]*projectLook // by root
}

type projectLook struct {
	done  chan struct{}
	found projectWorkers // once done is closed
}

func (o *overview) look(root string) *projectLook {
	o.mu.Lock()
	defer o.mu.Unlock()
	if l := o.running[root]; l != nil {
		return l
	}
	if o.running == nil {
		o.running = map[string]*projectLook{}
	}
	l := &projectLook{done: make(chan struct{})}
	o.running[root] = l
	go func() {
		// Not the context of whoever asked first: others may wait for it too.
		l.found = workersOf(context.Background(), root)
		o.mu.Lock()
		defer o.mu.Unlock()
		delete(o.running, root)
		close(l.done)
	}()
	return l
}

// workers looks at every project at roots, each on its own: what cannot be read, or
// not before ctx ends, is named and hides nothing else. It reads nothing the process
// keeps for its own command (g.dir, refs): 'jaira web' calls it too.
func (o *overview) workers(ctx context.Context, roots []string) web.Workers {
	var notFetched []error
	if o.fetch > 0 {
		asking, cancel := ctx, func() {}
		if end, ok := ctx.Deadline(); ok {
			asking, cancel = context.WithDeadline(ctx, end.Add(-lookAfter))
		}
		notFetched = fetchAll(asking, roots, o.fetch)
		cancel()
	}
	looks := make([]*projectLook, len(roots))
	for i, root := range roots {
		looks[i] = o.look(root)
	}
	found := make([]projectWorkers, len(roots))
	for i, l := range looks {
		select {
		case <-l.done:
			found[i] = l.found
			continue
		case <-ctx.Done():
		}
		select {
		case <-l.done: // both were ready
			found[i] = l.found
		default:
			found[i].problems = []string{"it did not answer in time, so its workers are missing here"}
		}
	}
	for i, err := range notFetched {
		if err != nil {
			found[i].problems = append(found[i].problems, inbox.Clean("the remote was not reached, so this may be old: "+err.Error()))
		}
	}
	now := time.Now().UTC()
	out := web.Workers{At: now, QuietAfter: int(remote.QuietAfter.Minutes()), Workers: []web.WorkerRow{}, Computers: []web.Computer{}, Problems: []string{}}

	names := web.ProjectNames(roots)
	// Two clones of one repository here read the same lines: the one that has the
	// newer ones counts.
	type of struct{ board, id string }
	type from struct {
		clone int
		heard time.Time
	}
	newest := map[of]from{}
	key := func(i int, c remote.Computer) of { return of{cmp.Or(found[i].board, roots[i]), c.ID} }
	called := map[string]map[string]bool{hostName(): {"": true}} // name to the ids that have it
	for i := range found {
		for _, c := range found[i].others {
			if was, ok := newest[key(i, c)]; !ok || c.Heard.After(was.heard) {
				newest[key(i, c)] = from{i, c.Heard}
			}
			if called[c.Called()] == nil {
				called[c.Called()] = map[string]bool{}
			}
			called[c.Called()][c.ID] = true
		}
	}
	// Two boards in one repository have the same agents: each is shown by the board
	// that lists its ticket. Where none does, only the copy in the worktree may be left,
	// and that is the outermost board's.
	type agent struct{ common, pane string }
	type board struct {
		at  int
		has bool // the ticket in its list
	}
	shownBy := map[agent]board{}
	for i, f := range found {
		for _, r := range f.here {
			a := agent{f.common, r.Worker}
			// Not by the row's lane: that may come from the worktree's copy, which is
			// the same file whichever board asks.
			_, has := f.titles[r.Ticket]
			if was, ok := shownBy[a]; !ok || !was.has && (has || len(roots[i]) < len(roots[was.at])) {
				shownBy[a] = board{i, has}
			}
		}
	}
	for i, f := range found {
		for _, p := range f.problems {
			out.Problems = append(out.Problems, names[i]+": "+p)
		}
		add := func(w remote.Worker, row web.WorkerRow) {
			row.Project, row.Ticket, row.Title = names[i], inbox.Clean(w.Ticket), cmp.Or(f.titles[w.Ticket], row.Title)
			row.Lane, row.Role, row.State = inbox.Clean(w.Lane), inbox.Clean(w.Role), inbox.Clean(w.State)
			row.Question, row.Waits, row.Since = inbox.Clean(w.Question), w.Waits, w.Since
			out.Workers = append(out.Workers, row)
		}
		for _, r := range f.here {
			if shownBy[agent{f.common, r.Worker}].at != i {
				continue
			}
			for _, w := range overviewWorkers([]workerRow{r}) {
				add(w, web.WorkerRow{Computer: hostName(), Here: true, Heard: now, Title: inbox.Clean(r.Title)})
			}
		}
		for _, c := range f.others {
			if newest[key(i, c)].clone != i {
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

// syncerAt opens the board at root, with a nil syncer where it is in no repository.
func syncerAt(root string) (*ticket.Store, *refsync.Syncer, error) {
	s, err := ticket.At(root)
	if err == nil {
		err = boardReadable(s)
	}
	if err != nil || gitwt.Top(root) == "" {
		return s, nil, err
	}
	me := coreidentity.Aliases(root)
	s.Actor = me[0]
	return s, newSyncer(s, me, nil), nil
}

// fetchAll asks the remote of every project at roots, also where no other computer is
// known: only the remote says that there is none. It returns an error per root. A remote
// that hangs is waited for no longer than within, so that it takes no turn from another
// one. Its git is left to end by itself: ended while it writes a ref it would leave a
// lock behind that fails every later fetch.
func fetchAll(ctx context.Context, roots []string, within time.Duration) []error {
	errs := make([]error, len(roots))
	slots := make(chan struct{}, fetchesAtOnce)
	var wg sync.WaitGroup
	for i, root := range roots {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				errs[i] = errors.New("other remotes took too long")
				return
			}
			defer func() { <-slots }()
			waiting, cancel := context.WithTimeout(ctx, within)
			defer cancel()
			done := make(chan error, 1)
			go func() {
				_, y, err := syncerAt(root)
				if err != nil || y == nil || y.Usable() != nil {
					done <- nil // the look says what is wrong with it
					return
				}
				done <- y.Repo.Fetch()
			}()
			select {
			case errs[i] = <-done:
			case <-waiting.Done():
				errs[i] = errors.New("it did not answer in time")
			}
		}()
	}
	wg.Wait()
	return errs
}

func workersOf(ctx context.Context, root string) (out projectWorkers) {
	problem := func(err error) { out.problems = append(out.problems, inbox.Clean(err.Error())) }
	s, y, err := syncerAt(root)
	if err != nil {
		problem(err)
		return out
	}
	if y == nil {
		return out // no repository: no worker has a worktree there
	}

	if out.common, err = gitCommonDir(root); err != nil {
		problem(err)
		return out
	}
	recs, err := worker.Records(out.common)
	if err == nil && len(recs) > 0 {
		out.here, err = workerRows(ctx, s, recs, true, looksWithin)
	}
	if err != nil {
		problem(fmt.Errorf("the workers on this computer: %w", err))
	}

	if node := y.Remote(); node != nil && y.Usable() == nil {
		peers, err := node.Peers()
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
