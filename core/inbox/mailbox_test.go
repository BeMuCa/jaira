package inbox

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/people"
)

func openMailbox(t *testing.T, x *Box) {
	t.Helper()
	if got, err := x.OpenMailbox(); got != MailboxOn || err != nil {
		t.Fatalf("open the mailbox: %v, %v", got, err)
	}
}

// autoPublish is what the board and jaira inbox do after each fetch, asking nobody.
func autoPublish(t *testing.T, x *Box) bool {
	t.Helper()
	fetch(t, x)
	did, err := x.PublishKey()
	if err != nil {
		t.Fatal(err)
	}
	return did
}

func stands(t *testing.T, x *Box) Mailbox {
	t.Helper()
	fetch(t, x)
	l, err := people.Load(x.Repo)
	if err != nil {
		t.Fatal(err)
	}
	return x.Mailbox(l)
}

// Nobody gets a mailbox unasked: neither by a fetch nor by a send. Without one
// nothing is sent to them or by them, and once they have one it works both ways.
func TestAMailboxIsMadeByItsPersonOnly(t *testing.T) {
	b, ada, _ := memPair(t)
	zed := b.computer("zed", "zed")
	if autoPublish(t, zed) || stands(t, zed) != NoMailbox {
		t.Fatal("a fetch made a mailbox")
	}
	if _, err := zed.Send(mailTo("grace", "hello")); !errors.Is(err, ErrNoMailbox) {
		t.Errorf("a send without a mailbox: %v", err)
	}
	if _, err := ada.Send(mailTo("zed", "hello")); !errors.Is(err, ErrNoKey) {
		t.Errorf("a send to nobody's mailbox: %v", err)
	}
	if l, _ := people.Load(ada.Repo); l.Find("zed") != nil {
		t.Errorf("zed is on the people list: %+v", l.Find("zed"))
	}
	openMailbox(t, zed)
	openMailbox(t, zed) // a second yes changes nothing
	send(t, ada, "zed", "hello")
	if got := texts(receive(t, zed), Message); !slices.Equal(got, []string{"hello"}) {
		t.Errorf("zed got %q", got)
	}
	send(t, zed, "ada", "hi")
	if got := texts(receive(t, ada), Message); !slices.Equal(got, []string{"hi"}) {
		t.Errorf("ada got %q", got)
	}
}

// A mailbox that was switched off gets nothing new, on no computer of the person,
// and no fetch switches it on. What was sent before, by them and to them, is read as
// if nothing had happened, and switching it on again needs no confirmation.
func TestAMailboxSwitchedOffLosesNoMessage(t *testing.T) {
	b, ada, grace := memPair(t)
	laptop := b.computer("laptop", "grace")
	send(t, ada, "grace", "before")
	send(t, grace, "ada", "mine, not fetched yet")
	if err := grace.CloseMailbox(); err != nil {
		t.Fatal(err)
	}
	for _, x := range []*Box{grace, laptop} {
		if autoPublish(t, x) || stands(t, x) != MailboxOff {
			t.Errorf("the mailbox is %s on %s", stands(t, x), x.Home)
		}
	}
	if _, err := ada.Send(mailTo("grace", "while off")); !errors.Is(err, ErrMailboxOff) {
		t.Errorf("a send to a mailbox that is off: %v", err)
	}
	if _, err := grace.Send(mailTo("ada", "while off")); !errors.Is(err, ErrNoMailbox) {
		t.Errorf("a send from a mailbox that is off: %v", err)
	}
	if got := receive(t, ada); len(got) != 1 || got[0].Kind != Message || got[0].Text != "mine, not fetched yet" {
		t.Errorf("ada got %+v, want grace's message as proven", got)
	}
	if got := texts(receive(t, grace), Message); !slices.Equal(got, []string{"before"}) {
		t.Errorf("grace got %q", got)
	}
	openMailbox(t, grace)
	send(t, ada, "grace", "after")
	if got := texts(receive(t, grace), Message); !slices.Equal(got, []string{"before", "after"}) {
		t.Errorf("grace got %q", got)
	}
}

// Another computer of somebody who has a mailbox joins it unasked, and says so.
func TestAnotherComputerJoinsTheMailbox(t *testing.T) {
	b, ada, grace := memPair(t)
	laptop := b.computer("laptop", "grace")
	if stands(t, laptop) != MailboxOn || !autoPublish(t, laptop) || autoPublish(t, laptop) {
		t.Fatal("the laptop did not join once")
	}
	keys, err := laptop.Keys("grace")
	if err != nil || len(keys) != 2 {
		t.Fatalf("grace's keys: %+v, %v", keys, err)
	}
	var news []Entry
	for _, e := range receive(t, grace) {
		if e.Kind == NewKey {
			news = append(news, e)
		}
	}
	if len(news) != 1 {
		t.Errorf("the first computer is told %+v, want the one key to confirm", news)
	}
	send(t, ada, "grace", "hello")
	if got := texts(receive(t, grace), Message); !slices.Equal(got, []string{"hello"}) {
		t.Errorf("the first computer got %q", got)
	}
}

