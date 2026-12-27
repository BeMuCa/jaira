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
	"time"
	"unicode"

	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// KnownKeysFile is what this clone remembers about people's keys, in the
// repository's state directory.
const KnownKeysFile = "known-keys.json"

// known is that record: for each name, the words of the keys that count for it,
// none for a name that was on the people list without a key. A word after beside is
// of a key on whose line the name was only an alias: no other key counts for that
// name unasked, and this one does not either once the name has its own line. It
// says nothing any more once the name has a key.
// Whoever may push can edit the people list, so what a line says about who is who
// proves nothing. A name keeps the keys it was first seen with, and gets another
// only when a person confirms it or a key that counts has signed it.
type known struct {
	keys map[string][]string
	// mine are the words of the keys that counted on the user's own line. They
	// stand apart from the names, which anybody who may push can choose.
	mine []string
	own  string // the word of this computer's key, "" when it has none
}

// knownFile is the record as it is stored.
type knownFile struct {
	Names map[string][]string `json:"names"`
	Mine  []string            `json:"mine"`
}

const beside = "beside:"

func bare(word string) string { return strings.TrimPrefix(word, beside) }

func lower(s string) string { return people.Fold(strings.TrimSpace(s)) }

func namesOf(p *people.Person) []string {
	names := []string{lower(p.Name)}
	for _, a := range p.Aliases {
		names = append(names, lower(a))
	}
	return names
}

// counts says whether key counts for all of p. Every name that has keys must have
// this one: a line that gives a person one more name must not hand their messages
// to somebody else, or somebody else's to them.
func (k *known) counts(p *people.Person, key Key) bool {
	return len(k.against(p, key)) == 0 &&
		slices.ContainsFunc(namesOf(p), func(n string) bool { return slices.Contains(k.keys[n], key.Word) })
}

// confirm makes key one of the keys of name, and of no other name.
func (k *known) confirm(name string, key Key) {
	if n := lower(name); !slices.Contains(k.keys[n], key.Word) {
		k.keys[n] = append(k.keys[n], key.Word)
	}
}

// accept makes a key that counts for p one of the name's jaira shows, and has the
// aliases stand beside it. A name with hidden characters gets neither.
func (k *known) accept(p *people.Person, key Key) {
	for i, n := range namesOf(p) {
		switch {
		case hidden(n):
		case i == 0:
			k.confirm(n, key)
		case !k.keyed(n) && !k.has(n, key):
			k.keys[n] = append(k.keys[n], beside+key.Word)
		}
	}
}

// keyed says whether the name has a key.
func (k *known) keyed(name string) bool {
	return slices.ContainsFunc(k.keys[name], func(w string) bool { return bare(w) == w })
}

// has says whether key is one of the name's, or the name has none and stood beside
// this one.
func (k *known) has(name string, key Key) bool {
	return slices.Contains(k.keys[name], key.Word) ||
		!k.keyed(name) && slices.Contains(k.keys[name], beside+key.Word)
}

// hidden says whether a name has more in it than letters, digits, ASCII signs and
// the marks of its own script: anything else may not show, or look like a name
// without it.
func hidden(name string) bool {
	var before rune
	for _, r := range name {
		switch {
		case r >= ' ' && r <= '~':
		case unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector):
			return true
		case unicode.IsMark(r):
			if !sameScript(before, r) {
				return true
			}
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			return true
		}
		before = r
	}
	return false
}

// sameScript says whether mark is one the script of the letter before it has. A
// loose accent belongs to no script of its own.
func sameScript(before, mark rune) bool {
	for _, t := range unicode.Scripts {
		if t != unicode.Inherited && t != unicode.Common && unicode.Is(t, mark) {
			return unicode.Is(t, before)
		}
	}
	return false
}

// doubtful says whether a name of p, as lower gives it, may be made to pass for
// another: it is the one jaira shows and has hidden characters, or its slug is that
// of a name with keys. Its keys count only once a person confirms them.
func (k *known) doubtful(p *people.Person, name string) bool {
	if len(k.keys[name]) > 0 {
		return false
	}
	if name == lower(p.Name) && hidden(name) {
		return true
	}
	slug := Slug(name)
	for n, words := range k.keys {
		if len(words) > 0 && Slug(n) == slug {
			return true
		}
	}
	return false
}

