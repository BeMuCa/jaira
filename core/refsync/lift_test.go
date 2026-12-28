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
