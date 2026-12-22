---
id: 01MAEG7KVYBX3R375KJWBGP5QW
title: Self upgrade follows a redirect from https to plain http
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "jaira never fetches release data over plain http from a remote host, also not after a redirect."
context: |-
  A release host reached over https can redirect jaira to plain http, and jaira follows.
  selfupdate.New in core/selfupdate/selfupdate.go builds an http.Client without CheckRedirect. Go follows a redirect from https to http by default.
  checksums.txt and the archive come from the same place, so somebody on the network path could then supply both.
  It needs a release host or mirror that sends such a redirect; GitHub does not. Found by reading while planning 2X6DMR, not run. Older than that ticket.
  Fix direction: a CheckRedirect in New that refuses a step from https to http and keeps the limit of ten redirects. core/market has its own client use, look at it too.
definition-of-done: a redirect from https to plain http is refused with a message that names the target; a redirect from https to https still works; a test for each
tags:
  - release
blocked-by: []
related: []
follows: 01MAEDKPES3AWERYXATH2X6DMR
commits: []
created-at: 2026-12-22T09:10:02Z
updated-at: 2026-12-22T14:56:53Z
updated-by: Kinan
claimed-by: DZQ75T-622387
claimed-at: 2026-12-22T14:50:18Z
outcome-what: "New core/selfupdate/address.go (trusted, ShownAddress, CheckStep, NewHTTPClient, CleanError), used by both the release and the market client; market download_url checked too; release note."
outcome-why: "net/http follows a redirect from https to plain http, and its errors print passwords and user names."
outcome-resolves: "Redirects and listing addresses that leave https are refused and named; no error of either client shows user info. Checked: error paths, unusual input (unparsable, relative, unescaped secrets), permissions (server-sent Location and download_url); no shared state, so no concurrency."
---

# Self upgrade follows a redirect from https to plain http

## Definition of Done

- [x] a redirect from https to plain http is refused with a message that names the target; a redirect from https to https still works; a test for each
  proof: TestRedirectSteps (https to https, https to http), core/selfupdate/address.go CheckStep
- [x] TestRedirectSteps covers: https to https; https to http; https to https to http; https to http to https; https to http on loopback (refused); loopback http to loopback http; loopback http to https; loopback http to remote http (refused); http with a user name on loopback (refused); an endless https loop stops at ten
  proof: TestRedirectSteps, TestRedirectLimitIsTen
- [x] The lane market follows the same rule for redirects and for every download_url in the listing; a test for each
  proof: TestListRefusesARedirectToPlainHTTP, TestListSkipsAPlainHTTPDownloadAddress
- [x] No error of either client prints a password or user name: refused redirect target, failed connection, address that does not parse, Location that does not parse; tested with user only, user:password, percent-encoded, @ / # ? : and a space in the password
  proof: TestShownAddressHidesSecrets, TestCleanErrorHidesSecrets, TestListStatusErrorHidesSecrets
- [x] A plain http override on localhost, 127.0.0.1 and ::1 works as before; the existing override tests pass unchanged
  proof: TestReleaseHostOverride* unchanged and green; TestRedirectSteps loopback cases
