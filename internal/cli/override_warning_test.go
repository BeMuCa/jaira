package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
		case strings.HasSuffix(p, "/"+asset):
			return 200, archive
		case strings.HasSuffix(p, "/contents/lanes"):
			return 200, []byte(`[{"name":"critique.md","path":"lanes/critique.md","type":"file","download_url":"https://raw.invalid/critique.md"}]`)
		case r.URL.Host == "raw.invalid":
			return 200, []byte(critique)
		}
		return 404, nil
	})
}

// wantNamedOnce checks one stderr line per skipped variable, no part of the
// address anywhere, and with --json one JSON object on stdout.
func wantNamedOnce(t *testing.T, args []string, stdout, stderr string, names ...string) {
	t.Helper()
	for _, name := range names {
		if n := strings.Count(stderr, "warning: "+name+" is set but not used: "); n != 1 {
			t.Errorf("%v: %s named %d times on stderr: %s", args, name, n, stderr)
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
