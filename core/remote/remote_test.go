package remote

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// hub is a remote in memory; clone is one clone of it. That what they do is what git
// does is core/inbox's TestABoardInMemoryAnswersLikeGit and, with real git,
// core/role's TestAWorkerOnAnotherComputer.
type hub struct {
	refs map[string]string
	n    int
	down bool
}

type clone struct {
	*hub
	mine map[string]string
}

func (c *clone) Usable() error                       { return nil }
func (c *clone) HasRefs() bool                       { return true }
func (c *clone) Board() string                       { return "board" }
func (c *clone) Rev(rev string) string               { return c.mine[rev] }
func (c *clone) ListInboxPairs() ([]string, error)   { return nil, nil }
func (c *clone) InboxTips(...string) (string, error) { return "", nil }
func (c *clone) ReadInbox(string, string) ([]byte, string, error) {
	return nil, "", gitref.ErrNoRef
}
func (c *clone) WriteInbox(string, string, []byte, string) (string, error) { return "", nil }

func (c *clone) Fetch() error {
	if c.down {
		return gitref.ErrOffline
	}
	c.mine = map[string]string{}
	for k, v := range c.refs {
		c.mine[k] = v
	}
	return nil
}

func (c *clone) read(ref string) ([]byte, string, error) {
	v, ok := c.mine[ref]
	if !ok {
		return nil, "", gitref.ErrNoRef
	}
	lease, content, _ := strings.Cut(v, "\n")
	return []byte(content), lease, nil
}

func (c *clone) write(ref string, content []byte, lease string) (string, error) {
	if c.down {
		return "", gitref.ErrOffline
	}
	if have, _, _ := strings.Cut(c.refs[ref], "\n"); have != lease {
		return "", gitref.ErrRaceLost
	}
	c.n++
	now := fmt.Sprintf("commit%d", c.n)
	c.refs[ref] = now + "\n" + string(content)
	c.mine[ref] = c.refs[ref]
	return now, nil
}

func (c *clone) ReadPeople() ([]byte, string, error) { return c.read(gitref.PeopleRef) }
func (c *clone) WritePeople(b []byte, lease string) (string, error) {
	return c.write(gitref.PeopleRef, b, lease)
}
func (c *clone) PeopleSince(string) (string, [][]byte, bool, error) { return "", nil, true, nil }
func (c *clone) ReadControl(to, from string) ([]byte, string, error) {
	return c.read(gitref.ControlRefName(to, from))
}
func (c *clone) WriteControl(to, from string, b []byte, lease string) (string, error) {
	return c.write(gitref.ControlRefName(to, from), b, lease)
}
func (c *clone) ListControl(to string) (out []string, _ error) {
	for ref := range c.mine {
		if from, ok := strings.CutPrefix(ref, gitref.ControlPrefix+to+"/"); ok { //wintrap:ok a git refname
			out = append(out, from)
		}
	}
	slices.Sort(out)
	return out, nil
}

// host is a computer whose workers are entries in a map.
type host struct {
	away    bool // the remote does not answer State
	calls   []string
	blob    string
	tip     string
	stand   string
	claims  int
	claimed map[string]State // by ticket, as Claim left it; else blob and stand
	lost    bool             // the ticket is written between State and Claim
	moved   bool             // Lost
	cutOff  error            // after a Claim was written
	claim   string           // Claimed
	since   time.Time
	full    bool
	status  string
	fail    error
	looks   map[string]Look
	workers []Worker
	blind   error // of Look
	atStart func()
	cut     func() // ends the listener
	refuses error  // of MayContinue
}

func (h *host) State(_ context.Context, id string) (State, error) {
	if h.away {
		return State{}, gitref.ErrOffline
	}
	at, ok := h.claimed[id]
	if !ok {
		at = State{Blob: h.blob, Stand: h.stand}
	}
	at.Tip, at.Branch = h.tip, "feat/x"
	return at, nil
}
func (h *host) Claim(ctx context.Context, id, blob string) (State, error) {
	if at, err := h.State(ctx, id); err != nil || h.lost || blob != at.Blob {
		return State{}, ErrLost
	}
	h.claims++
	if h.claimed == nil {
		h.claimed = map[string]State{}
	}
	h.claimed[id] = State{Blob: fmt.Sprintf("%040x", h.claims), Stand: fmt.Sprintf("%016x", h.claims), Claim: fmt.Sprintf("c%015x", h.claims)}
	at, err := h.State(ctx, id)
	return at, errors.Join(err, h.cutOff)
}
func (h *host) Lost(context.Context, string) bool { return h.moved }
func (h *host) Claimed(context.Context, string) (string, time.Time) {
	return h.claim, h.since
}
func (h *host) MayContinue(context.Context, string, string) error { return h.refuses }
func (h *host) Continue(_ context.Context, id, tip string) (string, error) {
	if h.full {
		return "", fmt.Errorf("%w: 1 of 1 workers", ErrFull)
	}
	if h.atStart != nil {
		h.atStart()
	}
	return "the worker that carried it", h.did("continue " + id + tip)
}
func (h *host) Start(_ context.Context, id, _ string) (string, error) {
	if h.full {
		return "", fmt.Errorf("%w: 1 of 1 workers", ErrFull)
	}
	err := h.did("start " + id)
	if h.atStart != nil {
		h.atStart()
	}
	return "herdr p1", err
}
func (h *host) Stop(_ context.Context, id string) error {
	return h.did("stop " + id)
}
func (h *host) Answer(_ context.Context, id, q, text string) error {
	return h.did("answer " + id + " " + q + " " + text)
}
func (h *host) did(call string) error {
	h.calls = append(h.calls, call)
	if h.cut != nil {
		h.cut()
	}
	return h.fail
}
func (h *host) Status(context.Context) (string, error) { return h.status, nil }
func (h *host) Look(context.Context, []string) (map[string]Look, []Worker, error) {
	return h.looks, h.workers, h.blind
}

