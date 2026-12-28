// Package hooks tells other programs about events by calling their web
// addresses.
package hooks

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"
	"sync"
	"time"

	"toolshed/internal/bus"
	"toolshed/internal/clock"
	"toolshed/internal/config"
	"toolshed/internal/journal"
)

// backoff is how long to wait after each failed attempt. A delivery that fails
// once more after the last wait is given up.
var backoff = []time.Duration{
	time.Second, 5 * time.Second, 30 * time.Second, 2 * time.Minute, 10 * time.Minute,
}

// delivery is one event on its way to one hook.
type delivery struct {
	ID    string          `json:"id"`
	Hook  string          `json:"hook"`
	Event string          `json:"event"`
	Body  json.RawMessage `json:"body"`

	attempts  int
	notBefore time.Time
}

// message is the body a receiver gets.
type message struct {
	ID   string          `json:"id"`
	Type string          `json:"type"`
	At   time.Time       `json:"at"`
	Data json.RawMessage `json:"data"`
}

// Dispatcher keeps the deliveries that are still to be made and makes them.
type Dispatcher struct {
	path   string
	hooks  map[string]config.Hook
	order  []string
	client *http.Client
	clock  clock.Clock
	log    *log.Logger

	mu      sync.Mutex
	pending []*delivery
}

// New returns a dispatcher that keeps its state in dir and goes on with the
// deliveries an earlier run left there.
func New(dir string, cfg *config.Config, c clock.Clock, l *log.Logger) (*Dispatcher, error) {
	d := &Dispatcher{
		path:   outboxPath(dir),
		hooks:  map[string]config.Hook{},
		client: newClient(time.Duration(cfg.HookTimeout)),
		clock:  c,
		log:    l,
	}
	for _, h := range cfg.Hooks {
		d.hooks[h.Name] = h
		d.order = append(d.order, h.Name)
	}
	pending, err := readOutbox(d.path)
	if err != nil {
		return nil, err
	}
	for _, p := range pending {
		if _, ok := d.hooks[p.Hook]; !ok {
			l.Printf("hook %s is gone, dropping delivery %s", p.Hook, p.ID)
			continue
		}
		d.pending = append(d.pending, p)
	}
	return d, nil
}

// Handle queues an event for the hooks that subscribed to it and sends it.
func (d *Dispatcher) Handle(ev journal.Event) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if ev.Type == journal.MemberForgotten {
		if err := d.forget(ev); err != nil {
			d.log.Printf("hooks: forget a member: %v", err)
		}
	}
	id := fmt.Sprintf("evt-%06d", ev.Seq)
	body, err := json.Marshal(message{ID: id, Type: ev.Type, At: ev.At, Data: ev.Data})
	if err != nil {
		d.log.Printf("hooks: encode event %d: %v", ev.Seq, err)
		return
	}
	added := false
	for _, name := range d.order {
		if !subscribed(d.hooks[name], ev.Type) {
			continue
		}
		d.pending = append(d.pending, &delivery{ID: id + "-" + name, Hook: name, Event: ev.Type, Body: body})
		added = true
	}
	if !added {
		return
	}
	if err := d.save(); err != nil {
		d.log.Printf("hooks: %v", err)
	}
	d.flush()
}

func subscribed(h config.Hook, eventType string) bool {
	return slices.ContainsFunc(h.Events, func(pattern string) bool { return bus.Match(pattern, eventType) })
}

// Run retries deliveries when they are due. It does not return.
func (d *Dispatcher) Run() {
	for {
		d.Flush()
		time.Sleep(clock.PollInterval)
	}
}

// Flush sends the pending deliveries that are due.
func (d *Dispatcher) Flush() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.flush()
}

func (d *Dispatcher) flush() {
	for len(d.pending) > 0 {
		next := d.pending[0]
		if d.clock.Now().Before(next.notBefore) {
			return
		}
		err := d.send(next)
		if err != nil && !d.postpone(next, err) {
			return
		}
		d.pending = d.pending[1:]
	}
}

// postpone plans the next attempt after a failure and reports whether the
// delivery is given up instead.
func (d *Dispatcher) postpone(p *delivery, cause error) (givenUp bool) {
	if p.attempts == len(backoff) {
		d.log.Printf("hook %s: delivery %s given up: %v", p.Hook, p.ID, cause)
		return true
	}
	wait := backoff[p.attempts]
	p.attempts++
	p.notBefore = d.clock.Now().Add(wait)
	d.log.Printf("hook %s: delivery %s failed, next attempt in %s: %v", p.Hook, p.ID, wait, cause)
	return false
}

// Save writes the pending deliveries to the outbox.
func (d *Dispatcher) Save() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.save()
}

func (d *Dispatcher) save() error { return writeOutbox(d.path, d.pending) }
