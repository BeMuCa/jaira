package phone_test

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/phone/phonetest"
)

func (c *clock) ask(id string) phone.Ask {
	return phone.Ask{ID: strings.Repeat(id, 32), Kind: "explain", Ticket: "T1", Text: "note: edge: no test", At: c.at.Unix()}
}

// answers is what the open page reads of the asks it names.
func answers(t *testing.T, s *phone.Store, d *phonetest.Device, c *clock, ids ...string) []phone.AskRecord {
	t.Helper()
	l := phone.Look{At: c.at.Unix()}
	for _, id := range ids {
		l.IDs = append(l.IDs, strings.Repeat(id, 32))
	}
	got, err := s.Answers(d.Look(d.Open(c.at.Add(time.Hour)), l))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestAnAskGoesToTheCockpitOnceAndItsAnswerBack(t *testing.T) {
	s, d, c := registered(t)
	if err := s.SubmitAsk(d.Ask(d.Open(c.at.Add(time.Hour)), c.ask("a"))); err != nil {
		t.Fatal(err)
	}
	if got := answers(t, s, d, c, "a", "b"); len(got) != 1 || got[0].State != phone.Waiting {
		t.Fatalf("waiting = %+v", got)
	}
	// No decision, and none is handed out as one.
	if got, err := s.Take(holds); got != nil || err != nil {
		t.Fatalf("take = %+v, %v", got, err)
	}
	var wg sync.WaitGroup
	taken := make(chan phone.Ask, 12)
	for range 12 {
		wg.Go(func() {
			a, err := s.TakeAsk()
			if err != nil {
				t.Error(err)
			}
			if a != nil {
				taken <- *a
			}
		})
	}
	wg.Wait()
	close(taken)
	if len(taken) != 1 {
		t.Fatalf("handed out %d times", len(taken))
	}
	if a := <-taken; a != c.ask("a") {
		t.Fatalf("ask = %+v", a)
	}
	id := strings.Repeat("a", 32)
	if err := s.FinishAsk(id, true, "why"); err != nil {
		t.Fatal(err)
	}
	refusedWith(t, s.FinishAsk(id, false, "x"), "is being answered")
	if got := answers(t, s, d, c, "a"); got[0].State != phone.Done || !got[0].OK || got[0].Answer != "why" {
		t.Fatalf("done = %+v", got)
	}
}

// Whatever is wrong with the signature: not filed, and dropped into the queue
// past that check, handed to no cockpit, so no model is asked. A look signed
// so reads nothing and opens no page.
func TestAnAskNobodyMaySignIsRefusedTwice(t *testing.T) {
	hour := func(c *clock) time.Time { return c.at.Add(time.Hour) }
	cases := map[string]struct {
		session func(*testing.T, *phonetest.Device, *clock) (*phonetest.Device, phone.Session)
		want    string
	}{
		"no session": {func(t *testing.T, d *phonetest.Device, c *clock) (*phonetest.Device, phone.Session) {
			return d, phone.Session{}
		}, "not registered"},
		"another phone": {func(t *testing.T, d *phonetest.Device, c *clock) (*phonetest.Device, phone.Session) {
			o := phonetest.New(t, host)
			return o, o.Open(hour(c))
		}, "not registered"},
		"expired": {func(t *testing.T, d *phonetest.Device, c *clock) (*phonetest.Device, phone.Session) {
			return d, d.Open(c.at)
		}, "open it with Face ID again"},
		"another key": {func(t *testing.T, d *phonetest.Device, c *clock) (*phonetest.Device, phone.Session) {
			s := d.Open(hour(c))
			d.Session = phonetest.New(t, host).Session
			return d, s
		}, "not signed in this session"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s, d, c := registered(t)
			by, session := tc.session(t, d, c)
			in := by.Ask(session, c.ask("a"))
			refusedWith(t, s.SubmitAsk(in), tc.want)
			drop(t, s, c, in)
			_, err := s.Answers(by.Look(session, phone.Look{At: c.at.Unix()}))
			refusedWith(t, err, tc.want)
			if _, err := os.Stat(s.PageOpenFile()); err == nil {
				t.Fatal("the page counts as open")
			}
		})
	}
}

