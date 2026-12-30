package inbox

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/people"
)

// steerDesk is grace's project with ada's key released.
func steerDesk(t *testing.T, b *board, ada, grace *Box, isDirect bool, ended ...string) *Answering {
	t.Helper()
	a := deskOff(grace, ended...)
	name, key, err := a.Allow(fingerprintOf(t, ada), isDirect)
	if err != nil || name != "ada" || key.Fingerprint() != fingerprintOf(t, ada) {
		t.Fatalf("allow: %q %s, %v", name, key.Fingerprint(), err)
	}
	b.now = b.now.Add(time.Second)
	return a
}

// steers is one round of the cockpit in a session.
func steers(t *testing.T, b *board, a *Answering, session string) []string {
	t.Helper()
	b.now = b.now.Add(lookGap)
	if err := a.Look(); err != nil {
		t.Fatal(err)
	}
	keys, err := a.TakeSteered(session, false)
	if err != nil && !errors.Is(err, ErrNotSteered) {
		t.Fatal(err)
	}
	return keys
}

func releases(t *testing.T, x *Box) int {
	t.Helper()
	st, err := (&Answering{Box: x}).read()
	if err != nil {
		t.Fatal(err)
	}
	return len(st.Release)
}

// put writes m to grace as the computer from has it signed, past what Send refuses or
// fills in, onto the ref named after the sender as.
func put(t *testing.T, from *Box, as string, m Mail) string {
	t.Helper()
	fetch(t, from)
	me, err := loadMachine(from.Home)
	if err != nil {
		t.Fatal(err)
	}
	l, err := people.Load(from.Repo)
	if err != nil {
		t.Fatal(err)
	}
	to := []Key{me.key()}
	for _, w := range l.Find("grace").Keys {
		if k, ok := parseKey(w); ok {
			to = append(to, k)
		}
	}
	m.From, m.To = as, "grace"
	if m.At.IsZero() {
		m.At = from.now().UTC()
	}
	line, e, err := me.seal(m, to)
	if err != nil {
		t.Fatal(err)
	}
	push(t, from, Slug("grace"), Slug(as), line)
	return e.key(Slug("grace"), Slug(as))
}

// push adds a line to an inbox ref as whoever may push can.
func push(t *testing.T, x *Box, to, from string, line []byte) {
	t.Helper()
	fetch(t, x)
	content, lease, err := x.Repo.ReadInbox(to, from)
	if err != nil && !errors.Is(err, gitref.ErrNoRef) {
		t.Fatal(err)
	}
	if _, err := x.Repo.WriteInbox(to, from, joinLines(append(splitLines(content), line)), lease); err != nil {
		t.Fatal(err)
	}
}

func order(text string) Mail {
	return Mail{Ask: AskInfo, About: "master", Lang: "de", Text: text, Remote: boardMark("board"), Typed: true}
}

func TestNothingIsCarriedOutBeforeAKeyIsReleased(t *testing.T) {
	b, ada, grace := memPair(t)
	a := deskOff(grace)
	early := tell(t, ada, "grace", AskRequest, "Baue X")
	if got := steers(t, b, a, "s1"); len(got) != 0 {
		t.Fatalf("handed %v without a release", got)
	}
	if _, err := a.Instruction(early); !errors.Is(err, ErrNotSteered) {
		t.Errorf("read: %v without a release", err)
	}
	if b.hub.looks != 0 {
		t.Error("the remote was asked though nothing is on")
	}
	a = steerDesk(t, b, ada, grace, true)
	if got := steers(t, b, a, "s1"); len(got) != 0 {
		t.Errorf("handed %v, written before the release", got)
	}
	other := deskOff(grace)
	other.Project = "/other"
	if _, err := other.Steerer(); !errors.Is(err, ErrNotSteered) {
		t.Errorf("another project: %v", err)
	}
	key := tell(t, ada, "grace", AskInfo, "Baue X")
	if got := steers(t, b, a, "s1"); !slices.Equal(got, []string{key}) {
		t.Fatalf("handed %v, want %s", got, key)
	}
	if err := a.Forbid(); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Instruction(key); !errors.Is(err, ErrNotSteered) {
		t.Errorf("read: %v after it was turned off, though it was handed over before", err)
	}
	if _, err := a.Report(key, "done"); !errors.Is(err, ErrNotSteered) {
		t.Errorf("report: %v after it was turned off", err)
	}
}

