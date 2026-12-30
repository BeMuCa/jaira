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
	"sync"
	"time"
	"unicode"

	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// KnownKeysFile is what this clone remembers about people's keys, in the
// repository's state directory.
const KnownKeysFile = "known-keys.json"

// known is that record: for each name, the words of the keys that count for it,
// none for a name that was on the people list without a key.
// Whoever may push can edit the people list, so what a line says about who is who
// proves nothing. A name keeps the keys it was first seen with, and gets another
// only when a person confirms it or a key that counts has signed it. No name gets
// its first ones unsaid: roster tells the inbox of every one, aliases included.
type known struct {
	keys map[string][]string
	// mine are the words of the keys that counted on the user's own line. They
	// stand apart from the names, which anybody who may push can choose.
	mine []string
	// shown are those of mine the user has confirmed as their own computer's or was
	// told of, see unshown.
	shown []string
	// refused are the keys the user said are of no computer of theirs. None of them
	// becomes one by a signature; only confirmOwn takes that back.
	refused []string
	own     string // the word of this computer's key, "" when it has none
	// held is Box.held, asked once.
	held func() []string
}

// knownFile is the record as it is stored.
type knownFile struct {
	Names map[string][]string `json:"names"`
	Mine  []string            `json:"mine"`
	Shown []string            `json:"mine_shown,omitempty"`
	// Refused is known.refused.
	Refused []string `json:"not_mine,omitempty"`
}

func lower(s string) string { return people.Fold(strings.TrimSpace(s)) }

func namesOf(p *people.Person) []string {
	names := []string{lower(p.Name)}
	for _, a := range p.Aliases {
		names = append(names, lower(a))
	}
	return names
}

// standing is p without the aliases that mean somebody else on the list, one with a
// line of that name: what is sent to them goes there.
func standing(l *people.List, p *people.Person) *people.Person {
	q := *p
	q.Aliases = slices.DeleteFunc(slices.Clone(p.Aliases), func(a string) bool { return l.Find(a) != p })
	return &q
}

// counts says whether key counts for all of p. Every name that has keys must have
// this one: a line that gives a person one more name must not hand their messages
// to somebody else, or somebody else's to them.
func (k *known) counts(p *people.Person, key Key) bool {
	return len(k.against(p, key)) == 0 &&
		slices.ContainsFunc(namesOf(p), func(n string) bool { return slices.Contains(k.keys[n], key.Word) })
}

// confirm makes key one of the keys of name, and of no other name. The key of a computer
// of the user's goes under the names this computer holds alone, whatever else their line
// is called: that may be somebody else, and it would stand against their own key.
func (k *known) confirm(name string, key Key) {
	n := lower(name)
	if slices.Contains(k.keys[n], key.Word) || k.isOwn(key.Word) && !slices.Contains(k.held(), n) {
		return
	}
	k.keys[n] = append(k.keys[n], key.Word)
}

// accept makes a key that counts for p one of every name's.
func (k *known) accept(p *people.Person, key Key) {
	for _, n := range namesOf(p) {
		k.confirm(n, key)
	}
}

// trust is what a person's word that key belongs to name, on the line p, changes. It
// returns the names that stand against the key still. Once there are none the key
// counts, and the names on the line lose the keys that are not there: they may have
// had them from a line that only claimed the name.
//
// A name without a key gets none while others have keys, but not this one: those would
// stop counting for the line. Once the key counts for them, the name gets it with the
// rest.
func (k *known) trust(p *people.Person, name string, key Key) []string {
	others := k.against(p, key)
	if len(k.keys[lower(name)]) == 0 && slices.ContainsFunc(others, func(a string) bool { return len(k.keys[lower(a)]) > 0 }) {
		return slices.DeleteFunc(others, func(a string) bool { return len(k.keys[lower(a)]) == 0 })
	}
	k.confirm(name, key)
	if others = k.against(p, key); len(others) == 0 {
		for _, n := range namesOf(p) {
			k.keys[n] = slices.DeleteFunc(k.keys[n], func(w string) bool { return !slices.Contains(p.Keys, w) })
		}
	}
	return others
}