const (
	one  = "01MAS5K1QEDG315CX6XGMXTWXJ"
	two  = "01MAS5JXDE9600FQYV8J0BF3AG"
	blob = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
)

type rig struct {
	t              *testing.T
	hub            *hub
	now            time.Time
	laptop, server *Node
	host           *host
	l              *Listener
}

func (r *rig) computer(name, me, home string) *Node {
	r.t.Helper()
	dir := filepath.Join(r.t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		r.t.Fatal(err)
	}
	c := &clone{hub: r.hub, mine: map[string]string{}}
	must(r.t, c.Fetch())
	b := &inbox.Box{Repo: c, Home: home, Dir: dir, Me: []string{me}, Now: func() time.Time { return r.now }}
	_, err := b.OpenMailbox()
	must(r.t, err)
	return &Node{Box: b, Repo: c}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func self(t *testing.T, n *Node) string {
	t.Helper()
	peers, err := n.Peers()
	must(t, err)
	return peers[0].Fingerprint
}

// know has a confirm the key of b, both of the same person.
func know(t *testing.T, a, b *Node) {
	t.Helper()
	must(t, a.Repo.Fetch())
	_, err := a.Box.Confirm(a.Box.Me[0], self(t, b), true, nil)
	must(t, err)
}

// newRig is a laptop and a server of ada's, each knowing the other, and the server
// allowing the laptop.
func newRig(t *testing.T) *rig {
	t.Helper()
	t.Parallel() // most of the time is waiting for the disk
	r := &rig{t: t, hub: &hub{refs: map[string]string{}}, now: time.Now().UTC(), host: &host{blob: blob, status: "all is well", looks: map[string]Look{}}}
	r.laptop = r.computer("laptop", "ada", t.TempDir())
	r.server = r.computer("server", "ada", t.TempDir())
	know(t, r.laptop, r.server)
	know(t, r.server, r.laptop)
	_, err := r.server.Allow(self(t, r.laptop), true)
	must(t, err)
	r.l = &Listener{Node: r.server, Host: r.host, Name: "build"}
	must(t, r.l.Open())
	return r
}

func (r *rig) send(from *Node, c Command) string {
	r.t.Helper()
	p, err := from.Find(self(r.t, r.server))
	must(r.t, err)
	id, err := from.Send(p, c)
	must(r.t, err)
	return id
}

func (r *rig) tick() {
	r.t.Helper()
	must(r.t, r.server.Repo.Fetch())
	must(r.t, r.l.Tick(context.Background()))
}

// news is what the laptop was told since the last call, without the greetings.
func (r *rig) news() []Event {
	r.t.Helper()
	must(r.t, r.laptop.Repo.Fetch())
	in, err := r.laptop.Read()
	must(r.t, err)
	fresh, err := Untold(filepath.Join(r.laptop.Box.Dir, "told"), in.Entries)
	must(r.t, err)
	var out []Event
	for _, e := range fresh {
		if i := slices.IndexFunc(in.Events, func(g Got) bool { return "worker:"+g.ID == e.Key }); i >= 0 {
			out = append(out, *in.Events[i].Event)
		}
	}
	return out
}

func (r *rig) told(kinds ...Kind) []Event {
	r.t.Helper()
	got := r.news()
	var have []Kind
	for _, e := range got {
		have = append(have, e.Kind)
	}
	if !slices.Equal(have, kinds) {
		r.t.Fatalf("told %v, want %v\n%+v", have, kinds, got)
	}
	return got
}

func (r *rig) ran(want ...string) {
	r.t.Helper()
	if !slices.Equal(r.host.calls, want) {
		r.t.Fatalf("carried out %q, want %q", r.host.calls, want)
	}
}

func (r *rig) refusals() []string {
	r.t.Helper()
	st, err := inbox.Load(r.server.Box.Dir)
	must(r.t, err)
	var out []string
	for _, e := range st.Entries {
		if e.Kind == inbox.RefusedCommand {
			out = append(out, e.Text)
		}
	}
	return out
}

func start(id string) Command { return Command{Op: Start, Ticket: id, Blob: blob} }

// again is a start by somebody who fetched the ticket since it was claimed.
func (r *rig) again(id string) Command {
	c := start(id)
	c.Blob = r.host.claimed[id].Blob
	return c
}

func TestTheCommands(t *testing.T) {
	r := newRig(t)
	r.host.looks[one] = Look{Lane: "in-progress", Working: true}
	r.send(r.laptop, start(one))
	r.tick()
	r.told(Started)
	r.send(r.laptop, Command{Op: Answer, Ticket: one, Question: QuestionID("red?"), Text: "yes; rm -rf / $(id)"})
	r.send(r.laptop, Command{Op: Status})
	r.send(r.laptop, Command{Op: Stop, Ticket: one})
	r.tick()
	got := r.told(Answered, Report, Stopped)
	if got[1].Text != "all is well" || got[1].Host != "build" {
		t.Errorf("status %+v", got[1])
	}
	r.ran("start "+one, "answer "+one+" "+QuestionID("red?")+" yes; rm -rf / $(id)", "stop "+one)
	// The greeting taught the laptop what the server is called.
	if p, err := r.laptop.Find("BUILD"); err != nil || p.Name != "build" {
		t.Errorf("found %+v, %v", p, err)
	}
}

func TestOnlyAllowedComputersOfTheSamePersonAreHeard(t *testing.T) {
	t.Run("own and confirmed, not allowed", func(t *testing.T) {
		r := newRig(t)
		_, err := r.server.Allow(self(t, r.laptop), false)
		must(t, err)
		r.send(r.laptop, start(one))
		r.tick()
		r.ran()
		if got := r.told(Refused); !strings.Contains(got[0].Text, "jaira worker allow") {
			t.Errorf("told %q", got[0].Text)
		}
		if got := r.refusals(); len(got) != 1 || !strings.Contains(got[0], "was not carried out") {
			t.Errorf("on the server: %q", got)
		}
		// Allowed now, what was refused stays refused.
		_, err = r.server.Allow(self(t, r.laptop), true)
		must(t, err)
		r.tick()
		r.ran()
	})
	t.Run("own, not confirmed", func(t *testing.T) {
		r := newRig(t)
		third := r.computer("third", "ada", t.TempDir())
		know(t, third, r.server)
		must(t, r.server.Repo.Fetch())
		if _, err := r.server.Allow(self(t, third), true); !errors.Is(err, ErrNoPeer) {
			t.Errorf("allowed an unconfirmed key: %v", err)
		}
		r.send(third, start(one))
		r.tick()
		r.ran()
		if got := r.refusals(); len(got) != 1 || !strings.Contains(got[0], "not one of your confirmed computers") {
			t.Errorf("on the server: %q", got)
		}
	})
	t.Run("another person", func(t *testing.T) {
		r := newRig(t)
		eve := r.computer("eve", "eve", t.TempDir())
		must(t, eve.Repo.Fetch())
		_, others, err := r.laptop.Box.MyKeys()
		must(t, err)
		sealed, _, err := eve.Box.SealControl(others[0], line{Command: &Command{Op: Start, Ticket: one, Blob: blob}})
		must(t, err)
		// Under her own name, and under the laptop's.
		to := strings.ReplaceAll(self(t, r.server), "-", "")
		for _, from := range []*Node{eve, r.laptop} {
			_, err := eve.Repo.WriteControl(to, strings.ReplaceAll(self(t, from), "-", ""), append(sealed, '\n'), "")
			must(t, err)
		}
		must(t, r.server.Repo.Fetch())
		if _, err := r.server.Allow(self(t, eve), true); !errors.Is(err, ErrNoPeer) {
			t.Errorf("allowed another person's key: %v", err)
		}
		r.tick()
		r.ran()
		if got := strings.Join(r.refusals(), "\n"); !strings.Contains(got, "not one of your confirmed computers") || !strings.Contains(got, "not signed by it") {
			t.Errorf("on the server: %s", got)
		}
	})
	t.Run("taken back while the start waits", func(t *testing.T) {
		r := newRig(t)
		r.host.full = true
		r.send(r.laptop, start(one))
		r.tick()
		r.told(Waiting)
		_, err := r.server.Allow(self(t, r.laptop), false)
		must(t, err)
		r.host.full = false
		r.tick()
		r.told(Refused)
		r.ran()
	})
}

// A chat message is signed with the same key. It is no command, wherever it is put.
func TestAMessageIsNoCommand(t *testing.T) {
	r := newRig(t)
	from, to := strings.ReplaceAll(self(t, r.laptop), "-", ""), strings.ReplaceAll(self(t, r.server), "-", "")
	sent := &capture{clone: r.laptop.Repo.(*clone)}
	b := *r.laptop.Box
	b.Repo = sent
	_, err := b.Send(inbox.Mail{To: "ada", Ask: inbox.AskInfo, About: "x", Lang: "en", Text: `{"command":{"op":"stop"}}`})
	must(t, err)
	_, err = r.laptop.Repo.WriteControl(to, from, sent.content, "")
	must(t, err)
	r.tick()
	r.ran()
	if got := r.refusals(); len(got) != 1 || !strings.Contains(got[0], "not signed by it") {
		t.Errorf("refusals %q", got)
	}
}

type capture struct {
	*clone
	content []byte
}

func (c *capture) WriteInbox(_, _ string, b []byte, _ string) (string, error) {
	c.content = b
	return "x", nil
}

func TestAStartIsForTheTicketThePersonSaw(t *testing.T) {
	other := strings.Repeat("b", 40)
	for name, c := range map[string]struct{ blob, tip string }{
		"ticket changed": {other, ""},
		"ticket gone":    {"", ""},
		"branch pushed":  {blob, other},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.host.blob, r.host.tip = c.blob, c.tip
			r.send(r.laptop, start(one))
			r.tick()
			r.told(Changed)
			r.ran()
		})
	}
	t.Run("changed while it waited", func(t *testing.T) {
		r := newRig(t)
		r.host.full = true
		r.send(r.laptop, start(one))
		r.tick()
		r.told(Waiting)
		r.host.full, r.host.blob, r.host.claimed = false, other, nil
		r.tick()
		r.told(Changed)
		r.ran()
	})
}

