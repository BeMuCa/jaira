package phone_test

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/phone/phonetest"
)

const host = "board.example.ts.net"

type clock struct{ at time.Time }

func newStore(t *testing.T, c *clock) *phone.Store {
	return &phone.Store{Registry: &phone.Registry{Home: t.TempDir(), Now: func() time.Time { return c.at }}, Project: "shop"}
}

func registered(t *testing.T) (*phone.Store, *phonetest.Device, *clock) {
	t.Helper()
	c := &clock{at: time.Date(2026, 12, 24, 1, 0, 0, 0, time.UTC)}
	s := newStore(t, c)
	d := phonetest.New(t, host)
	d.Project = s.Project
	code, err := s.NewCode("iPhone")
	if err != nil {
		t.Fatal(err)
	}
	if name, err := s.Register(d.Registration(code), host); err != nil || name != "iPhone" {
		t.Fatalf("register: %q, %v", name, err)
	}
	return s, d, c
}

func (c *clock) decision(id string) phone.Decision {
	return phone.Decision{ID: strings.Repeat(id, 32), Ticket: "T1", Commit: "c1", Stand: "s1", At: c.at.Unix(),
		Choices: []phone.Choice{{Text: "note: edge: no test", Choice: "now"}}, Typed: "and a test"}
}

func holds(phone.Decision) error { return nil }

func refusedWith(t *testing.T, err error, want string) {
	t.Helper()
	if !errors.Is(err, phone.ErrRefused) || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want a refusal with %q", err, want)
	}
}

func TestADecisionGoesFromThePhoneToTheCockpitOnce(t *testing.T) {
	s, d, c := registered(t)
	in := d.Sign(d.Open(c.at.Add(phone.SessionFor)), c.decision("a"))
	if err := s.Submit(in, holds); err != nil {
		t.Fatal(err)
	}
	// It waits as long as no cockpit looks, well past the two minutes a
	// signature has to arrive.
	c.at = c.at.Add(3 * time.Hour)
	got, err := s.Take(holds)
	if err != nil || got == nil || got.Typed != "and a test" || got.Choices[0].Choice != "now" {
		t.Fatalf("take = %+v, %v", got, err)
	}
	if again, err := s.Take(holds); again != nil || err != nil {
		t.Fatalf("taken twice: %+v, %v", again, err)
	}
	if err := s.Finish(got.ID, true, "in-progress", nil); err != nil {
		t.Fatal(err)
	}
	// It moved, and that stays; what followed the move is added.
	ended := c.at
	c.at = c.at.Add(time.Minute)
	refusedWith(t, s.Finish(got.ID, false, "x", nil), "is being carried out")
	if err := s.Finish(got.ID, true, "in-progress, note lost", nil); err != nil {
		t.Fatal(err)
	}
	rs, err := s.Records()
	if err != nil || len(rs) != 1 || rs[0].State != phone.Done || !rs[0].Moved || rs[0].Text != "in-progress, note lost" || !rs[0].EndedAt.Equal(ended) {
		t.Fatalf("records = %+v, %v", rs, err)
	}
}

