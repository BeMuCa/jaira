package textutil

import (
	"cmp"
	"strings"
)

// NaturalCompare orders strings the way people do: digits count as numbers, so
// "Ladder 2" comes before "Ladder 10", and case and accents do not matter.
// Strings that differ only in case or accents fall back to a plain comparison,
// which keeps the order total.
func NaturalCompare(a, b string) int {
	x, y := Fold(a), Fold(b)
	for x != "" && y != "" {
		if isDigit(x[0]) && isDigit(y[0]) {
			var nx, ny string
			nx, x = cutDigits(x)
			ny, y = cutDigits(y)
			if c := compareDigits(nx, ny); c != 0 {
				return c
			}
			continue
		}
		if x[0] != y[0] {
			return cmp.Compare(x[0], y[0])
		}
		x, y = x[1:], y[1:]
	}
	if c := cmp.Compare(len(x), len(y)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func cutDigits(s string) (digits, rest string) {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return s[:i], s[i:]
}

// compareDigits compares numbers of any length without converting them.
func compareDigits(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if c := cmp.Compare(len(a), len(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}
