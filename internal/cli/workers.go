package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/bgrun"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitwt"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/role"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/worker"
)

const workerStates = `  starting  its tab was opened moments ago and claude is not up in it yet
  working   its agent is at work
  dialog    it stands at a dialog - trust, a permission, a question asked in its
            own window. A person answers it there; jaira never does
  question  its turn is over and the ticket carries an open question
  done      its turn is over and the ticket is with a person, or finished
  idle      its turn is over and the ticket is still in an agent's lane: it
            waits for something it started, or it stopped short
  gone      its window or session is closed, or claude in it has ended
  unknown   whoever runs it did not answer`

func newWorkerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "worker",
		Aliases: []string{"workers"},
		Short:   "Start, list, read and stop the agents that work tickets here",
		Long: `Starts the agent that works a ticket, and says afterwards where it runs and how
it is doing - in a Herdr tab where there is Herdr, else as a background session
of Claude Code ('claude --bg').

It knows the agents jaira started in this repository on this machine: through
'jaira worker start', the roles' spawn.sh, or the cockpit. Any other session is
never listed, read or stopped. 'jaira worker overview' shows them for all your
projects, and those of your other computers. Needs bash.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error { return listWorkers(cmd, false) },
	}
	cmd.AddCommand(newWorkerStartCmd(), newWorkerLsCmd(), newWorkerLogsCmd(), newWorkerStopCmd(), newWorkerContinueCmd(), newWorkerClaimCmd(),
		newWorkerOverviewCmd(), newWorkerAnswerCmd(), newWorkerWatchCmd(), newWorkerStandsCmd(), newWorkerListenCmd(), newWorkerAllowCmd(), newWorkerMaxCmd(), newWorkerSetupCmd())
	return cmd
}

func newWorkerStartCmd() *cobra.Command {
	var starter, laneName, branch, parent, on string
	var noParent, noWorktree, force bool
	cmd := &cobra.Command{
		Use:   "start <id> [<id>...]",
		Short: "Start the worker of a ticket, or of several, in a worktree of its own",
		Long: `Starts the agent that carries a ticket: its worktree beside the repository, its
branch feat/<id>, the role /jaira-worker, the model and effort the project names
for a worker, and this session as the parent its questions and report go to. It
is the dispatcher role's spawn.sh, as this binary carries it.

--starter says who runs it: herdr (a tab), claude-bg (a background session of
Claude Code; 'claude attach <id>' opens it), or auto, the default: herdr inside
a Herdr, else claude-bg.

Whether a folder is trusted and in which permission mode an agent runs is a
person's to say. jaira passes no permission mode and answers no dialog: in a
folder nobody has trusted nothing starts, and stderr says what to do.

--on starts it on another computer of yours instead, one where 'jaira worker
listen' runs and a person allowed this one with 'jaira worker allow'. Nothing but
git is between the two. The start is for the ticket as this clone shows it: if it
was changed since, nothing starts there and you are told. What becomes of it comes
back into 'jaira inbox'; 'jaira worker watch' waits for it.

Several ids make one worker for all of them: one worktree and one branch, named
after the first, each ticket keeping its own checklist and lanes. They are put
into one shipment ('jaira ship'), named after the first when none is in one; one
bug hunt and one review read their common change. Not with --on or one lane.

