// Package textutil holds small helpers for text: slugs, tables for the
// terminal, sorting the way people count, and plurals.
package textutil

import (
	"strings"
	"unicode"
)

// folds spells out the letters people in the neighbourhood type most often and
// that have no plain counterpart by just dropping an accent.
var folds = strings.NewReplacer(
	"ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss",
	"é", "e", "è", "e", "ê", "e", "á", "a", "à", "a", "â", "a",
	"ó", "o", "ò", "o", "ô", "o", "í", "i", "ú", "u", "ç", "c", "ñ", "n",
	"ø", "oe", "å", "aa", "æ", "ae",
)

// Slug turns s into lower case words joined by dashes: "Bohrer & Bits" becomes
// "bohrer-bits". Letters outside a-z that have no replacement are dropped.
func Slug(s string) string {
	s = folds.Replace(strings.ToLower(s))
	var b strings.Builder
	gap := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if gap && b.Len() > 0 {
				b.WriteByte('-')
			}
			gap = false
			b.WriteRune(r)
			continue
		}
		gap = true
	}
	return b.String()
}

// Fold prepares s for a search that ignores case, accents and repeated spaces.
func Fold(s string) string {
	return strings.Join(strings.Fields(folds.Replace(strings.ToLower(s))), " ")
}

// ContainsAll reports whether every word of query occurs in text, in any order.
func ContainsAll(text, query string) bool {
	text = Fold(text)
	for _, word := range strings.Fields(Fold(query)) {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

// HasControl reports whether s contains control characters, line breaks
// included.
func HasControl(s string) bool {
	return strings.IndexFunc(s, unicode.IsControl) >= 0
}
