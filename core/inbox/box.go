package inbox

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/people"
)

// Repo is what messages travel in. *gitref.Repo implements it.
type Repo interface {
	people.Repo
	ReadInbox(to, from string) ([]byte, string, error)
	WriteInbox(to, from string, content []byte, lease string) (string, error)
	ListInboxPairs() ([]string, error)
	InboxTips(to ...string) (string, error)
	HasRefs() bool
	Board() string
	Rev(rev string) string
	PeopleSince(since string) (now string, files [][]byte, isKnown bool, err error)
}

// Box is one person's messages in one clone. The command line, the board and a
// fetch all go through it, so no path writes or reads a ref unencrypted.
type Box struct {
	Repo Repo
	// Home is jaira's per-user directory: this computer's key and its copy of
	// the messages.
	Home string
	// Dir is the repository's state directory: the inbox and the keys seen.
	Dir string
	// Me is every name this user is known by, the jaira name first.
	Me []string
	// Names is Me as the given list has it, which may be newer than Me; nil, or an
	// answer of nil, is Me.
	Names func(*people.List) []string
	// Link puts the user's id on their line of the list before the line gets its first
	// key: a line without one is not known as theirs again. It refuses a name that is
	// somebody else's. nil links nothing.
	Link func(*people.List) (bool, error)
	// ID is the user id of this computer, which says what line is the user's. nil takes
	// every line one of Names finds for theirs.
	ID func() string
	// Held says which names this computer holds for the user itself, without the
	// people list; nil is Me. Only a line called one of them is their own.
	Held func() []string
	// Agent says that JAIRA_USER names who acts, not the person at this computer.
	Agent bool
	// Now is the clock; nil is time.Now.
	Now func() time.Time
}

func (b *Box) now() time.Time {
	if b.Now != nil {
		return b.Now()
	}
	return time.Now()
}

var errNobody = errors.New("nobody to write as: set git's user.name first")

// me is the name this user writes under, "" when nothing says who that is.
func (b *Box) me() string { return first(b.Me) }

// meOn is me on the list l.
func (b *Box) meOn(l *people.List) string { return first(b.namesOn(l)) }

// namesOn is Me on the list l.
func (b *Box) namesOn(l *people.List) []string {
	if b.Names != nil {
		if names := b.Names(l); names != nil {
			return names
		}
	}
	return b.Me
}

func first(names []string) string {
	if len(names) == 0 || names[0] == identity.Unknown {
		return ""
	}
	return names[0]
}

// sendAttempts bounds how often a send is redone after losing a race.
const sendAttempts = 4

var (
	// ErrBusy means the send lost every round to somebody else's. Nothing of it
	// arrived.
	ErrBusy = errors.New("the inbox kept changing on the remote while this message was sent")
	// ErrNoKey means the recipient has no mailbox: with no key of theirs nobody
	// could read the message but its sender.
	ErrNoKey = errors.New("has no mailbox on this board yet")
	// ErrMailboxOff means the recipient switched their mailbox off.
	ErrMailboxOff = errors.New("has switched their mailbox off")
	// ErrUnconfirmed means every key of the recipient is one nobody confirmed.
	ErrUnconfirmed = errors.New("has only keys you have not confirmed")
	// ErrFull means too many messages wait in the recipient's inbox.
	ErrFull = errors.New("too many messages are waiting")
)

// Sent is what a send did.
type Sent struct {
	Key string
	// Published says this computer's key joined the user's mailbox on the way.
	Published bool
	// Unconfirmed are the fingerprints of recipient keys the message was not
	// encrypted to.
	Unconfirmed []string
	// NoCopy, when not empty, tells the sender why their other computers cannot read
	// the message.
	NoCopy string
}

// Send encrypts m to every confirmed computer of the recipient and of the
// sender, signs it and puts it on the inbox ref. From is the user's own name. It
// needs the remote: a message that could not be pushed is kept nowhere.
func (b *Box) Send(m Mail) (Sent, error) { return b.send(m, nil) }

