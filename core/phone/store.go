package phone

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

const (
	// CodeFor and codeTries bound how long a one-time code can be guessed at.
	CodeFor   = 5 * time.Minute
	codeTries = 5
	// keepFor is how long a decision stays on file: past the end of every
	// session that could have signed it, so its id cannot be used again.
	keepFor = 2 * SessionFor
	// UnclearAfter is when a decision the cockpit took and never reported on
	// counts as lost, and the ticket may be decided about again.
	UnclearAfter = 10 * time.Minute
)

// Store is the registered phones, the open code, the decisions and the asks of
// one repository, in Dir.
type Store struct {
	Dir string
	// Now is the clock, for tests; nil is time.Now.
	Now func() time.Time
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Store) path(name ...string) string {
	return filepath.Join(append([]string{s.Dir}, name...)...)
}

func (s *Store) lock() (func(), error) {
	for _, dir := range []string{"decisions", "asks"} {
		if err := os.MkdirAll(s.path(dir), 0o700); err != nil {
			return nil, err
		}
	}
	return ticket.LockFile(s.path(".lock"))
}

// read fills v from a file; a missing one leaves it as it is.
func (s *Store) read(v any, name ...string) error {
	b, err := ticket.ReadAtomic(s.path(name...))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", s.path(name...), err)
	}
	return nil
}

func (s *Store) write(v any, name ...string) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return ticket.WriteAtomic(s.path(name...), append(b, '\n'))
}

// Phones lists the registered phones, the oldest first.
func (s *Store) Phones() ([]Phone, error) {
	var out []Phone
	return out, s.read(&out, "phones.json")
}

// Remove takes a phone out. What it signed and nobody carried out yet is
// refused from then on.
func (s *Store) Remove(name string) error {
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	phones, err := s.Phones()
	if err != nil {
		return err
	}
	for i, p := range phones {
		if p.Name == name {
			return s.write(append(phones[:i:i], phones[i+1:]...), "phones.json")
		}
	}
	return refuse("no phone is called %q", name)
}

type code struct {
	Name    string    `json:"name"`
	Hash    []byte    `json:"hash"`
	Expires time.Time `json:"expires"`
	Tries   int       `json:"tries"`
}

// NewCode opens the registration of one phone under name and returns the code
// to type there. It replaces a code still open.
func (s *Store) NewCode(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 40 {
		return "", refuse("a phone needs a name of at most 40 characters")
	}
	unlock, err := s.lock()
	if err != nil {
		return "", err
	}
	defer unlock()
	phones, err := s.Phones()
	if err != nil {
		return "", err
	}
	for _, p := range phones {
		if p.Name == name {
			return "", refuse("a phone called %q is registered already; remove it or take another name", name)
		}
	}
	raw := make([]byte, 5)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	plain := base32.StdEncoding.EncodeToString(raw)
	if err := s.write(code{Name: name, Hash: digest(plain), Expires: s.now().Add(CodeFor)}, "code.json"); err != nil {
		return "", err
	}
	return plain[:4] + "-" + plain[4:], nil
}

// Enrolling reports whether a code is open.
func (s *Store) Enrolling() bool {
	var c code
	return s.read(&c, "code.json") == nil && c.Name != "" && s.now().Before(c.Expires)
}

// normalCode is a code as it was made, however the person typed it.
func normalCode(typed string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(typed))
}

// openCode is the open code if typed is it. A wrong one counts as a try. The
// caller holds the lock.
func (s *Store) openCode(typed string) (code, error) {
	var c code
	if err := s.read(&c, "code.json"); err != nil {
		return code{}, err
	}
	if c.Name == "" || !s.now().Before(c.Expires) {
		return code{}, refuse("no code is open; run 'jaira web phone add' on the computer")
	}
	if subtle.ConstantTimeCompare(digest(normalCode(typed)), c.Hash) == 1 {
		return c, nil
	}
	if c.Tries++; c.Tries >= codeTries {
		if err := s.closeCode(); err != nil {
			return code{}, err
		}
		return code{}, refuse("wrong code, and the last try; run 'jaira web phone add' again")
	}
	if err := s.write(c, "code.json"); err != nil {
		return code{}, err
	}
	return code{}, refuse("wrong code, %d tries left", codeTries-c.Tries)
}

