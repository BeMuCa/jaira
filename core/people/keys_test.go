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
