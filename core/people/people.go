// Package people holds the board's list of who is who: each person once, under
// the one name jaira writes for them, with every other name that means them —
// a git user.name on another machine, a user.email, a handle somebody else
// typed into an assignee.
//
// It exists because a person used to appear on a board under as many names as
// they had git configurations, and nothing could say that "BeMuCa" and
// "berkc" were one human. The list travels on its own ref, gitref.PeopleRef,
// so everybody who fetches reads the same answer; it is not a per-machine
// setting, because a name that differs per machine is the problem it solves.
//
// The file is the API, as everywhere in jaira: one person a line,
//
//	berkc: BeMuCa, berk@example.com
//
// the jaira name, a colon, then the other names, comma-separated. Among the
// names may stand tokens, "<key>=<value>" (Person.Tokens): "id=<user id>" says
// which computers are this person's. They sit where an alias does because a
// jaira that does not know them, 0.7.2 and older, keeps every alias when it
// rewrites the file. Lines
// starting with # and blank lines are ignored, so a person may edit the ref's
// file by hand; a write through jaira rewrites it sorted, without them.
//
// Tickets are never rewritten. An old ticket keeps the name it was written
// under, and every reader asks Canonical for the name to show — which is what
// makes a rename one write instead of a migration of every ticket file.
package people

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Person is one human: the name jaira writes for them and every other name
// that means them.
type Person struct {
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
	// Keys are the words of the line that carry a computer's message keys, or
	// one key's signature under another (KeyPrefix, EndorsePrefix), as written.
	// core/inbox reads them. An older jaira takes them for aliases and keeps them.
	Keys []string `json:"-"`
	// Tokens are the "<key>=<value>" entries of the line, kept as they stand
	// whether this build knows the key or not. They name nobody and are shown
	// to nobody.
	Tokens []string `json:"-"`
}

// The prefixes of the words that are no names.
const (
	KeyPrefix     = "jaira-key-"
	EndorsePrefix = "jaira-ok-"
)

func isKeyWord(s string) bool {
	return strings.HasPrefix(s, KeyPrefix) || strings.HasPrefix(s, EndorsePrefix)
}

// idKey is the token carrying a user id, one per computer of the person. An
// id only says which entry a computer's owner chose: whoever may push to the
// repository can write any id, so nothing may be allowed because of one.
const idKey = "id="

// mailboxOff is the token of a person who switched their mailbox off. Their keys
// stay on the line: they prove the messages the person sent before.
const mailboxOff = "mailbox=off"

// MailboxOff says whether the person switched their mailbox off.
func (p *Person) MailboxOff() bool { return slices.Contains(p.Tokens, mailboxOff) }

// SetMailbox switches the mailbox of the person name means on or off, and reports
// whether that changed the list. Without a key there is nothing to switch off.
func (l *List) SetMailbox(name string, on bool) bool {
	p := l.Find(name)
	if p == nil || p.MailboxOff() != on || !on && len(p.Keys) == 0 {
		return false
	}
	p.setMailboxOff(!on)
	return true
}

func (p *Person) setMailboxOff(off bool) {
	p.Tokens = slices.DeleteFunc(p.Tokens, func(t string) bool { return t == mailboxOff })
	if off {
		p.Tokens = append(p.Tokens, mailboxOff)
	}
}

func (p *Person) HasID() bool {
	return slices.ContainsFunc(p.Tokens, func(t string) bool { return strings.HasPrefix(t, idKey) })
}

// isToken tells "<key>=<value>" from a name: a lower-case key, and no space.
func isToken(v string) bool {
	key, value, ok := strings.Cut(v, "=")
	return ok && key != "" && value != "" && !strings.ContainsFunc(v, unicode.IsSpace) &&
		strings.Trim(key, "abcdefghijklmnopqrstuvwxyz0123456789-_") == ""
}

// List is the whole file. The zero value and a nil *List are an empty list,
// so a board nobody has named a person on behaves exactly as before.
type List struct {
	People []Person
}