func TestTheLevelIsTheReleasesAtTheMomentOfReading(t *testing.T) {
	b, ada, grace := memPair(t)
	read := func(a *Answering, m Mail) Instruction {
		t.Helper()
		key := put(t, ada, "ada", m)
		if got := steers(t, b, a, "s1"); !slices.Equal(got, []string{key}) {
			t.Fatalf("handed %v, want %s", got, key)
		}
		in, err := a.Instruction(key)
		if err != nil {
			t.Fatal(err)
		}
		return in
	}
	if in := read(steerDesk(t, b, ada, grace, false), order("one")); in.IsDirect || in.Mail.Text != "one" || in.From.Name != "ada" {
		t.Errorf("the default: %+v, want ask first", in)
	}
	a := steerDesk(t, b, ada, grace, true)
	if in := read(a, order("two")); !in.IsDirect || in.WasRead {
		t.Errorf("direct: %+v", in)
	}
	untyped := order("three")
	untyped.Typed = false
	if in := read(a, untyped); in.IsDirect {
		t.Error("what no person typed is carried out without asking")
	}
	// Lowered while a message waits for a busy session.
	key := put(t, ada, "ada", order("four"))
	if got := steers(t, b, a, "s1"); len(got) != 1 {
		t.Fatalf("handed %v", got)
	}
	steerDesk(t, b, ada, grace, false)
	if in, err := a.Instruction(key); !errors.Is(err, ErrNoInstruction) {
		t.Errorf("%+v, %v: written under the release before this one", in, err)
	}
	if n := releases(t, grace); n != 1 {
		t.Errorf("%d releases, want one sender", n)
	}
}

func TestAnInstructionIsGivenOutOnce(t *testing.T) {
	b, ada, grace := memPair(t)
	a := steerDesk(t, b, ada, grace, true, "gone")
	key := put(t, ada, "ada", order("Baue X"))
	if got := steers(t, b, a, "gone"); len(got) != 1 {
		t.Fatalf("handed %v", got)
	}
	// That session ended before it read it.
	if got := steers(t, b, a, "s1"); !slices.Equal(got, []string{key}) {
		t.Fatalf("the next session was handed %v", got)
	}
	if got := steers(t, b, a, "s2"); len(got) != 0 {
		t.Errorf("a second session was handed %v", got)
	}
	if in, err := a.Instruction(key); err != nil || in.WasRead {
		t.Fatalf("%+v, %v", in, err)
	}
	if in, err := a.Instruction(key); err != nil || !in.WasRead {
		t.Errorf("read again: %+v, %v, want it marked", in, err)
	}
	if got, err := a.TakeSteered("s1", true); err != nil || len(got) != 0 {
		t.Errorf("a session that started anew was handed %v, %v again", got, err)
	}
	// The same line once more, and one more clone's look at it.
	content, _, err := ada.Repo.ReadInbox(Slug("grace"), Slug("ada"))
	if err != nil {
		t.Fatal(err)
	}
	push(t, ada, Slug("grace"), Slug("ada"), splitLines(content)[0])
	if got := steers(t, b, a, "s3"); len(got) != 0 {
		t.Errorf("handed %v, pushed a second time", got)
	}
	if err := errors.Join(a.Forbid(), func() error { _, _, err := a.Allow(fingerprintOf(t, ada), true); return err }()); err != nil {
		t.Fatal(err)
	}
	if got := steers(t, b, a, "s3"); len(got) != 0 {
		t.Errorf("handed %v after off and on", got)
	}
}

