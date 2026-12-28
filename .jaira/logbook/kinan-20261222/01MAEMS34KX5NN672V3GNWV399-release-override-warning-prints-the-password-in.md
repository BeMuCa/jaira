---
id: 01MAEMS34KX5NN672V3GNWV399
title: Release override warning prints the password in the address
status: done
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
commits:
  - 5963c6c77cb22c46bd40ad50c47b3249702ec224
  - 8637c29159e34a745fb3a1d2086db84a6edd9f6f
  - 954bdd999e832c11d43e8f91c255b811ccab6740
  - 3a5d58368a3c09b0d2190d054c5ed92f45fa4fab
created-at: 2026-12-22T10:29:29Z
updated-at: 2026-12-22T16:36:00Z
updated-by: Kinan
claimed-by: DZQ75T-1146149
claimed-at: 2026-12-22T16:32:26Z
outcome-what: "Overridden in core/selfupdate and core/market shows the address through ShownAddress (no user info, no query); tests for warnings and errors of all three variables."
outcome-why: "The override warning printed the whole address, password included, into CI logs."
outcome-resolves: "Warnings, --json override key and errors show host and path only, the mirror still gets user and password. Checked: error paths (401, refused connection, unparsable version), unusual input (every user-info form), permissions (server-sent addresses only in the 'url' key, unchanged); no shared state."
review-summary: "The warnings about a changed release or market address, and the errors of both commands, now show only scheme, host and path. User name, password, query and fragment are left out, and an address that may hold part of a password in host or path is replaced by '(address not shown)'. That holds for a released build too, which adds ref= to the market address. The mirror itself still gets the full address with user name and password."
review-gaps: |-
  note: limit: a misread address (user name taken as host) whose host answers https with a valid certificate and sends a relative redirect shows that host name in a later error; known and accepted
  note: limit: the url key of jaira lanes market --json is the download address the listing sent, query included; kept on purpose
  note: limit: a secret in the path of a mirror address is shown; host and path stay visible on purpose
test-verdict: "pass: race suite rc=0 (42 ok), go vet, gofmt, npm test 478/478 on b2cd356e; check-ticket-commits red on 6e724f62 only (known); DoD 1-5 tests run in that suite; 120 release-build runs (15 secret forms with @ and typed %40, market/--json/self upgrade --check, three variables): no user name or password in stdout or stderr; a mirror with a query is shown without it and fetched with ref=; two parallel dod writers 30/30 both land, read-only ticket folder exits 1 with the file unchanged"
hunt-verdict: "pass: bughunt done at b2cd356e, 0 findings of its own (market.go ref= edge noted on BGP5QW)"
review-verdict: "accept: no user name or password in any warning or error in 34560 runs over dev and released builds and all three variables; all five criteria hold"
review-round: 3
review-check: |-
  Nothing here needs a person before the milestone test. To try it, use a build of this branch:
  1. Run: JAIRA_MARKET_API='https://us3r:s3cr@127.0.0.1:1/lanes' jaira lanes market
  2. The error names https://127.0.0.1:1/lanes. Neither us3r nor s3cr is in it.
  3. Run: JAIRA_MARKET_API='https://us3r:12?s3cr@127.0.0.1:1/lanes' jaira lanes market
  4. The error says (address not shown). Neither us3r nor s3cr is in it.
review-verdict-gaps: |-
  note: limit: a misread address (user name taken as host) whose host answers https with a valid certificate and sends a relative redirect shows that host name in a later error; known and accepted
  note: limit: the url key of jaira lanes market --json is the download address the listing sent, query included; kept on purpose
  note: limit: a secret in the path of a mirror address is shown; host and path stay visible on purpose
round: 3
back-from: critique
back-by: lane
back-count: 1
---

# Release override warning prints the password in the address

## Definition of Done

- [x] The override warnings of self upgrade, self upgrade --check and the market show the host but not the password; a test for each of the three variables
  proof: TestOverrideWarningsHideThePassword (all three variables)
- [x] The user info is hidden in every form: user only (often a token), user:password, percent-encoded, a password with @ / # ? : or a space; one table test over all of them
  proof: TestOverriddenHidesTheUserInfo, TestMarketOverriddenHidesTheUserInfo (dev and released), TestReleasedBuildHidesAMisreadUserPart
