---
id: 01MAKTQMNCM7YWKPDT0JFSMPVV
title: "TestServerWatch... schlaegt auf einer ausgelasteten Maschine fehl: quiet() laesst watch nur eine feste Zeit"
status: done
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
commits:
  - 149b44167dd8b39cc82b3ea545f797d873fcbdea
  - 7b356298e909396cc230efc3ce99273270f27e79
  - 2fa0fa6fb82c09a932e200a2783f7c037c569c55
created-at: 2026-12-24T10:49:45Z
updated-at: 2026-12-24T23:21:05Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-239346
claimed-at: 2026-12-24T21:05:58Z
outcome-what: "The server.sh watch tests wait for what watch did, not for 3 seconds: watchForget for the remembered file to go, quiet for three finished looks. watch is killed only between two looks."
outcome-why: "Under load watch did not finish its first look in 3 s, so watchForget was red and quiet passed without having seen anything."
outcome-resolves: The tests are red under load only when server.sh is wrong.
review-summary: "Delta review from 7b356298e (14 changed lines, core/role/server_test.go only). The test of a ticket that goes back to work no longer waits without a bound for watch to forget it: it counts watch's looks from the moment the ticket is shown at work and stops the watch, red, when the remembered file is still there two looks later. Before, look 21 removed the file for another reason and hid a broken server.sh. That answers the one blocker of the previous review."
review-gaps: "note: limit: core/role/server_test.go:1318 - a test process that gets no CPU for about 18 looks in a row would miss the bound and see look 21 remove the file; that can only hide a broken server.sh, never turn a right one red"
test-verdict: "pass: TestServer -race green on the code of 2fa0fa6fb (load 19, RC=0); DoD 1-3 checked in the tree; failure path: server.sh without the rm at line 529, limit unchanged: red 3 of 3. No writes outside the rig. Not run here: the whole -race suite, owed by the CI of the pull request (teamlead's decision)"
hunt-verdict: "pass: bughunt done at 2fa0fa6fb, 0 change, 0 pre-existing"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: the blocker on DoD 3 is closed - red 3 of 3 without the rm at server.sh:529, TestServer green with the real script at load about 20; no defects found in the delta"
review-round: 3
review-verdict-gaps: "note: limit: core/role/server_test.go:1318 - a test process that gets no CPU for about 18 looks in a row would miss the bound and see look 21 remove the file; that can only hide a broken server.sh, never turn a right one red"
review-check: "There is no screen to look at: only tests changed. Run this in the worktree of feat/fsmpvv.\n1. Run: go test -p 1 -count=1 -timeout 25m ./core/role -run TestServer\n   You see \"ok\" after about 3 to 5 minutes, also while the machine is busy.\n2. Open core/role/builtin/jaira-dispatcher/scripts/server.sh, line 529. Replace  rm -f \"$seen\"  with  :  and save.\n3. Run: go test -p 1 -count=1 ./core/role -run 'TestServerWatchForgetsWhenTheTicketIsBackAtWork$'\n   You see FAIL with \"ended false at step 1\".\n4. Run: git checkout -- core/role/builtin/jaira-dispatcher/scripts/server.sh\n   git status no longer lists server.sh."
---

# TestServerWatch... schlaegt auf einer ausgelasteten Maschine fehl: quiet() laesst watch nur eine feste Zeit

## Definition of Done

- [x] watchForget wartet auf das Verschwinden der Datei statt auf eine feste Zeit; der Test ist auf einer ausgelasteten Maschine und auf master gruen
  proof: core/role/server_test.go:686 watchForget; TestServer -race green at load 17-18; at load 20 the old tests beside it were red in all six subtests
- [x] quiet() proves finished looks of watch, not elapsed time: a watch that never looked is no pass; no fixed wait decides a watch test
  proof: core/role/server_test.go:706 quiet counts looks from bin/sleep (:134, park read before the count); green with 0.3 s put before and after the count
