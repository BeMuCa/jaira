---
id: 01MAEK3ERS9R151CFNCN635M0M
title: A refused release or market address is dropped without a word
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: jaira says so when it does not use an address the person set.
context: |-
  A refused address in JAIRA_RELEASE_DOWNLOADS, JAIRA_RELEASE_API or JAIRA_MARKET_API is ignored silently and jaira uses GitHub instead.
  Example: JAIRA_RELEASE_DOWNLOADS=http://mirror.example, or a typing mistake.
  Where: core/selfupdate/selfupdate.go, OverrideOf and its callers. Older than branch feat/2x6dmr; found by the bug hunt at 30ff8d05.
definition-of-done: A command that skips a set address prints which variable it skipped and why; a test covers it
tags: []
blocked-by: []
related: []
follows: 01MAEDKPES3AWERYXATH2X6DMR
commits: []
created-at: 2026-12-22T10:00:11Z
updated-at: 2026-12-22T15:30:47Z
updated-by: Kinan
claimed-by: DZQ75T-1298829
claimed-at: 2026-12-22T15:10:12Z
outcome-what: "readOverride gives a fixed reason per refused address; SkippedOverride/Skipped in core/selfupdate and core/market; self upgrade and lanes market [adopt] print one warning per skipped variable on stderr, also with --json."
outcome-why: A refused override was dropped silently and jaira used GitHub instead.
outcome-resolves: "Each skipped variable is named with its reason before the first request; no part of the address is quoted. Checked: error paths (request fails after the warning), unusual input (blank, unparsable, disguised hosts), permissions (env only); no shared state."
review-summary: none
review-gaps: "No send-back. Left: internal/cli/override_warning_test.go:32 holds its own lane text, marketGizmo in internal/cli/market_test.go:14 would do (test only). TestSkippedOverrideSaysWhy repeats the addresses of the older refusal test on purpose: that one had to stay unchanged. warnSkippedMarket has two callers; market.Skipped keeps the variable name in core/market like Overridden. No dead code."
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# A refused release or market address is dropped without a word

## Definition of Done

- [x] A command that skips a set address prints which variable it skipped and why; a test covers it
  proof: TestSelfUpgradeNamesASkippedOverride, TestLanesMarketNamesASkippedOverride
- [x] Every kind of refused address has its reason tested: does not parse, no host, plain http to a remote host, http with a user name, another scheme; an empty or blank variable prints nothing
  proof: TestSkippedOverrideSaysWhy
- [x] The message never holds any part of the address; tested with a password in it, also in an address that does not parse
  proof: TestSkippedOverrideSaysWhy, wantNamedOnce in internal/cli/override_warning_test.go
- [x] The line shows once per command, on stderr, for each skipped variable; with --json stdout is still one JSON object; tested for self upgrade, self upgrade --check, lanes market and lanes market adopt
  proof: TestSelfUpgradeNamesASkippedOverride, TestLanesMarketNamesASkippedOverride
