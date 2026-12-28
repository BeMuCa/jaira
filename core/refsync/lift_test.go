package refsync

import (
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// The state a file was made from is nearer than the one before it and the one after.
func TestApart(t *testing.T) {
	doc := func(fields, body string) *ticket.Doc {
		d, err := ticket.ParseDoc([]byte("---\nid: X\n" + fields + "---\n\n" + body))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	for name, c := range map[string]struct{ before, from, after, file *ticket.Doc }{
		"a tick":  {doc("", "- [ ] a\n"), doc("", "- [ ] a\n- [ ] b\n"), doc("", "- [x] a\n  proof: p\n- [ ] b\n"), doc("", "- [ ] a\n- [x] b\n  proof: q\n")},
		"a field": {doc("goal: one\n", "n\n"), doc("goal: one\n", "n\nm\n"), doc("goal: three\n", "n\nm\no\n"), doc("goal: two\n", "n\nm\n")},
		"a stamp": {doc("updated-at: 1\n", ""), doc("updated-at: 2\n", "n\n"), doc("updated-at: 3\n", "n\nm\n"), doc("updated-at: 4\n", "n\no\n")},
	} {
		if b, f, a := apart(c.before, c.file), apart(c.from, c.file), apart(c.after, c.file); f >= b || f >= a {
			t.Errorf("%s: before %d, from %d, after %d", name, b, f, a)
		}
	}
}

// Every change of a side that the merge does not say is found, and no other one.
func TestLacks(t *testing.T) {
	doc := func(entry string) *ticket.Doc {
		d, err := ticket.ParseDoc([]byte("---\nid: X\n" + entry + "---\n\n"))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	for _, c := range []struct {
		name, base, side, merged string
		sure, want               bool
	}{
		{"unchanged", "k: a\n", "k: a\n", "k: b\n", true, false},
		{"unchanged, base not sure", "k: a\n", "k: a\n", "k: b\n", false, true},
		{"it stands", "k: a\n", "k: b\n", "k: b\n", true, false},
		{"another value", "k: a\n", "k: b\n", "k: c\n", true, true},
		{"emptied", "k: a\n", "k: \"\"\n", "k: c\n", true, true},
		{"taken out", "k: a\n", "", "k: c\n", true, true},
		{"never had one", "k: \"\"\n", "", "k: c\n", false, false},
		{"another item", "k: [a]\n", "k: [a, b]\n", "k: [a, b, c]\n", true, false},
		{"an item gone", "k: [a]\n", "k: [a, b]\n", "k: [a, c]\n", true, true},
		{"an item is back", "k: [a, b]\n", "k: [b]\n", "k: [a, b, c]\n", true, true},
		{"all items are back", "k: [a]\n", "k: []\n", "k: [a, c]\n", true, true},
		{"items over lines", "k: [a]\n", "k:\n  - a\n  - b\n", "k: [b, a, c]\n", true, false},
		{"maps", "k:\n  - {u: a}\n", "k:\n  - {u: b}\n", "k:\n  - {u: c}\n", true, true},
		{"maps over lines", "k:\n  - u: a\n", "k:\n  - u: b\n", "k:\n  - u: c\n", true, true},
		{"a comment", "k: [a]\n", "k: [a] # why\n", "k: [a, c]\n", true, true},
	} {
		if got := lacks("k", doc(c.side), doc(c.merged), doc(c.base), c.sure); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}