// Every way a signature can be wrong, each refused by the page's server and,
// dropped into the queue past it, by the cockpit's take.
func TestWhatIsNotSignedByThePhoneIsRefusedTwice(t *testing.T) {
	flip := func(b []byte) []byte { b = append([]byte{}, b...); b[len(b)-1] ^= 1; return b }
	cases := map[string]struct {
		make func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed
		want string
	}{
		"no session": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			return d.Sign(phone.Session{Phone: d.ID, Expires: c.at.Add(time.Hour).Unix()}, c.decision("a"))
		}, "cannot be read"},
		"a phone nobody registered": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			o := phonetest.New(t, host)
			return o.Sign(o.Open(c.at.Add(time.Hour)), c.decision("a"))
		}, "not registered"},
		"another passkey under a registered id": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			o := phonetest.New(t, host)
			o.ID = d.ID
			return o.Sign(o.Open(c.at.Add(time.Hour)), c.decision("a"))
		}, "not signed by the phone"},
		"expired": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			return d.Sign(d.Open(c.at), c.decision("a"))
		}, "open it with Face ID again"},
		"a session of a week": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			return d.Sign(d.Open(c.at.Add(7*24*time.Hour)), c.decision("a"))
		}, "longer than 12 hours"},
		"the end moved": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			s := d.Open(c.at)
			s.Expires += 3600
			return d.Sign(s, c.decision("a"))
		}, "another question"},
		"another session key": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			s := d.Open(c.at.Add(time.Hour))
			d.Session = phonetest.New(t, host).Session
			return d.Sign(s, c.decision("a"))
		}, "not signed in this session"},
		"that key put into the session": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			s := d.Open(c.at.Add(time.Hour))
			d.Session = phonetest.New(t, host).Session
			s.Key = d.SPKI(d.Session)
			return d.Sign(s, c.decision("a"))
		}, "another question"},
		"another host": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			d.Origin = "https://evil.example"
			return d.Sign(d.Open(c.at.Add(time.Hour)), c.decision("a"))
		}, "evil.example"},
		"no https": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			d.Origin = "http://" + host
			return d.Sign(d.Open(c.at.Add(time.Hour)), c.decision("a"))
		}, "was used on"},
		"a passkey of another site": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			d.Site = "evil.example"
			return d.Sign(d.Open(c.at.Add(time.Hour)), c.decision("a"))
		}, "another address"},
		"nobody verified": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			d.Flags = phonetest.Present
			return d.Sign(d.Open(c.at.Add(time.Hour)), c.decision("a"))
		}, "did not check who holds it"},
		"the choice changed": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			in := d.Sign(d.Open(c.at.Add(time.Hour)), c.decision("a"))
			in.Payload = strings.Replace(in.Payload, `"now"`, `"accept"`, 1)
			return in
		}, "was changed since"},
		"the decision's signature broken": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			in := d.Sign(d.Open(c.at.Add(time.Hour)), c.decision("a"))
			in.Signature = flip(in.Signature)
			return in
		}, "was changed since"},
		"the session's signature broken": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			s := d.Open(c.at.Add(time.Hour))
			s.AuthData = flip(s.AuthData)
			return d.Sign(s, c.decision("a"))
		}, "not signed by the phone"},
		"an id that is a path": {func(t *testing.T, d *phonetest.Device, c *clock) phone.Signed {
			v := c.decision("a")
			v.ID = "../../phones"
			return d.Sign(d.Open(c.at.Add(time.Hour)), v)
		}, "cannot be read"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s, d, c := registered(t)
			in := tc.make(t, d, c)
			refusedWith(t, s.Submit(in, holds), tc.want)
			id := strings.Repeat("a", 32)
			if err := s.Write(phone.Record{ID: id, Ticket: "T1", State: phone.Waiting, Received: c.at, Signed: in}, "decisions", id+".json"); err != nil {
				t.Fatal(err)
			}
			if got, err := s.Take(holds); got != nil || err != nil {
				t.Fatalf("take = %+v, %v", got, err)
			}
			rs, _ := s.Records()
			if len(rs) != 1 || rs[0].State != phone.Done || rs[0].Moved || !strings.Contains(rs[0].Text, tc.want) {
				t.Fatalf("records = %+v", rs)
			}
		})
	}
}