var (
	// ErrBadName means a name cannot be written into the file: empty, or
	// carrying the colon or comma the line format splits on.
	ErrBadName = errors.New("not a usable name")
	// ErrTaken means a name already belongs to somebody else. Nothing was
	// written.
	ErrTaken = errors.New("name belongs to another person")
	// ErrUnknown means no person goes by that name.
	ErrUnknown = errors.New("no person of that name")
	// ErrJairaName means the name is the one the person is shown under, which
	// can be changed but not taken away.
	ErrJairaName = errors.New("name is the jaira name")
	// ErrOtherKey means the name is a line of message keys, which only the computers
	// they belong to take to another line, see Claim.
	ErrOtherKey = errors.New("only the computer a message key belongs to takes it to another line")
	// ErrNotTheirs means the person has no such other name.
	ErrNotTheirs = errors.New("not a name of that person")
)

// Parse reads the file. A line it cannot read — no colon, or nothing before
// it — is skipped rather than refused: a list half-understood still names
// everyone it can, and one bad hand edit must not blind every command.
func Parse(content []byte) *List {
	l := &List{}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, rest, ok := strings.Cut(line, ":")
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			continue
		}
		p := Person{Name: name}
		for _, a := range strings.Split(rest, ",") {
			a = strings.TrimSpace(a)
			if isKeyWord(a) {
				if !slices.Contains(p.Keys, a) {
					p.Keys = append(p.Keys, a)
				}
				continue
			}
			if isToken(a) {
				if !slices.Contains(p.Tokens, a) {
					p.Tokens = append(p.Tokens, a)
				}
				continue
			}
			if a != "" && !same(a, name) && !containsFold(p.Aliases, a) {
				p.Aliases = append(p.Aliases, a)
			}
		}
		l.People = append(l.People, p)
	}
	return l
}

// header opens every file jaira writes, so a person who finds the ref knows
// how to edit it without reading this package.
const header = `# jaira people: one person a line - the jaira name, a colon, then every other
# name that means them (git user.name, git user.email), comma-separated.
# 'jaira people alias' and 'jaira people rename' write this file. A word that
# starts with jaira-key- or jaira-ok- belongs to a computer's message key.
`

// Bytes renders the list sorted, so two writes of one list are one file and a
// diff of the ref shows only what changed.
func (l *List) Bytes() []byte {
	var b strings.Builder
	b.WriteString(header)
	for _, p := range l.Sorted() {
		b.WriteString(p.Name)
		b.WriteString(":")
		for i, a := range slices.Concat(p.Aliases, p.Tokens, p.Keys) {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(" ")
			b.WriteString(a)
		}
		b.WriteString("\n")
	}
	return []byte(b.String())
}

// Sorted is every person by name, each one's aliases sorted too, ignoring
// case. The list itself is left in file order.
func (l *List) Sorted() []Person {
	if l == nil {
		return nil
	}
	out := make([]Person, len(l.People))
	for i, p := range l.People {
		p.Aliases = slices.Clone(p.Aliases)
		p.Keys = slices.Clone(p.Keys)
		slices.Sort(p.Keys)
		sort.SliceStable(p.Aliases, func(a, b int) bool { return lessFold(p.Aliases[a], p.Aliases[b]) })
		out[i] = p
	}
	sort.SliceStable(out, func(a, b int) bool { return lessFold(out[a].Name, out[b].Name) })
	return out
}

// Find is the person a name means — their jaira name or any alias, ignoring
// case and surrounding space — or nil. A hand-edited file that gives one
// alias to two people answers with the first of them in file order.
func (l *List) Find(name string) *Person {
	if l == nil || strings.TrimSpace(name) == "" {
		return nil
	}
	for i := range l.People {
		if same(l.People[i].Name, name) {
			return &l.People[i]
		}
	}
	for i := range l.People {
		if containsFold(l.People[i].Aliases, name) {
			return &l.People[i]
		}
	}
	return nil
}

// Canonical is the name jaira shows and writes for name: the jaira name of
// the person it means, or name itself, trimmed, when it means nobody listed.
func (l *List) Canonical(name string) string {
	if p := l.Find(name); p != nil {
		return p.Name
	}
	return strings.TrimSpace(name)
}

