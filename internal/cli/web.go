package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/release"
	"github.com/BeMuCa/jaira/core/selfupdate"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// webFetchEvery is how often 'jaira web' fetches. A minute rather than the
// CLI's ten: the page is open for as long as somebody is sorting, and a
// teammate's drop should show up while they still look at it.
const webFetchEvery = time.Minute

func newWebCmd() *cobra.Command {
	var port int
	var noOpen, installSvc, uninstallSvc bool
	cmd := &cobra.Command{
		Use:   "web",
		Short: "Open the board in the browser: every repository, its lanes, and its epics",
		Long: `Starts one server on 127.0.0.1:4747 for every repository the project list
knows (the ones the terminal board switches between) and opens it in the
browser at the repository you are in. --port picks another port; 0 picks a free
one. When a jaira web already answers on the port, this command asks it to
serve the repository you are in - a board in a temporary directory or a linked
worktree included, which the project list does not carry - and opens the
browser at it; when something else holds the port it stops and says so. A
running jaira web from before this existed cannot take it: restart that one.

Besides the page the server answers a JSON API: /api/repos lists the
repositories, /api/repos/{repo}/board the lanes and tickets of one,
/api/repos/{repo}/tickets/{id} one ticket as 'jaira show --json' prints it, and
/api/events is a live event stream that fires within a second of a change made
by the CLI in another terminal. The epic endpoints (epics, unassigned, lanes,
sync and the writes that sort tickets) answer under /api/repos/{repo}/ only;
the root /api/epics and its siblings of earlier versions are gone.

The Epics view shows the epics of the repository selected in the sidebar and
switches with it. On the right are the
epics, each with its description and how many of its tickets are done; on the
left are the open tickets that belong to no epic. Drag a ticket onto an epic to
put it there, onto another epic to move it, or back to the left to take it out
— or press "Remove" on its card in the epic, which takes it out with one tap,
on a phone too, and a filed-away ticket as well, as 'jaira epic rm' does.
"+ New epic" starts one, as 'jaira epic create' does, and "Edit" on an epic
rewrites its title, description and text, as 'jaira epic set' does. Its text
sits folded under the description; click "Text" to read it. A ticket that
counts only because it follows a member has no line of its own and cannot be
dragged or removed: its card says which member brings it in, and taking that
one out takes both. Click a ticket to open it in the panel on the right.

The bar above both columns filters them: a search over title, goal and id, a
lane, a tag, a person (who created it, is assigned it or changed it last), and
a date range on created, last changed or filed away. Lane, tag and person take
several values, any of which may match; click a value to turn it into 'not'
that value, so "not done" shows every lane but done. "All tickets ever" adds
every ticket in no epic that ever existed — finished, only on a ref, or filed
in the logbook or the archive — each saying where it lies; a filed ticket
opens but cannot be dragged. The filters stay in the address, so a link shows
the same list.

Every lane has a colour of its own, the same on each ticket's badge and in
the lane filter: the lanes where agents work take theirs from their place in
the board's order, a lane a person moves on is amber, the terminal lane green
and the parking lane red.

There is no server: the page lives as long as this command runs, and it reads
and writes the same refs the CLI does. A drop writes the epic's ref and pushes
it at once; every minute the command fetches, so what a teammate sorted arrives
without a reload. The page shows when it last synchronised. A push that fails
stays queued and goes out with the next change.

Every answer with an error, every failed fetch or push and every crash is
written with its time and cause to a log outside the repository; the command
prints its path when it starts.

The page answers only on loopback and only to requests that name a loopback
host, so neither another machine nor another web site can reach it.

Stop it with Ctrl-C.

The page installs as an app from Chrome or Edge (address bar, or "Install app"
in the sidebar) and opens in a window of its own. --install-service keeps the
board running without a terminal: a systemd user unit on Linux, a launchd agent
on macOS and a scheduled task on Windows, started at every login on --port
(4747 unless given; 0 is refused). It runs in the home directory and serves
every repository the project list knows. 'jaira self upgrade' restarts it.
--uninstall-service stops and removes it; with none installed it says so.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if installSvc && uninstallSvc {
				return fail(ExitUsage, "usage", "--install-service and --uninstall-service cannot be used together")
			}
			if installSvc {
				return installService(cmd, port)
			}
			if uninstallSvc {
				return uninstallService(cmd)
			}
			// Started outside a board the command still serves every repository
			// the project list knows; it just has no start repository to open.
			var startRoot, stateDir string
			if s, err := ticket.Discover(g.dir); err == nil {
				startRoot, stateDir = s.Root, s.StateDir()
				// Remembered for the project list, which every jaira web reads. It
				// skips a temporary directory and maps a linked worktree to its
				// main checkout, so a running one is also asked for this exact
				// root (reuseOrFail).
				_, _ = project.Remember(startRoot)
			}
			q := ""
			if startRoot != "" {
				q = "?repo=" + web.RepoKey(project.Canonical(startRoot))
			}

			l, err := web.Listen(port)
			if err != nil {
				return reuseOrFail(cmd, port, noOpen, startRoot, q, err)
			}
			// A log that cannot be opened costs the record, not the page: the
			// command warns and serves on, writing what it would have logged
			// to stderr as it did before there was a log.
			logPath := webLogPath(stateDir)
			logger := web.NewLogger(cmd.ErrOrStderr())
			if logFile, err := web.OpenLog(logPath); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "jaira web: cannot open the log %s (%v); running without one\n", logPath, err)
				logPath = ""
			} else {
				defer logFile.Close()
				logger = web.NewLogger(logFile)
			}
			hub := &web.Hub{
				Roots: func() []string {
					var roots []string
					for _, p := range project.Load() {
						roots = append(roots, p.Root)
					}
					// A start repository the list does not hold - a board nobody
					// remembered, as in a temporary directory - is listed too,
					// unless it is a linked worktree of one the list names.
					if startRoot != "" && project.Board(startRoot) == project.Canonical(startRoot) {
						roots = append(roots, startRoot)
					}
					return roots
				},
				Start:      startRoot,
				Open:       openWebRepo,
				Version:    release.Current,
				Latest:     selfupdate.PollCache,
				FetchEvery: webFetchEvery,
				Log:        logger,
			}
			hub.Reconcile()
			url := "http://" + l.Addr().String() + "/"
			fmt.Fprintf(cmd.OutOrStdout(), "jaira web: %s  (Ctrl-C to stop)\n", url)
			if logPath != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "jaira web: log %s\n", logPath)
			}
			logger.Printf("started on %s (pid %d, %s)", url, os.Getpid(), startRoot)
			if !noOpen {
				if err := openBrowser(url + q); err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "jaira web: could not open a browser (%v); open the address above\n", err)
				}
			}

			// A move from the page tells the plugins, which may take seconds each:
			// queued, so a plugin never holds the page's write lock.
			defer queueEvents()()
			stop := make(chan struct{})
			go hub.Loop(stop)
			hs := &http.Server{Handler: hub.Handler(), ReadHeaderTimeout: 10 * time.Second, ErrorLog: logger}
			served := make(chan error, 1)
			go func() { served <- hs.Serve(l) }()

			sig := make(chan os.Signal, 1)
			// A closed terminal (SIGHUP) or a kill (SIGTERM) ends the command as
			// Ctrl-C does, but through here, so the log says which of them it was.
			signal.Notify(sig, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
			defer signal.Stop(sig)
			select {
			case got := <-sig:
				logger.Printf("stopped by signal %v", got)
			case err = <-served:
				logger.Printf("stopped: %v", err)
			}
			close(stop)
			// Shutdown lets a move still in flight finish and queue its plugin
			// events; the event streams end with the hub, so it returns at once
			// unless a request hangs, and then the server is cut.
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if hs.Shutdown(ctx) != nil {
				_ = hs.Close()
			}
			cancel()
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				return err
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&port, "port", webDefaultPort, "port on 127.0.0.1 to listen on (0: a free one)")
	cmd.Flags().BoolVar(&installSvc, "install-service", false, "run the board in the background from every login on (systemd user unit, launchd agent or scheduled task) and start it now")
	cmd.Flags().BoolVar(&uninstallSvc, "uninstall-service", false, "stop the background service and remove it")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "print the address but do not open a browser")
	return cmd
}

// openBrowser is a variable so a test can see where the browser would go.
var openBrowser = web.OpenBrowser

// webDefaultPort is where 'jaira web' listens unless told otherwise: one fixed
// address, so a bookmark, an installed page and a second 'jaira web' all find
// the running one. 4242 is Kanzo's.
const webDefaultPort = 4747

// webLogPath is where the log of 'jaira web' goes: beside the other state of
// the repository it was started in, else in the jaira home.
func webLogPath(stateDir string) string {
	if stateDir != "" {
		return filepath.Join(stateDir, "web.log")
	}
	home := os.Getenv("JAIRA_HOME")
	if home == "" {
		if h, err := os.UserHomeDir(); err == nil {
			home = filepath.Join(h, ".jaira")
		}
	}
	return filepath.Join(home, "web.log")
}

// reuseOrFail answers a port that cannot be had. A jaira web server on it is
// the one to use: the command asks it to serve startRoot - the list alone
// never learns a temporary directory or a linked worktree - and opens the
// browser at it. Anything else holding the port is not ours to talk to: the
// command says so and never sends the browser there.
func reuseOrFail(cmd *cobra.Command, port int, noOpen bool, startRoot, query string, listenErr error) error {
	if port == 0 || !addrInUse(listenErr) {
		return fail(ExitError, "listen", "cannot listen on 127.0.0.1:%d: %v", port, listenErr)
	}
	if _, ok := webHello(port); !ok {
		return fail(ExitError, "listen", "port %d is taken by something that is not jaira web; use --port to pick another", port)
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	fmt.Fprintf(cmd.OutOrStdout(), "jaira web: already running at %s\n", url)
	if startRoot != "" {
		switch err := addRoot(port, startRoot); {
		case errors.Is(err, errHubTooOld):
			fmt.Fprintf(cmd.OutOrStdout(), "jaira web: the running one predates adding a repository; restart it to serve %s\n", startRoot)
		case err != nil:
			fmt.Fprintf(cmd.ErrOrStderr(), "jaira web: the running one did not take %s: %v\n", startRoot, err)
		}
	}
	if !noOpen {
		if err := openBrowser(url + query); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "jaira web: could not open a browser (%v); open the address above\n", err)
		}
	}
	return nil
}

// errHubTooOld is a running jaira web that has no POST /api/repos.
var errHubTooOld = errors.New("the running jaira web does not take repositories")

// addRoot asks the jaira web on port to serve root. The request names what the
// hub's guard requires: loopback host, application/json.
func addRoot(port int, root string) error {
	body, err := json.Marshal(web.AddRoot{Root: root})
	if err != nil {
		return err
	}
	c := &http.Client{Timeout: 30 * time.Second} // opening a board is not instant
	resp, err := c.Post(fmt.Sprintf("http://127.0.0.1:%d/api/repos", port), "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusNotFound, http.StatusMethodNotAllowed:
		return errHubTooOld
	}
	var e struct {
		Error string `json:"error"`
	}
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if json.Unmarshal(msg, &e) == nil && e.Error != "" {
		return errors.New(e.Error)
	}
	return fmt.Errorf("answered %s", resp.Status)
}

// addrInUse says a listen failed because the port is held. The errno differs
// per platform (Windows has its own), so the text is the second opinion.
func addrInUse(err error) bool {
	if errors.Is(err, syscall.EADDRINUSE) {
		return true
	}
	m := strings.ToLower(err.Error())
	return strings.Contains(m, "address already in use") || strings.Contains(m, "only one usage of each socket address")
}

// webPush sends what a drop queued and says whether it reached the remote.
//
// refs.Flush alone does not: an unreachable remote is the state the outbox
// exists for, so Flush answers it with no error and leaves the entry queued,
// and an entry git refused is a report, not an error. A command prints those
// reports as warnings (flushRefs); the page has nowhere to print, so every way
// of not arriving becomes the error it shows as "push failed".
func webPush(y *refsync.Syncer) error {
	reports, err := y.Flush()
	// Every one of them: the first alone could hide the held ticket whose
	// fields the page has to show.
	var lines []string
	for _, r := range reports {
		if r.Outcome == outbox.Sent {
			continue
		}
		_, name := refSubject(r.Kind, r.ID, r.File)
		switch line := r.TicketLine(); {
		case line != "":
			lines = append(lines, line)
		case r.Merged:
			lines = append(lines, name+": someone else wrote it first; the change was merged into theirs and goes out with the next send")
		case r.Err != nil:
			lines = append(lines, fmt.Sprintf("%s is %s: %v", name, r.Outcome, r.Err))
		default:
			lines = append(lines, fmt.Sprintf("%s is %s", name, r.Outcome))
		}
	}
	if err != nil {
		if len(lines) == 0 {
			return err
		}
		lines = append(lines, err.Error())
	}
	if len(lines) > 0 {
		return errors.New(strings.Join(lines, "; "))
	}
	if queued, err := y.Box.List(); err == nil && len(queued) > 0 {
		return fmt.Errorf("the remote was not reached; %d change(s) wait to be sent", len(queued))
	}
	return nil
}

// fetchInChild runs 'jaira fetch' as its own process, exactly as the
// background fetch after every command does. The child is what writes what a
// fetch brings and raises the notifications, so the page's fetch and a typed
// one cannot drift apart, and this long-running process holds no lock across
// the network round trip.
func fetchInChild(root string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.Command(exe, "-C", root, "fetch", "--send-milestones-only")
	// The child would otherwise schedule a background fetch of its own.
	c.Env = append(os.Environ(), refsync.FetchDisableEnv+"=1")
	var stderr bytes.Buffer
	c.Stderr = &stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("jaira fetch: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
