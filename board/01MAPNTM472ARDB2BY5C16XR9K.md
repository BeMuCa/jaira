---
id: 01MAPNTM472ARDB2BY5C16XR9K
title: "Review laeuft immer in einem frischen Agenten, auch auf einem Board ohne human und signoff"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "Die letzte agentische Lane vor dem Ende des Boards prueft immer ein neuer Agent, egal welche Personen-Lanes das Board hat."
context: |-
  Auf einem Board ohne human und signoff prueft derselbe Agent, der den Code geschrieben hat.
  Nachgestellt mit 0.7.0: jaira init, dann jaira lanes remove human und jaira lanes remove signoff. Danach steht bei review in der Spalte CONTEXT ein Strich statt fresh*.
  Weder jaira lanes noch jaira validate sagt etwas dazu.
  Ursache: impliedFresh in core/lane/lane.go nimmt die letzte agentische Lane vor der ersten Lane einer Person. Ohne Personen-Lane findet es keine.
  Umweg heute: context: fresh in .jaira/lanes/review.md.
  Gefunden am 25.12.2026 im Probelauf eines anderen Projekts, das nach seinen Regeln kein human und kein signoff hat.
definition-of-done: Auf einem Board ohne jede Personen-Lane laeuft die letzte agentische Lane vor der Endlane mit fresh; Test mit entferntem human und signoff
tags:
  - lanes
  - gates
blocked-by: []
related: []
commits:
  - c00aa759436fe341f3ece4e4ba3a8ecf7e92af9c
  - 6a44ef6bc36378c73a42e82342694b849409734f
  - 8020b506c1025b11004e4ec0e24608b47ac7f848
  - 085070c17616a5b37f7ee9aa2a9f17bc8bdc1039
created-at: 2026-12-25T13:21:43Z
updated-at: 2026-12-25T16:01:33Z
updated-by: Sascha
claimed-by: NVV6MG-1146351
claimed-at: 2026-12-25T15:37:42Z
executed-by: opus-5-6 medium
outcome-what: "impliedFresh (core/lane/lane.go) marks the last agentic lane before the first terminal lane when no person owns a lane (human only takes questions and does not count). New Set.LacksFreshLane: 'jaira lanes' and 'jaira validate' say in one line when no agentic lane runs fresh, validate --json carries no_fresh_lane. Footnote, README and release note updated."
outcome-why: "On a board without signoff the agent that wrote the code also reviewed it, and nothing said so."
outcome-resolves: "DoD 1, 2, 5: TestContextDefaultOverBoardShapes covers 14 board shapes, boards with a person's lane or an own context: unchanged. DoD 3: TestABoardWithoutAFreshLaneSaysSo. DoD 4: core/release/notes/16XR9K.md. Four categories checked: nothing is written, so no concurrency, half-written state or permissions; unusual input is the board shape, tested."
review-summary: "On a board where no lane belongs to a person (signoff removed, with or without human), jaira now marks the last agent lane before the terminal lane as fresh, usually review. Before, it marked none, so the agent that wrote the code also reviewed it. Boards with a person's lane, or with a context: line of their own, resolve as before. If still no agent lane is fresh, for example because of context: shared, jaira lanes warns, and jaira validate names every such board in one line and in no_fresh_lane (--json); exit codes stay the same. README, lanes template and release note describe the new rule. Full review, not a delta."
review-gaps: |-
  note: elsewhere: core/lane/lane.go impliedFresh - a person's lane before the work (requires-human-exit on todo, no signoff) puts the fresh mark on brainstorm, so review stays with the author and no warning appears; same result before this change, a fix needs a new rule
  note: elsewhere: internal/cli/validate.go:45 - validate drops the lane loader's warnings, so an unreadable review.md disappears without a word there; only jaira lanes names it; there before this change
  note: edge: branch history - commits 6a44ef6bc and 8020b506c still hold the other project's name in the ticket file, and 085070c17 carries only the ticket file; closing it means rewriting a pushed branch, which a person decides (options are in the last needs-you note)
