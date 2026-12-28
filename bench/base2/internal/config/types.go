package config

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Weekday is a day of the week written as "mon", "tue" and so on.
type Weekday time.Weekday

var weekdayNames = [...]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// String returns the three-letter name.
func (d Weekday) String() string { return weekdayNames[d] }

// MarshalText implements encoding.TextMarshaler.
func (d Weekday) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// UnmarshalText implements encoding.TextUnmarshaler.
func (d *Weekday) UnmarshalText(text []byte) error {
	name := strings.ToLower(string(text))
	for i, known := range weekdayNames {
		if name == known {
			*d = Weekday(i)
			return nil
		}
	}
	return fmt.Errorf("not a weekday: %q (want mon, tue, wed, thu, fri, sat or sun)", text)
}

// Duration is a length of time written as "5s" or "2m30s".
type Duration time.Duration

// MarshalText implements encoding.TextMarshaler.
func (d Duration) MarshalText() ([]byte, error) { return []byte(time.Duration(d).String()), nil }

// UnmarshalJSON implements json.Unmarshaler.
func (d *Duration) UnmarshalJSON(raw []byte) error {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return fmt.Errorf("not a duration: %s (want \"5s\")", raw)
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("not a duration: %q (want 5s)", s)
	}
	*d = Duration(parsed)
	return nil
}

func equalSecret(a, b string) bool {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}