// send is Send; with only, of the recipient's computers that one alone can read it.
func (b *Box) send(m Mail, only *Key) (Sent, error) {
	var done Sent
	if b.me() == "" {
		return done, errNobody
	}
	m.From, m.At = b.me(), b.now().UTC()
	m.Remote, m.Typed = boardMark(b.Repo.Board()), TypedHere && m.Re == ""
	if err := m.check(); err != nil {
		return done, err
	}
	if looksSecret(m.Text) || looksSecret(m.About) {
		return done, ErrSecret
	}
	if err := b.Repo.Usable(); err != nil {
		return done, err
	}
	to := Slug(m.To)
	var lost error
	moved, last := false, ""
	for i := range sendAttempts {
		if err := b.Repo.Fetch(); err != nil {
			return done, err
		}
		l, err := people.Load(b.Repo)
		if err != nil {
			return done, err
		}
		// Before the key goes on the list: not for a message nobody can read.
		if _, _, err := b.reach(l, m.To, &done); err != nil {
			return done, err
		}
		if err := b.undecided(l); err != nil {
			return done, err
		}
		how := joining
		if stands := b.Mailbox(l); stands == MailboxWanted {
			how = wantedBefore
		} else if stands != MailboxOn {
			return done, ErrNoMailbox
		}
		wrote, err := b.publishKey(l, how)
		done.Published = done.Published || wrote
		if err != nil {
			return done, err
		}
		// Publishing may have fetched: all the message says and who can read it comes
		// from this one list, the newest.
		if l, err = people.Load(b.Repo); err != nil {
			return done, err
		}
		if err := b.undecided(l); err != nil {
			return done, err // the line has become somebody else's just now
		}
		if b.Mailbox(l) != MailboxOn {
			return done, ErrNoMailbox // switched off on another computer just now
		}
		r, theirs, err := b.reach(l, m.To, &done)
		if err != nil {
			return done, err
		}
		if only != nil {
			if !slices.ContainsFunc(theirs, func(k Key) bool { return k.Word == only.Word }) {
				return done, fmt.Errorf("%s %w", m.To, ErrNoKey)
			}
			theirs = []Key{*only}
		}
		done.NoCopy = ""
		if r.apart {
			done.NoCopy = b.unheldText(r.unheld)
		}
		m.From = b.meOn(l)
		from := Slug(m.From)
		me, err := loadMachine(b.Home)
		if err != nil {
			return done, err
		}
		line, e, err := me.seal(m, append(append([]Key{me.key()}, theirs...), r.mine...))
		if err != nil {
			return done, err
		}
		if len(line) > maxLine {
			return done, fmt.Errorf("%w: too long once encrypted for %d computers", ErrBadMail, len(theirs)+len(r.mine))
		}
		content, lease, err := b.Repo.ReadInbox(to, from)
		if err != nil && !errors.Is(err, gitref.ErrNoRef) {
			if lease = b.tip(to, from); lease == "" {
				return done, err
			}
			content = nil // a ref with no messages file is written anew
		}
		ages, err := b.ages()
		if err != nil {
			return done, err
		}
		lines := staying(content, func(line []byte) bool { return ages.Of[lineKey(line, to, from)] > unreadFor })
		if len(lines) >= MaxWaiting {
			return done, fmt.Errorf("%w in the inbox of %s (%d); they go once they are acknowledged, or after 28 days", ErrFull, m.To, len(lines))
		}
		done.Key = e.key(to, from)
		moved, last = moved || i > 0 && lease != last, lease
		commit, err := b.Repo.WriteInbox(to, from, joinLines(append(lines, line)), lease)
		// A commit with the error means the push landed and only the local copy
		// of the ref failed to move: the message is on the remote.
		if err == nil || commit != "" {
			// A copy that cannot be written now is not a failed send: the next
			// fetch reads the message off the ref, which is encrypted to this
			// computer too, and keeps it then.
			_ = keep(b.Home, Stored{Key: done.Key, Board: b.Repo.Board(), Out: true, Mail: &m})
			return done, nil
		}
		if !errors.Is(err, gitref.ErrRaceLost) {
			return done, err
		}
		lost = err
	}
	if !moved {
		return done, gitref.Refused(lost)
	}
	return done, fmt.Errorf("%w — run it again", ErrBusy)
}

