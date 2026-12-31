---
id: 01MAYY68ZR4F3NQ86CWV3777YG
title: "Lieferung: ein voller Testlauf fuer alle, und bei Rot findet jaira den Schuldigen"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: Fuenf fertige Tickets kosten einen vollen Testlauf statt fuenf.
context: |-
  Wunsch von Alex am 2026-12-28: der Teamlead sagt, welche Tickets zusammen gehen; dann laufen auch Tests, Abnahme und Pull Request zusammen, um Maschine und Zeit zu sparen.
  Der Worker testet nur seine Aenderung; die ganze Suite laeuft einmal ueber den vereinten Branch, in der CI oder, ohne CI, auf dem Rechner.
  Preis: das erste fertige Ticket wartet auf die anderen, und ein roter Lauf braucht weitere, um den Grund zu finden.
definition-of-done: "Die volle Suite laeuft einmal je Lieferung ueber genau den Commit, der gemergt wird; Test"
tags:
  - core
blocked-by:
  - 01MAYY63GQRVDDQJKMTV0MTVN8
  - 01MAY96P52Z13MG9ZBH18TC0RA
related: []
commits: []
created-at: 2026-12-28T18:21:49Z
updated-at: 2026-12-31T05:43:20Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-31T04:19:32Z"
claimed-by: NVV6MG-3148646
claimed-at: 2026-12-31T04:19:52Z
question: ""
outcome-what: "New 'jaira ship test <name> [--find]', opt-in via .jaira/ship-tests in the base; pr-gate --merge/--land ask for a green run; role texts, docs, release note"
outcome-why: Five finished tickets cost one full suite run instead of five
outcome-resolves: "DoD 1-4 and 6 ticked with tests; DoD 5 moved to JM3GTA by teamlead decision. Checked: concurrency (ticket writes re-checked under lock), errors (suite that does not start or is killed blames nobody, red base blames nobody), unusual input (bad config refused, CRLF), permissions (suite command is read off the base, never off the branch)"
executed-by: sonnet-5-6 medium
review-summary: internal/cli/ship_run.go test() shells out to git rev-parse itself and core/gitrepo/trial.go Build does the same resolve inline - add one Repo.Resolve beside Scratch and use it in both
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Lieferung: ein voller Testlauf fuer alle, und bei Rot findet jaira den Schuldigen

## Definition of Done

- [x] Die volle Suite laeuft einmal je Lieferung ueber genau den Commit, der gemergt wird; Test
  proof: internal/cli/ship_run_test.go TestShipTestRunsOnceOverTheCommitThatIsMerged, TestShipTestedHoldsAMergeUntilTheSuiteRan
- [x] Ist sie rot und der Test keinem Ticket zuzuordnen, teilt jaira die Lieferung und prueft die Haelften, bis das Ticket feststeht; das kommt heraus, die anderen gehen weiter; Test
  proof: internal/cli/ship_run_test.go TestShipTestFindTakesOutTheTicketThatTurnsItRed, ...OnOneSharedBranch..., ...BlamesNoTicket...
- [x] Ein Ticket wartet hoechstens eine einstellbare Zeit auf die anderen (Vorgabe 30 Minuten), dann geht los, was fertig ist, ausser es haengt per blocked-by daran; Test
  proof: internal/cli/ship_run_test.go TestShipTestLeavesWithoutTheUnfinishedOnceTheWaitIsOver
- [x] Je Projekt einzuschalten, Vorgabe aus
  proof: internal/cli/ship_run_test.go TestShipTestIsOffWithoutTheFile
- [-] Gemessen an drei echten Lieferungen: volle Laeufe und Wartezeit vorher und nachher, Zahlen in der Notiz
  proof: moved to JM3GTA (teamlead 2026-12-31): three real shipments do not exist yet
- [x] docs/COMMANDS.md, core/release/notes/<ID>.md
  proof: docs/COMMANDS.md 'jaira ship test', core/release/notes/3777YG.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-31 04:19 · Sascha** — Teamlead 2026-12-31: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-31 04:21 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-31 04:21 · Sascha** — question: DoD 5 (measure three real shipments) cannot be met in this session. Options: 1) (Recommended) file the measurement as its own ticket following 3777YG and mark item 5 superseded here - the feature ships, numbers follow. 2) keep the item open on this ticket until three real shipments ran; review is told it is no finding.
- **2026-12-31 04:22 · Sascha** — decisions settled by worker (disagree freely): (a) opt-in is a committed file .jaira/ship-tests, read off the base, holding the full-suite command and optional 'wait 30m'; no file = off. (b) 'jaira ship test <name>' runs it once per combined commit and writes 'whole suite: green at <sha>' (the note jaira-role-pr already honors). (c) search for the culprit only with --find (a person/agent who sees whose test failed uses ship rm instead). (d) halves are built by cherry-picking each ticket's commits onto base, so a shared worker branch can be split too.
- **2026-12-31 04:22 · Sascha** — decision (teamlead 2026-12-31): DoD 5 becomes its own follow-up ticket (file it, assignee Sascha) and is superseded here with that id as proof; it needs three real shipments, which do not exist yet.
- **2026-12-31 04:42 · Sascha** — waiting: go test ./internal/cli ship tests (background, heavy queue) since 04:42
- **2026-12-31 05:34 · Sascha** — waiting: core/role text tests and ship tests (heavy queue) since 05:34
- **2026-12-31 05:42 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-31 05:43 · Sascha** — critique: one finding - resolve a revision through core/gitrepo (Repo.Resolve), not exec.Command in ship_run.go. Shape otherwise stands: note-based 'once' beside the queue's tests-once cache is on purpose (it has to hold across machines and branches).
