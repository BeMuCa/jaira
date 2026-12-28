package selfupdate

import (
	"strings"
	"testing"
)

// The overrides move the trust root rather than only the address: checksums.txt
// comes from the same base as the archive it certifies, and the end of that
// path writes over the running binary. Cleartext to an arbitrary host would
// leave nothing behind the one protection there is.
func TestReleaseHostOverrideRefusesCleartextAndOddSchemes(t *testing.T) {
	for _, v := range []string{
		"http://evil.example.com",
		"http://192.168.1.5:8080",
		"ftp://example.com",
		"file:///tmp",
		"example.com",
		"  ",
		"http://localhost:80@evil.example.com/dl",
		"http://127.0.0.1@evil.example.com",
		"http://[::1]@evil.example.com",
		"http://@localhost",
		"http://user:pw@127.0.0.1:80",
		`http://localhost\@evil.example.com`,
		"http://localhost.evil.com",
		"http://%6cocalhost",
		"http://",
		"http://:8080",
		"http://localhost.",
		"http://127.0.0.2",
		"http://0.0.0.0",
		"http://[::1%25lo]",
		"http:localhost",
		"https:///dl",
		"https:example.com",
	} {
		t.Setenv("JAIRA_RELEASE_DOWNLOADS", v)
		if got := OverrideOf("JAIRA_RELEASE_DOWNLOADS"); got != "" {
			t.Errorf("override %q was honoured: %q", v, got)
		}
		if len(Overridden()) != 0 {
			t.Errorf("override %q is reported as in effect", v)
		}
	}
}

// https is honoured, and so is loopback http — the test suite serves a whole
// release from an httptest.Server rather than reaching the network.
func TestReleaseHostOverrideHonoursHTTPSAndLoopback(t *testing.T) {
	for _, v := range []string{
		"https://mirror.example.com", "https://user:pw@mirror.example.com/dl", "HTTPS://mirror.example.com",
		"http://127.0.0.1", "http://127.0.0.1:54321", "http://localhost", "http://localhost:8080/x",
		"http://[::1]", "http://[::1]:8080/x", "HTTP://localhost",
	} {
		t.Setenv("JAIRA_RELEASE_DOWNLOADS", v)
		if got := downloadBase(); got != v {
			t.Errorf("downloadBase() = %q, want %q", got, v)
		}
		if o := Overridden(); len(o) != 1 || !strings.Contains(o[0], v) {
			t.Errorf("Overridden() = %v, want it to name %q", o, v)
		}
	}
}

// core/market reads its override through the same function.
func TestMarketOverrideRefusesADisguisedHost(t *testing.T) {
	t.Setenv("JAIRA_MARKET_API", "http://localhost:80@evil.example.com")
	if got := OverrideOf("JAIRA_MARKET_API"); got != "" {
		t.Errorf("OverrideOf = %q, want it refused", got)
	}
}