// reach is the roster of l and the keys of to a message can be encrypted to, or why
// there are none. It notes in done which keys of theirs nobody confirmed.
func (b *Box) reach(l *people.List, to string, done *Sent) (*roster, []Key, error) {
	r, err := b.roster(l)
	if err != nil {
		return nil, nil, err
	}
	if p := l.Find(to); p != nil && p.MailboxOff() {
		return nil, nil, fmt.Errorf("%s %w", to, ErrMailboxOff)
	}
	theirs, fresh := r.keys(to)
	done.Unconfirmed = nil
	for _, k := range fresh {
		done.Unconfirmed = append(done.Unconfirmed, k.Fingerprint())
	}
	switch {
	case len(theirs) > 0:
		return r, theirs, nil
	case len(fresh) > 0:
		return nil, nil, fmt.Errorf("%s %w", to, ErrUnconfirmed)
	}
	return nil, nil, fmt.Errorf("%s %w", to, ErrNoKey)
}

// tip is the commit an inbox ref is at, whatever it carries.
func (b *Box) tip(to, from string) string { return b.Repo.Rev(gitref.InboxRefName(to, from)) }

func splitLines(content []byte) [][]byte {
	var out [][]byte
	for _, l := range bytes.Split(content, []byte("\n")) {
		if len(bytes.TrimSpace(l)) > 0 {
			out = append(out, l)
		}
	}
	return out
}

func joinLines(lines [][]byte) []byte {
	var b bytes.Buffer
	for _, l := range lines {
		b.Write(l)
		b.WriteByte('\n')
	}
	return b.Bytes()
}

// staying is the lines of an inbox that are not over.
func staying(content []byte, over func(line []byte) bool) [][]byte {
	return slices.DeleteFunc(splitLines(content), over)
}

// maxRead bounds how many lines of one inbox ref a fetch looks at. A ref jaira
// wrote has at most MaxWaiting.
const maxRead = 4 * MaxWaiting

// pairRef is one inbox ref this user is a side of, as a fetch read it.
type pairRef struct {
	to, from string
	out      bool
	self     bool // both sides are this user
	content  []byte
	lease    string
	err      error
}

// slugs are the inboxes of this user, under every name l gives them.
func (b *Box) slugs(l *people.List) map[string]bool {
	mine := map[string]bool{}
	for _, me := range b.namesOn(l) {
		for _, n := range append(l.Names(me), me) {
			mine[Slug(n)] = true
		}
	}
	return mine
}

// pairs reads the inbox refs of this user, under every name l gives them: they may
// have been renamed since Me was read.
func (b *Box) pairs(l *people.List) ([]pairRef, error) {
	mine := b.slugs(l)
	names, err := b.Repo.ListInboxPairs()
	if err != nil {
		return nil, err
	}
	var out []pairRef
	for _, p := range names {
		to, from, ok := strings.Cut(p, "/")
		if !ok || from == "" || !mine[to] && !mine[from] {
			continue
		}
		pr := pairRef{to: to, from: from, out: !mine[to], self: mine[to] && mine[from]}
		pr.content, pr.lease, pr.err = b.Repo.ReadInbox(to, from)
		if errors.Is(pr.err, gitref.ErrNoRef) {
			continue
		}
		out = append(out, pr)
	}
	return out, nil
}

// Received is what a fetch found in the inbox refs of this user.
type Received struct {
	// Entries are what the inbox should hold. Recording one twice is harmless.
	Entries []Entry
	pairs   []pairRef
	// rows is, for the key of a line that is not sealed, the key its entry has
	// while this line is the newest the entry counts.
	rows map[string]string
	// settled are the nameOf of every message that could be opened, and of every
	// one deleted from the copy.
	settled map[string]bool
	// deleted are the keys of the messages deleted from the copy, in this clone or
	// in another one on this computer.
	deleted map[string]bool
}

