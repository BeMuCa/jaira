package inbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/people"
)

// ownRecord is what the clone of x remembers as the keys of the user's computers.
func ownRecord(t *testing.T, x *Box) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(x.Dir, KnownKeysFile))
	if err != nil {
		t.Fatal(err)
	}
	var f knownFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f.Mine
}

func editList(t *testing.T, x *Box, edit func(l *people.List)) {
	t.Helper()
	fetch(t, x)
	if _, _, err := people.Update(x.Repo, func(l *people.List) (bool, error) { edit(l); return true, nil }); err != nil {
		t.Fatal(err)
	}
}

// signatures counts the ones on the people list.
func signatures(t *testing.T, x *Box) int {
	t.Helper()
	l, err := people.Load(x.Repo)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, p := range l.People {
		for _, w := range p.Keys {
			if strings.HasPrefix(w, people.EndorsePrefix) {
				n++
			}
		}
	}
	return n
}

// Whose line a key is on does not follow from what the list says about the user: a
// key is taken as one of their computers' and signed only with the switch, and only on
// a line that a name held on this computer leads to.
func TestAnOwnComputerTakesTheSwitchAndTheOwnLine(t *testing.T) {
	const id = "id=0123456789abcdef"
	for _, c := range []struct {
		name string
		edit func(l *people.List)
		me   []string // the names the list gives the user after the edit
		line string   // the one the key is on
		met  bool     // eve's line was seen before the edit
		// what a Confirm says without the switch and with it
		without, with error
	}{
		{"another computer of hers", func(*people.List) {}, []string{"grace"}, "grace", true, ErrOwnLine, nil},
		{"her line renamed", func(l *people.List) { _ = l.Rename("grace", "hopper") }, []string{"hopper", "grace"}, "hopper", true, ErrOwnLine, nil},
		{"a colleague's line", func(*people.List) {}, []string{"grace"}, "eve", true, nil, ErrNotOwnLine},
		{"with her id", func(l *people.List) { l.Find("eve").Tokens = []string{id} }, []string{"eve"}, "eve", true, nil, ErrNotOwnLine},
		{"with her id, never seen before", func(l *people.List) { l.Find("eve").Tokens = []string{id} }, []string{"eve"}, "eve", false, nil, ErrNotOwnLine},
		{"with her name, hers gone", func(l *people.List) {
			l.People = slices.DeleteFunc(l.People, func(p people.Person) bool { return p.Name == "grace" })
			l.Find("eve").Aliases = []string{"grace"}
		}, []string{"eve", "grace"}, "eve", true, nil, ErrNotOwnLine},
		{"with her name, hers there", func(l *people.List) { l.Find("eve").Aliases = []string{"grace"} }, []string{"grace"}, "eve", true, nil, ErrNotOwnLine},
		{"with her name, known without a key", func(l *people.List) {
			l.People = slices.DeleteFunc(l.People, func(p people.Person) bool { return p.Name == "grace" })
			l.Find("eve").Aliases = []string{"grace"}
		}, []string{"eve", "grace"}, "eve", true, nil, ErrNotOwnLine},
		{"with her name, after hers had eve's, known without a key", func(l *people.List) {
			l.People = []people.Person{{Name: "eve", Aliases: []string{"grace"}}}
		}, []string{"eve", "grace"}, "eve", true, nil, ErrNotOwnLine},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := newMemBoard(t)
			eve, grace := b.computer("eve", "eve"), b.computer("grace", "grace")
			grace.Held = func() []string { return []string{"grace"} }
			publish(t, grace)
			if strings.HasSuffix(c.name, "without a key") {
				editList(t, eve, func(l *people.List) { l.People = append(l.People, people.Person{Name: "eve"}) })
			} else {
				publish(t, eve)
			}
			if c.met {
				receive(t, grace)
			}
			if strings.Contains(c.name, "after hers had eve's") {
				grace.Me = []string{"grace", "eve"}
				editList(t, grace, func(l *people.List) {
					l.People = slices.DeleteFunc(l.People, func(p people.Person) bool { return p.Name == "eve" })
					l.Find("grace").Aliases = []string{"eve"}
				})
				publish(t, grace)
				receive(t, grace)
				// Nor does the key of another computer of hers, or taking it back, make the name hers.
				second := b.computer("second", "grace")
				publish(t, second)
				fetch(t, grace)
				fp := fingerprintOf(t, second)
				for _, name := range []string{"grace", "eve"} {
					if done, err := grace.Confirm(name, fp, true, nil); err != nil || len(done.Against) != 0 {
						t.Fatalf("confirm for %s: %+v, %v", name, done, err)
					}
				}
				if _, others, err := grace.MyKeys(); err != nil || len(others) != 1 {
					t.Fatalf("her other computers: %v, %v; want one", others, err)
				}
				if _, err := grace.Disown(fp); err != nil {
					t.Fatal(err)
				}
			}
			editList(t, grace, c.edit)
			grace.Me = c.me
			for range 2 { // her key goes onto the line the list calls hers, and is read there
				publish(t, grace)
				for _, e := range receive(t, grace) {
					if strings.Contains(e.Text, fingerprintOf(t, grace)) {
						t.Errorf("told of this computer's own key: %+v", e)
					}
				}
			}
			next := b.computer("next", c.line)
			publish(t, next)
			fetch(t, grace)
			fp := fingerprintOf(t, next)

			for _, own := range []bool{false, true} {
				want := c.without
				if own {
					want = c.with
				}
				told := false
				done, err := grace.Confirm(c.line, fp, own, func(person string) {
					told = true
					if person != c.line || len(ownRecord(t, grace)) != 0 || signatures(t, grace) != 0 {
						t.Errorf("own %v: told of %s, after something was done", own, person)
					}
				})
				if !errors.Is(err, want) || told != (want == nil) {
					t.Errorf("own %v: %v, told %v; want %v", own, err, told, want)
				}
				if signs := own && want == nil; done.Signed != signs || (signatures(t, grace) > 0) != signs || (len(ownRecord(t, grace)) > 0) != signs {
					t.Errorf("own %v: %+v, %d signatures, own keys %v", own, done, signatures(t, grace), ownRecord(t, grace))
				}
			}
			_, others, err := grace.MyKeys()
			if err != nil || (len(others) > 0) != (c.with == nil) {
				t.Errorf("her other computers: %v, %v", others, err)
			}
		})
	}
}

