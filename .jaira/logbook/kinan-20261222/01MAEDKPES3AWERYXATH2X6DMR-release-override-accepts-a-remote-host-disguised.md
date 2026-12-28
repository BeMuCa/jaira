---
id: 01MAEDKPES3AWERYXATH2X6DMR
title: Release override accepts a remote host disguised as loopback
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: A plain-http release override is accepted only when the host really is loopback.
context: |-
  JAIRA_RELEASE_API or JAIRA_RELEASE_DOWNLOADS = http://localhost:80@evil.example.com/dl is accepted.
  The request then goes in cleartext to evil.example.com, and 'jaira self upgrade' would install what it serves.
  Cause: OverrideOf in core/selfupdate/selfupdate.go splits the string by hand and reads userinfo as the host. Parse with net/url and check Hostname().
  Found by the bug hunt of 17AV52; older than that branch.
definition-of-done: "OverrideOf refuses a plain-http URL with userinfo or a non-loopback hostname; a table test covers localhost:80@host, 127.0.0.1@host, [::1] with a port and the plain loopback forms"
tags:
  - release
blocked-by: []
related: []
follows: 01MACS596QTPXG0PV45817AV52
commits:
  - e4d6c3bfed082e1b0601509a31befd2b476d27f2
  - 3a6675033dad1ace8811198604d88a0d578fe554
  - 34241251377d2cf710d1e6f567eb05de6a219bd6
  - a61456ca6d5f30c7646c8982bfcb1355aa25eaf8
  - 0536ad042839920c1a59ce0832c2dd915c7be292
created-at: 2026-12-22T08:24:12Z
updated-at: 2026-12-22T14:24:42Z
updated-by: Kinan
claimed-by: DZQ75T-226508
claimed-at: 2026-12-22T09:48:32Z
outcome-what: "OverrideOf in core/selfupdate reads the address with url.Parse. Plain http is accepted only for localhost, 127.0.0.1 or ::1 without a user part."
outcome-why: "http://localhost:80@evil.example.com was accepted and the upgrade went in cleartext to the remote host."
outcome-resolves: "Every refused form of the definition of done is in one table test, https stays accepted, and the market address goes through the same function."
review-summary: "The three addresses a person can set by environment variable (JAIRA_RELEASE_API, JAIRA_RELEASE_DOWNLOADS, JAIRA_MARKET_API) are now read with Go's own address parser instead of being cut apart by hand. It is the parser the download itself uses, so the host that is checked is the host that is contacted. Any https address with a host is accepted. Plain http is accepted only when the host is exactly localhost, 127.0.0.1 or ::1 and no user name stands in front of it. Everything else is ignored and jaira uses GitHub. That closes the hole: http://localhost:80@evil.example.com looked local but went to evil.example.com. http://[::1]:8080, wrongly refused before, works now. The review tried about 85 disguised addresses by hand and 400,000 generated ones, and recorded which machine each accepted one would contact: no plain-http address left this machine, and a proxy setting does not change that."
review-gaps: |-
  note: limit: harmless local forms such as http://LOCALHOST, http://127.0.0.2 and http://localhost. (with a dot at the end) are refused too; the ticket decides that on purpose
  note: elsewhere: core/selfupdate/selfupdate.go:131 - an accepted https address can still redirect the download to plain http; older, filed as BGP5QW
  note: elsewhere: core/selfupdate/selfupdate.go:81 - a refused address is dropped without a message; older, filed as 635M0M
  note: elsewhere: internal/cli/self.go:181 and :239, core/market/market.go:88 - the "overridden by" warning prints the whole address, so the password of https://user:password@mirror appears in the terminal or a CI log; older than this change, new ticket
