package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path"
	"runtime"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/selfupdate"
)

type memoryHost func(*http.Request) (int, []byte)

func (h memoryHost) RoundTrip(r *http.Request) (*http.Response, error) {
	status, body := h(r)
	return &http.Response{StatusCode: status, Status: http.StatusText(status), Header: http.Header{},
		Body: io.NopCloser(bytes.NewReader(body)), Request: r}, nil
}

// fakeGitHub answers for GitHub from memory, so a skipped override leaves these
// tests off the network. The clients set no Transport, so they use this one.
func fakeGitHub(t *testing.T) {
	t.Helper()
	const tag = "v9.9.9"
	asset := selfupdate.AssetName("9.9.9", runtime.GOOS, runtime.GOARCH)
	archive := selfArchiveContent(t, "new-bytes")
	const critique = "---\nid: critique\nname: Critique\nafter: in-progress\nprecedence: 45\nagentic: true\nmodel-tier: strong\ndescription: Judges.\n---\n# Prompt\n\nCriticise.\n"
	prev := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = prev })
	http.DefaultTransport = memoryHost(func(r *http.Request) (int, []byte) {
		switch p := r.URL.Path; {
		case strings.HasSuffix(p, "/releases/latest"):
			return 200, []byte(`{"tag_name":"` + tag + `"}`)
		case strings.HasSuffix(p, "/checksums.txt"):
			return 200, fmt.Appendf(nil, "%s  %s\n", selfSHA256Hex(archive), asset)
		case path.Base(p) == asset:
			return 200, archive
		case strings.HasSuffix(p, "/contents/lanes"):
			return 200, []byte(`[{"name":"critique.md","path":"lanes/critique.md","type":"file","download_url":"https://raw.invalid/critique.md"}]`)
		case r.URL.Host == "raw.invalid":
			return 200, []byte(critique)
		}
		return 404, nil
	})
}

// wantNamedOnce checks one warning per skipped variable, no part of the address
// anywhere, and with --json one JSON object on stdout that holds the warnings,
// with nothing on stderr.
func wantNamedOnce(t *testing.T, args []string, stdout, stderr string, names ...string) {
	t.Helper()
	for _, name := range names {
		// A person reads "warning: NAME ...", JSON holds the text without that word.
		if n := strings.Count(stdout+stderr, name+" is set but not used: "); n != 1 {
			t.Errorf("%v: %s named %d times: %s%s", args, name, n, stdout, stderr)
		}
	}
	for _, part := range []string{"us3r", "s3cr", "mirror.invalid"} {
		if strings.Contains(stdout+stderr, part) {
			t.Errorf("%v shows %q:\n%s%s", args, part, stdout, stderr)
		}
	}
	for _, a := range args {
		var v map[string]any
		if a == "--json" && json.Unmarshal([]byte(stdout), &v) != nil {
			t.Errorf("%v: stdout is not one JSON object: %s", args, stdout)
		}
		if a == "--json" && stderr != "" {
			t.Errorf("%v: stderr = %q", args, stderr)
		}
	}
}

func TestSelfUpgradeNamesASkippedOverride(t *testing.T) {
	for _, args := range [][]string{
		{"--check"}, {"--check", "--json"}, {"--version", "9.9.9"}, {}, {"--json"},
	} {
		setCurrent(t, "1.0.0")
		t.Setenv("JAIRA_HOME", t.TempDir())
		t.Setenv("JAIRA_RELEASE_API", "http://us3r:s3cr@mirror.invalid/api")
		t.Setenv("JAIRA_RELEASE_DOWNLOADS", "http://mirror.invalid/dl")
		fakeGitHub(t)
		selfUpgradeTarget(t)
		full := append([]string{"self", "upgrade"}, args...)
		stdout, stderr := runSplit(t, t.TempDir(), full...)
		wantNamedOnce(t, full, stdout, stderr, "JAIRA_RELEASE_API", "JAIRA_RELEASE_DOWNLOADS")
	}
}

func TestLanesMarketNamesASkippedOverride(t *testing.T) {
	for _, args := range [][]string{
		{"lanes", "market"}, {"lanes", "market", "--json"},
		{"lanes", "market", "adopt", "critique"}, {"lanes", "market", "adopt", "critique", "--json"},
	} {
		t.Setenv("JAIRA_HOME", t.TempDir())
		t.Setenv("JAIRA_MARKET_API", "http://us3r:s3cr@mirror.invalid/lanes")
		fakeGitHub(t)
		stdout, stderr := runSplit(t, t.TempDir(), args...)
		wantNamedOnce(t, args, stdout, stderr, "JAIRA_MARKET_API")
	}
}

func TestOtherCommandsStayQuietAboutASkippedOverride(t *testing.T) {
	dir, _ := updateTestStore(t)
	for _, name := range []string{"JAIRA_RELEASE_API", "JAIRA_RELEASE_DOWNLOADS", "JAIRA_MARKET_API"} {
		t.Setenv(name, "ftp://mirror.invalid")
	}
	for _, args := range [][]string{{"next"}, {"next", "--json"}, {"resume"}} {
		stdout, stderr := runSplit(t, dir, args...)
		if strings.Contains(stdout+stderr, "is set but not used") {
			t.Errorf("%v: %s%s", args, stdout, stderr)
		}
	}
}

