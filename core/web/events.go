package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"
)

// keepalive is how often an idle event stream says it is still there. A
// proxy or a sleeping laptop drops a silent connection; a comment line every
// 15 s is cheap and the browser ignores it.
var keepalive = 15 * time.Second

// writeTimeout is how long one write to a client may take. A browser tab that
// stopped reading must not hold its goroutine for ever.
const writeTimeout = 10 * time.Second

// Event is one thing the page should look at again.
type Event struct {
	// Kind is "change" (a repository's tickets or sessions moved) or "repos"
	// (a repository came, went or failed).
	Kind string `json:"-"`
	Repo string `json:"repo,omitzero"`
	// Paths are the files the watcher named; empty when the rescan found the
	// change, which is also how a move on a ref arrives.
	Paths []string `json:"paths"`
}

// broker fans events out to the open streams. publish never waits for a
// client: each one has a pending set that a burst merges into, so a slow
// client sees fewer, larger events and nobody else is held up.
type broker struct {
	mu      sync.Mutex
	clients map[*client]struct{}
}

type client struct {
	mu      sync.Mutex
	pending map[pendingKey]map[string]struct{}
	wake    chan struct{}
}

type pendingKey struct{ kind, repo string }

func (b *broker) subscribe() *client {
	c := &client{pending: map[pendingKey]map[string]struct{}{}, wake: make(chan struct{}, 1)}
	b.mu.Lock()
	if b.clients == nil {
		b.clients = map[*client]struct{}{}
	}
	b.clients[c] = struct{}{}
	b.mu.Unlock()
	return c
}

func (b *broker) unsubscribe(c *client) {
	b.mu.Lock()
	delete(b.clients, c)
	b.mu.Unlock()
}

// clientCount is how many streams are open.
func (b *broker) clientCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.clients)
}

func (b *broker) publish(ev Event) {
	b.mu.Lock()
	cs := make([]*client, 0, len(b.clients))
	for c := range b.clients {
		cs = append(cs, c)
	}
	b.mu.Unlock()
	for _, c := range cs {
		c.mu.Lock()
		k := pendingKey{ev.Kind, ev.Repo}
		set := c.pending[k]
		if set == nil {
			set = map[string]struct{}{}
			c.pending[k] = set
		}
		for _, p := range ev.Paths {
			set[p] = struct{}{}
		}
		c.mu.Unlock()
		select {
		case c.wake <- struct{}{}:
		default: // already woken; the pending set carries this one too
		}
	}
}

// take empties the pending set into events, in a stable order.
func (c *client) take() []Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Event, 0, len(c.pending))
	for k, set := range c.pending {
		paths := make([]string, 0, len(set))
		for p := range set {
			paths = append(paths, p)
		}
		sort.Strings(paths)
		out = append(out, Event{Kind: k.kind, Repo: k.repo, Paths: paths})
	}
	clear(c.pending)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Repo < out[j].Repo
	})
	return out
}

// handleEvents is the server-sent event stream: "event: change" with
// {"repo": key, "paths": [...]} when a repository's files moved, and
// "event: repos" when the list did. The page re-reads what it shows; the
// event does not carry the data.
func (h *Hub) handleEvents(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	c := h.broker.subscribe()
	defer h.broker.unsubscribe(c)
	write := func(format string, args ...any) bool {
		_ = rc.SetWriteDeadline(time.Now().Add(writeTimeout))
		if _, err := fmt.Fprintf(w, format, args...); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	if !write("retry: 2000\n: connected\n\n") {
		return
	}
	tick := time.NewTicker(keepalive)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-h.done:
			return
		case <-tick.C:
			if !write(": keepalive\n\n") {
				return
			}
		case <-c.wake:
			for _, ev := range c.take() {
				if fromOutside(h.AllowHost, r) {
					ev.Paths = nil // files of this machine
				}
				data, _ := json.Marshal(ev)
				if !write("event: %s\ndata: %s\n\n", ev.Kind, data) {
					return
				}
			}
		}
	}
}
