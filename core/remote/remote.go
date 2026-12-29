// Package remote lets one computer of a person start and steer workers on another
// one of theirs, over git refs and without ssh. What may be asked, and by whom, is
// docs/adr/0081.
//
// A computer writes sealed lines (core/inbox, SealControl) to the ref
// refs/jaira/control/<recipient>/<sender>: commands one way, events the other. Node
// reads and writes them, Listener carries the commands out.
package remote

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

const (
	// CommandFor is how long a command may take to arrive. One that is older is
	// refused, so nobody can hold one back and let it out later.
	CommandFor = time.Hour
	// clockSkew is how far ahead of this computer's clock a sender's may be.
	clockSkew = 10 * time.Minute
	// eventFor is how long a line stays on its ref, and how old an event may be.
	eventFor = 7 * 24 * time.Hour
	// maxLines bounds what one ref carries, and what is read of one.
	maxLines = 200
	// maxStrangers bounds how many unknown senders are reported.
	maxStrangers = 20
	// MaxText is the longest answer, in characters.
	MaxText = inbox.MaxText
)

// Op is what a command asks for. There are these five and no other.
type Op string

const (
	Start  Op = "start"
	Stop   Op = "stop"
	Status Op = "status"
	Answer Op = "answer"
	// Continue has the ticket's worker go on, after somebody gave the ticket back.
	Continue Op = "continue"
)

// starts says whether the command ends with a worker at the ticket.
func (o Op) starts() bool { return o == Start || o == Continue }

// Command is one of the five. No field is ever run, or handed to a shell.
type Command struct {
	Op Op `json:"op"`
	// Ticket is the full id; "" for a Status, which is about all workers.
	Ticket string `json:"ticket,omitempty"`
	// Blob and Tip are the state a Start is for: the blob of the ticket on its ref as
	// the sender saw it, and the commit its branch was at on origin, "" for none.
	Blob string `json:"blob,omitempty"`
	Tip  string `json:"tip,omitempty"`
	// Stand is the StandID a Continue is for. Not the blob: a note written after the
	// ticket was given back changes nothing about who has to work it.
	Stand string `json:"stand,omitempty"`
	// Claim is the ClaimID a Stop is for, "" where the ticket named no computer.
	Claim string `json:"claim,omitempty"`
	// Question is the QuestionID an Answer is for, and Text the answer.
	Question string `json:"question,omitempty"`
	Text     string `json:"text,omitempty"`
}

var (
	commit = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	stand  = regexp.MustCompile(`^[0-9a-f]{16}$`)
)

// Check says what is wrong with a command, on the way out and on the way in. A field
// that does not belong to its Op is wrong too.
func (c Command) Check() error {
	only := Command{Op: c.Op, Ticket: c.Ticket}
	switch c.Op {
	case Start:
		only.Blob, only.Tip = c.Blob, c.Tip
		if !commit.MatchString(c.Blob) || c.Tip != "" && !commit.MatchString(c.Tip) {
			return errors.New("it does not say which state of the ticket it is for")
		}
	case Continue:
		only.Stand = c.Stand
		if !stand.MatchString(c.Stand) {
			return errors.New("it does not say which state of the ticket it is for")
		}
	case Answer:
		only.Question, only.Text = c.Question, c.Text
		if c.Question == "" || strings.TrimSpace(c.Text) == "" {
			return errors.New("an answer needs a question and a text")
		}
		if n := utf8.RuneCountInString(c.Text); n > MaxText || !utf8.ValidString(c.Text) {
			return fmt.Errorf("an answer has at most %d characters", MaxText)
		}
	case Stop:
		only.Claim = c.Claim
		if c.Claim != "" && !stand.MatchString(c.Claim) {
			return errors.New("it does not say which worker it is for")
		}
	case Status:
		only.Ticket = ""
	default:
		return fmt.Errorf("unknown command %q", inbox.Clean(cut(string(c.Op), 40)))
	}
	if c != only {
		return fmt.Errorf("it carries more than %s takes", c.Op)
	}
	if c.Op != Status && !ticket.ValidID(c.Ticket) {
		return errors.New("it names no ticket")
	}
	return nil
}

