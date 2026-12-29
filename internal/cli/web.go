package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitref"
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

// webFetchArgs is the fetch 'jaira web' starts. It waits for its turn for as
// long as one interval: after that the next one would be due.
var webFetchArgs = []string{"fetch", "--background", "--wait", webFetchEvery.String()}

func newWebCmd() *cobra.Command {
	var port int
	var noOpen, installSvc, uninstallSvc bool
	var allowHost string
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
by the CLI in another terminal. The epic endpoints (epics, unassigned, boards,
sync and the writes that sort tickets) answer under /api/repos/{repo}/ only;
the root /api/epics and its siblings of earlier versions are gone.

A repository with more than one board (see 'jaira boards') lists them under its
name in the sidebar, "default" for today's. The Board shows the one chosen: its
tickets in its lanes and their order, and "Create ticket" writes the ticket
there. The Epics page has the same choice beside its filters, and "All boards":
one board shows only its own tickets there, while every epic stays listed and
its progress counts all its tickets. The choice stands in the address as
board=<name>. A repository with one board has no such choice. Waiting and
Overview always cover every board.

The Epics view shows the epics of the repository selected in the sidebar and
switches with it. On the right are the epics, each with its description, a
meter of how many of its tickets are done and one line per ticket; on the left
are the open tickets that belong to no epic. Drag a ticket onto an epic to put
it there, onto another epic to move it, or back to the left to take it out — or
press the x on its line in the epic, which takes it out with one tap, on a
phone too, and a filed-away ticket as well, as 'jaira epic rm' does.

The button in the header makes what the page shows, and n does the same:
"Create ticket" on the Board (title, goal, context, definition of done and
assignee are required), "Create epic" on the Epics page, "Create milestone" on
the Roadmap (n at a selected [+] makes it at that place). The epic dialog asks
for a name and what the epic should achieve, and writes it as 'jaira epic
create' does (it needs a remote). The short name the terminal knows the epic by is
derived from the name and shown under it. "Edit" on an epic rewrites its title,
description and text, as 'jaira epic set' does. Its text sits folded under the
description; click "Text" to read it. A ticket that counts only because it
follows a member has no line of its own and cannot be dragged or removed: its
line says which member brings it in, and taking that one out takes both. Click
a ticket to open it in the panel on the right.

The "Filters" menu narrows both columns: a search over title, goal and id, a
lane, a tag, a person (who created it, is assigned it or changed it last), where
it lies (board, logbook, archive, rejected), the key of an epic, and a date
range on created, last changed or filed away. A filed ticket (logbook,
archive) opens but cannot be dragged. Lane, tag, person, where and key
take several values, any of which may match; click a value in the menu to turn
it into 'not' that value, so "not done" shows every lane but done. What is set
shows beside the closed menu, each with an x. The filters stay in the address,
so a link shows the same list. An epic just created stays in the list although
a filter would hide it, until you change the filter.

Every lane has a colour of its own, the same on each ticket's badge and in
the lane filter: the lanes where agents work take theirs from their place in
the board's order, a lane a person moves on is amber, the terminal lane green
and the parking lane red.

There is no server: the page lives as long as this command runs, and it reads
and writes the same refs the CLI does. A drop writes the epic's ref and pushes
it at once; every minute the command fetches, so what a teammate sorted arrives
without a reload. The page shows when it last synchronised. A push that fails
stays queued and goes out with the next change.

An open page shows a change within a second, whoever made it: an agent, the
terminal or a fetch. What you typed, what is open and where you scrolled stay.
On a file system that reports no changes (a Windows drive in WSL2) it takes up
to a minute. When this command stops, the page says "Offline", and connects again
by itself once the command runs on the same port. A tab in the background asks
for nothing until you look at it.

While no name is set on this computer the page asks what jaira should call you,
and it asks when a repository's people list already has that name or knows you
by another one, as 'jaira board' does at a terminal.

On top of Overview, "Where you are" says for every project whether you are at
the computer, on the phone or away, and switches it there, one project or all, as
'jaira away' and 'jaira back' do. Through --allow-host it is shown and
switched only on a registered device that is unlocked.

"Waiting for me", linked in the sidebar and at /waiting, is a page of its own
made for a phone, with a switch between the repositories: every ticket on any
board of the one shown that is assigned to you and sits in a lane a person
moves on, the longest waiting first. Each shows what the cockpit's Acceptance
pane shows: the light with its first reason, goal, what was done and why, the
definition of done, the review's notes by class, the recommendation of its
explanation and the question it waits on. "Waits" counts from the ticket's last
change. It only reads, until a device is registered (below). Its Overview shows
the cockpit's Overview, and under "Workers" every worker of yours: all
projects, all your computers, as 'jaira worker overview' does.

Messages, at /messages, is what key i opens in 'jaira board', in two tabs. The
number beside it in the navigation is how much is not read. "Notifications" lists the
same entries in the same order, and before them the questions the cockpit holds
open for you. Click one to open its ticket or its conversation, or to unfold it;
the check mark takes it off the list, as x does in 'jaira board'. A question of a
chat has "Close without an answer" instead, here and under Waiting: it settles
the question everywhere, also in 'jaira inbox' and the cockpit, and no session
gets an answer. "Close several questions..." ticks those older than a day and closes
nothing before you confirm. A question says when the session that asked has
ended, or that this is not known. "Chat" lists the people of the project with their unread
messages. What you write goes out as 'jaira msg' sends it, encrypted; when
somebody has no message key yet, the page says what they have to do. A text you
have not sent stays in the browser with the person it is for. @ and a ticket or a
milestone in a message is a link to it. Opening the page puts this computer's
message key on the people list, as opening the board does.
Messages and questions are for you alone: on this computer the page gives them to
your own user only (checked on Linux), and through --allow-host only to an
unlocked device (below); the number is all that others see there.

Every answer with an error, every failed fetch or push and every crash is
written with its time and cause to a log outside the repository; the command
prints its path when it starts.

The page listens only on loopback and answers only requests that name a
loopback host, so neither another machine nor another web site can reach it.
--allow-host <name> answers one more name, to read, so that a private
proxy on the same machine can pass the page on to a phone or another computer:

  jaira web --no-open --port 7420 --allow-host board.example.ts.net
  tailscale serve --bg 7420

Everybody who reaches that proxy can read every repository this server serves,
their settings and lane files included; every change that comes through it is
refused, unless a registered device signed it: a decision, an answer, a new
ticket, an assignee, a message.

A phone or a computer may decide there as well, once 'jaira web device add'
registered it, for every repository: ok, fix or ticket on each note, a text, and
Execute, as in the cockpit's Acceptance pane. The device checks you (Face ID,
Touch ID, Windows Hello, a security key's PIN) once and stays open for 12 hours
or until "Lock", in all repositories; every Execute is signed on the device, for
that ticket of that repository as it was shown and once only. An open cockpit in
that repository checks the signature again, carries the decision out and answers
on the page; without one the decision waits. Once unlocked, the device also
reads and writes Messages, creates a ticket and changes the assignee of one: it
signs the whole content, 'jaira web' checks that and writes it itself, without a cockpit. Known limit: a
program running as your user can still call 'jaira move --force'; the signature
protects the page, not the machine.
docs/PHONE.md walks through it.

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
			if cmd.Flags().Changed("allow-host") {
				if installSvc || uninstallSvc {
					return fail(ExitUsage, "usage", "--allow-host does not go with the service, which carries no such flag; run 'jaira web --allow-host' beside it, on another --port")
				}
				name, err := web.ParseAllowHost(allowHost)
				if err != nil {
					return fail(ExitUsage, "usage", "--allow-host: %v", err)
				}
				allowHost = name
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
				q = "?repo=" + web.ProjectKey(project.Canonical(startRoot))
			}

			l, err := web.Listen(port)
			if err != nil {
				if allowHost != "" && addrInUse(err) {
					// One that is running already does not answer for the name.
					return fail(ExitError, "listen", "port %d is taken; --allow-host needs a jaira web of its own: pick another --port", port)
				}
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
			hub := newWebHub(startRoot, allowHost, logger)
			hub.Reconcile()
			url := "http://" + l.Addr().String() + "/"
			fmt.Fprintf(cmd.OutOrStdout(), "jaira web: %s  (Ctrl-C to stop)\n", url)
			if allowHost != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "jaira web: also answers requests for %s, read only; what waits for you: /waiting; to decide and write tickets there too: jaira web device add\n", allowHost)
			}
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
	cmd.Flags().StringVar(&allowHost, "allow-host", "", "one more host name to answer, for reading and for what a registered device signs: the name a private proxy on this machine passes on")
	cmd.AddCommand(newWebPhoneCmd(), newWebDecisionsCmd(), newWebAsksCmd())
	return cmd
}

