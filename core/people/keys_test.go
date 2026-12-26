package people

import (
	"errors"
	"slices"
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

// jaira lists a computer's git name by itself. That line is joined to a person by
// alias and by rename; a line somebody gave a name of its own is not.
func TestALineOfKeysAloneCanBeJoined(t *testing.T) {
	const a, b = KeyPrefix + "v1.a", KeyPrefix + "v1.b"
	list := func() *List {
		return &List{People: []Person{{Name: "alex", Keys: []string{b}}, {Name: "Sascha", Aliases: []string{"s"}, Keys: []string{a}}}}
	}
	for how, join := range map[string]func(l *List) error{
		"alias":  func(l *List) error { _, err := l.Alias("s", "alex"); return err },
		"rename": func(l *List) error { return l.Rename("Sascha", "alex") },
	} {
		l := list()
		if err := join(l); err != nil {
			t.Fatalf("%s: %v", how, err)
		}
		if p := l.Find("alex"); len(l.People) != 1 || !l.Same("alex", "Sascha") || !slices.Equal(p.Keys, []string{a, b}) {
			t.Errorf("%s: %+v, want one person with both keys", how, l.People)
		}
	}
	l := list()
	if _, err := l.Alias("alex", "Sascha"); !errors.Is(err, ErrTaken) {
		t.Errorf("a line with an alias was joined: %v", err)
	}
}
