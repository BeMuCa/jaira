package hooks

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"toolshed/internal/clock"
	"toolshed/internal/config"
	"toolshed/internal/journal"
)

var start = time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)

// receiver is a program on the other end that notes what it gets.
type receiver struct {
	*httptest.Server

	mu     sync.Mutex
	status int
	got    []*http.Request
	bodies []string
}

func newReceiver(t *testing.T) *receiver {
	r := &receiver{status: http.StatusNoContent}
	r.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, _ := io.ReadAll(req.Body)
		r.mu.Lock()
		defer r.mu.Unlock()
		r.got = append(r.got, req)
		r.bodies = append(r.bodies, string(body))
		w.WriteHeader(r.status)
	}))
	t.Cleanup(r.Close)
	return r
}

func (r *receiver) answer(status int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status = status
}

func (r *receiver) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.got)
}

func dispatcher(t *testing.T, dir string, c clock.Clock, hooks ...config.Hook) (*Dispatcher, *bytes.Buffer) {
	t.Helper()
	var out bytes.Buffer
	cfg := &config.Config{Hooks: hooks, HookTimeout: config.Duration(5 * time.Second)}
	d, err := New(dir, cfg, c, log.New(&out, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	return d, &out
}

func event(seq int64, eventType string) journal.Event {
	return journal.Event{Seq: seq, At: start, Type: eventType, Data: json.RawMessage(`{"id":"L-00001"}`)}
}

func TestDelivery(t *testing.T) {
	r := newReceiver(t)
	d, _ := dispatcher(t, t.TempDir(), clock.NewManual(start),
		config.Hook{Name: "mailer", URL: r.URL, Secret: "s3cret", Events: []string{"loan.*"}})
	d.Handle(event(6, journal.ItemAdded))
	d.Handle(event(7, journal.LoanLent))
	if r.count() != 1 || len(d.pending) != 0 {
		t.Fatalf("%d deliveries, %d pending", r.count(), len(d.pending))
	}
	want := `{"id":"evt-000007","type":"loan.lent","at":"2026-03-02T09:00:00Z","data":{"id":"L-00001"}}`
	if r.bodies[0] != want {
		t.Errorf("body %s", r.bodies[0])
	}
	for header, want := range map[string]string{
		"Content-Type":  "application/json",
		HeaderEvent:     "loan.lent",
		HeaderDelivery:  "evt-000007-mailer",
		HeaderSignature: Sign("s3cret", []byte(want)),
	} {
		if got := r.got[0].Header.Get(header); got != want {
			t.Errorf("%s: %q, want %q", header, got, want)
		}
	}
}

func TestSign(t *testing.T) {
	// Computed with: printf hello | openssl dgst -sha256 -hmac key
	want := "sha256=9307b3b915efb5171ff14d8cb55fbcc798c6c0ef1456d66ded1a6aa723a58b7b"
	if got := Sign("key", []byte("hello")); got != want {
		t.Errorf("Sign = %s", got)
	}
}

func TestRetriesFollowTheClock(t *testing.T) {
	r := newReceiver(t)
	r.answer(http.StatusBadGateway)
	c := clock.NewManual(start)
	d, out := dispatcher(t, t.TempDir(), c, config.Hook{Name: "mailer", URL: r.URL, Events: []string{"*"}})
	d.Handle(event(1, journal.LoanLent))
	for i, wait := range []time.Duration{time.Second, 5 * time.Second, 30 * time.Second, 2 * time.Minute, 10 * time.Minute} {
		c.Advance(wait - time.Millisecond)
		d.Flush()
		if r.count() != i+1 {
			t.Fatalf("attempt %d came too early", i+2)
		}
		c.Advance(time.Millisecond)
		d.Flush()
		if r.count() != i+2 {
			t.Fatalf("attempt %d did not come after %s", i+2, wait)
		}
	}
	if len(d.pending) != 0 || !strings.Contains(out.String(), "given up") {
		t.Errorf("%d pending, log:\n%s", len(d.pending), out)
	}
}

func TestRetrySucceeds(t *testing.T) {
	r := newReceiver(t)
	r.answer(http.StatusFound)
	c := clock.NewManual(start)
	d, _ := dispatcher(t, t.TempDir(), c, config.Hook{Name: "mailer", URL: r.URL, Events: []string{"*"}})
	d.Handle(event(1, journal.LoanLent))
	if len(d.pending) != 1 {
		t.Fatal("a redirect counted as delivered")
	}
	r.answer(http.StatusOK)
	c.Advance(time.Second)
	d.Flush()
	if len(d.pending) != 0 || r.count() != 2 || r.bodies[0] != r.bodies[1] {
		t.Errorf("%d pending, %d attempts", len(d.pending), r.count())
	}
}

func TestOutboxIsKeptForTheNextRun(t *testing.T) {
	dir := t.TempDir()
	r := newReceiver(t)
	r.answer(http.StatusInternalServerError)
	hook := config.Hook{Name: "mailer", URL: r.URL, Events: []string{"*"}}
	d, _ := dispatcher(t, dir, clock.NewManual(start), hook)
	d.Handle(event(1, journal.LoanLent))
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}

	r.answer(http.StatusOK)
	d, _ = dispatcher(t, dir, clock.NewManual(start.Add(time.Hour)), hook)
	d.Flush()
	if len(d.pending) != 0 || r.count() != 2 || r.bodies[0] != r.bodies[1] {
		t.Errorf("%d pending, %d attempts", len(d.pending), r.count())
	}
}

func TestDeliveriesOfRemovedHooksAreDropped(t *testing.T) {
	dir := t.TempDir()
	r := newReceiver(t)
	r.answer(http.StatusInternalServerError)
	d, _ := dispatcher(t, dir, clock.NewManual(start), config.Hook{Name: "old", URL: r.URL, Events: []string{"*"}})
	d.Handle(event(1, journal.LoanLent))
	d, out := dispatcher(t, dir, clock.NewManual(start), config.Hook{Name: "new", URL: r.URL, Events: []string{"*"}})
	if len(d.pending) != 0 || !strings.Contains(out.String(), "old") {
		t.Errorf("%d pending, log %q", len(d.pending), out)
	}
}

// added is the event of a new member with personal data.
func added(seq int64, id string) journal.Event {
	return journal.Event{Seq: seq, At: start, By: "desk", Type: journal.MemberAdded,
		Data: json.RawMessage(`{"id":"` + id + `","name":"Ada Brandt","email":"ada@example.org","phone":"030 1","tier":"basic"}`)}
}

func outboxText(t *testing.T, dir string) string {
	t.Helper()
	raw, err := os.ReadFile(outboxPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestForgottenMembersLeaveTheDispatcher(t *testing.T) {
	dir := t.TempDir()
	r := newReceiver(t)
	c := clock.NewManual(start)
	hook := config.Hook{Name: "mailer", URL: r.URL, Events: []string{"member.added"}}
	d, _ := dispatcher(t, dir, c, hook)
	d.Handle(added(1, "M-0001")) // delivered at once
	r.answer(http.StatusInternalServerError)
	d.Handle(added(2, "M-0002")) // still to be made
	forget := func(seq int64, id string) {
		d.Handle(journal.Event{Seq: seq, At: start, By: "board", Type: journal.MemberForgotten, Data: json.RawMessage(`{"id":"` + id + `"}`)})
	}
	forget(3, "M-0002")
	if text := outboxText(t, dir); strings.Contains(text, "Ada") || strings.Contains(text, "030 1") || !strings.Contains(text, "evt-000002-mailer") {
		t.Errorf("the outbox is now %s", text)
	}
	r.answer(http.StatusOK)
	c.Advance(time.Second)
	d.Flush()
	if last := r.bodies[len(r.bodies)-1]; len(d.pending) != 0 || !strings.Contains(last, `"name":"former member"`) {
		t.Errorf("%d pending, the receiver got %s", len(d.pending), last)
	}
}

func TestEraseForgottenAndVerify(t *testing.T) {
	dir := t.TempDir()
	r := newReceiver(t)
	r.answer(http.StatusInternalServerError)
	d, _ := dispatcher(t, dir, clock.NewManual(start), config.Hook{Name: "mailer", URL: r.URL, Events: []string{"*"}})
	d.Handle(added(1, "M-0001"))
	d.Handle(added(2, "M-0002"))
	d.Handle(event(9, journal.LoanLent))

	lib := records{seq: 8, ids: []string{"M-0001", "M-0002"}, forgotten: map[string]bool{"M-0001": true}}
	want := []string{
		"outbox.json: delivery evt-000001-mailer: has personal data of M-0001, who is forgotten",
		"outbox.json: delivery evt-000009-mailer: is about event 9, but the last event is 8",
		`outbox.json: delivery evt-000009-mailer: is about loan "L-00001", which does not exist`,
	}
	if found, err := Verify(dir, lib); err != nil || !slices.Equal(found, want) {
		t.Errorf("found %q, %v", found, err)
	}
	if err := EraseForgotten(dir, lib.forgotten); err != nil {
		t.Fatal(err)
	}
	if text := outboxText(t, dir); strings.Count(text, "Ada Brandt") != 1 || strings.Count(text, "former member") != 1 {
		t.Errorf("the outbox is now %s", text)
	}
	if found, err := Verify(dir, lib); err != nil || !slices.Equal(found, want[1:]) {
		t.Errorf("found %q, %v", found, err)
	}
	if found, err := Verify(t.TempDir(), lib); err != nil || len(found) != 0 {
		t.Errorf("without an outbox: %q, %v", found, err)
	}
}

type records struct {
	seq       int64
	ids       []string
	forgotten map[string]bool
}

func (r records) Seq() int64                 { return r.seq }
func (r records) Has(id string) bool         { return slices.Contains(r.ids, id) }
func (r records) Forgotten() map[string]bool { return r.forgotten }
