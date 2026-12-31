package cli

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/bgrun"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/worker"
)

// lookEvery is how often a listener and a watch ask the remote whether something was
// written for this computer. It is one 'git ls-remote' for one pattern.
const lookEvery = 20 * time.Second

// workerBranch is the branch a ticket's worker is on, as spawn.sh names it.
func workerBranch(id string) string {
	return cmp.Or(os.Getenv("JAIRA_BRANCH_PREFIX"), "feat") + "/" + strings.ToLower(ticket.Handle(id))
}

// codeRemote is the remote the branches go to: origin, where the board's may be
// another one.
func codeRemote() string {
	if exec.Command("git", "-C", g.dir, "remote", "get-url", gitref.DefaultRemote).Run() == nil {
		return gitref.DefaultRemote
	}
	return refs.Repo.RemoteName()
}

func isAncestor(old, now string) bool {
	return exec.Command("git", "-C", g.dir, "merge-base", "--is-ancestor", old, now).Run() == nil
}

// pushed says whether everything on own is on the remote's tip of branch. The
// tip is fetched first: another computer may have pushed it, and to git a commit
// that is not here is no descendant of anything.
func pushed(branch, own, tip string) (bool, error) {
	if own == tip {
		return true, nil
	}
	said := func(args ...string) ([]byte, error) {
		return exec.Command("git", append([]string{"-C", g.dir}, args...)...).CombinedOutput()
	}
	if out, err := said("fetch", "--quiet", codeRemote(), "+refs/heads/"+branch+":refs/remotes/"+codeRemote()+"/"+branch); err != nil {
		return false, fmt.Errorf("git fetch %s: %s", branch, inbox.Clean(strings.TrimSpace(string(out))))
	}
	out, err := said("merge-base", "--is-ancestor", own, tip)
	var exit *exec.ExitError
	switch {
	case err == nil:
		return true, nil
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return false, nil
	}
	return false, fmt.Errorf("git merge-base: %s", inbox.Clean(strings.TrimSpace(string(out))))
}

// remoteNode is this computer towards the user's others, its key published.
func remoteNode() (*remote.Node, error) {
	if err := refs.Usable(); err != nil {
		return nil, fail(ExitValidation, "no_refs", "%v - your computers talk over the board's remote", err)
	}
	node := refs.Remote()
	if node == nil {
		return nil, fail(ExitError, "no_home", "there is no home directory to keep this computer's key in")
	}
	if !refs.Repo.HasRefs() {
		_ = refs.Repo.Fetch() // a clone nobody has opened yet; without one the key says why
	}
	publishedKey(refs.PublishKey())
	if _, err := node.Peers(); errors.Is(err, fs.ErrNotExist) {
		return nil, fail(ExitError, "no_key", "this computer has no message key on the people list yet. That needs a remote it may push to, and a board with a ticket on it that was sent there")
	}
	return node, nil
}

func findPeer(node *remote.Node, name string) (remote.Peer, error) {
	p, err := node.Find(name)
	if errors.Is(err, remote.ErrNoPeer) || errors.Is(err, remote.ErrTwoPeers) {
		return p, fail(ExitNotFound, "no_such_computer", "%q: %v. 'jaira worker allow' lists your computers; one has a name once 'jaira worker listen' ran there and allows this one", name, err)
	}
	return p, err
}

