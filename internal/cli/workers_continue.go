package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitwt"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/worker"
)

// continueWait is how long another computer has to take a ticket up again. It looks
// every lookEvery; the rest is for the fetch, and a start it is busy with. Together with
// what comes before and after it stays under two minutes.
var continueWait = 100 * time.Second

// carriers are the agents that carry a whole ticket.
var carriers = []string{"worker", "dispatch"}

// carrierIn is the newest record of an agent that carries the ticket, nil for none.
func carrierIn(recs []worker.Record, handle string) *worker.Record {
	i := slices.IndexFunc(recs, func(r worker.Record) bool { return r.Handle() == handle && slices.Contains(carriers, r.Lane) })
	if i < 0 {
		return nil
	}
	return &recs[i]
}

// listsCarrier says whether that computer told of a running worker of the ticket last.
func listsCarrier(c remote.Computer, handle string) bool {
	return slices.ContainsFunc(c.Workers, func(w remote.Worker) bool {
		return w.Ticket == handle && slices.Contains(carriers, w.Role) && w.State != "gone"
	})
}

// ticketOnRef is the ticket as the remote has it, by the last fetch, and its blob.
func ticketOnRef(id string) (*ticket.Ticket, string, error) {
	blobs, err := refs.Repo.BlobsOf([]string{id})
	if err != nil {
		return nil, "", err
	}
	content, _, err := refs.Repo.Read(id)
	if errors.Is(err, gitref.ErrNoRef) || err == nil && blobs[id] == "" {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	d, err := ticket.ParseDoc(content)
	if err != nil {
		return nil, "", err
	}
	t, err := ticket.Decode(d, "")
	return t, blobs[id], err
}

// workerOn reads FieldWorkerOn: the computer's key id, "" for none, and since when.
func workerOn(t *ticket.Ticket) (id string, since time.Time) {
	raw, _, _ := t.Doc().Scalar(ticket.FieldWorkerOn)
	on, at, _ := strings.Cut(strings.TrimSpace(raw), " ")
	since, _ = time.Parse(time.RFC3339, at)
	return inbox.TypedID(on), since
}

// myComputers are this user's computers, this one first; nil where there is no other
// one, or this one has no key to talk to it.
func myComputers() (*remote.Node, []remote.Peer, error) {
	if refs.Usable() != nil {
		return nil, nil, nil
	}
	node := refs.Remote()
	if node == nil {
		return nil, nil, nil
	}
	peers, err := node.Peers()
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil, nil
	case err != nil:
		return nil, nil, fail(ExitValidation, "unreadable", "which computers of yours there are cannot be told, so nothing is started: %v", err)
	case len(peers) < 2:
		return nil, nil, nil
	}
	return node, peers, nil
}

// claimWorker writes onto the ticket that this computer works it from now on. With a
// blob, only while the remote still has the ticket at that one. It is what keeps two
// computers from starting a worker each: one of the two writes loses.
func claimWorker(id, blob string, own remote.Peer) error {
	_, err := refs.RewriteAt(id, blob, func(t *ticket.Ticket) error {
		return t.Doc().SetScalar(ticket.FieldWorkerOn, own.Fingerprint+" "+time.Now().UTC().Format(time.RFC3339))
	})
	if errors.Is(err, gitref.ErrRaceLost) {
		return remote.ErrLost
	}
	return err
}

// workedElsewhere is the other computer that works the ticket: the one it names, else
// one that lists a worker of it. nil for this computer, or when none is known. It reads
// what the last fetch brought.
func workedElsewhere(node *remote.Node, peers []remote.Peer, id string) (*remote.Peer, error) {
	if node == nil {
		return nil, nil
	}
	t, _, err := ticketOnRef(id)
	if err != nil {
		return nil, err
	}
	if t != nil {
		if on, _ := workerOn(t); on != "" {
			// One that is not among them any more cannot be asked: as if it named none.
			if i := slices.IndexFunc(peers, func(p remote.Peer) bool { return p.ID == on }); i >= 0 {
				if peers[i].Here {
					return nil, nil
				}
				return &peers[i], nil
			}
		}
	}
	all, err := node.Computers()
	if err != nil {
		return nil, err
	}
	for _, c := range all {
		if listsCarrier(c, ticket.Handle(id)) {
			return &c.Peer, nil
		}
	}
	return nil, nil
}

// claimForStart refuses a start here of a ticket that another computer works, and else
// writes down that this one does. Without the remote it goes on with what is known.
func claimForStart(id string) error {
	node, peers, err := myComputers()
	if node == nil {
		return err
	}
	handle := ticket.Handle(id)
	flushRefs()
	fetched := refs.Repo.Fetch()
	p, err := workedElsewhere(node, peers, id)
	if err != nil {
		return err
	}
	if p != nil {
		return fail(ExitValidation, "runs_elsewhere", "%s is worked on another computer of yours, %s: 'jaira worker continue %s' has it go on there, 'jaira worker continue %s --here' takes it over", handle, p.Called(), handle, handle)
	}
	_, blob, err := ticketOnRef(id)
	if fetched != nil || err != nil || blob == "" {
		return err
	}
	switch err := claimWorker(id, blob, peers[0]); {
	case errors.Is(err, remote.ErrLost):
		return fail(ExitValidation, "changed", "%s was changed just now, maybe by a start on another computer: look at it and start it again", handle)
	case errors.Is(err, gitref.ErrOffline):
		return nil
	case err != nil:
		return err
	}
	return bringUp(id)
}