// openBrowser is a variable so a test can see where the browser would go.
var openBrowser = web.OpenBrowser

// webDefaultPort is where 'jaira web' listens unless told otherwise: one fixed
// address, so a bookmark, an installed page and a second 'jaira web' all find
// the running one. 4242 is Kanzo's.
const webDefaultPort = 4747

// projectRoots are the boards jaira knows on this computer, and the one at start,
// which may be one the list leaves out; "" for none.
func projectRoots(start string) []string {
	var roots []string
	for _, p := range project.Load() {
		roots = append(roots, p.Root)
	}
	if start != "" && !slices.Contains(roots, start) {
		roots = append(roots, start)
	}
	return roots
}

// newWebHub serves the projects jaira knows and the one at start. One the list
// does not hold - a board nobody remembered, as in a temporary directory - is
// listed too, unless it is a linked worktree of one the list names.
func newWebHub(start, allowHost string, logger *log.Logger) *web.Hub {
	roots := func() []string {
		if start == "" || project.Board(start) != project.Canonical(start) {
			return projectRoots("")
		}
		return projectRoots(project.Canonical(start))
	}
	all := &overview{} // without a fetch: the hub fetches every project itself
	return &web.Hub{
		Roots:     roots,
		Start:     start,
		AllowHost: allowHost,
		Open: func(root string) (*web.Handle, error) {
			h, err := openWebRepo(root)
			if err == nil {
				h.Server.Workers = func(ctx context.Context) web.Workers { return all.workers(ctx, roots()) }
				h.Server.Away = func() (web.AwayProjects, error) { return awayIn(roots()) }
				h.Server.SetAway = func(c web.AwayChange) error { return setAwayIn(roots(), c) }
			}
			return h, err
		},
		Version:    release.Current,
		Latest:     selfupdate.PollCache,
		FetchEvery: webFetchEvery,
		Log:        logger,
	}
}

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
//
// failed are the lines about tickets that found the remote and were not taken,
// for a reason that is no conflict.
func webPush(y *refsync.Syncer) (failed []string, err error) {
	reports, err := y.Flush()
	// Every one of them: the first alone could hide the held ticket whose
	// fields the page has to show.
	var lines []string
	for _, r := range reports {
		// What found no network is counted below, once for all of them, and a
		// refused ticket is no failed push that is retried: webRefused shows it.
		refused := r.Outcome == outbox.Rejected && r.Kind == outbox.KindTicket && !r.Merged
		if r.Outcome == outbox.Sent || refused || errors.Is(r.Err, gitref.ErrOffline) {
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
			if r.Kind == outbox.KindTicket && r.Outcome == outbox.Failed {
				failed = append(failed, fmt.Sprintf("%s could not be sent: %v", name, r.Err))
			}
		default:
			lines = append(lines, fmt.Sprintf("%s is %s", name, r.Outcome))
		}
	}
	if err != nil {
		lines = append(lines, err.Error())
	}
	if len(lines) > 0 {
		return failed, errors.New(strings.Join(lines, "; "))
	}
	if queued, err := y.Box.List(); err == nil && len(queued) > 0 {
		return failed, fmt.Errorf("the remote was not reached; %d change(s) wait to be sent", len(queued))
	}
	return failed, nil
}

