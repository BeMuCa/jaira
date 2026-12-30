package inbox

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Mailbox is where a person stands with the messages of a board. The mailbox is the
// person's, not a computer's: it is their line of the people list having a message
// key, which only they decide on, see OpenMailbox.
type Mailbox string

const (
	NoMailbox     Mailbox = "none"
	MailboxOn     Mailbox = "on"
	MailboxOff    Mailbox = "off"     // switched off, the keys still there
	MailboxWanted Mailbox = "pending" // asked for, and not on the people list yet
	MailboxUnsure Mailbox = "unsure"  // the person has to say who they are first, see ErrOtherLine
)

// MailboxUse is what a mailbox is good for, for the places that offer one.
const MailboxUse = "A mailbox lets the people on this board write to you, and you to them.\n" +
	"It is worth it when several people work here, or you do from several computers."

// MailboxLater is said while the mailbox is asked for and not there yet.
const MailboxLater = "Your mailbox is created with the first fetch that can: this board needs a remote that is reachable and lets you push, and a ticket that was sent there."

// MailboxFile remembers, in the repository's state directory, that the user of the
// names in it, one a line, asked for a mailbox which could not be put on the people
// list yet. All their names, since the list may give them another one by then.
const MailboxFile = "mailbox-wanted"

// ErrNoMailbox means the user has no mailbox of their own, so nobody could check
// that a message is theirs, or answer it.
var ErrNoMailbox = errors.New("you have no mailbox on this board, or it is off: 'jaira mailbox on' creates one")

// HasMailbox says whether p can be written to: there is a key on their line, and
// they did not switch their mailbox off.
func HasMailbox(p *people.Person) bool {
	return p != nil && !p.MailboxOff() && slices.ContainsFunc(p.Keys, func(w string) bool { _, ok := parseKey(w); return ok })
}

// ErrOtherLine means the only thing that ties the user to their line of the people list
// is a name, and the line has the id or the key of another computer. It may be somebody
// else's with the same git name, who would read their messages: no key goes there and
// nothing is switched off there before the person said who they are.
var ErrOtherLine = errors.New("the people list of this board has your name on another computer, and only you know whether that is you. If it is, run 'jaira whoami --set <the name it has there>' and then 'jaira whoami --join' once: this computer then joins that mailbox. If it is somebody else, run 'jaira whoami --set <your name>'")

// line is the user's line of l, or nil, also where theirs is it only as ErrOtherLine says.
func (b *Box) line(l *people.List) *people.Person {
	if p := l.Find(b.meOn(l)); p != nil && b.holds(p) {
		return p
	}
	return nil
}

// holds says whether p, a line under a name of the user's, is one this computer has its
// mailbox on: it stands there itself, or nobody does yet.
func (b *Box) holds(p *people.Person) bool {
	if b.ID == nil || !p.HasID() && len(p.Keys) == 0 {
		return true
	}
	me := people.Me{ID: b.ID()}
	if m, err := loadMachine(b.Home); err == nil {
		me.Key = m.key().Word
	}
	return p.Has(me)
}

// decides says whether the user of this computer may switch the mailbox of p, and take keys
// off it: it holds p, and not by its key alone beside another computer's id. That line is
// about whoever put the id there, and the user has not said that it is them (people.Unsaid).
func (b *Box) decides(p *people.Person) bool {
	return b.holds(p) && (b.ID == nil || !p.HasID() || p.Has(people.Me{ID: b.ID()}))
}

// otherLine is ErrOtherLine where it holds on l.
func (b *Box) otherLine(l *people.List) error {
	if b.line(l) == nil && l.Find(b.meOn(l)) != nil {
		return ErrOtherLine
	}
	return nil
}

// undecided is otherLine, and ErrOtherLine too where the user has a line by their key alone
// and does not decide on it: what they write or switch there would be the other person's.
func (b *Box) undecided(l *people.List) error {
	if p := b.line(l); p != nil && !b.decides(p) {
		return ErrOtherLine
	}
	return b.otherLine(l)
}

// Mailbox is where the user stands on the list l.
func (b *Box) Mailbox(l *people.List) Mailbox {
	p := b.line(l)
	switch {
	case b.otherLine(l) != nil:
		return MailboxUnsure
	case HasMailbox(p):
		return MailboxOn
	case p != nil && p.MailboxOff():
		return MailboxOff
	case b.Wanted():
		return MailboxWanted
	}
	return NoMailbox
}

// Wanted says whether the user asked for a mailbox in this clone that is not there yet.
// It asks no git.
func (b *Box) Wanted() bool {
	raw, err := os.ReadFile(filepath.Join(b.Dir, MailboxFile))
	// Somebody else may use this clone too, and their yes is not this user's.
	return err == nil && slices.ContainsFunc(strings.Split(string(raw), "\n"), func(n string) bool { return slices.Contains(b.Me, n) })
}

func (b *Box) want() error {
	if err := os.MkdirAll(b.Dir, 0o755); err != nil {
		return err
	}
	return ticket.WriteAtomic(filepath.Join(b.Dir, MailboxFile), []byte(strings.Join(b.Me, "\n")+"\n"))
}

