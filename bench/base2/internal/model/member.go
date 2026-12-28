package model

import (
	"net/mail"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"toolshed/internal/textutil"
)

// Tier decides how long and how much a member may borrow.
type Tier string

// The tiers, from the smallest to the largest allowance.
const (
	TierBasic Tier = "basic"
	TierPlus  Tier = "plus"
	TierStaff Tier = "staff"
)

// Tiers lists all tiers.
var Tiers = []Tier{TierBasic, TierPlus, TierStaff}

// Valid reports whether t is one of Tiers.
func (t Tier) Valid() bool { return slices.Contains(Tiers, t) }

// FormerMember stands in the place of the name of a forgotten member.
const FormerMember = "former member"

// Member is a person who may borrow items.
type Member struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Tier      Tier      `json:"tier"`
	JoinedAt  time.Time `json:"joined_at"`
	Blocked   bool      `json:"blocked"`
	Forgotten bool      `json:"forgotten"`
}

// Forget returns m without the data that tells who it was.
func (m Member) Forget() Member {
	m.Name, m.Email, m.Phone, m.Forgotten = FormerMember, "", "", true
	return m
}

// Public returns m as people see it who may not see personal data.
func (m Member) Public() Member {
	if !m.Forgotten {
		m.Name = ShortName(m.Name)
	}
	m.Email, m.Phone = "", ""
	return m
}

// ShortName shortens a name to the first word and the initial of the last one:
// "Ada Maria Lovelace" becomes "Ada L.". A name of one word stays as it is.
func ShortName(name string) string {
	words := strings.Fields(name)
	if len(words) < 2 {
		return name
	}
	for _, r := range words[len(words)-1] {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return words[0] + " " + string(r) + "."
		}
	}
	return words[0]
}

// Clean tidies what a person typed.
func (m Member) Clean() Member {
	m.Name = strings.TrimSpace(m.Name)
	m.Email = strings.ToLower(strings.TrimSpace(m.Email))
	m.Phone = strings.Join(strings.Fields(m.Phone), " ")
	m.Tier = Tier(strings.ToLower(strings.TrimSpace(string(m.Tier))))
	return m
}

// Validate checks the fields a person can set. Email and phone may be missing,
// some members have neither.
func (m Member) Validate() error {
	if err := checkName("name", m.Name); err != nil {
		return err
	}
	if m.Email != "" {
		addr, err := mail.ParseAddress(m.Email)
		if err != nil || addr.Address != m.Email {
			return fieldError("email", "not an e-mail address: %q", m.Email)
		}
	}
	if utf8.RuneCountInString(m.Phone) > 40 || textutil.HasControl(m.Phone) {
		return fieldError("phone", "at most 40 characters on one line")
	}
	if !m.Tier.Valid() {
		return fieldError("tier", "must be basic, plus or staff")
	}
	return nil
}
