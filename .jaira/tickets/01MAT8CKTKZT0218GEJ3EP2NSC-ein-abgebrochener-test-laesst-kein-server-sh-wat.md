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
updated-at: 2026-12-27T03:20:49Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-2686411
claimed-at: 2026-12-27T03:08:05Z
executed-by: opus-5-6 medium
outcome-what: Test scripts that loop run in a process group led by a guard that kills it once the test process is gone; server.sh watch pauses at least 1 second
outcome-why: A killed test left a watch running for 54 hours without a pause
outcome-resolves: "However a test run ends, no looping script of it goes on"
review-summary: "core/role/server_test.go TestServerWatchEndsWithItsTest: the cleanup kills the watch pid also after it is gone, when the number may belong to somebody else; kill it only where the test finds it still alive, and end the helper process by a cleanup"
round: 2
back-from: critique
back-by: lane
back-count: 1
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