// drop files in past every check; no cockpit may get it.
func drop(t *testing.T, s *phone.Store, c *clock, in phone.Signed) {
	t.Helper()
	id := strings.Repeat("a", 32)
	if err := s.Write(phone.AskRecord{ID: id, State: phone.Waiting, Received: c.at, Signed: in}, "asks", id+".json"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.TakeAsk(); got != nil || err != nil {
		t.Fatalf("take = %+v, %v", got, err)
	}
}

func TestWhatIsSignedAsOneThingIsNoOther(t *testing.T) {
	s, d, c := registered(t)
	open := d.Open(c.at.Add(time.Hour))
	refusedWith(t, s.SubmitAsk(d.Sign(open, c.decision("a"))), "not signed in this session")
	refusedWith(t, s.Submit(d.Ask(open, c.ask("a")), holds), "not signed in this session")
	_, err := s.Answers(d.Ask(open, c.ask("a")))
	refusedWith(t, err, "not signed in this session")
	for name, spoil := range map[string]func(*phone.Ask){
		"an id that is a path":  func(a *phone.Ask) { a.ID = "../../phones" },
		"a kind that is a flag": func(a *phone.Ask) { a.Kind = "--ok" },
		"no kind":               func(a *phone.Ask) { a.Kind = "" },
	} {
		a := c.ask("a")
		spoil(&a)
		if err := s.SubmitAsk(d.Ask(open, a)); err == nil || !strings.Contains(err.Error(), "cannot be read") {
			t.Errorf("%s: %v", name, err)
		}
	}
	_, err = s.Answers(d.Look(open, phone.Look{IDs: []string{"../phones"}, At: c.at.Unix()}))
	refusedWith(t, err, "cannot be read")
}

func TestAnAskCountsOnceAndShortly(t *testing.T) {
	s, d, c := registered(t)
	open := d.Open(c.at.Add(phone.SessionFor))
	in := d.Ask(open, c.ask("a"))
	if err := s.SubmitAsk(in); err != nil {
		t.Fatal(err)
	}
	refusedWith(t, s.SubmitAsk(in), "sent already")
	late := d.Ask(open, c.ask("b"))
	look := d.Look(open, phone.Look{At: c.at.Unix()})
	c.at = c.at.Add(phone.SignedFor + time.Second)
	refusedWith(t, s.SubmitAsk(late), "another time")
	_, err := s.Answers(look)
	refusedWith(t, err, "another time")

	// Nobody took it while the person waited: nobody answers it now.
	if got, err := s.TakeAsk(); got != nil || err != nil {
		t.Fatalf("take = %+v, %v", got, err)
	}
	if got := answers(t, s, d, c, "a"); got[0].State != phone.Done || got[0].OK || !strings.Contains(got[0].Answer, "in time") {
		t.Fatalf("answers = %+v", got)
	}

	// Off file once its signature could not be sent again anyway.
	c.at = c.at.Add(10 * time.Minute)
	if err := s.SubmitAsk(d.Ask(open, c.ask("c"))); err != nil {
		t.Fatal(err)
	}
	if got := answers(t, s, d, c, "a"); len(got) != 0 {
		t.Fatalf("still on file: %+v", got)
	}
	refusedWith(t, s.SubmitAsk(in), "another time")
}

func TestARemovedPhoneAsksNothing(t *testing.T) {
	s, d, c := registered(t)
	open := d.Open(c.at.Add(time.Hour))
	if err := s.SubmitAsk(d.Ask(open, c.ask("a"))); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove("iPhone"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.TakeAsk(); got != nil || err != nil {
		t.Fatalf("take = %+v, %v", got, err)
	}
	_, err := s.Answers(d.Look(open, phone.Look{At: c.at.Unix()}))
	refusedWith(t, err, "not registered")
}
