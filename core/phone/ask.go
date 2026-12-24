package phone

import (
	"os"
	"regexp"
	"time"
)

const (
	// askWaits is how long an ask waits for a cockpit. The person who pressed
	// has long been told that nobody took it, so nobody answers it after that.
	askWaits = time.Minute
	// askKept is how long an ask and its answer stay on file: longer than its
	// signature could be sent again.
	askKept = 10 * time.Minute
)

// Ask is one thing the page asks an open cockpit for. This package knows no
// kinds: the cockpit does, and answers one it does not know with a refusal.
type Ask struct {
	// ID is the phone's random number for this one press.
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Ticket is the whole id, "" where the kind is about none.
	Ticket string `json:"ticket"`
	// Text is what the kind needs beside the ticket, such as a review note.
	Text string `json:"text"`
	At   int64  `json:"at"`
}

// Look is an unlocked page asking what became of its asks. Without IDs it only
// says that it is open.
type Look struct {
	IDs []string `json:"ids"`
	At  int64    `json:"at"`
}

// AskRecord is an ask on file and its answer.
type AskRecord struct {
	ID       string    `json:"id"`
	State    string    `json:"state"`
	Received time.Time `json:"received"`
	// OK says whether the cockpit did what was asked; Answer is what it said,
	// in the shape its kind has, or why not.
	OK     bool   `json:"ok"`
	Answer string `json:"answer"`
	Signed Signed `json:"signed"`
}

var askKind = regexp.MustCompile(`^[a-z][a-z-]{0,31}$`)

func verifyAsk(in Signed, project string, phones []Phone, now time.Time) (Ask, error) {
	var a Ask
	if err := open(in, askPrefix, project, phones, now, &a); err != nil {
		return Ask{}, err
	}
	if !signedID.MatchString(a.ID) || !askKind.MatchString(a.Kind) {
		return Ask{}, errUnreadable
	}
	return a, nil
}

// SubmitAsk files an ask for the cockpit.
func (s *Store) SubmitAsk(in Signed) error {
	phones, err := s.Phones()
	if err != nil {
		return err
	}
	now := s.now()
	a, err := verifyAsk(in, s.Project, phones, now)
	if err != nil {
		return err
	}
	if err := signedNow(a.At, now); err != nil {
		return err
	}
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	all, err := s.asks()
	if err != nil {
		return err
	}
	for _, r := range all {
		if r.ID == a.ID {
			return refuse("this was sent already")
		}
		if now.Sub(r.Received) > askKept {
			if err := os.Remove(s.path("asks", r.ID+".json")); err != nil {
				return err
			}
		}
	}
	return s.writeAsk(AskRecord{ID: a.ID, State: Waiting, Received: now.UTC(), Signed: in})
}

func (s *Store) writeAsk(r AskRecord) error { return s.write(r, "asks", r.ID+".json") }

func (r AskRecord) filed() (string, time.Time) { return r.ID, r.Received }

func (s *Store) asks() ([]AskRecord, error) { return onFile[AskRecord](s, "asks") }

// TakeAsk hands the oldest waiting ask to a cockpit, nil when there is none,
// each one once and its signature checked again. One that no longer holds is
// closed with the reason, and the next is looked at.
func (s *Store) TakeAsk() (*Ask, error) {
	phones, err := s.Phones()
	if err != nil {
		return nil, err
	}
	unlock, err := s.lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	all, err := s.asks()
	if err != nil {
		return nil, err
	}
	now := s.now()
	for _, r := range all {
		if r.State != Waiting {
			continue
		}
		a, err := verifyAsk(r.Signed, s.Project, phones, now)
		switch {
		case err != nil:
		case a.ID != r.ID:
			err = refuse("the file does not hold what it names")
		case now.Sub(r.Received) > askWaits:
			err = refuse("no cockpit took it in time; press again")
		}
		if err == nil {
			r.State = Taken
			return &a, s.writeAsk(r)
		}
		r.State, r.Answer = Done, err.Error()
		if err := s.writeAsk(r); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

// FinishAsk records the answer to an ask TakeAsk handed out.
func (s *Store) FinishAsk(id string, ok bool, answer string) error {
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	all, err := s.asks()
	if err != nil {
		return err
	}
	for _, r := range all {
		if r.ID == id && r.State == Taken {
			r.State, r.OK, r.Answer = Done, ok, answer
			return s.writeAsk(r)
		}
	}
	return refuse("nothing asked for as %q is being answered", id)
}

// Answers is what became of the asks a signed Look names, and records that a
// page is open. Only who holds the session reads an answer. One no longer on
// file is left out.
func (s *Store) Answers(in Signed) ([]AskRecord, error) {
	phones, err := s.Phones()
	if err != nil {
		return nil, err
	}
	var l Look
	if err := open(in, lookPrefix, s.Project, phones, s.now(), &l); err != nil {
		return nil, err
	}
	if err := signedNow(l.At, s.now()); err != nil {
		return nil, err
	}
	if err := s.write(s.now().UTC(), pageOpen); err != nil {
		return nil, err
	}
	var out []AskRecord
	for _, id := range l.IDs {
		if !signedID.MatchString(id) {
			return nil, errUnreadable
		}
		var r AskRecord
		if err := s.read(&r, "asks", id+".json"); err != nil {
			return nil, err
		}
		if r.ID == id {
			out = append(out, r)
		}
	}
	return out, nil
}

const pageOpen = "page.json"

// PageOpenFile holds when an unlocked page last looked, as a JSON string. The
// cockpit reads it instead of starting jaira to find out.
func (s *Store) PageOpenFile() string { return s.path(pageOpen) }
