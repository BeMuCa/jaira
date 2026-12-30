package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/gitwt"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/queue"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// commandExit is the exit code of a command jaira ran for somebody. Execute
// passes it on and prints nothing: the command has said what there is to say.
type commandExit int

func (c commandExit) Error() string { return fmt.Sprintf("exit status %d", int(c)) }

// The codes a shell gives a command it could not run, and the one timeout(1)
// and nice(1) use for a failure of their own.
const (
	exitOwnFailure  = 125
	exitNotRunnable = 126
	exitNoCommand   = 127
)

// queueEnv carries the process id of the 'jaira queue run' a command runs
// under, so that one inside it does not wait for the turn it is part of.
const queueEnv = "JAIRA_QUEUE_PID"

func newQueueCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "queue",
		Short: "Show which heavy commands run on this machine, what they take, and who waits",
		Long: `Shows the heavy commands of this machine, all repositories together: which run,
which wait, in order, and why; what each was planned with and what it takes now;
how much of the machine is free, and what each kind of run took so far in each
repository - which is what the next one there will cost. 'jaira queue run
<command>' joins it.

On Linux it also shows what else holds memory: files in a tmpfs such as /tmp,
the swap, and the biggest process in a container, which no line counts. What a
person should do something about stands behind 'warning'.

--json carries running and waiting, each entry with pid, ticket, repo, command,
kind (empty: small), queued_at, started_at, command_pid, expected and used (cores, mem_mb,
seconds), steady (the least it took in the last half minute; 0 before that),
measured (expected comes from earlier runs), mistaken_for_small, limit_mb (the
most memory it may take, 0 for no limit) and why; a waiting one also place and
wait_seconds (null when nobody can say). machine is the computer, with
min_free_mb, below which nothing starts; repos what each kind took in each
repository, kinds the most it took in any; memory, null but on Linux, has
tmpfs_mb, tmpfs, swap_mb, container and runs_limited; warnings is a list of
sentences.

There is no service: the line is ~/.jaira/queue, and a place in it belongs to a
living process. One that was killed is out of it as soon as its command is gone.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			line, err := queue.List(settings.QueueDir())
			if err != nil {
				return err
			}
			machine, kinds, repos := queue.Status(settings.QueueDir())
			memory, told := queue.ReadMemory()
			warnings := []string{}
			if told {
				warnings = memory.Warnings(machine)
			}
			type waits struct {
				queue.Entry
				Place   int  `json:"place"`
				Seconds *int `json:"wait_seconds"`
			}
			running, waiting := []queue.Entry{}, []waits{}
			for i, e := range line {
				if e.Started != nil {
					running = append(running, e)
					continue
				}
				ahead, seconds := queue.Ahead(machine, line, i)
				w := waits{Entry: e, Place: len(ahead) + 1}
				if seconds >= 0 {
					w.Seconds = &seconds
				}
				waiting = append(waiting, w)
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				out := map[string]any{"running": running, "waiting": waiting, "machine": machine, "kinds": kinds, "repos": repos, "memory": nil, "warnings": warnings}
				if told {
					out["memory"] = memory
				}
				return emit(w, out)
			}
			if len(line) == 0 {
				fmt.Fprintln(w, "The queue is free.")
			}
			for _, e := range running {
				printEntry(w, "running", e, *e.Started)
				if e.Used.Seconds > 0 {
					fmt.Fprintf(w, "         takes %s now\n", loadText(queue.Load{Cores: e.Used.Cores, MemMB: e.Used.MemMB}))
				}
			}
			for _, e := range waiting {
				printEntry(w, "waiting", e.Entry, e.Queued)
				seconds := -1
				if e.Seconds != nil {
					seconds = *e.Seconds
				}
				fmt.Fprintf(w, "         place %d%s: %s\n", e.Place, waitText(seconds), inbox.Clean(e.Why))
			}
			fmt.Fprintf(w, "machine  %.1f of %d cores busy, %d of %d MB of memory free\n",
				machine.Busy, machine.Cores, machine.FreeMB, machine.MemMB)
			if told {
				printMemory(w, memory)
			}
			for _, repo := range slices.Sorted(maps.Keys(repos)) {
				for _, k := range slices.Sorted(maps.Keys(repos[repo])) {
					fmt.Fprintf(w, "kind     %s in %s took %s\n", k, inbox.Clean(filepath.Base(repo)), loadText(repos[repo][k]))
				}
			}
			for _, s := range warnings {
				fmt.Fprintf(w, "warning  %s\n", inbox.Clean(s))
			}
			return nil
		},
	}
	cmd.AddCommand(newQueueRunCmd(), newQueueGuardCmd(), newQueueExecCmd())
	return cmd
}

func newQueueRunCmd() *cobra.Command {
	var forTicket, kind string
	var memory int
	var again bool
	cmd := &cobra.Command{
		Use:   "run [--as <kind>] [--again] [--memory <MB>] [--ticket <id>] [--] <command> [args...]",
		Short: "Run a command once the machine has room for it",
		Long: `Runs a command once the machine has room for it, over all repositories. Its
