package phone

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const (
	// keepFor is how long a decision stays on file: past the end of every
	// session that could have signed it, so its id cannot be used again.
	keepFor = 2 * SessionFor
	// UnclearAfter is when a decision the cockpit took and never reported on
	// counts as lost, and the ticket may be decided about again.
	UnclearAfter = 10 * time.Minute
)

// Store is the decisions and the asks of one project, and the Registry whose
// phones sign them. It lies beside the registry, under the project's name.
type Store struct {
	*Registry
	// Project names the project as the page does (web.ProjectKey), which makes
	// it a directory name too. Every signature is over it.
	Project string
}

func (s *Store) path(name ...string) string {
	return filepath.Join(append([]string{s.Home, "phone", "projects", s.Project}, name...)...)
}

func (s *Store) lock() (func(), error) { return lockIn(s.path()) }

func (s *Store) read(v any, name ...string) error { return readFile(s.path(name...), v) }

func (s *Store) write(v any, name ...string) error { return writeFile(s.path(name...), v) }

// The states of a decision on file.
const (
	Waiting = "waiting" // no cockpit took it yet
	Taken   = "taken"   // a cockpit is carrying it out
	Done    = "done"    // carried out or refused; Text says which
)

// Record is a decision on file and what became of it.
type Record struct {
	ID       string    `json:"id"`
	Ticket   string    `json:"ticket"`
	State    string    `json:"state"`
	Received time.Time `json:"received"`
	TakenAt  time.Time `json:"taken_at,omitzero"`
	// EndedAt is when the cockpit first said what became of it.
	EndedAt time.Time `json:"ended_at,omitzero"`
	// Moved says whether the ticket moved; Text is what the cockpit said.
	Moved bool   `json:"moved"`
	Text  string `json:"text"`
	// Outcome is Text in parts, nil where a cockpit gave none.
	Outcome *Outcome `json:"outcome,omitempty"`
	Signed  Signed   `json:"signed"`
}

// Unclear reports a decision a cockpit took and never reported on.
func (r Record) Unclear(now time.Time) bool {
	return r.State == Taken && now.Sub(r.TakenAt) > UnclearAfter
}

func (r Record) filed() (string, time.Time) { return r.ID, r.Received }

// Records lists the decisions on file, the oldest first. A file that cannot be
// read is an error: a decision must not vanish.
func (s *Store) Records() ([]Record, error) { return onFile[Record](s, "decisions") }

// onFile lists the records in dir, the oldest first.
func onFile[T interface{ filed() (string, time.Time) }](s *Store, dir string) ([]T, error) {
	files, err := os.ReadDir(s.path(dir))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	var out []T
	for _, e := range files {
		f := e.Name()
		if filepath.Ext(f) != ".json" {
			continue
		}
		var r T
		if err := s.read(&r, dir, f); err != nil {
			return nil, err
		}
		// Named by its file: what a copy says about itself decides nothing.
		if id, _ := r.filed(); id+".json" == f {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		_, a := out[i].filed()
		_, b := out[j].filed()
		return a.Before(b)
	})
	return out, nil
}

// Current is Records as they stand now: a waiting decision whose session ended
// or whose phone was removed is done for, whether or not a cockpit has looked,
// and Text says why. The file is left for Take to close.
func (s *Store) Current() ([]Record, error) {
	phones, err := s.Phones()
	if err != nil {
		return nil, err
	}
	all, err := s.Records()
	for i, r := range all {
		if r.State != Waiting {
			continue
		}
		if _, err := verify(r.Signed, s.Project, phones, s.now()); err != nil {
			all[i].State, all[i].Text, all[i].Outcome = Done, err.Error(), refusedAs(err)
		}
	}
	return all, err
}

// Check is what must still be true of the ticket a decision is about. It
// returns why not, wrapping ErrRefused.
type Check func(Decision) error

// signedNow refuses what was signed at another time than now.
func signedNow(at int64, now time.Time) error {
	if age := now.Sub(time.Unix(at, 0)); age > signedFor || age < -signedFor {
		return refuse("again", "this was signed at another time than now; press again")
	}
	return nil
}

