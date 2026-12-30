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

const wholeTicket = `{"title":" T ","goal":"g","context":"c","dod":["d",""],"tags":["web"],"assignee":"ada"}`

func TestAPhoneCreatesATicketAndGivesOneToSomebody(t *testing.T) {
	src := &fakeSource{}
	send, sign, _ := signing(t, src)
	w := send(sign("a", "create", wholeTicket))
	var made Created
	if err := json.Unmarshal(w.Body.Bytes(), &made); err != nil || w.Code != 200 || made.Handle != "N" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := send(sign("b", "assign", `{"ticket":"A","assignee":"grace","was":"ada"}`)); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if want := []string{"ticket:{Title:T Goal:g Context:c DoD:[d] Tags:[web] Assignee:ada Board:}", "ada>grace@A signed"}; !slices.Equal(src.assigned, want) {
		t.Fatalf("written %v; want %v", src.assigned, want)
	}
	if w := send(sign("a", "create", strings.Replace(wholeTicket, "\"g\"", "\"h\"", 1))); w.Code != 409 || !strings.Contains(w.Body.String(), `"before":{"id":"N"`) {
		t.Fatalf("another text under the same number: %d %s", w.Code, w.Body)
	}
	if w := send(sign("a", "create", wholeTicket)); w.Code != 409 || !strings.Contains(w.Body.String(), `"made":{"id":"N","handle":"N"`) || len(src.assigned) != 2 {
		t.Fatalf("sent twice: %d %s, written %v", w.Code, w.Body, src.assigned)
	}
}

func TestAChangeThatDoesNotHoldWritesNothing(t *testing.T) {
	src := &fakeSource{}
	send, sign, _ := signing(t, src)
	// Every part of the ticket is under the signature.
	for _, part := range []string{" T ", `\"g\"`, `\"c\"`, `\"d\"`, "web", "ada", "create"} {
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
	for _, c := range []struct {
		name, kind, body, want string
		code                   int
	}{
		{"a field is missing", "create", `{"title":"T"}`, `"missing":["goal","context","dod","assignee"]`, 400},
		{"a line break in the title", "create", strings.Replace(wholeTicket, " T ", `T\nstatus: done`, 1), "line break", 400},
		{"a field nobody knows", "create", strings.Replace(wholeTicket, `"goal"`, `"status":"done","goal"`, 1), "reload the page", 409},
		{"a kind nobody knows", "delete", `{}`, "reload the page", 409},
		{"no ticket named", "assign", `{"assignee":"ada","was":""}`, "want", 400},
		{"no assignee named", "assign", `{"ticket":"A","was":""}`, "want", 400},
	} {
		if w := send(sign("a", c.kind, c.body)); w.Code != c.code || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%s: %d %s; want %d with %s", c.name, w.Code, w.Body, c.code, c.want)
		}
	}
	if len(src.assigned) != 0 {
		t.Fatalf("written: %v", src.assigned)
	}
	// Nothing of that used up the number.
	if w := send(sign("a", "create", wholeTicket)); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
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
		for kind, body := range map[string]string{"create": wholeTicket, "assign": `{"ticket":"A","assignee":"grace","was":"ada"}`} {
			in := c.by.Change(c.by.Open(time.Now().Add(time.Hour)), phone.Change{ID: strings.Repeat("a", 32), Kind: kind, Body: json.RawMessage(body), At: time.Now().Unix()})
			if w := send(in); w.Code != 409 || !strings.Contains(w.Body.String(), c.want) {
				t.Errorf("%s, %s: %d %s; want 409 with %s", c.name, kind, w.Code, w.Body, c.want)
			}
		}
	}
	if len(src.assigned) != 0 {
		t.Fatalf("written: %v", src.assigned)
	}
	if w := send(sign("a", "create", wholeTicket)); w.Code != 200 || len(src.assigned) != 1 {
		t.Fatalf("the phone itself: %d %s", w.Code, w.Body)
	}
}