input, output and exit code are the command's own; while it has to wait, one
line on stderr says at which place, about how long, and for what. A second one
comes when it has waited for three times as long as its kind took before.

Every test, build and npm run belongs here, a single quick test as a small run
without --as. Only a formatter or a linter of one file is run directly.

  jaira queue run --as suite go test ./...
  jaira queue run --as video -- bash -c 'npm ci && npm run render'
  jaira queue run go test ./core/queue

--as names the kind of a heavy run: suite, video, build, or a word of your own.
jaira measures the cores, the memory and the time every run takes, its children
included, and plans the next one of that kind in the same repository with it; the
first is taken for most of the machine, and one of five seconds or less, out of a
cache perhaps, takes only a quarter off that. What a run took on a machine that
was full most of the time never makes the plan smaller. It starts when that fits
beside what runs already, other programs included; heavy runs start in the order
they came, at low priority.
One that is suspended with Ctrl-Z holds nobody up, unless a part of its command works on: the
others go past it, and its place is still its own when it goes on.

Without --as a run is small: one always goes beside the heavy ones at once, more
as long as cores are left, in the order they came. None starts when the machine
is full, or when a heavy one has waited for five minutes and fits beside
the heavy ones that run: then it waits until that one has started, ten minutes at
most. One that still runs after two minutes counts with what it takes, and one
that turns out heavy is remembered: the same command stands in line the next
time. Nobody waits for the machine for ever: after ten minutes (a small one: two)
the next one starts, a heavy one only when no other heavy one runs, small ones 30
seconds apart, and after ten minutes too while small ones take three quarters of
the cores. While less than an eighth of the memory is free nothing starts,
however long it has waited.

Memory: when the machine runs out of it, Linux ends such a run first, before any
session. And a run may take half of the machine's memory, no swap, and a kind
measured above that a quarter more than it took; one that goes over is ended as
a whole. Either end is exit code 137 and a line that says which. --memory sets
another limit. The limit needs Linux with systemd; 'jaira queue' says when there
is none, and so does a run with --memory.

