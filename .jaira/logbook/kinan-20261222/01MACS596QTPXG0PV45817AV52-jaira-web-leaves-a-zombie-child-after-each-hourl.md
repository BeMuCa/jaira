---
id: 01MACS596QTPXG0PV45817AV52
title: jaira web leaves a zombie child after each hourly update check
status: done
ready: true
creator: Kinan
goal: "The update check child process is reaped, so a long-running jaira web collects no zombies"
context: |-
  core/selfupdate/cache.go:155 SpawnRefresh calls cmd.Start without Wait.
  jaira web (internal/cli/web.go:171) runs for hours, and since JJMYP0 it starts that refresh hourly. Each one leaves a zombie child until the server exits.
  The TUI had the same leak before JJMYP0; it is short-lived, so nobody noticed.
  Found by the review of JJMYP0 on 2026-12-21 (note: elsewhere).
definition-of-done: SpawnRefresh reaps its child (Wait in a goroutine or equivalent); a test or a check with ps shows no zombie after a refresh in a long-running process
tags:
  - release
blocked-by: []
related: []
follows: 01MA7ACSBQY1NWC65C1FJJMYP0
commits:
  - 2aea8c7c8a31b92a07550ae4a1006d3e8422ba0f
  - 0c75e5a01c0fab83f0b5071104c2bb2d151cd5be
  - 3f4b63a99824865fb055048a16e53ffe71ec81ca
created-at: 2026-12-21T17:07:34Z
updated-at: 2026-12-22T14:24:34Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-1592902
claimed-at: 2026-12-22T08:37:52Z
outcome-what: "SpawnRefresh reaps its refresh child in a goroutine; doc comment says who reaps it; regression test (ps with one -o per column, so BSD ps prints both) and release note added"
outcome-why: jaira web (and the TUI) left one defunct child per hourly update check
outcome-resolves: "DoD 1: TestSpawnRefreshReapsItsChild fails with a Z child without the Wait and passes with it. DoD 2: same test proves SpawnRefresh returns without waiting; doc comment names goroutine or init. Not run on macOS. Checked: concurrency (only the new goroutine calls Wait on its own cmd), error paths (Start error returned as before, Wait error dropped on purpose), input and permissions not applicable"
review-summary: "jaira web and the terminal board start a small child process to check for updates and never collected it, so each check left a dead (defunct) process in the list while the board kept running. Now a background goroutine waits for that child and the system removes it. The caller still returns at once, and a command that ends before its child leaves the child to init, as before. A test runs a copy of the program as a long-lived parent and asks ps that no child is left."
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "note: limit: the ps check has not been run on a Mac here; CI runs it on macos-latest"
test-verdict: "pass: at 84beab9c gates green; DoD 1-2 checked; versioned jaira web with stale cache: 10 parallel release requests spawn one refresh child, after it ends (with a failed fetch) ps lists no child and no Z, two rounds; control build without 'go cmd.Wait()' leaves one Z per round; network not needed"
hunt-verdict: "pass: bughunt done at 84beab9c, 0 change, 2 pre-existing filed as 2X6DMR and Q2GSG3"
review-verdict: "accept: both criteria hold, test passes with -race; no defects found in the change"
review-round: 2
review-check: |-
  There is no quick path by hand: a build without a version number never checks, and the check runs once an hour.
  1. docker run --rm -v "$PWD":/w -w /w golang:1.27 go test -count=1 -v -run TestSpawnRefreshReapsItsChild ./core/selfupdate . Last lines: PASS and ok.
  2. After the release: restart jaira web, leave it running for over an hour, then ps -A -o ppid=,stat=,comm= | grep Z . No line with jaira appears.
review-verdict-gaps: "note: limit: the ps check has not been run on a Mac here; CI runs it on macos-latest"
---

# jaira web leaves a zombie child after each hourly update check

## Definition of Done

