package remote

import (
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
}

// Host carries commands out on this computer.
type Host interface {
	// State is the ticket's blob on its ref and its branch's tip on origin, both asked
	// of the remote now.
	State(ctx context.Context, id string) (blob, tip string, err error)
	// Start starts the ticket's worker at that tip. An error wrapping ErrFull means
	// there is no room and nothing was made.
	Start(ctx context.Context, id, tip string) (where string, err error)
	// Stop ends every agent of the ticket. ErrNoWorker means there was none.
	Stop(ctx context.Context, id string) error
	// Answer hands an answer to the worker that asked the question with this ID.
	Answer(ctx context.Context, id, question, text string) error
	// Status is a line about all workers.
	Status(ctx context.Context) (string, error)
	// Look says how the workers of these tickets do, where one it leaves out has no
	// news, and lists all workers here, the newest first.
	Look(ctx context.Context, ids []string) (map[string]Look, []Worker, error)
}

// ErrFull means this computer has no room for another worker now.
var ErrFull = errors.New("no room")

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
)

type job struct {
	ID   string    `json:"id"`
	From string    `json:"from"`
	At   time.Time `json:"at"`
	Cmd  Command   `json:"command"`
	// Bad is Got.Bad.
	Bad string `json:"bad,omitempty"`
	// Taken: its ID is in seenFile. Begun: it is being carried out. Told: the sender
	// knows that it waits.
	Taken bool `json:"taken,omitempty"`
	Begun bool `json:"begun,omitempty"`
	Told  bool `json:"told,omitempty"`
}

// track is a ticket whose news somebody gets, and what they were told last.
type track struct {
	To       string `json:"to"`
	Lane     string `json:"lane"`
	Question string `json:"question,omitempty"`
	Dialog   bool   `json:"dialog,omitempty"`
	Over     bool   `json:"over,omitempty"`
}

type outgoing struct {
	To    string `json:"to"`
	Event Event  `json:"event"`
}

type listenState struct {
	// Clone is the Box.Dir of the clone it is about: its workers are there.
	Clone  string            `json:"clone"`
	Jobs   []job             `json:"jobs"`
	Tracks map[string]*track `json:"tracks"`
	Out    []outgoing        `json:"out"`
	// Shown is what each computer was told last about all workers here.
	Shown map[string]shown `json:"shown,omitempty"`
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
		if j.Cmd.Op == Start {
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

// withdraw takes the starts of the ticket out of the queue, and says whether there were
// any. Only one that the same computer sent after the stop stays. Which of two
// computers was first nobody can tell, as their clocks differ: then nothing starts.
func (l *Listener) withdraw(stop job) (had bool) {
	at := l.job(stop.ID)
	for i, o := range slices.Clone(l.st.Jobs) {
		if o.Cmd.Op != Start || o.Cmd.Ticket != stop.Cmd.Ticket || i > at && o.From == stop.From {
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
		if j.Cmd.Op == Start && slices.ContainsFunc(l.st.Jobs[i:], func(o job) bool {
			return o.Cmd.Op == Stop && o.Cmd.Ticket == j.Cmd.Ticket && l.refusal(o) == ""
		}) {
			continue // that stop takes it out
		}
		if why := l.refusal(j); why != "" {
			l.drop(j.ID)
			l.reply(j, Refused, why)
			continue
		}
		if j.Cmd.Op == Start && slices.ContainsFunc(l.st.Jobs[:i], func(o job) bool { return o.Cmd.Op == Start && o.Cmd.Ticket == j.Cmd.Ticket }) {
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
		case j.Cmd.Op == Start && (away || errors.Is(err, ErrFull)):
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
	case Start:
		blob, tip, err := l.Host.State(ctx, id)
		if err != nil {
			return err
		}
		if what := differs(j.Cmd, blob, tip); what != "" {
			l.reply(j, Changed, what+". Nothing was started. Read the ticket again; if it is still right, start it again")
			return nil
		}
		where, err := l.Host.Start(ctx, id, tip)
		if err != nil {
			return err
		}
		l.follow(j)
		l.reply(j, Started, where)
	case Stop:
		waited := l.withdraw(j)
		if waited {
			// First of all: ended in the middle of the stop, it must not start after it.
			if err := l.save(); err != nil {
				return err
			}
		}
		// However late it comes, it keeps the start before it from starting. A worker that
		// runs may be a later one.
		if why := l.stale(j); why != "" {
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
		l.reply(j, Stopped, "")
	case Answer:
		if err := l.Host.Answer(ctx, id, j.Cmd.Question, j.Cmd.Text); err != nil {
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
			if o.Cmd.Op == Start && o.Told {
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

func differs(c Command, blob, tip string) string {
	switch {
	case blob == "":
		return "the ticket is not on its ref any more"
	case blob != c.Blob:
		return "the ticket was changed after you looked at it"
	case tip != c.Tip:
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
			t.Lane = k.Lane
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
		if k.Gone && q == "" {
			if !over {
				l.tell(t.To, Event{Kind: Crashed, Ticket: id, Lane: k.Lane, Text: "it was in " + k.Lane})
			}
			delete(l.st.Tracks, id)
		}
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