// Names is every name of the person name means, the jaira name first; for a
// name the list does not know, just that name.
func (l *List) Names(name string) []string {
	p := l.Find(name)
	if p == nil {
		return []string{strings.TrimSpace(name)}
	}
	return append([]string{p.Name}, p.Aliases...)
}

// Same reports whether a and b mean the same person: equal ignoring case, or
// two names of one listed person. Two empty names are nobody, not the same.
func (l *List) Same(a, b string) bool {
	if strings.TrimSpace(a) == "" || strings.TrimSpace(b) == "" {
		return false
	}
	return same(l.Canonical(a), l.Canonical(b))
}

// Handed reads "from -> to" for a ticket whose assignee somebody else set: the
// person who set it, then the person who holds it. It is "" when nobody
// recorded who set it, when nobody holds it, or when both are the same person.
func (l *List) Handed(by, to string) string {
	if strings.TrimSpace(by) == "" || strings.TrimSpace(to) == "" || l.Same(by, to) {
		return ""
	}
	return l.Canonical(by) + " -> " + l.Canonical(to)
}

// Alias gives person one more name. person may itself be any name of a listed
// person; a person nobody listed yet is added under that name. A name that
// already means somebody else is refused with ErrTaken, and with ErrOtherKey where
// their line is only a name and its keys (onlyKeys). Reports whether anything changed.
func (l *List) Alias(person, alias string) (bool, error) {
	person, alias = strings.TrimSpace(person), strings.TrimSpace(alias)
	if err := check(person); err != nil {
		return false, err
	}
	if err := check(alias); err != nil {
		return false, err
	}
	p := l.Find(person)
	if other := l.Find(alias); other != nil {
		if p != nil && other == p {
			return false, nil
		}
		if p != nil && onlyKeys(other) {
			return false, fmt.Errorf("%w: %s", ErrOtherKey, other.Name)
		}
		return false, fmt.Errorf("%w: %q is a name of %s", ErrTaken, alias, other.Name)
	}
	if p == nil {
		if same(person, alias) {
			return false, nil
		}
		l.People = append(l.People, Person{Name: person})
		p = &l.People[len(l.People)-1]
	}
	p.Aliases = append(p.Aliases, alias)
	return true, nil
}

// Unalias takes other names off the person name means and returns them as they
// stood on the line. All of them go or, with an error, none: their jaira name,
// a name they do not have, and the ids and keys of their computers are refused.
func (l *List) Unalias(name string, aliases ...string) ([]string, error) {
	p := l.Find(name)
	if p == nil {
		return nil, fmt.Errorf("%w: %q", ErrUnknown, strings.TrimSpace(name))
	}
	for _, a := range aliases {
		a = strings.TrimSpace(a)
		switch {
		case isKeyWord(a):
			return nil, fmt.Errorf("%w: %q is a message key of a computer", ErrBadName, a)
		case isToken(a):
			return nil, fmt.Errorf("%w: %q is a token of the people file", ErrBadName, a)
		case same(a, p.Name):
			return nil, fmt.Errorf("%w: %q is what %s is shown as", ErrJairaName, a, p.Name)
		case !containsFold(p.Aliases, a):
			return nil, fmt.Errorf("%w: %s does not go by %q", ErrNotTheirs, p.Name, a)
		}
	}
	gone, kept := []string{}, []string{}
	for _, a := range p.Aliases {
		if containsFold(aliases, a) {
			gone = append(gone, a)
		} else {
			kept = append(kept, a)
		}
	}
	p.Aliases = kept
	return gone, nil
}

// AddKey puts a key word on the line of the person name means, adding the
// person when nobody goes by it. Reports whether anything changed.
func (l *List) AddKey(name, word string) (bool, error) {
	name = strings.TrimSpace(name)
	if err := check(name); err != nil {
		return false, err
	}
	if !isKeyWord(word) || strings.ContainsAny(word, ":, \t\n\r") {
		return false, fmt.Errorf("%w: %q is no key", ErrBadName, word)
	}
	p := l.Find(name)
	if p == nil {
		l.People = append(l.People, Person{Name: name})
		p = &l.People[len(l.People)-1]
	}
	if slices.Contains(p.Keys, word) {
		return false, nil
	}
	p.Keys = append(p.Keys, word)
	return true, nil
}

