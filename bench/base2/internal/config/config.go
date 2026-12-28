// Package config reads config.json, the settings of one tool library.
package config

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	// The zone names must work on machines without a zone database.
	_ "time/tzdata"

	"toolshed/internal/model"
)

// FileName is the name of the settings file in the data directory.
const FileName = "config.json"

// Config is the content of config.json.
type Config struct {
	Name         string             `json:"name"`
	Timezone     string             `json:"timezone"`
	Listen       string             `json:"listen"`
	Tokens       []Token            `json:"tokens"`
	OpenDays     []Weekday          `json:"open_days"`
	ClosedDates  []model.Date       `json:"closed_dates"`
	LoanDays     map[model.Tier]int `json:"loan_days"`
	MaxLoans     map[model.Tier]int `json:"max_loans"`
	PageSize     int                `json:"page_size"`
	Hooks        []Hook             `json:"hooks"`
	HookTimeout  Duration           `json:"hook_timeout"`
	ReminderHour int                `json:"reminder_hour"`

	loc *time.Location
}

// Role says what the holder of a token may do.
type Role string

// The roles, each including the rights of the ones before it.
const (
	RoleRead  Role = "read"
	RoleDesk  Role = "desk"
	RoleAdmin Role = "admin"
)

var roleRank = map[Role]int{RoleRead: 1, RoleDesk: 2, RoleAdmin: 3}

// Includes reports whether r has at least the rights of want.
func (r Role) Includes(want Role) bool { return roleRank[r] >= roleRank[want] }

// Token gives a person or a program access to the API and the web pages.
type Token struct {
	Name  string `json:"name"`
	Token string `json:"token"`
	Role  Role   `json:"role"`
}

// Hook is a subscription of another program to events.
type Hook struct {
	Name   string   `json:"name"`
	URL    string   `json:"url"`
	Secret string   `json:"secret"`
	Events []string `json:"events"`
}

// Default returns the settings a new library starts with.
func Default() Config {
	return Config{
		Name:     "Tool Library",
		Timezone: "Europe/Berlin",
		Listen:   "127.0.0.1:8080",
		OpenDays: []Weekday{
			Weekday(time.Monday), Weekday(time.Tuesday), Weekday(time.Wednesday),
			Weekday(time.Thursday), Weekday(time.Friday), Weekday(time.Saturday),
		},
		ClosedDates:  []model.Date{},
		LoanDays:     map[model.Tier]int{model.TierBasic: 7, model.TierPlus: 14, model.TierStaff: 28},
		MaxLoans:     map[model.Tier]int{model.TierBasic: 3, model.TierPlus: 6, model.TierStaff: 10},
		PageSize:     25,
		Tokens:       []Token{},
		Hooks:        []Hook{},
		HookTimeout:  Duration(5 * time.Second),
		ReminderHour: 9,
	}
}

// Location returns the time zone of the library.
func (c *Config) Location() *time.Location { return c.loc }

// Load reads and checks config.json in dir. Settings that are not in the file
// keep their default; settings the program does not know are an error, because
// they are nearly always a typing mistake.
func Load(dir string) (*Config, error) {
	raw, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("no %s in %s (run \"toolshed init\" first)", FileName, dir)
	}
	if err != nil {
		return nil, err
	}
	cfg, err := Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	return cfg, nil
}

// Parse reads and checks the text of a config.json.
func Parse(raw []byte) (*Config, error) {
	cfg := Default()
	// Maps are merged by the decoder, so a file that names only one tier keeps
	// the defaults of the others.
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("unexpected text after the settings")
	}
	if err := cfg.check(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// FindToken returns the token entry for a secret.
func (c *Config) FindToken(secret string) (Token, bool) {
	var found Token
	ok := false
	// Every entry is compared, so the time taken does not tell which one is
	// close.
	for _, t := range c.Tokens {
		if equalSecret(t.Token, secret) {
			found, ok = t, true
		}
	}
	return found, ok
}

// IsOpen reports whether the library is open on day d.
func (c *Config) IsOpen(d model.Date) bool {
	for _, closed := range c.ClosedDates {
		if closed == d {
			return false
		}
	}
	for _, day := range c.OpenDays {
		if time.Weekday(day) == d.Weekday() {
			return true
		}
	}
	return false
}

// NextOpenDay returns d itself if the library is open then, otherwise the first
// open day after it.
func (c *Config) NextOpenDay(d model.Date) model.Date {
	// Bounded, because closed_dates could in theory cover everything.
	for i := range 366 {
		if day := d.AddDays(i); c.IsOpen(day) {
			return day
		}
	}
	return d
}

// NewSecret returns a random secret for a token.
func NewSecret() string { return strings.ToLower(rand.Text()) }

// Write checks c and stores it as a new config.json in dir. It does not
// overwrite one.
func Write(dir string, c Config) error {
	if err := c.check(); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	// The file holds secrets, so nobody else on the machine may read it.
	f, err := os.OpenFile(filepath.Join(dir, FileName), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(raw, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
