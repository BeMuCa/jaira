package inbox

import (
	"errors"
	"slices"
	"testing"

	"github.com/BeMuCa/jaira/core/people"
)

// An agent in the same clone is not told about the person's own line, and takes no
// word of it away from them.
func TestAnAgentLeavesTheOwnLineNotice(t *testing.T) {
	b := newMemBoard(t)
	one := b.computer("one", "ada")
	publish(t, one)
	one.Held = func() []string { return nil }
	says := func(x *Box) bool {
		return slices.ContainsFunc(receive(t, x), func(e Entry) bool { return e.Kind == OwnLine })
	}
	if !says(one) {
		t.Fatal("no notice to begin with")
	}
	agent := *one
	agent.Agent = true
	if !says(&agent) {
		t.Error("an agent's fetch took the notice away")
	}
}

// A line with this computer's key on it, called by a name not held here, gets no
// other key counted just for being seen first.
func TestAKeyBesideThisComputersOwnWaits(t *testing.T) {
	b := newMemBoard(t)
	one, two := b.computer("one", "ada"), b.computer("two", "ada")
	publish(t, one)
	publish(t, two)
	fetch(t, one)
	fp := fingerprintOf(t, two)
	editList(t, one, func(l *people.List) { _ = l.Rename("ada", "lovelace") })
	// A clone that knows nobody yet.
	one.Dir, one.Me, one.Held = t.TempDir(), []string{"lovelace", "ada"}, func() []string { return []string{"ada"} }
	keys, err := one.Keys("lovelace")
	if err != nil || !slices.ContainsFunc(keys, func(k PersonKey) bool { return k.Fingerprint == fp && !k.Confirmed }) {
		t.Errorf("keys %+v, %v; want the other one to wait", keys, err)
	}
}

func TestTrustOwnWithThisComputersKeyChangesNothing(t *testing.T) {
	b := newMemBoard(t)
	one := b.computer("one", "ada")
	publish(t, one)
	if _, err := one.Confirm("ada", fingerprintOf(t, one), true, func(string) { t.Error("told as if it were done") }); !errors.Is(err, ErrThisComputer) {
		t.Errorf("trust --own of this computer: %v", err)
	}
}

// What the disowned key has signed is named: it may count only because of it.
func TestADisownedKeyNamesWhatItSigned(t *testing.T) {
	b := newMemBoard(t)
	one, two, three := b.computer("one", "ada"), b.computer("two", "ada"), b.computer("three", "ada")
	for _, x := range []*Box{one, two, three} {
		publish(t, x)
	}
	fetch(t, two)
	if _, err := two.Confirm("ada", fingerprintOf(t, three), true, nil); err != nil {
		t.Fatal(err)
	}
	fetch(t, one)
	if _, err := one.Confirm("ada", fingerprintOf(t, two), true, nil); err != nil {
		t.Fatal(err)
	}
	receive(t, one)
	_, _, signed, err := one.Disown(fingerprintOf(t, two))
	if err != nil || !slices.Equal(signed, []string{fingerprintOf(t, three)}) {
		t.Errorf("signed %v, %v; want the third computer", signed, err)
	}
}

func TestADeletedAnswerStillAnswersTheQuestion(t *testing.T) {
	b, ada, grace := memPair(t)
	a := desk(t, grace)
	key := tell(t, ada, "grace", AskQuestion, "Готов ли AHVD53?")
	if got := next(t, b, a, "s1"); len(got) != 1 {
		t.Fatalf("handed %v", got)
	}
	_, sent, err := a.Reply(key, "Yes, AHVD53 is in signoff.")
	if err != nil {
		t.Fatal(err)
	}
	if found, err := Forget(grace.Home, sent.Key); !found || err != nil {
		t.Fatalf("forget: %v, %v", found, err)
	}
	if _, _, err := a.Reply(key, "Yes, it is."); !errors.Is(err, ErrReplied) {
		t.Errorf("a second reply after the first was deleted: %v", err)
	}
}

// A command to paste takes a name and a fingerprint as one argument each.
func TestACommandToPasteTakesOneWordPerArgument(t *testing.T) {
	if got, want := TrustCommand("Ada L", " ab12 cd34 "), "jaira people trust -- 'Ada L' ab12-cd34"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	if got, want := UnaliasCommand("Ada L", "o'n"), `jaira people unalias -- 'Ada L' 'o'\''n'`; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// The way the answer to 'trust --own' gives for a name with another's key: once the
// name is off the line, the key counts.
func TestTakingTheNameOffMakesTheOwnKeyCount(t *testing.T) {
	b := newMemBoard(t)
	eve, one, two := b.computer("eve", "eve"), b.computer("one", "ada"), b.computer("two", "ada")
	for _, x := range []*Box{eve, one, two} {
		publish(t, x)
	}
	receive(t, one)
	editList(t, one, func(l *people.List) {
		l.Find("ada").Aliases = []string{"eve"}
		l.People = slices.DeleteFunc(l.People, func(p people.Person) bool { return p.Name == "eve" })
	})
	fp := fingerprintOf(t, two)
	done, err := one.Confirm("ada", fp, true, nil)
	if err != nil || !slices.Equal(done.Against, []string{"eve"}) {
		t.Fatalf("against %v, %v; want eve", done.Against, err)
	}
	editList(t, one, func(l *people.List) { l.Find("ada").Aliases = nil })
	if done, err = one.Confirm("ada", fp, true, nil); err != nil || len(done.Against) != 0 {
		t.Errorf("after taking it off: %v, %v", done.Against, err)
	}
}