func TestACommandWorksOnce(t *testing.T) {
	r := newRig(t)
	r.send(r.laptop, start(one))
	ref := gitref.ControlRefName(strings.ReplaceAll(self(t, r.server), "-", ""), strings.ReplaceAll(self(t, r.laptop), "-", ""))
	_, old, _ := strings.Cut(r.hub.refs[ref], "\n")
	r.tick()
	r.told(Started)
	r.tick() // the line is still on the ref

	// Put there again, twice, by whoever may push.
	r.hub.refs[ref] = "again\n" + old + old
	r.tick()
	// A listener that lost its own record, and one in another clone of the server.
	must(t, os.Remove(r.l.path()))
	must(t, r.l.Open())
	r.tick()
	second := r.computer("second", "ada", r.server.Box.Home)
	know(t, second, r.laptop)
	_, err := second.Allow(self(t, r.laptop), true)
	must(t, err)
	l2 := &Listener{Node: second, Host: r.host, Name: "build"}
	must(t, l2.Open())
	must(t, l2.Tick(context.Background()))
	r.ran("start " + one)

	// To another computer it is not a command at all.
	third := r.computer("third", "ada", t.TempDir())
	know(t, third, r.laptop)
	_, err = third.Allow(self(t, r.laptop), true)
	must(t, err)
	r.hub.refs[gitref.ControlRefName(strings.ReplaceAll(self(t, third), "-", ""), strings.ReplaceAll(self(t, r.laptop), "-", ""))] = "x\n" + old
	must(t, third.Repo.Fetch())
	l3 := &Listener{Node: third, Host: r.host, Name: "third"}
	must(t, l3.Open())
	must(t, l3.Tick(context.Background()))
	r.ran("start " + one)
}

