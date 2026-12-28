package web

import (
	"bufio"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// watched stands for the board's watcher: tell is what it calls on a change,
// nil while nobody watches.
type watched struct {
	mu   sync.Mutex
	tell func()
}

func (w *watched) watch(changed func()) (func(), error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.tell = changed
	return func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		w.tell = nil
	}, nil
}

func (w *watched) isOn() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.tell != nil
}

func (w *watched) change() {
	w.mu.Lock()
	tell := w.tell
	w.mu.Unlock()
	tell()
}

// events opens the stream at url and sends the name of each event it hears;
// the channel closes with the stream.
func events(t *testing.T, url string) (heard <-chan string, hangUp func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if ct := res.Header.Get("Content-Type"); res.StatusCode != 200 || ct != "text/event-stream" {
		t.Fatalf("%d %s", res.StatusCode, ct)
	}
	ch := make(chan string, 16)
	go func() {
		defer close(ch)
		defer res.Body.Close()
		for sc := bufio.NewScanner(res.Body); sc.Scan(); {
			if name, ok := strings.CutPrefix(sc.Text(), "event: "); ok {
				ch <- name
			}
		}
	}()
	return ch, cancel
}

// next is the next event within d, "" for none and "end" for a closed stream.
func next(heard <-chan string, d time.Duration) string {
	select {
	case name, ok := <-heard:
		if !ok {
			return "end"
		}
		return name
	case <-time.After(d):
		return ""
	}
}

func TestEventsTellEveryPageOfAChange(t *testing.T) {
	w := &watched{}
	srv := httptest.NewServer((&Server{Source: &fakeSource{}, Watch: w.watch}).Handler())
	defer srv.Close()
	one, closeOne := events(t, srv.URL+"/api/events")
	two, closeTwo := events(t, srv.URL+"/api/events")
	for _, page := range []<-chan string{one, two} {
		if got := next(page, 5*time.Second); got != "sync" {
			t.Fatalf("a page hears %q first, want the sync state", got)
		}
	}
	w.change()
	for _, page := range []<-chan string{one, two} {
		if got := next(page, 5*time.Second); got != "change" {
			t.Fatalf("heard %q, want change", got)
		}
	}
	// A burst is told once more, and not before the gap is over.
	from := time.Now()
	for range 50 {
		w.change()
	}
	if got := next(one, 5*time.Second); got != "change" {
		t.Fatalf("heard %q, want change", got)
	}
	if took := time.Since(from); took < eventGap/2 {
		t.Errorf("the second change came after %v, want the gap of %v", took, eventGap)
	}
	if got := next(one, eventGap+eventGap/2); got != "" {
		t.Errorf("the burst was told twice: %q", got)
	}

	closeOne()
	w.change() // the other page still listens
	closeTwo()
	for deadline := time.Now().Add(5 * time.Second); w.isOn(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the board is still watched, with no page open")
		}
	}
}

// The stream is a read like any other: the hosts that may read may listen, and
// nobody else.
func TestEventsAreGuarded(t *testing.T) {
	h := (&Server{Source: &fakeSource{}, AllowHost: "board.example.ts.net"}).Handler()
	for host, want := range map[string]int{"127.0.0.1:1": 200, "board.example.ts.net": 200, "evil.example": 403} {
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		req := httptest.NewRequestWithContext(ctx, "GET", "/api/events", nil)
		req.Host = host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		cancel()
		if rec.Code != want || strings.Contains(rec.Body.String(), "event: sync") != (want == 200) {
			t.Errorf("%s: %d %s", host, rec.Code, rec.Body)
		}
	}
}

// A project that is opened again, or served no more, ends its streams: the page
// connects again and hears the one served now.
func TestHubEndsTheEventsOfAProjectOpenedAgain(t *testing.T) {
	roots := []string{"/work/ada"}
	hub, _ := testHub(t, &roots, "")
	isStale := false
	open := hub.Open
	hub.Open = func(root string) (*Handle, error) {
		h, err := open(root)
		if err == nil {
			h.Stale = func() bool { was := isStale; isStale = false; return was }
		}
		return h, err
	}
	srv := httptest.NewServer(hub.Handler())
	defer srv.Close()
	url := srv.URL + "/p/" + ProjectKey(roots[0]) + "/api/events"
	for _, end := range []func(){
		func() { isStale = true; hub.Projects() },
		func() { roots = nil; hub.Projects() },
	} {
		heard, _ := events(t, url)
		if got := next(heard, 5*time.Second); got != "sync" {
			t.Fatalf("heard %q first", got)
		}
		end()
		if got := next(heard, 5*time.Second); got != "end" {
			t.Fatalf("heard %q, want the end of the stream", got)
		}
	}
}

// A board that cannot be watched is served all the same, and the next page tries
// again.
func TestEventsWithoutAWatcher(t *testing.T) {
	tries := 0
	s := &Server{Source: &fakeSource{}, Watch: func(func()) (func(), error) { tries++; return nil, errors.New("no watches left") }}
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	for range 2 {
		heard, hangUp := events(t, srv.URL+"/api/events")
		defer hangUp()
		if got := next(heard, 5*time.Second); got != "sync" {
			t.Fatalf("heard %q, want the sync state", got)
		}
	}
	if tries != 2 {
		t.Errorf("tried to watch %d times", tries)
	}
}
