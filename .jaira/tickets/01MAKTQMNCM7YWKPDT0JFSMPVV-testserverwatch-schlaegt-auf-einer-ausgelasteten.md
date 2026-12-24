---
id: 01MAKTQMNCM7YWKPDT0JFSMPVV
title: "TestServerWatch... schlaegt auf einer ausgelasteten Maschine fehl: quiet() laesst watch nur eine feste Zeit"
status: critique
ready: true
creator: Sascha
goal: "Die server.sh-Tests sagen auch unter Last nur dann rot, wenn server.sh falsch ist."
context: |-
  core/role: TestServerWatchLeavesTheTicketFileWhereItIsNotInTheWay ist auf dem Server (4 Kerne, Last 25) in allen sechs Untertests rot: 'what was said before is still remembered' (watchForget in core/role/server_test.go).
  Auch auf master c3ea457ff rot, also nicht von DPRT1V; dort am 2026-12-24 gefunden.
  Vermutung, nicht geprueft: quiet() laesst server.sh watch nur eine feste Zeit laufen und beendet es dann. Unter Last kommt watch in der Zeit nicht zu seiner ersten Runde, die server-seen/<ID> loeschen wuerde. Auf einer freien Maschine wurde es nicht nachgestellt.
definition-of-done: watchForget wartet auf das Verschwinden der Datei statt auf eine feste Zeit; der Test ist auf einer ausgelasteten Maschine und auf master gruen
tags:
  - tests
blocked-by: []
related: []
follows: 01MAKPMBPGZG0MQ15F96DPRT1V
commits: []
created-at: 2026-12-24T10:49:45Z
updated-at: 2026-12-24T19:23:18Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-3842379
claimed-at: 2026-12-24T18:09:18Z
outcome-what: "The server.sh watch tests wait for what watch did, not for 3 seconds: watchForget for the remembered file to go, quiet for three finished looks. watch is killed only between two looks."
outcome-why: "Under load watch did not finish its first look in 3 s, so watchForget was red and quiet passed without having seen anything."
outcome-resolves: The tests are red under load only when server.sh is wrong.
review-summary: none
review-gaps: "none: watchFor, quiet and the hand-written loop in TestServerWatchForgets already share watchUntil; nothing orphaned"
test-verdict: "fail: quiet can go red under load although server.sh is right, see the bughunt note; TestServer -race stopped for the fix"
hunt-verdict: "fail: bughunt done at 149b44167, 1 change (blocker): the sleep stub counts a look before it checks for park"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# TestServerWatch... schlaegt auf einer ausgelasteten Maschine fehl: quiet() laesst watch nur eine feste Zeit

## Definition of Done

- [x] watchForget wartet auf das Verschwinden der Datei statt auf eine feste Zeit; der Test ist auf einer ausgelasteten Maschine und auf master gruen
  proof: core/role/server_test.go:686 watchForget; TestServer -race green at load 17-18; at load 20 the old tests beside it were red in all six subtests
- [x] quiet() proves finished looks of watch, not elapsed time: a watch that never looked is no pass; no fixed wait decides a watch test
  proof: core/role/server_test.go:706 quiet counts looks from bin/sleep (:134, park read before the count); green with 0.3 s put before and after the count
- [x] with the forgetting taken out of server.sh the tests still go red
  proof: TestServerWatchForgetsWhenTheTicketIsBackAtWork red with the rm at server.sh:529 taken out

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] reproduce the red test under load on the unchanged code
- [x] rig: a sleep in bin/ that records each finished look of watch (sleep 0)
- [x] one helper runs watch until a condition holds, with a generous limit; quiet waits for finished looks, watchForget for the file to go
- [x] replace the fixed 3 s in TestServerWatchForgetsWhenTheTicketIsBackAtWork the same way, and give the other limits of watch room
- [x] run the server tests under load; break server.sh once to see the tests still go red

