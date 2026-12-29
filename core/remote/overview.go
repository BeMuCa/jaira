package remote

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
)

const (
	// QuietAfter is how long after its last line a computer counts as quiet: whether
	// its workers still run is not known then. Lines come only when something changes.
	QuietAfter = 30 * time.Minute
	// flipEvery is how often a change that is only between working and idle is told:
	// a worker makes it with every turn.
	flipEvery = 10 * time.Minute
	// maxWorkers and maxQuestion keep the list within one sealed line.
	maxWorkers  = 60
	maxQuestion = 200
)

// Worker is an agent on a computer, as the overview shows it.
type Worker struct {
	// Ticket is the six-character handle.
	Ticket string `json:"ticket"`
	Lane   string `json:"lane,omitempty"` // "" when the ticket is off the board
	Role   string `json:"role"`           // worker, dispatch, or the one lane it was started on
	State  string `json:"state"`          // as 'jaira worker ls' names it
	// Question is the ticket's open one, and Waits says that a person is needed.
	Question string    `json:"question,omitempty"`
	Waits    bool      `json:"waits,omitempty"`
	Since    time.Time `json:"since"`
}

// shown is the overview a computer has: its line on the ref, and when it was sent.
type shown struct {
	ID      string    `json:"id"`
	At      time.Time `json:"at"`
	Workers []Worker  `json:"workers"`
}

// overview is the event that lists the workers here, nil when they are not known.
func (l *Listener) overview() *Event {
	if l.here == nil {
		return nil
	}
	e := &Event{Kind: Workers, Host: l.Name}
	for _, w := range l.here[:min(len(l.here), maxWorkers)] {
		w.Question = inbox.Clean(cut(w.Question, maxQuestion))
		e.Workers = append(e.Workers, w)
	}
	if more := len(l.here) - maxWorkers; more > 0 {
		e.Text = fmt.Sprintf("%d more workers run there", more)
	}
	return e
}

// isDue says whether the computer has to be told about the workers again.
func (l *Listener) isDue(id string) bool {
	was, ok := l.st.Shown[id]
	age := l.now().Sub(was.At)
	switch {
	case !ok || !reflect.DeepEqual(steady(was.Workers), steady(l.here)):
		return true
	case age > eventFor-24*time.Hour: // before it is too old to be read
		return true
	}
	return age >= flipEvery && !reflect.DeepEqual(inUTC(was.Workers), inUTC(l.here))
}

// steady is the workers without what changes with every turn of theirs.
func steady(ws []Worker) []Worker {
	out := inUTC(ws)
	for i := range out {
		switch out[i].State {
		case "dialog", "question", "gone":
		default:
			out[i].State = ""
		}
	}
	return out
}

// inUTC is a copy that compares equal to one read back from a file.
func inUTC(ws []Worker) []Worker {
	out := append([]Worker{}, ws...)
	for i := range out {
		out[i].Since = out[i].Since.UTC().Round(0)
	}
	return out
}

// Computer is another computer of the user's, as its last lines tell.
type Computer struct {
	Peer
	// Heard is when it wrote last, by its own clock; zero for never, or not for a
	// week. Quiet says that this is too long ago to go by.
	Heard time.Time
	Quiet bool
	// Listed is when it told of its Workers last, by its own clock.
	Listed  time.Time
	Workers []Worker
	// Problem is what is wrong with what it told, "" for nothing.
	Problem string
}

// Computers are the user's other confirmed computers and the workers on them, from
// what the clone's refs hold. It fetches nothing.
func (n *Node) Computers() ([]Computer, error) {
	in, err := n.Read() // before Peers: it learns their names
	if err != nil {
		return nil, err
	}
	peers, err := n.Peers()
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Computer
	for _, p := range peers {
		if p.Here {
			continue
		}
		c := Computer{Peer: p}
		for _, g := range in.Events {
			if g.From.ID != p.ID {
				continue
			}
			if g.At.After(c.Heard) {
				c.Heard = g.At
			}
			if g.Event.Kind == Workers {
				c.Listed = g.At
				c.Workers, c.Problem = g.Event.Workers, inbox.Clean(g.Event.Text)
			}
		}
		age := n.now().Sub(c.Heard)
		c.Quiet = age > QuietAfter
		if age < -clockSkew {
			c.Quiet = true
			c.Problem = fmt.Sprintf("its clock is %s ahead of this computer's, so how old its news is cannot be told", (-age).Round(time.Minute))
		}
		out = append(out, c)
	}
	return out, nil
}