- [x] Errors hide it as well: a 401 from the mirror, a refused connection, --version '1%zz'; tested
  proof: TestOverrideErrorsHideThePassword, TestReleasedBuildHidesAMisreadUserPart (failed connection, refused redirect, HTTP status, released build)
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
- **2026-12-22 15:07 · Kinan** — critique at 5963c6c7: no finding. Every address in a warning, the override key and the errors goes through ShownAddress or CleanError; same probe as BGP5QW, no secret shown.
- **2026-12-22 15:11 · Kinan** — dispatcher: waits in testing on purpose. The BGP5QW fix changes the market client these tests use, so testing and the hunt run once, for the whole branch, after all six tickets are built.
- **2026-12-22 15:43 · Kinan** — hunt report: 0 findings; checked concurrency, error paths, input, permissions | modules read whole: the source files of this ticket's commits, plus core/selfupdate/cache.go; read as a diff: none (first hunt); test files of the list only run, not read | not checked: a real GitHub request; the url field of lanes market --json is server data and was not judged
- **2026-12-22 15:44 · Kinan** — bughunt: done at 70c52da2 - 0 findings in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/NWV399.md core/selfupdate/override_test.go core/selfupdate/selfupdate.go internal/cli/override_warning_test.go
- **2026-12-22 15:53 · Kinan** — review: done at 70c52da2
- **2026-12-22 15:53 · Kinan** — review: core/selfupdate/address.go:49 (ShownAddress): a released build still prints the user name and the start of the password of JAIRA_MARKET_API when the user part holds a ?. core/market/market.go:67-74 (apiBase) adds ref= and re-encodes the query, so the @ that ShownAddress looks for has become %40 and the address is shown.
Example, release.Current=0.3.6, JAIRA_MARKET_API=https://us3r:12?s3cr@mirror.invalid/lanes, jaira lanes market prints 'Get https://us3r:12: ... us3r:12'. A token with a ? in it (https://tok?en@host) shows its first part the same way. Not in a dev build, which adds no ref: that is why every test is green. JAIRA_RELEASE_API and JAIRA_RELEASE_DOWNLOADS are not affected.
Fix: in ShownAddress also return hiddenAddress when u.RawQuery contains %40. Tried in a copy: core/market and core/selfupdate green, no leak left over 15 user-part forms in a dev and a released build.
Test: in core/market set release.Current to a version, run List over the user parts us3r:12?s3cr, us3r?s3cr and us3r:?s3cr with a transport that fails naming the host, and expect neither us3r nor s3cr in the error; add a ShownAddress case with %40 in the query in core/selfupdate/address_test.go.
Same fix as BGP5QW: one commit naming both tickets.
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
- **2026-12-22 16:02 · Kinan** — critique at 954bdd99: no finding. The finding of 15:59 is carried out as written, with its test. Probe repeated on a clean archive of 954bdd99: 838656 runs, no user name or password shown except after a followed relative redirect, which stays as judged at 15:59. core/market and core/selfupdate green, gofmt clean.
- **2026-12-22 16:02 · Kinan** — optimize at 954bdd99: no edit; what was left and why is in review-gaps.
- **2026-12-22 16:16 · Kinan** — hunt report: 0 findings of its own (the market.go edge is noted on BGP5QW) | read as diff since 70c52da2: core/market, core/selfupdate; read whole: core/selfupdate/address.go address_test.go | only ran a scratch fuzz and AddItem repro in core/ticket; no suite, no -race
- **2026-12-22 16:16 · Kinan** — bughunt: done at 0794b3cd - 0 findings of its own (the market.go edge is noted on BGP5QW), 2 modules, follow-up hunt since 70c52da2; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/NWV399.md core/selfupdate/address.go core/selfupdate/address_test.go core/selfupdate/override_test.go core/selfupdate/selfupdate.go internal/cli/override_warning_test.go
- **2026-12-22 16:26 · Kinan** — hunt report: 0 findings | seam diff 0794b3cd..b2cd356e only: core/edit set.go and checklist.go (setReady against this branch's core/ticket and core/gate), core/edit/tags.go, core/milestone/write.go, core/web web.go and config.go, internal/cli web_write.go, web_config.go, web_config_test.go; no module read whole; merge had no conflicts, merged code adds no new call into core/lane, core/market or core/selfupdate; go vet clean, focused tests of ticket, lane, market, selfupdate, edit, gate, milestone, web and internal/cli TestWeb* pass; scratch probe of 15 odd bodies through edit.SetBody: answered, stored and re-read ready agree | not checked: the umbrella's own code (hunted on its branch), web UI and e2e, full suite, -race
- **2026-12-22 16:26 · Kinan** — bughunt: done at b2cd356e - 0 findings, 0 modules read whole, follow-up hunt of the merge seam since 0794b3cd; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/NWV399.md core/selfupdate/address.go core/selfupdate/address_test.go core/selfupdate/override_test.go core/selfupdate/selfupdate.go internal/cli/override_warning_test.go
- **2026-12-22 16:32 · Kinan** — review: done at b2cd356e
- **2026-12-22 16:33 · Kinan** — report: override warnings show no user info and no query, in dev and released builds | lane signoff, dispatcher context 269k of 1000k, cache warm 60 min after its last answer | head b2cd356e, contains feat/web-board 1b018ff3: race suite, vet, npm test 478, browser tests 137/137 in Chromium and Firefox green; ticket-commit check red on 6e724f62 only; last ticket state left uncommitted in the worktree | open: nothing for a person; limits are in review-gaps
- **2026-12-22 16:35 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
