// Package desk holds the rules of the lending desk. Every change to the library
// goes through a Desk, whether it comes from the command line, the API or a web
// page: the desk checks it, writes it to the store and tells the bus.
package desk

import (
	"sync"
	"time"

	"toolshed/internal/bus"
	"toolshed/internal/clock"
	"toolshed/internal/config"
	"toolshed/internal/journal"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

// Desk applies the rules. It is safe for concurrent use.
type Desk struct {
	store *store.Store
	bus   *bus.Bus
	clock clock.Clock
	cfg   *config.Config

	// by is who asks for the changes made through this value.
	by string
	// mu makes checking the rules and writing the change one step. All values
	// made by As share it.
	mu *sync.Mutex
}

// New returns a desk working on st. Its changes are noted as made by the program
// itself; use As for everybody else.
func New(st *store.Store, b *bus.Bus, c clock.Clock, cfg *config.Config) *Desk {
	return &Desk{store: st, bus: b, clock: c, cfg: cfg, by: journal.System, mu: new(sync.Mutex)}
}

// As returns the same desk for somebody else: the name of a token or
// journal.CommandLine. The name is written into the event of every change.
func (d *Desk) As(by string) *Desk {
	other := *d
	other.by = by
	return &other
}

// now returns the time for the records. Whole seconds in UTC are precise enough
// for lending and keep the files readable.
func (d *Desk) now() time.Time { return d.clock.Now().UTC().Truncate(time.Second) }

// Today returns the day it is at the library.
func (d *Desk) Today() model.Date { return d.day(d.clock.Now()) }

func (d *Desk) day(t time.Time) model.Date { return model.DateOf(t, d.cfg.Location()) }

// commit writes an accepted change and publishes it. The caller holds d.mu.
func (d *Desk) commit(at time.Time, eventType string, data any) error {
	ev, err := d.store.Append(at, d.by, eventType, data)
	if err != nil {
		return err
	}
	d.bus.Publish(ev)
	return nil
}