Exit 3, nothing made, when "max-workers" in ~/.jaira/settings.json is reached, or
when the same is running for the ticket already.
--json prints worker, ticket, role, starter and worktree.`,
		Args: minArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			t, err := s.Load(args[0])
			if err != nil {
				return err
			}
			if on != "" {
				for _, name := range []string{"starter", "lane", "branch", "parent", "no-parent", "no-worktree", "force"} {
					if cmd.Flags().Changed(name) {
						return fail(ExitUsage, "usage", "--on starts the worker of the whole ticket; it takes no --%s", name)
					}
				}
				return startOn(cmd, t, on)
			}
			switch starter {
			case "auto", "herdr", worker.ClaudeBG:
			default:
				return fail(ExitUsage, "usage", "--starter takes auto, herdr or claude-bg; got %q", starter)
			}
			switch laneName {
			case "explain", "discuss", "pr":
				return fail(ExitUsage, "usage", "--lane %s is the cockpit's: a person opens it there", laneName)
			}
			var also []string
			if len(args) > 1 {
				if on != "" || laneName != "worker" {
					return fail(ExitUsage, "usage", "several tickets are one worker's: not with --on or --lane %s", laneName)
				}
				for _, ref := range args[1:] {
					o, err := s.Load(ref)
					if err != nil {
						return err
					}
					if h := ticket.Handle(o.ID); o.ID != t.ID && !slices.Contains(also, h) {
						also = append(also, h)
					}
				}
			}
			if parent != "" && noParent {
				return fail(ExitUsage, "usage", "--parent and --no-parent exclude each other")
			}
			// Started on a lane, an agent takes the lane's name as its job: one
			// that is not on the ticket's board would leave it without any.
			roles := []string{laneName}
			if laneName == "worker" || laneName == "dispatch" {
				roles = carriers // either carries the whole ticket
			} else {
				lanes, err := boardLanes(s, t.Board)
				if err != nil {
					return err
				}
				if ln, ok := lanes.Get(laneName); !ok || !ln.Agentic {
					return fail(ExitUsage, "usage", "--lane %s: no lane an agent works on the ticket's board", laneName)
				}
			}
			rec, err := startWorker(cmd.Context(), t, startOpts{starter: starter, lane: laneName, branch: branch, parent: parent,
				noParent: noParent, noWorktree: noWorktree, force: force, also: also}, cmd.ErrOrStderr(), roles...)
			var code spawnExit
			if errors.As(err, &code) {
				return commandExit(max(1, int(code)))
			}
			if err != nil {
				return err
			}
			handle, pane := strings.Join(append([]string{ticket.Handle(t.ID)}, also...), "+"), rec.Pane
			if g.jsonOut {
				return emit(cmd.OutOrStdout(), map[string]any{"worker": pane, "ticket": handle, "role": laneName,
					"starter": rec.Starter(), "worktree": rec.Worktree})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Started %s/%s as %s (%s) in %s\n", handle, laneName, pane, rec.Starter(), rec.Worktree)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&on, "on", "", "another computer of yours, by the name or fingerprint 'jaira worker allow' lists")
	f.StringVar(&starter, "starter", cmp.Or(os.Getenv("JAIRA_STARTER"), "auto"), "who runs the agent: auto, herdr or claude-bg")
	f.StringVar(&laneName, "lane", "worker", "what to start: worker (the whole ticket), dispatch (one agent per lane), or one lane's id")
	f.StringVar(&branch, "branch", "", "an existing branch to work on, instead of feat/<id>")
	f.StringVar(&parent, "parent", "", "the session its questions and report go to (default: this one)")
	f.BoolVar(&noParent, "no-parent", false, "no parent: it asks in its own window")
	f.BoolVar(&noWorktree, "no-worktree", false, "start it in this directory, on the branch checked out here")
	f.BoolVar(&force, "force", false, `start although "max-workers" is reached, or whoever ran an earlier agent of the ticket does not answer`)
	return cmd
}

// startOpts are the flags of 'jaira worker start'.
type startOpts struct {
	starter, lane, branch, parent string
	noParent, noWorktree, force   bool
	// also are the handles of further tickets the same worker carries.
	also []string
	// claimed: the ticket names this computer already, see claimForStart.
	claimed bool
	// folder is the worktree to start in as it stands, whatever is checked out there.
	folder string
	// check starts nothing and says whether spawn.sh would refuse, see its --check.
	check bool
}

// groupForStart puts the tickets one worker gets into one shipment and returns
// what takes out again those it put in; nil where all were in it.
func groupForStart(id string, also []string) (undo func(), err error) {
	s, err := openStore()
	if err != nil {
		return nil, err
	}
	var fresh []string
	for _, ref := range append([]string{id}, also...) {
		t, err := s.Load(ref)
		if err != nil {
			return nil, err
		}
		if t.ShipsWith == "" {
			fresh = append(fresh, t.ID)
		}
	}
	if _, err := groupTickets(s, append([]string{id}, also...)); err != nil {
		return nil, err
	}
	if len(fresh) == 0 {
		return nil, nil
	}
	// What cannot be undone stays grouped: the refusal of the start says more.
	return func() { _ = writeShip(s, fresh, "", nil) }, nil
}

// spawnExit is the exit code of a spawn.sh that started nothing, having said why.
type spawnExit int

func (e spawnExit) Error() string { return fmt.Sprintf("spawn.sh ended with exit code %d", int(e)) }

// startWorker starts an agent for t unless one runs in one of roles already. What
// spawn.sh has to say goes to stderr.
func startWorker(ctx context.Context, t *ticket.Ticket, o startOpts, stderr io.Writer, roles ...string) (none worker.Record, err error) {
	handle := ticket.Handle(t.ID)
	slug := strings.ToLower(handle)
	// The main checkout: from a worktree of another ticket the new one
	// would be named after both. The ticket's own worktree is what
	// spawn.sh works out from there anyway.
	root, err := herePath()
	if err != nil {
		return none, err
	}
	root = cmp.Or(gitwt.Top(root), root)
	if !o.noWorktree {
		root = cmp.Or(gitwt.MainCheckout(root), root)
	}
	if o.folder != "" {
		root, o.noWorktree, o.branch = o.folder, true, ""
	}
	flags := []string{"--starter", o.starter}
	for _, f := range []struct {
		name, value string
	}{{"--branch", o.branch}, {"--parent", o.parent}} {
		if f.value != "" {
			flags = append(flags, f.name, f.value)
		}
	}
	for _, f := range []struct {
		name string
		set  bool
	}{{"--no-parent", o.noParent}, {"--no-worktree", o.noWorktree}, {"--force", o.force}, {"--check", o.check}} {
		if f.set {
			flags = append(flags, f.name)
		}
	}
	for _, h := range o.also {
		flags = append(flags, "--also", h)
	}
	spawn := func(dir worker.Scripts, more ...string) (string, error) {
		c := exec.CommandContext(ctx, "bash", append(append(append([]string{filepath.Join(string(dir), "spawn.sh")}, flags...), more...),
			"--", slug, handle, o.lane, filepath.ToSlash(root))...)
		c.Dir = root
		c.Env = append(os.Environ(), "JAIRA_SPAWN_FROM_BINARY=1")
		c.Stderr = stderr
		out, err := c.Output()
		var code *exec.ExitError
		if errors.As(err, &code) {
			return "", spawnExit(code.ExitCode())
		}
		return strings.TrimSpace(string(out)), err
	}
	if o.check {
		return none, withScripts(func(dir worker.Scripts) error {
			_, err := spawn(dir)
			return err
		})
	}
	common, err := gitCommonDir(g.dir)
	if err != nil {
		return none, err
	}
	// Looking and starting are one step, under the claim every spawn.sh
	// takes: one called by a teamlead or the cockpit writes its record
	// only once its tab is open, so nobody sees it before. Every ticket the
	// worker carries is claimed, in one order for everybody.
	all := append([]string{handle}, o.also...)
	for _, h := range slices.Sorted(slices.Values(all)) {
		release, ok := bgrun.Hold(filepath.Join(common, "jaira", "spawning", claimName(h, o.lane)), 2*time.Minute, 20*time.Minute)
		defer release()
		if !ok {
			return none, fail(ExitValidation, "already_starting", "another start for %s is still at it", h)
		}
		if workers := settings.WorkersDir(); workers != "" && slices.Contains(carriers, o.lane) {
			// The same for the other clones on this computer, see otherClones.
			release, ok := bgrun.Hold(filepath.Join(workers, "spawning", claimName(h, o.lane)), 2*time.Minute, 20*time.Minute)
			defer release()
			if !ok {
				return none, fail(ExitValidation, "already_starting", "another start for %s is still at it, in another clone on this computer", h)
			}
		}
	}
	// The tickets of one worker go out together. A start that fails after
	// this takes them out again.
	undo := func() {}
	group := func() error {
		if len(o.also) == 0 {
			return nil
		}
		u, err := groupForStart(t.ID, o.also)
		if err == nil && u != nil {
			undo = u
		}
		return err
	}
	var pane string
	err = withScripts(func(dir worker.Scripts) error {
		// Two of them would write into one worktree.
		for _, h := range all {
			had, err := findWorkers(ctx, dir, h, roles...)
			if err != nil {
				return err
			}
			if i := slices.IndexFunc(had, func(f found) bool { return f.agent != worker.Gone }); i >= 0 {
				r := had[i].rec
				return fail(ExitValidation, "already_running", "%s/%s runs already, as %s: 'jaira worker logs %s' shows it, 'jaira worker stop %s' ends it",
					h, r.Lane, r.Pane, r.Pane, r.Pane)
			}
			if i := slices.IndexFunc(had, func(f found) bool { return f.err != nil }); i >= 0 && !o.force {
				return fail(ExitError, "no_answer", "%s: %v\nso whether an earlier agent of %s still runs cannot be told; --force starts one anyway", had[i].rec.Pane, had[i].err, h)
			}
			if !o.force && slices.Contains(carriers, o.lane) {
				if err := noOtherClone(ctx, h); err != nil {
					return err
				}
			}
		}
		if !o.claimed && !o.force && slices.Contains(carriers, o.lane) {
			// Whatever spawn.sh refuses, a full machine first, leaves the ticket
			// without this computer's name on it.
			if _, err := spawn(dir, "--check"); err != nil {
				return err
			}
			if err := group(); err != nil {
				return err
			}
			for _, id := range append([]string{t.ID}, o.also...) {
				if err := claimForStart(id); err != nil {
					return err
				}
			}
		}
		if err := group(); err != nil {
			return err
		}
		pane, err = spawn(dir)
		return err
	})
	if err != nil {
		undo()
		return none, err
	}
	rec := worker.Record{Pane: pane, Ticket: handle, Lane: o.lane}
	if recs, err := workerRecords(g.dir); err == nil {
		if i := slices.IndexFunc(recs, func(r worker.Record) bool { return r.Pane == pane }); i >= 0 {
			rec = recs[i]
		}
	}
	return rec, nil
}

func newWorkerLsCmd() *cobra.Command {
	var all bool
	var on string
	cmd := &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List the workers of this repository and how each is doing",
		Long: `Lists the agents jaira started in this repository, newest first: ticket, the
