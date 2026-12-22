---
id: 01MAEDKPES3AWERYXATH2X6DMR
title: Release override accepts a remote host disguised as loopback
status: critique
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
commits: []
created-at: 2026-12-22T08:24:12Z
updated-at: 2026-12-22T09:13:41Z
updated-by: Kinan
claimed-by: DZQ75T-2556931
claimed-at: 2026-12-22T09:12:27Z
outcome-what: "OverrideOf in core/selfupdate reads the address with url.Parse. Plain http is accepted only for localhost, 127.0.0.1 or ::1 without a user part."
outcome-why: "http://localhost:80@evil.example.com was accepted and the upgrade went in cleartext to the remote host."
outcome-resolves: "Every refused form of the definition of done is in one table test, https stays accepted, and the market address goes through the same function."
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