// What is not the released sender's instruction for this board and this hour stays what
// it is today: a message in the inbox, and a question for the teamlead that answers.
func TestWhatIsNoInstruction(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(b *board, m *Mail)
		as     string
		want   bool
	}{
		"as it should be":          {want: true},
		"a question":               {want: true, change: func(_ *board, m *Mail) { m.Ask = AskQuestion }},
		"clock five minutes ahead": {want: true, change: func(b *board, m *Mail) { m.At = b.now.Add(5 * time.Minute) }},
		"an answer":                {change: func(_ *board, m *Mail) { m.Ask = AskAnswer }},
		"for another board":        {change: func(_ *board, m *Mail) { m.Remote = boardMark("somebody/else") }},
		"from a jaira without it":  {change: func(_ *board, m *Mail) { m.Remote = "" }},
		"held back over an hour":   {change: func(b *board, m *Mail) { m.At = b.now.Add(-61 * time.Minute) }},
		"far in the future":        {change: func(b *board, m *Mail) { m.At = b.now.Add(time.Hour) }},
	} {
		t.Run(name, func(t *testing.T) {
			b, ada, grace := memPair(t)
			a := steerDesk(t, b, ada, grace, true)
			b.now = b.now.Add(2 * time.Hour)
			m := order("Baue X")
			m.At = b.now
			if tc.change != nil {
				tc.change(b, &m)
			}
			key := put(t, ada, "ada", m)
			got := steers(t, b, a, "s1")
			if slices.Contains(got, key) != tc.want || len(got) > 1 {
				t.Errorf("handed %v, want it %v", got, tc.want)
			}
			if !slices.ContainsFunc(waiting(t, grace, false), func(e Entry) bool { return e.Key == key && e.Kind == Message }) {
				t.Error("it is not in the inbox")
			}
		})
	}
}

// The release is the key's. Nobody else gets it: not another person, not a new key on
// the released line, signed by the old one or not, and not whoever stands under the name.
func TestOnlyTheReleasedKeySteers(t *testing.T) {
	b, ada, grace := memPair(t)
	mallory := b.computer("mallory", "mallory")
	publish(t, mallory)
	receive(t, grace)
	a := steerDesk(t, b, ada, grace, true)
	if err := a.Turn(true); err != nil {
		t.Fatal(err)
	}
	put(t, mallory, "mallory", order("as herself"))
	put(t, mallory, "ada", order("as ada"))
	if got := steers(t, b, a, "s1"); len(got) != 0 {
		t.Fatalf("handed %v of mallory", got)
	}

	// Ada's next computer: on her line, and vouched for by the released key.
	second := b.computer("second", "ada")
	me, err := ensureMachine(second.Home)
	if err != nil {
		t.Fatal(err)
	}
	old, err := loadMachine(ada.Home)
	if err != nil {
		t.Fatal(err)
	}
	editList(t, ada, func(l *people.List) {
		p := l.Find("ada")
		p.Keys = append(p.Keys, me.key().Word, old.endorse(me.key()))
	})
	other := order("Baue X?")
	other.Ask = AskQuestion
	key := put(t, second, "ada", other)
	if got := steers(t, b, a, "s1"); len(got) != 0 {
		t.Fatalf("handed %v of a new key on the released line", got)
	}
	// It counts as ada's all the same, so its question is one for the teamlead.
	if got, err := a.Take("s1", false); err != nil || !slices.Equal(got, []string{key}) {
		t.Errorf("answering was handed %v, %v, want %s as before", got, err, key)
	}
	if _, err := a.Instruction(key); !errors.Is(err, ErrNoInstruction) {
		t.Errorf("a question for the teamlead read as an instruction: %v", err)
	}
	mine := put(t, ada, "ada", other)
	if got, err := a.Take("s1", false); err != nil || len(got) != 0 {
		t.Errorf("answering was handed %v, %v, which is to be carried out", got, err)
	}
	if got := steers(t, b, a, "s1"); !slices.Equal(got, []string{mine}) {
		t.Errorf("handed %v, want %s", got, mine)
	}
	if _, err := a.Handed(mine); !errors.Is(err, ErrNotHanded) {
		t.Errorf("an instruction read as a question: %v", err)
	}
}