- [x] SpawnRefresh reaps its child (Wait in a goroutine or equivalent); a test or a check with ps shows no zombie after a refresh in a long-running process
  proof: core/selfupdate/reap_test.go TestSpawnRefreshReapsItsChild (ps -o ppid= -o stat=); with 'go cmd.Wait()' removed (docker golang:1.27): 'children of parent 96 left unreaped (ppid stat): 96 Z' FAIL; restored: -race -count=20 ok 42.909s; fix core/selfupdate/cache.go:158
- [x] SpawnRefresh still returns without waiting for its child, and its doc comment in core/selfupdate/cache.go says who reaps it (a goroutine while the parent lives, init after it exits)
  proof: same test: the child only finishes after SpawnRefresh returned; with cmd.Run instead of Start it fails 'child never ran'; doc comment core/selfupdate/cache.go:122 says goroutine reaps, else init

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Failing test first, core/selfupdate/reap_test.go TestSpawnRefreshReapsItsChild (skip on Windows: no zombies there), no seam in product code: copy os.Executable() to t.TempDir()/jaira (mode 0755) so isTestBinary is false, start the copy as the long-running parent with JAIRA_TEST_SPAWN_REFRESH=1, its own JAIRA_HOME and a stdin pipe
- [x] Two early branches in TestMain (core/selfupdate/main_test.go), before testhome.Run and in this order: os.Args[1]=="self" writes a marker file child-ran into JAIRA_HOME and exits 0 (the refresh child, no network); JAIRA_TEST_SPAWN_REFRESH=1 calls SpawnRefresh, exits 1 on an error, else blocks reading stdin until the test closes it
- [x] Assertion in the test process: poll up to 10s until the marker exists AND "ps -A -o ppid=,stat=" lists no child of the parent pid; on timeout fail with the ps lines or with "child never ran". Close stdin and Wait for the parent in cleanup. Run it before the fix and record that it fails with a Z line
- [x] Fix core/selfupdate/cache.go SpawnRefresh: return the error of cmd.Start, then "go cmd.Wait()" and return nil, as core/web/browser.go OpenBrowser does
- [x] Rewrite the "There is no Wait() - that is the whole point" paragraph of the SpawnRefresh doc comment: the caller never waits; a goroutine reaps the child while the parent lives (jaira web, the TUI); a parent that exits first leaves it to init. Keep the setsid and stdio reasoning
- [x] Release note core/release/notes/17AV52.md, one line: "- Restart a running `jaira web` after upgrading: it no longer leaves a defunct `jaira` process behind after each hourly update check."
- [x] Run in docker golang:1.27: the new test with -race -count=20, then go vet and go test for ./core/selfupdate ./core/web ./internal/cli ./internal/tui; cross-compile the tests for windows and darwin with go test -c

