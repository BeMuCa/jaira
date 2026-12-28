package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/BeMuCa/jaira/core/pr"
	"github.com/BeMuCa/jaira/core/ticket"
)

// state is how far jaira has read what it writes by itself.
type state struct {
	// Since is when the journal began. What happened before is history, not
	// news, whenever it gets here: a fresh clone reads its first refs only
	// after the journal began.
	Since time.Time `json:"since"`
	// Refs is the commit of each ticket ref up to which its lane changes are
	// in the journal.
	Refs map[string]string `json:"refs"`
	// Forge is about merged pull requests and releases.
	Forge Forge `json:"forge"`
}

// Forge is when merged pull requests and releases were last asked for. The
// zero value means nobody asked yet.
type Forge struct {
	// ReadAt is the last time the forge answered in full.
	ReadAt time.Time `json:"read_at,omitzero"`
	// Problem is why the last try did not, "" when it did.
	Problem string `json:"problem,omitempty"`
}

// readState is the state as last written; a missing or damaged one begins now.
func (j *Journal) readState() state {
	var st state
	b, err := ticket.ReadAtomic(j.file("state.json"))
	if err != nil || json.Unmarshal(b, &st) != nil || st.Since.IsZero() {
		return state{Since: time.Now().UTC().Truncate(time.Second)}
	}
	return st
}

// update runs change on the state under the lock, writes the facts it returns
// that happened since the journal began, and then the state: a crash between
// the two makes the next run find the facts already written.
func (j *Journal) update(change func(*state) ([]Entry, error)) error {
	unlock, err := j.lock()
	if err != nil {
		return err
	}
	defer unlock()
	st := j.readState()
	facts, err := change(&st)
	if err != nil {
		return err
	}
	var news []Entry
	for _, e := range facts {
		if e = e.clean(); !e.At.Before(st.Since) {
			news = append(news, e)
		}
	}
	if err := j.addFacts(byTime(news)); err != nil {
		return err
	}
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	if old, err := os.ReadFile(j.file("state.json")); err == nil && bytes.Equal(old, b) {
		return nil // most reads find nothing new
	}
	return ticket.WriteAtomic(j.file("state.json"), b)
}

// Forge reads that record.
func (j *Journal) Forge() Forge { return j.readState().Forge }

// ReadForge asks for the merged pull requests and the releases and appends
// those since the journal began that it does not hold yet.
func (j *Journal) ReadForge(ask func() (*pr.History, error), now time.Time) error {
	h, askErr := ask() // before the lock: it takes seconds
	err := j.update(func(st *state) ([]Entry, error) {
		st.Forge.Problem = ""
		if askErr != nil {
			st.Forge.Problem = OneLine(askErr.Error())
		} else {
			st.Forge.ReadAt = now.UTC().Truncate(time.Second)
		}
		if h == nil {
			return nil, nil
		}
		var facts []Entry
		for _, m := range h.Merged {
			facts = append(facts, Entry{At: m.At, Kind: Merged, Tickets: m.Tickets, Ref: "#" + strconv.Itoa(m.Number), Text: m.Title})
		}
		for _, r := range h.Released {
			facts = append(facts, Entry{At: r.At, Kind: Release, Ref: r.Tag, Text: r.Name})
		}
		return facts, nil
	})
	return errors.Join(askErr, err)
}
