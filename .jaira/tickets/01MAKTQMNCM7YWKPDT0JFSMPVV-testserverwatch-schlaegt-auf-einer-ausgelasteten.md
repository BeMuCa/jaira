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
updated-at: 2026-12-24T18:54:39Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-3842379
claimed-at: 2026-12-24T18:09:18Z
outcome-what: "The server.sh watch tests wait for what watch did, not for 3 seconds: watchForget for the remembered file to go, quiet for three finished looks. watch is killed only between two looks."
outcome-why: "Under load watch did not finish its first look in 3 s, so watchForget was red and quiet passed without having seen anything."
outcome-resolves: The tests are red under load only when server.sh is wrong.
---

# TestServerWatch... schlaegt auf einer ausgelasteten Maschine fehl: quiet() laesst watch nur eine feste Zeit

## Definition of Done

- [x] watchForget wartet auf das Verschwinden der Datei statt auf eine feste Zeit; der Test ist auf einer ausgelasteten Maschine und auf master gruen
  proof: core/role/server_test.go:686 watchForget; TestServerWatchLeavesTheTicketFileWhereItIsNotInTheWay green at load 20 on master c3ea457ff plus this change, the old test beside it red in all six
- [x] quiet() proves finished looks of watch, not elapsed time: a watch that never looked is no pass; no fixed wait decides a watch test
  proof: core/role/server_test.go:703 quiet counts looks from bin/sleep; no time.Sleep left in a watch test, watchLimit only ends a hang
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