// What counted as an own computer before there was a switch is named in the inbox,
// once; what was confirmed with the switch is not.
func TestKeysThatCountAsOwnAreShownOnce(t *testing.T) {
	b := newMemBoard(t)
	one, two := b.computer("one", "ada"), b.computer("two", "ada")
	publish(t, one)
	publish(t, two)
	fetch(t, one)
	fp := fingerprintOf(t, two)
	if _, err := one.Confirm("ada", fp, true, nil); err != nil {
		t.Fatal(err)
	}
	if es := newcomers(t, one); len(es) != 0 {
		t.Fatalf("entries %+v after the switch, want none", es)
	}
	// The record as jaira 0.8.4 left it.
	path := filepath.Join(one.Dir, KnownKeysFile)
	var f knownFile
	raw, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(raw, &f)
	}
	if err != nil {
		t.Fatal(err)
	}
	f.Shown = nil
	if raw, err = json.Marshal(f); err == nil {
		err = os.WriteFile(path, raw, 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
	es := newcomers(t, one)
	if len(es) != 1 || !strings.Contains(es[0].Text, fp) {
		t.Fatalf("entries %+v, want one that names %s", es, fp)
	}
	if err := putFile(filepath.Join(one.Dir, FileName), nil); err != nil {
		t.Fatal(err)
	}
	if es := newcomers(t, one); len(es) != 0 {
		t.Errorf("entries %+v, want it said once", es)
	}
}

// A key the user says is not theirs stops counting as their computer's, on every line
// of theirs and under every name, and only the switch brings it back.
func TestADisownedKeyStaysOut(t *testing.T) {
	b := newMemBoard(t)
	one, two := b.computer("one", "ada"), b.computer("two", "ada")
	publish(t, one)
	publish(t, two)
	fetch(t, one)
	fp := fingerprintOf(t, two)
	mine := func() int {
		t.Helper()
		fetch(t, one)
		_, others, err := one.MyKeys()
		if err != nil {
			t.Fatal(err)
		}
		return len(others)
	}
	if _, err := one.Confirm("ada", fp, true, nil); err != nil {
		t.Fatal(err)
	}
	// The same computer on a second line of hers is one computer.
	one.Me = []string{"ada", "ada-work"}
	var before people.Person
	editList(t, one, func(l *people.List) {
		before = *l.Find("ada")
		before.Keys = slices.Clone(before.Keys)
		l.People = append(l.People, people.Person{Name: "ada-work", Keys: slices.Clone(before.Keys)})
	})
	if n := mine(); n != 1 {
		t.Fatalf("%d other computers, want the one", n)
	}

	if off, err := one.Disown(fp); err != nil || !off {
		t.Fatalf("Disown: %v, %v", off, err)
	}
	if n, s := mine(), signatures(t, one); n != 0 || s != 0 {
		t.Errorf("%d other computers and %d signatures left", n, s)
	}
	for name, edit := range map[string]func(l *people.List){
		"its words are back":      func(l *people.List) { l.Find("ada").Keys = slices.Clone(before.Keys) },
		"and the line is renamed": func(l *people.List) { _ = l.Rename("ada", "lovelace") },
	} {
		editList(t, one, edit)
		if n := mine(); n != 0 {
			t.Errorf("%s: it counts again", name)
		}
	}
	if _, err := one.Confirm("ada", fp, true, nil); err != nil || mine() != 1 {
		t.Errorf("confirmed again with the switch: %v", err)
	}
	if _, err := one.Disown(fingerprintOf(t, one)); !errors.Is(err, ErrThisComputer) {
		t.Errorf("this computer's key: %v", err)
	}
	if _, err := one.Disown("0000"); !errors.Is(err, ErrNoSuchKey) {
		t.Errorf("a key nobody has: %v", err)
	}
}

// Whatever the list says in between, in any order: a name known as somebody else's
// without a key never becomes the user's, and a computer the user confirmed, or one that
// signed another, counts whenever their honest line stands there. steps are drawn from a
// fixed seed.
func TestNoOrderOfEditsMakesAForeignNameOwn(t *testing.T) {
	m := func() *machine {
		t.Helper()
		x, err := ensureMachine(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	one, two, three := m(), m(), m()
	keys := []string{one.key().Word, two.key().Word, three.key().Word, one.endorse(two.key()), two.endorse(three.key())}
	names := []string{"grace", "eve", "work", "zoe"}
	rnd := rand.New(rand.NewPCG(1, 2))
	for story := range 300 {
		b := &Box{Me: names, Held: func() []string { return []string{"grace"} }}
		eve := lower("eve")
		k := &known{keys: map[string][]string{eve: {}}, theirs: []string{eve}, own: one.key().Word, held: b.held}
		k.confirmOwn(&people.Person{Name: "grace"}, two.key())
		read := func(l *people.List) (counts int) {
			for i := range l.People {
				p := &l.People[i]
				mine := b.owned(l, k, p)
				k.meet(namesOf(standing(l, p)), mine)
				good, _ := k.keysOf(standing(l, p), mine)
				if mine {
					counts = max(counts, len(good))
				}
			}
			return counts
		}
		for range 6 {
			l := &people.List{}
			left := slices.Clone(names)
			rnd.Shuffle(len(left), func(i, j int) { left[i], left[j] = left[j], left[i] })
			for len(left) > 0 {
				n := 1 + rnd.IntN(len(left))
				p := people.Person{Name: left[0], Aliases: left[1:n]}
				for _, w := range keys {
					if rnd.IntN(3) > 0 {
						p.Keys = append(p.Keys, w)
					}
				}
				l.People, left = append(l.People, p), left[n:]
			}
			read(l)
			// What the commands do on the user's own lines, in between.
			for i := range l.People {
				p := standing(l, &l.People[i])
				if !b.owned(l, k, &l.People[i]) {
					continue
				}
				key := []*machine{two, three}[rnd.IntN(2)].key()
				switch rnd.IntN(4) {
				case 0:
					k.accept(p, one.key()) // publishKey
				case 1:
					k.confirmOwn(p, key)
				case 2:
					before := slices.Clone(k.keys[eve])
					k.disown(key.Word, namesOf(p))
					if !slices.Equal(before, k.keys[eve]) || slices.Contains(k.keys[lower("grace")], key.Word) {
						t.Fatalf("story %d: disowned %s: eve had %q, record %q", story, key.Fingerprint(), before, k.keys)
					}
				}
			}
			if slices.ContainsFunc(l.People, func(p people.Person) bool { return p.Name == "eve" && b.owned(l, k, l.Find("eve")) }) {
				t.Fatalf("story %d: the line of eve is the user's: %+v", story, l.People)
			}
			if !k.others(eve) {
				t.Fatalf("story %d: eve is not somebody else's any more: %q after %+v", story, k.keys[eve], l.People)
			}
		}
		for _, x := range []*machine{two, three} {
			k.confirmOwn(&people.Person{Name: "grace"}, x.key())
			k.confirm("grace", x.key())
		}
		if n := read(&people.List{People: []people.Person{{Name: "grace", Keys: keys}}}); n != 3 {
			t.Fatalf("story %d: %d of her 3 computers count on her own line, record %q", story, n, k.keys)
		}
	}
}

// A record of jaira 0.8.4 has no word about whose the names are; the keys tell.
func TestAnOlderRecordTellsWhoseTheNamesAre(t *testing.T) {
	b := newMemBoard(t)
	eve, grace := b.computer("eve", "eve"), b.computer("grace", "grace")
	grace.Held = func() []string { return []string{"grace"} }
	publish(t, grace)
	publish(t, eve)
	editList(t, eve, func(l *people.List) { l.People = append(l.People, people.Person{Name: "zoe"}) })
	receive(t, grace)
	path := filepath.Join(grace.Dir, KnownKeysFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var old map[string]any
	if err := json.Unmarshal(raw, &old); err != nil {
		t.Fatal(err)
	}
	before := old["names_of_others"]
	delete(old, "names_of_others")
	if raw, err = json.Marshal(old); err == nil {
		err = os.WriteFile(path, raw, 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
	editList(t, eve, func(l *people.List) {
		l.People = slices.DeleteFunc(l.People, func(p people.Person) bool { return p.Name != "zoe" })
		l.People[0].Aliases = []string{"grace"}
	})
	grace.Me = []string{"zoe", "grace"}
	bot := *grace
	bot.Agent, bot.Me, bot.Held = "bot", []string{"bot"}, func() []string { return []string{"bot"} }
	receive(t, &bot) // an agent is the first to read it
	receive(t, grace)
	if raw, err = os.ReadFile(path); err != nil {
		t.Fatal(err)
	}
	var now knownFile
	if err := json.Unmarshal(raw, &now); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"eve", "zoe"} {
		if !slices.Contains(now.Theirs, lower(n)) {
			t.Errorf("%s is not somebody else's: %q, before %v", n, now.Theirs, before)
		}
	}
	next := b.computer("next", "zoe")
	publish(t, next)
	fetch(t, grace)
	if _, err := grace.Confirm("zoe", fingerprintOf(t, next), true, nil); !errors.Is(err, ErrNotOwnLine) {
		t.Errorf("--own on the line of zoe: %v", err)
	}
}

// Who acts in the clone changes, as with JAIRA_USER for an agent: what one reads as
// somebody else's name is not so for the other, and each keeps what they know.
func TestWhoseANameIsHoldsForWhoReadsIt(t *testing.T) {
	b := newMemBoard(t)
	eve, one, two := b.computer("eve", "eve"), b.computer("one", "ada"), b.computer("two", "ada")
	one.Me, one.Held = []string{"ada", "Ada L"}, func() []string { return []string{"Ada L"} }
	editList(t, one, func(l *people.List) {
		l.People = append(l.People, people.Person{Name: "ada", Aliases: []string{"Ada L"}}, people.Person{Name: "zoe"})
	})
	publish(t, one)
	publish(t, two)
	publish(t, eve)
	bot := *one
	bot.Agent, bot.Me, bot.Held = "bot", []string{"bot"}, func() []string { return []string{"bot"} }
	receive(t, &bot)
	fetch(t, one)
	fp := fingerprintOf(t, two)
	if _, err := one.Confirm("ada", fp, true, nil); err != nil {
		t.Fatal(err)
	}
	receive(t, &bot)
	if _, others, err := one.MyKeys(); err != nil || len(others) != 1 {
		t.Errorf("after the agent read the list: %v, %v; want one other computer", others, err)
	}
	// What she knew before the agent came still holds.
	editList(t, eve, func(l *people.List) {
		l.People = slices.DeleteFunc(l.People, func(p people.Person) bool { return p.Name == "ada" })
		l.Find("zoe").Aliases = []string{"Ada L"}
	})
	// Another git name is still her: it takes nothing of that away.
	one.Me, one.Held = []string{"zoe", "Ada L"}, func() []string { return []string{"Ada Lovelace", "Ada L"} }
	next := b.computer("next", "zoe")
	publish(t, next)
	fetch(t, one)
	if _, err := one.Confirm("zoe", fingerprintOf(t, next), true, nil); !errors.Is(err, ErrNotOwnLine) {
		t.Errorf("--own on the line of zoe: %v", err)
	}
}

// The key of a computer of the user's is not confirmed as somebody else's: that would
// be said and not hold.
func TestAnOwnKeyIsNotConfirmedForSomebodyElse(t *testing.T) {
	b := newMemBoard(t)
	one, two := b.computer("one", "ada"), b.computer("two", "ada")
	publish(t, one)
	publish(t, two)
	fetch(t, one)
	fp := fingerprintOf(t, two)
	if _, err := one.Confirm("ada", fp, true, nil); err != nil {
		t.Fatal(err)
	}
	editList(t, one, func(l *people.List) {
		l.People = append(l.People, people.Person{Name: "work", Keys: slices.Clone(l.Find("ada").Keys)})
	})
	receive(t, one)
	for x, want := range map[*Box]error{one: ErrThisComputer, two: ErrOwnKey} {
		if _, err := one.Confirm("work", fingerprintOf(t, x), false, func(string) { t.Error("told as if it were done") }); !errors.Is(err, want) {
			t.Errorf("confirm for work: %v, want %v", err, want)
		}
	}
	if _, err := one.Disown(fp); err != nil {
		t.Fatal(err)
	}
	if _, err := one.Confirm("work", fp, false, nil); err != nil {
		t.Errorf("after it was disowned: %v", err)
	}
	keys, err := one.Keys("work")
	if err != nil || !slices.ContainsFunc(keys, func(k PersonKey) bool { return k.Fingerprint == fp && k.Confirmed }) {
		t.Errorf("keys %+v, %v; want it confirmed", keys, err)
	}
}

// What anybody who acts in the clone knows as somebody else's name holds for the others
// too, in every order of the person and agents.
func TestWhoReadsFirstKnowsWhatTheCloneKnows(t *testing.T) {
	orders := [][2]string{{"", ""}, {"", "grace"}, {"grace", ""}, {"bot", "grace"}, {"bot", ""}}
	for i := range 2 * len(orders) {
		c, early := orders[i/2], i%2 == 1
		t.Run(fmt.Sprintf("%s then %s, both there before %v", c[0], c[1], early), func(t *testing.T) {
			b := newMemBoard(t)
			eve, grace := b.computer("eve", "eve"), b.computer("grace", "grace")
			publish(t, eve)
			as := func(agent string, me ...string) *Box {
				x := *grace
				x.Agent, x.Me = agent, me
				x.Held = func() []string { return me[len(me)-1:] }
				return &x
			}
			first := c[0]
			if first == "" {
				first = "grace"
			}
			if early { // both have read the clone before the name came
				receive(t, as(c[0], first))
				receive(t, as(c[1], "grace"))
			}
			editList(t, eve, func(l *people.List) { l.People = append(l.People, people.Person{Name: "zoe"}) })
			receive(t, as(c[0], first))
			editList(t, eve, func(l *people.List) {
				l.People = []people.Person{{Name: "zoe", Aliases: []string{"grace"}}}
			})
			next := b.computer("next", "zoe")
			publish(t, next)
			then := as(c[1], "zoe", "grace")
			fetch(t, then)
			if _, err := then.Confirm("zoe", fingerprintOf(t, next), true, nil); !errors.Is(err, ErrNotOwnLine) {
				t.Errorf("--own on the line of zoe: %v", err)
			}
			// If she is zoe, telling this computer so is the way.
			then.Held = func() []string { return []string{"grace", "zoe"} }
			if _, err := then.Confirm("zoe", fingerprintOf(t, next), true, nil); err != nil {
				t.Errorf("once the name is held: %v", err)
			}
		})
	}
}
