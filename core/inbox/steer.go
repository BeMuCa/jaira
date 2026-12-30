package inbox

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/people"
)

// Steering has the user's teamlead session carry out what they typed on another
// computer of theirs, one that goes by a name of its own on the people list. The user
// releases exactly one key for it. That key is the whole of the permission: jaira opens
// the messages with it, off the ref, each time anew, and asks neither the name, nor the
// line, nor its own copy who wrote them. docs/adr/0084 has the rules and their reasons.

const (
	// steerFor is how long after it was typed a message may be read to be carried
	// out. Nobody can hold one back and let it out much later.
	steerFor = time.Hour
	// steerAhead is how far ahead of this computer's clock the other one's may be.
	steerAhead = 10 * time.Minute
)

// TypedHere says that a person writes the messages of this process into jaira itself, key
// by key. An agent on this computer signs with the same key; this is what the other side
// tells the two apart by. Only the places a text is typed in set it.
var TypedHere bool

var (
	// ErrNotSteered means no key is released for this project.
	ErrNotSteered = errors.New("no computer is released to steer this project")
	// ErrNoInstruction means no session was given this message to carry out, or it does
	// not count any more.
	ErrNoInstruction = errors.New("no session was given a message with this key to carry out")
)

// release is the user's word that one key may steer one project on this computer.
type release struct {
	Key    string    `json:"key"` // the whole public key, as Key.Word
	Direct bool      `json:"direct,omitempty"`
	At     time.Time `json:"at"`
	// Sig is this computer's signature of the above and the project: a file somebody
	// else wrote, or one from another computer or project, releases nothing.
	Sig string `json:"sig"`
	// Past are the messages that were here at the release already and that the other
	// computer's clock dates after it.
	Past []string `json:"past,omitempty"`
	// Seen is the commit of the people list up to which the key never left it.
	Seen string `json:"seen"`
}

func (r release) payload(project string) []byte {
	return fmt.Appendf(nil, "jaira steer v1\n%q\n%s\n%t\n%s", project, r.Key, r.Direct, r.At.Format(time.RFC3339Nano))
}

// boardMark stands for a remote in a message, whatever its host is called and in
// whatever case: one clone may reach it by an ssh alias. A digest, as every message
// carries it, to colleagues too, and a remote can be a folder on the sender's disk.
func boardMark(board string) string {
	if _, path, ok := strings.Cut(filepath.ToSlash(board), "/"); ok {
		board = path
	}
	if board == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("jaira board v1\n" + strings.ToLower(board)))
	return hex.EncodeToString(sum[:8])
}

// steered is a release that counts now, with everything its key has signed for this user.
type steered struct {
	release
	key  Key
	name string // whose line of the people list the key stands on
	msgs map[string]Mail
	done map[string]time.Time // what the user has acknowledged in the inbox
	now  time.Time
}

// has says whether the message with this key may be carried out, if nobody read it yet.
// It is asked when the message is given out and again when it is read.
func (s *steered) has(key string) bool {
	if s == nil {
		return false
	}
	m, ok := s.msgs[key]
	_, isDone := s.done[key]
	age := s.now.Sub(m.At)
	return ok && !isDone && !m.At.Before(s.At) && !slices.Contains(s.Past, key) && age <= steerFor && age >= -steerAhead
}

// steering is the release of this project if it counts, nil if there is none. One that
// does not count any more is taken out of st for good: nothing on the people list brings
// it back, only the user does.
func (a *Answering) steering(st *answeringState) (*steered, error) {
	rel, ok := st.Release[a.Project]
	if !ok {
		return nil, nil
	}
	s := &steered{release: rel, now: a.Box.now()}
	why, err := a.check(s)
	if err != nil {
		return nil, err
	}
	if why != "" {
		delete(st.Release, a.Project)
		at := a.Box.now().UTC()
		_, err := Record(a.Box.Dir, Entry{Key: "steer:over:" + at.Format(time.RFC3339Nano), Kind: RefusedCommand, At: at,
			Text: "messages from your other computer are not carried out here any more: " + why + ". Only you can release it again, at a terminal: jaira steer allow <fingerprint>"})
		return nil, err
	}
	st.Release[a.Project] = s.release
	return s, a.open(s)
}

