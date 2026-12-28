---
id: 01MAT8CKTKZT0218GEJ3EP2NSC
title: "Ein abgebrochener Test laesst kein 'server.sh watch' zurueck, das tagelang weiterlaeuft"
status: done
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
commits:
  - a725292220b2327deff5bf5e8ccf692542ea1375
  - 17146ce5fa336b64f577106faab0849b2f6e34ba
  - 1c9fb5dec1d34ad4b693fc059af4b78bec4c5dd0
  - 92f45521e46f5e7bfdb3c7a9cf0ede4e5d970f23
  - 5a721423e414642281f7aca3610be9e48214f1f0
created-at: 2026-12-26T22:43:50Z
updated-at: 2026-12-27T04:54:46Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-357157
claimed-at: 2026-12-27T04:47:22Z
executed-by: opus-5-6 medium
outcome-what: Test scripts that loop run in a process group led by a guard that kills it once the test process is gone; server.sh watch pauses at least 1 second
outcome-why: A killed test left a watch running for 54 hours without a pause
outcome-resolves: "However a test run ends, no looping script of it goes on"
review-summary: "Delta review from 1c9fb5dec: the only change since then is a 3-line skip of TestServerWatchEndsWithItsTest on a machine without ps, which answers the one finding of the previous review. The change as a whole: test scripts that loop run in a process group led by a small guard process; the guard reads a pipe only the test process holds, so however the test ends, the guard kills the group. server.sh watch now counts JAIRA_WATCH_EVERY=0 as 1 second, so it never loops without a pause."
round: 4
back-from: review
back-by: lane
back-count: 1
review-gaps: "none"
test-verdict: "pass: round 3, only the skip added since 1c9fb5dec: TestServerWatchEndsWithItsTest, AlwaysPauses and the shipped-file test green (RC=0); with a PATH that lacks ps the test skips with 'no ps to see the watch with' (RC=0). The change writes nothing. Whole suite: not run yet (tests: affected)"
hunt-verdict: "pass: stop-after-fix, no hunt in round 3; the last hunt's one finding is fixed"
review-verdict: "accept: the previous finding is closed, no defect in the delta; the watch tests pass, and without ps the test is skipped"
review-round: 4
review-verdict-gaps: "none"
review-check: "1. cd ~/projects/.worktrees/jaira-ep2nsc && go test ./core/role -count=1 -v -run '^TestServerWatch(EndsWithItsTest|AlwaysPauses)$'  2. the output shows PASS for EndsWithItsTest/killed, EndsWithItsTest/quit and AlwaysPauses  3. run: ps -eo pid,etime,args | grep '[s]erver.sh watch' - it lists no watch from a test directory under the temp folder"
stop-after-fix: "true"
given-back: 0 before round 4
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
- **2026-12-27 03:38 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 03:39 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 03:39 · Sascha** — waiting: bug hunt round 2 (subagent) since 03:39
- **2026-12-27 04:24 · Sascha** — bughunt: change: core/role/server_test.go:804 - class: a tool that is missing is read as an answer, the error of ps is dropped; example: in a slim container without ps the output is empty, gone() is true and the test fails with 'watch does not run' while watch runs; queue_test.go:249 skips there instead. Edge, not a blocker: only the test, and it fails loudly, never passes wrongly. ran: role.test -test.run '^TestServerWatchEndsWithItsTest$' with a PATH that has everything but ps (fails, both subtests)
- **2026-12-27 04:24 · Sascha** — hunt report: 1 finding, change, no blocker, as a note on EP2NSC | read as a diff since 17146ce5f: core/role/server_test.go; the other files are unchanged since then | the three findings of round 1 are gone (ran: -race -count=3 of the watch tests ok; passes as PID 1; after kill -9 of the outer test helper, watch and guards gone within 2 s). Not a fully fresh hunt: the hunter printed the whole ticket before reading the rule against it. Not checked: macOS
- **2026-12-27 04:24 · Sascha** — bughunt: done at 1c9fb5dec - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/EP2NSC.md core/role/builtin/jaira-dispatcher/scripts/server.sh core/role/busy_test.go core/role/server_test.go core/role/workerlimit_test.go core/shipped/shipped.sha256 internal/cli/queue_test.go
- **2026-12-27 04:25 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 04:25 · Sascha** — waiting: review (run-lane.sh tab) since 04:25
- **2026-12-27 04:46 · Sascha** — review: tests run: core/role TestServer*, Busy, Limit and the shipped-file test, core/shipped, core/release, internal/wintrap, internal/cli Queue: all ok. A first, wider core/role run (all Reap tests too) hit go test's 10 minute limit at load 17 in TestReapClosesAParkedTabOnceItsCacheIsCold, which this change does not touch; not a failed check, but the Reap tests as a whole were not seen green here. No server.sh watch was left after it.
- **2026-12-27 04:46 · Sascha** — review: done at 1c9fb5dec
- **2026-12-27 04:46 · Sascha** — review: fix-now: note: edge: fix-now: core/role/server_test.go:804 - a missing ps is read as "the watch is gone", so TestServerWatchEndsWithItsTest fails with "watch does not run" on a machine without ps; skip the test there, as internal/cli/queue_test.go:249 does
- **2026-12-27 04:46 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 04:46 · Sascha** — set stop-after-fix: the fix-now is a 3-line skip in one test, no lock and no parser
- **2026-12-27 04:47 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 04:47 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 04:47 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 04:47 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 04:47 · Sascha** — waiting: review round 2 (run-lane.sh tab) since 04:47
- **2026-12-27 04:51 · Sascha** — review: tests run on the delta: go vet and all TestServerWatch* plus TestReapLeavesABusyWorktreeStanding in core/role: ok; TestServerWatchEndsWithItsTest with a PATH without ps: skipped. No server.sh watch was left. Not run again: the rest of core/role and internal/cli, unchanged since 1c9fb5dec
- **2026-12-27 04:51 · Sascha** — review: done at 92f45521e
- **2026-12-27 04:51 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 04:52 · Sascha** — report: looping test scripts end with their test process, however it ends (guard process, leash() in core/role/busy_test.go); server.sh watch counts JAIRA_WATCH_EVERY=0 as 1 s | signoff, context 179k of 1000k, cache warm 60 min | open: a person accepts; branch not pushed; whole suite: not run yet (first review: a wide core/role run with all Reap tests hit the 10 min limit at load 17, so those were not seen green as a whole); jaira 0.7.2 is out (here 0.7.1), not updated, a person decides
jaira: EP2NSC backlog -> signoff · branch: feat/ep2nsc · commits: a72529222..92f45521e (4) · gates: ok · notes: 0 · verdict: accept
- **2026-12-27 04:53 · Sascha** — Hunt steht auf 1c9fb5dec; danach nur 3 Zeilen t.Skip im Test fuer Maschinen ohne ps, von der review gelesen. Teamlead: dafuer kein weiterer Hunt.
- **2026-12-27 04:54 · Sascha** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