func TestClocks(t *testing.T) {
	for name, c := range map[string]struct {
		later time.Duration
		want  Kind
	}{
		"just in time": {CommandFor - time.Minute, Started},
		"too old":      {CommandFor + time.Minute, Refused},
		"a bit ahead":  {-5 * time.Minute, Started},
		"far ahead":    {-time.Hour, Refused},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.send(r.laptop, start(one))
			r.now = r.now.Add(c.later)
			r.tick()
			r.told(c.want)
		})
	}
}

func TestStartsWaitInLineForRoom(t *testing.T) {
	r := newRig(t)
	r.host.full = true
	r.send(r.laptop, start(one))
	r.send(r.laptop, start(two))
	r.send(r.laptop, start(one))
	r.tick()
	got := r.told(Waiting, Waiting, Refused)
	if !strings.HasPrefix(got[0].Text, "place 1 ") || !strings.HasPrefix(got[1].Text, "place 2 ") || !strings.Contains(got[0].Text, "1 of 1 workers") {
		t.Errorf("told %q and %q", got[0].Text, got[1].Text)
	}
	r.tick()
	r.told() // said once
	r.send(r.laptop, Command{Op: Status})
	r.tick()
	if got := r.told(Report); !strings.Contains(got[0].Text, "waiting for room: "+ticket.Handle(one)+", "+ticket.Handle(two)) {
		t.Errorf("status %q", got[0].Text)
	}
	// A new listener goes on with the same line.
	must(t, r.l.Open())
	r.host.full = false
	r.tick()
	r.told(Started, Started)
	r.ran("start "+one, "start "+two)
}

func TestAStopTakesAWaitingStartOut(t *testing.T) {
	r := newRig(t)
	r.host.full = true
	r.send(r.laptop, start(one))
	r.tick()
	r.told(Waiting)
	r.host.fail = ErrNoWorker
	r.send(r.laptop, Command{Op: Stop, Ticket: one})
	r.tick()
	r.told(Stopped)
	r.host.full, r.host.fail = false, nil
	r.tick()
	r.ran("stop " + one)
}

func TestNewsOfAWorkerArrivesOnce(t *testing.T) {
	r := newRig(t)
	look := func(k Look, want ...Kind) []Event {
		t.Helper()
		r.host.looks[one] = k
		r.tick()
		r.tick()
		return r.told(want...)
	}
	r.send(r.laptop, start(one))
	look(Look{Lane: "in-progress", Working: true}, Started)
	look(Look{Lane: "critique", Working: true}, Lane)
	if got := look(Look{Lane: "critique", Question: "red\nor blue?"}, Question); got[0].Text != "red or blue?" {
		t.Errorf("question %q", got[0].Text)
	}
	look(Look{Lane: "critique", Question: "red\nor blue?", Gone: true}) // closed while it waits
	r.send(r.laptop, Command{Op: Answer, Ticket: one, Question: QuestionID("red\nor blue?"), Text: "red"})
	look(Look{Lane: "critique", Working: true}, Answered)
	look(Look{Lane: "critique", Dialog: true}, Dialog)
	look(Look{Lane: "signoff", Working: true, Over: true}, Lane)
	look(Look{Lane: "signoff", Over: true}, Done)
	look(Look{Lane: "in-progress", Working: true}, Lane) // given back
	look(Look{Lane: "signoff", Over: true}, Lane, Done)
	look(Look{Lane: "signoff", Over: true, Gone: true})

	r.send(r.laptop, r.again(one))
	look(Look{Lane: "todo", Working: true}, Started)
	look(Look{Lane: "todo", Gone: true}, Crashed)
	look(Look{Lane: "todo", Gone: true})
}

// What there is to tell while the remote is away is told afterwards.
func TestNewsWaitsForTheRemote(t *testing.T) {
	r := newRig(t)
	r.send(r.laptop, start(one))
	must(t, r.server.Repo.Fetch())
	r.hub.down = true
	if err := r.l.Tick(context.Background()); !errors.Is(err, gitref.ErrOffline) {
		t.Fatalf("tick offline: %v", err)
	}
	r.hub.down = false
	must(t, r.l.Open()) // also over a restart
	r.tick()
	r.told(Started)
	r.ran("start " + one)
}