test-verdict: "pass: locally at 8020b506c 35 packages with -race, internal/tui and core/ticket without, vet, windows build, shipped-history ok; internal/cli stopped by its time limit at test 413 of 573 without a failure, the affected cli tests ok; core/role and core/refsync did not finish here (machine at load 20-30). WHOLE SUITE OPEN: it comes from the checks of pull request 325 (teamlead's decision). DoD 1-5 verified in the tree; scratch boards: human and signoff removed and only signoff removed -> review fresh*; context: shared -> one line in lanes and validate, exit 0; no board -> exit 1; nothing is written, so no two-writer case"
hunt-verdict: "pass: bughunt done at 8020b506c, 0 change, 2 pre-existing (notes for the person: a person's lane early on pulls the fresh mark before implementing; validate drops the lane loader's warnings)"
round: 2
back-from: testing
back-by: lane
back-count: 1
review-verdict: "accept: all five definition-of-done items hold in the code, in the tests and on a scratch board; no blocker. Affected tests are green, the whole suite was not run in this review"
review-round: 2
review-verdict-gaps: |-
  note: elsewhere: core/lane/lane.go impliedFresh - a person's lane before the work (requires-human-exit on todo, no signoff) puts the fresh mark on brainstorm, so review stays with the author and no warning appears; same result before this change, a fix needs a new rule
  note: elsewhere: internal/cli/validate.go:45 - validate drops the lane loader's warnings, so an unreadable review.md disappears without a word there; only jaira lanes names it; there before this change
  note: edge: branch history - commits 6a44ef6bc and 8020b506c still hold the other project's name in the ticket file, and 085070c17 carries only the ticket file; closing it means rewriting a pushed branch, which a person decides (options are in the last needs-you note)
review-check: "1. In the root of this branch run: go build -o \"$HOME/jaira-16xr9k\" ./cmd/jaira  2. Run: mkdir \"$HOME/t16\" && cd \"$HOME/t16\" && git init && \"$HOME/jaira-16xr9k\" init  3. Run: \"$HOME/jaira-16xr9k\" lanes remove human && \"$HOME/jaira-16xr9k\" lanes remove signoff  4. Run: \"$HOME/jaira-16xr9k\" lanes - the review row shows fresh* in the CONTEXT column; the old build shows a dash  5. Open .jaira/lanes/review.md and add the line context: shared under the line id: review  6. Run: \"$HOME/jaira-16xr9k\" lanes - review shows shared, and a warning says no agentic lane runs in a fresh context  7. Run: \"$HOME/jaira-16xr9k\" validate --strict; echo $? - one line starts with: warning board default, and the last line is 0  8. Clean up: delete the folder t16 and the file jaira-16xr9k from your home directory"
given-back: 0 before round 2
---

# Review laeuft immer in einem frischen Agenten, auch auf einem Board ohne human und signoff

## Definition of Done

- [x] Auf einem Board ohne jede Personen-Lane laeuft die letzte agentische Lane vor der Endlane mit fresh; Test mit entferntem human und signoff
  proof: core/lane/lane.go impliedFresh; core/lane/context_test.go TestContextDefaultOverBoardShapes/human_and_signoff_removed
