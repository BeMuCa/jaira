---
id: 01MAT8CKTKZT0218GEJ3EP2NSC
title: "Ein abgebrochener Test laesst kein 'server.sh watch' zurueck, das tagelang weiterlaeuft"
status: critique
ready: true
creator: Sascha
goal: "Nach einem Testlauf, auch nach einem abgebrochenen, laeuft nichts von ihm weiter."
context: |-
  Auf dem Server lief 54 Stunden ein 'server.sh watch' aus TestServerWatchSaysWhatNeedsSomebody/claude_ended weiter (core/role/server_test.go:942), gestartet am 24.12.2026.
  Es hat 94 Minuten Rechenzeit verbraucht und rief pausenlos person-lane.sh auf, weil der Test JAIRA_WATCH_EVERY=0 setzt: ohne Pause zwischen zwei Blicken.
  Sein Elternprozess war weg; der Testlauf wurde wohl abgebrochen oder lief in sein Zeitlimit, und das Skript merkt das nicht.
  Am 26.12.2026 von Hand beendet. Nicht geprueft: ob andere Tests in core/role genauso Skripte mit Schleife zuruecklassen koennen.
definition-of-done: "Endet der Testprozess auf irgendeine Art (fertig, Zeitlimit, SIGKILL), endet auch jedes watch, das er gestartet hat; Test"
tags:
  - ci
blocked-by: []
related: []
commits: []
created-at: 2026-12-26T22:43:50Z
updated-at: 2026-12-27T03:38:47Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-2686411
claimed-at: 2026-12-27T03:08:05Z
executed-by: opus-5-6 medium
outcome-what: Test scripts that loop run in a process group led by a guard that kills it once the test process is gone; server.sh watch pauses at least 1 second
outcome-why: A killed test left a watch running for 54 hours without a pause
outcome-resolves: "However a test run ends, no looping script of it goes on"
review-summary: "none"
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: "removed nothing; kept the group kill in busy_test.go start() beside leash's own: it has to come before cmd.Wait, cleanups run last in first out"
test-verdict: "pass: build, vet and the affected tests green (core/role Server|Busy|WorkerLimit|shipped, wintrap, release, shipped; queue_test TestQueueStopped*); DoD 1-3 verified in the tree. Seen: real test binary with a running watch killed with SIGKILL, and one ended by -test.timeout 25s: 3 s later no watch and no guard left. Without the guard both new subtests fail. EVERY=0 and 00 sleep 1 s. No two-writers case: the change writes nothing. Whole suite: not run yet (tests: affected)"
hunt-verdict: "fail: the helper process of TestServerWatchEndsWithItsTest is on no leash, so its watch outlives a killed outer test by up to 3 minutes"
---

# Ein abgebrochener Test laesst kein 'server.sh watch' zurueck, das tagelang weiterlaeuft

## Definition of Done

- [x] Endet der Testprozess auf irgendeine Art (fertig, Zeitlimit, SIGKILL), endet auch jedes watch, das er gestartet hat; Test
  proof: TestServerWatchEndsWithItsTest (SIGKILL, SIGQUIT = go test's time limit); leash() in core/role/busy_test.go; fails without it
- [x] Die uebrigen Tests, die ein Skript mit Schleife starten, sind geprueft und tun dasselbe
  proof: busy_test.go start() uses leash (its 'read </dev/zero' had no end); queue_test.go TestQueueStoppedRunMayCleanUp: loops end with the test process; workerlimit_test.go: run-lane.sh at most 1 min. The rest has a bound of 2 min or less
- [x] watch macht auch bei JAIRA_WATCH_EVERY=0 keine Schleife ohne Pause
  proof: server.sh cmd_watch, 'never a loop without a pause'; TestServerWatchAlwaysPauses

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] guard helper for core/role tests; watchUntil and busy_test's start use it
- [x] test: SIGKILL and SIGQUIT of a test process end its watch
- [x] server.sh: a pause of at least 1 s, test for 0 and 00, release note
- [x] check every other test that starts a looping script (queue_test, workerlimit_test, reap, spawn) and bound those without an end