// A yes that cannot be carried out waits for the fetch that can, and is the yes of
// the person who gave it. Switching the mailbox off takes it back.
func TestAMailboxIsMadeOnceTheBoardIsShared(t *testing.T) {
	b := newMemBoard(t)
	zed, ada := b.computer("zed", "zed"), b.computer("ada", "ada")
	for range 2 {
		if got, err := zed.OpenMailbox(); got != MailboxWanted || err != nil {
			t.Fatalf("on a board nothing of which was sent: %v, %v", got, err)
		}
		if b.hub.writes != 0 {
			t.Fatal("something of a private board was sent")
		}
	}
	publish(t, ada)
	other := *zed
	other.Me = []string{"bob"}
	if autoPublish(t, &other) || stands(t, &other) != NoMailbox {
		t.Error("zed's yes made a mailbox for bob")
	}
	if !autoPublish(t, zed) || stands(t, zed) != MailboxOn || zed.Wanted() {
		t.Errorf("after the first fetch of a shared board the mailbox is %s", stands(t, zed))
	}

	bob := b.computer("bob", "bob")
	if err := bob.want(); err != nil {
		t.Fatal(err)
	}
	if err := bob.CloseMailbox(); err != nil || autoPublish(t, bob) || stands(t, bob) != NoMailbox {
		t.Errorf("bob took the yes back: %v, %s", err, stands(t, bob))
	}
}

// With the remote away the yes waits, and switching off says that nothing happened.
func TestAMailboxOffline(t *testing.T) {
	_, ada, _ := pair(t)
	repo := repoOf(ada)
	if err := repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	cut := gitref.Repo{Dir: repo.Dir, Remote: "nowhere", AuthorName: "ada", AuthorEmail: "ada@example.test"}
	off := *ada
	off.Repo = &cut
	if err := off.CloseMailbox(); err == nil {
		t.Error("switched off without a remote")
	}
	zed := off
	zed.Me, zed.Dir, zed.Home = []string{"zed"}, t.TempDir(), t.TempDir()
	if err := zed.CloseMailbox(); err != nil {
		t.Errorf("there is nothing to switch off: %v", err)
	}
	if got, err := zed.OpenMailbox(); got != MailboxWanted || err != nil {
		t.Errorf("a yes without a remote: %v, %v", got, err)
	}
	if off.Wanted() || stands(t, ada) != MailboxOn {
		t.Error("ada's mailbox changed")
	}
	if got, err := off.OpenMailbox(); got != MailboxOn || err != nil || off.Wanted() {
		t.Errorf("a yes for a mailbox that is on: %v, %v, kept %v", got, err, off.Wanted())
	}
	if err := ada.CloseMailbox(); err != nil {
		t.Fatal(err)
	}
	if got, err := off.OpenMailbox(); got != MailboxOff || err == nil || off.Wanted() {
		t.Errorf("switching on without a remote: %v, %v, kept %v", got, err, off.Wanted())
	}
	bare := *ada
	bare.Repo = &gitref.Repo{Dir: t.TempDir(), Remote: "origin"}
	bare.Me, bare.Dir = []string{"zed"}, t.TempDir()
	if got, err := bare.OpenMailbox(); got != NoMailbox || !errors.Is(err, gitref.ErrNoGitRepo) || bare.Wanted() {
		t.Errorf("without a git repository: %v, %v", got, err)
	}
}

// A yes that waits is older than an off on another computer, and does not undo it. One
// that the remote refuses stays, for the day it does not.
func TestAnOldYesDoesNotUndoAnOff(t *testing.T) {
	b, _, _ := memPair(t)
	desk, laptop := b.computer("desk", "zed"), b.computer("laptop", "zed")
	if err := desk.want(); err != nil {
		t.Fatal(err)
	}
	openMailbox(t, laptop)
	if err := laptop.CloseMailbox(); err != nil {
		t.Fatal(err)
	}
	if autoPublish(t, desk) || stands(t, desk) != MailboxOff || stands(t, laptop) != MailboxOff {
		t.Errorf("the mailbox is %s", stands(t, laptop))
	}
	openMailbox(t, laptop)
	if !autoPublish(t, desk) || desk.Wanted() {
		t.Error("the desk did not join the mailbox that is on again")
	}
}