// Killed in the middle of a start, a listener does not start it again: whether the
// first one came up is not known.
func TestAListenerEndedInTheMiddle(t *testing.T) {
	r := newRig(t)
	r.send(r.laptop, start(one))
	r.host.atStart = func() { panic("killed") }
	func() {
		defer func() { _ = recover() }()
		r.tick()
	}()
	r.host.atStart = nil
	r.host.looks[one] = Look{Lane: "todo", Working: true}
	must(t, r.l.Open())
	r.tick()
	r.told(Interrupted)
	r.host.looks[one] = Look{Lane: "in-progress", Working: true}
	r.tick()
	r.told(Lane) // it did come up, and is followed
	r.ran("start " + one)
}

func TestCommandsThatAreNone(t *testing.T) {
	long := strings.Repeat("ä", MaxText+1)
	for name, c := range map[string]Command{
		"unknown":            {Op: "exec", Ticket: one, Text: "rm -rf /"},
		"none":               {},
		"start without blob": {Op: Start, Ticket: one},
		"start with text":    {Op: Start, Ticket: one, Blob: blob, Text: "--force"},
		"blob is a flag":     {Op: Start, Ticket: one, Blob: "--upload-pack=x"},
		"tip is a flag":      {Op: Start, Ticket: one, Blob: blob, Tip: "-x"},
		"ticket is a path":   {Op: Stop, Ticket: "../../x"},
		"ticket is a handle": {Op: Stop, Ticket: "MXTWXJ"},
		"stop everything":    {Op: Stop},
		"empty answer":       {Op: Answer, Ticket: one, Question: "x", Text: " \n"},
		"long answer":        {Op: Answer, Ticket: one, Question: "x", Text: long},
		"answer to nothing":  {Op: Answer, Ticket: one, Text: "yes"},
		"status with text":   {Op: Status, Text: "ls"},
		"status of one":      {Op: Status, Ticket: one},
		"text no utf-8":      {Op: Answer, Ticket: one, Question: "x", Text: "\xff"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			p, err := r.laptop.Find(self(t, r.server))
			must(t, err)
			if _, err := r.laptop.Send(p, c); err == nil {
				t.Error("it was sent")
			}
			if name == "text no utf-8" {
				return // JSON cannot carry it
			}
			_, err = r.laptop.post(p, "", line{Command: &c}) // a sender that checks nothing
			must(t, err)
			r.tick()
			r.told(Refused)
			r.ran()
		})
	}
}

func TestLinesThatCannotBeRead(t *testing.T) {
	r := newRig(t)
	p, err := r.laptop.Find(self(t, r.server))
	must(t, err)
	unknown, _, err := r.laptop.Box.SealControl(p.key, json.RawMessage(`{"command":{"op":"stop","ticket":"`+one+`","shell":"id"}}`))
	must(t, err)
	both, _, err := r.laptop.Box.SealControl(p.key, line{Command: &Command{Op: Stop, Ticket: one}, Event: &Event{Kind: Hello}})
	must(t, err)
	good, _, err := r.laptop.Box.SealControl(p.key, line{Command: &Command{Op: Status}})
	must(t, err)
	lines := [][]byte{nil, []byte("   "), []byte("{"), []byte("\x00\xff"), bytes.Repeat([]byte("x"), 1<<20),
		bytes.Replace(good, []byte(`"box":"`), []byte(`"box":"A`), 1), unknown, both, good}
	_, err = r.laptop.Repo.WriteControl(p.ID, strings.ReplaceAll(self(t, r.laptop), "-", ""), bytes.Join(lines, []byte("\n")), "")
	must(t, err)
	r.tick()
	r.told(Refused, Refused, Report)
	r.ran()
	if got := r.refusals(); len(got) != 1 {
		t.Errorf("refusals %q, want one for all of them", got)
	}
}

// A line stays on its ref for days, and is news only once.
func TestAnOldLineIsNotTakenAgain(t *testing.T) {
	r := newRig(t)
	r.send(r.laptop, start(one))
	r.tick()
	r.told(Started)
	for range 20 {
		r.now = r.now.Add(26 * time.Hour)
		r.tick()
		r.told()
	}
	r.ran("start " + one)
}

// However much there is to tell, what comes after it still arrives.
func TestALongEventHoldsNothingUp(t *testing.T) {
	r := newRig(t)
	r.host.status = strings.Repeat("<\x01", 1<<20)
	r.send(r.laptop, Command{Op: Status})
	r.send(r.laptop, Command{Op: Stop, Ticket: one})
	r.tick()
	r.told(Report, Stopped)
}

// Ended by Ctrl-C in the middle, a command was not refused: what became of it is not known.
func TestACommandCutOffByTheEndOfListen(t *testing.T) {
	for _, c := range []Command{start(one), {Op: Stop, Ticket: one}, {Op: Answer, Ticket: one, Question: "x", Text: "y"}} {
		t.Run(string(c.Op), func(t *testing.T) {
			r := newRig(t)
			r.send(r.laptop, c)
			must(t, r.server.Repo.Fetch())
			ctx, cancel := context.WithCancel(context.Background())
			r.host.cut, r.host.fail = cancel, errors.New("signal: killed")
			if err := r.l.Tick(ctx); !errors.Is(err, context.Canceled) {
				t.Errorf("tick: %v", err)
			}
			r.host.cut, r.host.fail = nil, nil
			r.host.looks[one] = Look{Lane: "todo", Working: true}
			must(t, r.l.Open())
			r.tick()
			r.told(Interrupted)
			if (r.l.st.Tracks[one] != nil) != (c.Op == Start) {
				t.Errorf("followed: %v", r.l.st.Tracks)
			}
			if len(r.host.calls) != 1 {
				t.Errorf("carried out %q", r.host.calls)
			}
		})
	}
}

