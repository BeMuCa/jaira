// Package bus passes journal events on to the parts of the program that want to
// know about them.
package bus

import (
	"strings"
	"sync"

	"toolshed/internal/journal"
)

// Handler receives an event. Handlers are called in the order they subscribed.
type Handler func(journal.Event)

type subscription struct {
	pattern string
	handle  Handler
}

// Bus is an in-process publish/subscribe hub.
type Bus struct {
	mu   sync.RWMutex
	subs []subscription
}

// New returns a bus without subscribers.
func New() *Bus { return &Bus{} }

// Subscribe calls h for every event whose type matches pattern: an event type,
// a prefix like "item.*", or "*" for everything.
func (b *Bus) Subscribe(pattern string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs = append(b.subs, subscription{pattern, h})
}

// Publish hands ev to every matching subscriber and returns when all of them
// are done.
func (b *Bus) Publish(ev journal.Event) {
	b.mu.RLock()
	subs := b.subs
	b.mu.RUnlock()
	for _, s := range subs {
		if Match(s.pattern, ev.Type) {
			s.handle(ev)
		}
	}
}

// Match reports whether an event type matches a subscription pattern.
func Match(pattern, eventType string) bool {
	if pattern == "*" || pattern == eventType {
		return true
	}
	group, ok := strings.CutSuffix(pattern, ".*")
	return ok && strings.HasPrefix(eventType, group+".")
}
