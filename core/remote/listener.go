package remote

import (
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Look is how a ticket's worker is doing.
type Look struct {
	// Off says the ticket is on the board no more.
	Off            bool
	Lane, Question string
	// Over says the ticket is with a person or finished.
	Over bool
	// Gone says no worker runs, Dialog that it stands at one, Working that it is at
	// work.
	Gone, Dialog, Working bool
	// Agentic says the ticket is in a lane an agent works, Waits that its newest note
	// says what the worker waits for.
	Agentic, Waits bool
}

// State is where a ticket stands, asked of the remote now.
type State struct {
	Blob  string // of the ticket on its ref, "" when it is on none
	Tip   string // of its branch on the remote, "" for none
	Stand string // its StandID
	// Branch is the ticket's branch and Claim the ClaimID of the ticket.
	Branch, Claim string
}

// Host carries commands out on this computer.
type Host interface {
	State(ctx context.Context, id string) (State, error)
	// Claim writes onto the ticket that this computer works it from now on, if it is
	// still at blob on the remote, and returns the state after that. ErrLost means it is
	// not, and nothing was written: of two computers one gets it. Another error with a
	// Blob in the State came after the ticket was written: it is this computer's.
	Claim(ctx context.Context, id, blob string) (State, error)
	// Lost says whether the ticket was claimed by another computer after its worker here
	// was started.
	Lost(ctx context.Context, id string) bool
	// Claimed is the ClaimID of the ticket and since when, "" where it does not name
	// this computer.
	Claimed(ctx context.Context, id string) (claim string, since time.Time)
	// Start starts the ticket's worker at that tip. An error wrapping ErrFull means
	// there is no room and nothing was made.
	Start(ctx context.Context, id, tip string) (where string, err error)
	// MayContinue is the error Continue would refuse with, asked before Claim. It ends
	// and starts nothing.
	MayContinue(ctx context.Context, id, tip string) error
	// Continue has the ticket's worker go on, the one that runs or a new one on its
	// branch, and says which. ErrFull as for Start.
	Continue(ctx context.Context, id, tip string) (how string, err error)
	// Stop ends every agent of the ticket. ErrNoWorker means there was none.
	Stop(ctx context.Context, id string) error
	// Answer hands an answer to the worker that asked the question with this ID, while
	// the ticket names no other computer.
	Answer(ctx context.Context, id, question, text string) error
	// Status is a line about all workers.
	Status(ctx context.Context) (string, error)
	// Look says how the workers of these tickets do, where one it leaves out has no
	// news, and lists all workers here, the newest first.
	Look(ctx context.Context, ids []string) (map[string]Look, []Worker, error)
}

// ErrFull means this computer has no room for another worker now.
var ErrFull = errors.New("no room")

// ErrLost means somebody wrote the ticket in between.
var ErrLost = errors.New("the ticket was changed just now")

// NotMine is why a Continue did nothing about a worker the listener cannot look at: it
// runs in another clone on this computer.
type NotMine struct{ Err error }

func (e NotMine) Error() string { return e.Err.Error() }
func (e NotMine) Unwrap() error { return e.Err }

// ErrNoWorker means no worker of the ticket runs here.
var ErrNoWorker = errors.New("no worker of it that jaira started runs here")

const (
	// seenFile lies in the user's directory, so that a command taken in one clone of
	// this computer is not taken in another.
	seenFile = inbox.PrivateDir + "/remote-seen.json"
	// maxSeen bounds the remembered commands: far more than the refs of a person's
	// computers hold. No clock decides what is forgotten, since one that was wrong for a
	// while would let an old command through.
	maxSeen = 20000
	// maxOut bounds the events kept while the remote is away.
	maxOut = 500
	// StillAfter is how long a worker may stand still in an agent's lane before that is
	// told, and WaitsAfter where the ticket says what it waits for.
	StillAfter = 5 * time.Minute
	WaitsAfter = 20 * time.Minute
)

type job struct {
	ID   string    `json:"id"`
	From string    `json:"from"`
	At   time.Time `json:"at"`
	Cmd  Command   `json:"command"`
	// Bad is Got.Bad.
	Bad string `json:"bad,omitempty"`
	// Taken: its ID is in seenFile. Begun: it is being carried out. Told: the sender
	// knows that it waits. Claimed: the ticket names this computer, and Cmd the state
	// after that.
	Taken   bool `json:"taken,omitempty"`
	Begun   bool `json:"begun,omitempty"`
	Told    bool `json:"told,omitempty"`
	Claimed bool `json:"claimed,omitempty"`
	// Tip is the branch on the remote as this computer first saw it pushed.
	Tip string `json:"tip,omitempty"`
}

// made is a claim a command made on a ticket, and who sent the command when.
type made struct {
	From  string    `json:"from"`
	At    time.Time `json:"at"`
	Claim string    `json:"claim"`
}

// track is a ticket whose news somebody gets, and what they were told last.
type track struct {
	To       string `json:"to"`
	Lane     string `json:"lane"`
	Question string `json:"question,omitempty"`
	Dialog   bool   `json:"dialog,omitempty"`
	Over     bool   `json:"over,omitempty"`
	// Idle is since when the worker stands still, and Still that this was told.
	Idle  time.Time `json:"idle,omitzero"`
	Still bool      `json:"still,omitempty"`
}

type outgoing struct {
	To    string `json:"to"`
	Event Event  `json:"event"`
}

// claim is the StandID a Continue was for, and the one the ticket has since. The same
// command sent once more, before its sender saw that, is for the first.
type claim struct {
	Was string `json:"was"`
	Is  string `json:"is"`
	// Where is the worker that went on for it, "" while none has.
	Where string `json:"where,omitempty"`
}

type listenState struct {
	// Clone is the Box.Dir of the clone it is about: its workers are there.
	Clone  string            `json:"clone"`
	Jobs   []job             `json:"jobs"`
	Tracks map[string]*track `json:"tracks"`
	Out    []outgoing        `json:"out"`
	// Shown is what each computer was told last about all workers here.
	Shown map[string]shown `json:"shown,omitempty"`
	// Claims is, by ticket, the last Continue that made it this computer's.
	Claims map[string]claim `json:"claims,omitempty"`
	// Made is, by ticket, the command whose claim made it this computer's last.
	Made map[string]made `json:"made,omitempty"`
}

// Listener carries out what allowed computers ask of this one. One at a time runs in a
// clone; the caller sees to that.
type Listener struct {
	*Node
	Host Host
	// Name is what this computer calls itself.
	Name string
	// Log is told what happened, a line each.
	Log func(string)

	st      listenState
	greeted map[string]bool
	peers   map[string]Peer
	// here are all workers as the last look found them, nil when it failed.
	here []Worker
}

func (l *Listener) log(format string, a ...any) {
	if l.Log != nil {
		l.Log(fmt.Sprintf(format, a...))
	}
}

// ListenFile is where the listener for this repository keeps its queue and what it
// follows: one for all clones on this computer, as the refs are.
func (n *Node) ListenFile() string {
	sum := sha256.Sum256([]byte(n.Box.Repo.Board()))
	return filepath.Join(n.Box.Home, inbox.PrivateDir, fmt.Sprintf("remote-listen-%x.json", sum[:6]))
}

func (l *Listener) path() string { return l.ListenFile() }
func (l *Listener) save() error  { return save(l.path(), l.st) }

// Open reads what an earlier listener left behind. A command it was in the middle of
// is not carried out again: its sender is told.
func (l *Listener) Open() error {
	l.st, l.greeted = listenState{}, map[string]bool{}
	if err := load(l.path(), &l.st); err != nil {
		return err
	}
	if l.st.Tracks == nil {
		l.st.Tracks = map[string]*track{}
	}
	if l.st.Shown == nil {
		l.st.Shown = map[string]shown{}
	}
	jobs := l.st.Jobs
	l.st.Jobs = nil
	if was := l.st.Clone; was != "" && was != l.Box.Dir {
		// What waits was checked against that clone, and the workers are in it.
		for _, j := range jobs {
			if _, err := l.take(j); err != nil {
				return err
			}
			text := "it waited, and jaira worker listen runs in another clone on that computer now. Send '" + string(j.Cmd.Op) + "' again if it is still wanted"
			if j.Begun {
				text = "jaira worker listen ended while it carried out '" + string(j.Cmd.Op) + "', and runs in another clone on that computer now. Look in the old clone there first ('jaira worker'): a worker may run in it"
			}
			l.reply(j, Interrupted, text)
		}
		for _, id := range slices.Sorted(maps.Keys(l.st.Tracks)) {
			l.tell(l.st.Tracks[id].To, Event{Kind: Interrupted, Ticket: id, Text: "jaira worker listen runs in another clone on that computer now, so there is no more news of its worker, which stays in the old one"})
		}
		jobs = nil
		clear(l.st.Tracks)
	}
	l.st.Clone = l.Box.Dir
	for _, j := range jobs {
		if !j.Begun {
			l.st.Jobs = append(l.st.Jobs, j)
			continue
		}
		l.reply(j, Interrupted, "jaira worker listen ended while it carried out '"+string(j.Cmd.Op)+"'. Ask for the status, then send it again if it is needed")
		if j.Cmd.Op.starts() {
			l.follow(j)
		}
	}
	return l.save()
}

func (l *Listener) tell(to string, e Event) {
	e.Host = l.Name
	e.Text = inbox.Clean(cut(e.Text, MaxText)) // a line too long to seal would hold up all behind it
	l.st.Out = append(l.st.Out, outgoing{to, e})
	l.st.Out = l.st.Out[max(0, len(l.st.Out)-maxOut):]
	if e.Kind != Hello {
		l.log("%s %s", ticket.Handle(e.Ticket), e)
	}
}

func (l *Listener) reply(j job, kind Kind, text string) {
	l.tell(j.From, Event{Kind: kind, Ticket: j.Cmd.Ticket, Text: text, For: j.ID})
}

func (l *Listener) follow(j job) {
	l.st.Tracks[j.Cmd.Ticket] = &track{To: j.From}
}

// seen is every command taken on this computer, in any clone, with the time its sender
// wrote on it.
func (n *Node) seen() (map[string]time.Time, error) {
	seen := map[string]time.Time{}
	return seen, load(filepath.Join(n.Box.Home, seenFile), &seen)
}

// take marks a command as taken, and says whether it was not before.
func (l *Listener) take(j job) (ok bool, err error) {
	seen := map[string]time.Time{}
	err = change(filepath.Join(l.Box.Home, seenFile), &seen, func() {
		_, had := seen[j.ID]
		ok = !had
		seen[j.ID] = j.At
		if len(seen) > maxSeen {
			oldest := slices.SortedFunc(maps.Keys(seen), func(a, b string) int { return seen[a].Compare(seen[b]) })
			for _, id := range oldest[:len(seen)-maxSeen] {
				delete(seen, id)
			}
		}
	})
	return ok && err == nil, err
}

// Tick takes the commands the clone's refs hold, carries them out, looks at the
// workers it started and sends what there is to tell. An error about sending comes
// back with everything else done; the events wait for the next Tick.
func (l *Listener) Tick(ctx context.Context) error {
	in, err := l.Read()
	if err != nil {
		return err
	}
	if _, err := inbox.Record(l.Box.Dir, in.Entries...); err != nil {
		return err
	}
	if err := l.accept(in.Commands); err != nil {
		return err
	}
	if err := l.work(ctx); err != nil {
		return err
	}
	l.watch(ctx)
	if err := l.save(); err != nil {
		return err
	}
	return l.flush()
}

// accept puts new commands into the queue. They are written down first, so that none is
// lost without a word. After an error nothing of the queue is carried out, and the next
// Tick goes on here: only what is taken reaches work.
func (l *Listener) accept(got []Got) error {
	seen, err := l.seen()
	if err != nil {
		return err
	}
	for _, g := range got {
		if _, had := seen[g.ID]; !had && l.job(g.ID) < 0 {
			l.st.Jobs = append(l.st.Jobs, job{ID: g.ID, From: g.From.ID, At: g.At, Cmd: *g.Command, Bad: g.Bad})
		}
	}
	if !slices.ContainsFunc(l.st.Jobs, func(j job) bool { return !j.Taken }) {
		return nil
	}
	if err := l.save(); err != nil {
		return err
	}
	for _, j := range slices.Clone(l.st.Jobs) {
		if j.Taken {
			continue
		}
		ok, err := l.take(j)
		if err != nil {
			return err
		}
		if ok {
			l.st.Jobs[l.job(j.ID)].Taken = true
			continue
		}
		l.drop(j.ID)
		l.reply(j, Refused, "it was taken before, and what became of it is not known. Ask for the status, then send it again if it is needed")
	}
	return l.save()
}

// look reads who may send commands now, and greets who was not greeted yet.
func (l *Listener) look() error {
	peers, err := l.Peers()
	if err != nil {
		return err
	}
	l.peers = map[string]Peer{}
	for _, p := range peers {
		l.peers[p.ID] = p
		if p.Allowed && !l.greeted[p.ID] {
			l.greeted[p.ID] = true
			l.tell(p.ID, Event{Kind: Hello})
		}
	}
	return nil
}

// withdraw takes the starts and continues of the ticket out of the queue, and says whether there were
// any. Only one that the same computer sent after the stop stays. Which of two
// computers was first nobody can tell, as their clocks differ: then nothing starts.
func (l *Listener) withdraw(stop job) (had bool) {
	at := l.job(stop.ID)
	for i, o := range slices.Clone(l.st.Jobs) {
		if !o.Cmd.Op.starts() || o.Cmd.Ticket != stop.Cmd.Ticket || i > at && o.From == stop.From {
			continue
		}
		had = true
		l.drop(o.ID)
		if o.From != stop.From {
			l.reply(o, Stopped, "taken out of the queue from another computer. Send it again if it is still wanted")
		}
	}
	return had
}

// refusal says why a command must not be carried out now, "" for none. It is asked right
// before, not when the command came: it may have stood in the queue for days since.
func (l *Listener) refusal(j job) string {
	switch {
	case j.Bad != "":
		return j.Bad
	case !l.peers[j.From].Allowed:
		return "that computer is not allowed to start workers here any more"
	case j.Told: // a start that waits for room; the state of its ticket is what counts
	case j.Cmd.Op == Stop: // it has something to do first, see do
	default:
		return l.stale(j)
	}
	return ""
}

// stale says why the time at which a command was sent rules it out, "" for no reason.
func (l *Listener) stale(j job) string {
	switch late := l.now().Sub(j.At); {
	case late > CommandFor:
		return fmt.Sprintf("it was sent %s ago, and one older than %s is not carried out any more. Send it again if it is still wanted; if it was sent just now, compare the clocks of the two computers", late.Round(time.Minute), CommandFor)
	case late < -clockSkew:
		return fmt.Sprintf("it is dated %s in the future: compare the clocks of the two computers", (-late).Round(time.Minute))
	}
	return ""
}

// replaced says that a stop is for an earlier worker than the one the ticket has here
// now, "" for no: a take-over sends its stop by itself, and this computer may have taken
// the ticket back before it heard of it.
func (l *Listener) replaced(ctx context.Context, j job) string {
	claim, since := l.Host.Claimed(ctx, j.Cmd.Ticket)
	// Sent after the command that made the claim, by the same computer and so by the
	// same clock: it is for that worker, though its sender may not have seen the claim.
	m := l.st.Made[j.Cmd.Ticket]
	after := m.Claim == claim && m.From == j.From && !j.At.Before(m.At)
	if claim == "" || claim == j.Cmd.Claim || j.Cmd.Claim == "" && !since.After(j.At) || after {
		return ""
	}
	return "the worker it was for is gone, and a later one works the ticket here. Send it again to stop that one"
}

// work goes through the queue once, in order. Starts that find no room stay in it.
func (l *Listener) work(ctx context.Context) error {
	if err := l.look(); err != nil {
		return err
	}
	full, place := "", 0
	for _, j := range slices.Clone(l.st.Jobs) {
		i := l.job(j.ID)
		if i < 0 || ctx.Err() != nil {
			continue // a stop took it out
		}
		if err := l.look(); err != nil { // the one before may have taken minutes
			return err
		}
		if j.Cmd.Op.starts() && slices.ContainsFunc(l.st.Jobs[i:], func(o job) bool {
			return o.Cmd.Op == Stop && o.Cmd.Ticket == j.Cmd.Ticket && l.refusal(o) == ""
		}) {
			continue // that stop takes it out
		}
		if why := l.refusal(j); why != "" {
			l.drop(j.ID)
			l.reply(j, Refused, why)
			continue
		}
		if j.Cmd.Op.starts() && slices.ContainsFunc(l.st.Jobs[:i], func(o job) bool { return o.Cmd.Op.starts() && o.Cmd.Ticket == j.Cmd.Ticket }) {
			l.drop(j.ID)
			l.reply(j, Refused, "a start of this ticket waits for room already")
			continue
		}
		if j.Cmd.Op == Start && full != "" {
			place++
			l.wait(i, place, full)
			continue
		}
		l.st.Jobs[i].Begun = true
		if err := l.save(); err != nil {
			return err
		}
		err := l.do(ctx, j)
		switch away := errors.Is(err, gitref.ErrOffline); {
		case err != nil && ctx.Err() != nil:
			// Cut off, not refused: how far it came is not known. The next Open says so.
			return ctx.Err()
		case j.Cmd.Op.starts() && (away || errors.Is(err, ErrFull)):
			if !away {
				full = err.Error()
			}
			place++
			l.st.Jobs[i].Begun = false
			l.wait(i, place, err.Error())
		case err != nil:
			l.reply(j, Refused, err.Error())
			fallthrough
		default:
			l.drop(j.ID)
		}
		if err := l.save(); err != nil {
			return err
		}
	}
	return l.save()
}

func (l *Listener) job(id string) int {
	return slices.IndexFunc(l.st.Jobs, func(j job) bool { return j.ID == id })
}

func (l *Listener) drop(id string) {
	l.st.Jobs = slices.DeleteFunc(l.st.Jobs, func(j job) bool { return j.ID == id })
}

func (l *Listener) wait(i, place int, why string) {
	j := &l.st.Jobs[i]
	if !j.Told {
		j.Told = true
		l.reply(*j, Waiting, fmt.Sprintf("place %d in the queue. It starts by itself once there is room, if the ticket is still the same. %s", place, why))
	}
}

func (l *Listener) do(ctx context.Context, j job) error {
	id := j.Cmd.Ticket
	switch j.Cmd.Op {
	case Start, Continue:
		at, err := l.Host.State(ctx, id)
		if err != nil {
			return err
		}
		if j.Tip == "" {
			j.Tip, l.st.Jobs[l.job(j.ID)].Tip = at.Tip, at.Tip
		}
		if c := l.st.Claims[id]; j.Cmd.Op == Continue && !j.Claimed && c.Is == at.Stand && c.Was == j.Cmd.Stand {
			if c.Where != "" {
				l.reply(j, Continued, c.Where)
				return nil
			}
			if err := l.claimed(j, at); err != nil {
				return err
			}
			j.Cmd.Stand, j.Claimed = at.Stand, true
		}
		what := differs(j.Cmd, at)
		var refused error
		if what == "" && !j.Claimed && j.Cmd.Op == Continue {
			// Without room it waits here, and is this computer's meanwhile.
			if refused = l.Host.MayContinue(ctx, id, at.Tip); errors.Is(refused, ErrFull) {
				refused = nil
			}
			if refused == nil { // the check may have written the ticket, and took its time
				if at, err = l.Host.State(ctx, id); err != nil {
					return err
				}
				what = differs(j.Cmd, at)
			}
		}
		if what == "" && !j.Claimed && refused == nil {
			switch at, err = l.Host.Claim(ctx, id, at.Blob); {
			case errors.Is(err, ErrLost):
				what = ErrLost.Error()
			case at.Blob != "":
				if err := errors.Join(l.claimed(j, at), err); err != nil {
					return err
				}
			case err != nil:
				return err
			}
		}
		if what != "" {
			l.reply(j, Changed, what+". Nothing was started. Read the ticket again; if it is still right, send it again")
			return nil
		}
		carry, told := l.Host.Start, Started
		if j.Cmd.Op == Continue {
			carry, told = l.Host.Continue, Continued
		}
		where, err := "", refused
		if refused == nil {
			where, err = carry(ctx, id, at.Tip)
		}
		// After a Continue that failed as well there may be a worker here that it could
		// not reach: how that stands is news too.
		var notMine NotMine
		if err == nil || j.Cmd.Op == Continue && ctx.Err() == nil && !errors.As(err, &notMine) && !errors.Is(err, ErrFull) && !errors.Is(err, gitref.ErrOffline) {
			l.follow(j)
		}
		if err != nil {
			return err
		}
		if j.Cmd.Op == Continue {
			where = cmp.Or(where, "its worker") + "; " + branchStand(at, j.Tip)
		}
		if c, ok := l.st.Claims[id]; ok && j.Cmd.Op == Continue {
			c.Where = where
			l.st.Claims[id] = c
		}
		l.reply(j, told, where)
	case Stop:
		waited := l.withdraw(j)
		if waited {
			// First of all: ended in the middle of the stop, it must not start after it.
			if err := l.save(); err != nil {
				return err
			}
		}
		// However late it comes, it keeps the start before it from starting. A worker that
		// runs may be a later one - unless the ticket went to another computer since.
		why := l.stale(j)
		if why != "" && l.Host.Lost(ctx, id) {
			why = ""
		}
		if why == "" {
			why = l.replaced(ctx, j)
		}
		if why != "" {
			if waited {
				why = "its start was taken out of the queue; for a worker that runs, " + why
			}
			return errors.New(why)
		}
		switch err := l.Host.Stop(ctx, id); {
		case err != nil && !waited:
			return err
		case errors.Is(err, ErrNoWorker):
			l.reply(j, Stopped, "its start was taken out of the queue; no worker ran")
			return nil
		case err != nil:
			return fmt.Errorf("its start was taken out of the queue, but whether a worker still runs is not known: %w", err)
		}
		if t := l.st.Tracks[id]; t != nil && t.To != j.From {
			l.tell(t.To, Event{Kind: Stopped, Ticket: id, Text: "from another computer"})
		}
		delete(l.st.Tracks, id)
		delete(l.st.Made, id)
		l.reply(j, Stopped, "")
	case Answer:
		was, _ := l.Host.Claimed(ctx, id)
		err := l.Host.Answer(ctx, id, j.Cmd.Question, j.Cmd.Text)
		// It may have started a new worker, which claims anew: a stop sent after the
		// answer is for that one.
		if now, _ := l.Host.Claimed(ctx, id); now != was {
			l.remember(j, now)
		}
		if err != nil {
			return err
		}
		if t := l.st.Tracks[id]; t != nil {
			t.To, t.Question = j.From, ""
		} else {
			l.follow(j)
		}
		l.reply(j, Answered, "")
	case Status:
		text, err := l.Host.Status(ctx)
		if err != nil {
			return err
		}
		var waits []string
		for _, o := range l.st.Jobs {
			if o.Cmd.Op.starts() && o.Told {
				waits = append(waits, ticket.Handle(o.Cmd.Ticket))
			}
		}
		if len(waits) > 0 {
			text += "; waiting for room: " + strings.Join(waits, ", ")
		}
		l.reply(j, Report, text)
	}
	return nil
}

// claimed keeps what the command is for after this computer wrote its name onto the
// ticket. The sender of a Continue waits for an answer, and a start takes a while.
func (l *Listener) claimed(j job, at State) error {
	i := l.job(j.ID)
	l.st.Jobs[i].Claimed = true
	l.remember(j, at.Claim)
	if j.Cmd.Op == Start {
		l.st.Jobs[i].Cmd.Blob = at.Blob
		return l.save()
	}
	if l.st.Claims == nil {
		l.st.Claims = map[string]claim{}
	}
	l.st.Claims[j.Cmd.Ticket] = claim{Was: j.Cmd.Stand, Is: at.Stand}
	l.st.Jobs[i].Cmd.Stand = at.Stand
	l.reply(j, Taken, "")
	if err := l.save(); err != nil {
		return err
	}
	if err := l.flush(); err != nil {
		l.log("not told yet: %v", err) // it waits for the next Tick
	}
	return nil
}

// remember keeps which command made the claim. The same claim again is a command sent
// once more: the first one made it.
func (l *Listener) remember(j job, claim string) {
	if claim == "" || l.st.Made[j.Cmd.Ticket].Claim == claim {
		return
	}
	if l.st.Made == nil {
		l.st.Made = map[string]made{}
	}
	l.st.Made[j.Cmd.Ticket] = made{From: j.From, At: j.At, Claim: claim}
}

// branchStand says what a worker that goes on has of the branch, and whether that was
// pushed to since this computer first looked, when it was at was.
func branchStand(at State, was string) string {
	switch {
	case at.Tip == "":
		return at.Branch + " is not pushed"
	case was != "" && was != at.Tip:
		return fmt.Sprintf("%s is at %s, pushed further since the command came (it was at %s)", at.Branch, gitrepo.ShortSHA(at.Tip), gitrepo.ShortSHA(was))
	}
	return at.Branch + " is at " + gitrepo.ShortSHA(at.Tip)
}

func differs(c Command, at State) string {
	switch {
	case at.Blob == "":
		return "the ticket is not on its ref any more"
	case c.Op == Continue && at.Stand != c.Stand:
		return "the ticket was moved, or is worked on another computer, since you sent this"
	case c.Op == Continue:
		return ""
	case at.Blob != c.Blob:
		return "the ticket was changed after you looked at it"
	case at.Tip != c.Tip:
		return "its branch on origin was changed after you sent this"
	}
	return ""
}

// watch looks at the workers and tells what is new about every followed ticket.
func (l *Listener) watch(ctx context.Context) {
	l.here = nil
	ids := slices.Sorted(maps.Keys(l.st.Tracks))
	if len(ids) == 0 && len(l.peers) < 2 { // this computer is one of them
		return
	}
	looks, here, err := l.Host.Look(ctx, ids)
	if err != nil {
		l.log("cannot see how the workers do: %v", err)
		return
	}
	l.here = append([]Worker{}, here...)
	for _, id := range ids {
		t := l.st.Tracks[id]
		k, ok := looks[id]
		if !ok {
			continue
		}
		if k.Off {
			l.tell(t.To, Event{Kind: Done, Ticket: id, Lane: "no lane: it is off the board"})
			delete(l.st.Tracks, id)
			continue
		}
		if k.Lane != t.Lane {
			if t.Lane != "" {
				l.tell(t.To, Event{Kind: Lane, Ticket: id, Lane: k.Lane})
			}
			t.Lane, t.Idle = k.Lane, time.Time{}
		}
		q := ""
		if k.Question != "" {
			q = QuestionID(k.Question)
		}
		if q != t.Question {
			if q != "" {
				l.tell(t.To, Event{Kind: Question, Ticket: id, Lane: k.Lane, Text: k.Question})
			}
			t.Question = q
		}
		if k.Dialog && !t.Dialog {
			l.tell(t.To, Event{Kind: Dialog, Ticket: id, Lane: k.Lane})
		}
		t.Dialog = k.Dialog
		over := k.Over && q == "" && !k.Working && !k.Dialog
		if over && !t.Over {
			l.tell(t.To, Event{Kind: Done, Ticket: id, Lane: k.Lane})
		}
		// Still over while it works on after its last move; not once it is given back.
		t.Over = over || t.Over && k.Over
		l.still(id, t, k, q != "")
		if k.Gone && q == "" {
			if !over {
				l.tell(t.To, Event{Kind: Crashed, Ticket: id, Lane: k.Lane, Text: "it was in " + k.Lane})
			}
			delete(l.st.Tracks, id)
		}
	}
}

// still tells once when a worker stands still: its turn is over, the ticket is in an
// agent's lane, and it asks nothing.
func (l *Listener) still(id string, t *track, k Look, asks bool) {
	after := StillAfter
	if k.Waits {
		after = WaitsAfter
	}
	switch {
	case !k.Agentic || k.Over || k.Gone || k.Dialog || k.Working || asks:
		t.Idle, t.Still = time.Time{}, false
	case t.Idle.IsZero():
		t.Idle, t.Still = l.now(), false
	case !t.Still && l.now().Sub(t.Idle) >= after:
		t.Still = true
		l.tell(t.To, Event{Kind: Still, Ticket: id, Lane: k.Lane, Text: fmt.Sprintf("for %d minutes", int(l.now().Sub(t.Idle).Minutes()))})
	}
}

// flush sends the events that wait and what changed about the workers, a write per
// computer.
func (l *Listener) flush() error {
	to := map[string][]line{}
	for _, o := range l.st.Out {
		to[o.To] = append(to[o.To], line{Event: &o.Event})
	}
	all := l.overview()
	for id, p := range l.peers {
		if !p.Here && all != nil && l.isDue(id) {
			to[id] = append(to[id], line{Event: all})
		}
	}
	var errs []error
	for id, lines := range to {
		// A computer that is not the user's any more gets nothing.
		if p, ok := l.peers[id]; ok {
			replaces, isShown := "", lines[len(lines)-1].Event == all
			if isShown {
				replaces = l.st.Shown[id].ID
			}
			ids, err := l.post(p, replaces, lines...)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			if isShown {
				l.st.Shown[id] = shown{ID: ids[len(ids)-1], At: l.now(), Workers: l.here}
			}
		}
		l.st.Out = slices.DeleteFunc(l.st.Out, func(o outgoing) bool { return o.To == id })
	}
	return errors.Join(append(errs, l.save())...)
}