test-verdict: "pass: Head 30ff8d05: build, gofmt, go vet, go test -race of all packages, npm test 468/468, e2e Chromium and Firefox 77/77 pass; check-ticket-commits is red on 6e724f62 only. DoD 1-4 covered by override_test.go. Tried with the built binary and all outside traffic sent to a local proxy: self upgrade --check and lanes market ignore disguised hosts and use the default address, 127.0.0.1 is used. The change writes nothing."
hunt-verdict: "pass: bughunt done at 30ff8d05, 0 change, 2 pre-existing (redirect to plain http is BGP5QW; silent refusal filed as 635M0M)"
review-verdict: "accept: all four criteria hold in code and tests; no disguised host got past the check"
review-round: 1
review-check: |-
  1. Use the jaira built from this branch, in any folder with a jaira board, with network access.
  2. Run: JAIRA_MARKET_API='http://localhost:80@127.0.0.1:9/x' jaira lanes market
  3. You should see the normal list of lanes from GitHub and no line saying the address was overridden: the disguised address was ignored. An old jaira says "connection refused" here.
  4. Run: JAIRA_MARKET_API='http://127.0.0.1:9' jaira lanes market
  5. You should see an error that names 127.0.0.1:9 and "connection refused": a plain local address is still used.
  6. The other forms are covered by: go test ./core/selfupdate/ -run TestReleaseHostOverride
review-verdict-gaps: |-
  note: limit: harmless local forms such as http://LOCALHOST, http://127.0.0.2 and http://localhost. (with a dot at the end) are refused too; the ticket decides that on purpose
  note: elsewhere: core/selfupdate/selfupdate.go:131 - an accepted https address can still redirect the download to plain http; older, filed as BGP5QW
  note: elsewhere: core/selfupdate/selfupdate.go:81 - a refused address is dropped without a message; older, filed as 635M0M
  note: elsewhere: internal/cli/self.go:181 and :239, core/market/market.go:88 - the "overridden by" warning prints the whole address, so the password of https://user:password@mirror appears in the terminal or a CI log; older than this change, new ticket
---

# Release override accepts a remote host disguised as loopback

## Definition of Done

- [x] OverrideOf refuses a plain-http URL with userinfo or a non-loopback hostname; a table test covers localhost:80@host, 127.0.0.1@host, [::1] with a port and the plain loopback forms
  proof: core/selfupdate/override_test.go TestReleaseHostOverrideRefusesCleartextAndOddSchemes and ...HonoursHTTPSAndLoopback; core/selfupdate/selfupdate.go OverrideOf
- [x] every form that is not plainly loopback is refused, one table test over all of them: userinfo (also empty, and in front of a loopback host), backslash before @, localhost.evil.com, percent-encoded host, empty host, 'localhost.' with a trailing dot, 127.0.0.2, 0.0.0.0, an IPv6 zone, http:localhost without slashes
  proof: TestReleaseHostOverrideRefusesCleartextAndOddSchemes lists every refused form