func (s *Store) closeCode() error {
	err := os.Remove(s.path("code.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// CheckCode says whether typed is the open code, so that a phone makes no
// passkey for a wrong one. The code stays open.
func (s *Store) CheckCode(typed string) error {
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	_, err = s.openCode(typed)
	return err
}

// Registration is a new passkey as the browser returned it.
type Registration struct {
	Code       string `json:"code"`
	ID         []byte `json:"id"`
	Key        []byte `json:"key"`
	AuthData   []byte `json:"auth_data"`
	ClientData []byte `json:"client_data"`
}

// Register adds the phone r describes, for pages under host, and closes the
// code. It returns the phone's name.
func (s *Store) Register(r Registration, host string) (string, error) {
	unlock, err := s.lock()
	if err != nil {
		return "", err
	}
	defer unlock()
	c, err := s.openCode(r.Code)
	if err != nil {
		return "", err
	}
	if err := checkClient(r.ClientData, "webauthn.create", registerChallenge(normalCode(r.Code)), host); err != nil {
		return "", err
	}
	if err := checkAuth(r.AuthData, host); err != nil {
		return "", err
	}
	if len(r.ID) == 0 || !bytes.Equal(credentialID(r.AuthData), r.ID) {
		return "", refuse("the passkey's answer cannot be read")
	}
	if _, err := parseKey(r.Key); err != nil {
		return "", err
	}
	phones, err := s.Phones()
	if err != nil {
		return "", err
	}
	for _, p := range phones {
		if bytes.Equal(p.ID, r.ID) {
			return "", refuse("this phone is registered already, as %q", p.Name)
		}
	}
	// Closed first: a code must not register two phones, whatever fails here.
	if err := s.closeCode(); err != nil {
		return "", err
	}
	return c.Name, s.write(append(phones, Phone{Name: c.Name, Host: strings.ToLower(host), ID: r.ID, Key: r.Key, Added: s.now().UTC()}), "phones.json")
}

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
	// Moved says whether the ticket moved; Text is what the cockpit said.
	Moved  bool   `json:"moved"`
	Text   string `json:"text"`
	Signed Signed `json:"signed"`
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
	files, err := filepath.Glob(s.path(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var out []T
	for _, f := range files {
		var r T
		if err := s.read(&r, dir, filepath.Base(f)); err != nil {
			return nil, err
		}
		// Named by its file: what a copy says about itself decides nothing.
		if id, _ := r.filed(); id+".json" == filepath.Base(f) {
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
		if _, err := verify(r.Signed, phones, s.now()); err != nil {
			all[i].State, all[i].Text = Done, err.Error()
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
		return refuse("this was signed at another time than now; press again")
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
	d, err := verify(in, phones, now)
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
			return refuse("this decision was sent already")
		case now.Sub(r.Received) > keepFor:
			if err := os.Remove(s.path("decisions", r.ID+".json")); err != nil {
				return err
			}
		case r.Ticket == d.Ticket && r.State != Done && !r.Unclear(now):
			return refuse("a decision about this ticket is on its way already")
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
		phones, err := s.Phones()
		if err != nil {
			return nil, err
		}
		r, err := s.takeOldest()
		if r == nil || err != nil {
			return nil, err
		}
		d, err := verify(r.Signed, phones, s.now())
		if err == nil && (d.ID != r.ID || d.Ticket != r.Ticket) {
			err = refuse("the file does not hold the decision it names")
		}
		if err == nil {
			err = check(d)
		}
		if err == nil {
			return &d, nil
		}
		if err := s.Finish(r.ID, false, err.Error()); err != nil {
			return nil, err
		}
	}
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

// Finish records what became of a decision Take handed out.
func (s *Store) Finish(id string, moved bool, text string) error {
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
		if r.ID == id && r.State == Taken {
			r.State, r.Moved, r.Text = Done, moved, text
			return s.write(r, "decisions", r.ID+".json")
		}
	}
	return refuse("no decision %q is being carried out", id)
}

// Look records that a cockpit is there to take decisions.
func (s *Store) Look() error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	return s.write(s.now().UTC(), "cockpit.json")
}

// LastLook is when a cockpit was last there; zero when never.
func (s *Store) LastLook() time.Time {
	var at time.Time
	_ = s.read(&at, "cockpit.json")
	return at
}
