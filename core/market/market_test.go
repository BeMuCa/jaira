package market

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/release"
)

// serve stands in for GitHub: a contents listing of lanes/ and the files.
func serve(t *testing.T, files map[string]string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/contents/lanes", func(w http.ResponseWriter, _ *http.Request) {
		var items []map[string]any
		for name := range files {
			items = append(items, map[string]any{
				"name": name, "path": "lanes/" + name, "type": "file",
				"download_url": srv.URL + "/raw/" + name,
			})
		}
		items = append(items, map[string]any{"name": "sub", "path": "lanes/sub", "type": "dir"})
		_ = json.NewEncoder(w).Encode(items)
	})
	mux.HandleFunc("/raw/", func(w http.ResponseWriter, r *http.Request) {
		body, ok := files[strings.TrimPrefix(r.URL.Path, "/raw/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	t.Setenv("JAIRA_MARKET_API", srv.URL+"/contents/lanes")
	return srv
}

const critique = "---\nid: critique\nname: Critique\nafter: in-progress\nprecedence: 45\nagentic: true\nmodel-tier: strong\ndescription: Judges the approach.\n---\n# Prompt\n\nCriticise.\n"
const broken = "---\nid: \nname: Broken\n---\n"

// TestListParsesEveryLaneAndSkipsReadmeAndBroken: the README is not a lane,
// a file that does not parse is a warning, and what remains is sorted by id.
func TestListParsesEveryLaneAndSkipsReadmeAndBroken(t *testing.T) {
	serve(t, map[string]string{
		"README.md":   "# Catalogue lanes\n",
		"critique.md": critique,
		"broken.md":   broken,
		"aaa.md":      strings.Replace(critique, "id: critique", "id: aaa", 1),
	})
	entries, warnings, err := New().List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, e := range entries {
		ids = append(ids, e.Lane.ID)
	}
	if got := strings.Join(ids, ","); got != "aaa,critique" {
		t.Errorf("ids = %s, want aaa,critique (sorted, README and broken left out)", got)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "broken.md") {
		t.Errorf("warnings = %v, want one naming broken.md", warnings)
	}
	if entries[1].Lane.Description != "Judges the approach." || entries[1].Path != "lanes/critique.md" {
		t.Errorf("entry = %+v", entries[1])
	}
}

// TestListWithoutAHostIsAnErrorNotAPanic: no server answers, the command gets
// an error it can print.
func TestListWithoutAHostIsAnErrorNotAPanic(t *testing.T) {
	t.Setenv("JAIRA_MARKET_API", "http://127.0.0.1:1/contents/lanes")
	if _, _, err := New().List(context.Background()); err == nil {
		t.Fatal("expected an error with nothing listening")
	}
}

// TestOverrideRefusesCleartextOffLoopback: the same rule as the release
// host — https, or http on loopback for tests, nothing else.
func TestOverrideRefusesCleartextOffLoopback(t *testing.T) {
	t.Setenv("JAIRA_MARKET_API", "http://example.com/contents/lanes")
	if got := apiBase(); !strings.HasPrefix(got, "https://api.github.com/") {
		t.Errorf("apiBase = %q, want the default when the override is cleartext off loopback", got)
	}
	if Overridden() != "" {
		t.Error("a refused override must not be reported as in effect")
	}
}

// TestFetchReturnsTheFileAsServed: what adopt copies is byte-for-byte what
// the repository holds.
func TestFetchReturnsTheFileAsServed(t *testing.T) {
	serve(t, map[string]string{"critique.md": critique})
	c := New()
	entries, _, err := c.List(context.Background())
	if err != nil || len(entries) != 1 {
		t.Fatalf("List = %v, %v", entries, err)
	}
	raw, err := c.Fetch(context.Background(), entries[0])
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != critique {
		t.Errorf("Fetch = %q, want the served file", raw)
	}
}

// TestListPinsTheCatalogueToTheRunningTag is DoD 6: a released binary must be
// served the catalogue of its own tag, not the default branch's HEAD. The
// server records the ref it was asked for.
func TestListPinsTheCatalogueToTheRunningTag(t *testing.T) {
	var gotRef string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRef = r.URL.Query().Get("ref")
		_, _ = w.Write([]byte("[]"))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("JAIRA_MARKET_API", srv.URL+"/contents/lanes")

	old := release.Current
	t.Cleanup(func() { release.Current = old })
	release.Current = "0.3.0"

	if _, _, err := New().List(context.Background()); err != nil {
		t.Fatalf("List: %v", err)
	}
	if gotRef != "v0.3.0" {
		t.Errorf("ref = %q, want %q — an old binary served today's lanes is the bug this pins shut", gotRef, "v0.3.0")
	}
	if Unpinned() != "" {
		t.Errorf("a released build must not announce itself as unpinned, got %q", Unpinned())
	}
}

// TestDevBuildSendsNoRefAndSaysSo asserts the other half of DoD 6: a source
// build has no tag to ask for, so it fetches the development branch — and
// says so rather than letting the user believe otherwise. The sentence is
// returned, not printed: apiBase runs on every request and --json has no room
// for prose.
func TestDevBuildSendsNoRefAndSaysSo(t *testing.T) {
	old := release.Current
	t.Cleanup(func() { release.Current = old })
	release.Current = "dev"

	var asked bool
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked, gotQuery = true, r.URL.RawQuery
		_, _ = w.Write([]byte("[]"))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("JAIRA_MARKET_API", srv.URL+"/contents/lanes")

	if _, _, err := New().List(context.Background()); err != nil {
		t.Fatalf("List: %v", err)
	}
	if !asked {
		t.Fatal("the catalogue was never asked")
	}
	if strings.Contains(gotQuery, "ref=") {
		t.Errorf("a dev build must send no ref, got query %q", gotQuery)
	}
	u := Unpinned()
	if u == "" {
		t.Fatal("a dev build must say the catalogue is the development branch")
	}
	if !strings.Contains(u, "dev") {
		t.Errorf("the announcement must name the version it reports: %q", u)
	}
}

// TestRefIsSetOnAnAddressThatAlreadyHasAQuery is the concatenation bug this
// must not have: gluing "?ref=" onto an override that already carries one
// produces "?x=1?ref=v0.3.0", a single nonsense parameter. The test server
// sets a query of its own, so this is the ordinary case, not a corner.
func TestRefIsSetOnAnAddressThatAlreadyHasAQuery(t *testing.T) {
	old := release.Current
	t.Cleanup(func() { release.Current = old })
	release.Current = "0.3.0"

	t.Setenv("JAIRA_MARKET_API", "https://example.test/contents/lanes?token=abc")
	got := apiBase()
	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("apiBase produced an unparseable address %q: %v", got, err)
	}
	if u.Query().Get("ref") != "v0.3.0" {
		t.Errorf("ref = %q in %q", u.Query().Get("ref"), got)
	}
	if u.Query().Get("token") != "abc" {
		t.Errorf("the address' own query was lost: %q", got)
	}
}

// TestBlankVersionStillReadsAsASentence: pinnedRef already treats a blanked
// release.Current as unpinned; Unpinned used to paste the empty string
// straight into its sentence and produce "reports version , which is no
// released tag".
func TestBlankVersionStillReadsAsASentence(t *testing.T) {
	old := release.Current
	t.Cleanup(func() { release.Current = old })
	release.Current = ""

	u := Unpinned()
	if u == "" {
		t.Fatal("a build with no version must still say the catalogue is the development branch")
	}
	if strings.Contains(u, "version ,") {
		t.Errorf("the sentence has a hole where the version would be: %q", u)
	}
	if !strings.Contains(u, "no version") {
		t.Errorf("the sentence must say there is no version to name: %q", u)
	}
}

// TestListRefusesARedirectToPlainHTTP: the lane host follows the release host's
// redirect rule.
func TestListRefusesARedirectToPlainHTTP(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://mirror.invalid/x", http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("JAIRA_MARKET_API", srv.URL+"/contents/lanes")
	c := New()
	c.HTTP.Transport = srv.Client().Transport
	_, _, err := c.List(context.Background())
	if err == nil || !strings.Contains(err.Error(), "refused to go from ") || !strings.Contains(err.Error(), "to http://mirror.invalid/x") {
		t.Fatalf("err = %v, want a refusal naming the target", err)
	}
}

// TestListSkipsAPlainHTTPDownloadAddress: a download_url is no redirect, so it
// is checked on its own. The bad file is a warning, the rest is listed.
func TestListSkipsAPlainHTTPDownloadAddress(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/contents/lanes" {
			_, _ = w.Write([]byte(critique))
			return
		}
		var items []map[string]any
		for name, addr := range map[string]string{
			"good.md":   srv.URL + "/raw/good.md",
			"plain.md":  "http://us3r:s3cr@mirror.invalid/plain.md",
			"local.md":  strings.Replace(srv.URL, "https:", "http:", 1) + "/raw/local.md",
			"broken.md": "https://us3r:s3cr@mirror.invalid/%zz",
		} {
			items = append(items, map[string]any{"name": name, "path": "lanes/" + name, "type": "file", "download_url": addr})
		}
		_ = json.NewEncoder(w).Encode(items)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("JAIRA_MARKET_API", srv.URL+"/contents/lanes")
	c := New()
	c.HTTP.Transport = srv.Client().Transport
	entries, warnings, err := c.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Path != "lanes/good.md" || len(warnings) != 3 {
		t.Fatalf("entries = %+v, warnings = %v", entries, warnings)
	}
	all := strings.Join(warnings, "\n")
	if strings.Contains(all, "us3r") || strings.Contains(all, "s3cr") {
		t.Errorf("warnings show the secret: %s", all)
	}
	// A failed connection warns too, so the count alone does not prove the check.
	if n := strings.Count(all, "refused to go from "); n != 2 {
		t.Errorf("refused %d addresses, want plain.md and local.md: %s", n, all)
	}
}

// TestListStatusErrorHidesSecrets: a host that answers with an error status is
// named without the user part of its address.
func TestListStatusErrorHidesSecrets(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)
	for _, version := range []string{"dev", "0.3.6"} {
		setVersion(t, version)
		for _, info := range []string{"us3r", "us3r:s3cr", "us3r:s3%40cr"} {
			t.Setenv("JAIRA_MARKET_API", strings.Replace(srv.URL, "://", "://"+info+"@", 1)+"/contents/lanes?t=s3cr")
			c := New()
			c.HTTP.Transport = srv.Client().Transport
			_, _, err := c.List(context.Background())
			if err == nil || !strings.Contains(err.Error(), "HTTP 403") {
				t.Fatalf("err = %v, want the status", err)
			}
			if strings.Contains(err.Error(), "us3r") || strings.Contains(err.Error(), "s3") {
				t.Errorf("err shows the secret: %v", err)
			}
		}
	}
}

