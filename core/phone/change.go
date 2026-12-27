package phone

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"time"
)

// changeKept is how long the number of a change stays on file. The page keeps
// a form's number until it hears what became of it, so this is how long a
// press repeated after a lost answer finds what the first one made.
const changeKept = 24 * time.Hour

// Change is a write jaira web makes itself, with no cockpit: this package
// knows neither its kinds nor what is in its Body.
type Change struct {
	// ID is the phone's random number for this one change.
	ID   string          `json:"id"`
	Kind string          `json:"kind"`
	Body json.RawMessage `json:"body"`
	At   int64           `json:"at"`
}

// changeRecord is a change that was begun. Sum tells its content from another
// under the same number; Made is what became of it, absent until then.
type changeRecord struct {
	ID       string          `json:"id"`
	Received time.Time       `json:"received"`
	Sum      []byte          `json:"sum"`
	Made     json.RawMessage `json:"made,omitempty"`
}

// MadeBefore refuses a change whose number was used up by one that went
// through. A browser sends a request again by itself when the connection
// breaks, so the page may never have heard of the first.
type MadeBefore struct {
	error
	// Made is what became of the first; IsSame whether it had the same content.
	Made   json.RawMessage
	IsSame bool
}

func (m MadeBefore) Unwrap() error { return m.error }

func (r changeRecord) filed() (string, time.Time) { return r.ID, r.Received }

// Carry has a change made once and returns what became of it: read says why it
// cannot be, or returns what makes it. An error of that means that nothing was
// made, and the same number may come again.
func (s *Store) Carry(in Signed, read func(Change) (write func() (any, error), err error)) (json.RawMessage, error) {
	phones, err := s.Phones()
	if err != nil {
		return nil, err
	}
	var c Change
	if err := open(in, changePrefix, s.Project, phones, s.now(), &c); err != nil {
		return nil, err
	}
	if !signedID.MatchString(c.ID) {
		return nil, errUnreadable
	}
	if err := signedNow(c.At, s.now()); err != nil {
		return nil, err
	}
	write, err := read(c)
	if err != nil {
		return nil, err
	}
	r := changeRecord{ID: c.ID, Received: s.now().UTC(), Sum: digest(c.Kind + "\n" + string(c.Body))}
	if err := s.begin(r); err != nil {
		return nil, err
	}
	made, err := write()
	if err != nil {
		return nil, errors.Join(err, os.Remove(s.path("changes", r.ID+".json")))
	}
	if r.Made, err = json.Marshal(made); err != nil {
		return nil, err
	}
	// It is made whether or not this is written: without it a repeated press is
	// still refused, only without what became of the first one.
	_ = s.write(r, "changes", r.ID+".json")
	return r.Made, nil
}

// begin files the number of a change before it is made, so that no second
// request and no restart makes it again.
func (s *Store) begin(r changeRecord) error {
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	all, err := onFile[changeRecord](s, "changes")
	if err != nil {
		return err
	}
	for _, was := range all {
		age := r.Received.Sub(was.Received)
		switch {
		case age > changeKept:
			if err := os.Remove(s.path("changes", was.ID+".json")); err != nil {
				return err
			}
		case was.ID != r.ID:
		case was.Made != nil:
			return MadeBefore{refuse("unclear", "this was sent before and went through then; look at the board before you press again"), was.Made, bytes.Equal(was.Sum, r.Sum)}
		case age < UnclearAfter:
			return refuse("busy", "this was sent before and is being carried out; press again in a moment")
		default:
			return refuse("unclear", "this was sent before, and nobody knows how it ended; look at the board before you press again")
		}
	}
	return s.write(r, "changes", r.ID+".json")
}
