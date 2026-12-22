---
id: 01MACS596QTPXG0PV45817AV52
title: jaira web leaves a zombie child after each hourly update check
status: critique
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
commits: []
created-at: 2026-12-21T17:07:34Z
updated-at: 2026-12-22T07:59:12Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-407000
claimed-at: 2026-12-22T07:52:47Z
outcome-what: SpawnRefresh reaps its refresh child in a goroutine; doc comment says who reaps it; regression test and release note added
outcome-why: jaira web (and the TUI) left one defunct child per hourly update check
outcome-resolves: "DoD 1: TestSpawnRefreshReapsItsChild fails with a Z child before the fix and passes after. DoD 2: same test proves SpawnRefresh returns without waiting; doc comment names goroutine or init. Checked: concurrency (only new goroutine calls Wait on its own cmd), error paths (Start error returned as before, Wait error dropped on purpose: best effort), input and permissions not applicable"
---

# jaira web leaves a zombie child after each hourly update check

## Definition of Done

- [x] SpawnRefresh reaps its child (Wait in a goroutine or equivalent); a test or a check with ps shows no zombie after a refresh in a long-running process
  proof: core/selfupdate/reap_test.go TestSpawnRefreshReapsItsChild; red before fix (docker golang:1.27): 'reap_test.go:78: children of parent 102 left unreaped (ppid stat): 102 Z --- FAIL'; green after: -race -count=20 ok 42.567s; fix core/selfupdate/cache.go:158 go cmd.Wait()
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
