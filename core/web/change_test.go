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
		{"a new ticket", "create", `{"title":"T","goal":"g","context":"c","dod":["d"],"tags":[],"assignee":"ada"}`},
		{"a new ticket with an assignment's body", "create", toGrace},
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
	d.Project = "another"
	if w := send(sign("a", "assign", toGrace)); w.Code != 409 || !strings.Contains(w.Body.String(), "for this project") {
		t.Errorf("signed for another project: %d %s", w.Code, w.Body)
	}
	d.Project = "p"
	if len(src.assigned) != 0 {
		t.Fatalf("written: %v", src.assigned)
	}
	// Nothing of that used up the number.
	if w := send(sign("a", "assign", toGrace)); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

// From outside only a registered phone writes, and only once it knew who held
// it: a page that made its session itself has nothing to show.
func TestOnlyARegisteredPhoneAfterFaceIDWrites(t *testing.T) {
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
		{"a page that names a registered phone", "not signed by the phone", posing},
		{"a touch without Face ID", "did not check who holds it", &touched},
		{"a passkey used on another site", "not on " + phoneHost, &elsewhere},
	} {
		in := c.by.Change(c.by.Open(time.Now().Add(time.Hour)), phone.Change{ID: strings.Repeat("a", 32), Kind: "assign", Body: json.RawMessage(toGrace), At: time.Now().Unix()})
		if w := send(in); w.Code != 409 || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%s: %d %s; want 409 with %s", c.name, w.Code, w.Body, c.want)
		}
	}
	if len(src.assigned) != 0 {
		t.Fatalf("written: %v", src.assigned)
	}
	if w := send(sign("a", "assign", toGrace)); w.Code != 200 || len(src.assigned) != 1 {
		t.Fatalf("the phone itself: %d %s", w.Code, w.Body)
	}
}