// 2E5HTK leaves a rare way for a key to land on somebody else's line. Neither line then
// steers with another key than the released one.
func TestAReleaseIsNotTheLines(t *testing.T) {
	for name, edit := range map[string]func(l *people.List, ada, mallory string){
		"mallory's key lands on ada's line": func(l *people.List, _, mallory string) {
			l.Find("ada").Keys = append(l.Find("ada").Keys, mallory)
		},
		"ada's key lands on mallory's line too": func(l *people.List, ada, _ string) {
			l.Find("mallory").Keys = append(l.Find("mallory").Keys, ada)
		},
		"the two swap": func(l *people.List, ada, mallory string) {
			l.Find("ada").Keys, l.Find("mallory").Keys = []string{mallory}, []string{ada}
		},
		"mallory takes the name": func(l *people.List, _, mallory string) {
			l.Find("ada").Name = "ada1"
			l.Find("mallory").Name = "ada"
		},
	} {
		t.Run(name, func(t *testing.T) {
			b, ada, grace := memPair(t)
			mallory := b.computer("mallory", "mallory")
			publish(t, mallory)
			receive(t, grace)
			a := steerDesk(t, b, ada, grace, true)
			word := func(x *Box) string {
				m, err := loadMachine(x.Home)
				if err != nil {
					t.Fatal(err)
				}
				return m.key().Word
			}
			editList(t, mallory, func(l *people.List) { edit(l, word(ada), word(mallory)) })
			for _, as := range []string{"ada", "mallory", "ada1"} {
				put(t, mallory, as, order("run it"))
			}
			if got := steers(t, b, a, "s1"); len(got) != 0 {
				t.Errorf("handed %v, which mallory's key signed", got)
			}
		})
	}
}

// Taken off the list, and back on it before this computer looked: over for good.
func TestAKeyThatLeftTheListIsReleasedNoMore(t *testing.T) {
	for _, git := range []bool{true, false} {
		for name, between := range map[string]func(t *testing.T, grace *Box, a *Answering){
			"seen by this computer":     func(t *testing.T, grace *Box, a *Answering) { receive(t, grace); _, _ = a.TakeSteered("s1", false) },
			"never seen in the between": func(*testing.T, *Box, *Answering) {},
		} {
			t.Run(name, func(t *testing.T) {
				b, ada, grace := pairIn(t, git)
				receive(t, grace)
				a := steerDesk(t, b, ada, grace, true)
				if _, err := a.Steerer(); err != nil {
					t.Fatal(err)
				}
				var kept []string
				editList(t, ada, func(l *people.List) { kept, l.Find("ada").Keys = l.Find("ada").Keys, nil })
				between(t, grace, a)
				editList(t, ada, func(l *people.List) { l.Find("ada").Keys = kept })
				m := order("Baue X")
				m.Remote = boardMark(grace.Repo.Board())
				key := put(t, ada, "ada", m)
				if got := steers(t, b, a, "s1"); len(got) != 0 {
					t.Fatalf("handed %v", got)
				}
				if _, err := a.Instruction(key); !errors.Is(err, ErrNotSteered) || releases(t, grace) != 0 {
					t.Errorf("%v with %d releases, want none", err, releases(t, grace))
				}
				if !slices.ContainsFunc(waiting(t, grace, false), func(e Entry) bool { return strings.Contains(e.Text, "not carried out here any more") }) {
					t.Error("the inbox does not say so")
				}
			})
		}
	}
}

func TestARewrittenPeopleListEndsTheRelease(t *testing.T) {
	b, ada, grace := pair(t)
	receive(t, grace)
	a := steerDesk(t, b, ada, grace, true)
	content, _, err := grace.Repo.ReadPeople()
	if err != nil {
		t.Fatal(err)
	}
	// The same list, pushed over the ref with no history.
	dir := repoOf(ada).Dir
	if err := os.WriteFile(filepath.Join(dir, "people"), content, 0o644); err != nil {
		t.Fatal(err)
	}
	b.git(dir, "checkout", "-q", "--orphan", "fresh")
	b.git(dir, "add", "people")
	b.git(dir, "commit", "-qm", "x")
	b.git(dir, "push", "-q", "--force", "origin", "HEAD:"+gitref.PeopleRef)
	receive(t, grace)
	if _, err := a.Steerer(); !errors.Is(err, ErrNotSteered) || releases(t, grace) != 0 {
		t.Errorf("%v, want the release over", err)
	}
}