// QuestionID names a question, so an answer to an earlier one is not taken for it.
func QuestionID(question string) string { return shortID(strings.TrimSpace(question)) }

func shortID(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

// ClaimID names the claim of a computer on a ticket: which one works it since when. ""
// for none.
func ClaimID(t *ticket.Ticket) string {
	on, _, _ := t.Doc().Scalar(ticket.FieldWorkerOn)
	if on == "" {
		return ""
	}
	return shortID(on)
}

// StandID names where a ticket stands: its lane, its round, and which computer it is
// worked on since when.
func StandID(t *ticket.Ticket) string {
	on, _, _ := t.Doc().Scalar(ticket.FieldWorkerOn)
	return shortID(fmt.Sprintf("%s\n%d\n%s", t.Status, ticket.CurrentRound(t), on))
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// Kind is what an event tells.
type Kind string

const (
	Hello       Kind = "hello" // the listener is up, or has just allowed the reader
	Started     Kind = "started"
	Lane        Kind = "lane"
	Question    Kind = "question"
	Dialog      Kind = "dialog"
	Done        Kind = "done"
	Crashed     Kind = "crashed"
	Stopped     Kind = "stopped"
	Answered    Kind = "answered"
	Report      Kind = "status"
	Waiting     Kind = "waiting" // no room: the start stands in the queue
	Changed     Kind = "changed" // the ticket is not the one the person saw
	Refused     Kind = "refused"
	Taken       Kind = "taken" // a Continue has the ticket now; what comes of it follows
	Continued   Kind = "continued"
	Still       Kind = "still"       // its worker stands still in an agent's lane
	Interrupted Kind = "interrupted" // the listener ended while it carried it out
	Workers     Kind = "workers"     // all workers there, for the overview; not news
)

// Event is what a listener tells the computer a command came from.
type Event struct {
	Kind   Kind   `json:"kind"`
	Ticket string `json:"ticket,omitempty"`
	Lane   string `json:"lane,omitempty"`
	Text   string `json:"text,omitempty"`
	// Host is what the computer calls itself.
	Host string `json:"host"`
	// For is the ID of the command it answers.
	For string `json:"for,omitempty"`
	// Workers are those of a Workers event; Text says when some were left out.
	Workers []Worker `json:"workers,omitempty"`
}

// line is what a control line carries: one of the two.
type line struct {
	Command *Command `json:"command,omitempty"`
	Event   *Event   `json:"event,omitempty"`
}

// Repo is what the lines travel in. *gitref.Repo implements it.
type Repo interface {
	Fetch() error
	ReadControl(to, from string) ([]byte, string, error)
	WriteControl(to, from string, content []byte, lease string) (string, error)
	ListControl(to string) ([]string, error)
}

// Node is this computer in one clone.
type Node struct {
	Box  *inbox.Box
	Repo Repo
}

func (n *Node) now() time.Time {
	if n.Box.Now != nil {
		return n.Box.Now()
	}
	return time.Now()
}

// Peer is one computer of this user.
type Peer struct {
	ID          string `json:"id"`
	Fingerprint string `json:"fingerprint"`
	Name        string `json:"name"` // as it called itself last, "" before it did
	Allowed     bool   `json:"allowed"`
	Here        bool   `json:"this_computer"`
	key         inbox.Key
}

// Called is the name to show for a peer.
func (p Peer) Called() string {
	if p.Name != "" {
		return inbox.Clean(p.Name)
	}
	return p.Fingerprint
}

// The two files this clone keeps about peers, by ID. The allow list is the person's
// word and nothing but Allow writes it.
const (
	allowedFile = "remote-allowed.json"
	namesFile   = "remote-names.json"
)

// Peers are this user's computers, this one first. Only confirmed keys are among them
// (jaira people trust --own). fs.ErrNotExist means this computer has no key yet.
func (n *Node) Peers() ([]Peer, error) {
	own, others, err := n.Box.MyKeys()
	if err != nil {
		return nil, err
	}
	allowed, names := map[string]string{}, map[string]string{}
	if err := errors.Join(load(filepath.Join(n.Box.Dir, allowedFile), &allowed), load(filepath.Join(n.Box.Dir, namesFile), &names)); err != nil {
		return nil, err
	}
	out := []Peer{{ID: own.ID(), Fingerprint: own.Fingerprint(), Here: true, key: own}}
	for _, k := range others {
		id := k.ID()
		out = append(out, Peer{ID: id, Fingerprint: k.Fingerprint(), Name: names[id], Allowed: allowed[id] == k.Word, key: k})
	}
	return out, nil
}

var (
	// ErrNoPeer means no confirmed computer of this user is meant.
	ErrNoPeer = errors.New("no confirmed computer of yours has that name or fingerprint")
	// ErrTwoPeers means the name fits more than one.
	ErrTwoPeers = errors.New("two of your computers have that name; use the fingerprint")
)

// Find is the other computer called name, or with that fingerprint.
func (n *Node) Find(name string) (Peer, error) {
	peers, err := n.Peers()
	if err != nil {
		return Peer{}, err
	}
	id := inbox.TypedID(name)
	var found []Peer
	for _, p := range peers {
		if p.Here {
			continue
		}
		if p.ID == id {
			return p, nil
		}
		if p.Name != "" && strings.EqualFold(p.Name, strings.TrimSpace(name)) {
			found = append(found, p)
		}
	}
	switch len(found) {
	case 0:
		return Peer{}, ErrNoPeer
	case 1:
		return found[0], nil
	}
	return Peer{}, ErrTwoPeers
}

// Allow lets the computer with this fingerprint send commands to this clone, or no
// longer.
func (n *Node) Allow(fingerprint string, yes bool) (Peer, error) {
	p, err := n.Find(fingerprint)
	if err != nil {
		if yes || !errors.Is(err, ErrNoPeer) {
			return p, err
		}
		// A key that is off the people list can still be taken off this one.
		p = Peer{ID: inbox.TypedID(fingerprint), Fingerprint: fingerprint}
	}
	allowed, had := map[string]string{}, false
	err = change(filepath.Join(n.Box.Dir, allowedFile), &allowed, func() {
		if _, had = allowed[p.ID]; yes {
			allowed[p.ID] = p.key.Word
		} else {
			delete(allowed, p.ID)
		}
	})
	if err == nil && !yes && !had {
		return p, ErrNoPeer
	}
	p.Allowed = yes
	return p, err
}

// post writes lines to another computer and returns their IDs. The line with the ID
// replaces, "" for none, goes. It needs the remote: with an error nothing arrived.
func (n *Node) post(to Peer, replaces string, lines ...line) ([]string, error) {
	own, _, err := n.Box.MyKeys()
	if err != nil {
		return nil, err
	}
	var add [][]byte
	var ids []string
	for _, l := range lines {
		sealed, id, err := n.Box.SealControl(to.key, l)
		if err != nil {
			return nil, err
		}
		add, ids = append(add, sealed), append(ids, id)
	}
	for try := 0; ; try++ {
		content, lease, err := n.Repo.ReadControl(to.ID, own.ID())
		if err != nil && !errors.Is(err, gitref.ErrNoRef) {
			return nil, err
		}
		var all [][]byte
		for _, l := range split(content) {
			if n.now().Sub(inbox.ControlAt(l)) < eventFor && (replaces == "" || inbox.ControlID(l, to.ID, own.ID()) != replaces) {
				all = append(all, l)
			}
		}
		all = append(all, add...)
		all = all[max(0, len(all)-maxLines):]
		commit, err := n.Repo.WriteControl(to.ID, own.ID(), append(bytes.Join(all, []byte("\n")), '\n'), lease)
		if err == nil || commit != "" {
			return ids, nil
		}
		// Another clone on this computer has the same key and writes the same ref.
		if !errors.Is(err, gitref.ErrRaceLost) {
			return nil, err
		}
		if try == 3 {
			return nil, gitref.Refused(err)
		}
		if err := n.Repo.Fetch(); err != nil {
			return nil, err
		}
	}
}

// Send sends a command and returns its ID.
func (n *Node) Send(to Peer, c Command) (string, error) {
	if err := c.Check(); err != nil {
		return "", err
	}
	ids, err := n.post(to, "", line{Command: &c})
	if err != nil {
		return "", err
	}
	return ids[0], nil
}

func split(content []byte) [][]byte {
	var out [][]byte
	for _, l := range bytes.Split(content, []byte("\n")) {
		if len(bytes.TrimSpace(l)) > 0 {
			out = append(out, l)
		}
	}
	return out[max(0, len(out)-maxLines):]
}

// Got is a command or an event that is proven to be from From.
type Got struct {
	ID      string
	At      time.Time
	From    Peer
	Command *Command
	Event   *Event
	// Bad says why the command must not be carried out, whatever it is.
	Bad string
}

// Inbound is what the clone's refs hold for this computer.
type Inbound struct {
	Commands, Events []Got
	// Entries belong in the inbox: what was refused, and the events.
	Entries []inbox.Entry
}

// Read opens what other computers wrote to this one. It fetches nothing. What is not
// proven to be from a computer of this user is reported, never returned.
func (n *Node) Read() (*Inbound, error) {
	in := &Inbound{}
	peers, err := n.Peers()
	if errors.Is(err, fs.ErrNotExist) {
		return in, nil // no key: nobody can have written to it
	}
	if err != nil {
		return nil, err
	}
	senders, err := n.Repo.ListControl(peers[0].ID)
	if err != nil {
		return nil, err
	}
	seen, err := n.seen()
	if err != nil {
		return nil, err
	}
	names, strangers := map[string]string{}, 0
	for _, from := range senders {
		i := slices.IndexFunc(peers, func(p Peer) bool { return !p.Here && p.ID == from })
		if i < 0 {
			if strangers++; strangers <= maxStrangers {
				_, at, _ := n.Repo.ReadControl(peers[0].ID, from)
				in.refuse("stranger:"+cut(from, 40)+":"+at, "a computer with key "+inbox.Clean(cut(from, 40))+
					" wrote commands for this one, and it is not one of your confirmed computers. Nothing was read or started. If it is yours, confirm it first: jaira people trust --own", n.now())
			}
			continue
		}
		p := peers[i]
		content, _, err := n.Repo.ReadControl(peers[0].ID, from)
		if err != nil {
			in.refuse("unreadable:"+from, "what "+p.Called()+" wrote to this computer cannot be read, so nothing of it was started", n.now())
			continue
		}
		var forged []byte
		for _, raw := range split(content) {
			c, err := n.Box.OpenControl(raw, p.key)
			if err != nil {
				forged = raw
				continue
			}
			g := Got{ID: c.ID, At: c.At, From: p}
			if n.now().Sub(g.At) > eventFor {
				continue // its sender takes it away with the next line it writes
			}
			var l line
			dec := json.NewDecoder(bytes.NewReader(c.Body))
			dec.DisallowUnknownFields()
			err = dec.Decode(&l)
			switch {
			case err == nil && l.Event != nil && l.Command == nil:
				g.Event = l.Event
				if l.Event.Host != "" {
					names[p.ID] = cut(l.Event.Host, 60) // the last line's counts
				}
				in.Events = append(in.Events, g)
				if e, ok := g.entry(); ok {
					in.Entries = append(in.Entries, e)
				}
				continue
			case err != nil || l.Command == nil || l.Event != nil:
				g.Command, g.Bad = &Command{}, "this jaira does not know the command; update jaira on both computers"
			default:
				g.Command = l.Command
				if err := l.Command.Check(); err != nil {
					g.Command, g.Bad = &Command{}, err.Error()
				}
			}
			if !p.Allowed {
				allow := "that computer is not allowed to start workers here. A person allows it on this computer, at a terminal: jaira worker allow " + p.Fingerprint
				g.Bad = allow + ". Then send it again"
				if _, had := seen[g.ID]; !had { // else it was carried out while it was allowed, or reported
					in.refuse("denied:"+g.ID, "a command from "+p.Called()+" was not carried out: "+allow+
						". If no 'jaira worker listen' has refused it by then, it is still carried out when that happens within an hour of its sending; otherwise send it again", n.now())
				}
			}
			in.Commands = append(in.Commands, g)
		}
		if forged != nil {
			sum := sha256.Sum256(forged)
			in.refuse("forged:"+from+":"+hex.EncodeToString(sum[:6]), "commands under the name of "+p.Called()+
				" are not signed by it, or were changed on the way. Nothing of them was started.", n.now())
		}
	}
	for _, p := range peers {
		if names[p.ID] == p.Name {
			delete(names, p.ID)
		}
	}
	if len(names) == 0 {
		return in, nil
	}
	have := map[string]string{}
	return in, change(filepath.Join(n.Box.Dir, namesFile), &have, func() {
		for id, name := range names {
			have[id] = name
		}
	})
}

func (in *Inbound) refuse(key, text string, at time.Time) {
	key = "control:" + key
	if !slices.ContainsFunc(in.Entries, func(e inbox.Entry) bool { return e.Key == key }) {
		in.Entries = append(in.Entries, inbox.Entry{Key: key, Kind: inbox.RefusedCommand, At: at.UTC(), Text: text})
	}
}

// entry is how the inbox shows an event; a hello and the overview's are not shown.
func (g Got) entry() (inbox.Entry, bool) {
	if g.Event.Kind == Hello || g.Event.Kind == Workers {
		return inbox.Entry{}, false
	}
	e := inbox.Entry{Key: "worker:" + g.ID, Kind: inbox.WorkerNews, From: g.From.Called(), At: g.At, Text: g.Event.String()}
	if ticket.ValidID(g.Event.Ticket) {
		e.ID = g.Event.Ticket
	}
	return e, true
}

// String is the event as a person reads it, without the ticket.
func (e Event) String() string {
	text := inbox.Clean(cut(e.Text, MaxText))
	with := func(s string) string {
		if text == "" {
			return s
		}
		return s + ": " + text
	}
	switch e.Kind {
	case Started:
		return with("its worker was started")
	case Lane:
		return "now in " + inbox.Clean(cut(e.Lane, 60))
	case Question:
		return with("its worker asks")
	case Dialog:
		return with("its worker waits at a dialog that only a person answers, on that computer")
	case Done:
		return "its worker is done, the ticket is in " + inbox.Clean(cut(e.Lane, 60))
	case Crashed:
		return with("its worker is gone although the ticket is not finished")
	case Stopped:
		return with("its worker was stopped")
	case Answered:
		return with("the answer reached its worker")
	case Report:
		return with("status")
	case Waiting:
		return with("the start waits for room")
	case Changed:
		return with("not started, the ticket is not what you saw")
	case Refused:
		return with("refused")
	case Taken:
		return with("taken up again there")
	case Continued:
		return with("its worker goes on")
	case Still:
		return with("its worker stands still in " + inbox.Clean(cut(e.Lane, 60)))
	case Interrupted:
		return with("not finished")
	}
	return with(inbox.Clean(cut(string(e.Kind), 40)))
}

// load reads a JSON file into v and leaves v alone when there is none. One that does
// not parse is an error: read as empty, it would forget what was refused or seen.
func load(path string, v any) error {
	raw, err := ticket.ReadAtomic(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s does not parse; repair or delete it: %w", path, err)
	}
	return nil
}

func save(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return ticket.WriteAtomicPrivate(path, append(raw, '\n'))
}

// change is load, fn and save under the file's lock.
func change(path string, v any, fn func()) error {
	unlock, err := ticket.LockFile(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	if err := load(path, v); err != nil {
		return err
	}
	fn()
	return save(path, v)
}

// Untold is the entries that this has not returned before for the same file.
func Untold(path string, entries []inbox.Entry) ([]inbox.Entry, error) {
	if len(entries) == 0 {
		return nil, nil
	}
	told := map[string]time.Time{}
	var out []inbox.Entry
	err := change(path, &told, func() {
		for key, at := range told {
			// A line is off its ref long before that.
			if time.Since(at) > 4*eventFor {
				delete(told, key)
			}
		}
		for _, e := range entries {
			if _, ok := told[e.Key]; !ok {
				told[e.Key] = time.Now().UTC()
				out = append(out, e)
			}
		}
	})
	return out, err
}
