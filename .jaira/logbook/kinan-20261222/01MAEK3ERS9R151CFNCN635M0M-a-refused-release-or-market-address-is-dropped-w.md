---
id: 01MAEK3ERS9R151CFNCN635M0M
title: A refused release or market address is dropped without a word
status: done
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
commits:
  - 02705e53b681e1bc374aa7f70ec2609ecf3f511e
  - 598bdd4023cc1a274da67ae21b96be9d98ecbc59
  - 3a5d58368a3c09b0d2190d054c5ed92f45fa4fab
created-at: 2026-12-22T10:00:11Z
updated-at: 2026-12-22T16:35:53Z
updated-by: Kinan
claimed-by: DZQ75T-3956733
claimed-at: 2026-12-22T15:52:43Z
outcome-what: "readOverride gives a fixed reason per refused address; SkippedOverride/Skipped in core/selfupdate and core/market; self upgrade and lanes market [adopt] print one warning per skipped variable on stderr, also with --json."
outcome-why: A refused override was dropped silently and jaira used GitHub instead.
outcome-resolves: "Each skipped variable is named with its reason before the first request; no part of the address is quoted. Checked: error paths (request fails after the warning), unusual input (blank, unparsable, disguised hosts), permissions (env only); no shared state."
review-summary: "When JAIRA_RELEASE_API, JAIRA_RELEASE_DOWNLOADS or JAIRA_MARKET_API is set but refused, jaira self upgrade and jaira lanes market (adopt too) print one warning line per variable on stderr before the first request: the variable name, the reason, and that jaira asks GitHub instead. The reasons are fixed sentences, so no part of the address can appear in them. The same function decides whether an address is used and why it is not, so the two cannot disagree. Other commands do not call it."
review-gaps: |-
  note: elsewhere: core/selfupdate/selfupdate.go:220 and :279 append the path behind a query in JAIRA_RELEASE_API or JAIRA_RELEASE_DOWNLOADS, so https://host/api?token=x asks the wrong address and only the failed request shows it; there before this branch
  note: elsewhere: internal/cli/self.go: jaira self upgrade --json replaces the binary from an overridden host without naming it (the warning is printed only in the text output and with --check without --json); there before this branch
round: 2
back-from: testing
back-by: lane
back-count: 1
test-verdict: "pass: gates at 70c52da2: gofmt and vet clean, go test -race -p 2 ./... RC=0, npm test 477/477, check-ticket-commits red only on 6e724f62 (known); DoD 1-5 verified, named tests run; each refused-address kind warns once on stderr with its reason in self upgrade --check --json and lanes market --json, blank/empty silent, no part of the address shown; writes nothing"
hunt-verdict: "pass: bughunt done at b2cd356e, 0 findings of this change since 70c52da2"
review-verdict: "accept: all five criteria hold in the code and the named tests pass at 70c52da2; no defect found in this change"
review-round: 2
review-check: "1. With this branch's build run: JAIRA_MARKET_API='http://us3r:s3cr@example.com/lanes' jaira lanes market  2. The first line on stderr reads: warning: JAIRA_MARKET_API is set but not used: plain http is only allowed for localhost, 127.0.0.1 and ::1, use https; jaira asks GitHub instead  3. Neither us3r, s3cr nor example.com appears, and the normal lane list follows (needs the network).  4. Run the same with jaira next in a board: no such warning."
review-verdict-gaps: |-
  note: elsewhere: core/selfupdate/selfupdate.go:220 and :279 append the path behind a query in JAIRA_RELEASE_API or JAIRA_RELEASE_DOWNLOADS, so https://host/api?token=x asks the wrong address and only the failed request shows it; there before this branch
  note: elsewhere: internal/cli/self.go: jaira self upgrade --json replaces the binary from an overridden host without naming it (the warning is printed only in the text output and with --check without --json); there before this branch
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
- **2026-12-22 15:32 · Kinan** — critique at 598bdd40 (test only): no finding. path.Base on the request path is right for a URL and needs no exemption mark; it matches the same requests as before. Run with golang:1.27 on a copy of 56b8a2f7: internal/wintrap green, the override and stay-quiet tests of internal/cli green, vet and gofmt clean.
- **2026-12-22 15:43 · Kinan** — bughunt: pre-existing: core/selfupdate/selfupdate.go (Latest: apiBase()+"/releases/latest", DownloadURL: downloadBase()+"/"+tag) - class: an override carrying a query or fragment is accepted as usable, then the path is appended after it, so the wrong address is asked and nothing says why; the warning hides the query; example: JAIRA_RELEASE_API=https://host/api?token=x asks /api?token=x/releases/latest; core/market/market.go apiBase handles this with url.Parse; read
- **2026-12-22 15:43 · Kinan** — hunt report: 1 finding (0 change), note on 635M0M | modules read whole: the source files of this ticket's commits, plus core/selfupdate/cache.go; read as a diff: none (first hunt); test files of the list only run, not read | not checked: a real GitHub request, the query override against a server (read only)
- **2026-12-22 15:44 · Kinan** — bughunt: done at 70c52da2 - 1 finding (0 change, 1 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/635M0M.md core/selfupdate/override_test.go core/selfupdate/selfupdate.go docs/COMMANDS.md internal/cli/market.go internal/cli/override_warning_test.go internal/cli/self.go
- **2026-12-22 15:53 · Kinan** — review: done at 70c52da2
- **2026-12-22 16:16 · Kinan** — hunt report: 0 findings | read as diff since 70c52da2: core/market; read whole: none | only ran a scratch fuzz and AddItem repro in core/ticket; no suite, no -race
- **2026-12-22 16:16 · Kinan** — bughunt: done at 0794b3cd - 0 findings, 2 modules, follow-up hunt since 70c52da2; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/635M0M.md core/selfupdate/override_test.go core/selfupdate/selfupdate.go docs/COMMANDS.md internal/cli/market.go internal/cli/override_warning_test.go internal/cli/self.go
- **2026-12-22 16:26 · Kinan** — hunt report: 0 findings | seam diff 0794b3cd..b2cd356e only: core/edit set.go and checklist.go (setReady against this branch's core/ticket and core/gate), core/edit/tags.go, core/milestone/write.go, core/web web.go and config.go, internal/cli web_write.go, web_config.go, web_config_test.go; no module read whole; merge had no conflicts, merged code adds no new call into core/lane, core/market or core/selfupdate; go vet clean, focused tests of ticket, lane, market, selfupdate, edit, gate, milestone, web and internal/cli TestWeb* pass; scratch probe of 15 odd bodies through edit.SetBody: answered, stored and re-read ready agree | not checked: the umbrella's own code (hunted on its branch), web UI and e2e, full suite, -race
- **2026-12-22 16:26 · Kinan** — bughunt: done at b2cd356e - 0 findings, 0 modules read whole, follow-up hunt of the merge seam since 0794b3cd; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/635M0M.md core/selfupdate/override_test.go core/selfupdate/selfupdate.go docs/COMMANDS.md internal/cli/market.go internal/cli/override_warning_test.go internal/cli/self.go
- **2026-12-22 16:33 · Kinan** — report: a set release or market address that is not used is named on stderr with the reason | lane signoff, dispatcher context 269k of 1000k, cache warm 60 min after its last answer | head b2cd356e, contains feat/web-board 1b018ff3: race suite, vet, npm test 478, browser tests 137/137 in Chromium and Firefox green; ticket-commit check red on 6e724f62 only; last ticket state left uncommitted in the worktree | open: nothing for a person
- **2026-12-22 16:35 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
