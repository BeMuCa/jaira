package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
)

// secretText is in every message of the fakeSource.
const secretText = "for grace alone"

// fromSameUser settles who holds the browser's connection: a test's request has
// none.
func fromSameUser(t *testing.T, same bool) {
	t.Helper()
	was := samePerson
	samePerson = func(*http.Request) bool { return same }
	t.Cleanup(func() { samePerson = was })
}

func TestMessagesAreForThePersonAlone(t *testing.T) {
	src := &fakeSource{}
	send, sign, _ := signing(t, src)
	h := (&Server{Source: src, AllowHost: phoneHost, Phones: &phone.Store{Registry: &phone.Registry{Home: t.TempDir()}, Project: "p"}}).Handler()
	body := map[string]string{"send": `{"to":"grace","text":"hi"}`, "read": `{"keys":["k"]}`, "done": `{"keys":["k"]}`, "close": `{"questions":[{"file":"f","text":"Q?"}]}`}
	forwarded := []string{"X-Forwarded-For", "100.64.0.7"}
	for _, c := range []struct {
		name, host string
		hdr        []string
		same       bool
		read       int // what GET /api/messages and the writes answer
		write      int
	}{
		{"on this computer", "127.0.0.1:7420", nil, true, 200, 200},
		{"another user of this computer", "127.0.0.1:7420", nil, false, 403, 403},
		{"through the proxy", phoneHost, nil, true, 403, 403},
		{"through a proxy that rewrites Host", "127.0.0.1:7420", forwarded, true, 403, 403},
	} {
		t.Run(c.name, func(t *testing.T) {
			fromSameUser(t, c.same)
			src.assigned = nil
			ask := func(method, path, body string) *httptest.ResponseRecorder {
				r := httptest.NewRequest(method, path, strings.NewReader(body))
				r.Host = c.host
				r.Header.Set("Content-Type", "application/json")
				for i := 0; i+1 < len(c.hdr); i += 2 {
					r.Header.Set(c.hdr[i], c.hdr[i+1])
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				return w
			}
			w := ask("GET", "/api/messages?with=grace", "")
			if w.Code != c.read || strings.Contains(w.Body.String(), secretText) != (c.read == 200) {
				t.Errorf("read: %d %s; want %d", w.Code, w.Body, c.read)
			}
			for path, body := range body {
				path = "/api/messages/" + path
				if strings.HasSuffix(path, "close") {
					path = "/api/questions/close"
				}
				if w := ask("POST", path, body); w.Code != c.write {
					t.Errorf("%s: %d %s; want %d", path, w.Code, w.Body, c.write)
				}
			}
			if (len(src.assigned) == len(body)) != (c.write == 200) {
				t.Errorf("written: %v", src.assigned)
			}
			if w := ask("GET", "/api/messages/unread", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"unread":3`) {
				t.Errorf("the number: %d %s", w.Code, w.Body)
			}
		})
	}

	// A registered device signs each of the writes.
	src.assigned = nil
	id := 'a'
	for _, c := range [][2]string{{"message", body["send"]}, {"read", body["read"]}, {"done", body["done"]}, {"close", body["close"]}} {
		if w := send(sign(string(id), c[0], c[1])); w.Code != 200 {
			t.Errorf("signed %s: %d %s", c[0], w.Code, w.Body)
		}
		id++
	}
	if want := []string{"message:grace:hi", "done=false:[k]", "done=true:[k]", "close:[{f Q?}]"}; !slices.Equal(src.assigned, want) {
		t.Errorf("written %v; want %v", src.assigned, want)
	}
	// Changed on the way, it holds no more; the same one sent again is not sent twice.
	in := sign("e", "message", body["send"])
	in.Payload = strings.Replace(in.Payload, "grace", "mallory", 1)
	if w := send(in); w.Code != 409 {
		t.Errorf("changed after signing: %d %s", w.Code, w.Body)
	}
	again := sign("a", "message", body["send"])
	if w := send(again); w.Code != 409 || !strings.Contains(w.Body.String(), `"made":`) || len(src.assigned) != 4 {
		t.Errorf("sent twice: %d %s, written %v", w.Code, w.Body, src.assigned)
	}
	if w := send(sign("0", "close", `{"questions":[]}`)); w.Code != 400 {
		t.Errorf("closing nothing: %d %s", w.Code, w.Body)
	}
	for _, bad := range []string{`{"to":"","text":"hi"}`, `{"to":"grace","text":" "}`} {
		if w := send(sign("f", "message", bad)); w.Code != 400 {
			t.Errorf("%s: %d %s", bad, w.Code, w.Body)
		}
	}
}

// Read through the proxy by an unlocked device, and by nobody else.
func TestAnUnlockedDeviceReadsTheMessages(t *testing.T) {
	st := &phone.Store{Registry: &phone.Registry{Home: t.TempDir()}, Project: "p"}
	_, _, d := signing(t, &fakeSource{})
	code, err := st.NewCode("iPhone")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Register(d.Registration(code), phoneHost); err != nil {
		t.Fatal(err)
	}
	h := (&Server{Source: &fakeSource{}, AllowHost: phoneHost, Phones: st}).Handler()
	for _, c := range []struct {
		name string
		look phone.Signed
		want int
	}{
		{"an open session", d.Look(d.Open(time.Now().Add(time.Hour)), phone.Look{At: time.Now().Unix()}), 200},
		{"one that ended", d.Look(d.Open(time.Now().Add(-time.Minute)), phone.Look{At: time.Now().Unix()}), 409},
		{"an old look", d.Look(d.Open(time.Now().Add(time.Hour)), phone.Look{At: time.Now().Add(-time.Hour).Unix()}), 409},
		{"none", phone.Signed{}, 409},
	} {
		body, err := json.Marshal(c.look)
		if err != nil {
			t.Fatal(err)
		}
		for path, text := range map[string]string{"/api/messages?with=grace": secretText, "/api/questions": "Which one?"} {
			r := httptest.NewRequest("POST", path, strings.NewReader(string(body)))
			r.Host = phoneHost
			r.Header.Set("Origin", "https://"+phoneHost)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != c.want || strings.Contains(w.Body.String(), text) != (c.want == 200) {
				t.Errorf("%s, %s: %d %s; want %d", c.name, path, w.Code, w.Body, c.want)
			}
		}
	}
}

func TestTheHolderOfAConnection(t *testing.T) {
	const table = `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:1CFC 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1001        0 11 1 0
   1: 0100007F:C350 0100007F:1CFC 01 00000000:00000000 00:00000000 00000000  1002        0 12 1 0
   2: 0100007F:C351 0100007F:1CFC 06 00000000:00000000 00:00000000 00000000     0        0 0 1 0
   3: 0000000000000000FFFF00000100007F:C352 0000000000000000FFFF00000100007F:1CFC 01 00000000:00000000 00:00000000 00000000  1003        0 14 1 0
   4: 00000000000000000000000001000000:C353 00000000000000000000000001000000:1CFC 01 00000000:00000000 00:00000000 00000000  1004        0 15 1 0
`
	for from, want := range map[string]int{"127.0.0.1:50000": 1002, "127.0.0.1:50001": -1, "127.0.0.1:50002": 1003, "127.0.0.1:50009": -1} {
		uid, ok := holderOf(table, from, "127.0.0.1:7420")
		if ok != (want >= 0) || ok && uid != want {
			t.Errorf("%s: %d %v; want %d", from, uid, ok, want)
		}
	}
	if uid, ok := holderOf(table, "[::1]:50003", "[::1]:7420"); !ok || uid != 1004 {
		t.Errorf("::1: %d %v", uid, ok)
	}
}

// The table of this very system, asked about a real connection of this user.
func TestTheOwnBrowserReadsTheMessages(t *testing.T) {
	l, err := Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer((&Server{Source: &fakeSource{}}).Handler())
	srv.Listener.Close()
	srv.Listener = l
	srv.Start()
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/messages")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("%s", resp.Status)
	}
}
