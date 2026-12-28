package web

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/phone/phonetest"
)

const phoneHost = "board.example.ts.net"

const toGrace = `{"ticket":"A","assignee":"grace","was":"ada"}`

// signing is a server with the registered phone d, and what a change it signed
// comes to there.
func signing(t *testing.T, src Source) (send func(phone.Signed) *httptest.ResponseRecorder, sign func(id, kind, body string) phone.Signed, d *phonetest.Device) {
	t.Helper()
	st := &phone.Store{Registry: &phone.Registry{Home: t.TempDir()}, Project: "p"}
	d = phonetest.New(t, phoneHost)
	d.Project = st.Project
	code, err := st.NewCode("iPhone")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Register(d.Registration(code), phoneHost); err != nil {
		t.Fatal(err)
	}
	h := (&Server{Source: src, AllowHost: phoneHost, Phones: st}).Handler()
	send = func(in phone.Signed) *httptest.ResponseRecorder {
		body, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("POST", "/api/changes", strings.NewReader(string(body)))
		r.Host = phoneHost
		r.Header.Set("Origin", "https://"+phoneHost)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	sign = func(id, kind, body string) phone.Signed {
		return d.Change(d.Open(time.Now().Add(time.Hour)), phone.Change{ID: strings.Repeat(id, 32), Kind: kind, Body: json.RawMessage(body), At: time.Now().Unix()})
	}
	return send, sign, d
}

func TestAPhoneGivesATicketToSomebodyOnce(t *testing.T) {
	src := &fakeSource{}
	send, sign, _ := signing(t, src)
	if w := send(sign("a", "assign", toGrace)); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := send(sign("a", "assign", toGrace)); w.Code != 409 || !strings.Contains(w.Body.String(), `"made":{}`) {
		t.Fatalf("sent twice: %d %s", w.Code, w.Body)
	}
	if w := send(sign("a", "assign", `{"ticket":"A","assignee":"linus","was":"ada"}`)); w.Code != 409 || !strings.Contains(w.Body.String(), `"before":{}`) {
		t.Fatalf("other content under the same number: %d %s", w.Code, w.Body)
	}
	if want := []string{"ada>grace@A"}; !slices.Equal(src.assigned, want) {
		t.Fatalf("written %v; want %v", src.assigned, want)
	}
	// Nobody, and a write that stands although it could not be queued.
	if w := send(sign("b", "assign", `{"ticket":"A","assignee":"","was":"grace"}`)); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := send(sign("c", "assign", `{"ticket":"A","assignee":"unqueued","was":""}`)); w.Code != 200 || !strings.Contains(w.Body.String(), `"push_error":"not queued"`) || !strings.Contains(w.Body.String(), `"unqueued":{"A":"not queued"}`) {
		t.Fatalf("not queued: %d %s", w.Code, w.Body)
	}
	// A refused write made nothing: the number is free for the next try.
	if w := send(sign("d", "assign", `{"ticket":"A","assignee":"taken","was":""}`)); w.Code != 409 || !strings.Contains(w.Body.String(), "belongs to grace") {
		t.Fatalf("refused: %d %s", w.Code, w.Body)
	}
	if w := send(sign("d", "assign", toGrace)); w.Code != 200 {
		t.Fatalf("after a refusal: %d %s", w.Code, w.Body)
	}
}

const wholeTicket = `{"title":" T ","goal":"g","context":"c","dod":["d",""],"tags":["web"],"assignee":"ada","board":"default","epic":""}`

func TestAPhoneCreatesATicketOnce(t *testing.T) {
	src := &fakeSource{}
	send, sign, _ := signing(t, src)
	w := send(sign("a", "create", wholeTicket))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"id":"N"`) || !strings.Contains(w.Body.String(), `"handle":"N"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := send(sign("a", "create", wholeTicket)); w.Code != 409 || !strings.Contains(w.Body.String(), `"made":{"handle":"N","id":"N"}`) {
		t.Fatalf("sent twice: %d %s", w.Code, w.Body)
	}
	if w := send(sign("a", "create", strings.Replace(wholeTicket, `"g"`, `"h"`, 1))); w.Code != 409 || !strings.Contains(w.Body.String(), `"before":{"handle":"N","id":"N"}`) {
		t.Fatalf("another text under the same number: %d %s", w.Code, w.Body)
	}
	if want := []string{"ticket:{Title: T  Goal:g Context:c DoD:[d] Tags:[web] Assignee:ada Board:default}"}; !slices.Equal(src.assigned, want) {
		t.Fatalf("written %q; want %q", src.assigned, want)
	}
	// Made although not queued: it is answered as made, and stays made.
	body := strings.Replace(wholeTicket, " T ", "unqueued", 1)
	for i, code := range []int{200, 409} {
		w := send(sign("b", "create", body))
		if w.Code != code || !strings.Contains(w.Body.String(), `"not_queued":"not queued"`) || !strings.Contains(w.Body.String(), `"unqueued":{"N":"not queued"}`) {
			t.Fatalf("not queued, press %d: %d %s", i+1, w.Code, w.Body)
		}
	}
	// A ticket that was not made leaves the number free.
	if w := send(sign("c", "create", strings.Replace(wholeTicket, " T ", "full", 1))); w.Code != 500 {
		t.Fatalf("not made: %d %s", w.Code, w.Body)
	}
	if w := send(sign("c", "create", wholeTicket)); w.Code != 200 || len(src.assigned) != 3 {
		t.Fatalf("after a failure: %d %s, written %q", w.Code, w.Body, src.assigned)
	}
}

// The ticket exists by the time the epic is asked: what fails there is told
// beside it, and never frees the number for a second ticket.
func TestAPhoneCreatesATicketIntoAnEpic(t *testing.T) {
	for _, c := range []struct{ name, epic, want string }{
		{"there", "login", ""},
		{"gone", "nowhere", "not found"},
		{"closed", "shut", "is closed"},
	} {
		t.Run(c.name, func(t *testing.T) {
			src := &fakeSource{}
			send, sign, _ := signing(t, src)
			body := strings.Replace(wholeTicket, `"epic":""`, `"epic":"`+c.epic+`"`, 1)
			for i, code := range []int{200, 409} {
				w := send(sign("a", "create", body))
				got := w.Body.String()
				if w.Code != code || !strings.Contains(got, `"id":"N"`) || strings.Contains(got, `"epic_error"`) != (c.want != "") || !strings.Contains(got, c.want) {
					t.Fatalf("press %d: %d %s", i+1, w.Code, got)
				}
				if code == 409 && !strings.Contains(got, `"made":`) {
					t.Fatalf("sent twice: %s", got)
				}
			}
			want := 1
			if c.want == "" {
				want = 2
				if src.assigned[1] != ">login/N" {
					t.Fatalf("written %q", src.assigned)
				}
			}
			if len(src.assigned) != want {
				t.Fatalf("written %q", src.assigned)
			}
		})
	}
}

func TestAChangeThatDoesNotHoldWritesNothing(t *testing.T) {
	src := &fakeSource{}
	send, sign, d := signing(t, src)
	// Every part of the change is under the signature.
	for _, part := range []string{`\"A\"`, "grace", "ada", "assign"} {
		in := sign("a", "assign", toGrace)
		b, _ := json.Marshal(in.Payload)
		changed := strings.Replace(string(b), part, strings.Replace(part, part[len(part)/2:len(part)/2+1], "x", 1), 1)
		if err := json.Unmarshal([]byte(changed), &in.Payload); err != nil || changed == string(b) {
			t.Fatalf("%s: not spoilt: %v", part, err)
		}
		if w := send(in); w.Code != 409 {
			t.Errorf("%s changed: %d %s", part, w.Code, w.Body)
		}
	}
	for _, c := range []struct{ name, kind, body string }{
		{"a new ticket with an assignment's body", "create", toGrace},
		{"a field nobody knows on a new ticket", "create", strings.Replace(wholeTicket, `"goal"`, `"status":"done","goal"`, 1)},
		{"a lane", "create", strings.Replace(wholeTicket, `"goal"`, `"lane":"done","goal"`, 1)},
		{"a lane in capitals", "create", strings.Replace(wholeTicket, `"goal"`, `"Lane":"done","goal"`, 1)},
		{"a follow-up", "create", strings.Replace(wholeTicket, `"goal"`, `"follows":"ABC123","goal"`, 1)},
		{"a blank follow-up", "create", strings.Replace(wholeTicket, `"goal"`, `"follows":" ","goal"`, 1)},
		{"a number for a title", "create", strings.Replace(wholeTicket, `" T "`, `1`, 1)},
		{"a kind nobody knows", "delete", `{}`},
		{"a field nobody knows", "assign", `{"ticket":"A","assignee":"grace","was":"ada","status":"done"}`},
		{"no ticket named", "assign", `{"assignee":"grace","was":""}`},
		{"no assignee named", "assign", `{"ticket":"A","was":""}`},
		{"a null assignee", "assign", `{"ticket":"A","assignee":null,"was":""}`},
		{"nobody shown", "assign", `{"ticket":"A","assignee":"grace"}`},
		{"a number for a name", "assign", `{"ticket":"A","assignee":1,"was":""}`},
	} {
		if w := send(sign("a", c.kind, c.body)); w.Code != 409 || !strings.Contains(w.Body.String(), "reload the page") {
			t.Errorf("%s: %d %s; want 409", c.name, w.Code, w.Body)
		}
	}
	// Every part of a new ticket is under the signature too.
	for _, part := range []string{" T ", `\"g\"`, `\"c\"`, `\"d\"`, "web", "ada", "default", "epic", "create"} {
		in := sign("a", "create", wholeTicket)
		b, _ := json.Marshal(in.Payload)
		changed := strings.Replace(string(b), part, strings.Replace(part, part[len(part)/2:len(part)/2+1], "x", 1), 1)
		if err := json.Unmarshal([]byte(changed), &in.Payload); err != nil || changed == string(b) {
			t.Fatalf("%s: not spoilt: %v", part, err)
		}
		if w := send(in); w.Code != 409 {
			t.Errorf("%s changed: %d %s", part, w.Code, w.Body)
		}
	}
	for _, c := range []struct{ name, body, want string }{
		{"every field missing", `{}`, "title, goal, context, dod, assignee"},
		{"blank fields", `{"title":" ","goal":"g","context":"\n","dod":["  "],"assignee":"ada"}`, "title, context, dod"},
	} {
		if w := send(sign("a", "create", c.body)); w.Code != 400 || !strings.Contains(w.Body.String(), "needs "+c.want) {
			t.Errorf("%s: %d %s; want 400 naming %s", c.name, w.Code, w.Body, c.want)
		}
	}
	d.Project = "another"
	if w := send(sign("a", "assign", toGrace)); w.Code != 409 || !strings.Contains(w.Body.String(), "for this project") {
		t.Errorf("signed for another project: %d %s", w.Code, w.Body)
	}
	d.Project = "p"
	if len(src.assigned) != 0 {
		t.Fatalf("written: %v", src.assigned)
	}
	// Nothing of that used up the number.
	if w := send(sign("a", "create", wholeTicket)); w.Code != 200 || len(src.assigned) != 1 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestAChangeOverTheLimitSaysSo(t *testing.T) {
	src := &fakeSource{}
	send, sign, _ := signing(t, src)
	// Quotes are escaped twice on the way, so far fewer of them are over.
	for name, long := range map[string]string{"text": strings.Repeat("a", 1<<20), "quotes": strings.Repeat(`\"`, 300_000)} {
		w := send(sign("a", "create", strings.Replace(wholeTicket, `"c"`, `"`+long+`"`, 1)))
		if w.Code != 400 || !strings.Contains(w.Body.String(), "the request is over 1048576 bytes") {
			t.Errorf("%s: %d %.200s; want 400 naming the limit", name, w.Code, w.Body)
		}
	}
	if len(src.assigned) != 0 {
		t.Fatalf("written: %v", src.assigned)
	}
}

// From outside only a registered phone writes, and only once it knew who held
// it: a page that made its session itself has nothing to show.
func TestOnlyARegisteredDeviceThatCheckedThePersonWrites(t *testing.T) {
	src := &fakeSource{}
	send, sign, d := signing(t, src)
	stranger := phonetest.New(t, phoneHost)
	stranger.Project = d.Project
	posing := phonetest.New(t, phoneHost)
	posing.Project, posing.ID = d.Project, d.ID
	touched := *d
	touched.Flags = phonetest.Present
	elsewhere := *d
	elsewhere.Origin, elsewhere.Site = "https://evil.example", "evil.example"
	for _, c := range []struct {
		name, want string
		by         *phonetest.Device
	}{
		{"a phone nobody registered", "not registered", stranger},
		{"a page that names a registered phone", "not signed by the device", posing},
		{"a touch that checked nobody", "did not check who holds it", &touched},
		{"a passkey used on another site", "not on " + phoneHost, &elsewhere},
	} {
		for kind, body := range map[string]string{"assign": toGrace, "create": wholeTicket} {
			in := c.by.Change(c.by.Open(time.Now().Add(time.Hour)), phone.Change{ID: strings.Repeat("a", 32), Kind: kind, Body: json.RawMessage(body), At: time.Now().Unix()})
			if w := send(in); w.Code != 409 || !strings.Contains(w.Body.String(), c.want) {
				t.Errorf("%s, %s: %d %s; want 409 with %s", c.name, kind, w.Code, w.Body, c.want)
			}
		}
	}
	if len(src.assigned) != 0 {
		t.Fatalf("written: %v", src.assigned)
	}
	// Another site's page sends the phone's own request.
	in := sign("a", "create", wholeTicket)
	raw, _ := json.Marshal(in)
	for _, origin := range []string{"https://evil.example", "http://" + phoneHost, "null", ""} {
		r := httptest.NewRequest("POST", "/api/changes", strings.NewReader(string(raw)))
		r.Host = phoneHost
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		(&Server{Source: src, AllowHost: phoneHost}).Handler().ServeHTTP(w, r)
		if w.Code != 403 {
			t.Errorf("origin %q: %d %s; want 403", origin, w.Code, w.Body)
		}
	}
	if len(src.assigned) != 0 {
		t.Fatalf("written: %v", src.assigned)
	}
	if w := send(sign("a", "assign", toGrace)); w.Code != 200 || len(src.assigned) != 1 {
		t.Fatalf("the phone itself: %d %s", w.Code, w.Body)
	}
}