- [x] Acceptance rule: refusing a harmless redirect is better than fetching over plain http, and hiding a harmless address is better than showing a secret
  proof: core/selfupdate/address.go: ShownAddress hides on any doubt; CheckStep refuses https to http on loopback too

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] New file core/selfupdate/address.go: func trusted(u *url.URL) bool, cut out of OverrideOf without changing its rule (host not empty; https, or http without user info on localhost, 127.0.0.1, ::1). OverrideOf calls it; TestReleaseHostOverride* stays green unchanged
- [x] address.go: func ShownAddress(raw string) string, the only way an address reaches a message. It parses raw and returns scheme, host and path, without user info, query and fragment. When raw does not parse, or an @ is left in path, query or fragment, it returns the fixed text '(address not shown)'
- [x] address.go: func CheckStep(from, to *url.URL) error. Refuses when to is not trusted, and when from is https and to is http (loopback too). Text: 'refused to go from <ShownAddress(from)> to <ShownAddress(to)>: only https is allowed there'
- [x] address.go: func NewHTTPClient() *http.Client with Timeout 30s and CheckRedirect: stop at len(via) >= 10 with 'stopped after 10 redirects', else CheckStep(via[len(via)-1].URL, req.URL). selfupdate.New and market.New both use it
- [x] address.go: func CleanError(err error) error for *url.Error (errors.As), any other error unchanged. Op 'parse': return only 'the address is not valid', never the inner text. Else '<Op> <ShownAddress(URL)>: %w' of the inner error, but when the inner text holds 'Location header' say 'the server sent a redirect to an address that is not valid' instead. Used in both fetch functions on the errors of NewRequestWithContext and Do
- [x] core/market/market.go List: a download_url is no redirect, so CheckRedirect never sees it. Parse it and run selfupdate.CheckStep(parsed apiBase(), parsed download_url) before the fetch; a refusal or a parse failure becomes the existing 'could not fetch' warning for that file and the rest is still listed
- [x] New file core/selfupdate/address_test.go: TestRedirectSteps (table, httptest.NewTLSServer and NewServer, client := New() with client.HTTP.Transport = tls.Client().Transport), TestRedirectLimitIsTen, TestShownAddressHidesSecrets, TestCleanErrorHidesSecrets. For a remote http target use http://mirror.invalid/x: it must be refused before any lookup. Count hits on the http server and want 0 on a refusal
- [x] core/market/market_test.go: TestListRefusesARedirectToPlainHTTP and TestListSkipsAPlainHTTPDownloadAddress (a https listing with one http and one https download_url: one warning, one lane)
- [x] core/release/notes/BGP5QW.md, in the same commit: '- Let a release mirror or lane host redirect to https addresses only: jaira self upgrade and jaira lanes market now refuse a redirect from https to plain http, and skip a lane whose download address is plain http.'
- [x] gofmt the changed files, go vet and go test ./core/selfupdate ./core/market ./internal/cli in the golang:1.27 container

## Progress
- **2026-12-22 14:41 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead), reached with orca orchestration send
- **2026-12-22 14:48 · Kinan** — teamlead 2026-12-22: scope frozen. No change in internal/tui (a test there broken by a shared function may be adapted); a ticket that needs one stops with a question to the teamlead. Defects older than this branch: file only data loss or a security fault. Any other: one line in the review notes.
- **2026-12-22 14:48 · Kinan** — Why the plan looks like this.
Tried with golang:1.27: when CheckRedirect refuses, net/http puts the raw redirect target into the error, password included: Get "https://a:pw@b/x": refused. For every other failure it hides the password but shows the user name, which is often a token. A Location that does not parse is printed raw. http.NewRequest prints the raw address too, reachable with --version '1%zz'. So the fix for the redirect alone would have added a leak; ShownAddress and CleanError belong in this ticket, NWV399 reuses them.
Why URL.Redacted() is not enough: it keeps a user name that is a token, and an unescaped password moves elsewhere. https://user:12/34@mirror parses as host user:12 with path /34@mirror, https://user:p@ss/word@mirror as host ss. Hence the rule about an @ left over after the host.
https to http on loopback is refused: the definition of done says https to plain http, and a remote host has no business sending jaira to a local port. Redirects among loopback addresses keep working.
Setting CheckRedirect switches off Go's own limit of ten, so it is written out.
Edges that do not apply: file paths, CRLF, two writers. Not in scope: an invalid HTTP_PROXY value, which Go prints itself.
- **2026-12-22 14:56 · Kinan** — Past the plan: CleanError also keeps the redirect-limit text (errTooMany) - with a relative Location the url.Error URL is the bare path, shown as hidden. The market's 'HTTP <status>' line uses ShownAddress already here (DoD 4); NWV399 only needs tests for it.
