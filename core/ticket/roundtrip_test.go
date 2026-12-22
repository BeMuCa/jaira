package ticket

import (
	"strings"
	"testing"
)

// The class: a one-line value reads back as it was written, or is refused. It
// is never changed on the way.
func oneLineValues() []string {
	out := []string{
		"a\tb", "\tab", "ab\t", "\t", "a \t b", "a\t#b",
		"- item", "? item", "-", "?", "- ", "? ", "-x", "?x", "a - b", ": x", "<<", "< x", "= x", "=", "...", "---", "--- x", "... x",
		"007", "1", "-1", "+1.5", "1e3", "0x1F", "0o17", "0b1", "1_000", ".5", ".inf", "-.Inf", ".nan", "1:30",
		"true", "True", "NULL", "Null", "~", "y", "n", "Yes", "2026-12-22", "2026-12-22T10:00:00Z",
		"a  b", " a", "a ", "it's", `say "x"`, `back\slash`, `"`, `'`, "'x", `\`, "a\u00a0", "\u00a0a", "a\u3000b", "\u00e4\u00f6\U0001F389",
		"a\u0085b", "a\u2028b", "a\u2029b", "\ufeffa", "a\x7fb", "a\u009fb",
	}
	for _, c := range "-?:,[]{}#&*!|>'\"%@`~<=.+" {
		out = append(out, string(c), string(c)+"x", string(c)+" x", "x "+string(c), "x"+string(c))
	}
	for r := rune(0); r < 0x20; r++ {
		if r != '\n' && r != '\r' {
			out = append(out, "a"+string(r)+"b", string(r)+"a", "a"+string(r), string(r))
		}
	}
	return out
}

func TestOneLineValueRoundTrips(t *testing.T) {
	// Each writer: a new key, and a splice over a bare, a double-quoted and a
	// single-quoted value, with a comment behind it that must stay.
	for _, before := range []string{"other: x", "k: old # why", `k: "old" # why`, "k: 'old' # why"} {
		for _, v := range oneLineValues() {
			d := &Doc{fm: before}
			if err := d.SetScalar("k", v); err != nil {
				t.Errorf("%q over %q: %v", v, before, err)
				continue
			}
			got, _, err := d.Scalar("k")
			if err != nil || got != v {
				t.Errorf("%q over %q: wrote %q, read %q (%v)", v, before, d.fm, got, err)
				continue
			}
			if strings.Contains(before, "# why") && !strings.HasSuffix(d.fm, "# why") {
				t.Errorf("%q over %q: comment lost: %q", v, before, d.fm)
			}
			// And once more over what was just written.
			if err := d.SetScalar("k", "next"); err != nil {
				t.Errorf("%q over %q: second write: %v", v, before, err)
			} else if got, _, err := d.Scalar("k"); err != nil || got != "next" {
				t.Errorf("%q over %q: second write reads %q (%v)", v, before, got, err)
			}
		}
	}
	for _, v := range oneLineValues() {
		d := &Doc{fm: "other: x"}
		if err := d.SetList("k", []string{v, "z"}); err != nil {
			t.Errorf("list %q: %v", v, err)
		} else if got, err := d.List("k"); err != nil || len(got) != 2 || got[0] != v {
			t.Errorf("list %q: wrote %q, read %q (%v)", v, d.fm, got, err)
		}
	}
}

// What was written bare before the read check stays bare, byte for byte.
func TestBareValuesStayBare(t *testing.T) {
	for _, v := range []string{"plain words", "a - b", "-x", "?x", "- is not at the start -"[2:], "x?", "a=b", "<tag", "y", "2026-12-22", "0x1F", "\u00e4\u00f6 \U0001F389", "back\\slash", "v1.2.3"} {
		if got := encodeScalar(v); got != v {
			t.Errorf("encodeScalar(%q) = %q, want it bare", v, got)
		}
	}
}
