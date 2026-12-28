package main

import (
	"encoding/json"
	"fmt"

	"toolshed/internal/bus"
	"toolshed/internal/clock"
	"toolshed/internal/config"
	"toolshed/internal/desk"
	"toolshed/internal/hooks"
	"toolshed/internal/journal"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

// library is an open data directory with everything that works on it.
type library struct {
	cfg   *config.Config
	clock clock.Clock
	store *store.Store
	bus   *bus.Bus
	desk  *desk.Desk
}

// open opens the data directory. While it is open no other process can use it.
func (a *app) open() (*library, error) {
	c, err := a.openClock()
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load(a.dataDir)
	if err != nil {
		return nil, err
	}
	st, err := store.Open(a.dataDir, func(msg string) {
		fmt.Fprintf(a.errOut, "toolshed: warning: %s\n", msg)
	})
	if err != nil {
		return nil, err
	}
	b := bus.New()
	lib := &library{cfg: cfg, clock: c, store: st, bus: b, desk: desk.New(st, b, c, cfg)}
	if err := hooks.EraseForgotten(a.dataDir, st.Forgotten()); err != nil {
		lib.close()
		return nil, err
	}
	return lib, nil
}

func (a *app) openClock() (clock.Clock, error) {
	if a.clockFile == "" {
		return clock.System{}, nil
	}
	return clock.OpenFile(a.clockFile)
}

func (lib *library) close() { lib.store.Close() }

// with runs fn on the open data directory. Its changes are noted as made on the
// command line.
func (a *app) with(fn func(lib *library) error) error {
	lib, err := a.open()
	if err != nil {
		return err
	}
	defer lib.close()
	lib.desk = lib.desk.As(journal.CommandLine)
	return fn(lib)
}

func (a *app) printJSON(v any) error {
	enc := json.NewEncoder(a.out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// moneyFlag is a flag that holds an amount like 12.50.
type moneyFlag int64

func (m *moneyFlag) String() string { return model.FormatMoney(int64(*m)) }

func (m *moneyFlag) Set(s string) error {
	cents, err := model.ParseMoney(s)
	if err != nil {
		return err
	}
	*m = moneyFlag(cents)
	return nil
}
