package people

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// A key word stays on its person's line through every write, is no name of
// theirs, and an older jaira, which knows only aliases, keeps it as one.
func TestKeyWordsAreNoNames(t *testing.T) {
	const key, ok = KeyPrefix + "v1.age1x.Ab_-", EndorsePrefix + "v1.Zz.Yy"
	l := &List{}
	for i, want := range []bool{true, false} {
		if did, err := l.AddKey("ada", key); did != want || err != nil {
			t.Fatalf("add %d: %v, %v", i, did, err)
		}
	}
	if _, err := l.AddKey("ada", ok); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Alias("ada", "ada@example.test"); err != nil {
		t.Fatal(err)
	}
	if err := l.Rename("ada", "Ada L"); err != nil {
		t.Fatal(err)
	}
	p := Parse(l.Bytes()).Find("ada")
	if p == nil || p.Name != "Ada L" || !slices.Equal(p.Keys, []string{key, ok}) || !slices.Equal(p.Aliases, []string{"ada", "ada@example.test"}) {
		t.Fatalf("read back %+v from\n%s", p, l.Bytes())
	}
	if l.Find(key) != nil {
		t.Error("a key is a name")
	}
	if _, err := l.Alias("ada", key+"2"); !errors.Is(err, ErrBadName) {
		t.Errorf("a key as an alias: %v, want ErrBadName", err)
	}
	for _, bad := range []string{"", "name", key + ",x", key + ":x", key + " x", key + "\n"} {
		if _, err := l.AddKey("ada", bad); !errors.Is(err, ErrBadName) {
			t.Errorf("key %q: %v, want ErrBadName", bad, err)
		}
	}
}

// jaira lists a computer's git name with its key by itself. Nobody else takes that line to
// a person, by an alias or a rename: a key on a person's line reads their messages.
func TestALineOfKeysIsTakenByItsComputerOnly(t *testing.T) {
	const a, b = KeyPrefix + "v1.a", KeyPrefix + "v1.b"
	l := &List{People: []Person{{Name: "alex", Keys: []string{b}}, {Name: "Sascha", Aliases: []string{"s"}, Keys: []string{a}}}}
	before := string(l.Bytes())
	if err := l.Rename("Sascha", "alex"); !errors.Is(err, ErrTaken) {
		t.Errorf("a rename onto another line: %v, want ErrTaken", err)
	}
	if _, err := l.Alias("alex", "Sascha"); !errors.Is(err, ErrTaken) {
		t.Errorf("a line with an alias was joined: %v", err)
	}
	if _, err := l.Alias("s", "alex"); !errors.Is(err, ErrOtherKey) {
		t.Errorf("a line of keys was joined: %v", err)
	}
	if got := string(l.Bytes()); got != before {
		t.Errorf("the list changed:\n%s", got)
	}
	if _, err := l.Claim(Me{ID: "x", Git: "alex", Key: b}, "Sascha", Join); err != nil {
		t.Fatal(err)
	}
	if p := l.Find("alex"); len(l.People) != 1 || p.Name != "Sascha" || !slices.Equal(p.Keys, []string{a, b}) {
		t.Errorf("%+v, want one person with both keys", l.People)
	}
}

func TestFoldAgreesWithEqualFold(t *testing.T) {
	names := []string{"sascha", "SASCHA", "\u017fascha", "Kai", "\u212aai", "\u03a3", "\u03c3", "\u03c2", "Stra\u00dfe", "strasse", "\u00c4", "\u00e4", "\u0130", "i", ""}
	for _, x := range names {
		for _, y := range names {
			if (Fold(x) == Fold(y)) != strings.EqualFold(x, y) {
				t.Errorf("%q and %q: Fold %v, EqualFold %v", x, y, Fold(x) == Fold(y), strings.EqualFold(x, y))
			}
		}
	}
}
