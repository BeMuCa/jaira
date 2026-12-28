---
id: 01MAEDKRY1EJQHXWAMNEQ2GSG3
title: Update check never refreshes after a cache timestamp from the future
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: A cache timestamp in the future does not stop the release check.
context: |-
  update-check.json written while the clock was ahead counts as fresh until that date, so no release check runs.
  Cause: Stale in core/selfupdate/cache.go tests only time.Since(checked_at) > MaxAge, which is negative here.
  Found by the bug hunt of 17AV52 (read, not run); older than that branch.
definition-of-done: Stale reports a checked_at more than MaxAge in the future as stale; a test covers it
tags:
  - release
blocked-by: []
related: []
follows: 01MACS596QTPXG0PV45817AV52
commits:
  - ab54c23f9cb81704179117dba6acc320753746cf
  - 65265fbc9cd5a733804490df3fd0a66e91729dd8
  - fd20f159e9ed53bc9db4a16435c07f3dd514da66
  - 8d110e524cd6f71372b79c874c2db40b76d49bbe
  - 01e4b02111e801a370a66ed2edcadbec61937817
created-at: 2026-12-22T08:24:15Z
updated-at: 2026-12-22T14:26:27Z
updated-by: Kinan
claimed-by: DZQ75T-1165988
claimed-at: 2026-12-22T10:08:12Z
outcome-what: Stale compares the absolute age with MaxAge.
outcome-why: "A checked_at written while the clock was ahead counted as fresh until that date, so no release check ran."
outcome-resolves: A stamp more than an hour ahead is stale and replaced; go vet and go test -race ./... pass (42 packages).
review-summary: "The release check counts its last run as outdated when that time is more than one hour in the past or, new, more than one hour in the future. A stamp written while the computer clock was ahead no longer stops the check until that date comes. Up to one hour ahead still counts as fresh. The test of the dev build line now uses an old stamp and proves that a dev build does not ask for a release."
review-gaps: "none"
test-verdict: "pass: 65265fbc, clean clone: go vet ok, go test -race 42 packages ok, npm test 477/477, npm run build leaves dist unchanged, e2e 118/118 Chromium and Firefox. DoD 1 verified (TestStaleAtThresholds, TestPollCacheReplacesAFutureTimestamp). Release build: stamp 48 h ahead or 2 h old replaced, 30 min ahead kept; two runs at once leave one valid file and no temp file; unwritable home exits 0 and writes nothing."
hunt-verdict: "pass: bughunt done at ebb050a7, 0 change open, 0 pre-existing"
review-verdict: "accept: definition of done 1 holds; Duration.Abs also covers extreme dates; the only caller is PollCache"
review-round: 1
review-verdict-gaps: none
review-check: |-
  There is no short way to do this by hand: a build from a branch is a dev build, and a dev build never asks for a release. The tests cover it. In a checkout of this branch run:
  docker run --rm -u $(id -u):$(id -g) -v "$PWD":"$PWD" -v ~/.cache/jaira-go:/c -e HOME=/tmp -e GOCACHE=/c/build -e GOMODCACHE=/c/mod -e GOFLAGS=-buildvcs=false -w "$PWD" golang:1.27 go test ./core/selfupdate -run 'TestStaleAtThresholds|TestPollCacheReplacesAFutureTimestamp' -v
  You should see PASS for "61 minutes ahead is stale", "59 minutes ahead is not stale" and TestPollCacheReplacesAFutureTimestamp.
---

# Update check never refreshes after a cache timestamp from the future

## Definition of Done

- [x] Stale reports a checked_at more than MaxAge in the future as stale; a test covers it
  proof: core/selfupdate/cache_test.go: TestStaleAtThresholds '61 minutes ahead is stale', TestPollCacheReplacesAFutureTimestamp

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/selfupdate/cache_test.go: extend the table of TestStaleAtThresholds with "61 minutes ahead is stale" (age -61m, want true) and "59 minutes ahead is not stale" (age -59m, want false). Run it: the first new row fails.
- [x] core/selfupdate/cache.go, Stale: return time.Since(c.CheckedAt).Abs() > MaxAge. Extend its comment: more than MaxAge old, or more than MaxAge ahead of this clock. Nothing else changes: up to an hour ahead stays fresh, so a small clock difference causes no extra check. Duration.Abs saturates, so year 9999 is stale too.
- [x] cache_test.go: add TestPollCacheReplacesAFutureTimestamp: Write a Check 48h ahead with Latest "1.3.0"; PollCache returns "1.3.0", true; Read then gives a CheckedAt that is not Stale and at most a minute from now. SpawnRefresh does nothing in a test binary, so no network is used.
- [x] internal/tui/devbuild_test.go, TestVersionLineNamesADevBuildWithoutAnUpgradeClaim: it dates its cache 100 years ahead to keep it fresh, which is no longer true. Write time.Now().UTC() instead and shorten the comment to "A fresh cache that holds a published release, which must not leak into a dev build's line."
- [x] Write core/release/notes/Q2GSG3.md, one line: - If jaira never told you about a newer release after your computer clock had been wrong, just run it again: a check dated in the future no longer counts as done.
- [x] Run go vet and go test ./core/selfupdate ./internal/tui ./internal/cli; commit code, tests, note and ticket file as fix(Q2GSG3).

## Progress
- **2026-12-22 10:23 · Kinan** — Planned as one line, Duration.Abs. The change was tried in a throwaway clone: core/selfupdate and the version line tests of internal/tui pass. One place relied on the old behaviour: internal/tui/devbuild_test.go dates its cache 100 years ahead. Edges: a zero checked_at is still stale; an unparseable date is no cache at all; several processes at once behave as before, the first one rewrites the stamp. PollCache is the only caller of Stale outside tests.
- **2026-12-22 10:26 · Kinan** — Teamlead, 2026-12-22: changing internal/tui/devbuild_test.go is fine; keep what the test proves, that a dev build does not ask for a release.
- **2026-12-22 12:35 · Kinan** — devbuild_test.go now dates its cache in 2000 and asserts the stamp is unchanged after versionLine: PollCache restamps a stale file before it asks, so an unchanged stamp proves a dev build did not ask. Seen failing with PollCache put into the dev branch.
- **2026-12-22 12:39 · Kinan** — critique at ab54c23f, whole diff read, no finding. PollCache is the only caller of Stale. devbuild_test.go still proves its point: PollCache restamps a stale file before it asks, so an unchanged stamp from 2000 means a dev build did not ask.
- **2026-12-22 13:01 · Kinan** — hunt report: 0 findings | read whole: core/selfupdate/cache.go | not checked: test files, e2e, spec doc and release notes not read; no browser run, UI timing findings are by reading
- **2026-12-22 13:01 · Kinan** — bughunt: done at 65265fbc - 0 findings, first hunt; concurrency, error paths, input, permissions checked; files: core/selfupdate/cache.go
- **2026-12-22 13:21 · Kinan** — bughunt: done at 14c52ae4 - 0 findings, follow-up hunt: no change of this ticket's own since 65265fbc, nothing read; files: core/selfupdate/cache.go
- **2026-12-22 13:52 · Kinan** — bughunt: done at ebb050a7 - 0 findings, follow-up hunt: no change of this ticket's own since 14c52ae4, nothing read; files: core/selfupdate/cache.go
- **2026-12-22 14:00 · Kinan** — review: done at ebb050a7
- **2026-12-22 14:18 · Kinan** — report: a cache stamp more than MaxAge ahead counts as stale; head ebb050a7 on umbrella a61456ca | signoff, context 271k of 1000k, cache warm 60 min after the last answer | nothing
- **2026-12-22 14:26 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
