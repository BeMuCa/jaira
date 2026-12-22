---
id: 01MAEG7KVYBX3R375KJWBGP5QW
title: Self upgrade follows a redirect from https to plain http
status: done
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
commits:
  - e792d1def6a23a4c943be7b3572391659291a042
  - 16c90ccd539671723921f857369002c8c89fc552
  - 56b8a2f7bd1d46d9b1984cf01cd500510c72e01b
  - 70c52da25e4438d4d4599fe03fb06f1f1a250b1b
  - 8637c29159e34a745fb3a1d2086db84a6edd9f6f
  - 954bdd999e832c11d43e8f91c255b811ccab6740
  - 0794b3cdeee008bb0d68fdfba4b50abd72417b2a
  - b2cd356e35454d17d13287af5e1af77343ed8ff9
  - 3a5d58368a3c09b0d2190d054c5ed92f45fa4fab
created-at: 2026-12-22T09:10:02Z
updated-at: 2026-12-22T16:35:46Z
updated-by: Kinan
claimed-by: DZQ75T-1146149
claimed-at: 2026-12-22T16:32:23Z
outcome-what: "New core/selfupdate/address.go (trusted, ShownAddress, CheckStep, NewHTTPClient, CleanError), used by both the release and the market client; market download_url checked too; release note."
outcome-why: "net/http follows a redirect from https to plain http, and its errors print passwords and user names."
outcome-resolves: "Redirects and listing addresses that leave https are refused and named; no error of either client shows user info. Checked: error paths, unusual input (unparsable, relative, unescaped secrets), permissions (server-sent Location and download_url); no shared state, so no concurrency."
review-summary: "jaira self upgrade and jaira lanes market now share one web client (core/selfupdate/address.go). It checks every redirect: the next address must be https, or plain http on this machine when the step before was plain http too; https to plain http is always refused, and ten redirects is the limit. The lane market checks each download address of the listing the same way and skips a refused lane with a warning. Every address in an error is cut to scheme, host and path, and is hidden whole when an @ or %40 suggests that part of a password was read as host or path. A released build adds ref= to such an address without rewriting it, so the sign that hides it stays."
review-gaps: |-
  note: limit: a misread address (user name taken as host) whose host answers https with a valid certificate and sends a relative redirect shows that host name in a later error; known and accepted
  note: limit: core/market/market.go:70 - a JAIRA_MARKET_API query that holds @ or %40 and its own ref= sends both, its own first; a mirror that reads the first one serves that ref instead of the release tag
  note: elsewhere: scripts/install.sh:20 and :33 follow https to plain http, there before this branch; filed as DR0HN0