// TestMarketSkippedOverrideIsNamed: a refused catalogue address is named.
func TestMarketSkippedOverrideIsNamed(t *testing.T) {
	t.Setenv("JAIRA_MARKET_API", "http://us3r:s3cr@example.com/contents/lanes")
	got := Skipped()
	if !strings.HasPrefix(got, "JAIRA_MARKET_API is set but not used: ") || strings.Contains(got, "s3cr") || strings.Contains(got, "example.com") {
		t.Errorf("Skipped() = %q", got)
	}
	t.Setenv("JAIRA_MARKET_API", "")
	if got := Skipped(); got != "" {
		t.Errorf("Skipped() = %q, want nothing for an unset variable", got)
	}
}

// TestMarketOverriddenHidesTheUserInfo: the note names the host, never the user
// part or the query.
func TestMarketOverriddenHidesTheUserInfo(t *testing.T) {
	for _, version := range []string{"dev", "0.3.6"} {
		setVersion(t, version)
		for _, info := range []string{"us3r", "us3r:s3cr", "us3r:s3%40cr", "us3r:s3cr@x", "us3r:12/s3cr", "us3r:12#s3cr", "us3r:12?s3cr", "us3r:s3cr:x"} {
			t.Setenv("JAIRA_MARKET_API", "https://"+info+"@mirror.invalid/lanes?sig=s3cr")
			got := Overridden() + Skipped()
			if got == "" || strings.Contains(got, "us3r") || strings.Contains(got, "s3") {
				t.Errorf("%q: line = %q", info, got)
			}
		}
	}
	t.Setenv("JAIRA_MARKET_API", "https://us3r:s3cr@mirror.invalid/lanes")
	if got := Overridden(); got != "JAIRA_MARKET_API=https://mirror.invalid/lanes" {
		t.Errorf("Overridden() = %q, want the host and path", got)
	}
}