## Progress
- **2026-12-27 03:08 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 03:10 · Sascha** — decisions: (1) a guard process leads the process group of a looping script and reads a pipe only the test holds; the pipe closes however the test ends, then the guard kills the group. Not Pdeathsig (Linux only, misses grandchildren), not a parent check inside server.sh (would change what a person's background watch does). (2) JAIRA_WATCH_EVERY=0 counts as 1 second instead of being refused, so an existing call keeps working. Edges: SIGKILL, SIGQUIT (what go test sends on its time limit), normal end; watch parked in a long sleep; 0, 00. Windows: server_test.go and busy_test.go do not build there.
- **2026-12-27 03:19 · Sascha** — checked for loops: reap_scratch, reap (perl holder, sleep 120), spawn gates (seq 2400 x 0.05 s), queue helper beat/hold (1200 x 50 ms) all end by themselves within 2 minutes after a killed test; left as they are. Endless were: watch, busy_test's read </dev/zero, the while-loops in queue_test.go. No cockpit test starts a looping script.
- **2026-12-27 03:19 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 03:20 · Sascha** — critique: core/role/server_test.go TestServerWatchEndsWithItsTest: the cleanup kills the watch pid also after it is gone, when the number may belong to somebody else; kill it only where the test finds it still alive, and end the helper process by a cleanup
- **2026-12-27 03:20 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 03:20 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 03:21 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 03:21 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 03:21 · Sascha** — waiting: bug hunt (subagent) since 03:21
- **2026-12-27 03:34 · Sascha** — bughunt: change: blocker: core/role/server_test.go:784 - class: a process that starts a watch and is itself on no leash; example: TestServerWatchEndsWithItsTest starts TestServerWatchHelper with a plain exec.Command, so when the outer test process is killed the helper lives on and holds the guard's pipe open: its watch goes on until the helper's own watchLimit of 3 minutes, here with a sleep that does not pause. Blocker because an ended test run leaves a watch behind, which the definition of done rules out; it is bounded at 3 minutes, not endless. ran: role.test -test.run '^TestServerWatchEndsWithItsTest$/^killed$', kill -9 of the outer process once the watch was up: helper and watch both alive 162 s later, gone at 192 s, 345 looks (while two more runs of the same binary were on the machine)
- **2026-12-27 03:34 · Sascha** — bughunt: change: core/role/server_test.go:798 - class: a file read while a loop rewrites it in place; example: the sleep stub does 'echo $PPID > watcher' at every look, and the test reads it once while the watch loops on, so a read between truncate and write gets an empty file and the test fails with EOF; rare, the window is microseconds per look. ran: a loop of the same write against the same read, 3941 of 9873 reads empty (tight loop, shows the window and not its rate in the test; the test itself was not seen to fail this way)
- **2026-12-27 03:34 · Sascha** — bughunt: change: core/role/server_test.go:801 - class: kill(pid, 0) as the sign that a process is gone, which a zombie also answers; example: where nobody reaps orphans (the test binary, or by the same reasoning go test, as PID 1 of a container without an init) the killed watch stays a zombie and the test fails with 'watch outlived its test'. ran: unshare -Urpf --mount-proc role.test -test.run '^TestServerWatchEndsWithItsTest$/^killed$' (fails 2/2; ps there shows bash as Z under PID 1); passes outside
- **2026-12-27 03:34 · Sascha** — hunt report: 3 findings, all change, 1 blocker, as notes on EP2NSC | read whole: server.sh, busy_test.go, server_test.go, workerlimit_test.go, queue_test.go, the release note; shipped.sha256 only as a diff, its new sum matches server.sh | not a fully fresh hunt: the hunter printed the whole ticket (goal, context, outcome, notes) before reading the rule against it. Not checked: macOS, the queue tests were read and not run
- **2026-12-27 03:34 · Sascha** — bughunt: done at 17146ce5f - 3 findings (3 change, 0 pre-existing) in 7 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/EP2NSC.md core/role/builtin/jaira-dispatcher/scripts/server.sh core/role/busy_test.go core/role/server_test.go core/role/workerlimit_test.go core/shipped/shipped.sha256 internal/cli/queue_test.go
- **2026-12-27 03:35 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 03:38 · Sascha** — round 2: all three hunt findings fixed in TestServerWatchEndsWithItsTest: helper runs on a leash too (kill -9 of the outer test: helper, watch and guards gone within 3 s); the stub writes the watcher file once, before the first look is counted; a zombie counts as gone (passes as PID 1 in unshare -p)
- **2026-12-27 03:38 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