func (b *Box) unwant() error {
	if err := os.Remove(filepath.Join(b.Dir, MailboxFile)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// later says whether err means that what the user asked for can still be done with
// a later fetch. Without a git repository no fetch ever comes.
func later(err error) bool {
	return !errors.Is(err, gitref.ErrNoGitRepo) &&
		(errors.Is(err, gitref.ErrOffline) || errors.Is(err, gitref.ErrNoRepo) || errors.Is(err, people.ErrBusy))
}

// ErrStillWanted is why the mailbox the user asked for is not there yet. They are told,
// unless a later fetch settles it by itself.
var ErrStillWanted = errors.New("your mailbox could not be created yet")

// opening is by what right publishKey writes: the mailbox is on and one more computer
// joins it, the user asked for one before, or asks now. Only the last one switches on
// a mailbox that is off: what was asked before may be older than the off.
type opening int

const (
	joining opening = iota
	wantedBefore
	askedNow
)

func (o opening) may(p *people.Person) bool {
	switch o {
	case joining:
		return HasMailbox(p)
	case wantedBefore:
		return p == nil || !p.MailboxOff()
	}
	return true
}

// OpenMailbox creates the user's mailbox, or switches it on again: it puts this
// computer's key on the people list. Call it only when the person said so. Where the
// list cannot be written now, the answer is MailboxWanted and PublishKey does it with
// a later fetch. Switching on one that is off is done now or not at all.
func (b *Box) OpenMailbox() (Mailbox, error) {
	if b.me() == "" {
		return NoMailbox, errNobody
	}
	err := b.Repo.Usable()
	if err == nil {
		err = b.Repo.Fetch()
	}
	if err != nil && !later(err) {
		return NoMailbox, err
	}
	l, lerr := people.Load(b.Repo)
	if lerr != nil {
		return NoMailbox, lerr
	}
	if err == nil && b.Repo.HasRefs() {
		if _, err = b.publishKey(l, askedNow); err == nil {
			return MailboxOn, nil
		}
		if !later(err) {
			return b.Mailbox(l), err
		}
	}
	switch stands := b.Mailbox(l); stands {
	case MailboxOn:
		return stands, nil // this computer joins with the next fetch, asked or not
	case MailboxOff:
		return stands, err
	case MailboxUnsure:
		return stands, ErrOtherLine
	}
	return MailboxWanted, b.want()
}

// CloseMailbox switches the user's mailbox off, on every computer of theirs. The keys
// stay on the list: messages the person sent before are proven by them, and messages
// they got before can still be opened.
func (b *Box) CloseMailbox() error {
	if b.me() == "" {
		return errNobody
	}
	if err := b.unwant(); err != nil {
		return err
	}
	_, _, err := people.Update(b.Repo, func(l *people.List) (bool, error) {
		if err := b.undecided(l); err != nil {
			return false, err
		}
		return l.SetMailbox(b.meOn(l), false), nil
	})
	if err != nil && !errors.Is(err, ErrOtherLine) {
		if l, e := people.Load(b.Repo); e == nil && !HasMailbox(b.line(l)) {
			return nil // there was none to switch off
		}
	}
	return err
}

// PublishKey puts this computer's public key on the user's line of the people list,
// once, and reports whether it wrote. It does so only for somebody who has a mailbox
// already, on another computer, or asked for one that could not be created then. A
// clone with no jaira ref at all is left alone: nothing of that board has left the
// machine yet.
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
	switch {
	case HasMailbox(b.line(l)):
		return b.publishKey(l, joining)
	case b.Wanted():
		wrote, err := b.publishKey(l, wantedBefore)
		if err != nil {
			err = fmt.Errorf("%w: %w", ErrStillWanted, err)
		}
		return wrote, err
	}
	return false, nil
}

// publishKey is PublishKey for the list l, by the right of how.
func (b *Box) publishKey(l *people.List, how opening) (bool, error) {
	me := b.meOn(l)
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
	if p := l.Find(me); p == nil || !slices.Contains(p.Keys, word) || how == askedNow && p.MailboxOff() {
		if l, wrote, err = people.Update(b.Repo, func(l *people.List) (bool, error) {
			linked := false
			if how != joining && b.Link != nil {
				var err error
				if linked, err = b.Link(l); err != nil {
					return false, err
				}
			}
			me = b.meOn(l) // this list is newer, and linked now
			if err := b.otherLine(l); err != nil {
				return false, err
			}
			if !how.may(l.Find(me)) {
				return false, nil // switched off meanwhile
			}
			if p := l.Find(me); p != nil && p.MailboxOff() && !b.decides(p) {
				return false, ErrOtherLine
			}
			added, err := l.AddKey(me, word)
			on := l.SetMailbox(me, true)
			return linked || added || on, err
		}); err != nil {
			return false, err
		}
	}
	// Done, or taken back by an off since: either way nothing is waiting.
	if err := b.unwant(); err != nil {
		return wrote, err
	}
	return wrote, b.withKnown(func(k *known) error {
		if p := l.Find(me); p != nil && slices.Contains(p.Keys, word) && b.owned(l, k, p) {
			k.accept(standing(l, p), m.key())
		}
		return nil
	})
}