// against lists the names of p that have keys, but not this one, and the
// doubtful ones.
func (k *known) against(p *people.Person, key Key) []string {
	var out []string
	for _, n := range append([]string{p.Name}, p.Aliases...) {
		if len(k.keys[lower(n)]) > 0 && !k.has(lower(n), key) || k.doubtful(p, lower(n)) {
			out = append(out, n)
		}
	}
	return out
}

// unseen says whether neither a name of p nor one of the keys was seen before,
// and no name of p is doubtful.
func (k *known) unseen(p *people.Person, all []Key) bool {
	for _, n := range namesOf(p) {
		if len(k.keys[n]) > 0 || k.doubtful(p, n) {
			return false
		}
	}
	for _, words := range k.keys {
		if slices.ContainsFunc(all, func(key Key) bool { return slices.Contains(words, key.Word) }) {
			return false
		}
	}
	return true
}

// keysOf splits the keys on a person's line into the ones that count and the
// ones nobody has confirmed. The first keys ever seen for a person count, and
// are remembered here. mine says the person is this user, whose line may have been
// written by anybody: there only this computer's key and what the user confirmed
// counts, whatever was seen first and whoever the key belongs to elsewhere.
func (k *known) keysOf(p *people.Person, mine bool) (good, fresh []Key) {
	var all []Key
	for _, w := range p.Keys {
		if key, ok := parseKey(w); ok {
			all = append(all, key)
		}
	}
	first := !mine && k.unseen(p, all)
	for _, key := range all {
		counts := first || k.counts(p, key)
		if mine {
			counts = k.isOwn(key.Word) && len(k.against(p, key)) == 0
		}
		switch {
		case counts:
			good = append(good, key)
		default:
			fresh = append(fresh, key)
		}
	}
	// A key signed by one that counts counts too, and may sign the next.
	for again := true; again; {
		again = false
		for i, key := range fresh {
			if endorsed(key, p.Keys, good) {
				good, fresh = append(good, key), slices.Delete(fresh, i, i+1)
				again = true
				break
			}
		}
	}
	for _, key := range good {
		k.accept(p, key) // for a name the line has only now, too
		if mine {
			k.addMine(key)
		}
	}
	// This computer's own key needs nobody's word on its user's line. Where a name
	// of somebody else is on that line too, it is for this clone alone.
	if i := slices.IndexFunc(fresh, func(key Key) bool { return mine && key.Word == k.own }); i >= 0 {
		good, fresh = append(good, fresh[i]), slices.Delete(fresh, i, i+1)
	}
	return good, fresh
}

// isOwn says whether the key with this word is of a computer of this user.
func (k *known) isOwn(word string) bool {
	return word == k.own || slices.Contains(k.mine, word)
}

func (k *known) addMine(key Key) {
	if !k.isOwn(key.Word) {
		k.mine = append(k.mine, key.Word)
	}
}