## Progress
- **2026-12-24 18:09 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 18:10 · Sascha** — class: a fixed time stands for 'watch has looked'. Under load it is red in watchForget and an empty pass in quiet. Input classes, Windows, permissions: do not apply, test code only. No release note: nothing a user sees.
- **2026-12-24 18:23 · Sascha** — waiting: server tests in the heavy queue (background run brp2ye60c) since 18:23. Four runs: real code; old and new test with each fetch of watch slowed by 5 s; server.sh without its forgetting
- **2026-12-24 18:24 · Sascha** — reproduced without load: with each fetch of watch slowed by 5 s the old test fails exactly as reported ('what was said before is still remembered'), so the guess in the context is right
- **2026-12-24 18:24 · Sascha** — waiting: server tests on the final code in the heavy queue (background shell of this session) since 18:24
- **2026-12-24 18:42 · Sascha** — measured: old test with watch slowed by 5 s red, new one green (all six subtests, load 25-30); server.sh without its forgetting: TestServerWatchForgetsWhenTheTicketIsBackAtWork red. TestServer took 676 s at load 30, over go test's 10 min default, so quiet does one look less and old and new are timed side by side
- **2026-12-24 18:43 · Sascha** — waiting: old and new TestServer timed side by side (background shell) since 18:43
- **2026-12-24 18:54 · Sascha** — side by side at load 20: old TestServer red (7 failures, also TestServerWatchBringsTheRoundAfterAGiveBack), new green in 264 s against 223 s
- **2026-12-24 18:54 · Sascha** — critique: nothing to change. Counting looks through a sleep stub in the rig follows the rig's own pattern (hc, jaira, gh are stubs too) and leaves server.sh untouched
- **2026-12-24 18:55 · Sascha** — waiting: bug hunter (subagent) and the whole suite with -race (background shell, heavy queue) since 18:55
- **2026-12-24 19:05 · Sascha** — decision (teamlead 2026-12-24): the whole -race suite is not run here, the change is one test file; it is owed by the CI of the pull request. Here: go test -race -p 1 ./core/role -run TestServer. Branch is pushed before the review
- **2026-12-24 19:05 · Sascha** — waiting: TestServer with -race (background shell) and bug hunter (subagent) since 19:05
- **2026-12-24 19:12 · Sascha** — bughunt: change: blocker: core/role/server_test.go:136 (with quiet at :707-711) - class: the test acts on the look line before the sleep stub has checked for park, two steps that are not one; example: the stub writes look number want-1, quiet sees it and creates park, the stub then finds park and stands still one look early, so quiet is red with "watch did not get to three looks" although server.sh is right. Needs the stub to lose the CPU between line 136 and 137, so it comes under load. watchForget is not hit, it needs no exact count. ran: the stub and the 20 ms poll alone, unchanged, 1500 times at load 18: 4 early parks (0.3 % per quiet, about 20 quiets in a TestServer run); ran: a copy with 0.1 s between the two lines, go test -run TestServerCarriesAQuestionAndItsAnswer: red at the first quiet
- **2026-12-24 19:12 · Sascha** — hunt report: 1 finding, 1 change (blocker), a note on this ticket | read whole: core/role/server_test.go; of server.sh the watch part (look, cmd_watch, bring_here, remote) and cmd_start to cmd_reap; nothing read as a diff only | not a blind hunt: the hunter had seen the ticket text and diff before the role said not to; not checked: the early park in an unchanged full TestServer run, its rate there is reckoned from the stub alone; macOS
- **2026-12-24 19:12 · Sascha** — bughunt: done at 149b44167 - 1 findings (1 change, 0 pre-existing) in 1 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/role/server_test.go
- **2026-12-24 19:12 · Sascha** — waiting: after the fix TestServer -race, and the watch tests with 0.3 s between the two steps of the stub (background shell) since 19:12
- **2026-12-24 19:23 · Sascha** — bughunt finding fixed at the cause: the sleep stub reads park before it counts the look, so counting and then parking always leaves one more look. Proven with 0.3 s between the steps, on either side of the count: green both ways, where the hunter's delay made the old order red at the first quiet
