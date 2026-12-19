package edit

import (
	"errors"
	"testing"
)

// One check for every text a write takes: what a ticket file cannot hold is
// refused as usage, a CR in either form is folded to LF, and tab and newline
// stay.
func TestCleanText(t *testing.T) {
	for _, tc := range []struct {
		name, in, want string
		refused        bool
	}{
		{name: "plain", in: "plain", want: "plain"},
		{name: "tab and newline", in: "a\tb\nc", want: "a\tb\nc"},
		{name: "crlf", in: "a\r\nb", want: "a\nb"},
		{name: "lone cr", in: "a\rb", want: "a\nb"},
		{name: "umlauts", in: "äöü ß", want: "äöü ß"},
		{name: "nul", in: "a\x00b", refused: true},
		{name: "bell", in: "a\x07b", refused: true},
		{name: "escape", in: "a\x1bb", refused: true},
		{name: "delete", in: "a\x7fb", refused: true},
		{name: "c1 control", in: "a\u0085b", refused: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CleanText("the note", tc.in)
			var r *Refusal
			if tc.refused {
				if !errors.As(err, &r) || r.Kind != Usage || r.Reason != "bad_text" {
					t.Fatalf("CleanText(%q) = %q, %v; want a bad_text usage refusal", tc.in, got, err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("CleanText(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
			}
		})
	}
}
