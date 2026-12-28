// Package model holds the things the lending desk deals with: items, members
// and loans, and the days and amounts they are described with.
package model

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"toolshed/internal/textutil"
)

// Limits of the free text and numbers in a record.
const (
	maxName   = 120
	maxNotes  = 2000
	maxTags   = 12
	maxCopies = 999
)

// FieldError says which field of a record is wrong and why. Field is the name
// used in JSON.
type FieldError struct {
	Field string
	Msg   string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Msg }

func fieldError(field, format string, args ...any) error {
	return &FieldError{Field: field, Msg: fmt.Sprintf(format, args...)}
}

// Item is something that can be borrowed. All copies of an item are the same.
type Item struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Category      string    `json:"category"`
	Tags          []string  `json:"tags"`
	Copies        int       `json:"copies"`
	DailyFeeCents int64     `json:"daily_fee_cents"`
	DepositCents  int64     `json:"deposit_cents"`
	Notes         string    `json:"notes"`
	Retired       bool      `json:"retired"`
	AddedAt       time.Time `json:"added_at"`
}

// Clean tidies what a person typed: spaces around names, tags as slugs without
// repeats.
func (it Item) Clean() Item {
	it.Name = strings.TrimSpace(it.Name)
	it.Category = strings.TrimSpace(it.Category)
	it.Notes = strings.TrimSpace(it.Notes)
	tags := make([]string, 0, len(it.Tags))
	for _, tag := range it.Tags {
		if tag = textutil.Slug(tag); tag != "" && !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	it.Tags = tags
	return it
}

// Validate checks the fields a person can set.
func (it Item) Validate() error {
	if err := checkName("name", it.Name); err != nil {
		return err
	}
	if utf8.RuneCountInString(it.Category) > maxName || textutil.HasControl(it.Category) {
		return fieldError("category", "at most %d characters on one line", maxName)
	}
	if len(it.Tags) > maxTags {
		return fieldError("tags", "at most %d tags", maxTags)
	}
	if it.Copies < 1 || it.Copies > maxCopies {
		return fieldError("copies", "must be between 1 and %d", maxCopies)
	}
	if it.DailyFeeCents < 0 || it.DailyFeeCents > maxCents {
		return fieldError("daily_fee_cents", "must be between 0 and %d", maxCents)
	}
	if it.DepositCents < 0 || it.DepositCents > maxCents {
		return fieldError("deposit_cents", "must be between 0 and %d", maxCents)
	}
	if utf8.RuneCountInString(it.Notes) > maxNotes {
		return fieldError("notes", "at most %d characters", maxNotes)
	}
	return nil
}

func checkName(field, name string) error {
	switch {
	case name == "":
		return fieldError(field, "must not be empty")
	case utf8.RuneCountInString(name) > maxName:
		return fieldError(field, "at most %d characters", maxName)
	case textutil.HasControl(name):
		return fieldError(field, "must be a single line")
	}
	return nil
}

// SplitTags reads a list of tags separated by commas or semicolons.
func SplitTags(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' })
}