// The line of a new mailbox is linked to its person, and a name of somebody else is
// refused instead of opening a mailbox for them.
func TestANewMailboxIsLinkedToItsPerson(t *testing.T) {
	b, _, _ := memPair(t)
	zed := b.computer("zed", "zed")
	taken := errors.New("somebody else's")
	zed.Link = func(*people.List) (bool, error) { return false, taken }
	if got, err := zed.OpenMailbox(); got != NoMailbox || !errors.Is(err, taken) || zed.Wanted() {
		t.Errorf("%v, %v", got, err)
	}
	zed.Link = func(l *people.List) (bool, error) { return l.Claim(people.Me{ID: "z"}, "zed", people.Link) }
	openMailbox(t, zed)
	if l, _ := people.Load(zed.Repo); l.ByID("z") == nil || !HasMailbox(l.ByID("z")) {
		t.Errorf("the line: %+v", l.Find("zed"))
	}
}

// secondFetch runs do before the second fetch of a clone.
type secondFetch struct {
	Repo
	n  int
	do func()
}

func (r *secondFetch) Fetch() error {
	if r.n++; r.n == 2 {
		r.do()
	}
	return r.Repo.Fetch()
}

// Switched off while a message is on its way, on a computer whose key is not on the
// list yet: nobody could check that message, so it is not sent.
func TestNothingIsSentFromAMailboxSwitchedOffMeanwhile(t *testing.T) {
	b, ada, _ := memPair(t)
	laptop := b.computer("laptop", "ada")
	laptop.Repo = &secondFetch{Repo: laptop.Repo, do: func() {
		if err := ada.CloseMailbox(); err != nil {
			t.Error(err)
		}
	}}
	if _, err := laptop.Send(mailTo("grace", "hello")); !errors.Is(err, ErrNoMailbox) {
		t.Errorf("sent: %v", err)
	}
	if err := ada.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	if pairs, _ := ada.Repo.ListInboxPairs(); len(pairs) > 0 {
		t.Errorf("messages in %q", pairs)
	}
}

// The list may be another one by the time the key of the first message is on it. The
// message goes by that one: under the name it has for the sender, so that it arrives as
// proven, to the keys it has for the recipient, and with the warnings that hold on it.
func TestAMessageGoesByTheNewestList(t *testing.T) {
	// start is ada's laptop, whose key is not on the list, and do the change that lands
	// before it is.
	start := func(t *testing.T, do func(ada, grace *Box)) *Box {
		b, ada, grace := memPair(t)
		laptop := b.computer("laptop", "ada")
		laptop.Repo = &secondFetch{Repo: laptop.Repo, do: func() { do(ada, grace) }}
		return laptop
	}
	t.Run("a new person stands there under another name", func(t *testing.T) {
		b, ada, grace := memPair(t)
		zed := b.computer("zed", "zed")
		zed.Names = func(l *people.List) []string {
			if p := l.ByID("z"); p != nil {
				return []string{p.Name}
			}
			return zed.Me
		}
		zed.Held = func() []string { return []string{"zed", "Zed L"} }
		if err := zed.want(); err != nil {
			t.Fatal(err)
		}
		zed.Repo = &secondFetch{Repo: zed.Repo, do: func() {
			if _, _, err := people.Update(ada.Repo, func(l *people.List) (bool, error) { return l.Claim(people.Me{ID: "z"}, "Zed L", people.Link) }); err != nil {
				t.Error(err)
			}
		}}
		send(t, zed, "grace", "hello")
		es := receive(t, grace)
		if i := slices.IndexFunc(es, func(e Entry) bool { return e.Kind == Message }); i < 0 || es[i].Text != "hello" || es[i].From != "Zed L" {
			t.Errorf("grace has %+v, want a proven message from Zed L", es)
		}
	})
	t.Run("the line is no longer known as hers", func(t *testing.T) {
		laptop := start(t, func(ada, _ *Box) {
			if _, _, err := people.Update(ada.Repo, func(l *people.List) (bool, error) { return true, l.Rename("ada", "Ada L") }); err != nil {
				t.Error(err)
			}
		})
		if sent := send(t, laptop, "grace", "hello"); !strings.Contains(sent.NoCopy, "jaira whoami --set 'Ada L'") {
			t.Errorf("sent %+v, want it to say that her other computer gets no copy", sent)
		}
	})
	t.Run("the recipient switched the mailbox off", func(t *testing.T) {
		laptop := start(t, func(_, grace *Box) {
			if err := grace.CloseMailbox(); err != nil {
				t.Error(err)
			}
		})
		if _, err := laptop.Send(mailTo("grace", "hello")); !errors.Is(err, ErrMailboxOff) {
			t.Errorf("sent: %v", err)
		}
	})
}