// nameSigns are the signs outside ASCII that ordinary names are written with.
const nameSigns = "\u2018\u2019\u2010\u2011\u2013\u2014\u00b7" // quotes, hyphens, dashes, middle dot

// hidden says whether a name has more in it than letters, digits, ASCII signs,
// nameSigns and the marks of its own script: anything else may not show, or look
// like a name without it.
func hidden(name string) bool {
	var before rune
	for _, r := range name {
		switch {
		case r >= ' ' && r <= '~' || strings.ContainsRune(nameSigns, r):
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

// Written is a name for a text: without the characters that do not show, and saying
// so.
func Written(name string) string {
	if hidden(lower(name)) {
		return Clean(name) + " (with characters that may not show)"
	}
	return Clean(name)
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

// doubtful says whether a name, as lower gives it, may be made to pass for
// another: it has hidden characters, or its slug is that of a name with keys. Its keys
// count only once a person confirms them.
func (k *known) doubtful(name string) bool {
	if len(k.keys[name]) > 0 {
		return false
	}
	if hidden(name) {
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
// doubtful ones. Among the computers of the user none stands against another.
func (k *known) against(p *people.Person, key Key) []string {
	var out []string
	for _, n := range append([]string{p.Name}, p.Aliases...) {
		stands := func(w string) bool { return w == key.Word || k.isOwn(w) && k.isOwn(key.Word) }
		if words := k.keys[lower(n)]; len(words) > 0 && !slices.ContainsFunc(words, stands) || k.doubtful(lower(n)) {
			out = append(out, n)
		}
	}
	return out
}

// unseen says whether neither a name of p nor one of the keys was seen before,
// and no name of p is doubtful.
func (k *known) unseen(p *people.Person, all []Key) bool {
	for _, n := range namesOf(p) {
		if len(k.keys[n]) > 0 || k.doubtful(n) {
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
	// A line with this computer's key on it is the user's own whatever it is called:
	// no other key counts there just for being the first one seen.
	first := !mine && !slices.ContainsFunc(all, func(key Key) bool { return key.Word == k.own }) && k.unseen(p, all)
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
	// A key signed by one that counts counts too, and may sign the next. One the user
	// said is not theirs does not, whatever their line is called.
	for again := true; again; {
		again = false
		for i, key := range fresh {
			if endorsed(key, p.Keys, good) && !slices.Contains(k.refused, key.Word) {
				good, fresh = append(good, key), slices.Delete(fresh, i, i+1)
				again = true
				break
			}
		}
	}
	for _, key := range good {
		if mine {
			k.addMine(key) // before accept: confirm asks whether it is an own one
		} else if k.isOwn(key.Word) {
			continue // a key of the user's on a line that is not theirs makes no name theirs
		}
		k.accept(p, key) // for a name the line has only now, too
	}
	// This computer's own key needs nobody's word on its user's line. Where a name
	// of somebody else is on that line too, it is for this clone alone.
	if i := slices.IndexFunc(fresh, func(key Key) bool { return mine && key.Word == k.own }); i >= 0 {
		good, fresh = append(good, fresh[i]), slices.Delete(fresh, i, i+1)
	}
	// On another line it is no new key of theirs.
	return good, slices.DeleteFunc(fresh, func(key Key) bool { return key.Word == k.own })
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

// confirmOwn makes key one of the user's own computers' keys, for the names on their
// line p that nobody else has a key for.
func (k *known) confirmOwn(p *people.Person, key Key) {
	k.refused = without(k.refused, key.Word)
	k.addMine(key)
	if !slices.Contains(k.shown, key.Word) {
		k.shown = append(k.shown, key.Word)
	}
	for _, n := range namesOf(p) {
		if !slices.ContainsFunc(k.keys[n], func(w string) bool { return !k.isOwn(w) }) {
			k.confirm(n, key)
		}
	}
}

// disown takes the key with this word out of the user's own computers', and off the
// names this computer holds or that have another key of those. What is known of other
// people's names stays.
func (k *known) disown(word string) {
	k.mine, k.shown = without(k.mine, word), without(k.shown, word)
	if !slices.Contains(k.refused, word) {
		k.refused = append(k.refused, word)
	}
	for n, words := range k.keys {
		if slices.Contains(k.held(), n) || slices.ContainsFunc(words, k.isOwn) {
			k.keys[n] = without(words, word)
		}
	}
}

func without(words []string, word string) []string {
	return slices.DeleteFunc(words, func(w string) bool { return w == word })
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
	k := &known{keys: map[string][]string{}, held: sync.OnceValue(b.held)}
	raw, err := ticket.ReadAtomic(path)
	if err == nil {
		var f knownFile
		if err := json.Unmarshal(raw, &f); err != nil || f.Names == nil {
			return fmt.Errorf("%s does not parse; repair it, or delete it to trust the keys on the people list as they are now", path)
		}
		k.keys, k.mine, k.shown, k.refused = f.Names, f.Mine, f.Shown, f.Refused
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
	next, err := json.MarshalIndent(knownFile{k.keys, k.mine, k.shown, k.refused}, "", "  ")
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
	owned map[string]bool // the user's own lines, by lower(Person.Name)
	mine  []Key           // the keys of the user's computers that stand there and count
	ours  []string        // the words of all keys that are of the user's computers
	// unheld is the line the list has for the user where it is not owned, else nil;
	// apart says that keys of other computers than this one stand there.
	unheld *people.Person
	apart  bool
}

// isMe says whether name is one the user goes by on the list now. The list decides
// that, so it is for showing only: what a key may do is up to owned.
func (b *Box) isMe(l *people.List, name string) bool {
	return slices.ContainsFunc(b.Me, func(m string) bool { return l.Same(m, name) })
}

// owned says whether p, a line of l, is the user's own: this computer itself holds the
// name the line is called. Its other names, and an id on it, say nothing here, since
// whoever may push can write them. That the list has to agree who the user is can only
// take a line away: a git name may be one several people share.
func (b *Box) owned(l *people.List, k *known, p *people.Person) bool {
	return slices.Contains(k.held(), lower(p.Name)) && b.isMe(l, p.Name)
}

// held is Held, or Me without it, as lower gives them.
func (b *Box) held() []string {
	names := b.Me
	if b.Held != nil {
		names = b.Held()
	}
	out := make([]string, 0, len(names))
	for _, n := range names {
		out = append(out, lower(n))
	}
	return out
}

// roster reads the people list's keys and remembers the ones seen first now. Those
// count unasked, so it names them in the inbox.
func (b *Box) roster(l *people.List) (*roster, error) {
	r := &roster{list: l, good: map[string][]Key{}, fresh: map[string][]Key{}, owned: map[string]bool{}}
	err := b.withKnown(func(k *known) error {
		first := k.empty()
		var met []firstKeys
		for i := range l.People {
			p := standing(l, &l.People[i])
			mine := b.owned(l, k, &l.People[i])
			n := lower(p.Name)
			var one firstKeys
			_, one.listed = k.keys[n]
			for _, name := range append([]string{p.Name}, p.Aliases...) {
				if len(k.keys[lower(name)]) == 0 {
					one.names = append(one.names, name)
				} else if one.of == "" {
					one.of = name
				}
			}
			good, fresh := k.keysOf(p, mine)
			one.keys = good
			one.names = slices.DeleteFunc(one.names, func(name string) bool { return len(k.keys[lower(name)]) == 0 })
			if !mine && len(one.names) > 0 {
				met = append(met, one)
			}
			for _, name := range namesOf(p) {
				if _, ok := k.keys[name]; !ok && !mine {
					k.keys[name] = []string{}
				}
			}
			if mine {
				r.owned[n] = true
				for _, key := range good {
					if !slices.ContainsFunc(r.mine, func(have Key) bool { return have.Word == key.Word }) {
						r.mine = append(r.mine, key)
					}
				}
			}
			r.good[n] = append(r.good[n], good...)
			r.fresh[n] = append(r.fresh[n], fresh...)
		}
		r.ours = append(slices.Clone(k.mine), k.own)
		if p := l.Find(b.me()); p != nil && !b.owned(l, k, p) {
			r.unheld = p
			r.apart = slices.ContainsFunc(p.Keys, func(w string) bool { key, ok := parseKey(w); return ok && key.Word != k.own })
		}
		// Before the record is written: a failure in between says it again.
		_, err := Record(b.Dir, append(firstKeyEntries(met, first, b.now()), b.unshown(k)...)...)
		return err
	})
	return r, err
}

// unheldText tells the user that the list has them on the line p, and this computer does
// not hold its name.
func (b *Box) unheldText(p *people.Person) string {
	text := fmt.Sprintf("the people list has you as %s, a name this computer does not know as yours. Until it does, no other computer of yours counts here: "+
		"none can read what you send from this one, and none can give it a command. ", Written(p.Name))
	switch {
	case b.Agent:
		return text + "JAIRA_USER is set here and hides your other names."
	case hidden(lower(p.Name)):
		return text + "The name has characters that may not show: if the line is yours, give it another one."
	}
	return text + fmt.Sprintf("If that is your name, run here: jaira whoami --set %[1]s for every board of this computer, or jaira whoami --here %[1]s for this board only. "+
		"If it is not, run nothing: somebody put your name on their line, ask them.", quote(p.Name))
}

// unshown is the inbox's word about the keys that count as the user's own computers'
// and that they were never told of: confirmed before there was a switch for it, or
// signed by another computer of theirs. It says so once.
func (b *Box) unshown(k *known) []Entry {
	var prints []string
	for _, w := range k.mine {
		if key, ok := parseKey(w); ok && w != k.own && !slices.Contains(k.shown, w) {
			prints = append(prints, key.Fingerprint())
			k.shown = append(k.shown, w)
		}
	}
	if len(prints) == 0 {
		return nil
	}
	all := strings.Join(prints, ", ")
	return []Entry{{Key: "ownkeys:" + nameOf(all), Kind: FirstKey, At: b.now().UTC(),
		Text: fmt.Sprintf("these keys count here as other computers of yours: %s. Compare each with what 'jaira people trust <your name>' shows on that computer. "+
			"If one is not yours, run here: jaira people distrust <fingerprint>.", all)}}
}

// empty says whether the record knows nobody but this computer.
func (k *known) empty() bool {
	for _, words := range k.keys {
		if len(words) == 0 || slices.ContainsFunc(words, func(w string) bool { return w != k.own }) {
			return false
		}
	}
	return true
}

// firstKeys are the keys that count for names on one line because they are the
// first ones seen for them. listed says the line's name was on the list before,
// without a key; of is another name on the line that has them already.
type firstKeys struct {
	names  []string
	keys   []Key
	listed bool
	of     string
}

func (f firstKeys) called() string { return strings.Join(f.names, ", ") }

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
			all = append(all, f.called()+" ("+f.prints()+")")
		}
		return []Entry{{Key: "firstkey:" + nameOf(strings.Join(all, "\n")), Kind: FirstKey, At: at.UTC(),
			Text: "the first keys this clone saw count from now on: " + strings.Join(all, ", ") + ". A name that stands here twice is two people: ask which one is yours before you write."}}
	}
	var out []Entry
	for _, f := range met {
		text := fmt.Sprintf("%s is new on the people list, and the first key there, %s, counts from now on. If you know a person of that name here already, this is somebody else: ask them another way before you write.", f.called(), f.prints())
		switch {
		case f.of != "":
			text = fmt.Sprintf("the people list now says that %s is also called %s, and the key %s counts for that name from now on. Whoever may push can write that: if you know somebody else of that name, ask them another way before you write.", f.of, f.called(), f.prints())
		case f.listed:
			text = fmt.Sprintf("%s was on the people list without a key and has the first one now, %s, as everybody gets it who updates jaira. It counts from now on. Whoever may push can put one there, or a name that looks like another: to be sure, compare it with them another way.", f.called(), f.prints())
		}
		out = append(out, Entry{Key: "firstkey:" + lower(f.called()) + ":" + f.prints(), Kind: FirstKey, From: f.names[0], At: at.UTC(), Text: text})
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
		if p := l.Find(me); p != nil && b.owned(l, k, p) {
			k.accept(standing(l, p), m.key())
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
	// This computer's key on a line that is not its user's counts for nobody there.
	if p := l.Find(name); p != nil && slices.Contains(p.Keys, own) && !slices.ContainsFunc(out, func(k PersonKey) bool { return k.Here }) {
		if k, ok := parseKey(own); ok {
			out = append(out, PersonKey{k.Fingerprint(), false, true})
		}
	}
	return out, nil
}

// ErrNoSuchKey means the person has no key with that fingerprint.
var ErrNoSuchKey = errors.New("no key with that fingerprint")

var (
	// ErrOwnLine means the key stands on the user's own line, and nobody said that
	// it is of a computer of theirs.
	ErrOwnLine = errors.New("this line goes by your own name")
	// ErrNotOwnLine means a key was called one of the user's computers', and stands
	// on a line that is not theirs.
	ErrNotOwnLine = errors.New("this line is not your own")
	// ErrOwnKey means a key was to be confirmed as another person's, and is one of the
	// user's computers'.
	ErrOwnKey = errors.New("this key is of a computer of your own")
	// ErrThisComputer means the key is this computer's.
	ErrThisComputer = errors.New("that is the key of this computer")
)

// ErrNotSigned means a key is confirmed or disowned here, but this computer's change
// did not reach the people list.
var ErrNotSigned = errors.New("the people list was not written")

// Confirmed is what a Confirm did.
type Confirmed struct {
	// Signed says this computer signed the key and published the signature.
	Signed bool
	// Against are the names on the person's line that have keys but not this one,
	// or pass for somebody else's. Until the key is confirmed for each of them, or
	// they are off the line, it does not count.
	Against []string
}

// Confirm makes the key with this fingerprint one of the keys of name. The line it
// is on may claim to be somebody else as well, and who confirms a key for one name
// has not said anything about another that has keys: those are named in the answer.
// Once the key counts, the names without one get it as well, see trust.
//
// own says that the key is of another computer of this user: only then does it become
// one of theirs, and this computer signs it, so nobody else has to confirm it. Where
// that does not fit the line, nothing is confirmed. before, when not nil, is told
// whose line the key is on, before anything is recorded or signed.
func (b *Box) Confirm(name, fingerprint string, own bool, before func(person string)) (done Confirmed, err error) {
	// Called another computer of the user's, this one's key is a slip of the terminal.
	if m, err := loadMachine(b.Home); own && err == nil && sameFingerprint(m.key().Fingerprint(), fingerprint) {
		return done, ErrThisComputer
	}
	l, err := people.Load(b.Repo)
	if err != nil {
		return done, err
	}
	p := l.Find(name)
	key := keyWith(p, fingerprint)
	// jaira shows a name without its hidden characters, so nobody can type it: the
	// fingerprint says who is meant.
	typed := lower(Clean(name))
	looks := func(n string) bool { return lower(Clean(n)) == typed }
	for i := 0; i < len(l.People) && key.Word == ""; i++ {
		q := &l.People[i]
		for _, n := range append([]string{q.Name}, q.Aliases...) {
			if key.Word == "" && looks(n) {
				p, name, key = q, n, keyWith(q, fingerprint)
			}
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
	r, err := b.roster(l)
	if err != nil {
		return done, err
	}
	switch owned := r.owned[lower(p.Name)]; {
	case owned && !own:
		return done, fmt.Errorf("%w: %s", ErrOwnLine, Written(p.Name))
	case own && !owned:
		return done, fmt.Errorf("%w: %s", ErrNotOwnLine, Written(p.Name))
	case !own && slices.Contains(r.ours, key.Word):
		if m, err := loadMachine(b.Home); err == nil && m.key().Word == key.Word {
			return done, ErrThisComputer
		}
		return done, fmt.Errorf("%w: %s", ErrOwnKey, key.Fingerprint())
	}
	if before != nil {
		before(p.Name)
	}
	if err := b.withKnown(func(k *known) error {
		p := standing(l, p)
		if own {
			k.confirmOwn(p, key)
			k.confirm(name, key)
			if looks(p.Name) {
				k.confirm(p.Name, key)
			}
			done.Against = k.against(p, key)
		} else {
			// The names that look like the one typed are all meant, the shown one last.
			for _, a := range p.Aliases {
				if a != name && looks(a) {
					k.trust(p, a, key)
				}
			}
			done.Against = k.trust(p, name, key)
			if looks(p.Name) {
				done.Against = k.trust(p, p.Name, key)
			}
		}
		return nil
	}); err != nil || len(done.Against) > 0 {
		return done, err
	}
	if err := drop(b.Dir, func(e Entry) bool { return e.Kind == NewKey && e.Key == newKeyEntry(p.Name, key) }); err != nil {
		return done, err
	}
	if !own {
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

// Disown is the user's word that the key with this fingerprint is of no computer of
// theirs: it stops counting as one here, whatever signed it, and goes off their lines
// of the people list with the signatures of it. This computer's signature goes off every
// line. With ErrNotSigned the list was not reached, and the rest is done. off says
// whether the list changed, left are the people on whose lines the key still stands,
// signed the fingerprints of the user's keys that carry a signature of this one.
func (b *Box) Disown(fingerprint string) (off bool, left, signed []string, err error) {
	l, err := people.Load(b.Repo)
	if err != nil {
		return false, nil, nil, err
	}
	m, err := loadMachine(b.Home)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, nil, nil, err
	}
	if m != nil && sameFingerprint(m.key().Fingerprint(), fingerprint) {
		return false, nil, nil, ErrThisComputer
	}
	if _, err := b.roster(l); err != nil {
		return false, nil, nil, err
	}
	var key Key
	lines := map[string]bool{}
	if err := b.withKnown(func(k *known) error {
		words := slices.Concat(k.mine, k.refused)
		for i := range l.People {
			if p := &l.People[i]; b.owned(l, k, p) {
				words = append(words, p.Keys...)
				lines[lower(p.Name)] = true
			}
		}
		if key = keyWith(&people.Person{Keys: words}, fingerprint); key.Word == "" {
			return fmt.Errorf("%w: %s, among your computers", ErrNoSuchKey, fingerprint)
		}
		signed = signedBy(l, key, func(w string) bool { return w != k.own && slices.Contains(words, w) })
		k.disown(key.Word)
		return nil
	}); err != nil {
		return false, nil, nil, err
	}
	// goes says whether the word w has to go off the line p: on the user's own lines the
	// key and every signature of it, and this computer's signature wherever it stands.
	goes := func(p *people.Person, w string) bool {
		var by []Key
		if m != nil {
			by = append(by, m.key())
		}
		if lines[lower(p.Name)] {
			if w == key.Word {
				return true
			}
			for _, w := range p.Keys {
				if k, ok := parseKey(w); ok {
					by = append(by, k)
				}
			}
		}
		return endorsed(key, []string{w}, by)
	}
	clean := func(l *people.List) (did bool) {
		for i := range l.People {
			p := &l.People[i]
			stay := slices.DeleteFunc(slices.Clone(p.Keys), func(w string) bool { return goes(p, w) })
			did = did || len(stay) != len(p.Keys)
			p.Keys = stay
		}
		return did
	}
	if off = clean(l); off {
		if l, off, err = people.Update(b.Repo, func(l *people.List) (bool, error) { return clean(l), nil }); err != nil {
			return false, nil, signed, fmt.Errorf("%w: %w", ErrNotSigned, err)
		}
	}
	for _, p := range l.People {
		if slices.Contains(p.Keys, key.Word) {
			left = append(left, p.Name)
		}
	}
	return off, left, signed, nil
}

// signedBy lists the fingerprints of the keys that key has signed on the list,
// itself or through one it signed, and that are wanted.
func signedBy(l *people.List, key Key, wanted func(word string) bool) (out []string) {
	by, seen := []Key{key}, map[string]bool{key.Word: true}
	for i := 0; i < len(by); i++ {
		for _, p := range l.People {
			for _, w := range p.Keys {
				if k, ok := parseKey(w); ok && !seen[w] && endorsed(k, p.Keys, by[i:i+1]) {
					seen[w] = true
					by = append(by, k)
					if wanted(w) {
						out = append(out, k.Fingerprint())
					}
				}
			}
		}
	}
	return out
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