// Receive opens every message to and from this user that the clone's refs hold,
// keeps a copy of each, and says what belongs in the inbox. It fetches nothing.
// What does not prove who wrote it is reported without its content.
func (b *Box) Receive() (*Received, error) {
	l, err := people.Load(b.Repo)
	if err != nil {
		return nil, err
	}
	r, err := b.roster(l)
	if err != nil {
		return nil, err
	}
	got := &Received{rows: map[string]string{}, settled: map[string]bool{}}
	for i := range l.People {
		name := l.People[i].Name
		for _, k := range r.fresh[lower(name)] {
			who := Written(name)
			if a := slices.Clone(l.People[i].Aliases); len(a) > 0 {
				for i := range a {
					a[i] = Written(a[i])
				}
				who += " (also " + strings.Join(a, ", ") + ")"
			}
			got.Entries = append(got.Entries, Entry{Key: newKeyEntry(name, k), Kind: NewKey, From: name, At: b.now().UTC(), Text: newKeyText(name, who, k, r.owned[lower(name)])})
		}
	}
	if r.unheld != nil && !b.Agent {
		name := r.unheld.Name
		got.Entries = append(got.Entries, Entry{Key: "ownline:" + lower(name), Kind: OwnLine, At: b.now().UTC(), Text: b.unheldText(r.unheld)})
	}
	have, _, err := readArchive(b.Home)
	if err != nil {
		return nil, err
	}
	got.deleted = deletedKeys(have)
	for key := range got.deleted {
		got.settled[nameOf(key)] = true
	}
	if got.pairs, err = b.pairs(l); err != nil || len(got.pairs) == 0 {
		return got, err
	}
	me, err := loadMachine(b.Home)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	st, err := Load(b.Dir)
	if err != nil {
		return nil, err
	}
	kept := map[storedID]bool{}
	unproven := 0
	for _, s := range have {
		kept[s.id()] = true
		if s.Unproven {
			unproven += s.size()
		}
	}
	board := b.Repo.Board()
	var add []Stored
	for _, p := range got.pairs {
		sender := NameOf(l, p.from)
		if p.err != nil {
			if !p.out {
				got.Entries = append(got.Entries, badEntry(Forged, "ref", p, sender, "this inbox ref holds no messages file", []string{b.tip(p.to, p.from)}))
			}
			continue
		}
		var good, fresh []Key
		writer, hint := BySlug(l, p.from), ""
		if writer != nil {
			good, fresh = r.keys(writer.Name)
		} else {
			hint = " The people list has nobody for this inbox, or two people whose names lead to it: see jaira people."
		}
		// plain are messages in plain text, junk are lines that are no message or
		// one this computer keeps no copy of.
		var forged, plain, junk, closed []string
		about := map[string]string{}     // plain message -> its ticket
		waiting := map[string][]string{} // unconfirmed key -> its messages
		lines := splitLines(p.content)
		if len(lines) > maxRead {
			lines = lines[len(lines)-maxRead:]
		}
		for _, line := range lines {
			e, ok := parseEnvelope(line)
			if !ok {
				key := lineKey(line, p.to, p.from)
				if p.out {
					continue
				}
				if got.deleted[key] {
					got.rows[key] = badKey(Plain, "old", p, key)
					continue
				}
				m, ok := parsePlain(line)
				if ok && !kept[storedID{board, key, false}] {
					m.From, m.To = sender, b.me()
					s := Stored{Key: key, Board: board, Unproven: true, Mail: &m}
					if ok = unproven+s.size() <= maxUnproven; ok {
						unproven += s.size()
						kept[s.id()] = true
						add = append(add, s)
					}
				}
				if !ok {
					junk = append(junk, key)
					got.rows[key] = badKey(Forged, "plain", p, key)
					continue
				}
				plain = append(plain, key)
				got.rows[key] = badKey(Plain, "old", p, key)
				about[key] = m.About
				continue
			}
			key := e.key(p.to, p.from)
			if got.deleted[key] {
				continue
			}
			if kept[storedID{board, key, p.out || p.self}] && (p.out || b.now().Sub(e.at()) > unreadFor) {
				continue // stored already; an old one coming back is no news
			}
			m, signer, err := me.open(e, p.to, p.from, good, fresh)
			switch {
			case err != nil:
			case l.Find(m.From) != writer:
				err = errForged // signed by somebody whose name only has the same slug
			default:
				m.From = writer.Name // whose key it is, whatever other name they wrote
			}
			switch {
			case err == nil:
				got.settled[nameOf(key)] = true
				add = append(add, Stored{Key: key, Board: board, Out: p.out || p.self, Mail: &m})
				if !p.out {
					got.Entries = append(got.Entries, Entry{Key: key, Kind: Message, ID: m.Ticket, From: m.From, At: m.At,
						Text: m.Text, Ask: m.Ask, About: m.About, Lang: m.Lang})
				}
			case errors.Is(err, errFresh):
				waiting[signer.Fingerprint()] = append(waiting[signer.Fingerprint()], key)
			case errors.Is(err, errNotForMe):
				closed = append(closed, key)
			default:
				forged = append(forged, key)
			}
		}
		if p.out {
			continue // the other side is told; this user wrote nothing here
		}
		read := got.acked(p, st.Acked)
		seen := func(key string) bool { _, ok := read[key]; return ok }
		plain, junk = slices.DeleteFunc(plain, seen), slices.DeleteFunc(junk, seen)
		if n := len(forged); n > 0 {
			got.Entries = append(got.Entries, badEntry(Forged, "signature", p, sender,
				fmt.Sprintf("%s in this inbox %s not signed by %s, or changed on the way. The text is not shown. Do not answer; ask %s another way.%s",
					count(n, "message"), isAre(n), sender, sender, hint), forged))
		}
		if n := len(plain); n > 0 {
			var tickets []string
			for _, key := range plain {
				if a := about[key]; a != "" && !slices.Contains(tickets, a) {
					tickets = append(tickets, a)
				}
			}
			which := ""
			if len(tickets) > 0 {
				which = " about " + strings.Join(tickets[:min(len(tickets), 5)], ", ")
				if len(tickets) > 5 {
					which += " and others"
				}
			}
			got.Entries = append(got.Entries, badEntry(Plain, "old", p, sender,
				fmt.Sprintf("%s in the inbox from %s%s came in plain text and unsigned, as jaira 0.7.2 and 0.7.3 write them: anyone with this repository can read them and could have written them. "+
					"To read: jaira messages --with %s. Do not act on them before %s confirms them another way, and ask %s to update jaira.",
					count(n, "message"), sender, which, quote(sender), sender, sender), plain))
		}
		if n := len(junk); n > 0 {
			got.Entries = append(got.Entries, badEntry(Forged, "plain", p, sender,
				fmt.Sprintf("%s in the inbox from %s %s no signed message, and %s not kept on this computer: not a message at all, too long, or this computer holds too many unproven ones already. "+
					"The text is not shown. Do not answer. To look before it leaves the remote: git show %s",
					count(n, "line"), sender, isAre(n), isAre(n), quote(gitref.InboxRefName(p.to, p.from)+":"+gitref.InboxFile)), junk))
		}
		if n := len(closed); n > 0 {
			got.Entries = append(got.Entries, badEntry(Unopened, "closed", p, sender,
				fmt.Sprintf("%s cannot be opened on this computer: sent before its key was known to %s. Another computer of yours may have them.",
					count(n, "message"), sender), closed))
		}
		fps := make([]string, 0, len(waiting))
		for fp := range waiting {
			fps = append(fps, fp)
		}
		sort.Strings(fps)
		for _, fp := range fps {
			got.Entries = append(got.Entries, badEntry(Unopened, fp, p, sender,
				fmt.Sprintf("%s signed with key %s, which you have not confirmed. Ask %s whether it is theirs, then run: %s",
					count(len(waiting[fp]), "message"), fp, sender, TrustCommand(sender, fp)), waiting[fp]))
		}
	}
	return got, keep(b.Home, add...)
}

