package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/gitwt"
	"github.com/BeMuCa/jaira/core/ship"
	"github.com/BeMuCa/jaira/core/ticket"
)

// shipGreen is the note that says the full suite was green, written by 'ship
// test' and by jaira-role-pr in the same words.
const shipGreen = "whole suite: green at "

var shipGreenNote = regexp.MustCompile(`(?m)^- .*? — ` + shipGreen + `([0-9a-f]{7,64})\b`)

// shipOn says whether base holds .jaira/ship-tests, empty or not: a project
// that has the file has turned 'ship test' on.
func shipOn(repo *gitrepo.Repo, base string) bool {
	return slices.Contains(repo.FilesAt(base, ticket.DirName), ship.ConfigName)
}

// shipConfig is .jaira/ship-tests as base holds it, never as the branch under
// test does: a branch cannot name its own suite. on is false without the file.
func shipConfig(repo *gitrepo.Repo, base string) (cfg ship.Config, on bool, err error) {
	if !shipOn(repo, base) {
		return cfg, false, nil
	}
	cfg, err = ship.ParseConfig(repo.FileAt(base, filepath.Join(ticket.DirName, ship.ConfigName)))
	if err != nil {
		return cfg, true, fail(ExitValidation, "ship_tests_config", ".jaira/%s in %s: %v", ship.ConfigName, base, err)
	}
	return cfg, true, nil
}

// shipMembers is the tickets of a shipment, filed ones included, rejected ones
// left out.
func shipMembers(s *ticket.Store, name string) ([]*ticket.Ticket, error) {
	ix, _, err := boardIndex(s)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(ix.All()), func(t *ticket.Ticket) bool {
		return t.ShipsWith != name || t.Rejected.Kind != ""
	}), nil
}

// shipGreenAt is the commit a note on one of members, or a ref of this clone,
// names whose code is that of head, "" without one.
func shipGreenAt(repo *gitrepo.Repo, members []*ticket.Ticket, head string) string {
	var shas []string
	for _, t := range members {
		for _, m := range shipGreenNote.FindAllStringSubmatch(t.Body, -1) {
			shas = append(shas, m[1])
		}
	}
	shas = append(shas, repo.Green()...)
	for _, sha := range shas {
		if repo.SameCode(sha, head) {
			return sha
		}
	}
	return ""
}

// shipTested refuses, where base has turned 'ship test' on, a branch with a
// ticket of a shipment whose full suite has not run over the code here.
func shipTested(s *ticket.Store, repo *gitrepo.Repo, base string, named []string) error {
	if !shipOn(repo, base) {
		return nil
	}
	seen := map[string]bool{}
	for _, h := range named {
		t, _, err := s.LoadAnywhere(h)
		if err != nil || t.ShipsWith == "" || seen[t.ShipsWith] {
			continue
		}
		seen[t.ShipsWith] = true
		members, err := shipMembers(s, t.ShipsWith)
		if err != nil {
			return err
		}
		if shipGreenAt(repo, members, "HEAD") == "" {
			// ships-with is read as anybody wrote it, and this line is one to run.
			name, err := ship.NormalizeName(t.ShipsWith)
			if err != nil {
				name = "<name>"
			}
			return fail(ExitValidation, "ship_untested",
				"pr-gate: .jaira/%s is on, and the full suite of the shipment %q has not run green over this code — 'jaira queue run --as suite -- jaira ship test %s --base %s'",
				ship.ConfigName, t.ShipsWith, name, base)
		}
	}
	return nil
}

func shipNote(s *ticket.Store, members []*ticket.Ticket, text string) error {
	for _, m := range members {
		// A ticket that was filed away takes no note any more.
		if _, err := s.Load(m.ID); err != nil {
			continue
		}
		if _, err := s.Mutate(m.ID, func(t *ticket.Ticket) error {
			return ticket.AppendNote(t.Doc(), text, time.Now(), identity())
		}); err != nil {
			return err
		}
	}
	return nil
}

// shipFiled is the handles among ids that are filed away: they cannot be taken
// out of a shipment as they are.
func shipFiled(s *ticket.Store, ids []string) []string {
	var out []string
	for _, id := range ids {
		if _, err := s.Load(id); err != nil {
			out = append(out, ticket.Handle(id))
		}
	}
	return out
}