// TestFetchRefusesAPlainHTTPAddress: Fetch does not rely on List having
// checked the entry's address.
func TestFetchRefusesAPlainHTTPAddress(t *testing.T) {
	t.Setenv("JAIRA_MARKET_API", "")
	_, err := New().Fetch(context.Background(), Entry{Path: "lanes/x.md", URL: "http://us3r:s3cr@mirror.invalid/x.md"})
	if err == nil || !strings.Contains(err.Error(), "refused to go from ") {
		t.Fatalf("err = %v, want a refusal", err)
	}
	if strings.Contains(err.Error(), "us3r") || strings.Contains(err.Error(), "s3cr") {
		t.Errorf("err shows the secret: %v", err)
	}
}

func setVersion(t *testing.T, v string) {
	t.Helper()
	old := release.Current
	t.Cleanup(func() { release.Current = old })
	release.Current = v
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestReleasedBuildHidesAMisreadUserPart: a released build adds ref= to the
// address, and that must not hide the @ of a password read as host and query.
func TestReleasedBuildHidesAMisreadUserPart(t *testing.T) {
	setVersion(t, "0.3.6")
	answer := func(status int, location string) roundTrip {
		return func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: status, Header: http.Header{"Location": {location}}, Body: http.NoBody, Request: r}, nil
		}
	}
	transports := map[string]roundTrip{
		"failed connection": func(r *http.Request) (*http.Response, error) {
			return nil, errors.New("cannot reach " + r.URL.Host)
		},
		"refused redirect": answer(http.StatusFound, "http://mirror.invalid/x"),
		"error status":     answer(http.StatusForbidden, ""),
	}
	var infos []string
	for _, sep := range []string{"?", "#", "/"} {
		infos = append(infos, "us3r:12"+sep+"s3cr", "us3r"+sep+"s3cr", "us3r:"+sep+"s3cr")
	}
	// Query parts that re-encoding drops whole, the @ with them.
	infos = append(infos, "us3r:12?s3;cr", "us3r:12?s3cr%zz", "us3r:12?ref=s3cr", "us3r:12?x&s3cr")
	// The @ as the address has it, and typed encoded.
	var starts []string
	for _, info := range infos {
		starts = append(starts, info+"@", info+"%40")
	}
	for _, info := range starts {
		for name, transport := range transports {
			t.Setenv("JAIRA_MARKET_API", "https://"+info+"mirror.invalid/lanes")
			c := New()
			c.HTTP.Transport = transport
			_, _, err := c.List(context.Background())
			if err == nil {
				t.Fatalf("%q, %s: no error", info, name)
			}
			if got := err.Error() + Overridden(); strings.Contains(got, "us3r") || strings.Contains(got, "s3") {
				t.Errorf("%q, %s: shows the secret: %s", info, name, got)
			}
		}
	}

	// A harmless query does not hide the address.
	t.Setenv("JAIRA_MARKET_API", "https://mirror.invalid/lanes?token=abc")
	c := New()
	c.HTTP.Transport = transports["failed connection"]
	_, _, err := c.List(context.Background())
	if err == nil || !strings.Contains(err.Error(), "https://mirror.invalid/lanes") {
		t.Errorf("err = %v, want the address", err)
	}
}

// TestThePinIsTheOnlyRef: whatever the query of the override holds, the request
// names one ref, the tag of this build, and keeps the rest as typed.
func TestThePinIsTheOnlyRef(t *testing.T) {
	setVersion(t, "0.3.0")
	for query, rest := range map[string]string{
		"":                              "",
		"?t=1":                          "&t=1",
		"?ref=main":                     "",
		"?b=2&ref=main&a=%20&ref=other": "&b=2&a=%20",
		"?r%65f=main":                   "",
		"?user=bob@corp.com":            "&user=bob@corp.com",
		"?ref=main&user=bob@corp.com":   "&user=bob@corp.com",
		"?user=bob%40corp.com&ref=main": "&user=bob%40corp.com",
		"?ref=s3cr@host":                "&x-ref=s3cr@host",
		"?x;y&ref=main":                 "&x;y",
	} {
		t.Setenv("JAIRA_MARKET_API", "https://mirror.invalid/lanes"+query)
		u, err := url.Parse(apiBase())
		if err != nil {
			t.Fatal(err)
		}
		if want := "ref=v0.3.0" + rest; u.RawQuery != want {
			t.Errorf("%q: query = %q, want %q", query, u.RawQuery, want)
		}
	}
}