func TestASignatureCountsOnceAndShortly(t *testing.T) {
	s, d, c := registered(t)
	open := d.Open(c.at.Add(phone.SessionFor))
	in := d.Sign(open, c.decision("a"))
	if err := s.Submit(in, holds); err != nil {
		t.Fatal(err)
	}
	refusedWith(t, s.Submit(in, holds), "sent already")
	refusedWith(t, s.Submit(d.Sign(open, c.decision("b")), holds), "on its way")
	got, _ := s.Take(holds)
	refusedWith(t, s.Submit(d.Sign(open, c.decision("b")), holds), "on its way")
	if err := s.Finish(got.ID, true, "ok", nil); err != nil {
		t.Fatal(err)
	}
	refusedWith(t, s.Submit(in, holds), "sent already")

	// The same signature under a file name of its own is not a second one.
	id := strings.Repeat("c", 32)
	if err := s.Write(phone.Record{ID: id, Ticket: "T1", State: phone.Waiting, Received: c.at, Signed: in}, "decisions", id+".json"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Take(holds); got != nil || err != nil {
		t.Fatalf("a copy was handed out: %+v, %v", got, err)
	}

	late := d.Sign(open, c.decision("d"))
	c.at = c.at.Add(phone.SignedFor + time.Second)
	refusedWith(t, s.Submit(late, holds), "another time")
	early := c.decision("e")
	early.At += 600
	refusedWith(t, s.Submit(d.Sign(open, early), holds), "another time")
}

// A decision is about the ticket as it was shown: asked when it arrives and
// again when it is taken.
func TestATicketThatChangedIsNotDecidedAbout(t *testing.T) {
	s, d, c := registered(t)
	in := d.Sign(d.Open(c.at.Add(phone.SessionFor)), c.decision("a"))
	changed := func(v phone.Decision) error {
		if v.Ticket != "T1" || v.Commit != "c1" || v.Stand != "s1" {
			t.Fatalf("asked about %+v", v)
		}
		return fmt.Errorf("%w: the ticket changed", phone.ErrRefused)
	}
	refusedWith(t, s.Submit(in, changed), "the ticket changed")
	if err := s.Submit(in, holds); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Take(changed); got != nil || err != nil {
		t.Fatalf("take = %+v, %v", got, err)
	}
	if rs, _ := s.Records(); rs[0].State != phone.Done || rs[0].Moved || !strings.Contains(rs[0].Text, "the ticket changed") {
		t.Fatalf("record = %+v", rs[0])
	}
}

func TestOneOfManyCockpitsTakesADecision(t *testing.T) {
	s, d, c := registered(t)
	if err := s.Submit(d.Sign(d.Open(c.at.Add(phone.SessionFor)), c.decision("a")), holds); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	got := 0
	for range 12 {
		wg.Go(func() {
			v, err := s.Take(holds)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				t.Error(err)
			}
			if v != nil {
				got++
			}
		})
	}
	wg.Wait()
	if got != 1 {
		t.Fatalf("handed out %d times", got)
	}
}

// A cockpit that died with a decision in hand: nobody carries it out again,
// and the ticket can be decided about anew once it counts as lost.
func TestADecisionNobodyFinishedIsUnclear(t *testing.T) {
	s, d, c := registered(t)
	open := d.Open(c.at.Add(phone.SessionFor))
	if err := s.Submit(d.Sign(open, c.decision("a")), holds); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Take(holds); err != nil {
		t.Fatal(err)
	}
	c.at = c.at.Add(phone.UnclearAfter + time.Second)
	if rs, _ := s.Records(); !rs[0].Unclear(c.at) {
		t.Fatal("not unclear")
	}
	if got, _ := s.Take(holds); got != nil {
		t.Fatal("handed out again")
	}
	if err := s.Submit(d.Sign(open, c.decision("b")), holds); err != nil {
		t.Fatal(err)
	}
}