// sendCommand sends one of the commands to the computer called on.
func sendCommand(cmd *cobra.Command, on string, c remote.Command) (id string, err error) {
	node, err := remoteNode()
	if err != nil {
		return "", err
	}
	p, err := findPeer(node, on)
	if err != nil {
		return "", err
	}
	id, err = node.Send(p, c)
	switch {
	case errors.Is(err, gitref.ErrOffline):
		return "", fail(ExitError, "offline", "%v - nothing was sent; run it again once the remote is reachable", err)
	case err != nil:
		return "", fail(ExitError, "error", "%v - nothing was sent", err)
	}
	if c.Op == remote.Status {
		return id, nil
	}
	handle := ticket.Handle(c.Ticket)
	if g.jsonOut {
		return id, emit(cmd.OutOrStdout(), map[string]any{"sent": string(c.Op), "ticket": handle, "on": p.Called(), "command": id})
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Sent to %s: %s %s. What comes of it is in 'jaira inbox'; 'jaira worker watch' waits for it.\n", p.Called(), c.Op, handle)
	return id, nil
}

// startOn asks another computer to start the ticket's worker, for the state of the
// ticket this clone shows now: nothing is fetched before that state is taken.
func startOn(cmd *cobra.Command, t *ticket.Ticket, on string) error {
	if err := refs.Usable(); err != nil {
		return fail(ExitValidation, "no_refs", "%v - your computers talk over the board's remote", err)
	}
	handle := ticket.Handle(t.ID)
	blobs, err := refs.Repo.BlobsOf([]string{t.ID})
	if err != nil {
		return err
	}
	blob := blobs[t.ID]
	if blob == "" {
		return fail(ExitValidation, "not_on_ref", "%s is not on its ref, so the other computer cannot see it: jaira fetch sends it", handle)
	}
	// What the person saw is the newest state here, or a file that is no copy of
	// it, and the worker there gets what the remote has.
	shown, _, err := refs.Repo.ReadNewest(t.ID)
	if err == nil && !t.RefOnly && !t.BehindRef {
		shown, err = os.ReadFile(t.Path)
	}
	if err != nil {
		return err
	}
	sent, _, err := refs.Repo.Read(t.ID)
	if err != nil {
		return err
	}
	lf := func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }
	if !bytes.Equal(lf(shown), lf(sent)) {
		return fail(ExitValidation, "not_sent", "%s as it stands here is not what is on its ref, which is what the worker there would read. Run 'jaira fetch', look at the ticket and start it again", handle)
	}
	node, err := remoteNode()
	if err != nil {
		return err
	}
	if to, err := findPeer(node, on); err != nil {
		return err
	} else if err := noSecond(cmd.Context(), t.ID, to); err != nil {
		return err
	}
	branch := workerBranch(t.ID)
	tip, err := refs.Repo.RemoteBranch(codeRemote(), branch)
	if err != nil {
		return fail(ExitError, "offline", "%v - nothing was sent", err)
	}
	own := refs.Repo.Rev("refs/heads/" + branch)
	there := own == ""
	if !there && tip != "" {
		if there, err = pushed(branch, own, tip); err != nil {
			return fail(ExitError, "git", "%v - nothing was sent", err)
		}
	}
	if !there {
		return fail(ExitValidation, "not_pushed", "%s has commits here that %s does not have: push it first, or the worker there goes on without them", branch, codeRemote())
	}
	_, err = sendCommand(cmd, on, remote.Command{Op: remote.Start, Ticket: t.ID, Blob: blob, Tip: tip})
	return err
}

// runsOn says whether that computer listed a worker of the ticket last.
func runsOn(node *remote.Node, p remote.Peer, handle string) (bool, error) {
	all, err := node.Computers()
	return slices.ContainsFunc(all, func(c remote.Computer) bool {
		return c.ID == p.ID && listsCarrier(c, handle)
	}), err
}

// statusOn asks another computer how its workers do, and waits for the answer.
func statusOn(cmd *cobra.Command, on string) error {
	id, err := sendCommand(cmd, on, remote.Command{Op: remote.Status})
	if err != nil {
		return err
	}
	e, err := awaitReply(cmd.Context(), refs.Remote(), id, 2*time.Minute, func(remote.Kind) bool { return true })
	switch {
	case err != nil:
		return err
	case e == nil:
		return fail(ExitError, "no_answer", "%s did not answer in two minutes: does 'jaira worker listen' run there? A late answer goes into 'jaira inbox'", on)
	case e.Event.Kind != remote.Report:
		return fail(ExitValidation, "refused", "%s: %s", e.From.Called(), e.Event)
	}
	if g.jsonOut {
		return emit(cmd.OutOrStdout(), map[string]any{"on": e.From.Called(), "status": e.Event.Text})
	}
	for _, l := range strings.Split(e.Event.Text, "; ") {
		fmt.Fprintln(cmd.OutOrStdout(), inbox.Clean(l))
	}
	return nil
}

func newWorkerAnswerCmd() *cobra.Command {
	var on string
	cmd := &cobra.Command{
		Use:   "answer <id> <text...> --on <computer>",
		Short: "Answer the question of a worker on another computer of yours",
		Long: `Sends the answer to the open question of a ticket to the computer its worker runs
on. There it goes onto the ticket as a note, the question is cleared, and the
worker is told to read it; where none runs any more, a new one is started and
goes on from the ticket.

It is an answer to the question this clone shows. If the worker has asked another
one since, the answer is refused there and you are told.

The text is never typed into a terminal and never run.`,
		Args: minArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if on == "" {
				return fail(ExitUsage, "usage", "--on says which computer the worker runs on; one on this computer is answered in its own window, or by its teamlead")
			}
			s, err := openStore()
			if err != nil {
				return err
			}
			t, err := s.Load(args[0])
			if err != nil {
				return err
			}
			if t.Question == "" {
				return fail(ExitValidation, "no_question", "%s asks nothing, as far as this computer knows: jaira fetch", ticket.Handle(t.ID))
			}
			c := remote.Command{Op: remote.Answer, Ticket: t.ID, Question: remote.QuestionID(t.Question), Text: strings.Join(args[1:], " ")}
			if err := c.Check(); err != nil {
				return fail(ExitUsage, "usage", "%v; nothing was sent", err)
			}
			_, err = sendCommand(cmd, on, c)
			return err
		},
	}
	cmd.Flags().StringVar(&on, "on", "", "the computer, by the name or fingerprint 'jaira worker allow' lists")
	return cmd
}

