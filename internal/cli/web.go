package cli

import (
	"bytes"
	"cmp"
	"context"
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

	"github.com/BeMuCa/jaira/core/bgrun"
	"github.com/BeMuCa/jaira/core/boardwatch"
	"github.com/BeMuCa/jaira/core/gitref"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// webFetchEvery is how often 'jaira web' fetches. A minute rather than the
// CLI's ten: the page is open for as long as somebody is sorting, and a
// teammate's drop should show up while they still look at it.
func webFetchEvery() time.Duration { return settings.Load().Interval(settings.EveryWebFetch) }

// webFetchArgs is the fetch 'jaira web' starts. It waits for its turn for as
// long as one interval: after that the next one would be due.
func webFetchArgs() []string {
	return []string{"fetch", "--background", "--wait", webFetchEvery().String()}
}

func newWebCmd() *cobra.Command {
	var port int
	var noOpen bool
	var allowHost string
	cmd := &cobra.Command{
		Use:   "web",
		Short: "Open the review portal in the browser: every project's open tickets by lane, its epics with their progress, and a form for a new ticket",
		Long: `Starts a page on 127.0.0.1 and opens it in the browser. It shows every project
jaira knows, one at a time. The bar on the left has the project switcher, which
lists them, each with how many tickets wait there for you, or why it cannot be
opened, and below it the pages: Waiting, Messages, Overview and Board. On a phone the
switcher is at the top and the pages are at the bottom. The command starts
in any folder. In a board it opens that one and puts it on the list; anywhere
else it opens the project used last. A worktree counts as its main checkout. A
board opened meanwhile, by 'jaira init', 'jaira board' or 'jaira projects add',
appears within a minute, without a restart. The project stands in the address
as ?project=<key>, so a reload or a shared link opens the same one.

In a project with more than one board (see 'jaira boards') the page Board has a
choice beside the project: "All boards", or one of them by name, "default" for
today's. One board shows only its own tickets, in its own lanes and their order,
under Epics as well, and "New ticket" writes the ticket there. An epic belongs to
the project: every epic stays listed and its progress counts all its tickets.
The choice stands in the address as ?board=<name>; a board that is not there any
more shows all of them. A project with one board has no such choice. Waiting and
Overview always cover every board.

Board has three tabs on top. "All tickets" shows every open ticket of the project
once, in an epic or not, in a column per lane in the board's order; it only
reads. A lane with no open ticket is a narrow column, finished tickets are not
shown, and a ticket in a lane the board does not have stands in a column of its
own at the end, marked "?". With "All boards" the tickets of the other boards
are there too, each card naming its board. A ticket file that cannot be read is
named above the lanes. Click a card to read the ticket. On a phone one lane
fills the screen: swipe sideways for the next, or tap a lane in the row above,
which gives each lane that holds tickets with their number. "List" above the
lanes puts them all below each other instead: tap one to unfold it, again to
fold it; a filter unfolds every lane with a match. The browser keeps the choice
for every project and the open lanes for each; "Swipe" leads back. "Epics" is the view
described next, and what the address without a tab opens. "New ticket" writes
one. The tab stands in the address as #tickets, #epics or #new, so a link opens
the same one, and the filters stay when you change it.

On the right of "Epics" are the epics, each with its description and how many of its
tickets are done; on the left are the open tickets that belong to no epic. Drag
a ticket onto an epic to put it there, onto another epic to move it, or back to
the left to take it out — or press "Remove" on its card in the epic, which
takes it out with one tap, on a phone too, and a filed-away ticket as well, as
'jaira epic rm' does. "+ New epic" starts one, as 'jaira epic create' does, and
"Edit" on an epic rewrites its title, description and text, as 'jaira epic set'
does. Its text sits folded under the description; click "Text" to read it. A
ticket that counts only because it follows a member has no line of its own and
cannot be dragged or removed: its card says which member brings it in, and
taking that one out takes both. Click a ticket to read it: goal, context,
definition of done and every note, rendered as markdown, without leaving the
page. Its assignee can be changed there, as 'jaira set <id> assignee=<name>'
does, for a ticket that is only on its ref too; when somebody else changed it
since you opened the ticket, the page says so and writes nothing.

"New ticket" is a form: title, goal, context, definition of done, assignee and
tags. All but the tags are needed, and the page names what is missing. Assignees
are the people this board knows, tags the ones 'jaira tags' lists. The ticket is
the one 'jaira create' would write: it lands in the lane that takes new tickets
and is sent at once. When the remote refuses it, because you may only read the
repository, say, the page shows why; the ticket stays as a file on this computer
and goes out with the next change.

The bar below the tabs filters All tickets and Epics: a search over title, goal and id, a
lane, a tag, a person (who created it, is assigned it or changed it last), and
a date range on created, last changed or filed away. Lane, tag and person take
several values, any of which may match; click a value to turn it into 'not'
that value, so "not done" shows every lane but done. "Where", on Epics only,
adds the tickets in no epic that left the board — filed in the logbook or the
archive, or rejected — each saying where it lies; a filed ticket opens but
cannot be dragged. On a phone the filters are behind "Filter", which says how
many are set. The filters stay in the address, so a link shows
the same list.

Every lane has a colour of its own, the same on each ticket's badge and in
the lane filter: the lanes where agents work take theirs from their place in
the board's order, a lane a person moves on is amber, the terminal lane green
and the parking lane red.

There is no server: the page lives as long as this command runs, and it reads
and writes the same refs the CLI does. A drop writes the epic's ref and pushes
it at once; every minute the command fetches the project you look at, every ten
minutes the others. The page shows when it last synchronised. A push that fails
stays queued and goes out with the next change.

An open page shows a change within a second, whoever made it: an agent, the
terminal or a fetch. What you typed, what is open and where you scrolled stay.
On a file system that reports no changes (a Windows drive in WSL2) it takes up
to a minute. When this command stops, the page says "Offline", and connects again
by itself once the command runs on the same port. A tab in the background asks
for nothing until you look at it.

While no name is set on this computer the page asks what jaira should call you,
and it asks when a project's people list already has that name or knows you by
another one, as 'jaira board' does at a terminal.

On top of Overview, "Where you are" says for every project whether you are at
the computer, on the phone or away, and switches it there, one project or all, as
'jaira away' and 'jaira back' do. Through --allow-host it is shown and
switched only on a registered device that is unlocked.

"Waiting for me", under Waiting in the bar and at /waiting, is a page of its own made
for a phone: every ticket on any board of the project shown that is assigned to
you and sits in a lane a person moves on, the longest waiting first. Each shows
what the cockpit's Acceptance pane shows: the light with its first reason,
goal, what was done and why, the definition of done, the review's notes by
class, the recommendation of its explanation and the question it waits on.
"Waits" counts from the ticket's last change. It only reads, until a device
is registered (below).

Messages, at /messages, is what key i opens in 'jaira board', in two tabs. The
number beside it in the bar is how much is not read. "Notifications" lists the
same entries in the same order, and before them the questions the cockpit holds
open for you. Click one to open its ticket or its conversation, or to unfold it;
the check mark takes it off the list, as x does in 'jaira board'. A question of a
chat has "Close without an answer" instead, here and under Waiting: it settles
the question everywhere, also in 'jaira inbox' and the cockpit, and no session
gets an answer. "Close several questions..." ticks those older than a day and closes
nothing before you confirm. A question says when the session that asked has
ended, or that this is not known. "Chat" lists the people with a mailbox on this board, and
those you have messages with, with their unread messages. What you write goes out as 'jaira msg' sends it, encrypted; when
somebody has no mailbox yet, the page says what they have to do. A text you
have not sent stays in the browser with the person it is for. @ and a ticket or a
milestone in a message is a link to it. The page creates no mailbox for you: 'jaira
mailbox on' does.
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

Everybody who reaches that proxy can read the boards of every project in the
switcher; every change that comes through it is refused, unless a registered
device signed it: a decision, an answer, a new ticket, an assignee, a message.

A phone or a computer may decide there as well, once 'jaira web device add'
registered it, for every project in the switcher: ok, fix or ticket on each
note, a text, and Execute, as in the cockpit's Acceptance pane. The device
checks you (Face ID, Touch ID, Windows Hello, a security key's PIN) once and
stays open for 12 hours or until "Lock", in all projects; every Execute is
signed on the device, for that ticket of that project as it was shown and once
only. An open cockpit in that project checks the signature again, carries the
decision out and answers on the page; without one the decision waits. Known limit: a program running as your user can still call
'jaira move --force'; the signature protects the page, not the machine.

Once unlocked, the device also reads and writes Messages, writes a new ticket and
changes the assignee of an open one, as on this computer. The device signs the whole content,
'jaira web' checks that and writes it itself: no cockpit is needed. What you
typed into the form stays in the browser until the ticket is there.
docs/PHONE.md walks through it.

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
			start, stateDir, err := webStart(cmd.ErrOrStderr())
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
			logPath := filepath.Join(stateDir, "web.log")
			logger := web.NewLogger(cmd.ErrOrStderr())
			if logFile, err := web.OpenLog(logPath); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "jaira web: cannot open the log %s (%v); running without one\n", logPath, err)
				logPath = ""
			} else {
				defer logFile.Close()
				logger = web.NewLogger(logFile)
			}
			hub := newWebHub(start, allowHost, logger)
			defer hub.Close()
			url := "http://" + l.Addr().String() + "/"
			fmt.Fprintf(cmd.OutOrStdout(), "jaira web: %s  (Ctrl-C to stop)\n", url)
			if allowHost != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "jaira web: also answers requests for %s, read only; what waits for you: /waiting; to decide and write tickets there too: jaira web device add\n", allowHost)
			}
			if logPath != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "jaira web: log %s\n", logPath)
			}
			logger.Printf("started on %s (pid %d, %s)", url, os.Getpid(), cmp.Or(start, "outside any board"))
			if !noOpen {
				if err := web.OpenBrowser(url); err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "jaira web: could not open a browser (%v); open the address above\n", err)
				}
			}

			// Opens every project, and with that starts fetching it.
			go hub.Projects()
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
			_ = hs.Close()
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				return err
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&port, "port", 0, "port on 127.0.0.1 to listen on (default: a free one)")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "print the address but do not open a browser")
	cmd.Flags().StringVar(&allowHost, "allow-host", "", "one more host name to answer, for reading and for what a registered device signs: the name a private proxy on this machine passes on")
	cmd.AddCommand(newWebPhoneCmd(), newWebDecisionsCmd(), newWebAsksCmd())
	return cmd
}

// webStart is the board 'jaira web' was started in, which goes on the project
// list with it, and where the log goes. Outside any board start is "": the page
// shows the projects jaira knows.
func webStart(warn io.Writer) (start, stateDir string, err error) {
	s, err := openStore()
	if errors.Is(err, ticket.ErrNoStore) {
		return "", filepath.Dir(settings.Path()), nil
	}
	if err != nil {
		return "", "", err
	}
	if _, err := project.Remember(s.Root); err != nil {
		fmt.Fprintf(warn, "jaira web: this board could not be put on the project list: %v\n", err)
	}
	return project.Board(s.Root), s.StateDir(), nil
}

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

// newWebHub serves the projects jaira knows and the one at start, which may be
// one the list leaves out: a board in the temporary directory.
func newWebHub(start, allowHost string, logger *log.Logger) *web.Hub {
	if start != "" {
		start = project.Board(start) // as the list spells it, or the project is there twice
	}
	roots := func() []string { return projectRoots(start) }
	all := &overview{} // without a fetch: the hub fetches every project itself
	return &web.Hub{
		Roots: roots,
		Start: start,
		Open: func(root string) (*web.Handle, error) {
			h, err := openWebProject(root, allowHost, logger)
			if err == nil {
				h.Server.Workers = func(ctx context.Context) web.Workers { return all.workers(ctx, roots()) }
				h.Server.Away = func() (web.AwayProjects, error) { return awayIn(roots()) }
				h.Server.SetAway = func(c web.AwayChange, isByPerson bool) error { return setAwayIn(roots(), c, isByPerson) }
			}
			return h, err
		},
		FetchEvery: webFetchEvery(),
		AllowHost:  allowHost,
		Log:        logger,
	}
}

// openWebProject opens the board at root for the page. It reads and writes
// nothing the process keeps for its own command (g.dir, refs, peopleCache):
// several projects are served at once.
func openWebProject(root, allowHost string, logger *log.Logger) (*web.Handle, error) {
	s, err := ticket.At(root)
	if err != nil {
		return nil, err
	}
	if err := boardReadable(s); err != nil {
		return nil, err
	}
	// What is read below once and changes under a page that runs for days: a
	// remote added or renamed, a board that got its repository.
	state := func() string {
		r := gitref.Repo{Dir: root, Remote: settings.Load().RemoteFor(root)}
		return fmt.Sprintf("%s %t", r.Remote, r.Usable() == nil)
	}
	opened := state()
	me := coreidentity.Aliases(root)
	s.Actor = me[0]
	src := newWebSource(s, newSyncer(s, me, nil))
	srv := &web.Server{Source: src, AllowHost: allowHost, Phones: phonesOf(s)}
	srv.Watch = func(changed func()) (func(), error) {
		changes, stop, err := boardwatch.Watch(s)
		if err != nil {
			return nil, err
		}
		go func() {
			for range changes {
				changed()
			}
		}()
		return stop, nil
	}
	srv.Name = func() any { return openQuestion(root) }
	srv.AnswerName = func(a web.NameAnswer) error { return answerFromPage(root, a) }
	if logger != nil {
		srv.Log = log.New(logger.Writer(), filepath.Base(root)+": ", logger.Flags()|log.Lmsgprefix)
	}
	if src.refs.Usable() == nil {
		srv.Fetch = func() error {
			// The fetch below is told to start nothing in the background, so the
			// journal's merges and releases are asked for here.
			spawnJournalSync(src.refs.RepoState(), root, settings.Load().FetchInterval())
			return fetchInChild(root)
		}
		srv.Push = src.push
		srv.Refused = src.refused
	}
	return &web.Handle{Server: srv, Stale: func() bool { return state() != opened }, Waiting: func() (int, string, error) {
		if err := boardReadable(s); err != nil {
			return 0, "", err
		}
		w, found, err := src.waiting()
		return len(found), strings.Join(w.Problems, "\n"), err
	}}, nil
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
	if s, err := ticket.At(root); err == nil {
		bgrun.Note(s.RepoStateDir(), settings.EveryWebFetch)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.Command(exe, append([]string{"-C", root}, webFetchArgs()...)...)
	// The child would otherwise schedule a background fetch of its own.
	c.Env = append(os.Environ(), refsync.FetchDisableEnv+"=1")
	var stderr bytes.Buffer
	c.Stderr = &stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("jaira fetch: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
