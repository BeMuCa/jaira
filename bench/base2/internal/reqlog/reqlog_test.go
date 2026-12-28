package reqlog

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(h http.HandlerFunc, id string) (*httptest.ResponseRecorder, string) {
	var out bytes.Buffer
	req := httptest.NewRequest("GET", "/items", nil)
	if id != "" {
		req.Header.Set(Header, id)
	}
	rec := httptest.NewRecorder()
	Wrap(h, log.New(&out, "", 0)).ServeHTTP(rec, req)
	return rec, out.String()
}

func TestAccessLog(t *testing.T) {
	rec, line := serve(func(w http.ResponseWriter, r *http.Request) {
		SetUser(r, "front desk")
		w.WriteHeader(http.StatusTeapot)
		w.Write([]byte(ID(r)))
	}, "abc-1")
	if rec.Body.String() != "abc-1" || rec.Header().Get(Header) != "abc-1" {
		t.Errorf("the ID was not kept: %q %q", rec.Body, rec.Header().Get(Header))
	}
	if want := "GET \"/items\" 418 5B user=\"front desk\" id=abc-1\n"; line != want {
		t.Errorf("logged %q", line)
	}
}

func TestStrangeIDsAreReplaced(t *testing.T) {
	rec, _ := serve(func(http.ResponseWriter, *http.Request) {}, "a b\tc")
	if got := rec.Header().Get(Header); got == "" || strings.ContainsAny(got, " \t") {
		t.Errorf("ID %q", got)
	}
}

func TestPanicBecomesAnError(t *testing.T) {
	rec, line := serve(func(http.ResponseWriter, *http.Request) { panic("drill bit lost") }, "")
	if rec.Code != http.StatusInternalServerError || !strings.Contains(line, "drill bit lost") {
		t.Errorf("%d, log %q", rec.Code, line)
	}
}