- [x] https stays accepted, also with user:password for a private mirror; https without a host is refused; an upper-case scheme counts as the same scheme
  proof: TestReleaseHostOverrideHonoursHTTPSAndLoopback (user:pw, HTTPS) and TestReleaseHostOverrideRefusesCleartextAndOddSchemes (https:///dl, https:example.com)
- [x] acceptance rule: refusing a strange but harmless loopback address is better than accepting one remote host over plain http
  proof: core/selfupdate/selfupdate.go OverrideOf: plain http only for three exact host names without user part

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/selfupdate/override_test.go: extend the two existing table tests with the refused and accepted forms from the definition of done; run them and see localhost:80@evil.example.com and 127.0.0.1@evil.example.com fail on today's code, and http://[::1]:8080 too (today it is wrongly refused)
- [x] core/selfupdate/selfupdate.go, OverrideOf: replace the hand splitting with url.Parse. Parse error or empty Hostname(): refuse. https: accept. http: accept only when User is nil and Hostname() is exactly localhost, 127.0.0.1 or ::1. Anything else: refuse. Return the text as given, as today
- [x] correct the comment on OverrideOf: the host is read by the same parser http.Client uses, so the host that is checked is the host that is dialled
- [x] add one test that OverrideOf for JAIRA_MARKET_API refuses the disguised host as well: core/market calls the same function, no change there
- [x] release note core/release/notes/2X6DMR.md, one line: use https or a plain localhost, 127.0.0.1 or [::1] address in JAIRA_RELEASE_API, JAIRA_RELEASE_DOWNLOADS and JAIRA_MARKET_API; an http address with a user name in front of the host is ignored now
- [x] gofmt and vet; go test -race ./core/selfupdate/ ./core/market/ and the self and market tests in ./internal/cli/; commit code, note and ticket file together. cache.go stays untouched

## Progress
- **2026-12-22 09:09 · Kinan** — Checked by running net/url on Go 1.27: http://localhost:80@evil.example.com gives Hostname evil.example.com with a user part. Backslash before @, %2e, %00 and a tab in the host are parse errors. localhost. (trailing dot), LOCALHOST and ::1%lo keep their own Hostname, so an exact comparison refuses them. '#@evil.com' and '?@evil.com' after a loopback host stay on the loopback host, for the check and for the request alike: http.Client uses the same parser, and the path added behind the address cannot change the host.
Decided: compare against three exact names instead of net.IP.IsLoopback. That accepts nothing new; 127.0.0.2 stays refused as today.
Decided: https with user:password stays accepted. A private mirror with a login is a real use, it works today, and TLS still proves the host. https without a host never worked and is refused, so jaira falls back to GitHub.
Edges that do not apply: file paths, CRLF, two writers, a failure halfway (the function reads one environment value). Very long values need no rule.
Not part of this ticket: a redirect from https to plain http is followed by http.Client. It is older and sits behind OverrideOf; filed as a follow-up.
- **2026-12-22 09:13 · Kinan** — Checked four kinds of fault: two writers and failure halfway do not apply (one environment value is read); unusual input is the table test; trust from outside is the change itself. No second remote-address override parses by hand. Release note is marked as needing action.
- **2026-12-22 09:57 · Kinan** — bughunt: pre-existing: core/selfupdate/selfupdate.go:131 - The download client follows redirects without checking where they lead. An https address, the default one included, can send the download on to a plain http address on another machine, so the rule 'https or this machine only' holds for the first address alone. Example: an override server answers with a redirect to http. Confirmed by reading: no redirect check is set anywhere on the client.
- **2026-12-22 09:57 · Kinan** — bughunt: pre-existing: core/selfupdate/selfupdate.go:81 - A refused override address is dropped without a word, and the upgrade then downloads from GitHub instead of the address the person set. Example: JAIRA_RELEASE_DOWNLOADS=http://mirror.example or an address with a typing mistake. Confirmed by reading: the function returns empty and the callers at lines 45 and 55 fall back to the default.
- **2026-12-22 09:58 · Kinan** — hunt report: 2 findings, 0 brought in by this branch, both noted above | read whole: core/selfupdate/selfupdate.go; concurrency, error paths, unusual input and permissions checked | not checked: cache.go, install.go and replace.go of the same package were not read whole; no redirect was run against a server
- **2026-12-22 09:58 · Kinan** — bughunt: done at 30ff8d05 - 2 findings (0 change, 2 pre-existing) in 1 module, first hunt; concurrency, error paths, input, permissions checked; files: core/selfupdate/selfupdate.go
- **2026-12-22 09:59 · Kinan** — Line correction for the hunt notes above: the client without a redirect check is at core/selfupdate/selfupdate.go:131.
- **2026-12-22 09:59 · Kinan** — bughunt: done at 30ff8d05 - 2 findings (0 change, 2 pre-existing) in 1 module, first hunt; concurrency, error paths, input, permissions checked; files: core/selfupdate/selfupdate.go
- **2026-12-22 10:25 · Kinan** — testing: checks rerun on 26ee752b and green (build, gofmt, vet, race tests, npm test, e2e in both browsers, dist rebuild; check-ticket-commits red on 6e724f62 only). This ticket's code did not change since 30ff8d05.
- **2026-12-22 10:28 · Kinan** — review: done at 26ee752b
- **2026-12-22 11:00 · Kinan** — testing: checks rerun on 84e39066 and green (build, gofmt, vet, race tests, npm test, e2e in both browsers; check-ticket-commits red on 6e724f62 only).
- **2026-12-22 11:01 · Kinan** — report: fixed, reviewed and accepted on feat/2x6dmr, head 84e39066 | signoff, context unknown | open: nothing for this ticket; Kinan accepts it with the whole umbrella
- **2026-12-22 14:24 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
