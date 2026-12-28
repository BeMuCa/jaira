package model

import (
	"fmt"
	"strconv"
	"strings"
)

// maxCents keeps amounts far away from any overflow when they are multiplied
// with days.
const maxCents = 100_000_00

// FormatMoney writes an amount of cents as "12.50".
func FormatMoney(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

// ParseMoney reads "12.50", "12.5", "12" or "12,50" as cents. Amounts are never
// negative and have at most two decimals.
func ParseMoney(s string) (int64, error) {
	bad := fmt.Errorf("not an amount: %q (want 12.50)", s)
	whole, frac, hasFrac := strings.Cut(strings.Replace(strings.TrimSpace(s), ",", ".", 1), ".")
	if !allDigits(whole) || (hasFrac && (!allDigits(frac) || len(frac) > 2)) {
		return 0, bad
	}
	if len(frac) == 1 {
		frac += "0"
	}
	if frac == "" {
		frac = "00"
	}
	cents, err := strconv.ParseInt(whole+frac, 10, 64)
	if err != nil || cents > maxCents {
		return 0, fmt.Errorf("amount too large: %q (at most %s)", s, FormatMoney(maxCents))
	}
	return cents, nil
}

func allDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}