// check says why the release does not count, "" when it does, and fills in s.
func (a *Answering) check(s *steered) (why string, err error) {
	m, err := loadMachine(a.Box.Home)
	if errors.Is(err, fs.ErrNotExist) {
		return "this computer's own key is gone", nil
	}
	if err != nil {
		return "", err
	}
	sig, err := b64.DecodeString(s.Sig)
	key, ok := parseKey(s.Key)
	if err != nil || !ok || !ed25519.Verify(m.sign.Public().(ed25519.PublicKey), s.payload(a.Project), sig) {
		return "the release was not made on this computer for this project", nil
	}
	s.key = key
	now, lists, isKnown, err := a.Box.Repo.PeopleSince(s.Seen)
	if err != nil {
		return "", err
	}
	if !isKnown {
		return "the history of the people list was rewritten, so nobody can tell whether key " + key.Fingerprint() + " was taken off it", nil
	}
	for _, list := range lists {
		if !slices.ContainsFunc(people.Parse(list).People, func(p people.Person) bool { return slices.Contains(p.Keys, key.Word) }) {
			return "key " + key.Fingerprint() + " was taken off the people list", nil
		}
	}
	s.Seen = now
	l, err := people.Load(a.Box.Repo)
	if err != nil {
		return "", err
	}
	r, err := a.Box.roster(l)
	if err != nil {
		return "", err
	}
	if s.name = r.holder(key); s.name == "" {
		return "key " + key.Fingerprint() + " does not count for anybody on the people list any more", nil
	}
	return "", nil
}

// holder is the name of the line key counts on, "" where it counts for nobody but the
// user.
func (r *roster) holder(key Key) string {
	for i := range r.list.People {
		n := lower(r.list.People[i].Name)
		if !r.owned[n] && !slices.Contains(r.ours, key.Word) && slices.ContainsFunc(r.good[n], func(k Key) bool { return k.Word == key.Word }) {
			return r.list.People[i].Name
		}
	}
	return ""
}

// open reads what the released key signed for this user off the inbox refs. Left out is
// an answer, which would have two computers command each other in turn, what was written
// for another board, and what the user deleted.
func (a *Answering) open(s *steered) error {
	s.msgs = map[string]Mail{}
	l, err := people.Load(a.Box.Repo)
	if err != nil {
		return err
	}
	pairs, err := a.Box.pairs(l)
	if err != nil {
		return err
	}
	have, _, err := readArchive(a.Box.Home)
	if err != nil {
		return err
	}
	box, err := Load(a.Box.Dir)
	if err != nil {
		return err
	}
	me, err := loadMachine(a.Box.Home)
	if err != nil {
		return err
	}
	s.done = box.Acked
	deleted, board := deletedKeys(have), boardMark(a.Box.Repo.Board())
	for _, p := range pairs {
		if p.out || p.self || p.err != nil {
			continue
		}
		lines := splitLines(p.content)
		for _, line := range lines[max(0, len(lines)-maxRead):] {
			e, ok := parseEnvelope(line)
			if !ok || e.By != s.key.by() {
				continue
			}
			m, _, err := me.open(e, p.to, p.from, []Key{s.key}, nil)
			key := e.key(p.to, p.from)
			if err != nil || m.Ask == AskAnswer || m.Remote == "" || m.Remote != board || deleted[key] {
				continue
			}
			s.msgs[key] = m
		}
	}
	return nil
}

// Allow releases the key with this fingerprint to steer this project, in the place of any
// other. isDirect has its messages carried out without asking the user first. Whoever
// calls it has made sure that a person at a terminal says so. It needs the key to count
// for somebody, so that it was seen on the people list and nobody doubts it.
func (a *Answering) Allow(fingerprint string, isDirect bool) (name string, key Key, err error) {
	// The newest list decides, and what has arrived by now is the user's.
	if err := a.receive(); err != nil {
		return "", key, err
	}
	// Before the list is read: what changes meanwhile is checked later.
	seen := a.Box.Repo.Rev(gitref.PeopleRef)
	if seen == "" {
		return "", key, errors.New("git did not say where the people list stands; run it again")
	}
	l, err := people.Load(a.Box.Repo)
	if err != nil {
		return "", key, err
	}
	for i := range l.People {
		if key = keyWith(&l.People[i], fingerprint); key.Word != "" {
			break
		}
	}
	if key.Word == "" {
		return "", key, fmt.Errorf("%w: %s", ErrNoSuchKey, fingerprint)
	}
	r, err := a.Box.roster(l)
	if err != nil {
		return "", key, err
	}
	m, err := loadMachine(a.Box.Home)
	if err != nil {
		return "", key, err
	}
	switch name = r.holder(key); {
	case key.Word == m.key().Word:
		return "", key, ErrThisComputer
	case slices.Contains(r.ours, key.Word):
		return "", key, ErrOwnKey
	case name == "":
		return "", key, ErrUnconfirmed
	}
	return name, key, a.change(func(st *answeringState) error {
		rel := release{Key: key.Word, Direct: isDirect, At: a.Box.now().UTC(), Seen: seen}
		here := &steered{release: rel, key: key}
		if err := a.open(here); err != nil {
			return err
		}
		for k, m := range here.msgs {
			if !m.At.Before(rel.At) {
				rel.Past = append(rel.Past, k)
			}
		}
		rel.Sig = b64.EncodeToString(ed25519.Sign(m.sign, rel.payload(a.Project)))
		st.Release[a.Project] = rel
		return nil
	})
}

// Forbid takes the release back. It holds from the next look at a message on.
func (a *Answering) Forbid() error {
	return a.change(func(st *answeringState) error {
		delete(st.Release, a.Project)
		return nil
	})
}