// Rename makes to the jaira name of the person old means; the name they had
// becomes one of their aliases, so every ticket written under it is still
// theirs. to may already be one of their own aliases, never a name of
// anybody else.
func (l *List) Rename(old, to string) error {
	old, to = strings.TrimSpace(old), strings.TrimSpace(to)
	if err := check(to); err != nil {
		return err
	}
	p := l.Find(old)
	if p == nil {
		return fmt.Errorf("%w: %q", ErrUnknown, old)
	}
	if other := l.Find(to); other != nil && other != p {
		return fmt.Errorf("%w: %q is a name of %s", ErrTaken, to, other.Name)
	}
	if p.Name == to {
		return nil
	}
	aliases := []string{}
	if !same(p.Name, to) {
		aliases = append(aliases, p.Name)
	}
	for _, a := range p.Aliases {
		if !same(a, to) && !containsFold(aliases, a) {
			aliases = append(aliases, a)
		}
	}
	p.Name, p.Aliases = to, aliases
	return nil
}

// Me is what a computer knows of the person at it: their user id, and git's
// names for them. Key is the word of the computer's own message key, "" while it has none.
type Me struct{ ID, Git, Email, Key string }

// ByID is the person whose entry carries the user id, or nil.
func (l *List) ByID(id string) *Person {
	if l == nil || id == "" {
		return nil
	}
	for i := range l.People {
		if slices.Contains(l.People[i].Tokens, idKey+id) {
			return &l.People[i]
		}
	}
	return nil
}

// Entry is the person me is: the one carrying their id, else one git's names
// find that carries nobody's id yet. An entry with other ids or other keys only is
// another computer's, and whether that is the same human only they can say: git names
// can be shared, and who is on an entry with a key can get what is written to it.
func (l *List) Entry(me Me) *Person {
	if p := l.ByID(me.ID); p != nil {
		return p
	}
	if p := l.ByGit(me); p != nil && !p.HasID() && (len(p.Keys) == 0 || slices.Contains(p.Keys, me.Key)) {
		return p
	}
	return nil
}

// Unsaid is a line with me's key and other computers' ids only, or nil: jaira 0.8 put the
// keys of everybody with one git name on one line. Until the person says whether they are
// the one it is about, they go on as that line and nothing on it changes.
func (l *List) Unsaid(me Me) *Person {
	if p := l.ByGit(me); p != nil && l.Entry(me) == nil && p.Has(me) {
		return p
	}
	return nil
}

// Has says whether the computer me stands on the line p itself: by its id or its own
// key. A name says nothing, two people can share one. What a command may do to the keys
// of the list follows from it: it moves me's own key only, and takes another one off
// only a line me stands on.
func (p *Person) Has(me Me) bool {
	return me.ID != "" && slices.Contains(p.Tokens, idKey+me.ID) || me.Key != "" && slices.Contains(p.Keys, me.Key)
}

// Shared says whether another computer than me stands on the line p too.
func (p *Person) Shared(me Me) bool {
	return slices.ContainsFunc(p.Tokens, func(t string) bool { return strings.HasPrefix(t, idKey) && t != idKey+me.ID }) ||
		len(p.OtherKeys(me)) > 0
}

// OtherKeys are the words of the message keys on the line p that are not me's.
func (p *Person) OtherKeys(me Me) []string {
	return slices.DeleteFunc(slices.Clone(p.Keys), func(w string) bool { return w == me.Key || !strings.HasPrefix(w, KeyPrefix) })
}

// Is says whether p is the line that was once, as q read it from an older list: an id or a
// key of q is on it, or neither had any and the name is the same. A name alone may have gone
// to somebody else since.
func (p *Person) Is(q *Person) bool {
	marks := func(p *Person) []string {
		return append(slices.DeleteFunc(slices.Clone(p.Tokens), func(t string) bool { return !strings.HasPrefix(t, idKey) }), p.OtherKeys(Me{})...)
	}
	mine, theirs := marks(p), marks(q)
	if len(theirs) == 0 {
		return len(mine) == 0 && same(p.Name, q.Name)
	}
	return slices.ContainsFunc(theirs, func(m string) bool { return slices.Contains(mine, m) })
}