// Submit files a decision for the cockpit.
func (s *Store) Submit(in Signed, check Check) error {
	phones, err := s.Phones()
	if err != nil {
		return err
	}
	now := s.now()
	d, err := verify(in, s.Project, phones, now)
	if err != nil {
		return err
	}
	if err := signedNow(d.At, now); err != nil {
		return err
	}
	if err := check(d); err != nil {
		return err
	}
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	all, err := s.Current()
	if err != nil {
		return err
	}
	for _, r := range all {
		switch {
		case r.ID == d.ID:
			return refuse("unclear", "this decision was sent already")
		case now.Sub(r.Received) > keepFor:
			if err := os.Remove(s.path("decisions", r.ID+".json")); err != nil {
				return err
			}
		case r.Ticket == d.Ticket && r.State != Done && !r.Unclear(now):
			return refuse("busy", "a decision about this ticket is on its way already")
		}
	}
	return s.write(Record{ID: d.ID, Ticket: d.Ticket, State: Waiting, Received: now.UTC(), Signed: in}, "decisions", d.ID+".json")
}

// Take hands the oldest waiting decision to a cockpit, nil when there is none.
// The decision is marked taken before anything is checked or done, so no
// second cockpit and no restart carries it out again. One that no longer holds
// is closed with the reason, and the next is looked at.
func (s *Store) Take(check Check) (*Decision, error) {
	for {
		// Not while the phones cannot be read: it would be closed for that.
		if _, err := s.Phones(); err != nil {
			return nil, err
		}
		r, err := s.takeOldest()
		if r == nil || err != nil {
			return nil, err
		}
		d, err := s.verifyNow(r.Signed)
		if err == nil && (d.ID != r.ID || d.Ticket != r.Ticket) {
			err = refuse("again", "the file does not hold the decision it names")
		}
		if err == nil {
			err = check(d)
		}
		// Again: check takes its time, and the phone may have been removed.
		if err == nil {
			_, err = s.verifyNow(r.Signed)
		}
		if err == nil {
			return &d, nil
		}
		if err := s.Finish(r.ID, false, err.Error(), refusedAs(err)); err != nil {
			return nil, err
		}
	}
}

// verifyNow is verify with the phones registered at this moment.
func (s *Store) verifyNow(in Signed) (Decision, error) {
	phones, err := s.Phones()
	if err != nil {
		return Decision{}, err
	}
	return verify(in, s.Project, phones, s.now())
}

func (s *Store) takeOldest() (*Record, error) {
	unlock, err := s.lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	all, err := s.Records()
	if err != nil {
		return nil, err
	}
	for _, r := range all {
		if r.State == Waiting {
			r.State, r.TakenAt = Taken, s.now().UTC()
			return &r, s.write(r, "decisions", r.ID+".json")
		}
	}
	return nil, nil
}

// Finish records what became of a decision Take handed out. One that moved the
// ticket is finished the moment it did; what came of the work after that
// replaces its text and its outcome.
func (s *Store) Finish(id string, moved bool, text string, outcome *Outcome) error {
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	all, err := s.Records()
	if err != nil {
		return err
	}
	for _, r := range all {
		if r.ID == id && (r.State == Taken || r.State == Done && r.Moved && moved) {
			if r.State == Taken {
				r.EndedAt = s.now().UTC()
			}
			r.State, r.Moved, r.Text, r.Outcome = Done, moved, text, outcome
			return s.write(r, "decisions", r.ID+".json")
		}
	}
	return refuse("again", "no decision %q is being carried out", id)
}

// Look records that a cockpit is there to take decisions.
func (s *Store) Look() error { return s.write(s.now().UTC(), "cockpit.json") }

// LastLook is when a cockpit was last there; zero when never.
func (s *Store) LastLook() time.Time {
	var at time.Time
	_ = s.read(&at, "cockpit.json")
	return at
}