func TestAStopCutOffStillTakesTheStartOut(t *testing.T) {
	r := newRig(t)
	r.host.full = true
	r.send(r.laptop, start(one))
	r.tick()
	r.told(Waiting)
	r.send(r.laptop, Command{Op: Stop, Ticket: one})
	must(t, r.server.Repo.Fetch())
	ctx, cancel := context.WithCancel(context.Background())
	r.host.cut, r.host.fail = cancel, errors.New("signal: killed")
	if err := r.l.Tick(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("tick: %v", err)
	}
	r.host.cut, r.host.fail, r.host.full = nil, nil, false
	must(t, r.l.Open())
	r.tick()
	r.told(Interrupted)
	r.ran("stop " + one)
}

// A clock that is wrong for a while, either way, lets nothing through afterwards.
func TestAClockThatWasWrong(t *testing.T) {
	for name, wrong := range map[string]time.Time{"past": time.Unix(0, 0), "future": time.Now().AddDate(70, 0, 0)} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			right := r.now
			r.send(r.laptop, Command{Op: Status})
			r.tick()
			r.told(Report)
			r.send(r.laptop, Command{Op: Stop, Ticket: one})
			r.now = wrong
			r.tick()
			r.now = right
			if name == "past" {
				r.send(r.laptop, start(one))
				r.tick()
				r.tick()
				r.ran("start " + one)
				return
			}
			r.tick() // read as a week old, it was never taken: it is carried out once
			r.tick()
			r.ran("stop " + one)
		})
	}
}

func TestAWaitingStartOutlivesALostConnection(t *testing.T) {
	r := newRig(t)
	r.host.full = true
	r.send(r.laptop, start(one))
	r.tick()
	r.told(Waiting)
	r.host.away = true
	r.tick()
	r.told()
	r.host.away, r.host.full = false, false
	r.tick()
	r.told(Started)
}

// Stop and start sent one after the other mean a new worker, in this order only.
func TestAStopIsForWhatWasSentBeforeIt(t *testing.T) {
	r := newRig(t)
	r.send(r.laptop, Command{Op: Stop, Ticket: one})
	r.send(r.laptop, start(one))
	r.tick()
	r.told(Stopped, Started)
	r.ran("stop "+one, "start "+one)

	r.host.full = true
	r.send(r.laptop, start(two))
	r.tick()
	r.told(Waiting)
	r.host.fail = errors.New("herdr gave no answer")
	r.send(r.laptop, Command{Op: Stop, Ticket: two})
	r.tick()
	if got := r.told(Refused); !strings.Contains(got[0].Text, "out of the queue") || !strings.Contains(got[0].Text, "herdr gave no answer") {
		t.Errorf("told %q", got[0].Text)
	}
}

func TestTheLastNameOfAComputerCounts(t *testing.T) {
	r := newRig(t)
	r.tick()
	r.l.Name = "newname"
	must(t, r.l.Open())
	r.tick()
	for range 3 {
		r.news()
		if _, err := r.laptop.Find("newname"); err != nil {
			t.Fatal(err)
		}
	}
}

// Allowed while the listener runs, a computer learns the name without asking.
func TestAComputerAllowedLaterIsGreeted(t *testing.T) {
	r := newRig(t)
	_, err := r.server.Allow(self(t, r.laptop), false)
	must(t, err)
	r.tick()
	r.news()
	// It is told of the workers here, and with that the name, but may ask for nothing.
	in, err := r.laptop.Read()
	must(t, err)
	if slices.ContainsFunc(in.Events, func(g Got) bool { return g.Event.Kind != Workers }) {
		t.Errorf("greeted a computer that is not allowed: %+v", in.Events)
	}
	_, err = r.server.Allow(self(t, r.laptop), true)
	must(t, err)
	r.tick()
	r.news()
	in, err = r.laptop.Read()
	must(t, err)
	if !slices.ContainsFunc(in.Events, func(g Got) bool { return g.Event.Kind == Hello }) {
		t.Errorf("not greeted: %+v", in.Events)
	}
}

// The listener moves to another clone on the same computer: what waited does not start
// there, or later in the old one, and the sender is told.
func TestTheListenerMovesToAnotherClone(t *testing.T) {
	r := newRig(t)
	r.host.looks[one] = Look{Lane: "todo", Working: true}
	r.send(r.laptop, start(one))
	r.tick()
	r.told(Started)
	r.host.full = true
	r.send(r.laptop, start(two))
	r.tick()
	r.told(Waiting)
	r.host.full = false

	old := r.server
	r.server = r.computer("second", "ada", old.Box.Home)
	know(t, r.server, r.laptop)
	_, err := r.server.Allow(self(t, r.laptop), true)
	must(t, err)
	for _, n := range []*Node{r.server, old} {
		r.l.Node = n
		r.server = n
		must(t, r.l.Open())
		r.tick()
	}
	r.told(Interrupted, Interrupted)
	r.ran("start " + one)
}

// Cut off in the old clone, a command may have done something there.
func TestACommandCutOffBeforeTheMove(t *testing.T) {
	r := newRig(t)
	r.send(r.laptop, start(one))
	must(t, r.server.Repo.Fetch())
	ctx, cancel := context.WithCancel(context.Background())
	r.host.cut, r.host.fail = cancel, errors.New("signal: killed")
	if err := r.l.Tick(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("tick: %v", err)
	}
	r.host.cut, r.host.fail = nil, nil
	r.server = r.computer("second", "ada", r.server.Box.Home)
	know(t, r.server, r.laptop)
	_, err := r.server.Allow(self(t, r.laptop), true)
	must(t, err)
	r.l.Node = r.server
	must(t, r.l.Open())
	r.tick()
	if got := r.told(Interrupted); !strings.Contains(got[0].Text, "old clone there first") || strings.Contains(got[0].Text, "again") {
		t.Errorf("told %q", got[0].Text)
	}
	r.ran("start " + one)
}

