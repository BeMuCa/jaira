package cli

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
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
	var noOpen bool
	var allowHost string
	cmd := &cobra.Command{
		Use:   "web",
		Short: "Open the review portal in the browser: epics, their progress, and the tickets in none",
		Long: `Starts a page on 127.0.0.1 and opens it in the browser. On the right are the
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
one out takes both. Click a ticket to read it: goal, context, definition of done and
every note, rendered as markdown, without leaving the page. Nothing is edited
there.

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

"Waiting for me", linked at the top and at /waiting, is a page of its own made
for a phone: every ticket on any board that is assigned to you and sits in a
lane a person moves on, the longest waiting first. Each shows what the cockpit's
Acceptance pane shows: the light with its first reason, goal, what was done and
why, the definition of done, the review's notes by class, the recommendation of
its explanation and the question it waits on. "Waits" counts from the ticket's
last change. It only reads, until a phone is registered (below).

Every answer with an error, every failed fetch or push and every crash is
written with its time and cause to a log outside the repository; the command
prints its path when it starts.

The page listens only on loopback and answers only requests that name a
loopback host, so neither another machine nor another web site can reach it.
--allow-host <name> answers one more name, for reading only, so that a private
proxy on the same machine can pass the page on to a phone:

  jaira web --no-open --port 7420 --allow-host board.example.ts.net
  tailscale serve --bg 7420

Everybody who reaches that proxy can read the whole board; every change that
comes through it is refused.

A phone may decide there as well, once 'jaira web phone add' registered it: ok,
fix or ticket on each note, a text, and Execute, as in the cockpit's Acceptance
pane. The phone asks for Face ID (or its fingerprint or code) once and stays
open for 12 hours or until "Lock"; every Execute is signed on the phone, for
that ticket as it was shown and once only. An open cockpit on this machine
checks the signature again, carries the decision out and answers on the page;
without one the decision waits. Known limit: a program running as your user can
still call 'jaira move --force'; the signature protects the page, not the
machine. docs/PHONE.md walks through it.

Stop it with Ctrl-C.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("allow-host") {
				name, err := web.ParseAllowHost(allowHost)
				if err != nil {
					return fail(ExitUsage, "usage", "--allow-host: %v", err)
				}
				allowHost = name
			}
			s, err := openStore()
			if err != nil {
				return err
			}
			l, err := web.Listen(port)
			if err != nil {
				return fail(ExitError, "listen", "cannot listen on 127.0.0.1:%d: %v", port, err)
			}
			// A log that cannot be opened costs the record, not the page: the
			// command warns and serves on, writing what it would have logged
			// to stderr as it did before there was a log.
			logPath := filepath.Join(s.StateDir(), "web.log")
			logger := web.NewLogger(cmd.ErrOrStderr())
			if logFile, err := web.OpenLog(logPath); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "jaira web: cannot open the log %s (%v); running without one\n", logPath, err)
				logPath = ""
			} else {
				defer logFile.Close()
				logger = web.NewLogger(logFile)
			}
			src := newWebSource(s)
			srv := &web.Server{Source: src, Log: logger, AllowHost: allowHost, Phones: phonesOf(s)}
			if refs.Usable() == nil {
				root := s.Root
				srv.Fetch = func() error { return fetchInChild(root) }
				srv.Push = src.push
				srv.Refused = webRefused
			}
			url := "http://" + l.Addr().String() + "/"
			fmt.Fprintf(cmd.OutOrStdout(), "jaira web: %s  (Ctrl-C to stop)\n", url)
			if allowHost != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "jaira web: also answers requests for %s, read only; what waits for you: /waiting; to decide there too: jaira web phone add\n", allowHost)
			}
			if logPath != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "jaira web: log %s\n", logPath)
			}
			logger.Printf("started on %s (pid %d, %s)", url, os.Getpid(), s.Root)
			if !noOpen {
				if err := web.OpenBrowser(url); err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "jaira web: could not open a browser (%v); open the address above\n", err)
				}
			}

			stop := make(chan struct{})
			go srv.Loop(webFetchEvery, stop)
			hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second, ErrorLog: logger}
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
			_ = hs.Close()
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				return err
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&port, "port", 0, "port on 127.0.0.1 to listen on (default: a free one)")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "print the address but do not open a browser")
	cmd.Flags().StringVar(&allowHost, "allow-host", "", "one more host name to answer, for reading only: the name a private proxy on this machine passes on")
	cmd.AddCommand(newWebPhoneCmd(), newWebDecisionsCmd())
	return cmd
}

// webPush sends what a drop queued and says whether it reached the remote.
//
// refs.Flush alone does not: an unreachable remote is the state the outbox
// exists for, so Flush answers it with no error and leaves the entry queued,
// and an entry git refused is a report, not an error. A command prints those
// reports as warnings (flushRefs); the page has nowhere to print, so every way
// of not arriving becomes the error it shows as "push failed".
func webPush() error {
	reports, err := refs.Flush()
	if err != nil {
		return err
	}
	for _, r := range reports {
		// What found no network is counted below, once for all of them, and a
		// refused ticket is no failed push that is retried: webRefused shows it.
		refused := r.Outcome == outbox.Rejected && r.Kind == outbox.KindTicket
		if r.Outcome != outbox.Sent && !refused && !errors.Is(r.Err, gitref.ErrOffline) {
			_, name := refSubject(r.Kind, r.ID, r.File)
			if r.Merged {
				return fmt.Errorf("%s: someone else wrote it first; the change was merged into theirs and goes out with the next send", name)
			}
			if r.Err != nil {
				return fmt.Errorf("%s is %s: %v", name, r.Outcome, r.Err)
			}
			return fmt.Errorf("%s is %s", name, r.Outcome)
		}
	}
	if queued, err := refs.Box.List(); err == nil && len(queued) > 0 {
		return fmt.Errorf("the remote was not reached; %d change(s) wait to be sent", len(queued))
	}
	return nil
}

// webRefused is what the page shows of the refused writes on file. It only shows
// them: a page nobody looks at has told nobody, so they stay on file until a
// command has printed them or a fetch has taken the other version in.
func webRefused() []string {
	var out []string
	for _, l := range refs.LostRaces() {
		if l.Unsent() {
			_, text := lostLine(l.Report)
			out = append(out, strings.TrimPrefix(text, "jaira: "))
		}
	}
	return out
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
