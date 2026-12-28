package selfupdate

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// This file holds what both remote hosts (releases and, through core/market,
// lanes) share: which addresses may be fetched, and how an address is shown.

// hiddenAddress stands where an address cannot be shown without risking a secret.
const hiddenAddress = "(address not shown)"

// errRefused and errTooMany are the two ways this package stops a redirect.
// Their messages hold no raw address, so CleanError always keeps them.
var (
	errRefused = errors.New("only https is allowed there")
	errTooMany = errors.New("stopped after 10 redirects")
)

// trusted reports whether u may be fetched: https, or plain http without user
// info on a loopback address.
func trusted(u *url.URL) bool {
	if u.Hostname() == "" {
		return false
	}
	switch {
	case u.Scheme == "https":
		return true
	case u.Scheme == "http" && u.User == nil:
		switch u.Hostname() {
		case "localhost", "127.0.0.1", "::1":
			return true
		}
	}
	return false
}

// ShownAddress is the only way an address reaches a message: scheme, host and
// path, without user info, query and fragment. An @ left after the host means
// a password with an unescaped / # or ? was read as host and path, so nothing
// of such an address is shown. In the query it also counts as %40, which is
// what re-encoding makes of it.
func ShownAddress(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || strings.Contains(u.Path+u.RawQuery+u.Fragment, "@") || strings.Contains(u.RawQuery, "%40") {
		return hiddenAddress
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path, RawPath: u.RawPath}).String()
}

// CheckStep refuses to go from one address on to another that may not be
// fetched, or from https down to plain http, loopback included.
func CheckStep(from, to *url.URL) error {
	if trusted(to) && !(from.Scheme == "https" && to.Scheme == "http") {
		return nil
	}
	return fmt.Errorf("refused to go from %s to %s: %w",
		ShownAddress(from.String()), ShownAddress(to.String()), errRefused)
}

// NewHTTPClient returns the client both remote hosts are read with.
//
// The timeout is explicit because the zero-value http.Client has none, so a
// hung TLS handshake would hang the command forever. Setting CheckRedirect
// switches off Go's own limit of ten redirects, so it is written out.
func NewHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errTooMany
			}
			return CheckStep(via[len(via)-1].URL, req.URL)
		},
	}
}

// CleanError rewrites a *url.Error so that it shows no user name or password;
// net/http prints both in some of its errors. Any other error is unchanged.
func CleanError(err error) error {
	var e *url.Error
	if !errors.As(err, &e) {
		return err
	}
	// The inner text of a parse error quotes pieces of the raw address.
	if e.Op == "parse" {
		return errors.New("the address is not valid")
	}
	shown := ShownAddress(e.URL)
	switch {
	case strings.Contains(e.Err.Error(), "Location header"):
		return fmt.Errorf("%s %s: the server sent a redirect to an address that is not valid", e.Op, shown)
	case shown == hiddenAddress && !errors.Is(e.Err, errRefused) && !errors.Is(e.Err, errTooMany):
		// A failed lookup or dial names the host, which here may be part of a password.
		return fmt.Errorf("%s %s: the request failed", e.Op, shown)
	}
	return fmt.Errorf("%s %s: %w", e.Op, shown, e.Err)
}