## Progress
- **2026-12-22 07:25 · Kinan** — parent session: orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead); branch feat/tq4yrm carries TQ4YRM, G3FG8F, 17AV52 in this order, base origin/feat/web-board 9c6cc3f4
- **2026-12-22 07:26 · Kinan** — Checked by the dispatcher: core/refsync SpawnFetch has the same cmd.Start without Wait (core/bgrun/bgrun.go:141), but its only caller is afterCommand (internal/cli/root.go:126), which runs once when a command ends. jaira web fetches in its own process (hub FetchEvery), so no zombie collects there. No follow-up ticket needed for it.
- **2026-12-22 07:52 · Kinan** — pre-process: the fault class is "a long-lived process starts a child and never waits". Checked every cmd.Start in product code: notify.go, hook.go and browser.go do Wait; bgrun.go:141 does not, but SpawnFetch and snapshot SpawnRun are reached only through afterCommand (internal/cli/root.go:126), once at process end. The earlier note is right, no follow-up.
- **2026-12-22 07:52 · Kinan** — pre-process: why the test copies its own binary. SpawnRefresh is a no-op when the executable is named *.test, and os.Executable resolves symlinks on Linux, so a copy under another name is what really spawns without a product seam. ps runs in the test process, not in the parent, or ps itself would be counted as its child. Do not probe with wait4: it would race with the goroutine and reap the zombie itself. Edges: a failed Start returns its error as before; parallel callers are held back by the cache touch in PollCache; permissions, encoding and paths do not apply. A manual check against jaira web needs a build with a version: core/web/release.go never polls when release.Current is "dev".
- **2026-12-22 07:59 · Kinan** — Deviation from plan step 2: the refresh child in TestMain waits for a spawn-returned marker before writing child-ran, so the test also proves SpawnRefresh does not wait (mutation with cmd.Run fails it). Not checked: manual run against a versioned jaira web (release.Current 'dev' never polls).
- **2026-12-22 08:04 · Kinan** — critique: one finding, in the test only. core/selfupdate/reap_test.go:63 calls ps with '-o ppid=,stat='. By POSIX the text after the first '=' is the header up to the end of the argument, so BSD ps on macOS prints only the ppid column; no line has two fields, children stays empty and the test passes with a zombie present. CI runs it on macos-latest (.github/workflows/ci.yaml:152). Use two options: "-o", "ppid=", "-o", "stat=".
Read from the POSIX rule, not run on a Mac. The fix itself is right: 'go cmd.Wait()' is what core/web/browser.go:23 does, and the comment names who reaps.
- **2026-12-22 08:18 · Kinan** — critique round 2: none. ps now gets one -o per column (core/selfupdate/reap_test.go:63), so BSD ps should print both columns; read from the POSIX rule, not run on a Mac. The goroutine Wait matches core/web/browser.go:23.
- **2026-12-22 08:22 · Kinan** — bughunt: pre-existing: core/selfupdate/selfupdate.go:86 - class: the loopback check on a plain-http release override parses the URL by hand and reads userinfo as the host; example: JAIRA_RELEASE_API or JAIRA_RELEASE_DOWNLOADS = http://localhost:80@evil.example.com/dl is accepted, the request goes in cleartext to evil.example.com, and 'jaira self upgrade' would install what it serves; blame: 7ed68234 (before the ticket); ran: scratch test OverrideOf + url.Parse, accepted, host=evil.example.com
- **2026-12-22 08:22 · Kinan** — bughunt: pre-existing: core/selfupdate/cache.go:96 - class: a timestamp from the future is trusted as fresh; example: update-check.json written while the clock was a year ahead is never stale until that date, so no release check runs (time.Since is negative); blame: older than the ticket; read.
- **2026-12-22 08:22 · Kinan** — hunt report: 2 findings (0 change, 2 pre-existing), notes on 17AV52 | read whole: core/selfupdate (cache.go, selfupdate.go, install.go, replace.go, replace_windows.go, main_test.go, reap_test.go), release note; other exec Start sites checked for unreaped children (hook, notify, browser reap; bgrun runs only as a process is ending) | not checked: Windows and macOS behaviour (Linux only; TestSpawnRefreshReapsItsChild passes).
- **2026-12-22 08:22 · Kinan** — bughunt: done at 84beab9c - 2 findings (0 change, 2 pre-existing) in 4 files, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/17AV52.md core/selfupdate/cache.go core/selfupdate/main_test.go core/selfupdate/reap_test.go
- **2026-12-22 08:31 · Kinan** — testing: note: hunter's two pre-existing findings are another subject, filed as 2X6DMR (release override loopback bypass, security) and Q2GSG3 (future cache timestamp). Manual check done here with a build stamped main.version=0.0.1; no network needed: a local hanging proxy kept the refresh child alive.
- **2026-12-22 08:38 · Kinan** — review: done at 84beab9c
- **2026-12-22 10:06 · Kinan** — report: SpawnRefresh reaps its child, a running jaira web leaves no zombie | signoff, context unknown | open: follow-ups 2X6DMR (security, older), Q2GSG3; ps check not run on a Mac, CI does; merge is the teamlead's
- **2026-12-22 14:24 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