// confirmOwn makes key one of the user's own computers' keys, for every name on
// their line p that is not somebody else's.
func (k *known) confirmOwn(p *people.Person, key Key) {
	k.addMine(key)
	for _, n := range namesOf(p) {
		if !hidden(n) && !slices.ContainsFunc(k.keys[n], func(w string) bool { return !k.isOwn(bare(w)) }) {
			for i, w := range k.keys[n] {
				k.keys[n][i] = bare(w) // the others count for it as before
			}
			k.confirm(n, key)
		}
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
	k := &known{keys: map[string][]string{}}
	raw, err := ticket.ReadAtomic(path)
	if err == nil {
		var f knownFile
		if err := json.Unmarshal(raw, &f); err != nil || f.Names == nil {
			return fmt.Errorf("%s does not parse; repair it, or delete it to trust the keys on the people list as they are now", path)
		}
		k.keys, k.mine = f.Names, f.Mine
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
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
	next, err := json.MarshalIndent(knownFile{k.keys, k.mine}, "", "  ")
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

// roster reads the people list's keys and remembers the ones seen first now. Those
// count unasked, so it names them in the inbox.
func (b *Box) roster(l *people.List) (*roster, error) {
	r := &roster{list: l, good: map[string][]Key{}, fresh: map[string][]Key{}}
	err := b.withKnown(func(k *known) error {
		first := k.empty()
		var met []firstKeys
		for i := range l.People {
			p := &l.People[i]
			mine := b.isMine(l, p.Name)
			n := lower(p.Name)
			_, listed := k.keys[n]
			keyed := k.keyed(n)
			one := firstKeys{name: p.Name, listed: listed, of: k.owner(p)}
			good, fresh := k.keysOf(p, mine)
			if one.keys = good; !mine && len(good) > 0 && !keyed {
				met = append(met, one)
			}
			for _, name := range namesOf(p) {
				if _, ok := k.keys[name]; !ok && !mine {
					k.keys[name] = []string{}
				}
			}
			r.good[n] = append(r.good[n], good...)
			r.fresh[n] = append(r.fresh[n], fresh...)
		}
		// Before the record is written: a failure in between says it again.
		_, err := Record(b.Dir, firstKeyEntries(met, first, b.now())...)
		return err
	})
	return r, err
}

// owner is the first name on p's line that has a key of its own.
func (k *known) owner(p *people.Person) string {
	for _, n := range append([]string{p.Name}, p.Aliases...) {
		if k.keyed(lower(n)) {
			return n
		}
	}
	return ""
}

// empty says whether the record knows nobody but this computer.
func (k *known) empty() bool {
	for _, words := range k.keys {
		if len(words) == 0 || slices.ContainsFunc(words, func(w string) bool { return bare(w) != k.own }) {
			return false
		}
	}
	return true
}

// firstKeys are the keys that count for a person because they are the first ones
// seen for the name. listed says the name was on the list before, without a key; of
// is the other name on the line whose key it is, "" when nobody had it.
type firstKeys struct {
	name   string
	keys   []Key
	listed bool
	of     string
}

func (f firstKeys) prints() string {
	var fps []string
	for _, k := range f.keys {
		fps = append(fps, k.Fingerprint())
	}
	return strings.Join(fps, ", ")
}

// firstKeyEntries is the inbox's word about them: an entry each, or a single one
// for all a clone finds on the list when it knows nobody yet.
func firstKeyEntries(met []firstKeys, first bool, at time.Time) []Entry {
	if len(met) == 0 {
		return nil
	}
	if first {
		var all []string
		for _, f := range met {
			all = append(all, f.name+" ("+f.prints()+")")
		}
		return []Entry{{Key: "firstkey:" + nameOf(strings.Join(all, "\n")), Kind: FirstKey, At: at.UTC(),
			Text: "the first keys this clone saw count from now on: " + strings.Join(all, ", ") + ". A name that stands here twice is two people: ask which one is yours before you write."}}
	}
	var out []Entry
	for _, f := range met {
		text := fmt.Sprintf("%s is a new name on the people list, and its first key, %s, counts from now on. If you know a person of that name here already, this is somebody else: ask them another way before you write.", f.name, f.prints())
		switch {
		case f.of != "":
			text = fmt.Sprintf("the people list now calls %s %s, and the key %s counts for that name from now on. Whoever may push can write that: if you know somebody else of that name, ask them another way before you write.", f.of, f.name, f.prints())
		case f.listed:
			text = fmt.Sprintf("%s was on the people list without a key and has the first one now, %s, as everybody gets it who updates jaira. It counts from now on. Whoever may push can put one there, or a name that looks like another: to be sure, compare it with them another way.", f.name, f.prints())
		}
		out = append(out, Entry{Key: "firstkey:" + lower(f.name) + ":" + f.prints(), Kind: FirstKey, From: f.name, At: at.UTC(), Text: text})
	}
	return out
}

func (r *roster) keys(name string) (good, fresh []Key) {
	p := r.list.Find(name)
	if p == nil {
		return nil, nil
	}
	return r.good[lower(p.Name)], r.fresh[lower(p.Name)]
}

// BySlug is the person whose name has this slug. Two different names can have one
// slug, and whoever may push can add such a name to the list: when they mean two
// people, the slug stands for neither.
func BySlug(l *people.List, slug string) *people.Person {
	if l == nil {
		return nil
	}
	var found *people.Person
	for _, p := range l.People {
		for _, n := range append([]string{p.Name}, p.Aliases...) {
			if Slug(n) != slug {
				continue
			}
			if who := l.Find(n); found == nil {
				found = who
			} else if who != found {
				return nil
			}
		}
	}
	return found
}

// NameOf is the name of the person a slug stands for: the people list's, else
// what the slug keeps of it.
func NameOf(l *people.List, slug string) string {
	if p := BySlug(l, slug); p != nil {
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
		if p := l.Find(me); p != nil {
			k.accept(p, m.key())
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

// ErrAlias means the name is an alias without a key of its own. A key for it would
// say nothing about the person on the line, and the keys that count there would
// stand against it.
var ErrAlias = errors.New("only an alias, nothing was confirmed")

// ErrNotSigned means a confirmed key counts here, but this computer's signature
// of it did not reach the people list.
var ErrNotSigned = errors.New("the signature was not published")

// Confirmed is what a Confirm did.
type Confirmed struct {
	// Signed says this computer signed the key and published the signature.
	Signed bool
	// Against are the other names on the person's line that have keys but not
	// this one. Until the key is confirmed for each of them, or they are off the
	// line, it does not count.
	Against []string
}

// Confirm makes the key with this fingerprint one of the keys of name, and of
// that name only: the line it is on may claim to be somebody else as well, and
// who confirms a key for one name has not said anything about the other. When
// the person is this user, this computer signs the key too, so nobody else has
// to confirm it.
func (b *Box) Confirm(name, fingerprint string) (done Confirmed, err error) {
	l, err := people.Load(b.Repo)
	if err != nil {
		return done, err
	}
	p := l.Find(name)
	key := keyWith(p, fingerprint)
	// jaira shows a name without its hidden characters, so nobody can type it: the
	// fingerprint says who is meant.
	typed := lower(Clean(name))
	shown := func(q *people.Person) bool { return lower(Clean(q.Name)) == typed }
	for i := 0; i < len(l.People) && key.Word == ""; i++ {
		if q := &l.People[i]; shown(q) {
			p, name, key = q, q.Name, keyWith(q, fingerprint)
		}
	}
	if p == nil {
		return done, fmt.Errorf("%w: %q", people.ErrUnknown, name)
	}
	if key.Word == "" {
		return done, fmt.Errorf("%w: %s, on the line of %s", ErrNoSuchKey, fingerprint, p.Name)
	}
	// What counts on the list as it is now is remembered, and told, before this key
	// joins it.
	if _, err := b.roster(l); err != nil {
		return done, err
	}
	if err := b.withKnown(func(k *known) error {
		switch {
		case b.isMine(l, p.Name):
			k.confirm(name, key)
			k.confirmOwn(p, key)
		case shown(p):
			k.confirm(p.Name, key)
			k.accept(p, key)
		case !k.keyed(lower(name)):
			return fmt.Errorf("%w: %s stands on the line of %s; if they are the same person, confirm the key for %s", ErrAlias, Clean(name), Clean(p.Name), Clean(p.Name))
		default:
			k.confirm(name, key)
		}
		done.Against = k.against(p, key)
		return nil
	}); err != nil || len(done.Against) > 0 {
		return done, err
	}
	if err := drop(b.Dir, func(e Entry) bool { return e.Kind == NewKey && e.Key == newKeyEntry(p.Name, key) }); err != nil {
		return done, err
	}
	if !b.isMine(l, p.Name) {
		return done, nil
	}
	m, err := loadMachine(b.Home)
	if err != nil || m.key().Word == key.Word || !slices.Contains(p.Keys, m.key().Word) {
		return done, nil // no key of its own on the list to sign with
	}
	_, _, err = people.Update(b.Repo, func(l *people.List) (bool, error) {
		if now := l.Find(p.Name); now != nil && endorsed(key, now.Keys, []Key{m.key()}) {
			return false, nil
		}
		return l.AddKey(p.Name, m.endorse(key))
	})
	if err != nil {
		return done, fmt.Errorf("%w: %w", ErrNotSigned, err)
	}
	done.Signed = true
	return done, nil
}

// keyWith is the key on p's line with this fingerprint, the zero Key for none.
func keyWith(p *people.Person, fingerprint string) Key {
	if p != nil {
		for _, w := range p.Keys {
			if k, ok := parseKey(w); ok && sameFingerprint(k.Fingerprint(), fingerprint) {
				return k
			}
		}
	}
	return Key{}
}

func newKeyEntry(name string, k Key) string { return "newkey:" + lower(name) + ":" + k.Fingerprint() }