// shipSuite runs the full suite over one commit at a time, each in a worktree
// of its own that is removed again.
type shipSuite struct {
	cmd    *cobra.Command
	repo   *gitrepo.Repo
	words  []string
	output io.Writer
}

// green runs the suite over sha. An error is a run that says nothing about the
// code — it did not start, or a signal or the memory limit ended it — and so
// is never counted as red.
func (s shipSuite) green(sha, what string) (bool, error) {
	// Caught from before the checkout is made until it is gone: a signal in
	// between, or a closed terminal, would leave it behind.
	ctx, stop := signal.NotifyContext(s.cmd.Context(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	tmp, err := os.MkdirTemp("", "jaira-ship-test-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(tmp)
	tree := filepath.Join(tmp, "tree")
	remove, err := s.repo.Scratch(tree, sha)
	if err != nil {
		return false, err
	}
	defer remove()
	rel, err := filepath.Rel(gitwt.Top(s.repo.Dir), s.repo.Dir)
	if err != nil {
		return false, err
	}
	fmt.Fprintf(s.cmd.ErrOrStderr(), "jaira: full suite over %s (%s): %s\n", gitrepo.ShortSHA(sha), what, strings.Join(s.words, " "))
	c := exec.CommandContext(ctx, s.words[0], s.words[1:]...)
	// A grandchild that holds the output open must not keep the checkout alive.
	c.WaitDelay = 10 * time.Second
	c.Dir = filepath.Join(tree, rel)
	c.Stdout, c.Stderr = s.output, s.cmd.ErrOrStderr()
	err = c.Run()
	// An interrupted suite may still end with an exit code of its own: it says
	// nothing about the code either way. The signal that ended it may reach
	// jaira a moment after the suite is gone.
	if err != nil {
		select {
		case <-ctx.Done():
		case <-time.After(200 * time.Millisecond):
		}
	}
	if ctx.Err() != nil {
		return false, fail(ExitError, "ship_suite_failed", "the suite did not give a result: interrupted")
	}
	var ee *exec.ExitError
	switch {
	case err == nil:
		return true, nil
	// 126 and up: not runnable, not found, or ended by a signal.
	case errors.As(err, &ee) && ee.ExitCode() > 0 && ee.ExitCode() < 126:
		return false, nil
	}
	return false, fail(ExitError, "ship_suite_failed", "the suite did not give a result: %v", err)
}

func newShipTestCmd() *cobra.Command {
	var base string
	var find bool
	cmd := &cobra.Command{
		Use:   "test <name>",
		Short: "Run the full suite once over a shipment's one branch",
		Long: `Runs the full suite over exactly the commit a shipment's pull request is
opened from ('jaira ship branch'), once: green, it notes "whole suite: green at
<commit>" on the tickets, and a second run for the same code starts nothing.
jaira-role-pr reads that note, and 'jaira roles pr-gate --merge' and --land ask
for it.

A project turns this on with .jaira/ship-tests, committed in the base branch;
without the file it is off (exit 3 ship_tests_off). The file holds the command
of the full suite on one line, started directly and not through a shell, in a
fresh checkout — put what it needs first into a script — and optionally
"wait <time>" (default 30m).

A ticket is finished when it waits for acceptance or is done, with no open
question. While one is not, the others wait (exit 3 ship_waiting) until the
wait is over, counted from the last change of the longest finished one; then
the unfinished ones are taken out of the shipment, with those that are
blocked-by them, and the rest is tested. Run it again to see whether it is over.

Red, it exits 3 ship_red. Where you see whose test failed, take that ticket out
with 'jaira ship rm'. Where you do not, --find halves the shipment until the
ticket is found: it takes that one out, with those blocked by it, and says so;
run the command again for the rest. Tickets a commit names together cannot be
told apart and leave together. A test that fails only now and then blames a
ticket that did nothing.

Start it through the queue: jaira queue run --as suite -- jaira ship test <name>`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			sh, err := shipNamed(s, args[0])
			if err != nil {
				return err
			}
			repo := &gitrepo.Repo{Dir: s.WorkTree()}
			if base == "" {
				if base = repo.Base(); base == "" {
					return fail(ExitUsage, "no_such_ref", "ship test: no default branch here; pass --base <remote>/<branch>")
				}
			}
			if !repo.IsCommit(base) {
				return fail(ExitUsage, "no_such_ref", "ship test: %q is no commit here — fetch the remote first", base)
			}
			cfg, on, err := shipConfig(repo, base)
			if err != nil {
				return err
			}
			if !on {
				return fail(ExitValidation, "ship_tests_off", "%s holds no .jaira/%s, so this project does not test a shipment as one — commit the file there to turn it on", base, ship.ConfigName)
			}
			w := cmd.OutOrStdout()
			run := shipSuite{cmd: cmd, repo: repo, words: cfg.Command, output: w}
			if g.jsonOut {
				w, run.output = io.Discard, cmd.ErrOrStderr()
			}
			t := shipRun{s: s, repo: repo, name: sh.Name, base: base, wait: cfg.Wait, w: w, run: run}
			result, err := t.test(find)
			if err != nil || !g.jsonOut {
				return err
			}
			return emit(cmd.OutOrStdout(), result)
		},
	}
	cmd.Flags().StringVar(&base, "base", "", "what the pull request goes into, as <remote>/<branch>")
	cmd.Flags().BoolVar(&find, "find", false, "when red, halve the shipment until the ticket is found, and take it out")
	return cmd
}

// shipResult is what 'ship test --json' says.
type shipResult struct {
	Name   string `json:"name"`
	Branch string `json:"branch"`
	// Green is the commit the suite was green at, "" where the base holds the
	// work already.
	Green string `json:"green"`
	// Ran is false where it had run for this code already.
	Ran bool `json:"ran"`
	// Left are the tickets taken out because they were not finished in time.
	Left []string `json:"left"`
}

type shipRun struct {
	s          *ticket.Store
	repo       *gitrepo.Repo
	name, base string
	wait       time.Duration
	w          io.Writer
	run        shipSuite
}

func (r shipRun) test(find bool) (shipResult, error) {
	res := shipResult{Name: r.name, Left: []string{}}
	members, err := shipMembers(r.s, r.name)
	if err != nil {
		return res, err
	}
	if members, res.Left, err = r.depart(members); err != nil {
		return res, err
	}
	got, err := combineShip(r.repo, "test", r.name, r.base, shortHandles(idsOf(members)))
	if err != nil {
		return res, err
	}
	res.Branch = got.Branch
	if got.Arrived {
		fmt.Fprintf(r.w, "%s holds the work already: nothing to test.\n", got.Branch)
		return res, nil
	}
	head, err := r.repo.Resolve(got.Branch)
	if err != nil {
		return res, err
	}
	if sha := shipGreenAt(r.repo, members, head); sha != "" {
		res.Green = sha
		fmt.Fprintf(r.w, "%s%s already, and %s holds the same code.\n", shipGreen, gitrepo.ShortSHA(sha), got.Branch)
		return res, nil
	}
	green, err := r.run.green(head, got.Branch)
	if err != nil {
		return res, err
	}
	res.Ran = true
	if green {
		res.Green = head
		// The ref holds where every ticket is filed already; the note travels.
		if err := r.repo.MarkGreen(head); err != nil {
			return res, err
		}
		if err := shipNote(r.s, members, shipGreen+head); err != nil {
			return res, err
		}
		fmt.Fprintf(r.w, "%s%s on %s.\n", shipGreen, gitrepo.ShortSHA(head), got.Branch)
		return res, nil
	}
	if !find {
		return res, fail(ExitValidation, "ship_red",
			"the full suite is red over %s at %s, and nothing was taken out: where the failed test is one ticket's, 'jaira ship rm %s <id>'; else 'jaira ship test %s --find' halves the shipment until it is found",
			got.Branch, gitrepo.ShortSHA(head), r.name, r.name)
	}
	return res, r.find(members, head)
}

// stillIn is asked under each ticket's lock: a run takes long enough for
// somebody else to have moved one.
func (r shipRun) stillIn(t *ticket.Ticket) error {
	if t.ShipsWith != r.name {
		return fail(ExitValidation, "not_in_ship", "%s is not in the shipment %q any more: run it again", ticket.Handle(t.ID), r.name)
	}
	return nil
}

// depart is what leaves now: all finished members, once the others have had
// their wait. left are the handles taken out of the shipment.
func (r shipRun) depart(members []*ticket.Ticket) (stay []*ticket.Ticket, left []string, err error) {
	ix, _, err := boardIndex(r.s)
	if err != nil {
		return nil, nil, err
	}
	var late []string
	var since time.Time
	finished := 0
	for _, t := range members {
		if !ix.Satisfied(t.ID) {
			lanes, err := boardLanes(r.s, t.Board)
			if err != nil {
				return nil, nil, err
			}
			if !gate.AwaitsAcceptance(lanes, t.Status) || t.Question != "" {
				late = append(late, t.ID)
				continue
			}
		}
		finished++
		if since.IsZero() || t.UpdatedAt.Before(since) {
			since = t.UpdatedAt
		}
	}
	if len(late) == 0 {
		return members, []string{}, nil
	}
	names := strings.Join(shortHandles(late), ", ")
	if finished == 0 {
		return nil, nil, fail(ExitValidation, "ship_waiting", "%s: no ticket is finished yet (%s)", r.name, names)
	}
	if rest := time.Until(since.Add(r.wait)); rest > 0 {
		return nil, nil, fail(ExitValidation, "ship_waiting", "%s waits for %s for another %s; run it again then, or take them out with 'jaira ship rm %s <id>'",
			r.name, names, rest.Round(time.Second), r.name)
	}
	gone := slices.Clone(late)
	// Done members too: finished, and still not to go without what they need.
	for _, d := range ship.Dependents(members, late) {
		gone = append(gone, d.ID)
	}
	stay = slices.DeleteFunc(slices.Clone(members), func(t *ticket.Ticket) bool { return slices.Contains(gone, t.ID) })
	left = shortHandles(gone)
	if len(stay) == 0 {
		return nil, nil, fail(ExitValidation, "ship_waiting", "%s: every finished ticket is blocked-by one that is not (%s)", r.name, names)
	}
	// Unfinished work on a branch the others need would ride along.
	mixed, err := r.ridesAlong(shortHandles(idsOf(stay)), left)
	if err != nil {
		return nil, nil, err
	}
	if len(mixed) > 0 {
		return nil, nil, fail(ExitValidation, "ship_waiting", "%s cannot leave without %s: their commits are on the same branch — %s",
			r.name, strings.Join(left, ", "), strings.Join(mixed, "; "))
	}
	if filed := shipFiled(r.s, gone); len(filed) > 0 {
		return nil, nil, fail(ExitValidation, "ship_filed", "%s cannot leave: %s is filed away — 'jaira restore' brings it back", r.name, strings.Join(filed, ", "))
	}
	if err := writeShip(r.s, gone, "", r.stillIn); err != nil {
		return nil, nil, err
	}
	for _, t := range members {
		if slices.Contains(gone, t.ID) {
			if err := shipNote(r.s, []*ticket.Ticket{t}, fmt.Sprintf("taken out of the shipment %s: not finished after %s, or blocked-by one that was not", r.name, r.wait)); err != nil {
				return nil, nil, err
			}
		}
	}
	fmt.Fprintf(r.w, "Took %s out of %s: not finished after %s, or blocked-by one that was not.\n", strings.Join(left, ", "), r.name, r.wait)
	return stay, left, nil
}

// ridesAlong is the commits of gone that the branch of stay would still carry.
func (r shipRun) ridesAlong(stay, gone []string) ([]string, error) {
	got, err := combineShip(r.repo, "test", r.name, r.base, stay)
	if err != nil || got.Arrived {
		return nil, err
	}
	return r.repo.Added(r.base, got.Branch, gone)
}

// find halves the shipment until the unit that turns the suite red is found,
// and takes it out. head, holding all of it, is known to be red.
func (r shipRun) find(members []*ticket.Ticket, head string) error {
	handles := shortHandles(idsOf(members))
	after := map[string][]string{}
	for _, t := range members {
		for _, b := range t.BlockedBy {
			after[ticket.Handle(t.ID)] = append(after[ticket.Handle(t.ID)], ticket.Handle(b))
		}
	}
	trials, err := r.repo.Trials(r.base, head, handles, after)
	if err != nil {
		return err
	}
	n := len(trials.Units)
	if n == 0 {
		return fail(ExitValidation, "ship_red", "the full suite is red and no commit of the branch names a ticket of %s, so none can be found", r.name)
	}
	// What can be tested: head without all but the first units, where the
	// later ones come out on their own, and head itself.
	type point struct {
		units int
		sha   string
	}
	var points []point
	for i := 0; i < n; i++ {
		sha, ok, err := trials.Build(i)
		if err != nil {
			return err
		}
		if ok {
			points = append(points, point{i, sha})
		}
	}
	points = append(points, point{n, head})
	of := func(from, to int) string {
		var hs []string
		for _, u := range trials.Units[from:to] {
			hs = append(hs, u.Handles...)
		}
		return strings.Join(hs, ", ")
	}
	without := func(p point) string { return "without " + of(p.units, n) }
	lo, hi := 0, len(points)-1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		green, err := r.run.green(points[mid].sha, without(points[mid]))
		if err != nil {
			return err
		}
		if green {
			lo = mid
		} else {
			hi = mid
		}
	}
	// The lowest one was never run unless the search went past it.
	if lo == 0 && len(points) > 1 {
		green, err := r.run.green(points[0].sha, without(points[0]))
		if err != nil {
			return err
		}
		if !green {
			hi = 0
		}
	}
	switch {
	case len(points) == 1:
		return fail(ExitValidation, "ship_red", "the full suite is red, and %s cannot be told apart: none comes out on its own, so nothing was taken out", of(0, n))
	case hi == 0 && points[0].units == 0:
		return fail(ExitValidation, "ship_base_red", "the full suite is red without any commit of %s too — the base, or a commit that names none of them: no ticket is blamed, and none was taken out", r.name)
	case hi == 0:
		return fail(ExitValidation, "ship_red", "the full suite stays red without %s, and %s do not come out on their own: nothing was taken out", of(points[0].units, n), of(0, points[0].units))
	}
	from, to := points[lo].units, points[hi].units
	if to-from > 1 {
		return fail(ExitValidation, "ship_red", "the full suite turns red with %s, which do not apply one without the other: nothing was taken out", of(from, to))
	}
	unit := trials.Units[from]
	var ids []string
	for _, t := range members {
		if slices.Contains(unit.Handles, ticket.Handle(t.ID)) {
			ids = append(ids, t.ID)
		}
	}
	for _, d := range ship.Dependents(members, ids) {
		ids = append(ids, d.ID)
	}
	if filed := shipFiled(r.s, ids); len(filed) > 0 {
		return fail(ExitValidation, "ship_red", "the full suite turns red with %s, and nothing was taken out: %s is filed away — 'jaira restore' brings it back, then 'jaira ship rm %s <id>'",
			strings.Join(unit.Handles, ", "), strings.Join(filed, ", "), r.name)
	}
	if err := writeShip(r.s, ids, "", r.stillIn); err != nil {
		return err
	}
	gone := shortHandles(ids)
	why := fmt.Sprintf("taken out of the shipment %s: the full suite turns red with %s (commits %s, tested at %s)",
		r.name, strings.Join(unit.Handles, ", "), strings.Join(unit.Commits, " "), gitrepo.ShortSHA(points[hi].sha))
	for _, t := range members {
		if slices.Contains(ids, t.ID) {
			if err := shipNote(r.s, []*ticket.Ticket{t}, why); err != nil {
				return err
			}
		}
	}
	next := fmt.Sprintf("run 'jaira ship test %s' again for the rest", r.name)
	rest := slices.DeleteFunc(slices.Clone(handles), func(h string) bool { return slices.Contains(gone, h) })
	if len(rest) == 0 {
		next = "nothing is left in it"
	} else if mixed, err := r.ridesAlong(rest, gone); err != nil {
		next = fmt.Sprintf("the rest does not go together without it yet: %v", err)
	} else if len(mixed) > 0 {
		next = fmt.Sprintf("its commits are still on the branch of the rest, drop them from that branch first, a revert does not clear them (%s), then %s", strings.Join(mixed, "; "), next)
	}
	return fail(ExitValidation, "ship_red", "the full suite turns red with %s: took %s out of %s — %s",
		strings.Join(unit.Handles, ", "), strings.Join(gone, ", "), r.name, next)
}