lane the ticket is in, what was started, who runs it, since when, and its state:

` + workerStates + `

One that is gone is left out when its ticket is done or off the board, or when
the same was started for it again since; --all shows it too.

--on asks another computer of yours and waits up to two minutes for its answer;
with --json: on, status.

--json carries workers, each with worker (what 'claude attach' or Herdr calls
it), ticket, title, lane (empty: the ticket is off the board), role, starter,
since, state, question, worktree and error (why the state is unknown).`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if on == "" {
				return listWorkers(cmd, all)
			}
			if _, err := openStore(); err != nil {
				return err
			}
			return statusOn(cmd, on)
		},
	}
	cmd.Flags().StringVar(&on, "on", "", "another computer of yours")
	cmd.Flags().BoolVar(&all, "all", false, "also those that are gone and were replaced, or whose ticket is finished")
	return cmd
}

func newWorkerLogsCmd() *cobra.Command {
	var laneName string
	var lines int
	cmd := &cobra.Command{
		Use:   "logs <id>",
		Short: "Print the last lines a worker's terminal shows",
		Long: `Prints the last lines of a worker's terminal as plain text. <id> is the ticket,
or the worker as 'jaira worker ls' names it.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if lines < 1 {
				return fail(ExitUsage, "usage", "--lines takes a number above 0")
			}
			return withScripts(func(dir worker.Scripts) error {
				r, _, err := liveWorker(cmd.Context(), dir, args[0], laneName)
				if err != nil {
					return err
				}
				out, err := dir.Tail(cmd.Context(), r, lines)
				if err != nil {
					return err
				}
				if g.jsonOut {
					return emit(cmd.OutOrStdout(), map[string]any{"worker": r.Pane, "ticket": r.Handle(), "lines": out})
				}
				for _, l := range out {
					fmt.Fprintln(cmd.OutOrStdout(), l)
				}
				return nil
			})
		},
	}
	cmd.Flags().IntVarP(&lines, "lines", "n", 40, "how many lines")
	cmd.Flags().StringVar(&laneName, "lane", "", "which of several agents of the ticket: worker, dispatch, or a lane's id")
	return cmd
}