// Of are the lines me stands on: the one with their id, and one git's names find that
// has their key. The same key elsewhere is told by Elsewhere.
func (l *List) Of(me Me) []*Person {
	var out []*Person
	for _, p := range []*Person{l.ByID(me.ID), l.ByGit(me)} {
		if p != nil && p.Has(me) && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// Elsewhere are the names of the other lines that have me's key beside another computer's.
// The list does not say why: git may have called me something else then, or it is the line of
// an agent under JAIRA_USER with the same home directory. So nothing moves me's key from there.
func (l *List) Elsewhere(me Me) []string {
	of, out := l.Of(me), []string{}
	for i := range l.People {
		if p := &l.People[i]; me.Key != "" && slices.Contains(p.Keys, me.Key) && p.Shared(me) && !slices.Contains(of, p) {
			out = append(out, p.Name)
		}
	}
	return out
}

// ByGit is the person git's names for me mean, whoever's ids they carry.
func (l *List) ByGit(me Me) *Person {
	if p := l.Find(me.Git); p != nil {
		return p
	}
	return l.Find(me.Email)
}

// How says how far Claim may go.
type How int

const (
	// Link gives me an entry or marks the one me has; it changes no name and moves
	// no key, as nobody was asked: with an Unsaid line it does nothing.
	Link How = iota
	// Rename also makes name the jaira name of that entry.
	Rename
	// Join puts me on the entry name already means: the person said that it
	// is them.
	Join
)

// Claim records on the list that me goes by name, and leaves their id on the
// entry. Their key comes along from the line it was on, see leave. A name of somebody else is refused with ErrTaken unless how is Join.
// Git's user.name becomes an alias where the file can hold it and nobody has
// it, so that tickets written under it are found; the email is only looked up,
// never written, as the list may travel on a public remote. Reports whether
// anything changed.
func (l *List) Claim(me Me, name string, how How) (bool, error) {
	name = strings.TrimSpace(name)
	if how == Link && l.Unsaid(me) != nil {
		return false, nil
	}
	p, other := l.Entry(me), l.Find(name)
	// The name they already have here may be one check would refuse today.
	if err := check(name); err != nil && (p == nil || p.Name != name) {
		return false, err
	}
	before := string(l.Bytes())
	if other != nil && other != p {
		if how != Join {
			return false, fmt.Errorf("%w: %q is a name of %s", ErrTaken, name, other.Name)
		}
		p = other
	}
	if p == nil {
		l.People = append(l.People, Person{Name: name})
		p = &l.People[len(l.People)-1]
	}
	// An entry only git's name found stays: that name can be shared, and
	// nobody asked whether its person is this one. Link leaves no line at all.
	for from := l.leaving(me, p); from != nil && how != Link; from = l.leaving(me, p) {
		p = l.leave(from, p, me)
	}
	if !slices.Contains(p.Tokens, idKey+me.ID) {
		p.Tokens = append(p.Tokens, idKey+me.ID)
	}
	if how == Rename && p.Name != name {
		if err := l.Rename(p.Name, name); err != nil {
			return false, err
		}
	}
	if git := strings.TrimSpace(me.Git); check(git) == nil && l.Find(git) == nil {
		p.Aliases = append(p.Aliases, git)
	}
	return before != string(l.Bytes()), nil
}

// leaving is a line me stands on that is not p, or nil.
func (l *List) leaving(me Me, p *Person) *Person {
	for _, q := range l.Of(me) {
		if q != p {
			return q
		}
	}
	return nil
}

// leave takes me from the line from over to the line to, and returns to, which may have
// moved. Where nobody else stands on from, all of it goes along with its names, so that
// what was written under those stays the person's. Where another computer does, me takes
// their id and key and the rest stays: whether the two are the same human is not me's to
// say, and a key on the wrong line reads that line's messages.
func (l *List) leave(from, to *Person, me Me) *Person {
	if !from.Shared(me) {
		to.Aliases = append(append(to.Aliases, from.Name), from.Aliases...)
		return l.join(to, from)
	}
	// The off comes along, except beside another computer's id alone: then it is about
	// whoever that is. Where to has no key yet it does even so: me may have switched it off
	// before the id came, and a new mailbox starts off rather than on against their will.
	off := from.MailboxOff() && (from.Has(Me{ID: me.ID}) || !from.HasID() || len(to.Keys) == 0)
	from.Tokens = slices.DeleteFunc(from.Tokens, func(t string) bool { return t == idKey+me.ID })
	if i := slices.Index(from.Keys, me.Key); i >= 0 {
		from.Keys = slices.Delete(from.Keys, i, i+1)
		to.takeMail(&Person{Keys: []string{me.Key}})
	}
	to.setMailboxOff(to.MailboxOff() || off)
	return to
}

// place is where the line p points at stands. Lines are told apart by place,
// never by name: a hand edit can leave two lines of one name.
func (l *List) place(p *Person) int {
	for i := range l.People {
		if &l.People[i] == p {
			return i
		}
	}
	return -1
}

// Check says why name cannot be a jaira name, or nil.
func Check(name string) error { return check(strings.TrimSpace(name)) }

// check refuses a name the line format cannot carry.
func check(name string) error {
	switch {
	case name == "":
		return fmt.Errorf("%w: empty", ErrBadName)
	case strings.ContainsAny(name, ":,\n\r"):
		return fmt.Errorf("%w: %q carries a colon, a comma or a line break, which the people file splits on", ErrBadName, name)
	case isKeyWord(name):
		return fmt.Errorf("%w: %q starts like a message key", ErrBadName, name)
	case strings.HasPrefix(name, "#"):
		return fmt.Errorf("%w: %q starts with #, which the people file reads as a comment", ErrBadName, name)
	case isToken(name):
		return fmt.Errorf("%w: %q reads as a token of the people file, not as a name", ErrBadName, name)
	case !utf8.ValidString(name), strings.ContainsFunc(name, unseen),
		strings.ContainsFunc(name, unicode.IsControl), !strings.ContainsFunc(name, unicode.IsGraphic):
		return fmt.Errorf("%w: %q carries a character that cannot be seen", ErrBadName, name)
	}
	return nil
}

// unseen reports a character that shows nothing or turns the text around, and
// so makes two names look like one. The joiners U+200C and U+200D are let
// through: Persian and emoji are written with them.
func unseen(r rune) bool {
	return r != 0x200c && r != 0x200d && unicode.In(r, unicode.Cf, unicode.Other_Default_Ignorable_Code_Point)
}

func same(a, b string) bool { return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b)) }

