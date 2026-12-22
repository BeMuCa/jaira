---
id: 01MAEMS34KX5NN672V3GNWV399
title: Release override warning prints the password in the address
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: A warning about an overridden release or market address never shows a password.
context: |-
  The warning 'release host overridden by ...' prints the whole address, with the password in it.
  Example: JAIRA_RELEASE_DOWNLOADS=https://user:password@mirror.example/dl and 'jaira self upgrade'. In CI the password then stands in the log.
  Places: internal/cli/self.go lines 181 and 239, through Overridden in core/selfupdate/selfupdate.go; and Overridden in core/market/market.go for JAIRA_MARKET_API.
  An https address with a user and a password is allowed on purpose, for private mirrors.
  Fix direction: net/url has URL.Redacted(). Found by the review of 2X6DMR by reading; older than that branch.
definition-of-done: "The override warnings of self upgrade, self upgrade --check and the market show the host but not the password; a test for each of the three variables"
tags:
  - release
blocked-by: []
related: []
follows: 01MAEDKPES3AWERYXATH2X6DMR
commits: []
created-at: 2026-12-22T10:29:29Z
updated-at: 2026-12-22T15:05:02Z
updated-by: Kinan
claimed-by: DZQ75T-918677
claimed-at: 2026-12-22T15:00:58Z
outcome-what: "Overridden in core/selfupdate and core/market shows the address through ShownAddress (no user info, no query); tests for warnings and errors of all three variables."
outcome-why: "The override warning printed the whole address, password included, into CI logs."
outcome-resolves: "Warnings, --json override key and errors show host and path only, the mirror still gets user and password. Checked: error paths (401, refused connection, unparsable version), unusual input (every user-info form), permissions (server-sent addresses only in the 'url' key, unchanged); no shared state."
---

# Release override warning prints the password in the address

## Definition of Done

- [x] The override warnings of self upgrade, self upgrade --check and the market show the host but not the password; a test for each of the three variables
  proof: TestOverrideWarningsHideThePassword (all three variables)
- [x] The user info is hidden in every form: user only (often a token), user:password, percent-encoded, a password with @ / # ? : or a space; one table test over all of them
  proof: TestOverriddenHidesTheUserInfo, TestMarketOverriddenHidesTheUserInfo
- [x] Errors hide it as well: a 401 from the mirror, a refused connection, --version '1%zz'; tested
  proof: TestOverrideErrorsHideThePassword (401, refused connection, --version 1%zz)
- [x] The mirror still receives the user name and password: a test server that asks for them is answered
  proof: TestOverrideWarningsHideThePassword: privateMirror answers only with us3r:s3cr
- [x] Acceptance rule: hiding a harmless address is better than showing a secret
  proof: core/selfupdate/address.go ShownAddress returns (address not shown) on any doubt

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Needs ShownAddress and CleanError from BGP5QW (core/selfupdate/address.go); do that ticket first
- [x] core/selfupdate/selfupdate.go Overridden and core/market/market.go Overridden: print name + '=' + ShownAddress(v) instead of the raw value. That covers both warnings in internal/cli/self.go, both notes in internal/cli/market.go and the 'override' key of lanes market --json and adopt --json
- [x] core/market/market.go fetch: the line '%s: HTTP %d' prints the raw address on every status but 200 and 404, so a wrong password (401) shows the password. Use selfupdate.ShownAddress(url)
- [x] Grep core/selfupdate, core/market, internal/cli/self.go and internal/cli/market.go for every other place that formats an address or the environment value; each goes through ShownAddress or CleanError
- [x] core/selfupdate/override_test.go: TestReleaseHostOverrideHonoursHTTPSAndLoopback gets a second column with the shown address (HTTPS:// is shown as https://, user:pw@ is gone); downloadBase() must still return the value unchanged, password included
- [x] core/selfupdate/override_test.go TestOverriddenHidesTheUserInfo and core/market/market_test.go TestMarketOverriddenHidesTheUserInfo and TestMarketStatusErrorHidesTheUserInfo (401)
- [x] internal/cli/override_warning_test.go (file of 635M0M): TestOverrideWarningsHideThePassword, one case per variable: self upgrade --check and a real self upgrade with JAIRA_RELEASE_API and with JAIRA_RELEASE_DOWNLOADS, lanes market, adopt and both with --json with JAIRA_MARKET_API. Server: httptest.NewTLSServer, address https://user:geheim@127.0.0.1:port; set http.DefaultTransport to srv.Client().Transport and restore it. Check stdout and stderr together
- [x] core/release/notes/NWV399.md, in the same commit: '- Change the password of a private release or lane mirror if it stands in an old log: jaira self upgrade and jaira lanes market no longer print the user name, password or query of the address they were pointed at.'
- [x] gofmt, go vet, go test ./core/selfupdate ./core/market ./internal/cli in the container

## Progress
- **2026-12-22 14:42 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead), reached with orca orchestration send
- **2026-12-22 14:48 · Kinan** — teamlead 2026-12-22: scope frozen. No change in internal/tui (a test there broken by a shared function may be adapted); a ticket that needs one stops with a question to the teamlead. Defects older than this branch: file only data loss or a security fault. Any other: one line in the review notes.
- **2026-12-22 14:49 · Kinan** — The whole user info goes, not only the password: https://<token>@host is a common form and URL.Redacted() leaves the token standing. The query goes too, because mirrors sign addresses there. Host and path stay, they say which mirror it is.
Found beside the warnings: core/market fetch prints the raw address on a 401 or 500. That is the likeliest leak of all, a wrong password is what produces the 401.
Left as it is: the 'url' key of lanes market --json. It is the download address the listing itself sent and a script may fetch it; it is not the overridden address.
- **2026-12-22 15:04 · Kinan** — The market's 'HTTP <status>' line (401 leak) was already fixed with BGP5QW. Left as planned: the 'url' key of lanes market --json is the download address the listing sent.