func newWorkerStopCmd() *cobra.Command {
	var laneName, on string
	cmd := &cobra.Command{
		Use:   "stop <id>",
		Short: "Stop a worker jaira started: close its tab or background session",
		Long: `Stops a worker, whatever it is doing: closes its Herdr tab, or stops its
background session, whose conversation 'claude attach' opens again. <id> is the
ticket, or the worker as 'jaira worker ls' names it. Its worktree, its branch
and the ticket stay as they are, and a new start goes on from them.

Only an agent jaira started is ever stopped. Where a ticket has several, --lane
says which.

--on stops every agent of the ticket on another computer of yours, and takes a
start that waits there out of the queue.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if on != "" {
				if laneName != "" {
					return fail(ExitUsage, "usage", "--on stops every agent of the ticket there; it takes no --lane")
				}
				s, err := openStore()
				if err != nil {
					return err
				}
				t, err := s.Load(args[0])
				if err != nil {
					return err
				}
				stop := remote.Command{Op: remote.Stop, Ticket: t.ID}
				if refs.Usable() == nil && refs.Repo.Fetch() == nil { // the worker there now, not one of an hour ago
					if t, _, err := ticketOnRef(t.ID); err != nil {
						return err
					} else if t != nil {
						stop.Claim = remote.ClaimID(t)
					}
				}
				_, err = sendCommand(cmd, on, stop)
				return err
			}
			return withScripts(func(dir worker.Scripts) error {
				r, tab, err := liveWorker(cmd.Context(), dir, args[0], laneName)
				if err != nil {
					return err
				}
				if err := dir.Stop(cmd.Context(), r, tab); err != nil {
					return err
				}
				if g.jsonOut {
					return emit(cmd.OutOrStdout(), map[string]any{"stopped": r.Pane, "ticket": r.Handle(), "role": r.Lane})
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Stopped %s/%s (%s)\n", r.Handle(), r.Lane, r.Pane)
				return nil
			})
		},
	}
	cmd.Flags().StringVar(&on, "on", "", "another computer of yours")
	cmd.Flags().StringVar(&laneName, "lane", "", "which of several agents of the ticket: worker, dispatch, or a lane's id")
	return cmd
}

// newWorkerClaimCmd is what spawn.sh asks before it starts a worker by itself.
func newWorkerClaimCmd() *cobra.Command {
	return &cobra.Command{Use: "claim <id>", Short: "Say that this computer works a ticket, for spawn.sh", Hidden: true, Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			t, err := s.Load(args[0])
			if err != nil {
				return err
			}
			if err := noOtherClone(cmd.Context(), ticket.Handle(t.ID)); err != nil {
				return err
			}
			return claimForStart(t.ID)
		}}
}

// withScripts hands f the dispatcher role's scripts as this binary carries
// them: the installed ones may be older, edited, or not there at all.
func withScripts(f func(worker.Scripts) error) error {
	if _, err := exec.LookPath("bash"); err != nil {
		return fail(ExitError, "no_bash", "jaira worker needs bash, and there is none on PATH")
	}
	dir, err := os.MkdirTemp("", "jaira-worker-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := role.WriteScripts(dir); err != nil {
		return err
	}
	return f(worker.Scripts(dir))
}

// workerRecords are the agents started in the repository dir is in.
func workerRecords(dir string) ([]worker.Record, error) {
	common, err := gitCommonDir(dir)
	if err != nil {
		return nil, err
	}
	return worker.Records(common)
}

// herePath is g.dir as typed, unless walking its parents, as gitwt does, ends in
// another working tree than the one git sees behind the link, or in none. Only
// then the resolved path: the typed one says where the worktrees already are.
func herePath() (string, error) {
	abs, err := filepath.Abs(g.dir)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil || sameDir(gitwt.Top(abs), gitwt.Top(real)) {
		return abs, nil
	}
	return real, nil
}

func gitCommonDir(dir string) (string, error) {
	common := (&gitref.Repo{Dir: dir}).CommonDir()
	if common == "" {
		return "", fail(ExitError, "no_repository", "%s is in no git repository", dir)
	}
	return common, nil
}

// claimName is the file under jaira/spawning that spawn.sh claims for a start.
func claimName(handle, role string) string {
	if role == "dispatch" {
		role = "worker" // either carries the whole ticket
	}
	return strings.Map(func(c rune) rune {
		if c < 0x80 && (c == '_' || c == '.' || c == '-' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z') {
			return c
		}
		return '_'
	}, strings.ToUpper(handle+"-"+role))
}

// found is an agent that may still be there: its tab is open, though claude in
// it may have ended (agent is Gone), or its starter did not answer (err).
type found struct {
	rec worker.Record
	look
}

// findWorkers returns what may still be there of the agents id names - a
// ticket, or a worker - started in one of roles, or in any when there is none.
// Newest first.
func findWorkers(ctx context.Context, dir worker.Scripts, id string, roles ...string) ([]found, error) {
	recs, err := workerRecords(g.dir)
	if err != nil {
		return nil, err
	}
	handle := id
	if s, err := ticket.Discover(g.dir); err == nil {
		if t, err := s.Load(id); err == nil {
			handle = ticket.Handle(t.ID)
		}
	}
	// One record per ticket: asked by its pane, an agent is one agent.
	seen := map[string]bool{}
	recs = slices.DeleteFunc(recs, func(r worker.Record) bool {
		drop := r.Pane != id && !strings.EqualFold(r.Handle(), handle) || len(roles) > 0 && !slices.Contains(roles, r.Lane) || seen[r.Pane]
		seen[r.Pane] = seen[r.Pane] || !drop
		return drop
	})
	var out []found
	for i, l := range lookAll(ctx, dir, recs) {
		if l.err != nil || l.tab != "" {
			out = append(out, found{recs[i], l})
		}
	}
	return out, nil
}

// currentWorkers is findWorkers without what no command is about: an open tab whose
// claude has ended, where another agent runs, and one that does not answer, where
// the same was started again since: that record may be as old as a Herdr that is gone.
func currentWorkers(ctx context.Context, dir worker.Scripts, id string, roles ...string) ([]found, error) {
	had, err := findWorkers(ctx, dir, id, roles...)
	if err != nil {
		return nil, err
	}
	anyRuns := slices.ContainsFunc(had, found.runs)
	var left []found
	for _, f := range had {
		// By the time, not the place in the list: within one second the order
		// says nothing, and two of one role are never started that close.
		replaced := slices.ContainsFunc(had, func(n found) bool {
			return n.runs() && n.rec.Lane == f.rec.Lane && !n.rec.Since.Before(f.rec.Since)
		})
		if f.err != nil && replaced || f.err == nil && f.agent == worker.Gone && anyRuns {
			continue
		}
		left = append(left, f)
	}
	return left, nil
}

// liveWorker is currentWorkers for a command that needs exactly one, and never
// guesses which.
func liveWorker(ctx context.Context, dir worker.Scripts, id, laneName string) (worker.Record, string, error) {
	var roles []string
	if laneName != "" {
		roles = []string{laneName}
	}
	left, err := currentWorkers(ctx, dir, id, roles...)
	if err != nil {
		return worker.Record{}, "", err
	}
	switch {
	case len(left) == 0:
		return worker.Record{}, "", fail(ExitNotFound, "no_worker", "no worker jaira started for %s runs in this repository", id)
	case len(left) > 1:
		var names []string
		for _, f := range left {
			n := fmt.Sprintf("%s (--lane %s)", f.rec.Pane, f.rec.Lane)
			if f.err != nil {
				n += ", which does not answer"
			}
			names = append(names, n)
		}
		return worker.Record{}, "", fail(ExitUsage, "several_workers", "%s has several workers: %s", id, strings.Join(names, "; "))
	case left[0].err != nil:
		return worker.Record{}, "", fmt.Errorf("%s: %w", left[0].rec.Pane, left[0].err)
	}
	return left[0].rec, left[0].tab, nil
}

// look is what worker.Scripts.Look answered.
type look struct {
	agent worker.Agent
	tab   string
	err   error
}

func (l look) runs() bool { return l.err == nil && l.agent != worker.Gone }

// lookAll asks about every record, a few at a time: each question is a process
// or more, and a list of twenty asked in turn takes as many seconds.
func lookAll(ctx context.Context, dir worker.Scripts, recs []worker.Record) []look {
	out := make([]look, len(recs))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 6)
	for i, r := range recs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			out[i].agent, out[i].tab, out[i].err = dir.Look(ctx, r)
		}()
	}
	wg.Wait()
	return out
}

type workerRow struct {
	Worker   string `json:"worker"`
	Ticket   string `json:"ticket"`
	Title    string `json:"title"`
	Lane     string `json:"lane"`
	Role     string `json:"role"`
	Starter  string `json:"starter"`
	Since    string `json:"since"`
	State    string `json:"state"`
	Question string `json:"question"`
	Worktree string `json:"worktree"`
	Error    string `json:"error,omitempty"`
	since    time.Time
	updated  time.Time
	over     bool // the ticket is with a person, or finished
	person   bool // it is with a person
	agentic  bool // it is in a lane an agent works
	waiting  bool // its newest note says what the worker waits for
	halted   bool // its newest note says the worker was stopped on purpose
	replaced bool // the same was started for the ticket again since
}

func listWorkers(cmd *cobra.Command, all bool) error {
	s, err := openStore()
	if err != nil {
		return err
	}
	recs, err := workerRecords(g.dir)
	if err != nil {
		return err
	}
	rows, err := workerRows(cmd.Context(), s, recs, all, 0)
	if err != nil {
		return err
	}
	w := cmd.OutOrStdout()
	if g.jsonOut {
		return emit(w, map[string]any{"workers": rows, "count": len(rows)})
	}
	if len(rows) == 0 {
		fmt.Fprintln(w, "No workers here. 'jaira worker start <id>' starts one.")
		return nil
	}
	fmt.Fprintf(w, "%-8s %-12s %-12s %-9s %-14s %-16s %s\n", "TICKET", "LANE", "ROLE", "STATE", "WORKER", "SINCE", "STARTER")
	for _, r := range rows {
		since, _ := time.Parse(time.RFC3339, r.Since)
		fmt.Fprintf(w, "%-8s %-12s %-12s %-9s %-14s %-16s %s\n", r.Ticket, cmp.Or(r.Lane, "-"), r.Role, r.State, r.Worker,
			since.Local().Format("2006-01-02 15:04"), r.Starter)
		switch r.State {
		case "question":
			fmt.Fprintf(w, "         %s\n", r.Question)
		case "dialog":
			where := "in its Herdr tab"
			if id, ok := strings.CutPrefix(r.Worker, "bg-"); ok {
				where = "with 'claude attach " + id + "'"
			}
			fmt.Fprintf(w, "         waits for a person: answer it %s\n", where)
		case "unknown":
			fmt.Fprintf(w, "         %s\n", strings.ReplaceAll(r.Error, "\n", " "))
		}
	}
	return nil
}

// workerRows is recs, each with its ticket and how it is doing, in their order. What
// did not answer within that time is unknown; 0 waits for each as long as Look does.
func workerRows(ctx context.Context, s *ticket.Store, recs []worker.Record, all bool, within time.Duration) ([]workerRow, error) {
	rows := []workerRow{}
	// The board once: a ticket has a record per agent it ever had, and reading
	// it off its ref for each costs more than asking about the tab.
	list, err := s.List()
	var partial *ticket.PartialError
	if err != nil && !errors.As(err, &partial) {
		return nil, err
	}
	tickets := map[string]*ticket.Ticket{}
	for _, t := range list {
		tickets[ticket.Handle(t.ID)] = t
	}
	boards := map[string]*lane.Set{}
	err = withScripts(func(dir worker.Scripts) error {
		asking, cancel := ctx, func() {}
		if within > 0 {
			asking, cancel = context.WithTimeout(ctx, within)
		}
		looks := lookAll(asking, dir, recs)
		cancel()
		if err := ctx.Err(); err != nil {
			return err // cut off: what it says of the workers is not how they are
		}
		for i, l := range looks {
			r := recs[i]
			row := workerRow{Worker: r.Pane, Ticket: r.Handle(), Role: r.Lane, Starter: r.Starter(),
				Since: ticket.FormatTime(r.Since), Worktree: r.Worktree, since: r.Since}
			finished, person := true, false
			// Within one second the order says nothing: there the one that runs
			// is the newer one.
			replaced := false
			for j, o := range recs {
				if j != i && o.Lane == r.Lane && o.Handle() == r.Handle() && (j < i || looks[j].runs() && o.Since.Equal(r.Since)) {
					replaced = true
					break
				}
			}
			t := tickets[row.Ticket]
			if l.agent != worker.Gone || l.err != nil {
				t = newestCopy(t, r)
			}
			if t != nil {
				row.Title, row.Lane, row.Question = t.Title, t.Status, t.Question
				row.updated = t.UpdatedAt
				finished = false
				// The note's time is its minute.
				at, halted := haltedAt(t)
				row.halted = halted && r.Since.Before(at.Add(time.Minute))
				if notes := ticket.Notes(t.Doc().Body()); len(notes) > 0 {
					row.waiting = strings.HasPrefix(strings.TrimSpace(notes[len(notes)-1].Text), "waiting:")
				}
				lanes, known := boards[t.Board]
				if !known {
					// Without its lanes a ticket reads as neither finished nor
					// handed over, which hides nothing.
					lanes, _ = boardLanes(s, t.Board)
					boards[t.Board] = lanes
				}
				if lanes != nil {
					if ln, ok := lanes.Get(t.Status); ok {
						finished, person = ln.Terminal, ln.RequiresHumanExit || ln.RequiresQuestion
						row.agentic = ln.Agentic
					}
				}
			}
			row.over, row.person, row.replaced = finished || person, person, replaced
			row.State = workerState(l, row.Question != "", row.over)
			if l.err != nil {
				row.Error = l.err.Error()
			}
			if row.State == "gone" && (finished || replaced) && !all {
				continue
			}
			rows = append(rows, row)
		}
		return nil
	})
	return rows, err
}

// workerState puts what the starter says and what the ticket says into one
// word; workerStates says what each means.
func workerState(l look, question, handedOver bool) string {
	switch {
	case l.err != nil:
		return "unknown"
	case l.agent == worker.Gone:
		return "gone"
	case l.agent == worker.Blocked:
		return "dialog"
	case l.agent == worker.Starting:
		return "starting"
	case l.agent == worker.Working:
		return "working"
	case question:
		return "question"
	case handedOver:
		return "done"
	}
	return "idle"
}

// newestCopy is t, or the copy in the worker's own worktree where that one is
// newer: the worker writes there, and on a board that is not on refs only that
// copy knows where the ticket stands. t is nil when this checkout has none.
func newestCopy(t *ticket.Ticket, r worker.Record) *ticket.Ticket {
	if r.Worktree == "" || gitwt.Top(r.Worktree) != r.Worktree {
		return t // gone, or a folder that would answer for the repository around it
	}
	ws, err := ticket.Discover(r.Worktree)
	if err != nil {
		return t
	}
	if own, err := ws.Load(r.Ticket); err == nil && (t == nil || own.UpdatedAt.After(t.UpdatedAt)) {
		return own
	}
	return t
}