round: 5
back-from: critique
back-by: lane
back-count: 1
test-verdict: "pass: race suite rc=0 (42 ok), go vet, gofmt, npm test 478/478 on b2cd356e; check-ticket-commits red on 6e724f62 only (known); DoD 1-6 tests run in that suite; 120 release-build runs (15 secret forms with @ and typed %40, market/--json/self upgrade --check, three variables): no user name or password in stdout or stderr; a mirror with a query is shown without it and fetched with ref=; plain http with a user name skipped with a warning; two parallel dod writers 30/30 both land, read-only ticket folder exits 1 with the file unchanged"
hunt-verdict: "pass: bughunt done at b2cd356e, 0 blocker; 1 change note (market.go:70-73, a ref= already in a query with @ or %40 stays first), known, no blocker"
review-verdict: "accept: no plain http request and no secret got through in 34560 runs over dev and released builds; all six criteria hold"
review-round: 5
review-check: "Nothing needs a person: a redirect needs a test server with its own certificate. go test ./core/selfupdate ./core/market -run 'TestRedirectSteps|TestRedirectLimitIsTen|TestList|TestFetch|TestCleanError|TestReleasedBuild' covers it."
review-verdict-gaps: |-
  note: limit: a misread address (user name taken as host) whose host answers https with a valid certificate and sends a relative redirect shows that host name in a later error; known and accepted
  note: limit: core/market/market.go:70 - a JAIRA_MARKET_API query that holds @ or %40 and its own ref= sends both, its own first; a mirror that reads the first one serves that ref instead of the release tag
  note: elsewhere: scripts/install.sh:20 and :33 follow https to plain http, there before this branch; filed as DR0HN0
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
  proof: TestReleasedBuildHidesAMisreadUserPart, TestShownAddressHidesSecrets, TestCleanErrorHidesSecrets, TestListStatusErrorHidesSecrets (dev and released)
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
- **2026-12-22 15:07 · Kinan** — critique at 5963c6c7: no finding. Every request of both clients goes through NewHTTPClient, download_url through CheckStep; loopback rule and ten-redirect limit unchanged. Probe: 18 user-info forms x 3 hosts x 5 schemes through redirect, download_url, redirect after download_url, override and errors, no secret in any text. Left alone: an invalid HTTP_PROXY value (note 14:48).
- **2026-12-22 15:10 · Kinan** — optimize at 5963c6c7: one finding, sent back because it adds a check to Fetch and so changes behaviour.
core/market/market.go:181-196, func download: delete it. Line 165 calls c.fetch(ctx, it.DownloadURL) again.
Its check moves into func fetch (line 213), directly after the error check of NewRequestWithContext: parse apiBase() (error through selfupdate.CleanError), then 'if err := selfupdate.CheckStep(from, req.URL); err != nil { return nil, err }'. req.URL is the parsed address, so the second url.Parse goes.
The parameter 'url' of fetch hides the package net/url: rename it to address, line 229 too. Move the reason of the download comment (a listed address is no redirect, CheckRedirect never sees it) onto fetch.
Why: Fetch (line 203) calls c.fetch with an address nobody checked there; it relies on List. With the check in fetch no request of this client can skip it. The catalogue address itself passes, OverrideOf only returns trusted ones.
Add one test: New().Fetch with Entry URL http://us3r:s3cr@mirror.invalid/x.md is refused and shows no secret.
Tried in a copy of 5963c6c7 with golang:1.27: vet, core/market, core/selfupdate and the market, override and self upgrade tests of internal/cli are green, and that test passes.
- **2026-12-22 15:17 · Kinan** — critique round 2 at 16c90ccd: no finding. The check sits in fetch, which List and Fetch both use; the listing request compares apiBase with itself, so a trusted override passes, plain http on loopback too (the tests built on serve run that way). The rename url to address ends the shadowing of net/url; errors still go through CleanError or ShownAddress.
Run with golang:1.27 on a copy: vet of core/market and core/selfupdate, tests of core/market, core/selfupdate and internal/cli green. With the CheckStep call removed TestFetchRefusesAPlainHTTPAddress fails. TestListSkipsAPlainHTTPDownloadAddress does not: it counts warnings, and a failed lookup is a warning as well. Left alone: List goes through the same fetch.
- **2026-12-22 15:17 · Kinan** — optimize round 2 at 16c90ccd: nothing to do, no edit. Its own finding of 15:10 is carried out as written.
- **2026-12-22 15:17 · Kinan** — dispatcher: open small point for the next code round: TestListSkipsAPlainHTTPDownloadAddress in core/market/market_test.go stays green without the address check, so it proves nothing for definition-of-done item 3. Make it fail without CheckStep (a server that would answer, and a look at the warning text).
- **2026-12-22 15:25 · Kinan** — teamlead 2026-12-22, load rule until further notice: one heavy job per branch at a time (full Go suite, -race, or a full e2e run in one browser), full Go suites with -p 2. Focused tests may run beside it. No test is dropped. A timeout or red test from this period counts only after it was repeated alone; no raised timeout, no code change because of it.
- **2026-12-22 15:33 · Kinan** — critique at 56b8a2f7 (test only): no finding. The open point of 15:17 is closed: with CheckStep switched off in a copy the test fails with 'refused 0 addresses', with it core/market is green (golang:1.27, vet and gofmt clean).
- **2026-12-22 15:43 · Kinan** — hunt report: 0 findings; checked concurrency, error paths, input, permissions | modules read whole: the source files of this ticket's commits, plus core/selfupdate/cache.go; read as a diff: none (first hunt); test files of the list only run, not read | not checked: a real GitHub request, an HTTP proxy, Windows; go test of core/selfupdate and core/market passed
- **2026-12-22 15:44 · Kinan** — bughunt: done at 70c52da2 - 0 findings in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/BGP5QW.md core/selfupdate/address.go core/selfupdate/address_test.go core/selfupdate/selfupdate.go
- **2026-12-22 15:52 · Kinan** — review: done at 70c52da2
- **2026-12-22 15:53 · Kinan** — review: core/selfupdate/address.go:49 (ShownAddress): a released build still prints the user name and the start of the password of JAIRA_MARKET_API when the user part holds a ?. core/market/market.go:67-74 (apiBase) adds ref= and re-encodes the query, so the @ that ShownAddress looks for has become %40 and the address is shown.
Example, release.Current=0.3.6, JAIRA_MARKET_API=https://us3r:12?s3cr@mirror.invalid/lanes, jaira lanes market prints 'Get https://us3r:12: ... us3r:12'. A token with a ? in it (https://tok?en@host) shows its first part the same way. Not in a dev build, which adds no ref: that is why every test is green. JAIRA_RELEASE_API and JAIRA_RELEASE_DOWNLOADS are not affected.
Fix: in ShownAddress also return hiddenAddress when u.RawQuery contains %40. Tried in a copy: core/market and core/selfupdate green, no leak left over 15 user-part forms in a dev and a released build.
Test: in core/market set release.Current to a version, run List over the user parts us3r:12?s3cr, us3r?s3cr and us3r:?s3cr with a transport that fails naming the host, and expect neither us3r nor s3cr in the error; add a ShownAddress case with %40 in the query in core/selfupdate/address_test.go.
- **2026-12-22 15:59 · Kinan** — critique round at 8637c291: one finding, sent back.
core/market/market.go:70: the new branch looks only for a literal @, so a query that holds only a typed %40 is still re-encoded. Re-encoding drops a part with ; or a bad % and overwrites an own ref=, the %40 goes with it, and a released build then shows the host. Use the condition ShownAddress uses: if strings.Contains(u.RawQuery, "@") || strings.Contains(u.RawQuery, "%40") {
Example, version 0.3.6: JAIRA_MARKET_API='https://us3r:12?s3;cr%40mirror.invalid/lanes' prints 'Get https://us3r:12: ...' and 'https://us3r:12: HTTP 403'; a dev build prints (address not shown). Same with ?s3cr%zz%40 and ?ref=s3cr%40.
Comment above it: say 'An @ or %40 in the query'.
Test, core/market/market_test.go, TestReleasedBuildHidesAMisreadUserPart: before the info loop build 'var starts []string', append info+"@" and info+"%40" for every info, range over starts, and set the variable to "https://"+info+"mirror.invalid/lanes". Tried in a copy: 9 failures without the edit, core/market and core/selfupdate green with it.
Why this is complete: ShownAddress decides by @ in path or fragment, which apiBase never changes, and by @ or %40 in the query, which is then never re-encoded.
Probe: 838656 runs, all three variables, dev and 0.3.6, separators ? # / // /../ ; & % space backslash, HTTPS, IPv6, @ and %40, failed connection, 403, refused, invalid and relative redirects. Without a followed redirect this is the only leak.
Shape, left as it is: always appending is shorter, but an override with its own ref= would then send its own value first and lose the pin. Deciding from the raw override alone does not work, because redirects bring new addresses.
Left alone: a query with @ and its own ref= sends both, own value first. No secret is shown, but a mirror that takes the first value serves that ref and not the release tag. A normal query is unchanged: sorted, re-encoded, ref= set to the release tag, address shown.
Left alone, older than this commit: when the misread host itself answers https with a valid certificate for that name and sends a relative redirect, the next address is https://us3r:12/rel without the @, and a later error shows it, in every build and for all three variables. It needs a server that proves the user name as its host name.
- **2026-12-22 16:01 · Kinan** — critique at 954bdd99: no finding. The finding of 15:59 is carried out as written, with its test. Probe repeated on a clean archive of 954bdd99: 838656 runs, no user name or password shown except after a followed relative redirect, which stays as judged at 15:59. core/market and core/selfupdate green, gofmt clean.
- **2026-12-22 16:01 · Kinan** — optimize at 954bdd99: no edit; what was left and why is in review-gaps.
- **2026-12-22 16:16 · Kinan** — bughunt: change: core/market/market.go:70-73 - class: a JAIRA_MARKET_API query holding @ or %40 is only appended to, so a ref= it already carries stays in front of the pinned one and a server reading the first ref serves that one (before, q.Set replaced it); example: '?ref=main&who=a%40b' on a released build asks ref=main first. Override users only, not a blocker. Also applies to NWV399 (same lines). read
- **2026-12-22 16:16 · Kinan** — hunt report: 1 finding (1 change, not a blocker), noted on BGP5QW | read as diff since 70c52da2: core/market, core/selfupdate; read whole: none | only ran a scratch fuzz and AddItem repro in core/ticket; no suite, no -race
- **2026-12-22 16:16 · Kinan** — bughunt: done at 0794b3cd - 1 finding (1 change, not a blocker), noted on BGP5QW, 2 modules, follow-up hunt since 70c52da2; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/BGP5QW.md core/selfupdate/address.go core/selfupdate/address_test.go core/selfupdate/selfupdate.go
- **2026-12-22 16:25 · Kinan** — hunt report: 0 findings | seam diff 0794b3cd..b2cd356e only: core/edit set.go and checklist.go (setReady against this branch's core/ticket and core/gate), core/edit/tags.go, core/milestone/write.go, core/web web.go and config.go, internal/cli web_write.go, web_config.go, web_config_test.go; no module read whole; merge had no conflicts, merged code adds no new call into core/lane, core/market or core/selfupdate; go vet clean, focused tests of ticket, lane, market, selfupdate, edit, gate, milestone, web and internal/cli TestWeb* pass; scratch probe of 15 odd bodies through edit.SetBody: answered, stored and re-read ready agree | not checked: the umbrella's own code (hunted on its branch), web UI and e2e, full suite, -race
- **2026-12-22 16:26 · Kinan** — bughunt: done at b2cd356e - 0 findings, 0 modules read whole, follow-up hunt of the merge seam since 0794b3cd; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/BGP5QW.md core/selfupdate/address.go core/selfupdate/address_test.go core/selfupdate/selfupdate.go
- **2026-12-22 16:32 · Kinan** — review: done at b2cd356e
- **2026-12-22 16:33 · Kinan** — report: no redirect and no download_url from https to plain http in the release and market clients, no secret in their errors | lane signoff, dispatcher context 269k of 1000k, cache warm 60 min after its last answer | head b2cd356e, contains feat/web-board 1b018ff3: race suite, vet, npm test 478, browser tests 137/137 in Chromium and Firefox green; ticket-commit check red on 6e724f62 only; last ticket state left uncommitted in the worktree | open: nothing for a person; limits are in review-gaps; scripts/install.sh has the same redirect fault, filed as DR0HN0
- **2026-12-22 16:35 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