func TestARemovedPhoneDecidesNothing(t *testing.T) {
	s, d, c := registered(t)
	open := d.Open(c.at.Add(phone.SessionFor))
	if err := s.Submit(d.Sign(open, c.decision("a")), holds); err != nil {
		t.Fatal(err)
	}
	refusedWith(t, s.Remove("iPad"), "no phone is called")
	if err := s.Remove("iPhone"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Take(holds); got != nil || err != nil {
		t.Fatalf("take = %+v, %v", got, err)
	}
	refusedWith(t, s.Submit(d.Sign(open, c.decision("b")), holds), "not registered")
}

func TestACodeRegistersOnePhoneForAFewMinutesAndTries(t *testing.T) {
	c := &clock{at: time.Unix(1_800_000_000, 0)}
	s := newStore(t, c)
	d := phonetest.New(t, host)
	refusedWith(t, s.CheckCode("AAAA-AAAA"), "no code is open")
	code, err := s.NewCode("iPhone")
	if err != nil {
		t.Fatal(err)
	}
	// As a person types it.
	if err := s.CheckCode(" " + strings.ToLower(strings.Replace(code, "-", " ", 1))); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < phone.CodeTries; i++ {
		refusedWith(t, s.CheckCode("0000-0000"), "tries left")
	}
	refusedWith(t, s.CheckCode("0000-0000"), "last try")
	refusedWith(t, s.CheckCode(code), "no code is open")

	code, _ = s.NewCode("iPhone")
	c.at = c.at.Add(phone.CodeFor)
	refusedWith(t, s.CheckCode(code), "no code is open")
	if s.Enrolling() {
		t.Fatal("an expired code is open")
	}

	code, _ = s.NewCode("iPhone")
	for name, spoil := range map[string]func(*phonetest.Device){
		"another host":    func(d *phonetest.Device) { d.Origin = "https://evil.example" },
		"another site":    func(d *phonetest.Device) { d.Site = "evil.example" },
		"nobody verified": func(d *phonetest.Device) { d.Flags = phonetest.Present },
	} {
		o := phonetest.New(t, host)
		spoil(o)
		if _, err := s.Register(o.Registration(code), host); !errors.Is(err, phone.ErrRefused) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	other := d.Registration(code)
	other.ID = []byte("another id")
	if _, err := s.Register(other, host); !errors.Is(err, phone.ErrRefused) {
		t.Fatalf("an id the authenticator did not name: %v", err)
	}
	if _, err := s.Register(d.Registration(code), host); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Register(phonetest.New(t, host).Registration(code), host); !errors.Is(err, phone.ErrRefused) {
		t.Fatalf("a second phone on one code: %v", err)
	}
	if _, err := s.NewCode("iPhone"); !errors.Is(err, phone.ErrRefused) {
		t.Fatalf("a name twice: %v", err)
	}
	if ps, err := s.Phones(); err != nil || len(ps) != 1 || ps[0].Host != host {
		t.Fatalf("phones = %+v, %v", ps, err)
	}
}

// A waiting decision nobody can carry out any more is over without a cockpit:
// it says so, and does not stand in the way of the next one.
func TestADeadDecisionBlocksNothing(t *testing.T) {
	for name, end := range map[string]func(*testing.T, *phone.Store, *clock) *phonetest.Device{
		"its session ended": func(t *testing.T, s *phone.Store, c *clock) *phonetest.Device {
			c.at = c.at.Add(phone.SessionFor)
			return nil
		},
		"its phone was removed": func(t *testing.T, s *phone.Store, c *clock) *phonetest.Device {
			if err := s.Remove("iPhone"); err != nil {
				t.Fatal(err)
			}
			code, err := s.NewCode("new one")
			if err != nil {
				t.Fatal(err)
			}
			d := phonetest.New(t, host)
			d.Project = s.Project
			if _, err := s.Register(d.Registration(code), host); err != nil {
				t.Fatal(err)
			}
			return d
		},
	} {
		t.Run(name, func(t *testing.T) {
			s, d, c := registered(t)
			if err := s.Submit(d.Sign(d.Open(c.at.Add(phone.SessionFor)), c.decision("a")), holds); err != nil {
				t.Fatal(err)
			}
			if other := end(t, s, c); other != nil {
				d = other
			}
			rs, err := s.Current()
			if err != nil || len(rs) != 1 || rs[0].State != phone.Done || rs[0].Moved || rs[0].Text == "" {
				t.Fatalf("current = %+v, %v", rs, err)
			}
			if err := s.Submit(d.Sign(d.Open(c.at.Add(phone.SessionFor)), c.decision("b")), holds); err != nil {
				t.Fatal(err)
			}
			got, err := s.Take(holds)
			if err != nil || got == nil || got.ID != strings.Repeat("b", 32) {
				t.Fatalf("take = %+v, %v", got, err)
			}
		})
	}
}