func containsFold(list []string, v string) bool {
	return slices.ContainsFunc(list, func(x string) bool { return same(x, v) })
}

func lessFold(a, b string) bool {
	la, lb := strings.ToLower(a), strings.ToLower(b)
	if la != lb {
		return la < lb
	}
	return a < b
}

// Fold is the one spelling of a name: two names are the same person's exactly
// when their folds are equal, which is what strings.EqualFold says.
func Fold(name string) string {
	return strings.Map(func(r rune) rune {
		least := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			least = min(least, f)
		}
		return least
	}, name)
}

// takeMail adds the keys and tokens of other to p's. Whether the keys count for p
// is for each reader to confirm. The mailbox is off when it was off on either line:
// anybody may join two lines, and only the person switches theirs on again.
func (p *Person) takeMail(other *Person) {
	p.Tokens = append(p.Tokens, other.Tokens...)
	p.setMailboxOff(p.MailboxOff()) // once, where both had it
	for _, w := range other.Keys {
		if !slices.Contains(p.Keys, w) {
			p.Keys = append(p.Keys, w)
		}
	}
}

// onlyKeys says whether a line is no more than a name and its keys. jaira adds
// such a line by itself, for the git name of a computer that publishes its key,
// so nobody has said yet who that is. An id says so.
func onlyKeys(p *Person) bool { return len(p.Keys) > 0 && len(p.Aliases) == 0 && !p.HasID() }

// join moves the keys of other to p, drops other's line and returns p, which
// has moved.
func (l *List) join(p, other *Person) *Person {
	p.takeMail(other)
	at, gone := l.place(p), l.place(other)
	l.People = slices.Delete(l.People, gone, gone+1)
	if at > gone {
		at--
	}
	return &l.People[at]
}