// Seen before anybody listened, a command still counts once its computer is allowed in
// time, and the inbox says so.
func TestAllowedBeforeAnybodyListened(t *testing.T) {
	for name, c := range map[string]struct {
		later time.Duration
		want  Kind
	}{"in time": {time.Minute, Started}, "too late": {2 * time.Hour, Refused}} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			_, err := r.server.Allow(self(t, r.laptop), false)
			must(t, err)
			r.send(r.laptop, start(one))
			must(t, r.server.Repo.Fetch())
			in, err := r.server.Read()
			must(t, err)
			if len(in.Entries) != 1 || !strings.Contains(in.Entries[0].Text, "within an hour of its sending") {
				t.Errorf("entries %+v", in.Entries)
			}
			_, err = r.server.Allow(self(t, r.laptop), true)
			must(t, err)
			r.now = r.now.Add(c.later)
			r.tick()
			r.told(c.want)
		})
	}
}

// Taking the permission back says nothing about what was carried out before.
func TestWhatWasCarriedOutIsNotReportedAsRefused(t *testing.T) {
	r := newRig(t)
	r.send(r.laptop, start(one))
	r.tick()
	_, err := r.server.Allow(self(t, r.laptop), false)
	must(t, err)
	r.tick()
	if got := r.refusals(); len(got) != 0 {
		t.Errorf("reported %q", got)
	}
}

// Acknowledging one refusal does not hide the next.
func TestEveryRefusedCommandIsReported(t *testing.T) {
	r := newRig(t)
	_, err := r.server.Allow(self(t, r.laptop), false)
	must(t, err)
	third := r.computer("third", "ada", t.TempDir())
	know(t, third, r.server)
	for n := 2; n <= 4; n += 2 {
		r.send(r.laptop, start(one))
		r.send(third, start(one))
		r.tick()
		r.tick()
		if got := r.refusals(); len(got) != n {
			t.Errorf("reported %q, want %d", got, n)
		}
	}
}

// blocked puts a folder where the listener wants to write a file, until it is called.
func blocked(t *testing.T, path string) (free func()) {
	t.Helper()
	_, err := os.Stat(path)
	had := err == nil
	if had {
		must(t, os.Rename(path, path+".aside"))
	}
	must(t, os.MkdirAll(filepath.Join(path, "x"), 0o700))
	return func() {
		must(t, os.Rename(path, path+".was"))
		if had {
			must(t, os.Rename(path+".aside", path))
		}
	}
}

// Whatever cannot be written while a command is taken, it is checked before it is
// carried out, and carried out once.
func TestACommandThatCouldNotBeWrittenDown(t *testing.T) {
	for name, file := range map[string]func(*rig) string{
		"queue": func(r *rig) string { return r.l.path() },
		"seen":  func(r *rig) string { return filepath.Join(r.server.Box.Home, seenFile) + ".lock" },
	} {
		for when, c := range map[string]struct {
			late time.Duration
			want Kind
			ran  []string
		}{
			"fresh": {0, Stopped, []string{"stop " + one}},
			"late":  {2 * time.Hour, Refused, nil},
		} {
			for _, again := range []string{"tick", "open"} {
				t.Run(name+" "+when+" "+again, func(t *testing.T) {
					r := newRig(t)
					r.send(r.laptop, Command{Op: Stop, Ticket: one})
					r.now = r.now.Add(c.late)
					must(t, r.server.Repo.Fetch())
					free := blocked(t, file(r))
					for range 2 {
						if err := r.l.Tick(context.Background()); err == nil {
							t.Error("the tick says nothing")
						}
					}
					r.ran()
					free()
					if again == "open" {
						must(t, r.l.Open())
					}
					r.tick()
					r.tick()
					r.told(c.want)
					r.ran(c.ran...)
				})
			}
		}
	}
}

// A command that was taken in time and stood in the queue is not carried out late. Only a
// start whose sender knows that it waits is, if its ticket is still the same.
func TestACommandThatStoodInTheQueue(t *testing.T) {
	t.Run("listener ended before its turn", func(t *testing.T) {
		r := newRig(t)
		r.send(r.laptop, start(one))
		r.send(r.laptop, Command{Op: Stop, Ticket: two})
		must(t, r.server.Repo.Fetch())
		ctx, cancel := context.WithCancel(context.Background())
		r.host.cut, r.host.fail = cancel, errors.New("signal: killed")
		if err := r.l.Tick(ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("tick: %v", err)
		}
		r.host.cut, r.host.fail = nil, nil
		r.now = r.now.Add(24 * time.Hour)
		must(t, r.l.Open())
		r.tick()
		r.told(Interrupted, Refused)
		r.ran("start " + one)
	})
	t.Run("a start that waits for room", func(t *testing.T) {
		r := newRig(t)
		r.host.full = true
		r.send(r.laptop, start(one))
		r.tick()
		r.told(Waiting)
		r.now = r.now.Add(24 * time.Hour)
		r.host.full = false
		r.host.looks[one] = Look{Lane: "todo", Working: true}
		r.tick()
		r.told(Started)
	})
}