- [x] next, resume, claim, move, the board and the hourly background check print nothing new
  proof: TestOtherCommandsStayQuietAboutASkippedOverride (next, resume); only self.go and market.go call Skipped; hourly check child has stderr on the null device (core/selfupdate/cache.go)

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/selfupdate/selfupdate.go: split OverrideOf into func readOverride(name string) (value, reason string); OverrideOf returns the value. Blank or only spaces: both empty. The reasons are fixed texts and never quote the value or a parser error: 'it is not a valid address'; 'it names no host, write it as https://host/path'; 'plain http may not carry a user name'; 'plain http is only allowed for localhost, 127.0.0.1 and ::1, use https'; 'only https is allowed'
- [x] selfupdate.go: func SkippedOverride(name string) string returns '' or '<name> is set but not used: <reason>; jaira asks GitHub instead'. func Skipped() []string for JAIRA_RELEASE_API and JAIRA_RELEASE_DOWNLOADS, sharing the name list with Overridden. core/market/market.go: func Skipped() string for JAIRA_MARKET_API
- [x] internal/cli/self.go: print each selfupdate.Skipped() line as 'warning: ...' to cmd.ErrOrStderr() directly before client := selfupdate.New(), so it also shows when the request to GitHub then fails. With --json too: stdout stays one JSON object
- [x] internal/cli/market.go: the same line from market.Skipped() on cmd.ErrOrStderr() before the first request, in lanes market and in lanes market adopt, with and without --json. No new JSON key
- [x] core/selfupdate/override_test.go: TestSkippedOverrideSaysWhy, a table over every address in TestReleaseHostOverrideRefusesCleartextAndOddSchemes with the reason expected, blank gives nothing, a used override gives nothing. core/market/market_test.go: TestMarketSkippedOverrideIsNamed
- [x] New file internal/cli/override_warning_test.go: TestSelfUpgradeNamesASkippedOverride (--check, --check --json, --version, a real upgrade) and TestLanesMarketNamesASkippedOverride (market, adopt, --json). Must not reach the network: put a RoundTripper that answers from memory into http.DefaultTransport and restore it with t.Cleanup; the clients have no Transport of their own, so they use it
- [x] docs/COMMANDS.md, rows 'jaira self upgrade' and 'jaira lanes market': one half sentence each, a set address that is not used is named on stderr
- [x] core/release/notes/635M0M.md, in the same commit: '- Read the warning on stderr when you set JAIRA_RELEASE_API, JAIRA_RELEASE_DOWNLOADS or JAIRA_MARKET_API: jaira self upgrade and jaira lanes market now say when they do not use the address, and why.'
- [x] gofmt, go vet, go test ./core/selfupdate ./core/market ./internal/cli in the container

## Progress
- **2026-12-22 14:42 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead), reached with orca orchestration send
- **2026-12-22 14:48 · Kinan** — teamlead 2026-12-22: scope frozen. No change in internal/tui (a test there broken by a shared function may be adapted); a ticket that needs one stops with a question to the teamlead. Defects older than this branch: file only data loss or a security fault. Any other: one line in the review notes.
- **2026-12-22 14:49 · Kinan** — Every caller of OverrideOf: apiBase, downloadBase and Overridden in core/selfupdate; apiBase and Overridden in core/market. Commands behind them: self upgrade and lanes market [adopt]. next, resume, claim, move, the terminal board and jaira web only read the cached answer (PollCache) and never the address.
The hourly check runs 'self upgrade --check --json' as a child with stderr on the null device (SpawnRefresh in cache.go), so it stays quiet without a special case.
Why stderr also with --json: the existing 'overridden by' warnings of self upgrade are on stderr, but are left out with --json. A script that set a mirror and gets GitHub is exactly who has to hear it, and stderr does not disturb the JSON.
Why before the request: on a machine without GitHub access the command fails, and the skipped address is the reason.
Why the value is not shown: the variable name is enough to find it, and an address that does not parse cannot be cleaned (see the note on BGP5QW).
- **2026-12-22 15:07 · Kinan** — critique at 5963c6c7: no finding. One rule (trusted) decides both use and refusal, the reasons are fixed texts, only self.go and market.go print them.
- **2026-12-22 15:10 · Kinan** — dispatcher: waits in testing on purpose. The BGP5QW fix changes the market client these tests use, so testing and the hunt run once, for the whole branch, after all six tickets are built.
- **2026-12-22 15:30 · Kinan** — dispatcher: back to in-progress, TestRepositoryIsClean in internal/wintrap is red: internal/cli/override_warning_test.go:41 joins a path with a literal '/'. Use filepath.Join. Check the rest of that file (NWV399 added to it) the same way.
- **2026-12-22 15:30 · Kinan** — dispatcher: correction, override_warning_test.go:41 is a URL path (r.URL.Path), not a file path. filepath.Join would be wrong on Windows; the scan's exemption '//wintrap:ok <reason>' or package path is the fix.
