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
	for v, shown := range map[string]string{
		"https://mirror.example.com":            "https://mirror.example.com",
		"https://user:pw@mirror.example.com/dl": "https://mirror.example.com/dl",
		"HTTPS://mirror.example.com":            "https://mirror.example.com",
		"http://127.0.0.1":                      "http://127.0.0.1",
		"http://127.0.0.1:54321":                "http://127.0.0.1:54321",
		"http://localhost":                      "http://localhost",
		"http://localhost:8080/x":               "http://localhost:8080/x",
		"http://[::1]":                          "http://[::1]",
		"http://[::1]:8080/x":                   "http://[::1]:8080/x",
		"HTTP://localhost":                      "http://localhost",
	} {
		t.Setenv("JAIRA_RELEASE_DOWNLOADS", v)
		if got := downloadBase(); got != v {
			t.Errorf("downloadBase() = %q, want %q", got, v)
		}
		want := "JAIRA_RELEASE_DOWNLOADS=" + shown
		if o := Overridden(); len(o) != 1 || o[0] != want {
			t.Errorf("Overridden() = %v, want %q", o, want)
		}
	}
}

// Whatever form the user part takes, the override line does not show it.
func TestOverriddenHidesTheUserInfo(t *testing.T) {
	for _, info := range secretInfos {
		v := "https://" + info + "@mirror.invalid/dl?sig=s3cr"
		t.Setenv("JAIRA_RELEASE_API", v)
		t.Setenv("JAIRA_RELEASE_DOWNLOADS", v)
		for _, line := range append(Overridden(), Skipped()...) {
			noSecret(t, line)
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

// The refresher re-execs the running binary as "<exe> self upgrade --check",
// which only means anything if that binary is jaira. Inside a Go test binary it
// runs the whole suite again, detached — reaching the network the test suite
// promises not to touch, and on Windows holding its own image open so 'go test'
// cannot remove it after every test has passed. That is how this was found:
// master went red on the Windows runner with every package reporting ok.
func TestSpawnRefreshDoesNothingFromATestBinary(t *testing.T) {
	if err := SpawnRefresh(); err != nil {
		t.Fatalf("SpawnRefresh from a test binary: %v", err)
	}
	// The guard is what makes the call above a no-op; assert it directly too,
	// on both platforms' naming.
	for _, exe := range []string{
		"/tmp/go-build123/b001/tui.test",
		`C:\Users\x\AppData\Local\Temp\go-build1\b301\tui.test.exe`,
	} {
		if !isTestBinary(exe) {
			t.Errorf("isTestBinary(%q) = false, want true", exe)
		}
	}
	for _, exe := range []string{"/home/berk/.local/bin/jaira", `C:\bin\jaira.exe`, "/usr/local/bin/jaira-dev"} {
		if isTestBinary(exe) {
			t.Errorf("isTestBinary(%q) = true, want false — a real install must still refresh", exe)
		}
	}
}

// A set address that is not used is named with the reason and never quoted.
func TestSkippedOverrideSaysWhy(t *testing.T) {
	const (
		invalid = "it is not a valid address"
		noHost  = "it names no host, write it as https://host/path"
		user    = "plain http may not carry a user name"
		remote  = "plain http is only allowed for localhost, 127.0.0.1 and ::1, use https"
		scheme  = "only https is allowed"
	)
	for v, why := range map[string]string{
		"http://evil.example.com": remote,
		"http://192.168.1.5:8080": remote,
		"ftp://example.com":       scheme,
		"file:///tmp":             noHost,
		"example.com":             noHost,
		"":                        "",
		"  ":                      "",
		"http://localhost:80@evil.example.com/dl":   remote,
		"http://127.0.0.1@evil.example.com":         remote,
		"http://[::1]@evil.example.com":             invalid,
		"http://@localhost":                         user,
		"http://user:pw@127.0.0.1:80":               user,
		`http://localhost\@evil.example.com`:        invalid,
		"http://localhost.evil.com":                 remote,
		"http://%6cocalhost":                        invalid,
		"http://":                                   noHost,
		"http://:8080":                              noHost,
		"http://localhost.":                         remote,
		"http://127.0.0.2":                          remote,
		"http://0.0.0.0":                            remote,
		"http://[::1%25lo]":                         remote,
		"http:localhost":                            noHost,
		"https:///dl":                               noHost,
		"https:example.com":                         noHost,
		"https://us3r:s3cr@mirror.invalid/%zz":      invalid,
		"https://us3r:s3 cr@mirror.invalid":         invalid,
		"https://us3r:s3cr@mirror.invalid":          "",
		"http://us3r:s3cr@mirror.invalid/dl?t=s3cr": remote,
		"http://127.0.0.1:1":                        "",
	} {
		t.Setenv("JAIRA_RELEASE_DOWNLOADS", v)
		want := ""
		if why != "" {
			want = "JAIRA_RELEASE_DOWNLOADS is set but not used: " + why + "; jaira asks GitHub instead"
		}
		if got := SkippedOverride("JAIRA_RELEASE_DOWNLOADS"); got != want {
			t.Errorf("SkippedOverride for %q = %q, want %q", v, got, want)
		}
	}
	t.Setenv("JAIRA_RELEASE_API", "ftp://example.com")
	t.Setenv("JAIRA_RELEASE_DOWNLOADS", "http://example.com")
	if got := Skipped(); len(got) != 2 || !strings.HasPrefix(got[0], "JAIRA_RELEASE_API ") || !strings.HasPrefix(got[1], "JAIRA_RELEASE_DOWNLOADS ") {
		t.Errorf("Skipped() = %q, want one line per variable", got)
	}
}
