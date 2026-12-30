package people

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
)

// Every name of a person finds them, however it is written: the jaira name,
// a git user.name, an email, in any case and with stray space. A name the list
// does not know is itself, so an unnamed board behaves exactly as before.
func TestEveryNameOfAPersonMeansThem(t *testing.T) {
	l := Parse([]byte("# comment\n\nberkc: BeMuCa, berk@example.test\nAlexander Sacharov: alex, AlSa\nnot a line\n: no name\n"))
	cases := []struct{ in, want string }{
		{"berkc", "berkc"},
		{"BeMuCa", "berkc"},
		{"bemuca", "berkc"},
		{"  BeMuCa ", "berkc"},
		{"BERK@example.test", "berkc"},
		{"alex", "Alexander Sacharov"},
		{"alexander sacharov", "Alexander Sacharov"},
		{"grace", "grace"},
		{" grace ", "grace"},
		{"", ""},
	}
	for _, c := range cases {
		if got := l.Canonical(c.in); got != c.want {
			t.Errorf("Canonical(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if !l.Same("BeMuCa", "berk@example.test") || l.Same("BeMuCa", "alex") || l.Same("", "") {
		t.Error("Same disagrees with Canonical")
	}
	var none *List
	if none.Canonical(" x ") != "x" || !none.Same("X", "x") || none.Find("x") != nil {
		t.Error("a nil list is not an empty one")
	}
}

// The file jaira writes reads back as the same list, sorted, so two writes of
// one list are one file.
func TestTheFileReadsBackAsWritten(t *testing.T) {
	l := Parse([]byte("zed: b, A\nalex: AlSa\n"))
	again := Parse(l.Bytes())
	if !slices.EqualFunc(l.Sorted(), again.Sorted(), func(a, b Person) bool {
		return a.Name == b.Name && slices.Equal(a.Aliases, b.Aliases)
	}) {
		t.Fatalf("round trip changed the list:\n%s", l.Bytes())
	}
	if string(again.Bytes()) != string(l.Bytes()) {
		t.Fatal("writing the same list twice gave two files")
	}
	if got := again.Sorted(); got[0].Name != "alex" || !slices.Equal(got[1].Aliases, []string{"A", "b"}) {
		t.Fatalf("not sorted: %+v", got)
	}
}

func TestAlias(t *testing.T) {
	l := &List{}
	if changed, err := l.Alias("berkc", "BeMuCa"); err != nil || !changed {
		t.Fatalf("first alias: %v %v", changed, err)
	}
	// Named by an alias, the person is still found.
	if changed, err := l.Alias("bemuca", "berk@example.test"); err != nil || !changed {
		t.Fatalf("alias by alias: %v %v", changed, err)
	}
	if got := l.Names("berk@example.test"); !slices.Equal(got, []string{"berkc", "BeMuCa", "berk@example.test"}) {
		t.Fatalf("names = %v", got)
	}
	for _, again := range []string{"BeMuCa", "BEMUCA", "berkc"} {
		if changed, err := l.Alias("berkc", again); err != nil || changed {
			t.Errorf("alias %q again: changed=%v err=%v", again, changed, err)
		}
	}
	if changed, err := l.Alias("alex", "alex"); err != nil || changed || l.Find("alex") != nil {
		t.Errorf("a person named only by their own name was added: %v %v", changed, err)
	}
	if _, err := l.Alias("alex", "AlSa"); err != nil {
		t.Fatal(err)
	}
	// A name of somebody else is not taken: neither their jaira name nor an alias.
	for _, theirs := range []string{"berkc", "BeMuCa"} {
		if _, err := l.Alias("alex", theirs); !errors.Is(err, ErrTaken) {
			t.Errorf("alias %q onto alex: err = %v, want ErrTaken", theirs, err)
		}
	}
	for _, bad := range []string{"", "  ", "a:b", "a,b", "a\nb", "#x"} {
		if _, err := l.Alias("alex", bad); !errors.Is(err, ErrBadName) {
			t.Errorf("alias %q: err = %v, want ErrBadName", bad, err)
		}
		if _, err := l.Alias(bad, "zz"); !errors.Is(err, ErrBadName) {
			t.Errorf("person %q: err = %v, want ErrBadName", bad, err)
		}
	}
}

// Unalias takes the named aliases only, and with one name it refuses, none.
func TestUnalias(t *testing.T) {
	const line = "Ada: a1, a2, typo, id=u1, jaira-key-v1.k, jaira-ok-v1.s\nberk: BeMuCa\n"
	for _, c := range []struct {
		name string
		take []string
		want string // the line afterwards; "" for a refusal
		err  error
	}{
		{"Ada", []string{"typo"}, "Ada: a1, a2, id=u1, jaira-key-v1.k, jaira-ok-v1.s", nil},
		{"a1", []string{" TYPO ", "a2", "typo"}, "Ada: a1, id=u1, jaira-key-v1.k, jaira-ok-v1.s", nil},
		{"typo", []string{"typo", "a1", "a2"}, "Ada: id=u1, jaira-key-v1.k, jaira-ok-v1.s", nil},
		{"berk", []string{"bemuca"}, "berk:", nil},
		{"Ada", []string{"typo", "ada"}, "", ErrJairaName},
		{"Ada", []string{"typo", "zed"}, "", ErrNotTheirs},
		{"Ada", []string{"typo", "BeMuCa"}, "", ErrNotTheirs},
		{"Ada", []string{"typo", " "}, "", ErrNotTheirs},
		{"Ada", []string{"typo", "jaira-key-v1.k"}, "", ErrBadName},
		{"Ada", []string{"typo", "jaira-ok-v1.s"}, "", ErrBadName},
		{"Ada", []string{"typo", "id=u1"}, "", ErrBadName},
		{"zed", []string{"typo"}, "", ErrUnknown},
	} {
		l := Parse([]byte(line))
		before := string(l.Bytes())
		gone, err := l.Unalias(c.name, c.take...)
		after := string(l.Bytes())
		if !errors.Is(err, c.err) {
			t.Errorf("%s %q: err = %v, want %v", c.name, c.take, err, c.err)
		}
		if c.err != nil {
			if after != before || gone != nil {
				t.Errorf("%s %q was refused and changed the list:\n%s", c.name, c.take, after)
			}
			continue
		}
		if !strings.Contains(after, "\n"+c.want+"\n") || len(gone) == 0 {
			t.Errorf("%s %q: took %q, left\n%s\nwant the line %q", c.name, c.take, gone, after, c.want)
		}
	}
}

func TestRenameKeepsTheOldNameAsAnAlias(t *testing.T) {
	l := Parse([]byte("BeMuCa: berk@example.test\nalex: AlSa\n"))
	if err := l.Rename("berk@example.test", "berkc"); err != nil {
		t.Fatal(err)
	}
	if got := l.Names("BeMuCa"); !slices.Equal(got, []string{"berkc", "BeMuCa", "berk@example.test"}) {
		t.Fatalf("names = %v", got)
	}
	// To one of their own aliases: it moves up, and is not listed twice.
	if err := l.Rename("berkc", "bemuca"); err != nil {
		t.Fatal(err)
	}
	if got := l.Names("berkc"); !slices.Equal(got, []string{"bemuca", "berkc", "berk@example.test"}) {
		t.Fatalf("names = %v", got)
	}
	if err := l.Rename("bemuca", "AlSa"); !errors.Is(err, ErrTaken) {
		t.Errorf("rename onto another's alias: %v", err)
	}
	if err := l.Rename("nobody", "x"); !errors.Is(err, ErrUnknown) {
		t.Errorf("rename of nobody: %v", err)
	}
	if err := l.Rename("alex", "a:b"); !errors.Is(err, ErrBadName) {
		t.Errorf("rename to a bad name: %v", err)
	}
}

// fakeRepo is a remote that somebody else writes to between this write's
// read and its push, as often as told.
type fakeRepo struct {
	content []byte
	sha     int
	races   int
	other   func(*List)
	offline bool
}

func (f *fakeRepo) Usable() error { return nil }
func (f *fakeRepo) Fetch() error {
	if f.offline {
		return gitref.ErrOffline
	}
	return nil
}
func (f *fakeRepo) ReadPeople() ([]byte, string, error) {
	if f.sha == 0 {
		return nil, "", gitref.ErrNoRef
	}
	return f.content, fmt.Sprint(f.sha), nil
}
func (f *fakeRepo) WritePeople(content []byte, lease string) (string, error) {
	if f.races > 0 {
		f.races--
		l := Parse(f.content)
		f.other(l)
		f.content, f.sha = l.Bytes(), f.sha+1
	}
	if lease != fmt.Sprint(f.sha) && !(lease == "" && f.sha == 0) {
		return "", gitref.ErrRaceLost
	}
	f.content, f.sha = content, f.sha+1
	return fmt.Sprint(f.sha), nil
}

// Two people naming at once both arrive: the write that lost is made again on
// top of the one that won, never pushed over it.
func TestAWriteThatLosesARaceIsMadeAgainOnTopOfTheWinner(t *testing.T) {
	r := &fakeRepo{races: 2, other: func(l *List) { _, _ = l.Alias("grace", fmt.Sprintf("g%d", len(l.Names("grace")))) }}
	l, changed, err := Update(r, func(l *List) (bool, error) { return l.Alias("ada", "ada@example.test") })
	if err != nil || !changed {
		t.Fatalf("update: %v %v", changed, err)
	}
	final := Parse(r.content)
	if final.Canonical("ada@example.test") != "ada" || final.Canonical("g1") != "grace" || final.Canonical("g2") != "grace" {
		t.Fatalf("a write was lost:\n%s", r.content)
	}
	if l.Canonical("g2") != "grace" {
		t.Fatal("the list handed back is not the one that was pushed")
	}

	r = &fakeRepo{races: attempts, other: func(l *List) { _, _ = l.Alias("grace", fmt.Sprintf("g%d", len(l.Names("grace")))) }}
	if _, _, err := Update(r, func(l *List) (bool, error) { return l.Alias("ada", "x") }); !errors.Is(err, ErrBusy) {
		t.Fatalf("losing every round: %v", err)
	}
	if Parse(r.content).Find("x") != nil {
		t.Fatal("a write that never won arrived anyway")
	}
}

// Offline, nothing is written and the caller is told.
func TestAnOfflineWriteIsRefused(t *testing.T) {
	r := &fakeRepo{offline: true}
	if _, _, err := Update(r, func(l *List) (bool, error) { return l.Alias("ada", "x") }); !errors.Is(err, gitref.ErrOffline) {
		t.Fatalf("err = %v", err)
	}
	if r.sha != 0 {
		t.Fatal("written although offline")
	}
}

func TestClaim(t *testing.T) {
	const file = "Berk: BeMuCa, b@example.test\nGrace: gh, id=grace1\n"
	me := func(git, email string) Me { return Me{ID: "mine", Git: git, Email: email} }
	for _, c := range []struct {
		what string
		me   Me
		name string
		how  How
		want string // the line it leaves, or "" for an untouched list
		err  error
	}{
		{"a new person", me("ada-git", "ada@example.test"), "Ada", Link, "Ada: ada-git, id=mine", nil},
		{"a new person under git's name", me("ada", ""), "ada", Link, "ada: id=mine", nil},
		{"an umlaut and a space", me("jm", ""), " Jörg Müller ", Link, "Jörg Müller: jm, id=mine", nil},
		{"a git name the file cannot hold", me("Doe, Jane", ""), "Jane", Link, "Jane: id=mine", nil},
		{"no git name", me("", ""), "Ada", Link, "Ada: id=mine", nil},
		{"known by git name, linked", me("bemuca", ""), "Berkan", Link, "Berk: b@example.test, BeMuCa, id=mine", nil},
		{"known by git name, renamed", me("bemuca", ""), "Berkan", Rename, "Berkan: b@example.test, BeMuCa, Berk, id=mine", nil},
		{"known by email", me("other", "B@example.test"), "Berk", Link, "Berk: b@example.test, BeMuCa, other, id=mine", nil},
		{"git's name is another computer's", me("gh", ""), "Dora", Rename, "Dora: id=mine", nil},
		{"somebody else's name", me("ada-git", ""), "gh", Rename, "", ErrTaken},
		{"somebody else's name, theirs by git too", me("gh", ""), "Grace", Link, "", ErrTaken},
		{"a second computer", me("ada-git", ""), "Grace", Join, "Grace: ada-git, gh, id=grace1, id=mine", nil},
		{"known by git, joins another", me("BeMuCa", ""), "Grace", Join, "Grace: gh, id=grace1, id=mine", nil},
		{"empty", me("ada-git", ""), "  ", Link, "", ErrBadName},
		{"colon", me("ada-git", ""), "a:b", Link, "", ErrBadName},
		{"comma", me("ada-git", ""), "a,b", Link, "", ErrBadName},
		{"comment", me("ada-git", ""), "#a", Link, "", ErrBadName},
		{"token", me("ada-git", ""), "id=grace1", Link, "", ErrBadName},
		{"line break", me("ada-git", ""), "a\r\nb", Link, "", ErrBadName},
		{"arrow key", me("ada-git", ""), "a\x1b[D", Link, "", ErrBadName},
		{"byte order mark", me("ada-git", ""), "\ufeffBerk", Link, "", ErrBadName},
		{"Persian joiner", me("", ""), "می\u200cخواهم", Link, "می\u200cخواهم: id=mine", nil},
		{"nothing to see", me("ada-git", ""), "\u200b", Link, "", ErrBadName},
		{"not UTF-8", me("ada-git", ""), "a\xff", Link, "", ErrBadName},
	} {
		t.Run(c.what, func(t *testing.T) {
			l := Parse([]byte(file))
			changed, err := l.Claim(c.me, c.name, c.how)
			if !errors.Is(err, c.err) || changed != (c.want != "") {
				t.Fatalf("Claim = %v, %v; want %q, %v", changed, err, c.want, c.err)
			}
			got := string(l.Bytes())
			if c.want == "" {
				if got != string(Parse([]byte(file)).Bytes()) {
					t.Fatalf("the list changed:\n%s", got)
				}
				return
			}
			if !strings.Contains(got, "\n"+c.want+"\n") {
				t.Fatalf("no line %q in\n%s", c.want, got)
			}
			if again, err := l.Claim(c.me, c.name, c.how); again || err != nil && c.how != Link {
				t.Fatalf("a second time: %v, %v", again, err)
			}
		})
	}
}

// What an entry carries that this build does not know is somebody's data - a
// newer jaira's keys, a hand-made line: every rewrite keeps it as it stands,
// and none of it is a name.
func TestUnknownTokensSurviveEveryRewrite(t *testing.T) {
	const tokens = "id=a1, key=age1Qz+/x==, KEY=Q, x:y, id=a2, key=AGE1qz+/x=="
	l := Parse([]byte("Berk: BeMuCa, " + tokens + "\n"))
	for _, change := range []func() error{
		func() error { _, err := l.Alias("Berk", "berkc"); return err },
		func() error { return l.Rename("Berk", "Berkan") },
		func() error { _, err := l.Claim(Me{ID: "a3", Git: "wb"}, "Berkan", Join); return err },
		func() error { _, err := l.Claim(Me{ID: "a3", Git: "wb"}, "Bo", Rename); return err },
	} {
		if err := change(); err != nil {
			t.Fatal(err)
		}
		l = Parse(l.Bytes())
	}
	got := string(l.Bytes())
	for _, tok := range strings.Split(tokens, ", ") {
		if strings.Count(got, tok) != 1 {
			t.Errorf("%s is there %d times:\n%s", tok, strings.Count(got, tok), got)
		}
	}
	for _, name := range []string{"id=a1", "key=age1Qz+/x=="} {
		if l.Find(name) != nil || slices.Contains(l.Names("Bo"), name) {
			t.Errorf("%s passes for a name", name)
		}
	}
	if l.ByID("a2") == nil || l.ByID("a3") != l.ByID("a1") || l.ByID("") != nil {
		t.Errorf("ids are not found:\n%s", got)
	}
}

// The keys go where the names go, or the person's messages would no longer open.
func TestJoiningTakesTheKeysAlong(t *testing.T) {
	l := Parse([]byte("Bernd: laptop, id=mine, jaira-key-B\nBerk: b, id=pc, jaira-key-A\nwb: seen=1, jaira-key-C\nbox: id=x, jaira-key-D\n"))
	if _, err := l.Claim(Me{ID: "mine", Git: "laptop", Key: "jaira-key-B"}, "Berk", Join); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Alias("Berk", "wb"); !errors.Is(err, ErrOtherKey) {
		t.Errorf("the key of another computer was taken along: %v", err)
	}
	if _, err := l.Alias("Berk", "box"); !errors.Is(err, ErrTaken) {
		t.Errorf("a line somebody's id is on was joined: %v", err)
	}
	// The computer itself takes its line along, with what a later jaira put there.
	if _, err := l.Claim(Me{ID: "wb1", Git: "wb", Key: "jaira-key-C"}, "Berk", Join); err != nil {
		t.Fatal(err)
	}
	want := header + "Berk: b, Bernd, laptop, wb, id=pc, id=mine, seen=1, id=wb1, jaira-key-A, jaira-key-B, jaira-key-C\nbox: id=x, jaira-key-D\n"
	if got := string(Parse(l.Bytes()).Bytes()); got != want {
		t.Errorf("the list is\n%s", got)
	}
}

// A computer moves its own key and no other one, whatever it does to go by another name:
// jaira 0.8 put the keys of everybody with one git name on one line.
func TestAComputerTakesOnlyItsOwnKey(t *testing.T) {
	const berk = "Berk: id=pc, jaira-key-P\n"
	for _, c := range []struct {
		what, file, name string
		how              How
		want             string
	}{
		{"joins, nobody's id there", berk + "dev: jaira-key-M, jaira-key-O\n", "Berk", Join,
			"Berk: id=pc, id=mine, jaira-key-M, jaira-key-P\ndev: jaira-key-O\n"},
		{"joins, its id there", berk + "dev: d, id=mine, jaira-key-M, jaira-key-O\n", "Berk", Join,
			"Berk: id=pc, id=mine, jaira-key-M, jaira-key-P\ndev: d, jaira-key-O\n"},
		{"joins, both ids there", berk + "dev: id=mine, id=o, jaira-key-M, jaira-key-O\n", "Berk", Join,
			"Berk: id=pc, id=mine, jaira-key-M, jaira-key-P\ndev: id=o, jaira-key-O\n"},
		{"joins, only the other's key there", berk + "dev: id=mine, jaira-key-O\n", "Berk", Join,
			"Berk: id=pc, id=mine, jaira-key-P\ndev: jaira-key-O\n"},
		{"joins, never stood there", berk + "dev: jaira-key-O\n", "Berk", Join,
			"Berk: id=pc, id=mine, jaira-key-P\ndev: jaira-key-O\n"},
		{"joins with a line of its own", berk + "dev: jaira-key-M\n", "Berk", Join,
			"Berk: dev, id=pc, id=mine, jaira-key-M, jaira-key-P\n"},
		{"joins, off before", berk + "dev: mailbox=off, jaira-key-M, jaira-key-O\n", "Berk", Join,
			"Berk: id=pc, mailbox=off, id=mine, jaira-key-M, jaira-key-P\ndev: mailbox=off, jaira-key-O\n"},
		{"joins, somebody else is off", "Berk: id=pc, jaira-key-P\ndev: id=o, mailbox=off, jaira-key-M, jaira-key-O\n", "Berk", Join,
			"Berk: id=pc, id=mine, jaira-key-M, jaira-key-P\ndev: id=o, mailbox=off, jaira-key-O\n"},
		{"git calls it something else now", "old: jaira-key-M, jaira-key-O\nolder: x, id=x, jaira-key-M\n", "Bob", Rename,
			"Bob: dev, id=mine\nold: jaira-key-M, jaira-key-O\nolder: x, id=x, jaira-key-M\n"}, // told by Elsewhere
		{"joins, off itself on its two computers", "Berk: id=pc, jaira-key-P\nBernd: id=mine, id=o, mailbox=off, jaira-key-M, jaira-key-O\n", "Berk", Join,
			"Berk: dev, id=pc, mailbox=off, id=mine, jaira-key-M, jaira-key-P\nBernd: id=o, mailbox=off, jaira-key-O\n"},
		{"is somebody else, off since before her id", "Anna: dev, id=o, mailbox=off, jaira-key-M, jaira-key-O\n", "Bob", Rename,
			"Anna: dev, id=o, mailbox=off, jaira-key-O\nBob: mailbox=off, id=mine, jaira-key-M\n"},
		{"joins, off itself, its key not there", "Berk: id=pc, jaira-key-P\nBernd: id=mine, mailbox=off, jaira-key-O\n", "Berk", Join,
			"Berk: dev, id=pc, mailbox=off, id=mine, jaira-key-P\nBernd: mailbox=off, jaira-key-O\n"},
		{"linked again from a clone that did not know", "Berk: id=mine\ndev: jaira-key-M, jaira-key-O\n", "Berk", Link,
			"Berk: id=mine\ndev: jaira-key-M, jaira-key-O\n"},
		{"git calls it something else now, linked", "old: jaira-key-M, jaira-key-O\n", "Bob", Link,
			"Bob: dev, id=mine\nold: jaira-key-M, jaira-key-O\n"}, // nobody was asked
		{"an agent has the same key", "bot: jaira-key-M\n", "Bob", Rename,
			"Bob: dev, id=mine\nbot: jaira-key-M\n"},
		{"an agent has the same key on two computers", "Berk: dev, id=mine, jaira-key-M\nbot: mailbox=off, jaira-key-M, jaira-key-O\n", "Berk", Rename,
			"Berk: dev, id=mine, jaira-key-M\nbot: mailbox=off, jaira-key-M, jaira-key-O\n"},
		{"is somebody else", "Anna: dev, id=o, jaira-key-M, jaira-key-O\n", "Bob", Rename,
			"Anna: dev, id=o, jaira-key-O\nBob: id=mine, jaira-key-M\n"},
		{"is somebody else, linked", "Anna: dev, id=o, jaira-key-M, jaira-key-O\n", "Bob", Link,
			"Anna: dev, id=o, jaira-key-M, jaira-key-O\n"}, // nobody was asked
		{"renames the line of its two computers", "dev: jaira-key-M, jaira-key-O\n", "Berk", Rename,
			"Berk: dev, id=mine, jaira-key-M, jaira-key-O\n"},
	} {
		l := Parse([]byte(c.file))
		me := Me{ID: "mine", Git: "dev", Key: "jaira-key-M"}
		if _, err := l.Claim(me, c.name, c.how); err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		if got := string(l.Bytes()); got != header+c.want {
			t.Errorf("%s: the list is\n%s", c.what, got)
		}
		if again, err := l.Claim(me, c.name, Link); again || err != nil {
			t.Errorf("%s: a second time: %v, %v", c.what, again, err)
		}
	}
}

func TestALineIsKnownByItsComputers(t *testing.T) {
	for _, c := range []struct {
		was, now string
		is       bool
	}{
		{"Bob: id=b, jaira-key-B", "Robert: Bob, id=b", true},
		{"Bob: jaira-key-B", "Bob: id=b, jaira-key-B", true},
		{"Bob: id=b, jaira-key-B", "Bob: id=x, jaira-key-X", false},
		{"Bob: id=b", "Bob: mail@example.test", false},
		{"Bob: rob", "bob: rob, r2", true},
		{"Bob: rob", "Bob: rob, id=x", false},
	} {
		if got := Parse([]byte(c.now)).People[0].Is(&Parse([]byte(c.was)).People[0]); got != c.is {
			t.Errorf("%q since %q: %v", c.now, c.was, got)
		}
	}
}

// Joining takes along the names a person had here, or their old tickets would
// be nobody's. An entry another computer stands on too stays, and so does one
// that only git's name found: "vscode" is everybody's in a container.
func TestJoiningTakesTheOldEntryAlong(t *testing.T) {
	for _, c := range []struct{ file, want string }{
		{"Bernd: laptop, id=mine, key=k1\nBerk: b, id=pc\n", "Berk: b, Bernd, laptop, id=pc, id=mine, key=k1\n"},
		{"Berk: b, id=pc\nBernd: laptop\n", "Berk: b, id=pc, id=mine\nBernd: laptop\n"},
		{"Bernd: laptop, id=mine\nBernd: other, id=else\nBerk: b\n", "Berk: b, Bernd, laptop, id=mine\nBernd: other, id=else\n"},
		{"Berk: b, id=pc\nBerk: laptop, id=mine\n", "Berk: b, Berk, laptop, id=pc, id=mine\n"},
		{"Bernd: laptop, id=mine, id=else\nBerk: b\n", "Berk: b, id=mine\nBernd: laptop, id=else\n"},
	} {
		l := Parse([]byte(c.file))
		if _, err := l.Claim(Me{ID: "mine", Git: "laptop"}, "Berk", Join); err != nil {
			t.Fatal(err)
		}
		if got := string(l.Bytes()); got != header+c.want {
			t.Errorf("%s became\n%s", c.file, got)
		}
	}
}

func TestANameThatLooksLikeAnotherIsRefused(t *testing.T) {
	for _, r := range "\u00ad\u034f\u061c\u200b\u200e\u200f\u202e\u2060\u2063\u2066\u3164\ufeff\U000e0041" {
		if err := Check("Be" + string(r) + "rk"); !errors.Is(err, ErrBadName) {
			t.Errorf("%U: %v", r, err)
		}
	}
}

// Two lines that turn out to be one person: the mailbox is off when it was off on either
// line, whoever joined them, and the token never stands there twice.
func TestTheMailboxOfJoinedLines(t *testing.T) {
	for _, c := range []struct {
		a, b string
		off  bool
	}{
		{"jaira-key-1", "jaira-key-2", false},
		{"jaira-key-1, mailbox=off", "jaira-key-2", true},
		{"jaira-key-1", "jaira-key-2, mailbox=off", true},
		{"jaira-key-1, mailbox=off", "jaira-key-2, mailbox=off", true},
		{"jaira-key-1, mailbox=off", "", true},
		{"", "jaira-key-2, mailbox=off", true},
	} {
		l := Parse([]byte("ada: id=a, " + c.a + "\nlaptop: " + c.b + "\n"))
		p := l.join(l.Find("ada"), l.Find("laptop"))
		if n := strings.Count(string(l.Bytes()), mailboxOff); p.MailboxOff() != c.off || n > 1 {
			t.Errorf("%q with %q: off %v, want %v:\n%s", c.a, c.b, p.MailboxOff(), c.off, l.Bytes())
		}
	}
}

func TestSetMailbox(t *testing.T) {
	l := Parse([]byte("ada: laptop, jaira-key-1\nbob:\n"))
	for _, c := range []struct {
		who         string
		on, changed bool
	}{{"laptop", true, false}, {"laptop", false, true}, {"ada", false, false}, {"ada", true, true}, {"bob", false, false}, {"eve", false, false}} {
		if got := l.SetMailbox(c.who, c.on); got != c.changed {
			t.Errorf("%s on=%v: changed %v, want %v", c.who, c.on, got, c.changed)
		}
	}
	l.SetMailbox("ada", false)
	if p := Parse(l.Bytes()).Find("ada"); !p.MailboxOff() || len(p.Keys) != 1 || len(p.Aliases) != 1 {
		t.Errorf("read back: %+v", p)
	}
}

// Joining a line drops that line and no other, also where a hand edit left a second one
// of the same name.
func TestJoiningDropsOnlyTheJoinedLine(t *testing.T) {
	const k = KeyPrefix + "v1.k"
	for _, c := range []struct{ file, want string }{
		{"alice: al\nbob: id=mine, " + k + "\nbob: robert, id=x\n", "alice: al, bob, id=mine, " + k + "\nbob: robert, id=x\n"},
		{"bob: robert, id=x\nBOB: id=mine, " + k + "\nalice: al\n", "alice: al, BOB, id=mine, " + k + "\nbob: robert, id=x\n"},
		{"alice: al, bob\nbob: " + k + "\n", "alice: al, bob, bob, id=mine, " + k + "\n"},
	} {
		l := Parse([]byte(c.file))
		if _, err := l.Claim(Me{ID: "mine", Git: "bob", Key: k}, "al", Join); err != nil {
			t.Errorf("%q: %v", c.file, err)
		}
		if got := string(l.Bytes()); got != header+c.want {
			t.Errorf("%q became %q", c.file, got)
		}
	}
}