// Taken back while an earlier command is carried out, the permission is gone for the next.
func TestAllowedIsReadForEachCommand(t *testing.T) {
	r := newRig(t)
	r.send(r.laptop, start(one))
	r.send(r.laptop, start(two))
	r.host.atStart = func() {
		_, err := r.server.Allow(self(t, r.laptop), false)
		must(t, err)
	}
	r.tick()
	r.told(Started, Refused)
	r.ran("start " + one)
}

// A stop that comes too late for a worker still keeps the start before it from starting.
func TestALateStopTakesTheWaitingStartOut(t *testing.T) {
	r := newRig(t)
	r.host.full = true
	r.send(r.laptop, start(one))
	r.tick()
	r.told(Waiting)
	r.send(r.laptop, Command{Op: Stop, Ticket: one})
	r.now = r.now.Add(2 * time.Hour)
	r.host.full = false
	must(t, r.l.Open())
	r.tick()
	r.tick()
	if got := r.told(Refused); !strings.Contains(got[0].Text, "taken out of the queue") {
		t.Errorf("told %q", got[0].Text)
	}
	r.ran()
}

// second is one more computer of ada's that the server knows, and allows or not.
func (r *rig) second(allowed bool) *Node {
	r.t.Helper()
	n := r.computer("second", "ada", r.t.TempDir())
	know(r.t, n, r.server)
	know(r.t, r.server, n)
	if allowed {
		_, err := r.server.Allow(self(r.t, n), true)
		must(r.t, err)
	}
	return n
}

// A stop without permission does nothing at all, however it got into the queue.
func TestAStopWithoutPermissionLeavesTheStartAlone(t *testing.T) {
	for name, late := range map[string]time.Duration{"in time": time.Minute, "late": 2 * time.Hour} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			other := r.second(false)
			r.host.full = true
			r.send(r.laptop, start(one))
			r.tick()
			r.told(Waiting)
			r.now = r.now.Add(time.Second)
			r.send(other, Command{Op: Stop, Ticket: one})
			r.now = r.now.Add(late)
			r.host.full = false
			r.tick()
			r.told(Started)
			r.ran("start " + one)
		})
	}
}

// What two computers sent may be read in any order and dated by clocks that differ. A
// stop among it wins, whatever their keys are called.
func TestAStopFromOneComputerAndAStartFromAnother(t *testing.T) {
	for _, clock := range []time.Duration{-5 * time.Minute, 0, 5 * time.Minute} {
		for _, stopFirst := range []bool{false, true} {
			for _, swap := range []bool{false, true} {
				t.Run(fmt.Sprint(clock, stopFirst, swap), func(t *testing.T) {
					r := newRig(t)
					starts, stops := r.laptop, r.second(true)
					if swap {
						starts, stops = stops, starts
					}
					right := r.now
					send := func(stop bool) {
						if stop {
							r.now = right.Add(clock)
							r.send(stops, Command{Op: Stop, Ticket: one})
						} else {
							r.now = right
							r.send(starts, start(one))
						}
					}
					send(stopFirst)
					send(!stopFirst)
					r.now = right
					r.host.fail = ErrNoWorker
					r.tick()
					r.host.fail = nil
					r.tick()
					r.ran("stop " + one)
				})
			}
		}
	}
}

// The start waits and its sender knows; the stop comes later from a computer whose clock
// is behind, or from the same one after its clock was set back.
func TestAStopWithAnEarlierTimeThanTheStart(t *testing.T) {
	for _, same := range []bool{false, true} {
		t.Run(fmt.Sprint(same), func(t *testing.T) {
			r := newRig(t)
			from := r.laptop
			if !same {
				from = r.second(true)
			}
			r.host.full = true
			r.send(r.laptop, start(one))
			r.tick()
			r.told(Waiting)
			r.now = r.now.Add(-5 * time.Minute)
			r.send(from, Command{Op: Stop, Ticket: one})
			r.host.full, r.host.fail = false, ErrNoWorker
			r.tick()
			r.host.fail = nil
			r.tick()
			r.told(Stopped)
			r.ran("stop " + one)
		})
	}
}

// Ended right after a command was marked as taken, a listener does not know more.
func TestAListenerEndedBetweenTakingAndTheQueue(t *testing.T) {
	r := newRig(t)
	r.send(r.laptop, start(one))
	must(t, r.server.Repo.Fetch())
	in, err := r.server.Read()
	must(t, err)
	g := in.Commands[0]
	j := job{ID: g.ID, From: g.From.ID, At: g.At, Cmd: *g.Command}
	r.l.st.Jobs = []job{j}
	must(t, r.l.save())
	_, err = r.l.take(j)
	must(t, err)
	must(t, r.l.Open())
	r.tick()
	r.told(Refused)
	r.ran()
}

// A damaged record is not read as an empty one, which would carry old commands out.
func TestADamagedRecordStopsTheListener(t *testing.T) {
	r := newRig(t)
	r.send(r.laptop, start(one))
	path := filepath.Join(r.server.Box.Home, seenFile)
	must(t, os.WriteFile(path, []byte("{"), 0o600))
	must(t, r.server.Repo.Fetch())
	if err := r.l.Tick(context.Background()); err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("tick: %v", err)
	}
	r.ran()
}

// Two clones on one computer have one key and write one ref.
func TestTwoSendersOnOneRef(t *testing.T) {
	r := newRig(t)
	second := r.computer("second", "ada", r.laptop.Box.Home)
	know(t, second, r.server)
	r.send(r.laptop, Command{Op: Stop, Ticket: one})
	r.send(second, Command{Op: Stop, Ticket: two})
	r.send(r.laptop, Command{Op: Status})
	r.tick()
	r.ran("stop "+one, "stop "+two)
}