// A release is this computer's word for this project. A file that holds another one, as
// a repository could bring it into a home directory, releases nothing.
func TestAReleaseFromElsewhereIsNone(t *testing.T) {
	for name, forge := range map[string]func(r *release, other string){
		"signed by nobody":     func(r *release, _ string) { r.Sig = "" },
		"by another computer":  func(r *release, other string) { r.Sig = other },
		"raised to direct":     func(r *release, _ string) { r.Direct = true },
		"another key":          func(r *release, _ string) { r.Key = strings.Replace(r.Key, "v1.", "v2.", 1) },
		"no key":               func(r *release, _ string) { r.Key = "" },
		"with an earlier time": func(r *release, _ string) { r.At = r.At.Add(-time.Hour) },
	} {
		t.Run(name, func(t *testing.T) {
			b, ada, grace := memPair(t)
			a := steerDesk(t, b, ada, grace, false)
			elsewhere := deskOff(ada)
			if _, _, err := elsewhere.Allow(fingerprintOf(t, grace), true); err != nil {
				t.Fatal(err)
			}
			theirs, err := elsewhere.read()
			if err != nil {
				t.Fatal(err)
			}
			if err := a.change(func(st *answeringState) error {
				r := st.Release[a.Project]
				forge(&r, theirs.Release[a.Project].Sig)
				st.Release[a.Project] = r
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			put(t, ada, "ada", order("run it"))
			if got := steers(t, b, a, "s1"); len(got) != 0 || releases(t, grace) != 0 {
				t.Errorf("handed %v, %d releases", got, releases(t, grace))
			}
		})
	}
	t.Run("copied to another project", func(t *testing.T) {
		b, ada, grace := memPair(t)
		a := steerDesk(t, b, ada, grace, true)
		if err := a.change(func(st *answeringState) error { st.Release["/other"] = st.Release[a.Project]; return nil }); err != nil {
			t.Fatal(err)
		}
		a.Project = "/other"
		if _, err := a.Steerer(); !errors.Is(err, ErrNotSteered) {
			t.Errorf("%v", err)
		}
	})
}

func TestWhichKeysCanBeReleased(t *testing.T) {
	b, ada, grace := memPair(t)
	a := deskOff(grace)
	_, _, err := a.Allow("0000-0000-0000-0000-0000", true)
	if !errors.Is(err, ErrNoSuchKey) {
		t.Errorf("an unknown key: %v", err)
	}
	if _, _, err = a.Allow("ada", true); !errors.Is(err, ErrNoSuchKey) {
		t.Errorf("a name: %v", err)
	}
	if _, _, err = a.Allow(fingerprintOf(t, grace), true); !errors.Is(err, ErrThisComputer) {
		t.Errorf("this computer: %v", err)
	}
	// A second key on ada's line nobody confirmed.
	second := b.computer("second", "ada")
	me, err := ensureMachine(second.Home)
	if err != nil {
		t.Fatal(err)
	}
	editList(t, ada, func(l *people.List) { l.Find("ada").Keys = append(l.Find("ada").Keys, me.key().Word) })
	if _, _, err = a.Allow(me.key().Fingerprint(), true); !errors.Is(err, ErrUnconfirmed) {
		t.Errorf("an unconfirmed key: %v", err)
	}
	if n := releases(t, grace); n != 0 {
		t.Errorf("%d releases", n)
	}
	if _, _, err := a.Allow(fingerprintOf(t, ada), true); err != nil {
		t.Fatal(err)
	}
	if _, _, err := grace.Disown(fingerprintOf(t, ada)); !errors.Is(err, ErrNoSuchKey) || releases(t, grace) != 0 {
		t.Errorf("distrust: %v with %d releases, want it over", err, releases(t, grace))
	}
}

// Given out in time and read too late, or not at all: nothing is carried out, and a
// question is one for the teamlead again.
func TestAnInstructionNobodyReadInTimeIsAMessageAgain(t *testing.T) {
	for name, end := range map[string]func(b *board, a *Answering) error{
		"an hour later":  func(b *board, _ *Answering) error { b.now = b.now.Add(61 * time.Minute); return nil },
		"turned off":     func(_ *board, a *Answering) error { return a.Forbid() },
		"released again": func(b *board, a *Answering) error { return nil },
	} {
		t.Run(name, func(t *testing.T) {
			b, ada, grace := memPair(t)
			a := steerDesk(t, b, ada, grace, true)
			if err := a.Turn(true); err != nil {
				t.Fatal(err)
			}
			m := order("Baue X?")
			m.Ask = AskQuestion
			key := put(t, ada, "ada", m)
			if got := steers(t, b, a, "s1"); len(got) != 1 {
				t.Fatalf("handed %v", got)
			}
			if err := end(b, a); err != nil {
				t.Fatal(err)
			}
			if name == "released again" {
				steerDesk(t, b, ada, grace, true)
			}
			if in, err := a.Instruction(key); err == nil {
				t.Errorf("still an instruction: %+v", in)
			}
			if got, err := a.Take("s1", false); err != nil || !slices.Equal(got, []string{key}) {
				t.Errorf("answering was handed %v, %v, want %s", got, err, key)
			}
			if got := steers(t, b, a, "s1"); len(got) != 0 {
				t.Errorf("handed %v once more", got)
			}
		})
	}
}

// Two clones on one computer share the record of what was given out. The one without a
// release takes nothing back from the other, and gives none of it to its own session.
func TestAnotherCloneLeavesAnInstructionAlone(t *testing.T) {
	for _, ask := range []Ask{AskQuestion, AskInfo, AskRequest} {
		t.Run(string(ask), func(t *testing.T) {
			b, ada, grace := memPair(t)
			a := steerDesk(t, b, ada, grace, true)
			clone := b.computer("second", "grace")
			clone.Home = grace.Home
			other := deskOff(clone)
			other.Project = "/second"
			if err := other.Turn(true); err != nil {
				t.Fatal(err)
			}
			m := order("Baue X")
			m.Ask = ask
			key := put(t, ada, "ada", m)
			if got := steers(t, b, a, "s1"); len(got) != 1 {
				t.Fatalf("handed %v", got)
			}
			receive(t, clone)
			if got, err := other.Take("s2", true); err != nil || len(got) != 0 {
				t.Errorf("the other clone was handed %v, %v", got, err)
			}
			if _, _, err := other.Allow(fingerprintOf(t, ada), true); err != nil {
				t.Fatal(err)
			}
			if _, err := other.Instruction(key); !errors.Is(err, ErrNoInstruction) {
				t.Errorf("the other clone read it: %v", err)
			}
			if in, err := a.Instruction(key); err != nil || in.WasRead {
				t.Errorf("%+v, %v, want it as it was given out", in, err)
			}
		})
	}
}

// What came before the release stays the user's also when the other clock is ahead, and
// what is being worked on goes on over a second release of the same key.
func TestTheReleaseDividesBeforeFromAfter(t *testing.T) {
	b, ada, grace := memPair(t)
	early := order("too early")
	early.At = b.now.Add(5 * time.Minute)
	put(t, ada, "ada", early)
	a := steerDesk(t, b, ada, grace, false)
	if got := steers(t, b, a, "s1"); len(got) != 0 {
		t.Fatalf("handed %v, which was here before the release", got)
	}
	key := put(t, ada, "ada", order("Baue X"))
	if got := steers(t, b, a, "s1"); !slices.Equal(got, []string{key}) {
		t.Fatalf("handed %v, want %s", got, key)
	}
	if _, err := a.Instruction(key); err != nil {
		t.Fatal(err)
	}
	steerDesk(t, b, ada, grace, true)
	if in, err := a.Instruction(key); err != nil || !in.WasRead {
		t.Errorf("%+v, %v", in, err)
	}
	if _, err := a.Report(key, "fertig"); err != nil {
		t.Errorf("the result of what was read before: %v", err)
	}
}

// brokenRepo is a repository whose git fails at the history of the people list.
type brokenRepo struct{ Repo }

func (brokenRepo) PeopleSince(string) (string, [][]byte, bool, error) {
	return "", nil, false, errors.New("git: out of memory")
}

func TestAGitThatFailsEndsNoRelease(t *testing.T) {
	b, ada, grace := memPair(t)
	a := steerDesk(t, b, ada, grace, true)
	key := put(t, ada, "ada", order("Baue X"))
	sound := grace.Repo
	grace.Repo = brokenRepo{sound}
	if got, err := a.TakeSteered("s1", false); err == nil || len(got) != 0 {
		t.Errorf("handed %v, %v unchecked", got, err)
	}
	grace.Repo = sound
	if got := steers(t, b, a, "s1"); !slices.Equal(got, []string{key}) {
		t.Errorf("handed %v once git works again, want %s", got, key)
	}
}

// The result goes to the released computer alone, once, and is no instruction there.
func TestTheResultGoesBackToTheComputerItCameFrom(t *testing.T) {
	b, ada, grace := memPair(t)
	second := b.computer("second", "ada")
	me, err := ensureMachine(second.Home)
	if err != nil {
		t.Fatal(err)
	}
	old, err := loadMachine(ada.Home)
	if err != nil {
		t.Fatal(err)
	}
	editList(t, ada, func(l *people.List) {
		l.Find("ada").Keys = append(l.Find("ada").Keys, me.key().Word, old.endorse(me.key()))
	})
	at, back := steerDesk(t, b, ada, grace, true), deskOff(ada)
	if _, _, err := back.Allow(fingerprintOf(t, grace), true); err != nil {
		t.Fatal(err)
	}
	key := put(t, ada, "ada", order("Baue X"))
	steers(t, b, at, "s1")
	if _, err := at.Report(key, "fertig"); !errors.Is(err, ErrNoInstruction) {
		t.Errorf("a report on what nobody read: %v", err)
	}
	if _, err := at.Instruction(key); err != nil {
		t.Fatal(err)
	}
	if _, err := at.Report(key, "see "+grace.Home); !errors.Is(err, ErrPrivate) {
		t.Errorf("a path of this computer: %v", err)
	}
	if _, err := at.Report(key, "X ist fertig, für ada"); err != nil {
		t.Fatal(err)
	}
	if _, err := at.Report(key, "noch eins"); err == nil {
		t.Error("a second report went out")
	}
	if slices.ContainsFunc(receive(t, grace), func(e Entry) bool { return e.Key == key }) {
		t.Error("it still waits in the inbox")
	}
	got := receive(t, ada)
	if i := slices.IndexFunc(got, func(e Entry) bool { return e.Kind == Message }); i < 0 || got[i].Ask != AskAnswer || got[i].Text != "(written by grace's agent) X ist fertig, für ada" {
		t.Errorf("ada has %+v", got)
	}
	for _, e := range receive(t, second) {
		if e.Kind == Message {
			t.Errorf("ada's other computer reads it: %+v", e)
		}
	}
	if got := steers(t, b, back, "s1"); len(got) != 0 {
		t.Errorf("handed %v: the result is carried out at the other end", got)
	}
}

// The mark of a person is on what TypedHere is set for, and what is said about the remote
// tells nobody its path.
func TestTheEnvelopeSaysWhoTypedAndForWhichBoard(t *testing.T) {
	_, ada, _ := memPair(t)
	tell(t, ada, "grace", AskInfo, "hi")
	all := history(t, ada)
	if m := all[len(all)-1]; !m.Typed || m.Remote != boardMark("board") {
		t.Errorf("%+v", m.Mail)
	}
	same := boardMark("github.com/BeMuCa/jaira")
	for board, want := range map[string]bool{"work/BeMuCa/jaira": true, "github.com/bemuca/JAIRA": true, "github.com/else/jaira": false, "BeMuCa/jaira": false} {
		if got := boardMark(board) == same; got != want {
			t.Errorf("%q is the same board: %v, want %v", board, got, want)
		}
	}
	for _, board := range []string{"/home/ada/x/r", "/home/ada/x/r", `C:\Users\ada\r`, "github.com/BeMuCa/jaira"} {
		if mark := boardMark(board); len(mark) != 16 || strings.Contains(mark, "ada") {
			t.Errorf("%q goes out as %q", board, mark)
		}
	}
	if boardMark("") != "" {
		t.Error("no remote has a mark")
	}
}