A check runs once per commit when the project says so: list its command word for
word in .jaira/tests-once, one per line (# comments), and commit that file.
Listing one says that it tests the files of this commit and nothing else. How
such a run of kind suite or browser ended is kept, and when it was green on this
commit, jaira says so on stderr, ends with 0 and does not start it. --again
starts it all the same; a 'jaira queue run' inside the command needs its own. A
red one always runs again, and one that is running already is waited for. The command has to run in the folder that holds .jaira,
and words are what blanks separate: put a line for a shell into a script.
The result counts for every worktree of the repository, on this machine, with
the same version of Go and Node and the same values of CI, TZ, LANG, LC_ALL, the
usual GO* and NODE_* variables and those .jaira/tests-env names, one per line. It
is not kept with uncommitted changes (ticket files aside), in a repository with
submodules, or when the command is given input on stdin. Every other command, of
any kind, always starts, and nothing about it is kept.

Every run gets a temporary folder of its own on disk, not in memory: TMPDIR, on
Windows TMP and TEMP. It is removed when the run ends, and what a killed run left
goes with the next one. A value you set yourself, other than the system's usual
folder, stays.

Everything after the command belongs to it, flags included. It is started
directly, without a shell. The ticket shown in 'jaira queue' is the one the
branch names, or --ticket.

When this process is stopped, Ctrl-C, Ctrl-\ and kill -9 included, everything
the command started is stopped with it and the line is free; what is left gets
SIGTERM within two seconds and is killed after ten. A 'jaira queue run' inside
a heavy command runs at once, as part of the same turn.

Exit codes: the command's own; 128+n when signal n ended or stopped it; 127 no such
command, 126 it cannot be started, 125 the queue itself failed,
or systemd-run, which sets the memory limit.`,
		Args: minArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runQueued(cmd, forTicket, kind, memory, again, args)
		},
	}
	cmd.Flags().StringVar(&forTicket, "ticket", "", "the ticket this is for (default: the one the branch names)")
	cmd.Flags().StringVar(&kind, "as", "", "the kind of a heavy run: suite, video, build, ... (default: a small run)")
	cmd.Flags().BoolVar(&again, "again", false, "run a command of .jaira/tests-once although it was green on this commit")
	cmd.Flags().IntVar(&memory, "memory", 0, "the most memory it may take, in MB (default: half of the machine's)")
	cmd.Flags().SetInterspersed(false)
	return cmd
}

// newQueueGuardCmd is what 'jaira queue run' starts beside its command, never a
// person: it ends the command's processes when 'queue run' itself is killed.
func newQueueGuardCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "guard <pid>",
		Hidden: true,
		Args:   exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pid, err := strconv.Atoi(args[0])
			if err != nil || pid < 2 {
				return fail(ExitUsage, "usage", "guard: %q is no process id", args[0])
			}
			queue.Guard(cmd.InOrStdin(), pid)
			return nil
		},
	}
}

// newQueueExecCmd is what 'jaira queue run' starts inside the memory limit of a
// run, never a person: it becomes the command, or says why it cannot.
func newQueueExecCmd() *cobra.Command {
	return &cobra.Command{
		Use:                "exec <descriptor> <file> <name> [argument...]",
		Hidden:             true,
		DisableFlagParsing: true, // they are the command's
		Args:               minArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			fd, err := strconv.Atoi(args[0])
			if err != nil || fd < 3 {
				return fail(ExitUsage, "usage", "exec: %q is no descriptor of 'jaira queue run'", args[0])
			}
			tell := os.NewFile(uintptr(fd), "started")
			_, _ = tell.Write([]byte{1})
			tell.Close() // the command is not to have it
			args = args[1:]
			err = &fs.PathError{Op: "exec", Path: args[0], Err: syscall.Exec(args[0], args[1:], os.Environ())}
			fmt.Fprintf(cmd.ErrOrStderr(), "jaira queue: %v\n", err)
			return commandExit(startCode(err))
		},
	}
}

// kindName is what --as takes: one word, so that two spellings are not two kinds.
var kindName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

func runQueued(cmd *cobra.Command, forTicket, kind string, memory int, again bool, args []string) error {
	kind = strings.ToLower(kind)
	if cmd.Flags().Changed("as") && !kindName.MatchString(kind) {
		return fail(ExitUsage, "usage", "--as %q: one word of letters, digits, - and _, like suite, video or build", kind)
	}
	if cmd.Flags().Changed("memory") && memory < 1 {
		return fail(ExitUsage, "usage", "--memory %d: a number of MB above 0", memory)
	}
	own := func(code int, err error) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "jaira queue: %v\n", err)
		return commandExit(code)
	}
	c := exec.Command(args[0], args[1:]...)
	c.Dir = g.dir
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	// Before the wait: a typo should not cost a place in the line.
	if c.Err != nil {
		return own(startCode(c.Err), c.Err)
	}

	dir := settings.QueueDir()
	if dir == "" {
		return own(exitOwnFailure, errors.New("no home directory to keep the queue in"))
	}
	say := func(format string, a ...any) { fmt.Fprintf(cmd.ErrOrStderr(), "jaira queue: "+format+"\n", a...) }
	var on stand
	var whyNot string
	// green looks at what the command would run on now, and says when a run of
	// it was green there.
	green := func() bool {
		if !checkKinds[kind] {
			return false
		}
		on, whyNot = checkStand(args)
		if on.key == "" || again {
			return false
		}
		r, ok := queue.LastRun(dir, on.key)
		if !ok || r.Exit != 0 {
			return false
		}
		say("already green: this command ended with exit code 0 on commit %.12s at %s; not started again (--again runs it)",
			r.Commit, r.At.Local().Format("2006-01-02 15:04"))
		return true
	}
	if green() {
		return nil
	}
	var slot *queue.Slot
	if around, covered := aroundIt(dir, kind); !covered {
		abs, err := filepath.Abs(g.dir)
		if err != nil {
			return own(exitOwnFailure, err)
		}
		top := cmp.Or(gitwt.Top(abs), abs)
		e := queue.Entry{
			PID: os.Getpid(), Kind: kind, Ticket: cmp.Or(strings.ToUpper(forTicket), queueTicket()),
			Repo: cmp.Or(gitwt.MainCheckout(top), top), Command: strings.Join(args, " "), Queued: time.Now(),
			Inside: around, LimitMB: memory,
		}
		e.Check = on.key
		waited := false
		calm := quitQuietly()
		slot, err = queue.Acquire(dir, e, func(e queue.Entry) {
			if e.Mistaken {
				say("queued as a heavy run: this command took %s before (name its kind with --as)", loadText(e.Expect))
			}
		}, func(e queue.Entry, ahead []queue.Entry, seconds int) {
			waited = true
			first := ""
			if len(ahead) > 0 {
				first = "; first " + entryName(ahead[0])
			}
			say("waiting, %d ahead%s%s; %s (see 'jaira queue')", len(ahead), waitText(seconds), first, inbox.Clean(e.Why))
		}, func(e queue.Entry, waited time.Duration) {
			what := "this command"
			if e.Kind != "" {
				what = "a run of kind " + e.Kind
			}
			say("has waited for %s, and %s takes about %s; if it is only a formatter or a linter of one file, stop it and run it directly, without 'jaira queue run'; if it is a quick test, without --as",
				waited.Round(time.Second), what, time.Duration(e.Expect.Seconds)*time.Second)
		})
		calm()
		if err != nil {
			return own(exitOwnFailure, err)
		}
		defer slot.Release()
		// The one it waited for may have been the same check.
		if waited && green() {
			return nil
		}
		if memory > 0 {
			slot.NoLimit = func() {
				say("--memory %d has no effect, the command runs without a limit: none of that size could be set here (a limit needs Linux with systemd and a session of your own)", memory)
			}
		}
		c.Env = append(os.Environ(), queueEnv+"="+strconv.Itoa(os.Getpid()))
	} else if memory > 0 {
		say("--memory %d has no effect here, inside another 'jaira queue run': give it to that one", memory)
	}
	var self []string
	if exe, err := os.Executable(); err == nil {
		self = []string{exe, "queue"}
	}
	tmpEnv, removeTmp, err := queue.TempDir(dir)
	if err != nil {
		say("it keeps the temporary folder it has: none of its own could be made: %v", err)
	}
	defer removeTmp()
	if len(tmpEnv) > 0 {
		c.Env = append(c.Environ(), tmpEnv...)
	}
	code, err := queue.Run(c, self, slot)
	if err != nil {
		return own(startCode(err), err)
	}
	switch {
	case slot == nil:
	case slot.OOM == queue.MachineFull:
		say("ended by Linux: the memory of the whole machine ran out, and a run goes before a session. 'jaira queue' shows what takes it; run it again later")
	case slot.OOM == queue.OverLimit:
		say("ended for lack of memory: it went over its limit of %d MB. Run less at once (fewer workers, go test -p 1), or give it more with --memory <MB>", slot.LimitMB())
	}
	if checkKinds[kind] {
		if on.key != "" {
			// Red counts whatever happened meanwhile: it takes back a green one.
			if code == 0 {
				whyNot = notGreen(slot, on, args)
			}
			if whyNot == "" {
				if err := queue.Keep(dir, on.key, queue.Record{Commit: on.commit, Exit: code, At: time.Now(), Machine: on.machine}); err != nil {
					say("the result is not kept, an earlier one stays: %v", err)
				}
			}
		}
		if code == 0 && whyNot != "" {
			say("exit code 0, but not kept for the next run: %s", whyNot)
		}
	}
	if code != 0 {
		return commandExit(code)
	}
	return nil
}

// notGreen is why exit code 0 of the check that began on proves nothing, "" when
// it does.
func notGreen(slot *queue.Slot, on stand, args []string) string {
	switch after, why := checkStand(args); {
	case slot == nil:
		return "it ran as part of another run, which knows better how it ended"
	case slot.Stopped:
		return "it was stopped"
	case slot.OOM != "":
		return "Linux ended a part of it for lack of memory"
	case why != "":
		return why + " after it ran"
	case after != on:
		return "the commit or the environment changed while it ran"
	}
	return ""
}

// quitQuietly makes Ctrl-\ end this process as it ends any other, without the
// stack dump Go prints, until the returned function is called. The kernel takes
// it out of the line. While the command runs, queue.Run has the signal.
func quitQuietly() (stop func()) {
	if signal.Ignored(syscall.SIGQUIT) {
		return func() {}
	}
	quit, over := make(chan os.Signal, 1), make(chan struct{})
	signal.Notify(quit, syscall.SIGQUIT)
	go func() {
		select {
		case <-quit:
			os.Exit(128 + int(syscall.SIGQUIT))
		case <-over:
		}
	}()
	return func() { signal.Stop(quit); close(over) }
}

func startCode(err error) int {
	if errors.Is(err, queue.ErrLimit) {
		return exitOwnFailure
	}
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return exitNoCommand
	}
	return exitNotRunnable
}

// aroundIt is the process id of the run this one was started in, 0 for none,
// and whether that one's turn covers it: a heavy one covers any run, a small
// one a small one. The variable alone proves nothing: a server the command left
// behind still has it.
func aroundIt(dir, kind string) (pid int, covered bool) {
	pid, err := strconv.Atoi(os.Getenv(queueEnv))
	if err != nil {
		return 0, false
	}
	line, _ := queue.List(dir)
	for _, e := range line {
		if e.PID == pid && e.Started != nil {
			return pid, e.Heavy() || kind == ""
		}
	}
	return 0, false
}

// queueTicket is the handle of the ticket the branch names, or "". Not through
// openStore: what that says on stderr is no part of the command's output.
func queueTicket() string {
	s, err := ticket.Discover(g.dir)
	if err != nil {
		return ""
	}
	id, _ := gitrepo.BranchTicket(s)
	if id == "" {
		return ""
	}
	return ticket.Handle(id)
}

func printEntry(w io.Writer, state string, e queue.Entry, since time.Time) {
	kind, from := cmp.Or(e.Kind, "small"), "assumed, never measured"
	if e.Mistaken {
		kind = "heavy, started as small before"
	}
	if e.Measured {
		from = "measured"
	}
	fmt.Fprintf(w, "%s  since %s (%s)  %s\n         %s: planned with %s (%s)\n", state, since.Local().Format("15:04"),
		time.Since(since).Round(time.Second), entryName(e), kind, loadText(e.Expect), from)
}

func printMemory(w io.Writer, memory queue.Memory) {
	fmt.Fprintf(w, "memory   %d MB of files in memory (tmpfs), %d MB of swap", memory.TmpfsMB, memory.SwapMB)
	if c := memory.Container; c != nil {
		limit := "no limit"
		if c.Limited {
			limit = "limited"
		}
		fmt.Fprintf(w, "; biggest in a container: %s with %d MB in %s (%s)", inbox.Clean(c.Name), c.MemMB, c.ID, limit)
	}
	fmt.Fprintln(w)
}

func loadText(l queue.Load) string {
	assumed := map[bool]string{true: " (assumed)"}
	s := fmt.Sprintf("%.1f cores%s, %d MB%s", l.Cores, assumed[l.Assumed], l.MemMB, assumed[l.MemAssumed])
	if l.Seconds > 0 {
		s += ", " + (time.Duration(l.Seconds) * time.Second).String()
	}
	return s
}

// waitText is the estimated wait, "" when nobody can say.
func waitText(seconds int) string {
	if seconds < 0 {
		return ""
	}
	return ", about " + (time.Duration(seconds) * time.Second).String()
}

func entryName(e queue.Entry) string {
	// One line, whatever script was handed to bash -c.
	command := []rune(inbox.Clean(strings.Join(strings.Fields(e.Command), " ")))
	if len(command) > 100 {
		command = append(command[:99], '…')
	}
	return fmt.Sprintf("%s in %s: %s", cmp.Or(inbox.Clean(e.Ticket), "no ticket"), inbox.Clean(filepath.Base(e.Repo)), string(command))
}