- [x] with the forgetting taken out of server.sh the tests still go red
  proof: core/role/server_test.go:1322; TestServerWatchForgetsWhenTheTicketIsBackAtWork red 3 of 3 with the rm at server.sh:529 taken out and nothing else changed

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
- **2026-12-24 19:23 · Sascha** — waiting: second bug hunt (subagent) and the run against the broken server.sh (background shell) since 19:23
- **2026-12-24 19:33 · Sascha** — hunt report: 0 findings | core/role/server_test.go read as a diff since 149b44167, with the helpers around it; nothing read whole | ran: the new sleep stub with a 20 ms poll alone, load 22-24: 0 early parks in 500, 0 in 75 with 0.1 s at each of the three gaps, the old order 25 of 25; ran: go test -p 1 ./core/role -run 'TestServerWatchForgets|TestServerCarriesAQuestionAndItsAnswer' ok. Not a blind hunt: the hunter saw the ticket text before the role said not to. Not checked: the full TestServer run, -race, macOS
- **2026-12-24 19:33 · Sascha** — bughunt: done at 7b356298e - 0 findings (0 change, 0 pre-existing) in 1 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/role/server_test.go
- **2026-12-24 19:35 · Sascha** — waiting: review agent (own tab, run-lane.sh) since 19:35
- **2026-12-24 19:36 · Sascha** — waiting: review runs TestServer and two broken copies of server.sh (background shell, heavy queue) since 19:36
- **2026-12-24 20:38 · Sascha** — review: ran at load 15-18: TestServer on 7b356298e green in 170 s; server.sh:529 without its rm: the new test green (work shown after look 1, forgotten after look 20; with the real script after look 1), the old test of c3ea457ff red; server.sh:533 let through (says the same news again): quiet red, as it should be
- **2026-12-24 20:39 · Sascha** — review: done at 7b356298e
- **2026-12-24 20:39 · Sascha** — review: blocker: DoD 3 - TestServerWatchForgetsWhenTheTicketIsBackAtWork stays green with the rm at server.sh:529 taken out: step 1 (core/role/server_test.go:1320) waits without a bound in looks, and look 21 is a deep one that removes the file at server.sh:532 instead. Way out: remember looks() when the ticket is shown at work and fail when the file is not gone within about 3 looks from there (a look may be under way), well before the deep look 21; then run the test against server.sh without the rm at 529 again - the proof on DoD 3 does not hold at 7b356298e
- **2026-12-24 20:40 · Sascha** — the earlier proof on DoD 3 was wrong: that copy also had watchLimit cut to 20 s, so watch never reached the deep look 21. Now step 1 allows two looks, and the counter-check runs with the limit unchanged, three times
- **2026-12-24 20:40 · Sascha** — waiting: counter-check and TestServer -race (background shell) since 20:40
- **2026-12-24 20:52 · Sascha** — waiting: third bug hunt (subagent) since 20:52
- **2026-12-24 21:04 · Sascha** — hunt report: 0 findings | core/role/server_test.go read as a diff since 7b356298e, with the helpers around it and look/cmd_watch of server.sh; nothing read whole | ran in a copy at load 13-18, go test -p 1 -count=3 -run TestServerWatchForgetsWhenTheTicketIsBackAtWork: green 3 of 3 with the real server.sh, red 3 of 3 (step 1) with the rm at server.sh:529 taken out. Not a blind hunt: the hunter saw the ticket text before the role said not to. Not checked: the full TestServer run, -race, macOS; read only: a test process that gets no CPU for about 18 looks in a row would miss the bound and see the deep look 21, which could only hide a broken server.sh, never make a right one red
- **2026-12-24 21:04 · Sascha** — bughunt: done at 2fa0fa6fb - 0 findings (0 change, 0 pre-existing) in 1 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/role/server_test.go
- **2026-12-24 21:05 · Sascha** — waiting: second review agent (own tab, run-lane.sh) since 21:05
- **2026-12-24 21:06 · Sascha** — waiting: review runs TestServer and the copy of server.sh without its rm (background shell, heavy queue) since 21:06
- **2026-12-24 21:25 · Sascha** — review: ran at load 16-22: server.sh:529 without its rm, watchLimit unchanged: red 3 of 3 at step 1 (server_test.go:1332), no disk-full message; TestServer on 2fa0fa6fb green in 307 s; go vet clean. -race not run by the review
- **2026-12-24 21:25 · Sascha** — review: done at 2fa0fa6fb
- **2026-12-24 21:25 · Sascha** — report: the server.sh watch tests wait for finished looks and for the remembered file to go, not for 3 seconds; only core/role/server_test.go changed | signoff, context 164k of 1000k, cache warm while it works and 60 min after its last answer | open: the acceptance is a person's; the whole -race suite is owed by the CI of the pull request; one limit noted by the review (a test process without CPU for 18 looks could miss a broken server.sh, never redden a right one)
- **2026-12-24 23:19 · Sascha** — answer (Alex 2026-12-24, about 23:10 UTC): bring the tickets to signoff, accept them yourself when there are no findings, then open the pull request and merge it, I allow it without me; after that make the release. Accepted by the teamlead on this word: no blocker and no open edge, only limits and points of other tickets.