func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func isAre(n int) string {
	if n == 1 {
		return "is"
	}
	return "are"
}

// badEntry is one entry for all the messages of an inbox with the same fault, so
// a ref full of rubbish is one row. The newest of keys names it, so it comes back
// for another message, and also when the newest leaves the ref before the others.
func badEntry(kind Kind, fault string, p pairRef, sender, text string, keys []string) Entry {
	return Entry{Key: badKey(kind, fault, p, keys[len(keys)-1]), Kind: kind, From: sender, At: time.Now().UTC(), Text: text}
}

// badKey is the key of the badEntry whose newest message is key.
func badKey(kind Kind, fault string, p pairRef, key string) string {
	return fmt.Sprintf("%s:%s/%s:%s:%s", kind, p.to, p.from, fault, nameOf(key))
}

// faultOf is the key of a badEntry without the message that names it.
func faultOf(key string) string { return key[:strings.LastIndex(key, ":")+1] }

// nameOf is the short form of a message's key that ends the key of a badEntry.
func nameOf(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:6])
}

// TrustCommand is the command that confirms a key, ready to paste. The name comes
// from a list others can edit, so it is quoted: a shell must take it as a name,
// whatever it holds.
func TrustCommand(name, fingerprint string) string {
	return "jaira people trust -- " + quote(name) + " " + fingerprint
}