func newWorkerAllowCmd() *cobra.Command {
	var rm bool
	cmd := &cobra.Command{
		Use:   "allow [<fingerprint>]",
		Short: "Let another computer of yours start workers here, or list your computers",
		Long: `Without a fingerprint, lists your computers: those whose message key you confirmed
with 'jaira people trust --own', and whether each may start workers here.

With one, lets that computer start, stop, ask about and answer workers in this
clone, while 'jaira worker listen' runs. Whoever holds that computer then runs an
agent on this one, with your rights and in your permission mode. Allow only
your own. --rm takes it back.

A person types this at a terminal; it is refused anywhere else.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := openStore(); err != nil {
				return err
			}
			node, err := remoteNode()
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if len(args) == 0 {
				if rm {
					return fail(ExitUsage, "usage", "--rm needs the fingerprint")
				}
				peers, err := node.Peers()
				if err != nil {
					return err
				}
				for i := range peers {
					if peers[i].Here {
						peers[i].Name = hostName()
					}
				}
				if g.jsonOut {
					return emit(w, map[string]any{"computers": peers})
				}
				for _, p := range peers {
					state := "may not start workers here"
					switch {
					case p.Here:
						state = "this computer"
					case p.Allowed:
						state = "may start workers here"
					}
					fmt.Fprintf(w, "%s  %-16s %s\n", p.Fingerprint, cmp.Or(inbox.Clean(p.Name), "-"), state)
				}
				if len(peers) == 1 {
					fmt.Fprintf(w, "No other confirmed computer. Confirm one with: %s\n", inbox.TrustOwnCommand(identity(), "<fingerprint>"))
				}
				return nil
			}
			if peers, err := node.Peers(); err == nil && inbox.TypedID(args[0]) == peers[0].ID {
				return fail(ExitValidation, "this_computer", "%v (%s); nothing was changed. Give the fingerprint of the other computer here, or run this one on the computer that is to run the workers",
					inbox.ErrThisComputer, inbox.Clean(hostName()))
			}
			if !rm && !atATerminal() {
				return fail(ExitValidation, "person_only", "a person allows a computer, at a terminal on this one: jaira worker allow %s", args[0])
			}
			p, err := node.Allow(args[0], !rm)
			if errors.Is(err, remote.ErrNoPeer) {
				return fail(ExitNotFound, "no_such_computer", "%s: %v. 'jaira people trust --own' confirms a key", args[0], err)
			}
			if err != nil {
				return err
			}
			if g.jsonOut {
				return emit(w, p)
			}
			if rm {
				fmt.Fprintf(w, "%s may not start workers here any more. Those that run go on: jaira worker ls\n", p.Called())
				return nil
			}
			fmt.Fprintf(w, "%s may start workers here now, while 'jaira worker listen' runs.\n", p.Called())
			return nil
		},
	}
	cmd.Flags().BoolVar(&rm, "rm", false, "take the permission back")
	return cmd
}

// toldFile is which events 'jaira worker watch' has printed in this clone.
const toldFile = "remote-told.json"

func newWorkerWatchCmd() *cobra.Command {
	var every time.Duration
	cmd := &cobra.Command{
		Use:   "watch [<id>...]",
		Short: "Wait until a worker needs somebody, print it and end",
		Long: `With ids it watches the workers of those tickets here, and ends with a line per
ticket when one asks a question, is in a person's lane or finished, waits at a
dialog, lost its tab or claude, or stands still: idle, with neither the ticket
nor its files moving and nothing of it in 'jaira queue', for 5 minutes (20 where
the newest note starts with 'waiting:'). A ticket whose newest note starts with
'halt:' was stopped on purpose: of it only a question or a person's lane is told.
Each state is said once; run it again for the next.

Without ids it waits until a worker you started with --on has news - started, in a new lane, a
question, done, gone - prints a line for each and ends. Everything is said once;
run it again for the next. An agent runs it in the background and is woken by its
end; until then it costs nothing.

The same lines are in 'jaira inbox', also when no watch runs.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			if len(args) > 0 {
				if !cmd.Flags().Changed("every") || every <= 0 {
					every = watchHereEvery
				}
				ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
				defer stop()
				return watchHere(ctx, cmd, s, args, every)
			}
			node, err := remoteNode()
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer stop()
			var news []inbox.Entry
			err = eachChange(ctx, node, every, cmd.ErrOrStderr(), func() (bool, error) {
				in, err := node.Read()
				if err != nil {
					return false, err
				}
				if _, err := inbox.Record(node.Box.Dir, in.Entries...); err != nil {
					return false, err
				}
				st, err := inbox.Load(node.Box.Dir)
				if err != nil {
					return false, err
				}
				news, err = remote.Untold(filepath.Join(node.Box.Dir, toldFile), slices.DeleteFunc(in.Entries, func(e inbox.Entry) bool {
					_, acked := st.Acked[e.Key]
					return acked
				}))
				return len(news) > 0, err
			})
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if g.jsonOut {
				return emit(w, map[string]any{"entries": inboxRowsJSON(inbox.Rows(news, nil))})
			}
			for _, r := range inbox.Rows(news, nil) {
				printInboxRow(w, r)
			}
			return nil
		},
	}
	cmd.Flags().DurationVar(&every, "every", lookEvery, "how often to look (with ids: every 15s)")
	return cmd
}