// noSecond refuses to have the computer to work a ticket while a worker of it runs on
// this one, or on a third.
func noSecond(ctx context.Context, id string, to remote.Peer) error {
	handle := ticket.Handle(id)
	running, err := runsHere(ctx, handle)
	if err != nil {
		return err
	}
	if running {
		return fail(ExitValidation, "already_running", "%s has a worker on this computer: 'jaira worker stop %s' first", handle, handle)
	}
	if err := noOtherClone(ctx, handle); err != nil {
		return err
	}
	node, peers, err := myComputers()
	if err != nil {
		return err
	}
	p, err := workedElsewhere(node, peers, id)
	if err != nil || p == nil || p.ID == to.ID {
		return err
	}
	switch runs, err := runsOn(node, *p, handle); {
	case err != nil:
		return err
	case runs:
		return fail(ExitValidation, "runs_elsewhere", "%s has a worker on %s: 'jaira worker stop %s --on %s' first", handle, p.Called(), handle, p.Called())
	}
	return nil
}

// bringUp takes what was written on the ref into the file here, where there is one: a
// file that is behind its ref refuses the next write.
func bringUp(id string) error {
	s, err := openStore()
	if err != nil {
		return err
	}
	if t, err := s.Load(id); err != nil || t.RefOnly || !t.BehindRef {
		return nil
	}
	_, err = refs.Pull(id, false)
	return err
}

// continued is what became of a ticket whose worker shall go on.
type continued struct {
	Ticket string `json:"ticket"`
	// On is the other computer, "" for this one.
	On string `json:"on"`
	// Went is same or new for the worker here, there for one on another computer, silent
	// when that computer did not answer, and here with --elsewhere when no other works it.
	Went string `json:"went"`
	Text string `json:"text"`
}

type continueOpts struct {
	on, parent      string
	here, elsewhere bool
	givenBack       bool
}

// continueWorker has the worker of a ticket go on, wherever it runs. say gets a line
// while it waits.
func continueWorker(ctx context.Context, id string, o continueOpts, say io.Writer) (continued, error) {
	out := continued{Ticket: ticket.Handle(id)}
	flushRefs() // the other computer reads the ticket off the remote
	node, peers, err := myComputers()
	if err != nil {
		return out, err
	}
	var to, before *remote.Peer // before: the one it leaves, with --on
	// Where the ticket stands as the fetch below brought it, before anything is checked:
	// it is not claimed when that is another by then, whoever fetched it meanwhile. claim
	// is what a computer that loses the ticket is told to stop, and no later worker.
	stand, claim := "", ""
	read := func() error {
		t, _, err := ticketOnRef(id)
		if t != nil {
			stand, claim = remote.StandID(t), remote.ClaimID(t)
		}
		return err
	}
	switch {
	case o.on != "":
		n, err := remoteNode()
		if err != nil {
			return out, err
		}
		p, err := findPeer(n, o.on)
		if err != nil {
			return out, err
		}
		if err := refs.Repo.Fetch(); err != nil {
			return out, fail(ExitError, "offline", "%v - nothing was sent", err)
		}
		if err := read(); err != nil {
			return out, err
		}
		if err := noSecond(ctx, id, p); err != nil {
			return out, err
		}
		if before, err = workedElsewhere(n, peers, id); err != nil {
			return out, err
		}
		node, to = n, &p
	case node != nil:
		if err := refs.Repo.Fetch(); err != nil && o.here {
			return out, fail(ExitError, "offline", "%v - nothing was started: whether %s is worked elsewhere, and what was done there, is on the remote", err, out.Ticket)
		}
		if err := read(); err != nil {
			return out, err
		}
		running, err := runsHere(ctx, out.Ticket)
		if err != nil {
			return out, err
		}
		if running && namesNoOther(id) == nil {
			break // one that lost the ticket and has not heard of it yet does not count
		}
		if to, err = workedElsewhere(node, peers, id); err != nil {
			return out, err
		}
	}
	if err := withAnAgent(id); err != nil {
		return out, err
	}
	if to != nil && !o.here {
		out, err := askToContinue(ctx, node, *to, id, out, say)
		if err == nil && out.Went == "there" && before != nil && before.ID != to.ID {
			stopThere(node, *before, id, claim, say) // it told of none, and may be silent since
		}
		return out, err
	}
	if err := noOtherClone(ctx, out.Ticket); err != nil {
		return out, err
	}
	if o.elsewhere {
		out.Went = "here"
		return out, nil
	}
	if node != nil {
		// Before the claim, and before another computer is told to stop.
		if _, err := mayContinue(ctx, id, nil, o.parent, say); err != nil {
			return out, err
		}
		// The checks may have written the ticket themselves, so its blob says nothing.
		t, blob, err := ticketOnRef(id)
		if err != nil {
			return out, err
		}
		if t != nil {
			err := remote.ErrLost
			if remote.StandID(t) == stand {
				err = claimWorker(id, blob, peers[0])
			}
			switch {
			case errors.Is(err, remote.ErrLost):
				return out, fail(ExitValidation, "changed", "%s was changed just now, maybe because its worker goes on elsewhere; nothing was started. Look at it and run this again", out.Ticket)
			case err != nil && (to != nil || !errors.Is(err, gitref.ErrOffline)):
				return out, err
			}
			if err := bringUp(id); err != nil {
				return out, err
			}
		}
		if to != nil {
			stopThere(node, *to, id, claim, say)
		}
	}
	missing := ""
	if to != nil {
		if there := branchThere(id); strings.HasPrefix(there, "but ") {
			missing = " - " + there
		}
	}
	out.Went, out.Text, err = continueHere(ctx, id, nil, o.parent, say)
	if err == nil {
		out.Text += missing
	}
	return out, err
}