- [x] Boards mit einer Personen-Lane und Boards mit eigenem context: verhalten sich wie vorher; Tests
  proof: core/lane/context_test.go TestContextDefaultOverBoardShapes (shipped board, human removed, a person's lane early on, fresh, shared, typo) and the older TestContext* tests
- [x] Bleibt einem Board trotzdem keine Lane mit frischem Kontext, sagen jaira lanes und jaira validate es in einer Zeile
  proof: internal/cli/context_test.go TestABoardWithoutAFreshLaneSaysSo; internal/cli/tickets.go (lanes), internal/cli/validate.go noFresh (every board of the repository)
- [x] Release-Note liegt in core/release/notes
  proof: core/release/notes/16XR9K.md
- [x] A board that keeps human but lost signoff behaves the same: human only takes questions and is not a person's look, so the last agentic lane before the terminal lane runs fresh; test
  proof: core/lane/context_test.go TestContextDefaultOverBoardShapes/signoff_removed

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/lane/lane.go impliedFresh: boundary = first lane a person owns, else first terminal lane, else end of board
- [x] core/lane: Set.LacksFreshLane, one line in 'jaira lanes' (warnings) and 'jaira validate' (like the stale agent note, never fails --strict)
- [x] tests in core/lane/context_test.go and internal/cli/context_test.go over the board shapes
- [x] impliedContextNote, lane.go comments, README, release note 16XR9K.md

## Progress
- **2026-12-25 13:23 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-25 13:26 · Sascha** — decision (worker, settled): class of fault = every board shape without a lane that has requires-human-exit and takes no question, not only 'human and signoff removed'. Shapes covered: both removed; only signoff removed; no terminal lane at all (then the last agentic lane of the board); agentic lane behind the terminal one (not counted). A board with a person's lane but no agentic lane before it stays unmarked, because DoD 2 says such boards behave as before; it gets the new line instead.
- **2026-12-25 13:26 · Sascha** — decision (worker, settled): the line is a hint and no validate problem: exit code and --strict stay as they are, because a board may have chosen context: shared (DoD 2). Same pattern as the stale agent note. A board with no agentic lane at all gets no line: no agent judges anything there.
- **2026-12-25 13:35 · Sascha** — waiting: cli tests in the heavy queue (background run) since 13:35
- **2026-12-25 13:38 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-25 13:39 · Sascha** — critique: read the whole diff. Considered putting the message into Set.Warnings (one place) and rejected it: root.go prints those on every command, so a board that chose context: shared would be nagged by each call. No findings.
- **2026-12-25 13:39 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-25 13:39 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-25 13:39 · Sascha** — waiting: whole suite with -race in the heavy queue and the bug hunter (background agent) since 13:39
- **2026-12-25 13:40 · Sascha** — bughunt: change: internal/cli/validate.go:146,183 - class: 'jaira validate' asks only today's board for LacksFreshLane, never the named boards under .jaira/boards/, though it does check their tickets (TicketsOnBoards) and 'jaira lanes --board' does warn; example: board 'second' without signoff and with context: shared on review -> validate prints 'nothing wrong' and --json says no_fresh_lane: false. The older ContextInvalid loop at validate.go:71 has the same gap (pre-existing). Edge, no blocker; ran: jaira lanes --board second (warns), jaira validate (silent, exit 0)
- **2026-12-25 13:41 · Sascha** — bughunt: change: core/lane/template.go:20-21 - class: a user-facing description of the context: default that was not changed with the rule; example: 'jaira lanes template' still says only 'the last agentic lane before the first lane with requires-human-exit counts as fresh', which is wrong for a board without such a lane and for a lane that has requires-question too. The lines are older (8f1707b3f) but became wrong with this change; README and the CONTEXT footnote were updated. Edge, no blocker; ran: jaira lanes template
- **2026-12-25 13:41 · Sascha** — bughunt: pre-existing: core/lane/lane.go impliedFresh, 'end' = first lane a person owns - class: a person's lane that is not the final look (an approval before the work) pulls the fresh mark in front of the implementing lane, so implementing and review both run in the same agent, and LacksFreshLane is false because some lane is fresh; example: signoff removed, requires-human-exit: true on todo -> brainstorm is fresh*, review is not, and neither lanes nor validate says so. Marked pre-existing because the old loop picked the same lane for this board; the change's test 'a person's lane early on' pins it, and the new line does not catch it; ran: jaira lanes, jaira validate (exit 0)
- **2026-12-25 13:41 · Sascha** — hunt report: 3 findings, 2 of them change (both edges, no blocker), all as notes on 16XR9K | read whole: package core/lane without its tests, internal/cli/validate.go; internal/cli/tickets.go only the lanes commands, README, the release note and the two test files only as the diff | not checked: the rest of internal/cli/tickets.go (2096 lines), no test suite run; the hunter saw the ticket's story (jaira show ran beside loading the role), so this read was not fully unbriefed
- **2026-12-25 13:41 · Sascha** — bughunt: done at 6a44ef6bc - 3 findings (2 change, 1 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/lane/context_test.go core/lane/lane.go core/release/notes/16XR9K.md internal/cli/context_test.go internal/cli/tickets.go internal/cli/validate.go
- **2026-12-25 13:42 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-25 13:42 · Sascha** — decision (worker): both change edges of the hunt are fixed in this round although neither is a blocker: the suite had not started, so the round costs nothing. Not touched: validate's older context-typo check still looks at today's board only (pre-existing; widening it would turn exit 0 into 3 on boards that pass today).
- **2026-12-25 13:45 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-25 13:45 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-25 13:45 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-25 13:45 · Sascha** — waiting: whole suite with -race (heavy queue) and the second bug hunt (background agent) since 13:45
- **2026-12-25 13:46 · Sascha** — bughunt: pre-existing: internal/cli/validate.go:45 - class: the lane loader's warnings (Set.Warnings) are dropped by 'jaira validate', for today's board and for named boards (LanesOf, and the new loop at :134), so a lane file that cannot be read vanishes without a word; example: review.md without frontmatter drops review off the board, in-progress becomes fresh*, and validate prints no line about the file, exit 0; only 'jaira lanes [--board <name>]' names it. Pre-existing: validate.go:45 never looked at Warnings before this ticket either; ran: printf garbage > .jaira/lanes/review.md; jaira validate (exit 0), jaira lanes (warns)
- **2026-12-25 13:46 · Sascha** — hunt report: 1 finding, 0 change, as a note on 16XR9K | follow-up hunt: read as a diff since 6a44ef6bc: core/lane/template.go, internal/cli/validate.go, internal/cli/context_test.go, the release note; core/lane/boards.go read whole because the new loop calls it; ran validate and lanes in a scratch repository with 2 named boards: no person's lane, context: shared, a typo, a broken lane file, an unreadable directory, a boards/default directory | not checked: no test suite run; the hunter ran a full jaira show before the role had loaded, so it saw the ticket's story and the first hunt's findings and was not unbriefed
- **2026-12-25 13:46 · Sascha** — bughunt: done at 8020b506c - 1 finding (0 change, 1 pre-existing) in 4 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/lane/context_test.go core/lane/lane.go core/lane/template.go core/release/notes/16XR9K.md internal/cli/context_test.go internal/cli/tickets.go internal/cli/validate.go
- **2026-12-25 14:28 · Sascha** — testing: whole suite with -race on a machine at load 26 (4 cores, other sessions): 35 packages ok, core/refsync, core/role, core/ticket, internal/cli, internal/tui hit the 20 minute limit, no assertion failed; TestBusyDoesNotCountItsOwnAncestors ended with exit 124, a timeout of its own. Those five run again without -race and with 45 minutes.
- **2026-12-25 14:28 · Sascha** — waiting: rerun of the five packages that timed out (two background runs in the heavy queue) since 14:28
- **2026-12-25 15:32 · Sascha** — testing: rerun without -race: internal/tui and core/ticket ok; internal/cli reached the 45 minute limit at test 413 of 573 with no failure, core/role (142 parallel shell tests) reached it too - nothing hangs, the machine sits at load 20+. Running now: the 161 cli tests not reached yet, core/role again with 75 minutes, core/refsync still going.
- **2026-12-25 15:32 · Sascha** — waiting: cli rest, core/role and core/refsync (background runs) since 15:32
- **2026-12-25 15:37 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-25 15:37 · Sascha** — waiting: review (fresh agent in its own tab) and the checks of pull request 325 since 15:37
- **2026-12-25 15:37 · Sascha** — needs you: check ticket-commits of pull request 325 is red because commit 085070c17 carries only the ticket file. A later commit cannot turn it green, only a rewritten branch can. The other project's name also still stands in the ticket file of 6a44ef6bc and 8020b506c. Options: 1. after the review squash the three commits into one with the clean ticket file and push with --force-with-lease (Recommended) 2. drop only 085070c17 the same way, the old name stays in history 3. leave it red
- **2026-12-25 15:37 · Sascha** — decision (teamlead 2026-12-25): option 1, squash into one commit with the clean ticket file; the teamlead does it after accepting the ticket, so the hunt's commit stays on the branch while the lanes run. Until then no rewrite and no push; the red ticket-commits check is expected.
- **2026-12-25 15:41 · Sascha** — review: ran go test on core/lane, core/board, core/release, internal/wintrap, core/role TestEveryInstalledFileIsAShippedVersion and internal/cli -run 'Context|FreshLane|Validate|Lanes', all ok; scratch boards: both person lanes removed, only signoff removed, context: shared, a named second board. Both change notes of the bug hunt are fixed in the code.
- **2026-12-25 15:42 · Sascha** — review: done at 085070c17
- **2026-12-25 15:42 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-25 15:42 · Sascha** — waiting: the test checks of pull request 325 (Linux with -race, macOS, Windows) since 15:42; the report follows when they are done
- **2026-12-25 15:52 · Sascha** — ci: pull request 325 at 085070c17: Linux with -race (whole suite) and Windows 3/3 pass. macOS is red without a test run: 'The job was not acquired by Runner of type hosted', GitHub had no macOS machine. Started that job again. ticket-commits stays red until the squash.
- **2026-12-25 15:52 · Sascha** — waiting: macOS check of pull request 325, second attempt, since 15:52
- **2026-12-25 16:01 · Sascha** — Accepted by the teamlead on Alex's word of 2026-12-25: 'Я разрешаю принять эти багфиксы' and 'Без меня'. Review verdict accept, hunt at 8020b506c covers the code, Linux (-race) and Windows green on pull request 325, macOS still running and awaited before the merge.
