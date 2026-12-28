// Package testlib sets up a small library for the tests of the other packages.
package testlib

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"toolshed/internal/bus"
	"toolshed/internal/clock"
	"toolshed/internal/config"
	"toolshed/internal/desk"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

// Settings is a config.json with a token for every role that is open every day.
const Settings = `{
  "name": "Test Library",
  "open_days": ["mon", "tue", "wed", "thu", "fri", "sat", "sun"],
  "page_size": 3,
  "tokens": [
    {"name": "reader", "token": "read-token", "role": "read"},
    {"name": "desk", "token": "desk-token", "role": "desk"},
    {"name": "boss", "token": "admin-token", "role": "admin"}
  ]
}`

// Library is an open data directory in a temporary place.
type Library struct {
	Dir   string
	Cfg   *config.Config
	Clock *clock.Manual
	Store *store.Store
	Bus   *bus.Bus
	Desk  *desk.Desk
}

// Time reads a time written as RFC 3339.
func Time(t testing.TB, s string) time.Time {
	t.Helper()
	at, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

// New returns an empty library with Settings whose clock shows now.
func New(t testing.TB, now string) *Library { return NewWith(t, now, Settings) }

// NewWith is New with other settings.
func NewWith(t testing.TB, now, settings string) *Library {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, config.FileName), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	lib := &Library{Dir: dir, Cfg: cfg, Clock: clock.NewManual(Time(t, now)), Bus: bus.New()}
	lib.open(t)
	t.Cleanup(func() { lib.Store.Close() })
	return lib
}

func (lib *Library) open(t testing.TB) {
	t.Helper()
	st, err := store.Open(lib.Dir, func(msg string) { t.Errorf("unexpected warning: %s", msg) })
	if err != nil {
		t.Fatal(err)
	}
	lib.Store = st
	lib.Desk = desk.New(st, lib.Bus, lib.Clock, lib.Cfg)
}

// Reopen closes the library and loads it again from its files.
func (lib *Library) Reopen(t testing.TB) {
	t.Helper()
	if err := lib.Store.Close(); err != nil {
		t.Fatal(err)
	}
	lib.open(t)
}

// Item adds an item and returns its ID.
func (lib *Library) Item(t testing.TB, it model.Item) string {
	t.Helper()
	if it.Copies == 0 {
		it.Copies = 1
	}
	row, err := lib.Desk.AddItem(it)
	if err != nil {
		t.Fatal(err)
	}
	return row.ID
}

// Member adds a member and returns the ID.
func (lib *Library) Member(t testing.TB, name string, tier model.Tier) string {
	t.Helper()
	row, err := lib.Desk.AddMember(model.Member{Name: name, Tier: tier})
	if err != nil {
		t.Fatal(err)
	}
	return row.ID
}

// Lend lends an item and returns the ID of the loan.
func (lib *Library) Lend(t testing.TB, itemID, memberID string) string {
	t.Helper()
	row, err := lib.Desk.Lend(itemID, memberID)
	if err != nil {
		t.Fatal(err)
	}
	return row.ID
}
