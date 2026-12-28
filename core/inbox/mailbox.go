package inbox

import (
	"errors"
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
)

// MailboxUse is what a mailbox is good for, for the places that offer one.
const MailboxUse = "A mailbox lets the people on this board write to you, and you to them.\n" +
	"It is worth it when several people work here, or you do from several computers."

// MailboxLater is said while the mailbox is asked for and not there yet.
const MailboxLater = "Your mailbox is created with the first fetch that can: this board needs a remote that is reachable, and a ticket that was sent there."

// MailboxFile remembers, in the repository's state directory, that the user of the
// name in it asked for a mailbox which could not be put on the people list yet.
const MailboxFile = "mailbox-wanted"

// ErrNoMailbox means the user has no mailbox of their own, so nobody could check
// that a message is theirs, or answer it.
var ErrNoMailbox = errors.New("you have no mailbox on this board, or it is off: 'jaira mailbox on' creates one")

// HasMailbox says whether p can be written to: there is a key on their line, and
// they did not switch their mailbox off.
func HasMailbox(p *people.Person) bool {
	return p != nil && !p.MailboxOff() && slices.ContainsFunc(p.Keys, func(w string) bool { _, ok := parseKey(w); return ok })
}

// Mailbox is where the user stands on the list l.
func (b *Box) Mailbox(l *people.List) Mailbox {
	p := l.Find(b.me())
	switch {
	case HasMailbox(p):
		return MailboxOn
	case b.wanted():
		return MailboxWanted
	case p != nil && p.MailboxOff():
		return MailboxOff
	}
	return NoMailbox
}

func (b *Box) wanted() bool {
	raw, err := os.ReadFile(filepath.Join(b.Dir, MailboxFile))
	// Somebody else may use this clone too, and their yes is not this user's.
	return err == nil && slices.Contains(b.Me, strings.TrimSpace(string(raw)))
}

func (b *Box) want() error {
	if err := os.MkdirAll(b.Dir, 0o755); err != nil {
		return err
	}
	return ticket.WriteAtomic(filepath.Join(b.Dir, MailboxFile), []byte(b.me()+"\n"))
}

func (b *Box) unwant() error {
	if err := os.Remove(filepath.Join(b.Dir, MailboxFile)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// later says whether err means that what the user asked for can still be done with
// a later fetch.
func later(err error) bool {
	return errors.Is(err, gitref.ErrOffline) || errors.Is(err, gitref.ErrNoRepo) || errors.Is(err, people.ErrBusy)
}

// OpenMailbox creates the user's mailbox, or switches it on again: it puts this
// computer's key on the people list. Call it only when the person said so. Where the
// list cannot be written now, the answer is MailboxWanted and PublishKey does it with
// a later fetch.
func (b *Box) OpenMailbox() (Mailbox, error) {
	if b.me() == "" {
		return NoMailbox, errNobody
	}
	if err := b.Repo.Usable(); err != nil && !later(err) {
		return NoMailbox, err
	}
	if err := b.want(); err != nil {
		return NoMailbox, err
	}
	err := b.Repo.Fetch()
	if err == nil {
		_, err = b.PublishKey()
	}
	if err != nil && !later(err) {
		return NoMailbox, errors.Join(err, b.unwant())
	}
	l, err := people.Load(b.Repo)
	if err != nil {
		return NoMailbox, err
	}
	return b.Mailbox(l), nil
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
	_, _, err := people.Update(b.Repo, func(l *people.List) (bool, error) { return l.SetMailbox(b.me(), false), nil })
	if err != nil {
		if l, e := people.Load(b.Repo); e == nil && !HasMailbox(l.Find(b.me())) {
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
	open := b.wanted()
	if !open && !HasMailbox(l.Find(b.me())) {
		return false, nil
	}
	wrote, err := b.publishKey(l, open)
	if open && err != nil && !later(err) {
		err = errors.Join(err, b.unwant()) // no later fetch does it either
	}
	return wrote, err
}

// publishKey is PublishKey for the list l. open says the person asked for the
// mailbox; without it the key only joins the ones of a mailbox that is on.
func (b *Box) publishKey(l *people.List, open bool) (bool, error) {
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
	if p := l.Find(me); p == nil || !slices.Contains(p.Keys, word) || open && p.MailboxOff() {
		if l, wrote, err = people.Update(b.Repo, func(l *people.List) (bool, error) {
			if !open && !HasMailbox(l.Find(me)) {
				return false, nil // switched off meanwhile
			}
			added, err := l.AddKey(me, word)
			return open && l.SetMailbox(me, true) || added, err
		}); err != nil {
			return false, err
		}
	}
	if open {
		if err := b.unwant(); err != nil {
			return wrote, err
		}
	}
	return wrote, b.withKnown(func(k *known) error {
		if p := l.Find(me); p != nil && slices.Contains(p.Keys, word) {
			k.accept(standing(l, p), m.key())
		}
		return nil
	})
}
