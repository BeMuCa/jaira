package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const (
	// eventBeat is how often an open page hears the sync state. The page takes a
	// longer silence for a lost connection (SILENCE_MS in follow.ts).
	eventBeat = 10 * time.Second
	// eventGap is the least time between two changes a page is told: an agent
	// that writes without a pause costs one reread a second.
	eventGap = time.Second
)

// feed tells every connected page that the board changed. It watches only
// while a page listens.
type feed struct {
	mu    sync.Mutex
	pages map[chan struct{}]struct{}
	stop  func()
}

// listen registers a page: changed holds a value once the board changed after
// listen returned. leave ends it.
func (s *Server) listen() (changed <-chan struct{}, leave func()) {
	f := &s.feed
	ch := make(chan struct{}, 1)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.pages == nil {
		f.pages = map[chan struct{}]struct{}{}
	}
	f.pages[ch] = struct{}{}
	if f.stop == nil && s.Watch != nil {
		stop, err := s.Watch(f.tell)
		if err != nil {
			// The page still rereads every minute.
			s.logf("the board is not watched: %v", err)
		} else {
			f.stop = stop
		}
	}
	return ch, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.pages, ch)
		if len(f.pages) == 0 && f.stop != nil {
			f.stop()
			f.stop = nil
		}
	}
}

func (f *feed) tell() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for ch := range f.pages {
		select {
		case ch <- struct{}{}:
		default: // it has one waiting already
		}
	}
}

// handleEvents is the stream an open page listens to, as server-sent events:
// "sync" with the sync state at once and with every beat, and "change", which
// says only that something changed. The first "sync" comes after the page is
// registered, so a page that rereads everything then has missed nothing.
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	changed, leave := s.listen()
	defer leave()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no") // nginx would hold the events back
	out := http.NewResponseController(w)
	defer out.SetWriteDeadline(time.Time{}) // the connection serves on
	send := func(event string, v any) bool {
		data, err := json.Marshal(v)
		if err != nil {
			return false
		}
		// A phone that went out of reach must not hold the stream for ever.
		_ = out.SetWriteDeadline(time.Now().Add(eventBeat))
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data); err != nil {
			return false
		}
		return out.Flush() == nil
	}
	beat := time.NewTicker(eventBeat)
	defer beat.Stop()
	if !send("sync", s.SyncState()) {
		return
	}
	// next is changed, but nil until the gap after a change is over.
	next := changed
	var gap <-chan time.Time
	for {
		select {
		case <-r.Context().Done():
			return
		case <-s.ended:
			return
		case <-beat.C:
			if !send("sync", s.SyncState()) {
				return
			}
		case <-next:
			if !send("change", struct{}{}) {
				return
			}
			next, gap = nil, time.After(eventGap)
		case <-gap:
			next, gap = changed, nil
		}
	}
}
