package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitwt"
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
		Short: "Show who runs a heavy command on this machine, and who waits",
		Long: `Shows the line heavy commands of this machine wait in, all repositories
together: whose command runs, since when, and who waits, in order. 'jaira
queue run <command>' joins it.

--json carries running (null when nobody holds the line) and waiting, each with
pid, ticket, repo, command, queued_at and started_at.

There is no service: the line is ~/.jaira/queue, and a place in it belongs to a
living process. One that was killed is out of it as soon as its command is gone.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			line, err := queue.List(settings.QueueDir())
			if err != nil {
				return err
			}
			var running *queue.Entry
			if len(line) > 0 && line[0].Started != nil {
				running, line = &line[0], line[1:]
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, map[string]any{"running": running, "waiting": line})
			}
			if running == nil && len(line) == 0 {
				fmt.Fprintln(w, "The queue is free.")
				return nil
			}
			if running != nil {
				printEntry(w, "running", *running, *running.Started)
			}
			for _, e := range line {
				printEntry(w, "waiting", e, e.Queued)
			}
			return nil
		},
	}
	cmd.AddCommand(newQueueRunCmd(), newQueueGuardCmd())
	return cmd
}

func newQueueRunCmd() *cobra.Command {
	var forTicket string
	cmd := &cobra.Command{
		Use:   "run [--ticket <id>] [--] <command> [args...]",
		Short: "Run a heavy command when it is its turn: one at a time on this machine",
		Long: `Runs a heavy command - a whole test suite, a large build - when it is its turn:
one at a time on this machine, over all repositories, at low priority. Its
input, output and exit code are the command's own; while it has to wait, one
line on stderr says for whom.

  jaira queue run go test ./...
  jaira queue run -- bash -c 'npm ci && npm test'

Everything after the command belongs to it, flags included. It is started
directly, without a shell. The ticket shown in 'jaira queue' is the one the
branch names, or --ticket.

When this process is stopped, Ctrl-C, Ctrl-\ and kill -9 included, everything
the command started is stopped with it and the line is free; what is left gets
SIGTERM within two seconds and is killed after ten. A 'jaira queue run' inside
the command runs at once, as part of the same turn.

Exit codes: the command's own; 128+n when signal n ended or stopped it; 127 no such
command, 126 it cannot be started, 125 the queue itself failed.`,
		Args: minArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runQueued(cmd, forTicket, args)
		},
	}
	cmd.Flags().StringVar(&forTicket, "ticket", "", "the ticket this is for (default: the one the branch names)")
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

func runQueued(cmd *cobra.Command, forTicket string, args []string) error {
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
	var slot *queue.Slot
	if !insideQueue(dir) {
		abs, err := filepath.Abs(g.dir)
		if err != nil {
			return own(exitOwnFailure, err)
		}
		top := cmp.Or(gitwt.Top(abs), abs)
		e := queue.Entry{
			PID: os.Getpid(), Ticket: cmp.Or(strings.ToUpper(forTicket), queueTicket()),
			Repo: cmp.Or(gitwt.MainCheckout(top), top), Command: strings.Join(args, " "), Queued: time.Now(),
		}
		calm := quitQuietly()
		slot, err = queue.Acquire(dir, e, func(ahead []queue.Entry) {
			fmt.Fprintf(cmd.ErrOrStderr(), "jaira queue: waiting, %d ahead; first %s (see 'jaira queue')\n",
				len(ahead), entryName(ahead[0]))
		})
		calm()
		if err != nil {
			return own(exitOwnFailure, err)
		}
		defer slot.Release()
		c.Env = append(os.Environ(), queueEnv+"="+strconv.Itoa(os.Getpid()))
	}
	var guard []string
	if self, err := os.Executable(); err == nil {
		guard = []string{self, "queue", "guard"}
	}
	code, err := queue.Run(c, guard, slot)
	if err != nil {
		return own(startCode(err), err)
	}
	if code != 0 {
		return commandExit(code)
	}
	return nil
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
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return exitNoCommand
	}
	return exitNotRunnable
}

// insideQueue says that this runs under the command whose turn it is. The
// variable alone proves nothing: a server the command left behind still has it.
func insideQueue(dir string) bool {
	pid, err := strconv.Atoi(os.Getenv(queueEnv))
	if err != nil {
		return false
	}
	line, err := queue.List(dir)
	return err == nil && len(line) > 0 && line[0].Started != nil && line[0].PID == pid
}

// queueTicket is the handle of the ticket the branch names, or "". Not through
// openStore: what that says on stderr is no part of the command's output.
func queueTicket() string {
	s, err := ticket.Discover(g.dir)
	if err != nil {
		return ""
	}
	id, _ := branchTicket(s)
	if id == "" {
		return ""
	}
	return ticket.Handle(id)
}

func printEntry(w io.Writer, state string, e queue.Entry, since time.Time) {
	fmt.Fprintf(w, "%s  since %s (%s)  %s\n", state, since.Local().Format("15:04"),
		time.Since(since).Round(time.Second), entryName(e))
}

func entryName(e queue.Entry) string {
	// One line, whatever script was handed to bash -c.
	command := []rune(strings.Join(strings.Fields(e.Command), " "))
	if len(command) > 100 {
		command = append(command[:99], '…')
	}
	return fmt.Sprintf("%s in %s: %s", cmp.Or(e.Ticket, "no ticket"), filepath.Base(e.Repo), string(command))
}
