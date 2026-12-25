---
id: 01MAPNTM472ARDB2BY5C16XR9K
title: "Review laeuft immer in einem frischen Agenten, auch auf einem Board ohne human und signoff"
status: testing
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
  Gefunden am 25.12.2026 im Probelauf des Projekts nml-tool, das nach seinen Regeln kein human und kein signoff hat.
definition-of-done: Auf einem Board ohne jede Personen-Lane laeuft die letzte agentische Lane vor der Endlane mit fresh; Test mit entferntem human und signoff
tags:
  - lanes
  - gates
blocked-by: []
related: []
commits: []
created-at: 2026-12-25T13:21:43Z
updated-at: 2026-12-25T13:39:19Z
updated-by: Sascha
claimed-by: NVV6MG-3231296
claimed-at: 2026-12-25T13:23:38Z
executed-by: opus-5-6 medium
outcome-what: "impliedFresh (core/lane/lane.go) marks the last agentic lane before the first terminal lane when no person owns a lane (human only takes questions and does not count). New Set.LacksFreshLane: 'jaira lanes' and 'jaira validate' say in one line when no agentic lane runs fresh, validate --json carries no_fresh_lane. Footnote, README and release note updated."
outcome-why: "On a board without signoff the agent that wrote the code also reviewed it, and nothing said so."
outcome-resolves: "DoD 1, 2, 5: TestContextDefaultOverBoardShapes covers 14 board shapes, boards with a person's lane or an own context: unchanged. DoD 3: TestABoardWithoutAFreshLaneSaysSo. DoD 4: core/release/notes/16XR9K.md. Four categories checked: nothing is written, so no concurrency, half-written state or permissions; unusual input is the board shape, tested."
review-summary: none
review-gaps: "none: no duplicate found (the person's-lane test in impliedFresh is the only non-test copy of that condition in core and internal), nothing orphaned; replaced TestContextDefaultNeedsALanePersonOwns, which pinned the old behaviour"
---

# Review laeuft immer in einem frischen Agenten, auch auf einem Board ohne human und signoff

## Definition of Done

- [x] Auf einem Board ohne jede Personen-Lane laeuft die letzte agentische Lane vor der Endlane mit fresh; Test mit entferntem human und signoff
  proof: core/lane/lane.go impliedFresh; core/lane/context_test.go TestContextDefaultOverBoardShapes/human_and_signoff_removed
- [x] Boards mit einer Personen-Lane und Boards mit eigenem context: verhalten sich wie vorher; Tests
  proof: core/lane/context_test.go TestContextDefaultOverBoardShapes (shipped board, human removed, a person's lane early on, fresh, shared, typo) and the older TestContext* tests
- [x] Bleibt einem Board trotzdem keine Lane mit frischem Kontext, sagen jaira lanes und jaira validate es in einer Zeile
  proof: internal/cli/context_test.go TestABoardWithoutAFreshLaneSaysSo; internal/cli/tickets.go and validate.go LacksFreshLane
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
