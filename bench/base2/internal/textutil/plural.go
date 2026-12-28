package textutil

import (
	"strconv"
	"strings"
)

// Plural returns "1 loan", "2 loans", "0 loans". Words ending in -y after a
// consonant and the usual hissing endings are handled; nothing else the program
// counts is irregular.
func Plural(n int, noun string) string {
	if n != 1 {
		noun = pluralOf(noun)
	}
	return strconv.Itoa(n) + " " + noun
}

func pluralOf(noun string) string {
	for _, end := range []string{"s", "x", "ch", "sh"} {
		if strings.HasSuffix(noun, end) {
			return noun + "es"
		}
	}
	if stem, ok := strings.CutSuffix(noun, "y"); ok && stem != "" && !strings.ContainsAny(stem[len(stem)-1:], "aeiou") {
		return stem + "ies"
	}
	return noun + "s"
}

// Truncate shortens s to at most n characters and marks the cut with "...".
func Truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n <= 3 {
		return string(r[:n])
	}
	return strings.TrimRight(string(r[:n-3]), " ") + "..."
}