// stopThere tells a computer that lost the ticket to stop its worker. That one, and a
// continue that waits there, go as soon as it hears of it.
func stopThere(node *remote.Node, p remote.Peer, id, claim string, say io.Writer) {
	if _, err := node.Send(p, remote.Command{Op: remote.Stop, Ticket: id, Claim: claim}); err != nil {
		fmt.Fprintf(say, "jaira: %s could not be told to stop its worker of %s: %v\n", p.Called(), ticket.Handle(id), err)
	}
}

// withAnAgent refuses a ticket no worker may go on with: one that is with a person, or
// finished.
func withAnAgent(id string) error {
	s, err := openStore()
	if err != nil {
		return err
	}
	t, err := s.Load(id)
	if err != nil {
		return err
	}
	lanes, err := boardLanes(s, t.Board)
	if err != nil {
		return err
	}
	if l, ok := lanes.Get(t.Status); ok && (l.Terminal || personsLane(l)) {
		return fail(ExitValidation, "with_a_person", "%s is in %s, where no worker goes on: move it back first", ticket.Handle(id), t.Status)
	}
	return nil
}

// clone is another clone on this computer, with its records of one ticket's agents.
type clone struct {
	dir  string
	recs []worker.Record
	// unsure: whether it is one of this board cannot be told, a remote is missing.
	unsure bool
}

// boardAt names the board of the clone at dir, "" where it has no remote.
func boardAt(dir string) string {
	return (&gitref.Repo{Dir: dir, Remote: settings.Load().RemoteFor(dir)}).Board()
}