// endRelease takes back every release of this key, in all projects of this computer.
func (b *Box) endRelease(fingerprint string) error {
	a := &Answering{Box: b}
	if st, err := a.read(); err != nil || len(st.Release) == 0 {
		return err
	}
	return a.change(func(st *answeringState) error {
		for project, rel := range st.Release {
			if k, ok := parseKey(rel.Key); !ok || sameFingerprint(k.Fingerprint(), fingerprint) {
				delete(st.Release, project)
			}
		}
		return nil
	})
}

// Steerer is who may steer this project.
type Steerer struct {
	Name        string
	Fingerprint string
	Direct      bool
	Since       time.Time
}

// Steerer is the release of this project, ErrNotSteered without one.
func (a *Answering) Steerer() (Steerer, error) {
	var out Steerer
	err := a.whileSteered(func(_ *answeringState, s *steered) error {
		out = s.who()
		return nil
	})
	return out, err
}

func (s *steered) who() Steerer {
	return Steerer{Name: s.name, Fingerprint: s.key.Fingerprint(), Direct: s.Direct, Since: s.At}
}

// whileSteered runs do under the lock with the release as it stands now. That one has
// ended is written down before ErrNotSteered comes back.
func (a *Answering) whileSteered(do func(*answeringState, *steered) error) error {
	if st, err := a.read(); err != nil {
		return err
	} else if _, ok := st.Release[a.Project]; !ok {
		return ErrNotSteered
	}
	isNone := false
	err := a.change(func(st *answeringState) error {
		s, err := a.steering(st)
		if err != nil {
			return err
		}
		if isNone = s == nil; isNone {
			return nil
		}
		return do(st, s)
	})
	if err == nil && isNone {
		return ErrNotSteered
	}
	return err
}

// TakeSteered gives session the messages that wait to be carried out, and no other
// session gets them. One the session never read comes again as with Take, while it is
// not too old; one that was read never does.
func (a *Answering) TakeSteered(session string, isFresh bool) ([]string, error) {
	if session == "" {
		return nil, errors.New("no session to give a message to")
	}
	var out []string
	err := a.whileSteered(func(st *answeringState, s *steered) error {
		for key := range s.msgs {
			t, had := st.Taken[key]
			if !s.has(key) || had && (t.Steer != a.Project || t.IsRead || !a.isLost(t.Session, session, isFresh)) {
				continue
			}
			st.Taken[key] = taken{At: s.now.UTC(), Session: session, Steer: a.Project}
			out = append(out, key)
		}
		slices.SortFunc(out, func(x, y string) int { return s.msgs[x].At.Compare(s.msgs[y].At) })
		return nil
	})
	return out, err
}

// Instruction is a message that was given out to be carried out.
type Instruction struct {
	Key  string
	Mail Mail
	From Steerer
	// IsDirect says to carry it out without asking the user: they said so for this
	// sender, and a person typed it.
	IsDirect bool
	// WasRead says that it was read before, so it is there to look at and not to be
	// carried out a second time.
	WasRead bool
}

// Instruction reads a message that was given to a session, under the release as it is
// at this moment. The first time is the one it may be carried out, and that time it has
// to count still, as when it was given out.
func (a *Answering) Instruction(key string) (Instruction, error) {
	var out Instruction
	// A session that was busy reads it late: the key may have gone off the list since.
	// Offline, what is known here decides.
	_ = a.Box.Repo.Fetch()
	err := a.whileSteered(func(st *answeringState, s *steered) (err error) {
		if out, err = a.given(st, s, key); err == nil {
			t := st.Taken[key]
			t.IsRead = true
			st.Taken[key] = t
		}
		return err
	})
	return out, err
}

func (a *Answering) given(st *answeringState, s *steered, key string) (Instruction, error) {
	m, isThere := s.msgs[key]
	t := st.Taken[key]
	if !isThere || t.Steer != a.Project || !t.IsRead && !s.has(key) {
		return Instruction{}, ErrNoInstruction
	}
	return Instruction{Key: key, Mail: m, From: s.who(), IsDirect: s.Direct && m.Typed, WasRead: t.IsRead}, nil
}

// Report sends what came of an instruction back to the computer it came from, once, and
// to that one alone. The instruction is dealt with then and leaves the inbox.
func (a *Answering) Report(key, text string) (Sent, error) {
	var in Instruction
	var to Key
	if err := a.whileSteered(func(st *answeringState, s *steered) (err error) {
		in, err = a.given(st, s, key)
		if err == nil && !in.WasRead {
			err = ErrNoInstruction
		}
		in.Mail.From, to = s.name, s.key
		return err
	}); err != nil {
		return Sent{}, err
	}
	sent, err := a.answer(in.Mail, key, text, GuessLang(text), &to)
	if err != nil {
		return sent, err
	}
	return sent, Ack(a.Box.Dir, key)
}
