// Package market lists and fetches the lanes published in the jaira
// repository's own lanes/ directory on GitHub — the catalogue anyone can add
// to with a pull request, checked by CI before it lands.
//
// The directory is the marketplace. There is no registry, no index file and no
// format of its own: what GitHub's contents API says is in lanes/ is what is on
// offer, and a lane arrives here the same way a teammate's shared lane does —
// parsed first, then adopted into the catalogue on purpose.
package market

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/release"
	"github.com/BeMuCa/jaira/core/selfupdate"
)

// repo and dir name where the catalogue lives.
const (
	repo = "BeMuCa/jaira"
	dir  = "lanes"
)

// maxBody bounds every response read: a lane file is a few kilobytes, a
// directory listing a few more, and an unbounded read of a remote body is a
// memory bomb waiting on a misbehaving server.
const maxBody = 4 << 20

// apiBase is the contents-API address of the catalogue directory, pinned to
// the tag of the running binary. JAIRA_MARKET_API overrides the address, with
// the same rule as the release host overrides (https, or plain http on
// loopback for the test suite only) — see selfupdate.OverrideOf for why that
// rule and why not a flag.
//
// The pin is what makes the catalogue match the binary reading it. Without a
// ref GitHub's contents API answers with the default branch's HEAD, so a
// 0.1.4 installed a year ago fetched today's lanes: name a field that binary
// does not know and the lane arrives broken, and there is no way to repair
// the catalogue for an old release because there is only one for everybody.
// A tag's tree is a tag's tree, so pinning costs one query parameter and no
// release machinery at all.
func apiBase() string {
	base := "https://api.github.com/repos/" + repo + "/contents/" + dir
	if v := selfupdate.OverrideOf("JAIRA_MARKET_API"); v != "" {
		base = v
	}
	ref := pinnedRef()
	if ref == "" {
		return base
	}
	// Parsed, not concatenated: an override may already carry a query — the
	// test server sets one — and gluing "?ref=" onto that produces
	// "?x=1?ref=v0.3.0", which the server reads as one nonsense parameter.
	u, err := url.Parse(base)
	if err != nil {
		return base
	}
	u.RawQuery = pinQuery(u.RawQuery, ref)
	return u.String()
}

// pinQuery puts ref in front of an address's own query and takes every other
// ref out of it, so the request names one. The rest is not re-encoded: an @ or
// %40 in it may be the end of a password with an unescaped ? in it, and
// ShownAddress hides an address only while that is still there. So a ref
// holding one is renamed, not dropped.
func pinQuery(query, ref string) string {
	out := []string{"ref=" + url.QueryEscape(ref)}
	for _, part := range strings.Split(query, "&") {
		if part == "" {
			continue
		}
		key, _, _ := strings.Cut(part, "=")
		if k, err := url.QueryUnescape(key); err == nil && k == "ref" {
			if !strings.Contains(part, "@") && !strings.Contains(part, "%40") {
				continue
			}
			part = "x-" + part
		}
		out = append(out, part)
	}
	return strings.Join(out, "&")
}

// pinnedRef is the tag whose catalogue this binary asks for, empty when it is
// not a released build. release.Current is "dev" in a source build and has no
// tag on GitHub to ask for.
func pinnedRef() string {
	if release.Current == "" || release.Current == "dev" {
		return ""
	}
	return "v" + release.Current
}

// Overridden reports the override in effect, so a command can name it before
// installing a prompt that host served.
func Overridden() string {
	if v := selfupdate.OverrideOf("JAIRA_MARKET_API"); v != "" {
		return "JAIRA_MARKET_API=" + selfupdate.ShownAddress(v)
	}
	return ""
}

// Skipped names a JAIRA_MARKET_API that is set but not used, and why; see
// selfupdate.SkippedOverride.
func Skipped() string { return selfupdate.SkippedOverride("JAIRA_MARKET_API") }