// privateMirror is a release and lane mirror over https that answers only a
// request carrying us3r:s3cr. It returns its address with that user part.
func privateMirror(t *testing.T, status int) string {
	t.Helper()
	const tag = "v9.9.9"
	asset := selfupdate.AssetName("9.9.9", runtime.GOOS, runtime.GOARCH)
	archive := selfArchiveContent(t, "new-bytes")
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pw, _ := r.BasicAuth()
		switch p := r.URL.Path; {
		case p == "/raw.md":
			fmt.Fprint(w, "---\nid: critique\nname: Critique\nafter: in-progress\nprecedence: 45\nagentic: true\nmodel-tier: strong\ndescription: Judges.\n---\n# Prompt\n\nCriticise.\n")
		case user != "us3r" || pw != "s3cr":
			w.WriteHeader(http.StatusUnauthorized)
		case status != 200:
			w.WriteHeader(status)
		case p == "/releases/latest":
			fmt.Fprintf(w, `{"tag_name":%q}`, tag)
		case p == "/"+tag+"/checksums.txt":
			fmt.Fprintf(w, "%s  %s\n", selfSHA256Hex(archive), asset)
		case p == "/"+tag+"/"+asset:
			w.Write(archive)
		case p == "/lanes":
			fmt.Fprintf(w, `[{"name":"critique.md","path":"lanes/critique.md","type":"file","download_url":"%s/raw.md"}]`, srv.URL)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	prev := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = prev })
	http.DefaultTransport = srv.Client().Transport
	return strings.Replace(srv.URL, "://", "://us3r:s3cr@", 1)
}

func TestOverrideWarningsHideThePassword(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"JAIRA_RELEASE_API", []string{"self", "upgrade", "--check"}},
		{"JAIRA_RELEASE_API", []string{"self", "upgrade"}},
		{"JAIRA_RELEASE_DOWNLOADS", []string{"self", "upgrade", "--check"}},
		{"JAIRA_RELEASE_DOWNLOADS", []string{"self", "upgrade"}},
		{"JAIRA_MARKET_API", []string{"lanes", "market"}},
		{"JAIRA_MARKET_API", []string{"lanes", "market", "--json"}},
		{"JAIRA_MARKET_API", []string{"lanes", "market", "adopt", "critique"}},
		{"JAIRA_MARKET_API", []string{"lanes", "market", "adopt", "critique", "--json"}},
	} {
		setCurrent(t, "1.0.0")
		t.Setenv("JAIRA_HOME", t.TempDir())
		mirror := privateMirror(t, 200)
		// The other release variable points there too, so nothing leaves the machine.
		t.Setenv("JAIRA_RELEASE_API", mirror)
		t.Setenv("JAIRA_RELEASE_DOWNLOADS", mirror)
		t.Setenv("JAIRA_MARKET_API", mirror+"/lanes")
		selfUpgradeTarget(t)
		stdout, stderr := runSplit(t, t.TempDir(), tc.args...)
		out := stdout + stderr
		if !strings.Contains(out, tc.name+"="+strings.Replace(mirror, "us3r:s3cr@", "", 1)) {
			t.Errorf("%v: %s is not named with its host:\n%s", tc.args, tc.name, out)
		}
		if strings.Contains(out, "us3r") || strings.Contains(out, "s3cr") {
			t.Errorf("%v shows the password:\n%s", tc.args, out)
		}
	}
}

func TestOverrideErrorsHideThePassword(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		mirror string // empty: the private mirror
		args   []string
	}{
		{name: "401 on self upgrade", status: 401, args: []string{"self", "upgrade", "--check"}},
		{name: "401 on the market", status: 401, args: []string{"lanes", "market"}},
		{name: "refused connection", mirror: "https://us3r:s3cr@127.0.0.1:1", args: []string{"self", "upgrade", "--check"}},
		{name: "refused connection on the market", mirror: "https://us3r:s3cr@127.0.0.1:1", args: []string{"lanes", "market", "adopt", "critique"}},
		{name: "a version that does not parse", status: 200, args: []string{"self", "upgrade", "--version", "1%zz"}},
	} {
		setCurrent(t, "1.0.0")
		t.Setenv("JAIRA_HOME", t.TempDir())
		mirror := tc.mirror
		if mirror == "" {
			mirror = privateMirror(t, tc.status)
		}
		t.Setenv("JAIRA_RELEASE_API", mirror)
		t.Setenv("JAIRA_RELEASE_DOWNLOADS", mirror)
		t.Setenv("JAIRA_MARKET_API", mirror+"/lanes")
		selfUpgradeTarget(t)
		root := newRoot("test")
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs(append([]string{"-C", t.TempDir()}, tc.args...))
		err := root.Execute()
		if err == nil {
			t.Fatalf("%s: no error:\n%s", tc.name, out.String())
		}
		if all := out.String() + err.Error(); strings.Contains(all, "us3r") || strings.Contains(all, "s3cr") {
			t.Errorf("%s shows the password:\n%s", tc.name, all)
		}
	}
}

// TestLanesMarketAdoptSaysWhyALaneWasSkipped: a lane that is listed but was not
// fetched is missing from the choice, and stderr names the reason.
func TestLanesMarketAdoptSaysWhyALaneWasSkipped(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("JAIRA_MARKET_API", "https://mirror.invalid/lanes")
	prev := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = prev })
	http.DefaultTransport = memoryHost(func(*http.Request) (int, []byte) {
		return 200, []byte(`[{"name":"critique.md","path":"lanes/critique.md","type":"file","download_url":"http://mirror.invalid/critique.md"}]`)
	})
	root := newRoot("test")
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"-C", t.TempDir(), "lanes", "market", "adopt", "critique"})
	if err := root.Execute(); err == nil {
		t.Fatal("no error for a lane that was skipped")
	}
	if got := out.String(); !strings.Contains(got, "lanes/critique.md") || !strings.Contains(got, "refused to go from ") {
		t.Errorf("the reason is not named: %s", got)
	}
}