// TrustOwnCommand is TrustCommand for the key of another computer of the user.
func TrustOwnCommand(name, fingerprint string) string {
	return "jaira people trust --own -- " + quote(name) + " " + fingerprint
}

func quote(name string) string { return "'" + strings.ReplaceAll(Clean(name), "'", `'\''`) + "'" }

// KeyPublished is what a person is told when a fetch put this computer's key on
// the people list: their mailbox is one of another computer, or was asked for before.
const KeyPublished = "this computer's message key is on the people list now, so others can write to you ('jaira msg')"

func newKeyText(name, who string, k Key, mine bool) string {
	run := TrustCommand(name, k.Fingerprint())
	if mine {
		run = TrustOwnCommand(name, k.Fingerprint())
		return fmt.Sprintf("a key %s that is not this computer's stands under your own name. If it is another computer of yours, run here: %s. If not, somebody else put it there: do not confirm it. Until then nothing is encrypted to it.", k.Fingerprint(), run)
	}
	if hidden(name) {
		who += ", a name with characters that do not show and that may be made to look like somebody else's,"
	}
	return fmt.Sprintf("%s has a new key %s. Ask them another way whether it is theirs, then run: %s. Until then nothing is encrypted to it.", who, k.Fingerprint(), run)
}

// over says whether an earlier entry about messages no longer holds: the key is
// confirmed, the message can be opened or was deleted here, or a newer entry counts it too. A
// message in plain text and a forgery stay reported when their line is taken off
// the ref again, unless a forgery turns out to be the sender's after all: their
// key was off the list.
func (got *Received) over(e Entry) bool {
	if got.deleted[e.Key] {
		return true
	}
	if !AboutMessages(e.Kind) || e.Kind == FirstKey || e.Kind == RefusedCommand {
		return false // these are said once and stay until they are acknowledged
	}
	if got.settled[strings.TrimPrefix(e.Key, faultOf(e.Key))] {
		return true
	}
	newer := false
	for _, now := range got.Entries {
		if now.Key == e.Key {
			return false
		}
		newer = newer || faultOf(now.Key) == faultOf(e.Key)
	}
	return newer || e.Kind != Forged && e.Kind != Plain
}

// Settle takes the entries that are over out of the inbox. They are not
// acknowledged: the same thing happening again is news again.
func (b *Box) Settle(got *Received) error {
	st, err := Load(b.Dir)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(st.Entries, got.over) {
		return nil
	}
	return drop(b.Dir, got.over)
}

// Sweep takes off the refs what no longer belongs there: messages acknowledged
// more than seven days ago, and any that have been there for 28 days. Call it
// after the entries of got are recorded. It is housekeeping: a write that fails
// is tried again on the next fetch, by either side.
func (b *Box) Sweep(got *Received) error {
	st, err := Load(b.Dir)
	if err != nil {
		return err
	}
	ages, err := b.grow(got)
	if err != nil {
		return err
	}
	var errs []error
	for _, p := range got.pairs {
		if p.err != nil {
			continue
		}
		acked := got.acked(p, st.Acked)
		stay := staying(p.content, func(line []byte) bool {
			key := lineKey(line, p.to, p.from)
			at, read := acked[key]
			return ages.Of[key] > unreadFor || read && !p.out && b.now().Sub(at) > readFor
		})
		if len(stay) == len(splitLines(p.content)) {
			continue
		}
		if _, err := b.Repo.WriteInbox(p.to, p.from, joinLines(stay), p.lease); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// acked is when each line of p was acknowledged: by its own key, or with the one
// entry that stands for all lines of its fault up to the newest it counted.
func (got *Received) acked(p pairRef, keys map[string]time.Time) map[string]time.Time {
	out, rows := map[string]time.Time{}, map[string]time.Time{}
	for _, line := range slices.Backward(splitLines(p.content)) {
		key := lineKey(line, p.to, p.from)
		at, ok := keys[key]
		if row := got.rows[key]; row != "" {
			if seen, acked := keys[row]; acked {
				rows[faultOf(row)] = seen
			}
			if !ok {
				at, ok = rows[faultOf(row)]
			}
		}
		if ok {
			out[key] = at
		}
	}
	return out
}
