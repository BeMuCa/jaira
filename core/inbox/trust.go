package inbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// KnownKeysFile is what this clone remembers about people's keys, in the
// repository's state directory.
const KnownKeysFile = "known-keys.json"

// known is that record. Whoever may push can edit the people list, so a key
// counts only when this clone has seen it before, when a person confirmed it,
// or when a key that counts has signed it.
type known struct {
	// Keys is each key word that counts, with the person it counts for: the name
	// that person had when first seen, which stays when they are renamed.
	Keys map[string]string `json:"keys"`
	// Names is every name such a person has had, aliases too, with that same
	// first name. A new line under one of them is no new person.
	Names map[string]string `json:"names"`
	own   string            // the word of this computer's key, "" when it has none
}

func lower(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func namesOf(p *people.Person) map[string]bool {
	names := map[string]bool{lower(p.Name): true}
	for _, a := range p.Aliases {
		names[lower(a)] = true
	}
	return names
}

// withKeys is everybody some key counts for.
func (k *known) withKeys() map[string]bool {
	out := map[string]bool{}
	for _, who := range k.Keys {
		out[who] = true
	}
	return out
}

// knownAs lists the people with keys that the names of p stand for.
func (k *known) knownAs(p *people.Person) []string {
	withKeys := k.withKeys()
	var out []string
	for n := range namesOf(p) {
		if who := k.Names[n]; withKeys[who] && !slices.Contains(out, who) {
			out = append(out, who)
		}
	}
	return out
}

// remember makes the names of p stand for who, but for those that stand for
// somebody else with keys. Call it once a key counts for who.
func (k *known) remember(p *people.Person, who string) {
	withKeys := k.withKeys()
	for n := range namesOf(p) {
		if !withKeys[k.Names[n]] {
			k.Names[n] = who
		}
	}
}

// keysOf splits the keys on a person's line into the ones that count and the
// ones nobody has confirmed. The first keys ever seen for a person count, and
// are remembered here; mine says the person is this user.
//
// A line that mixes keys first seen under different people is somebody's edit
// that made two people one, so none of its keys counts until a person says so.
func (k *known) keysOf(p *people.Person, mine bool) (good, fresh []Key) {
	if p == nil {
		return nil, nil
	}
	var all []Key
	foreign := false
	at := k.knownAs(p)
	for _, w := range p.Keys {
		key, ok := parseKey(w)
		if !ok {
			continue
		}
		all = append(all, key)
		if who := k.Keys[w]; who != "" && !slices.Contains(at, who) && w != k.own {
			foreign = true
		}
	}
	switch {
	case len(all) == 0:
		return nil, nil
	case len(at) == 0 && !foreign:
		for _, key := range all {
			k.Keys[key.Word] = lower(p.Name)
		}
		k.remember(p, lower(p.Name))
		return all, nil
	case len(at) == 1:
		k.remember(p, at[0])
		for _, key := range all {
			if k.Keys[key.Word] == at[0] || mine && key.Word == k.own {
				good = append(good, key)
			} else {
				fresh = append(fresh, key)
			}
		}
		// A key signed by one that counts counts too, and may sign the next.
		for again := true; again; {
			again = false
			for i, key := range fresh {
				if endorsed(key, p.Keys, good) {
					k.Keys[key.Word] = at[0]
					good, fresh = append(good, key), slices.Delete(fresh, i, i+1)
					again = true
					break
				}
			}
		}
		return good, fresh
	}
	for _, key := range all {
		if mine && key.Word == k.own {
			good = append(good, key)
		} else {
			fresh = append(fresh, key)
		}
	}
	return good, fresh
}

// confirm makes key count for p, on a person's word. Keys that counted for p
// stay; in a line that mixed two people only the confirmed key counts.
func (k *known) confirm(p *people.Person, key Key) {
	at := k.knownAs(p)
	if len(at) == 1 {
		k.Keys[key.Word] = at[0]
		k.remember(p, at[0])
		return
	}
	for w, who := range k.Keys {
		if slices.Contains(at, who) {
			delete(k.Keys, w)
		}
	}
	who := lower(p.Name)
	k.Keys[key.Word] = who
	for n := range namesOf(p) {
		k.Names[n] = who
	}
}

// withKnown runs fn on the record under its lock and writes back what changed.
// A record that does not parse is an error, not an empty one: reading it as
// empty would accept whatever keys the list names now.
func (b *Box) withKnown(fn func(k *known) error) error {
	if err := os.MkdirAll(b.Dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(b.Dir, KnownKeysFile)
	unlock, err := ticket.LockFile(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	k := &known{}
	raw, err := ticket.ReadAtomic(path)
	if err == nil {
		if err := json.Unmarshal(raw, k); err != nil || k.Keys == nil || k.Names == nil {
			return fmt.Errorf("%s does not parse; repair it, or delete it to trust the keys on the people list as they are now", path)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if k.Keys == nil {
		k.Keys, k.Names = map[string]string{}, map[string]string{}
	}
	switch m, err := loadMachine(b.Home); {
	case err == nil:
		k.own = m.key().Word
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	if err := fn(k); err != nil {
		return err
	}
	next, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return err
	}
	if next = append(next, '\n'); string(next) == string(raw) {
		return nil
	}
	return ticket.WriteAtomicPrivate(path, next)
}

// roster is everybody's keys as they count for this clone now.
type roster struct {
	list  *people.List
	good  map[string][]Key // by lower(Person.Name)
	fresh map[string][]Key
}

func (b *Box) isMine(l *people.List, name string) bool {
	return slices.ContainsFunc(b.Me, func(m string) bool { return l.Same(m, name) })
}

// roster reads the people list's keys and remembers the ones seen first now.
func (b *Box) roster(l *people.List) (*roster, error) {
	r := &roster{list: l, good: map[string][]Key{}, fresh: map[string][]Key{}}
	err := b.withKnown(func(k *known) error {
		for i := range l.People {
			p := &l.People[i]
			good, fresh := k.keysOf(p, b.isMine(l, p.Name))
			n := lower(p.Name)
			r.good[n] = append(r.good[n], good...)
			r.fresh[n] = append(r.fresh[n], fresh...)
		}
		return nil
	})
	return r, err
}

func (r *roster) keys(name string) (good, fresh []Key) {
	p := r.list.Find(name)
	if p == nil {
		return nil, nil
	}
	return r.good[lower(p.Name)], r.fresh[lower(p.Name)]
}

// bySlug is the person one of whose names has this slug.
func bySlug(l *people.List, slug string) *people.Person {
	for i := range l.People {
		for _, n := range l.Names(l.People[i].Name) {
			if Slug(n) == slug {
				return &l.People[i]
			}
		}
	}
	return nil
}

// NameOf is the name of the person a slug stands for: the people list's, else
// what the slug keeps of it.
func NameOf(l *people.List, slug string) string {
	if p := bySlug(l, slug); p != nil {
		return p.Name
	}
	return Unslug(slug)
}

// PublishKey puts this computer's public key on the user's line of the people
// list, once. It reports whether it wrote. A clone with no jaira ref at all is
// left alone: nothing of that board has left the machine yet.
func (b *Box) PublishKey() (bool, error) {
	if err := b.Repo.Usable(); err != nil {
		return false, err
	}
	if !b.Repo.HasRefs() {
		return false, nil
	}
	l, err := people.Load(b.Repo)
	if err != nil {
		return false, err
	}
	return b.publishKey(l)
}

func (b *Box) publishKey(l *people.List) (bool, error) {
	me := b.me()
	if me == "" {
		return false, errNobody
	}
	// The keys already on the list are remembered before this one joins them.
	if _, err := b.roster(l); err != nil {
		return false, err
	}
	m, err := ensureMachine(b.Home)
	if err != nil {
		return false, err
	}
	word, wrote := m.key().Word, false
	if p := l.Find(me); p == nil || !slices.Contains(p.Keys, word) {
		if l, wrote, err = people.Update(b.Repo, func(l *people.List) (bool, error) { return l.AddKey(me, word) }); err != nil {
			return false, err
		}
	}
	return wrote, b.withKnown(func(k *known) error {
		if p := l.Find(me); p != nil && k.Keys[word] == "" {
			if at := k.knownAs(p); len(at) <= 1 {
				who := append(at, lower(p.Name))[0]
				k.Keys[word] = who
				k.remember(p, who)
			}
		}
		return nil
	})
}

// PersonKey is one key of a person, for showing.
type PersonKey struct {
	Fingerprint string `json:"fingerprint"`
	Confirmed   bool   `json:"confirmed"`
	Here        bool   `json:"this_computer"`
}

// Keys lists the keys of the person name means, as the local people list has
// them.
func (b *Box) Keys(name string) ([]PersonKey, error) {
	l, err := people.Load(b.Repo)
	if err != nil {
		return nil, err
	}
	r, err := b.roster(l)
	if err != nil {
		return nil, err
	}
	own := ""
	if m, err := loadMachine(b.Home); err == nil {
		own = m.key().Word
	}
	good, fresh := r.keys(name)
	out := []PersonKey{}
	for _, k := range good {
		out = append(out, PersonKey{k.Fingerprint(), true, k.Word == own})
	}
	for _, k := range fresh {
		out = append(out, PersonKey{k.Fingerprint(), false, false})
	}
	return out, nil
}

// ErrNoSuchKey means the person has no key with that fingerprint.
var ErrNoSuchKey = errors.New("no key with that fingerprint")

// ErrNotSigned means a confirmed key counts here, but this computer's signature
// of it did not reach the people list.
var ErrNotSigned = errors.New("the signature was not published")

// Confirm makes the key with this fingerprint count for the person name means.
// When that person is this user, this computer signs the key too and publishes
// the signature, so nobody else has to confirm it; signed reports that.
func (b *Box) Confirm(name, fingerprint string) (signed bool, err error) {
	l, err := people.Load(b.Repo)
	if err != nil {
		return false, err
	}
	p := l.Find(name)
	if p == nil {
		return false, fmt.Errorf("%w: %q", people.ErrUnknown, name)
	}
	var key Key
	for _, w := range p.Keys {
		if k, ok := parseKey(w); ok && sameFingerprint(k.Fingerprint(), fingerprint) {
			key = k
		}
	}
	if key.Word == "" {
		return false, fmt.Errorf("%w: %s, on the line of %s", ErrNoSuchKey, fingerprint, p.Name)
	}
	if err := b.withKnown(func(k *known) error { k.confirm(p, key); return nil }); err != nil {
		return false, err
	}
	if err := drop(b.Dir, func(e Entry) bool { return e.Kind == NewKey && e.Key == newKeyEntry(p.Name, key) }); err != nil {
		return false, err
	}
	if !b.isMine(l, p.Name) {
		return false, nil
	}
	m, err := loadMachine(b.Home)
	if err != nil || m.key().Word == key.Word || !slices.Contains(p.Keys, m.key().Word) {
		return false, nil // no key of its own on the list to sign with
	}
	_, _, err = people.Update(b.Repo, func(l *people.List) (bool, error) {
		if now := l.Find(p.Name); now != nil && endorsed(key, now.Keys, []Key{m.key()}) {
			return false, nil
		}
		return l.AddKey(p.Name, m.endorse(key))
	})
	if err != nil {
		return false, fmt.Errorf("%w: %w", ErrNotSigned, err)
	}
	return true, nil
}

func newKeyEntry(name string, k Key) string { return "newkey:" + lower(name) + ":" + k.Fingerprint() }