// otherClones are those of this board that have such records. A ticket names the
// computer, and each clone knows only the workers it started itself. A fork or a mirror
// has the same tickets and is another board.
func otherClones(handle string) ([]clone, error) {
	workers := settings.WorkersDir()
	if workers == "" {
		return nil, nil // no home directory: nothing is written down, see below
	}
	// spawn.sh writes every repository it starts something in down there.
	b, err := os.ReadFile(filepath.Join(workers, "repos"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	here, err := gitCommonDir(g.dir)
	if err != nil {
		return nil, err
	}
	var out []clone
	board := boardAt(g.dir)
	for _, dir := range strings.Split(string(b), "\n") {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		common, err := gitCommonDir(dir)
		if err != nil || sameDir(common, here) {
			continue // deleted since, or this one
		}
		recs, err := worker.Records(common)
		if err != nil {
			return nil, err
		}
		recs = slices.DeleteFunc(recs, func(r worker.Record) bool { return r.Handle() != handle })
		if len(recs) == 0 {
			continue
		}
		theirs := boardAt(dir)
		if unsure := board == "" || theirs == ""; unsure || theirs == board {
			out = append(out, clone{dir, recs, unsure})
		}
	}
	return out, nil
}

// noOtherClone refuses a ticket whose worker runs in another clone on this computer.
func noOtherClone(ctx context.Context, handle string) error {
	clones, err := otherClones(handle)
	if err != nil || len(clones) == 0 {
		return err
	}
	return withScripts(func(dir worker.Scripts) error {
		for _, c := range clones {
			recs := slices.DeleteFunc(c.recs, func(r worker.Record) bool { return !slices.Contains(carriers, r.Lane) })
			for i, l := range lookAll(ctx, dir, recs) {
				switch {
				case l.err != nil:
					return fail(ExitValidation, "no_answer", "%s in %s: %v\nso whether a worker of %s runs in that clone cannot be told", recs[i].Pane, c.dir, l.err, handle)
				case found{recs[i], l}.runs() && c.unsure:
					return fail(ExitValidation, "other_clone", "%s has a worker in %s, and whether that is a clone of this board cannot be told, a remote is missing: go on or stop it there", handle, c.dir)
				case found{recs[i], l}.runs():
					return fail(ExitValidation, "other_clone", "%s has a worker in another clone on this computer, %s: go on or stop it there", handle, c.dir)
				}
			}
		}
		return nil
	})
}

func sameDir(a, b string) bool {
	x, err := os.Stat(a)
	if err != nil {
		return false
	}
	y, err := os.Stat(b)
	return err == nil && os.SameFile(x, y)
}

// runsHere says whether a worker of the ticket runs on this computer.
func runsHere(ctx context.Context, handle string) (runs bool, err error) {
	recs, err := workerRecords(g.dir)
	if err != nil || carrierIn(recs, handle) == nil {
		return false, err
	}
	err = withScripts(func(dir worker.Scripts) error {
		had, err := findWorkers(ctx, dir, handle, carriers...)
		runs = slices.ContainsFunc(had, found.runs)
		return err
	})
	return runs, err
}

// askToContinue sends the ticket to the computer that works it and waits until it has
// taken it.
func askToContinue(ctx context.Context, node *remote.Node, to remote.Peer, id string, out continued, say io.Writer) (continued, error) {
	out.On = to.Called()
	t, _, err := ticketOnRef(id)
	if err != nil {
		return out, err
	}
	if t == nil {
		return out, fail(ExitValidation, "not_on_ref", "%s is not on its ref, so %s cannot see it: jaira fetch sends it", out.Ticket, out.On)
	}
	s, err := openStore()
	if err != nil {
		return out, err
	}
	if own, err := s.Load(id); err == nil && own.Status != t.Status && !own.BehindRef {
		return out, fail(ExitValidation, "not_sent", "%s is in %s here and in %s on its ref, which is what %s would read. Run 'jaira fetch' and this again", out.Ticket, own.Status, t.Status, out.On)
	}
	sent, err := node.Send(to, remote.Command{Op: remote.Continue, Ticket: id, Stand: remote.StandID(t)})
	switch {
	case errors.Is(err, gitref.ErrOffline):
		return out, fail(ExitError, "offline", "%v - %s was not told; run it again once the remote is reachable", err, out.On)
	case err != nil:
		return out, fail(ExitError, "error", "%v - %s was not told", err, out.On)
	}
	fmt.Fprintf(say, "jaira: asked %s to go on with %s, waiting up to %d seconds for its answer\n", out.On, out.Ticket, int(continueWait.Seconds()))
	// Taken says that somebody is there; whether the worker goes on comes after it.
	e, err := awaitReply(ctx, node, sent, continueWait, func(k remote.Kind) bool { return k != remote.Taken })
	here := fmt.Sprintf("'jaira worker continue %s --here' goes on on this computer instead, %s", out.Ticket, branchThere(id))
	switch {
	case err != nil:
		return out, err
	case e == nil:
		out.Went = "silent"
		out.Text = fmt.Sprintf("%s does not answer: it is off, or 'jaira worker listen' does not run there. It goes on with %s by itself if it is back within the hour. %s", out.On, out.Ticket, here)
		return out, nil
	case e.Event.Kind == remote.Continued:
		out.Text = "its worker goes on on " + out.On
		if e.Event.Text != "" {
			out.Text += ": " + e.Event.Text
		}
	case e.Event.Kind == remote.Taken, e.Event.Kind == remote.Waiting:
		out.Text = out.On + " has taken it: " + e.Event.String() + ". What becomes of it comes into 'jaira inbox'"
	default:
		_ = bringUp(id) // it may have taken the ticket before it failed
		return out, fail(ExitValidation, "refused", "%s: %s. %s", out.On, e.Event, here)
	}
	out.Went = "there"
	return out, bringUp(id)
}

// branchThere says what a worker here would start from.
func branchThere(id string) string {
	branch := workerBranch(id)
	if tip, err := refs.Repo.RemoteBranch(codeRemote(), branch); err != nil || tip == "" {
		return "but " + branch + " was not pushed, so what was done there is not here"
	}
	return "with " + branch + " as it was pushed last"
}

// awaitReply waits for what the other computer answers to the command with this ID, up
// to the first answer that is the last one, and returns the newest that came in time.
func awaitReply(ctx context.Context, node *remote.Node, id string, within time.Duration, isLast func(remote.Kind) bool) (got *remote.Got, err error) {
	for deadline := time.Now().Add(within); time.Now().Before(deadline); {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(min(3*time.Second, within)):
		}
		if refs.Repo.Fetch() != nil {
			continue
		}
		in, err := node.Read()
		if err != nil {
			return nil, err
		}
		for i, e := range in.Events {
			if e.Event.For != id {
				continue
			}
			got = &in.Events[i]
			if err := inbox.Ack(node.Box.Dir, "worker:"+e.ID); err != nil {
				return nil, err
			}
			if isLast(e.Event.Kind) {
				return got, nil
			}
		}
	}
	return got, nil
}

// leftAlone says that a worker started with --no-worktree in the main checkout is neither
// told nor ended: others work in that folder, and no new worker could take its branch over.
func leftAlone(r worker.Record) string {
	return fmt.Sprintf("its worker %s was started with --no-worktree in %s, so it is left alone: go on or stop it there", r.Pane, r.Worktree)
}

// inMainCheckout says so also of a record from before shared= was written.
func inMainCheckout(r worker.Record) bool {
	if r.Shared {
		return true
	}
	// Only a linked worktree has one, that of a bare repository too.
	_, err := os.Stat(filepath.Join(gitwt.Dir(r.Worktree), "commondir"))
	return err != nil
}

// ranElsewhere is since when the ticket was last worked on another computer, as this
// clone saw it, zero for never: the ticket names only the computer of now. What it names
// is written down here, before a claim replaces it.
func ranElsewhere(id string) (time.Time, error) {
	common, err := gitCommonDir(g.dir)
	if err != nil {
		return time.Time{}, err
	}
	file := filepath.Join(common, "jaira", "elsewhere", ticket.Handle(id))
	var known time.Time
	switch b, err := os.ReadFile(file); {
	case err == nil:
		if known, err = time.Parse(time.RFC3339, strings.TrimSpace(string(b))); err != nil {
			return known, fmt.Errorf("%s: %w", file, err)
		}
	case !errors.Is(err, fs.ErrNotExist):
		return known, err
	}
	node, peers, err := myComputers()
	if err != nil || node == nil {
		return known, err
	}
	t, _, err := ticketOnRef(id)
	if err != nil || t == nil {
		return known, err
	}
	on, since := workerOn(t)
	if on == "" || on == peers[0].ID || !since.After(known) {
		return known, nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return since, err
	}
	tmp := fmt.Sprintf("%s.%d", file, os.Getpid())
	if err := os.WriteFile(tmp, []byte(since.UTC().Format(time.RFC3339)+"\n"), 0o644); err != nil {
		return since, err
	}
	return since, os.Rename(tmp, file)
}

// startAnew is the way on for a ticket whose last work cannot be found from here. What was
// pushed and is not here is fetched first: a start takes the branch as it is here.
func startAnew(id string) string {
	handle, branch := ticket.Handle(id), workerBranch(id)
	// While another computer holds the ticket a start here is refused, and nothing this
	// computer can do changes what rests on its own record: go on there.
	if node, peers, err := myComputers(); err == nil {
		if p, err := workedElsewhere(node, peers, id); err == nil && p != nil {
			return fmt.Sprintf("have it go on there with 'jaira worker continue %s'", handle)
		}
	}
	fetch := ""
	if refs.Usable() == nil {
		at, err := refs.Repo.RemoteBranch(codeRemote(), branch)
		if err != nil {
			return fmt.Sprintf("once %s is reachable, fetch %s from it and run 'jaira worker start %s'", codeRemote(), branch, handle)
		}
		if at != "" && !isAncestor(at, "refs/heads/"+branch) {
			fetch = fmt.Sprintf("'git fetch %s %s:%s', then ", codeRemote(), branch, branch)
		}
	}
	return fmt.Sprintf("start a new one with %s'jaira worker start %s', and --branch <branch> if its work is not on %s", fetch, handle, branch)
}

// goOn is how a ticket goes on here: over ssh, by telling the worker tell, or with a new
// one after those in stop are ended.
type goOn struct {
	ssh  bool
	how  string // set when nothing is left to do or tell says it
	tell *found
	stop []found
	t    *ticket.Ticket
	mine func(who string) bool // whether a note's author is this person
	o    startOpts
	// before is the record of the worker the new one takes over from.
	before *worker.Record
}

// start starts the new worker; with check it only says whether that would be refused.
func (p goOn) start(ctx context.Context, check bool, say io.Writer) (string, error) {
	o := p.o
	o.check = check
	if o.parent == "ticket" {
		return spawnRemote(ctx, p.t, o)
	}
	if o.parent == "" {
		o.parent = notedParent(p.t, p.mine)
	}
	o.starter, o.lane, o.claimed = cmp.Or(os.Getenv("JAIRA_STARTER"), "auto"), "worker", true
	rec, err := startWorker(ctx, p.t, o, say, carriers...)
	return rec.Starter() + " " + rec.Pane, err
}

// mayContinue holds every reason not to have a ticket go on here, and is asked before the
// ticket is claimed and before any worker is told or ended, here or elsewhere. It brings
// the ticket and its branch up to date and changes nothing else. tip is as for
// continueHere.
//
// It never guesses where the work is: the folder is the one of the last worker here, and
// where a later one ran on another computer, the ticket's own branch as it was pushed.
func mayContinue(ctx context.Context, id string, tip *string, parent string, say io.Writer) (p goOn, err error) {
	handle := ticket.Handle(id)
	common, err := gitCommonDir(g.dir)
	if err != nil {
		return p, err
	}
	if startedOverSSH(common, handle) {
		return goOn{ssh: true}, nil
	}
	recs, err := workerRecords(g.dir)
	if err != nil {
		return p, err
	}
	elsewhere, err := ranElsewhere(id)
	if err != nil {
		return p, err
	}
	old := func(r worker.Record) bool { return r.Since.Before(elsewhere) }
	last := carrierIn(recs, handle)
	p.before = last
	outdated := last != nil && old(*last)
	switch {
	case last == nil:
	case outdated:
		last = nil
	case gitwt.Top(last.Worktree) != last.Worktree:
		// Which branch it was on nobody wrote down.
		return p, fail(ExitValidation, "worktree_gone", "the worktree of its last worker, %s, is gone: %s", last.Worktree, "'git worktree prune', then "+startAnew(id))
	}

	var had []found
	err = withScripts(func(dir worker.Scripts) error {
		if had, err = currentWorkers(ctx, dir, handle, carriers...); err != nil {
			return err
		}
		for _, f := range had {
			if f.err != nil {
				return fmt.Errorf("whether %s still runs cannot be told, so nothing was started: %w", f.rec.Pane, f.err)
			}
			if f.rec.Shared {
				return fail(ExitValidation, "shared_folder", "%s", leftAlone(f.rec))
			}
		}
		if last != nil && inMainCheckout(*last) {
			return fail(ExitValidation, "shared_folder", "its last worker %s was started with --no-worktree in %s, which may be on any branch by now: check out another branch there if it is on %s, then %s", last.Pane, last.Worktree, workerBranch(id), startAnew(id))
		}
		for _, f := range had {
			switch {
			case f.agent == worker.Blocked:
				return fail(ExitValidation, "at_dialog", "its worker %s waits at a dialog, which only a person answers on that computer; nothing was started", f.rec.Pane)
			case f.agent == worker.Starting:
				p.how = f.rec.Pane + " is starting and reads the ticket"
				return nil
			case f.agent == worker.Working && (f.rec.Herdr == worker.ClaudeBG || old(f.rec)):
				return fail(ExitValidation, "at_work", "its worker %s is at work and cannot be told anything; nothing was started. Run this again once its turn is over", f.rec.Pane)
			case old(f.rec): // it knows nothing of the work done elsewhere since
			case f.agent == worker.Working, f.runs() && f.rec.Herdr != worker.ClaudeBG && (dir.Warm(ctx, f.rec) || dir.Busy(ctx, f.rec.Worktree) != ""):
				p.tell, p.how = &f, "the worker that carried it, "+f.rec.Pane
				return nil
			}
		}
		p.stop = had
		return nil
	})
	if err != nil {
		return p, err
	}
	if last != nil && refs.Usable() == nil {
		// What it goes on from is the ticket as it is now.
		if err := inWorktree(ctx, *last, "pull", id); err != nil {
			return p, err
		}
	}
	if p.how != "" {
		return p, nil
	}
	if last != nil {
		if err := noRestartOfAGroup(ctx, *last); err != nil {
			return p, err
		}
	}

	s, err := openStore()
	if err != nil {
		return p, err
	}
	if why := lowDisk(); why != "" {
		return p, fmt.Errorf("%w: %s", remote.ErrFull, why)
	}
	p.o = startOpts{branch: workerBranch(id), parent: parent}
	noBranch := false
	if last != nil {
		p.o.folder = last.Worktree // the ticket's own, whatever its name and what is checked out there
		b, err := exec.CommandContext(ctx, "git", "-C", last.Worktree, "symbolic-ref", "--short", "-q", "HEAD").Output()
		var code *exec.ExitError
		switch {
		case err == nil:
			p.o.branch = strings.TrimSpace(string(b))
		case errors.As(err, &code) && code.ExitCode() == 1:
			noBranch = true // a rebase that stopped: it goes on from there
		default:
			return p, fmt.Errorf("which branch %s is on cannot be told: %w", last.Worktree, err)
		}
	}
	switch {
	case noBranch: // nothing on the remote to bring together with it
	case refs.Usable() == nil:
		if tip == nil || p.o.branch != workerBranch(id) {
			at, err := refs.Repo.RemoteBranch(codeRemote(), p.o.branch)
			if err != nil {
				return p, err
			}
			tip = &at
		}
		if outdated && *tip == "" && refs.Repo.Rev("refs/heads/"+p.o.branch) == "" {
			return p, fail(ExitValidation, "no_branch", "%s ran here and on another computer, and there is no %s, here or on %s, so which branch its work is on cannot be told: push it there, or %s", handle, p.o.branch, codeRemote(), startAnew(id))
		}
		if err := takeBranch(p.o.branch, *tip); err != nil {
			return p, err
		}
	case refs.Repo.Rev("refs/heads/"+p.o.branch) == "":
		p.o.branch = "" // no remote to take it from: spawn.sh makes it
	}
	p.mine = coreidentity.Matcher(g.dir)
	if p.t, err = s.Load(id); err != nil {
		return p, err
	}
	if _, err := p.start(ctx, true, say); err != nil {
		if len(p.stop) > 0 {
			err = fmt.Errorf("a new worker could not start, so its old one %s stays: %w", p.stop[0].rec.Pane, err)
		}
		return p, err
	}
	return p, nil
}

// continueHere has the ticket's worker on this computer go on: the one that runs, while
// going on with it is cheaper than a new one that reads everything again, else a new one
// on its branch. tip is the branch on the remote, nil to ask for it. For one steered
// from another computer parent is "ticket".
func continueHere(ctx context.Context, id string, tip *string, parent string, say io.Writer) (went, how string, err error) {
	handle := ticket.Handle(id)
	p, err := mayContinue(ctx, id, tip, parent, say)
	if err != nil {
		return "", "", err
	}
	if p.ssh {
		how, err := continueOverSSH(ctx, handle)
		who, where, _ := strings.Cut(how, " ")
		if went = "new"; who == "old" {
			went = "same"
		}
		return went, "its worker on another machine, " + where, err
	}
	err = withScripts(func(dir worker.Scripts) error {
		if p.tell != nil {
			// Never a word of the ticket: should claude end at this moment, a shell
			// reads the line.
			if err := dir.Type(ctx, p.tell.rec, "continue "+handle+": read the ticket on the board again, it was given back - the newest notes say why - and go on in the lane it is in"); err != nil {
				return fmt.Errorf("its worker %s could not be told, and no other was started: %w", p.tell.rec.Pane, err)
			}
			// Told to go on: a 'halt:' on the ticket is over.
			if p.t != nil && isHalted(p.t) {
				if err := inWorktree(ctx, p.tell.rec, "note", "--", handle, "resume: told to go on"); err != nil {
					fmt.Fprintf(say, "jaira: the 'halt:' on %s was not lifted (%v): jaira note %s \"resume: ...\"\n", handle, err, handle)
				}
			}
		}
		for _, f := range p.stop {
			if err := dir.Stop(ctx, f.rec, f.tab); err != nil {
				return fmt.Errorf("its old worker %s could not be ended, so no new one was started: %w", f.rec.Pane, err)
			}
		}
		return nil
	})
	if err != nil {
		return "", "", err
	}
	if p.how != "" {
		return "same", p.how, nil
	}
	how, err = p.start(ctx, false, say)
	if err == nil {
		// The worker runs: a note that fails is said, not an error of the start.
		var nerr error
		if p.before == nil {
			var s *ticket.Store
			if s, nerr = openStore(); nerr == nil {
				nerr = nameOthers(s, p.t, say)
			}
		}
		if nerr != nil {
			fmt.Fprintf(say, "jaira: the other tickets of the worker before were not noted: %v\n", nerr)
		}
	}
	return "new", how, err
}

// notedParent is the session the ticket's worker reported to so far, "" when that one is
// gone. Whoever gives a ticket back may be a session that ends right after it. Only a
// note written under this person counts: anybody on the board writes notes, and the
// address is where the worker's questions go.
func notedParent(t *ticket.Ticket, mine func(who string) bool) string {
	parent := ""
	for _, n := range ticket.Notes(t.Body) {
		if !mine(n.Author) {
			continue
		}
		if rest, ok := strings.CutPrefix(strings.TrimSpace(n.Text), "parent session:"); ok {
			if f := strings.Fields(strings.ReplaceAll(rest, "`", "")); len(f) > 0 {
				parent = f[0]
			}
		}
	}
	sock, ok := strings.CutPrefix(parent, "uds:")
	if !ok {
		return ""
	}
	conn, err := net.DialTimeout("unix", sock, time.Second) // one that was killed leaves its file
	if err != nil {
		return ""
	}
	_ = conn.Close()
	return parent
}

// continueOverSSH hands a ticket that 'spawn.sh --on' started on another machine to the
// script that reaches it.
func continueOverSSH(ctx context.Context, handle string) (how string, err error) {
	root, err := herePath()
	if err != nil {
		return "", err
	}
	err = withScripts(func(dir worker.Scripts) error {
		var said strings.Builder
		c := exec.CommandContext(ctx, "bash", filepath.Join(string(dir), "server.sh"), "tell", "--root", filepath.ToSlash(cmp.Or(gitwt.MainCheckout(root), root)), "--start", handle,
			"continue "+handle+": it was given back - read the ticket on the board again and go on in the lane it is in")
		c.Stderr = &said
		out, err := c.Output()
		if err != nil {
			return errors.New(cmp.Or(lastLine(said.String()), err.Error()))
		}
		how = lastLine(string(out))
		return nil
	})
	return how, err
}

func startedOverSSH(common, handle string) bool {
	_, err := os.Stat(filepath.Join(common, "jaira", "server", handle))
	return err == nil
}

// goOnFromBoard is tui.Model.GoOn: a process of its own, since the board goes on
// reading and fetching meanwhile.
func goOnFromBoard(root, id string) string {
	exe, err := os.Executable()
	if err != nil {
		return err.Error()
	}
	var said strings.Builder
	c := exec.Command(exe, "-C", root, "worker", "continue", id, "--given-back")
	c.Stderr = &said
	out, err := c.Output()
	if err != nil {
		return cmp.Or(lastLine(said.String()), err.Error())
	}
	return strings.TrimSpace(string(out))
}

// silentErr is a computer that did not answer.
func (c continued) silentErr() error {
	if c.Went != "silent" {
		return nil
	}
	return fail(ExitError, "no_answer", "%s", c.Text)
}

func newWorkerContinueCmd() *cobra.Command {
	var o continueOpts
	cmd := &cobra.Command{
		Use:   "continue <id>",
		Short: "Have the worker of a ticket go on after it was given back, wherever it runs",
		Long: `Has the worker of a ticket go on, on whichever computer of yours it runs. While
that worker runs and its context is warm it is told to read the ticket again;
else a new one starts on the same branch. Never two: the ticket names the
computer that works it, in the field worker-on.

Giving a ticket back - in the cockpit, on the page of 'jaira web', or with 'jaira
move' out of a lane a person owns - does this by itself.

Another computer gets nothing but the ticket's id and where it stands. The
reason belongs onto the ticket: jaira note. It fetches the ticket and does nothing
when that was moved since. One that does not answer within two minutes is off,
or 'jaira worker listen' does not run there: exit 1, and --here goes on on this
computer, with the branch as it was pushed. The old worker there is stopped as
soon as that computer hears of it.

--json prints ticket, on (empty: this computer), went (same or new worker here,
there, silent) and text.`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if o.here && (o.on != "" || o.elsewhere) || o.on != "" && o.elsewhere {
				return fail(ExitUsage, "usage", "--on, --here and --elsewhere exclude each other")
			}
			s, err := openStore()
			if err != nil {
				return err
			}
			t, err := s.Load(args[0])
			if err != nil {
				return err
			}
			if o.givenBack {
				if got := continueAfterMove(cmd.Context(), t.ID, true, io.Discard); got != nil && (got.Went == "failed" || got.Went == "silent") {
					fmt.Fprintln(cmd.OutOrStdout(), got.Text)
				}
				return nil
			}
			got, err := continueWorker(cmd.Context(), t.ID, o, cmd.ErrOrStderr())
			var code spawnExit
			if errors.As(err, &code) {
				return commandExit(max(1, int(code)))
			}
			if err != nil {
				return err
			}
			if g.jsonOut {
				return errors.Join(emit(cmd.OutOrStdout(), got), got.silentErr())
			}
			if err := got.silentErr(); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s goes on: %s\n", got.Ticket, cmp.Or(got.Text, "no other computer works it"))
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&o.on, "on", "", "another computer of yours, instead of the one that works it")
	f.BoolVar(&o.here, "here", false, "go on on this computer, though another one works it")
	f.StringVar(&o.parent, "parent", "", "the session a new worker here reports to (default: the one its ticket names while that runs, else this one)")
	f.BoolVar(&o.elsewhere, "elsewhere", false, "only if another computer works it; for the cockpit")
	_ = f.MarkHidden("elsewhere")
	f.BoolVar(&o.givenBack, "given-back", false, "only if jaira knows a worker of it, and print only what went wrong; for the board")
	_ = f.MarkHidden("given-back")
	return cmd
}

// continueAfterMove has the worker of a ticket that was given back go on. Only where
// jaira knows of one: who works without workers gets none unasked. nil when there was
// nothing to do; a failure is said, the move stands.
func continueAfterMove(ctx context.Context, id string, byPerson bool, stderr io.Writer) *continued {
	handle := ticket.Handle(id)
	common, err := gitCommonDir(g.dir)
	if err != nil {
		return nil
	}
	known := startedOverSSH(common, handle)
	recs, _ := workerRecords(g.dir)
	here, _ := herePath() // "." without -C
	for _, r := range recs {
		if r.Handle() != handle || !slices.Contains(carriers, r.Lane) {
			continue
		}
		// In a folder others share it may be any of them: said below.
		if !byPerson && !atATerminal() && !r.Shared && r.Worktree != "" && sameDir(gitwt.Top(here), r.Worktree) {
			return nil // the worker itself moves its ticket on
		}
		known = true
	}
	got := continued{Ticket: handle}
	if !known {
		// In another clone on this computer: refused below, which names the clone.
		var clones []clone
		clones, err = otherClones(handle)
		known = err != nil || slices.ContainsFunc(clones, func(c clone) bool {
			return !c.unsure && slices.ContainsFunc(c.recs, func(r worker.Record) bool { return slices.Contains(carriers, r.Lane) })
		})
	}
	if !known {
		node, peers, cannot := myComputers()
		p, cannotTell := workedElsewhere(node, peers, id)
		if err = errors.Join(cannot, cannotTell); err == nil && p == nil {
			return nil
		}
	}
	if err == nil {
		got, err = continueWorker(ctx, id, continueOpts{}, stderr)
	}
	if err == nil {
		err = got.silentErr()
	}
	if err != nil {
		if got.Went == "" {
			got.Went = "failed"
		}
		got.Text = err.Error()
		fmt.Fprintf(stderr, "jaira: %s is moved, but no worker goes on with it: %s\n", handle, got.Text)
		return &got
	}
	fmt.Fprintf(stderr, "jaira: %s goes on: %s\n", handle, got.Text)
	return &got
}
