package selfupdate

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

// hop is one server of a redirect chain.
type hop struct{ tls, userinfo, remote bool }

func TestRedirectSteps(t *testing.T) {
	https, plain := hop{tls: true}, hop{}
	for _, tc := range []struct {
		name  string
		chain []hop
		ok    bool
	}{
		{"https to https", []hop{https, https}, true},
		{"https to http", []hop{https, {remote: true}}, false},
		{"https to https to http", []hop{https, https, {remote: true}}, false},
		{"https to http to https", []hop{https, {remote: true}, https}, false},
		{"https to http on loopback", []hop{https, plain}, false},
		{"https to https to http on loopback", []hop{https, https, plain}, false},
		{"https to http on loopback to https", []hop{https, plain, https}, false},
		{"loopback http to loopback http", []hop{plain, plain}, true},
		{"loopback http to https", []hop{plain, https}, true},
		{"loopback http to remote http", []hop{plain, {remote: true}}, false},
		{"http with a user name on loopback", []hop{plain, {userinfo: true}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var tlsClient *tls.Config
			// Servers are built back to front, so each knows where to send on.
			next := ""
			var refusedHits atomic.Int32
			for i := len(tc.chain) - 1; i >= 0; i-- {
				h, to := tc.chain[i], next
				if h.remote {
					next = "http://mirror.invalid/x" // refused before any lookup
					continue
				}
				counted := !tc.ok && i > 0 && !h.tls
				srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if counted {
						refusedHits.Add(1)
					}
					if to != "" {
						http.Redirect(w, r, to, http.StatusFound)
						return
					}
					fmt.Fprint(w, "payload")
				}))
				if h.tls {
					srv.StartTLS()
					tlsClient = srv.Client().Transport.(*http.Transport).TLSClientConfig
				} else {
					srv.Start()
				}
				t.Cleanup(srv.Close)
				next = srv.URL + "/x"
				if h.userinfo {
					next = strings.Replace(next, "://", "://someone@", 1)
				}
			}
			c := New()
			c.HTTP.Transport = &http.Transport{TLSClientConfig: tlsClient}
			body, err := c.fetch(context.Background(), next)
			switch {
			case tc.ok && (err != nil || string(body) != "payload"):
				t.Fatalf("body %q, err %v, want the payload", body, err)
			case !tc.ok && (err == nil || !strings.Contains(err.Error(), "refused to go from ")):
				t.Fatalf("err = %v, want a refusal", err)
			case !tc.ok && !strings.Contains(err.Error(), " to http://"):
				t.Fatalf("err = %v, want it to name the target", err)
			case !tc.ok && strings.Contains(err.Error(), "someone"):
				t.Fatalf("err = %v shows the user name", err)
			}
			if n := refusedHits.Load(); n != 0 {
				t.Errorf("a refused server was asked %d times", n)
			}
		})
	}
}

func TestRedirectLimitIsTen(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Redirect(w, r, "/again", http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	c := New()
	c.HTTP.Transport = srv.Client().Transport
	_, err := c.fetch(context.Background(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), "stopped after 10 redirects") {
		t.Fatalf("err = %v, want the limit", err)
	}
	if n := hits.Load(); n != 10 {
		t.Errorf("hits = %d, want 10", n)
	}
}

// secretInfos are user parts of an address; us3r and s3cr may reach no message.
var secretInfos = []string{
	"us3r",
	"us3r:s3cr",
	"us3r:s3%40cr",
	"%75s3r:%73%33cr",
	"us3r:s3cr@x",
	"us3r:s3cr/x",
	"us3r:s3cr#x",
	"us3r:s3cr?x",
	"us3r:s3cr:x",
	"us3r:s3cr x",
	"us3r:12/s3cr",
	"us3r:12#s3cr",
	"us3r:12?s3cr",
	"us3r:p@ss/s3cr",
}

func noSecret(t *testing.T, msg string) {
	t.Helper()
	for _, s := range []string{"us3r", "s3cr", "s3%40cr", "%73"} {
		if strings.Contains(msg, s) {
			t.Errorf("message shows %q: %s", s, msg)
		}
	}
}

func TestShownAddressHidesSecrets(t *testing.T) {
	for _, info := range secretInfos {
		for _, raw := range []string{
			"https://" + info + "@mirror.invalid/x?k=s3cr#s3cr",
			"http://" + info + "@127.0.0.1:1/x",
			"//" + info + "@mirror.invalid/x",
			info + "@mirror.invalid/x",
		} {
			noSecret(t, ShownAddress(raw))
		}
	}
	for raw, want := range map[string]string{
		"https://mirror.invalid/a/b?token=s3cr#f": "https://mirror.invalid/a/b",
		"http://[::1]:8080/x":                     "http://[::1]:8080/x",
		"https://mirror.invalid/a@b":              "(address not shown)",
		"https://us3r:12?s3cr%40mirror.invalid":   "(address not shown)",
		"https://mirror.invalid/%zz":              "(address not shown)",
		"us3r:s3cr":                               "(address not shown)",
		"/relative":                               "(address not shown)",
		"":                                        "(address not shown)",
	} {
		if got := ShownAddress(raw); got != want {
			t.Errorf("ShownAddress(%q) = %q, want %q", raw, got, want)
		}
	}
}

// TestCleanErrorHidesSecrets runs every user part through the failures a fetch
// can end in: an address that does not parse, a failed connection, a refused
// redirect and a Location that does not parse.
func TestCleanErrorHidesSecrets(t *testing.T) {
	var location string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", location)
		w.WriteHeader(http.StatusFound)
	}))
	t.Cleanup(srv.Close)

	// A transport that fails as a dial does: with the host in the text.
	noDial := New()
	noDial.HTTP.Transport = &http.Transport{DialContext: func(_ context.Context, _, addr string) (net.Conn, error) {
		return nil, errors.New("cannot reach " + addr)
	}}
	// Some Locations parse to a host named us3r: only the test server is dialled,
	// so the test never waits for a real lookup.
	reach := srv.Client().Transport.(*http.Transport).Clone()
	reach.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != srv.Listener.Addr().String() {
			return nil, errors.New("cannot reach " + addr)
		}
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	served := New()
	served.HTTP.Transport = reach

	for _, info := range secretInfos {
		for _, raw := range []string{
			"https://" + info + "@mirror.invalid/x",
			"https://" + info + "@mirror.invalid/%zz",
		} {
			_, err := noDial.fetch(context.Background(), raw)
			if err == nil {
				t.Fatalf("%q: no error", raw)
			}
			noSecret(t, err.Error())
		}
		for _, loc := range []string{
			"http://" + info + "@mirror.invalid/x",
			"https://" + info + "@[bad/x",
			"https://" + info + "@mirror.invalid/%zz",
		} {
			location = loc
			_, err := served.fetch(context.Background(), srv.URL+"/x")
			if err == nil {
				t.Fatalf("Location %q: no error", loc)
			}
			noSecret(t, err.Error())
		}
	}

	// The parts of an error that are safe stay.
	_, err := noDial.fetch(context.Background(), "https://mirror.invalid/x")
	if err == nil || !strings.Contains(err.Error(), "https://mirror.invalid/x") || !strings.Contains(err.Error(), "cannot reach") {
		t.Errorf("err = %v, want address and reason", err)
	}
	other := errors.New("other")
	if CleanError(other) != other {
		t.Error("an error that is not a *url.Error changed")
	}
	if got := CleanError(&url.Error{Op: "parse", URL: "s3cr", Err: errors.New("s3cr")}); strings.Contains(got.Error(), "s3cr") {
		t.Errorf("parse error = %v", got)
	}
}