// webRefused is what the page shows of the refused writes on file, and of the
// tickets that are held: those are read off the queue, which knows them until
// they are settled, whoever met the conflict. It only shows them: a page nobody looks at has told nobody, so they stay on file until a
// command has printed them or a fetch has taken the other version in.
func webRefused(y *refsync.Syncer, here *ticket.Store) []string {
	var out []string
	for _, l := range y.LostRaces() {
		if l.Unsent() {
			_, text := lostLine(l.Report, here)
			out = append(out, strings.TrimPrefix(text, "jaira: "))
		}
	}
	for _, r := range y.HeldTickets() {
		out = append(out, r.TicketLine())
	}
	return out
}

// boardReadable says why a store opened with ticket.At holds no board. Not
// ticket.Discover: it would go up and open a board above this one.
func boardReadable(s *ticket.Store) error {
	_, err := os.ReadDir(s.TicketsDir())
	if os.IsNotExist(err) && ticket.Shared(s.Root) {
		return nil // a clone of a shared board that holds no ticket yet
	}
	return err
}

// fetchInChild runs 'jaira fetch' as its own process, exactly as the
// background fetch after every command does. The child is what writes what a
// fetch brings and raises the notifications, so the page's fetch and a typed
// one cannot drift apart, and this long-running process holds no lock across
// the network round trip.
//
// While another worktree's fetch runs the child waits for that one, and then
// fetches itself, so what the page says about the last fetch is never about
// somebody else's. The child waits and not this process: the one that waits is
// the one that takes the lock, and nobody gets in between.
func fetchInChild(root string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.Command(exe, append([]string{"-C", root}, webFetchArgs...)...)
	// The child would otherwise schedule a background fetch of its own.
	c.Env = append(os.Environ(), refsync.FetchDisableEnv+"=1")
	var stderr bytes.Buffer
	c.Stderr = &stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("jaira fetch: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