// eachChange calls fn at once and then whenever something was written for this
// computer, until fn says it is done or ctx ends. A remote that does not answer is
// said once and asked again.
func eachChange(ctx context.Context, node *remote.Node, every time.Duration, stderr io.Writer, fn func() (bool, error)) error {
	peers, err := node.Peers()
	if err != nil {
		return err
	}
	last, said, first := "", "", true
	for {
		tips, err := refs.Repo.ControlTips(peers[0].ID)
		if err == nil && (first || tips != last) {
			err = refs.Repo.Fetch()
		}
		switch {
		case err != nil:
			if said != err.Error() {
				said = err.Error()
				fmt.Fprintf(stderr, "jaira: %v - trying again\n", err)
			}
		case first || tips != last:
			said = ""
			done, err := fn()
			if done || err != nil {
				return err
			}
			first, last = false, tips
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(max(every, time.Second)):
		}
	}
}

func newWorkerListenCmd() *cobra.Command {
	var once bool
	cmd := &cobra.Command{
		Use:   "listen",
		Short: "Start workers here when another computer of yours asks for it",
		Long: `Runs until it is ended, and carries out what your other computers send with
'jaira worker start|stop|ls|answer|continue --on <this computer>'. Leave it running in a
terminal of its own - inside Herdr the workers get tabs there, elsewhere they are
background sessions of Claude Code.

Only computers a person allowed here with 'jaira worker allow' are heard, and
only these commands exist; no text is ever run. A start names the ticket as
the person saw it: if it was changed since, nothing starts and they are told. A
command that is older than an hour or was carried out before does nothing.

It needs "max-workers" in ~/.jaira/settings.json. When that many run, or less
than 1 GB is free, a start waits in line. What happens to a worker started this
way is sent back: started, each lane, a question, a dialog, done, gone, and that it
stands still in an agent's lane for 5 minutes (20 where the newest note on the
ticket starts with 'waiting:').

One runs per repository on a computer: with several clones, in the one where the
workers are to run. --once looks a single time and ends.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if _, err := openStore(); err != nil {
				return err
			}
			limit, why := settings.WorkerLimit()
			if why != "" {
				return fail(ExitUsage, "bad_setting", "%s", why)
			}
			if limit == 0 {
				return fail(ExitValidation, "no_limit", `set "max-workers" in %s first: how many workers may run on this computer at once`, settings.Path())
			}
			node, err := remoteNode()
			if err != nil {
				return err
			}
			release := holdListen(node)
			if release == nil {
				return fail(ExitValidation, "listening", "'jaira worker listen' runs for this repository on this computer already, in this clone or another one")
			}
			defer release()
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer stop()
			errw := cmd.ErrOrStderr()
			l := &remote.Listener{Node: node, Host: remoteHost{}, Name: hostName(), Log: func(line string) {
				fmt.Fprintf(cmd.OutOrStdout(), "%s  %s\n", time.Now().Format("15:04:05"), line)
			}}
			if err := l.Open(); err != nil {
				return err
			}
			peers, err := node.Peers()
			if err != nil {
				return err
			}
			if !slices.ContainsFunc(peers, func(p remote.Peer) bool { return p.Allowed }) {
				fmt.Fprintln(errw, "jaira: no computer is allowed to start workers here yet: jaira worker allow")
			}
			if !once {
				fmt.Fprintf(errw, "jaira: listening as %s (%s), at most %d workers\n", l.Name, peers[0].Fingerprint, limit)
			}
			last, said := "", ""
			for {
				// Commands are taken from the clone's refs, which a fetch of any other
				// command may have brought; the workers are looked at every time.
				tips, err := refs.Repo.ControlTips(peers[0].ID)
				if err == nil && (tips != last || once) {
					if err = refs.Repo.Fetch(); err == nil {
						last = tips
					}
				}
				err = errors.Join(err, l.Tick(ctx))
				if once {
					return err
				}
				switch {
				case ctx.Err() != nil:
					return nil
				case err == nil:
					said = ""
				case err.Error() != said:
					said = err.Error()
					fmt.Fprintf(errw, "jaira: %v - trying again\n", err)
				}
				select {
				case <-ctx.Done():
					return nil
				case <-time.After(lookEvery):
				}
			}
		},
	}
	cmd.Flags().BoolVar(&once, "once", false, "look once, carry out what is there, and end")
	return cmd
}

// holdListen marks a listener as running for this repository on this computer, until the
// returned function is called or the process ends; nil when one runs already. Not one
// per clone: clones share the refs, and a command does not say which of them it is for.
func holdListen(node *remote.Node) func() {
	release, ok := bgrun.Hold(node.ListenFile()+".running", 0, 10*365*24*time.Hour)
	if !ok {
		return nil
	}
	return release
}

func hostName() string {
	name, err := os.Hostname()
	if err != nil {
		return "unnamed"
	}
	return name
}

// remoteHost carries the commands out here, each through what the command of the
// same name does.
type remoteHost struct{}

func (remoteHost) State(_ context.Context, id string) (remote.State, error) {
	flushRefs() // what a worker here wrote and could not send yet
	if err := refs.Repo.Fetch(); err != nil {
		return remote.State{}, err
	}
	return stateOnRef(id)
}

func stateOnRef(id string) (at remote.State, err error) {
	t, blob, err := ticketOnRef(id)
	if err != nil || t == nil {
		return at, err
	}
	at.Blob, at.Stand, at.Claim, at.Branch = blob, remote.StandID(t), remote.ClaimID(t), workerBranch(id)
	at.Tip, err = refs.Repo.RemoteBranch(codeRemote(), workerBranch(id))
	return at, err
}

func (remoteHost) Claim(_ context.Context, id, blob string) (remote.State, error) {
	peers, err := refs.Remote().Peers()
	if err != nil {
		return remote.State{}, err
	}
	if err := claimWorker(id, blob, peers[0]); err != nil {
		return remote.State{}, err
	}
	at, err := stateOnRef(id)
	return at, errors.Join(err, bringUp(id))
}

func (remoteHost) Claimed(_ context.Context, id string) (claim string, since time.Time) {
	_ = refs.Repo.Fetch() // what this computer wrote itself is here without it
	t, _, err := ticketOnRef(id)
	if err != nil || t == nil {
		return "", since
	}
	peers, err := refs.Remote().Peers()
	if on, at := workerOn(t); err == nil && on == peers[0].ID {
		return remote.ClaimID(t), at
	}
	return "", since
}

// ownClaim writes this computer onto the ticket unless it names another one of the
// user's: what a worker started here needs, whatever asks for it.
func ownClaim(id string) error {
	for try := 1; ; try++ {
		flushRefs()
		if err := refs.Repo.Fetch(); err != nil {
			return err
		}
		if err := namesNoOther(id); err != nil {
			return err
		}
		_, blob, err := ticketOnRef(id)
		if err != nil || blob == "" {
			return err
		}
		peers, err := refs.Remote().Peers()
		if err != nil {
			return err
		}
		// Lost to a note as well as to a claim: which of the two, the next look says.
		if err := claimWorker(id, blob, peers[0]); !errors.Is(err, remote.ErrLost) || try == 3 {
			return errors.Join(err, bringUp(id))
		}
	}
}

// namesNoOther refuses a ticket that names another computer of the user's, by what the
// last fetch brought.
func namesNoOther(id string) error {
	t, _, err := ticketOnRef(id)
	if err != nil || t == nil {
		return err
	}
	_, peers, err := myComputers()
	on, _ := workerOn(t)
	for _, p := range peers {
		if p.ID == on && !p.Here {
			return fmt.Errorf("%s is worked on another computer by now, %s", ticket.Handle(id), p.Called())
		}
	}
	return err
}

func (remoteHost) Lost(_ context.Context, id string) bool {
	if refs.Repo.Fetch() != nil {
		return false
	}
	t, _, err := ticketOnRef(id)
	peers, perr := refs.Remote().Peers()
	if err != nil || perr != nil || t == nil {
		return false
	}
	on, since := workerOn(t)
	if on == "" || on == peers[0].ID {
		return false
	}
	recs, err := workerRecords(g.dir)
	clones, cerr := otherClones(ticket.Handle(id))
	for _, c := range clones {
		if !c.unsure {
			recs = append(recs, c.recs...)
		}
	}
	slices.SortStableFunc(recs, func(a, b worker.Record) int { return b.Since.Compare(a.Since) })
	r := carrierIn(recs, ticket.Handle(id))
	return errors.Join(err, cerr) == nil && r != nil && r.Since.Before(since)
}

func (remoteHost) MayContinue(ctx context.Context, id, tip string) error {
	if err := noOtherClone(ctx, ticket.Handle(id)); err != nil {
		return remote.NotMine{Err: err}
	}
	_, err := mayContinue(ctx, id, &tip, "ticket", io.Discard)
	return err
}

func (remoteHost) Continue(ctx context.Context, id, tip string) (string, error) {
	if err := noOtherClone(ctx, ticket.Handle(id)); err != nil {
		return "", remote.NotMine{Err: err}
	}
	_, how, err := continueHere(ctx, id, &tip, "ticket", io.Discard)
	return how, err
}

// takeBranch makes the ticket's branch stand on tip, or on the newest default branch
// when nobody has pushed one. Commits that are only here are never dropped.
func takeBranch(branch, tip string) error {
	git := func(args ...string) error {
		out, err := exec.Command("git", append([]string{"-C", g.dir}, args...)...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("git %s: %s", args[0], inbox.Clean(string(out)))
		}
		return nil
	}
	// A fetch fails because the remote is away, and then it is tried again, or for a
	// reason here that stays.
	fetch := func(args ...string) error {
		err := git(append([]string{"fetch", "--quiet"}, args...)...)
		if err != nil {
			if _, away := refs.Repo.RemoteBranch(args[0], branch); away != nil {
				return away
			}
		}
		return err
	}
	here := refs.Repo.Rev("refs/heads/" + branch)
	if tip == "" {
		if here != "" {
			return nil
		}
		if err := fetch(refs.Repo.RemoteName()); err != nil {
			return err
		}
		if refs.Repo.RemoteHead() == "" {
			_ = refs.Repo.SetRemoteHead()
		}
		base := refs.Repo.RemoteHead()
		if base == "" {
			return fmt.Errorf("cannot tell the default branch of %s: git remote set-head %s --auto", refs.Repo.RemoteName(), refs.Repo.RemoteName())
		}
		return git("branch", "--no-track", branch, "refs/remotes/"+base)
	}
	if err := fetch(codeRemote(), "+refs/heads/"+branch+":refs/remotes/"+codeRemote()+"/"+branch); err != nil {
		return err
	}
	switch {
	case refs.Repo.Rev(tip+"^{commit}") == "":
		return fmt.Errorf("%s changed on %s just now: start it again", branch, codeRemote())
	case here == "":
		return git("branch", "--no-track", branch, tip)
	case isAncestor(tip, here):
		return nil
	case !isAncestor(here, tip):
		return fmt.Errorf("%s here and on %s have different commits: bring them together on this computer first", branch, codeRemote())
	}
	// Forward only. Where a worktree has it checked out, git refuses a ref update.
	if dir := (&gitrepo.Repo{Dir: g.dir}).WorktreeOf(branch); dir != "" {
		return git("-C", dir, "merge", "--quiet", "--ff-only", tip)
	}
	return git("fetch", "--quiet", ".", tip+":refs/heads/"+branch)
}

func (remoteHost) Start(ctx context.Context, id, tip string) (string, error) {
	s, err := openStore()
	if err != nil {
		return "", err
	}
	t, err := s.Load(id)
	if err != nil {
		return "", err
	}
	if why := lowDisk(); why != "" {
		return "", fmt.Errorf("%w: %s", remote.ErrFull, why)
	}
	branch := workerBranch(id)
	if err := takeBranch(branch, tip); err != nil {
		return "", err
	}
	return spawnRemote(ctx, t, startOpts{branch: branch})
}

// spawnRemote starts the worker of a ticket that is steered from another computer:
// the ticket is what it talks over.
func spawnRemote(ctx context.Context, t *ticket.Ticket, o startOpts) (string, error) {
	handle := ticket.Handle(t.ID)
	var said bytes.Buffer
	o.starter, o.lane, o.parent, o.claimed = cmp.Or(os.Getenv("JAIRA_STARTER"), "auto"), "worker", "ticket", true
	rec, err := startWorker(ctx, t, o, &said, carriers...)
	why := lastLine(said.String())
	var code spawnExit
	switch {
	case err == nil:
		where := rec.Starter() + " " + rec.Pane
		if strings.Contains(why, "dialog") {
			where += "; " + why
		}
		return where, nil
	case errors.As(err, &code) && code == ExitValidation:
		return "", fmt.Errorf("%w: %s", remote.ErrFull, why)
	case errors.As(err, &code) && !o.check:
		// A claude that is slow to come up has its tab, and may come up yet.
		werr := withScripts(func(dir worker.Scripts) error {
			had, err := findWorkers(ctx, dir, handle, carriers...)
			if err == nil && !slices.ContainsFunc(had, found.runs) {
				err = errors.New("no worker")
			}
			return err
		})
		if werr == nil {
			return "its tab is open, but claude is not up in it yet: " + why, nil
		}
		return "", errors.New(cmp.Or(why, err.Error()))
	}
	if o.check && why != "" {
		err = errors.New(why)
	}
	return "", err
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return inbox.Clean(lines[len(lines)-1])
}

// minFree is how many kilobytes a worker needs at least: its worktree, its tests and
// Claude Code's session folder.
const minFree = 1 << 20

// freeKB is the free space where dir lies. ok is false where df does not say. A
// variable so tests can fill the disk.
var freeKB = func(dir string) (kb int, ok bool) {
	out, err := exec.Command("df", "-Pk", dir).Output()
	if err != nil {
		return 0, false
	}
	// Counted from the percent sign, as in spawn.sh: a file system's name may hold
	// spaces.
	f := strings.Fields(lastLine(string(out)))
	i := slices.IndexFunc(f, func(w string) bool { return strings.HasSuffix(w, "%") })
	if i < 1 {
		return 0, false
	}
	kb, err = strconv.Atoi(f[i-1])
	return kb, err == nil
}

func lowDisk() string {
	for _, dir := range []string{g.dir, cmp.Or(os.Getenv("CLAUDE_CODE_TMPDIR"), os.TempDir())} {
		if kb, ok := freeKB(dir); ok && kb < minFree {
			return fmt.Sprintf("%s has only %d MB free", dir, kb/1024)
		}
	}
	return ""
}

func (remoteHost) Stop(ctx context.Context, id string) error {
	handle := ticket.Handle(id)
	return withScripts(func(dir worker.Scripts) error {
		had, err := currentWorkers(ctx, dir, handle)
		if err != nil {
			return err
		}
		// The ticket names the computer, and only one of its clones listens.
		clones, err := otherClones(handle)
		if err != nil {
			return err
		}
		var errs []error
		for _, c := range clones {
			for i, l := range lookAll(ctx, dir, c.recs) {
				switch {
				case l.err == nil && l.tab == "":
				case c.unsure:
					errs = append(errs, fmt.Errorf("an agent of %s in %s is not stopped: whether that is a clone of this board cannot be told, a remote is missing", handle, c.dir))
				default:
					had = append(had, found{c.recs[i], l})
				}
			}
		}
		if len(had) == 0 && len(errs) == 0 {
			return remote.ErrNoWorker
		}
		for _, f := range had {
			if f.err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", f.rec.Pane, f.err))
				continue
			}
			if f.rec.Shared {
				errs = append(errs, errors.New(leftAlone(f.rec)))
				continue
			}
			errs = append(errs, dir.Stop(ctx, f.rec, f.tab))
		}
		return errors.Join(errs...)
	})
}

// lastWorker is the newest record of a ticket's worker, and the ticket as it knows it.
func lastWorker(s *ticket.Store, id string) (worker.Record, *ticket.Ticket, error) {
	t, err := s.Load(id)
	if err != nil {
		return worker.Record{}, nil, err
	}
	recs, err := workerRecords(g.dir)
	if err != nil {
		return worker.Record{}, nil, err
	}
	i := slices.IndexFunc(recs, func(r worker.Record) bool {
		return r.Handle() == ticket.Handle(id) && (r.Lane == "worker" || r.Lane == "dispatch")
	})
	if i < 0 {
		return worker.Record{}, nil, errors.New("no worker of it was started here")
	}
	return recs[i], newestCopy(t, recs[i]), nil
}

func (remoteHost) Answer(ctx context.Context, id, question, text string) error {
	s, err := openStore()
	if err != nil {
		return err
	}
	rec, t, err := lastWorker(s, id)
	if err != nil {
		return err
	}
	if t.Question == "" {
		return errors.New("the ticket asks nothing any more, so the answer was not noted")
	}
	if remote.QuestionID(t.Question) != question {
		return fmt.Errorf("the answer is for another question. It asks now: %s", t.Question)
	}
	if _, err := os.Stat(rec.Worktree); err != nil {
		return errors.New("the worktree of its worker is gone, so the answer was not noted: start the ticket again")
	}
	if err := refs.Repo.Fetch(); err != nil {
		return fmt.Errorf("the answer was not noted: %w", err)
	}
	if err := namesNoOther(id); err != nil {
		return fmt.Errorf("the answer was not noted: %w", err)
	}
	handle := ticket.Handle(id)
	return withScripts(func(dir worker.Scripts) error {
		state, _, err := dir.Look(ctx, rec)
		switch {
		case err != nil:
			return fmt.Errorf("the answer was not noted: %w", err)
		case state == worker.Blocked:
			return errors.New("its worker waits at a dialog, which only a person answers on that computer; the answer was not noted")
		case state == worker.Starting, state == worker.Working && rec.Herdr == worker.ClaudeBG:
			return errors.New("its worker is still at work and cannot take an answer; the answer was not noted. Send it again in a minute")
		}
		if t.RefOnly {
			if err := inWorktree(ctx, rec, "pull", id); err != nil {
				return err
			}
		}
		if err := inWorktree(ctx, rec, "note", "--", id, "answer: "+inbox.Clean(text)); err != nil {
			return fmt.Errorf("the answer was not noted: %w", err)
		}
		if err := inWorktree(ctx, rec, "set", "--", id, "question="); err != nil {
			return fmt.Errorf("the answer is on the ticket, but the question could not be cleared: %w", err)
		}
		// Once more: writing took seconds, and what is typed at a dialog answers it.
		state, tab, err := dir.Look(ctx, rec)
		if err != nil || state == worker.Blocked {
			return errors.New("the answer is on the ticket, but its worker could not be told: it waits at a dialog, or does not answer. A person tells it in its own window")
		}
		// Never the text itself: should claude end at this moment, a shell reads the line.
		line := "answer " + handle + ": it is on the ticket, the newest note that starts with answer"
		if state != worker.Gone && rec.Herdr != worker.ClaudeBG {
			if err := dir.Type(ctx, rec, line); err != nil {
				return fmt.Errorf("the answer is on the ticket, but its worker could not be told: %w", err)
			}
			return nil
		}
		if err := noRestartOfAGroup(ctx, rec); err != nil {
			return fmt.Errorf("the answer is on the ticket, but no worker was started to read it: %w", err)
		}
		if err := ownClaim(id); err != nil {
			return fmt.Errorf("the answer is on the ticket, but no worker was started to read it: %w", err)
		}
		if err := inWorktree(ctx, rec, "pull", id); err != nil {
			return fmt.Errorf("the answer is on the ticket, but no worker was started to read it: %w", err)
		}
		// All that could refuse the new one is asked before the old one is ended.
		if inMainCheckout(rec) {
			return fmt.Errorf("the answer is on the ticket, but no worker was started to read it: %s", leftAlone(rec))
		}
		if _, err := spawnRemote(ctx, t, startOpts{folder: rec.Worktree, check: true}); err != nil {
			return fmt.Errorf("the answer is on the ticket, but no worker could be started to read it; start the ticket again: %w", err)
		}
		if tab != "" {
			if err := dir.Stop(ctx, rec, tab); err != nil {
				return fmt.Errorf("the answer is on the ticket, but its worker could not be ended to start one that reads it: %w", err)
			}
		}
		if _, err := spawnRemote(ctx, t, startOpts{folder: rec.Worktree}); err != nil {
			return fmt.Errorf("the answer is on the ticket, but no worker could be started to read it; start the ticket again: %v", err)
		}
		return nil
	})
}

// inWorktree runs this jaira on the worker's own copy of the ticket.
func inWorktree(ctx context.Context, rec worker.Record, args ...string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.CommandContext(ctx, exe, append([]string{"-C", rec.Worktree}, args...)...)
	if out, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("jaira %s: %s", args[0], lastLine(string(out)))
	}
	return nil
}

// remoteRows are the agents here, the newest first; carrying of them only those that
// carry a whole ticket.
func remoteRows(ctx context.Context) (all, carrying []workerRow, err error) {
	recs, err := workerRecords(g.dir)
	if err != nil || len(recs) == 0 {
		return nil, nil, err
	}
	s, err := openStore()
	if err != nil {
		return nil, nil, err
	}
	if all, err = workerRows(ctx, s, recs, true, 0); err != nil {
		return nil, nil, err
	}
	for _, r := range all {
		if r.Role == "worker" || r.Role == "dispatch" {
			carrying = append(carrying, r)
		}
	}
	return all, carrying, nil
}

func (remoteHost) Status(ctx context.Context) (string, error) {
	_, rows, err := remoteRows(ctx)
	if err != nil {
		return "", err
	}
	var out []string
	seen := map[string]bool{}
	for _, r := range rows {
		if seen[r.Ticket] || r.State == "gone" {
			continue
		}
		seen[r.Ticket] = true
		line := fmt.Sprintf("%s %s in %s since %s", r.Ticket, r.State, cmp.Or(r.Lane, "no lane"), r.Since)
		if r.State == "question" {
			line += ": " + r.Question
		}
		out = append(out, line)
	}
	if len(out) == 0 {
		return "no worker runs here", nil
	}
	return strings.Join(out, "; "), nil
}

func (remoteHost) Look(ctx context.Context, ids []string) (map[string]remote.Look, []remote.Worker, error) {
	all, rows, err := remoteRows(ctx)
	if err != nil {
		return nil, nil, err
	}
	out := map[string]remote.Look{}
	for _, id := range ids {
		i := slices.IndexFunc(rows, func(r workerRow) bool { return r.Ticket == ticket.Handle(id) })
		if i < 0 {
			// Its record is gone, so its window is.
			s, err := openStore()
			if err != nil {
				return nil, nil, err
			}
			t, err := s.Load(id)
			switch {
			case err == nil:
				out[id] = remote.Look{Gone: true, Lane: t.Status, Question: t.Question}
			case errors.Is(err, ticket.ErrNotFound):
				out[id] = remote.Look{Off: true}
			}
			continue
		}
		r := rows[i]
		if r.State == "unknown" {
			continue
		}
		out[id] = remote.Look{Off: r.Lane == "", Lane: r.Lane, Question: r.Question, Over: r.over,
			Agentic: r.agentic && !r.halted, Waits: r.waiting,
			Gone: r.State == "gone", Dialog: r.State == "dialog", Working: r.State == "working" || r.State == "starting"}
	}
	return out, overviewWorkers(all), nil
}
