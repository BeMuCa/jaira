package model

import (
	"fmt"
	"strconv"
	"strings"
)

// Prefixes of the three kinds of IDs.
const (
	ItemPrefix   = "I"
	MemberPrefix = "M"
	LoanPrefix   = "L"
)

// ItemID returns the ID of the nth item, like I-0007.
func ItemID(n int) string { return fmt.Sprintf("%s-%04d", ItemPrefix, n) }

// MemberID returns the ID of the nth member, like M-0012.
func MemberID(n int) string { return fmt.Sprintf("%s-%04d", MemberPrefix, n) }

// LoanID returns the ID of the nth loan, like L-00031.
func LoanID(n int) string { return fmt.Sprintf("%s-%05d", LoanPrefix, n) }

// IDNumber returns the number in an ID with the given prefix, or false when id
// is not one.
func IDNumber(prefix, id string) (int, bool) {
	digits, ok := strings.CutPrefix(id, prefix+"-")
	if !ok || !allDigits(digits) {
		return 0, false
	}
	n, err := strconv.Atoi(digits)
	return n, err == nil && n > 0
}

// NormalizeID completes an ID typed by a person: "i-7" becomes "I-0007".
// Anything that is not an ID is returned as it is, so that the lookup can fail
// with the text the person typed.
func NormalizeID(s string) string {
	id := strings.ToUpper(strings.TrimSpace(s))
	for prefix, format := range map[string]func(int) string{
		ItemPrefix: ItemID, MemberPrefix: MemberID, LoanPrefix: LoanID,
	} {
		if n, ok := IDNumber(prefix, id); ok {
			return format(n)
		}
	}
	return strings.TrimSpace(s)
}
