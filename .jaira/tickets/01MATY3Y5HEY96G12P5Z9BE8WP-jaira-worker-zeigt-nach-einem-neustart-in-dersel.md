---
id: 01MATY3Y5HEY96G12P5Z9BE8WP
title: "'jaira worker' zeigt nach einem Neustart in derselben Sekunde den beendeten Worker noch mit"
status: critique
ready: true
creator: Sascha
goal: "Die Liste zeigt je Ticket und Rolle den lebenden Worker, und der Test dazu faellt nicht mehr zufaellig um."
context: |-
  TestWorkerStartsListsReadsAndStops/herdr (core/role/worker_test.go:262) ist am 27.12.2026 in der CI von PR 359 umgefallen: 'jaira worker ls' nannte p1 (gone) und p2 (idle) statt nur p2.
  Grund: 'since' zaehlt ganze Sekunden. Bei Gleichstand sortiert core/worker/worker.go:97 nach dem Namen des Tabs, und die Liste haelt den ersten fuer den neueren.
  In 'worker logs' und 'stop' ist dasselbe schon behoben (liveWorker, internal/cli/workers.go:401), nur in der Liste nicht.
  Fuer Menschen kaum zu sehen: es braucht Start, Stopp und Start in einer Sekunde.
definition-of-done: "'jaira worker ls' laesst einen beendeten Worker weg, wenn ein lebender derselben Rolle gleich alt oder neuer ist; Test mit zwei Eintraegen derselben Sekunde in beiden Reihenfolgen"
tags:
  - cli
blocked-by: []
related:
  - 01MAS5JXDE9600FQYV8J0BF3AG
commits: []
created-at: 2026-12-27T05:03:35Z
updated-at: 2026-12-27T05:31:49Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-909851
claimed-at: 2026-12-27T05:28:42Z
outcome-what: "worker ls leaves a gone worker out when a running one of the same ticket and role is of the same second, whatever the tabs are called; look.runs() is shared with worker logs/stop"
outcome-why: "since= counts whole seconds, and on a tie the list took the first tab name for the newer one"
outcome-resolves: "DoD 1 and 2 by TestWorkerListOfTwoOfTheSameSecond; TestWorkerStartsListsReadsAndStops no longer depends on the second. Checked: read-only code, so no writers; an unanswered look does not count as running; no permissions involved"
executed-by: opus-5-6 medium
---

# 'jaira worker' zeigt nach einem Neustart in derselben Sekunde den beendeten Worker noch mit

## Definition of Done

- [x] 'jaira worker ls' laesst einen beendeten Worker weg, wenn ein lebender derselben Rolle gleich alt oder neuer ist; Test mit zwei Eintraegen derselben Sekunde in beiden Reihenfolgen
  proof: internal/cli/workers.go:506; core/role/worker_test.go:274 TestWorkerListOfTwoOfTheSameSecond, running 1 and running 2 (red on the old code for 2)
- [x] two gone workers of one role and one second still show as one row, not two
  proof: core/role/worker_test.go:274 TestWorkerListOfTwoOfTheSameSecond, case with none running

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] failing test: two records of one second, the gone one first and second by name
- [x] listWorkers: a running worker of the same role and second replaces a gone one; share the 'runs' check with liveWorker
- [x] release note, tests of the touched packages

## Progress
- **2026-12-27 05:28 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 05:29 · Sascha** — no open decision. Rule kept for the list: a gone worker is left out when a record of the same role is newer (gone or not, as before) or a running one is of the same second. Two gone ones of one second still show as one. One that does not answer (unknown) does not count as running, as in liveWorker.
- **2026-12-27 05:31 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
