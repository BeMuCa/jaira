package phone_test

import (
	"os"
	"path/filepath"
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
	if err := s.FinishAsk(id, true, "why", nil); err != nil {
		t.Fatal(err)
	}
	refusedWith(t, s.FinishAsk(id, false, "x", nil), "is being answered")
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
	again := s.SubmitAsk(in)
	refusedWith(t, again, "sent already")
	// It is on file and will be carried out: never "not done".
	if kind := phone.KindOf(again); kind != "unclear" {
		t.Errorf("kind = %q, want unclear", kind)
	}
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

// The last answer of a kind outlives its ask, and only an open session reads it.
func TestTheLastAnswerOfAKindIsKeptForAnUnlockedPage(t *testing.T) {
	s, d, c := registered(t)
	open := d.Open(c.at.Add(time.Hour))
	submit := func(id, kind string, keep bool) {
		t.Helper()
		a := c.ask(id)
		a.Kind, a.Keep = kind, keep
		if err := s.SubmitAsk(d.Ask(open, a)); err != nil {
			t.Fatal(err)
		}
		if got, err := s.TakeAsk(); err != nil || got == nil {
			t.Fatalf("take = %+v, %v", got, err)
		}
	}
	finish := func(id string, ok bool, answer string) {
		t.Helper()
		if err := s.FinishAsk(strings.Repeat(id, 32), ok, answer, nil); err != nil {
			t.Fatal(err)
		}
	}
	last := func(kinds ...string) string {
		t.Helper()
		got, err := s.Answers(d.Look(d.Open(c.at.Add(time.Hour)), phone.Look{Last: kinds, At: c.at.Unix()}))
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, r := range got {
			if r.State != phone.Done || !r.OK || len(r.Signed.Payload) > 0 {
				t.Fatalf("last = %+v", r)
			}
			out = append(out, r.Kind+"="+r.Answer)
		}
		return strings.Join(out, " ")
	}

	if got := last("view-a", "view-b"); got != "" {
		t.Fatalf("before any answer: %q", got)
	}
	submit("a", "view-a", true)
	finish("a", true, "one")
	submit("b", "view-b", false)
	finish("b", true, "not kept")
	submit("c", "view-a", true)
	finish("c", false, "refused")
	if got := last("view-a", "view-b"); got != "view-a=one" {
		t.Fatalf("last = %q", got)
	}

	// Two of a kind at once: the one asked for later stays, whichever ends last.
	submit("d", "view-a", true)
	c.at = c.at.Add(time.Second)
	submit("e", "view-a", true)
	finish("e", true, "newer")
	finish("d", true, "older")
	// Long after the asks themselves went.
	c.at = c.at.Add(30 * time.Hour)
	if got := last("view-a"); got != "view-a=newer" {
		t.Fatalf("last = %q", got)
	}

	// Without a session that holds, nothing; nor by a name that is no kind.
	_, err := s.Answers(d.Look(open, phone.Look{Last: []string{"view-a"}, At: c.at.Unix()}))
	refusedWith(t, err, "hours ago")
	_, err = s.Answers(d.Look(d.Open(c.at.Add(time.Hour)), phone.Look{Last: []string{"../page"}, At: c.at.Unix()}))
	if err == nil {
		t.Fatal("read a file that is no kind's")
	}

	// A damaged file is none, and the next answer replaces it.
	files, _ := filepath.Glob(filepath.Join(s.Home, "phone", "projects", "*", "last", "view-a.json"))
	if len(files) != 1 {
		t.Fatalf("files = %v", files)
	}
	if err := os.WriteFile(files[0], []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := last("view-a"); got != "" {
		t.Fatalf("damaged: %q", got)
	}
	open = d.Open(c.at.Add(time.Hour))
	submit("f", "view-a", true)
	finish("f", true, "again")
	if got := last("view-a"); got != "view-a=again" {
		t.Fatalf("last = %q", got)
	}
}