// Unpinned reports that this build fetches the catalogue unpinned, empty when
// it is pinned to its own tag. The text is returned rather than printed, like
// Overridden above it: apiBase is a pure function called on every request,
// and a line written from inside it would appear once per call and land in
// the middle of --json output.
func Unpinned() string {
	if pinnedRef() != "" {
		return ""
	}
	// A -ldflags build can blank release.Current, and naming it then produces
	// "reports version ," — a sentence with a hole in it.
	reported := "reports version " + release.Current
	if release.Current == "" {
		reported = "reports no version"
	}
	return "this build " + reported +
		", which is no released tag, so the catalogue comes from the development branch and may name fields this binary does not know"
}

// Entry is one lane on offer: the parsed lane, and where its file lives.
// List shows; Fetch fetches — an Entry carries what the listing needs and
// nothing that only an adoption needs.
type Entry struct {
	Lane *lane.Lane
	Path string // path inside the repository, e.g. lanes/critique.md
	URL  string // where the raw file is fetched from
}

// Client talks to the catalogue host.
type Client struct {
	HTTP *http.Client
}

// New returns a Client with the release host's timeout and redirect rule.
func New() *Client { return &Client{HTTP: selfupdate.NewHTTPClient()} }

func (c *Client) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return New().HTTP
}

// List fetches the catalogue: every *.md in the directory except its README,
// each downloaded and parsed so the listing can show id, name and description
// rather than filenames. A file that does not parse is a warning, not a
// failure — one broken contribution must not hide the rest.
func (c *Client) List(ctx context.Context) ([]Entry, []string, error) {
	body, err := c.fetch(ctx, apiBase())
	if err != nil {
		return nil, nil, fmt.Errorf("listing the lane marketplace: %w", err)
	}
	// GitHub's contents payload has many fields; only these three are read,
	// so anything else can change shape without breaking this.
	var items []struct {
		Name        string `json:"name"`
		Path        string `json:"path"`
		Type        string `json:"type"`
		DownloadURL string `json:"download_url"`
	}
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, nil, fmt.Errorf("decoding the lane marketplace listing: %w", err)
	}
	var entries []Entry
	var warnings []string
	for _, it := range items {
		if it.Type != "file" || !strings.HasSuffix(it.Name, ".md") || strings.EqualFold(it.Name, "README.md") {
			continue
		}
		raw, err := c.fetch(ctx, it.DownloadURL)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: could not fetch: %v", it.Path, err))
			continue
		}
		l, err := lane.Parse(raw, it.Path)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s did not parse and was skipped: %v", it.Path, err))
			continue
		}
		entries = append(entries, Entry{Lane: l, Path: it.Path, URL: it.DownloadURL})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Lane.ID < entries[j].Lane.ID })
	return entries, warnings, nil
}

// Fetch downloads one listed lane's file, as served — what an adoption
// parses and copies. List has read the file once to describe it; fetching it
// again here costs one request and keeps the listing free of payloads that
// only one caller ever wanted.
func (c *Client) Fetch(ctx context.Context, e Entry) ([]byte, error) {
	raw, err := c.fetch(ctx, e.URL)
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", e.Path, err)
	}
	return raw, nil
}

// errNotFound distinguishes a missing file from any other failure.
var errNotFound = errors.New("not found")

// fetch checks every address it is given: one the listing names is no redirect,
// so the client's CheckRedirect never sees it.
func (c *Client) fetch(ctx context.Context, address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, selfupdate.CleanError(err)
	}
	from, err := url.Parse(apiBase())
	if err != nil {
		return nil, selfupdate.CleanError(err)
	}
	if err := selfupdate.CheckStep(from, req.URL); err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json, text/plain;q=0.9, */*;q=0.8")
	req.Header.Set("User-Agent", "jaira")
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, selfupdate.CleanError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, errNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", selfupdate.ShownAddress(address), resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBody))
}
