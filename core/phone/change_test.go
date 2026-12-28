package phone_test

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
)

func (c *clock) change(id string) phone.Change {
	return phone.Change{ID: strings.Repeat(id, 32), Kind: "create", Body: json.RawMessage(`{"title":"T"}`), At: c.at.Unix()}
}

type maker = func() (any, error)

func making(m maker) func(phone.Change) (maker, error) {
	return func(phone.Change) (maker, error) { return m, nil }
}

func carry(s *phone.Store, in phone.Signed, m maker) error {
	_, err := s.Carry(in, making(m))
	return err
}

func TestAChangeIsMadeOnce(t *testing.T) {
	s, d, c := registered(t)
	open := d.Open(c.at.Add(phone.SessionFor))
	n := 0
	do := func() (any, error) { n++; return "ABC123", nil }
	in := d.Change(open, c.change("a"))
	made, err := s.Carry(in, func(got phone.Change) (maker, error) {
		if got.Kind != "create" || string(got.Body) != `{"title":"T"}` {
			t.Errorf("read %+v", got)
		}
		return do, nil
	})
	if err != nil || string(made) != `"ABC123"` {
		t.Fatalf("%s, %v", made, err)
	}
	again := func(in phone.Signed, isSame bool) {
		t.Helper()
		err := carry(s, in, do)
		refusedWith(t, err, "sent before and went through")
		var before phone.MadeBefore
		if !errors.As(err, &before) || string(before.Made) != `"ABC123"` || before.IsSame != isSame {
			t.Fatalf("%+v; want ABC123 and same %v", before, isSame)
		}
	}
	again(in, true)
	// Pressed again after the answer was lost: signed anew, the same number.
	c.at = c.at.Add(3 * time.Hour)
	again(d.Change(open, c.change("a")), true)
	other := c.change("a")
	other.Body = json.RawMessage(`{"title":"U"}`)
	again(d.Change(open, other), false)
	if n != 1 {
		t.Fatalf("made %d times", n)
	}
	if err := carry(s, d.Change(open, c.change("b")), do); err != nil || n != 2 {
		t.Fatalf("another number: %v, made %d times", err, n)
	}
}

func TestAChangeUnderWayIsNotMadeBesideItself(t *testing.T) {
	s, d, c := registered(t)
	open := d.Open(c.at.Add(phone.SessionFor))
	never := func() (any, error) { t.Error("made a second time"); return nil, nil }
	if err := carry(s, d.Change(open, c.change("a")), func() (any, error) {
		err := carry(s, d.Change(open, c.change("a")), never)
		refusedWith(t, err, "being carried out")
		if phone.KindOf(err) != "busy" {
			t.Errorf("kind %q", phone.KindOf(err))
		}
		c.at = c.at.Add(phone.UnclearAfter)
		err = carry(s, d.Change(open, c.change("a")), never)
		refusedWith(t, err, "nobody knows how it ended")
		return "x", nil
	}); err != nil {
		t.Fatal(err)
	}

	var made sync.Map
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			if carry(s, d.Change(open, c.change("b")), func() (any, error) { return "x", nil }) == nil {
				made.Store(i, true)
			}
		})
	}
	wg.Wait()
	n := 0
	made.Range(func(_, _ any) bool { n++; return true })
	if n != 1 {
		t.Fatalf("made %d times", n)
	}
}

func TestAChangeThatFailedMayComeAgain(t *testing.T) {
	s, d, c := registered(t)
	in := d.Change(d.Open(c.at.Add(time.Hour)), c.change("a"))
	down := errors.New("no lane")
	if _, err := s.Carry(in, func(phone.Change) (maker, error) { return nil, down }); !errors.Is(err, down) {
		t.Fatal(err)
	}
	if err := carry(s, in, func() (any, error) { return nil, down }); !errors.Is(err, down) {
		t.Fatal(err)
	}
	if err := carry(s, in, func() (any, error) { return "x", nil }); err != nil {
		t.Fatal(err)
	}
}

func TestAChangeWithoutAValidSignatureIsNotEvenRead(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		in         func(*phone.Store, func(phone.Change) phone.Signed, *clock) phone.Signed
	}{
		{"another text", "changed since", func(_ *phone.Store, sign func(phone.Change) phone.Signed, c *clock) phone.Signed {
			in := sign(c.change("a"))
			in.Payload = strings.Replace(in.Payload, `"T"`, `"U"`, 1)
			return in
		}},
		{"signed too long ago", "another time", func(_ *phone.Store, sign func(phone.Change) phone.Signed, c *clock) phone.Signed {
			in := sign(c.change("a"))
			c.at = c.at.Add(phone.SignedFor + time.Second)
			return in
		}},
		{"signed for later", "another time", func(_ *phone.Store, sign func(phone.Change) phone.Signed, c *clock) phone.Signed {
			v := c.change("a")
			v.At += int64(phone.SignedFor.Seconds()) + 1
			return sign(v)
		}},
		{"the session is over", "hours ago", func(_ *phone.Store, sign func(phone.Change) phone.Signed, c *clock) phone.Signed {
			c.at = c.at.Add(time.Hour)
			return sign(c.change("a"))
		}},
		{"the phone was removed", "not registered", func(s *phone.Store, sign func(phone.Change) phone.Signed, c *clock) phone.Signed {
			if err := s.Remove("iPhone"); err != nil {
				t.Fatal(err)
			}
			return sign(c.change("a"))
		}},
		{"no number", "cannot be read", func(_ *phone.Store, sign func(phone.Change) phone.Signed, c *clock) phone.Signed {
			v := c.change("a")
			v.ID = "../../phones"
			return sign(v)
		}},
		{"nothing", "not registered", func(*phone.Store, func(phone.Change) phone.Signed, *clock) phone.Signed { return phone.Signed{} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, d, c := registered(t)
			open := d.Open(c.at.Add(time.Hour))
			in := tc.in(s, func(v phone.Change) phone.Signed { return d.Change(open, v) }, c)
			_, err := s.Carry(in, func(phone.Change) (maker, error) { t.Error("read"); return nil, nil })
			refusedWith(t, err, tc.want)
		})
	}
	// Signed for another project, or as another thing.
	s, d, c := registered(t)
	open := d.Open(c.at.Add(time.Hour))
	refusedWith(t, carry(s, d.Ask(open, c.ask("a")), nil), "not signed in this session")
	d.Project = "other"
	refusedWith(t, carry(s, d.Change(open, c.change("a")), nil), "not signed in this session")
}

func TestANumberIsKnownForDays(t *testing.T) {
	s, d, c := registered(t)
	n := 0
	do := func() (any, error) { n++; return "x", nil }
	send := func(id string) error { return carry(s, d.Change(d.Open(c.at.Add(time.Hour)), c.change(id)), do) }
	if err := send("a"); err != nil {
		t.Fatal(err)
	}
	c.at = c.at.Add(29 * 24 * time.Hour)
	refusedWith(t, send("a"), "went through")
	c.at = c.at.Add(2 * 24 * time.Hour)
	if err := send("a"); err != nil || n != 2 {
		t.Fatalf("after 31 days: %v, made %d times", err, n)
	}
}
