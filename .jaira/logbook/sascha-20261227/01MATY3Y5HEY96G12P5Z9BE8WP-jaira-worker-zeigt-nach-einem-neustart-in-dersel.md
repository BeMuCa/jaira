---
id: 01MATY3Y5HEY96G12P5Z9BE8WP
title: "'jaira worker' zeigt nach einem Neustart in derselben Sekunde den beendeten Worker noch mit"
status: done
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
commits:
  - 2db5977cbedb18611ffb6191fecce0da1ebac9d2
created-at: 2026-12-27T05:03:35Z
updated-at: 2026-12-27T05:59:03Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-909851
claimed-at: 2026-12-27T05:28:42Z
outcome-what: "worker ls leaves a gone worker out when a running one of the same ticket and role is of the same second, whatever the tabs are called; look.runs() is shared with worker logs/stop"
outcome-why: "since= counts whole seconds, and on a tie the list took the first tab name for the newer one"
outcome-resolves: "DoD 1 and 2 by TestWorkerListOfTwoOfTheSameSecond; TestWorkerStartsListsReadsAndStops no longer depends on the second. Checked: read-only code, so no writers; an unanswered look does not count as running; no permissions involved"
executed-by: opus-5-6 medium
review-summary: "'jaira worker ls' used to decide which of two workers of the same ticket and role is newer by their place in the list; within one second that place comes from the tab's name, so a stopped worker could stay listed beside the running one. Now all states are fetched first, and a gone worker is also left out when a running one of the same ticket and role has the same second, whichever comes first. A newer record still hides an older gone one, two gone ones of one second give one row, and --all shows everything. The check 'does it run' is now one helper shared with logs and stop. A test covers both orders and the case where none runs; a release note is included."
review-gaps: none
test-verdict: "pass: affected tests green (core/role ^TestWorker with -race, core/worker, core/release, internal/wintrap, shipped-version test, internal/cli Worker|Release|Notes; all RC=0), DoD 1-2 verified; new test is red on the old code. Real binary on a scratch board: gone p1 + idle p2 of one second lists only p2; p2 not answering lists both, exit 0; other role is kept; outside a board exit 1. The change writes nothing, so no two-writer run. Whole suite: not run yet (tests: affected)"
hunt-verdict: "pass: bughunt done at 2db5977cb, 0 change, 0 pre-existing; the hunter had read the ticket first, so it was not blind"
review-verdict: "accept: both definition-of-done items hold in the code and are covered by the test in both orders; no defects found in the touched modules"
review-round: 1
review-verdict-gaps: none
review-check: "1. cd ~/projects/.worktrees/jaira-9be8wp && go run ./cmd/jaira worker ls  2. the table shows no gone worker beside a running one with the same TICKET and ROLE  3. go run ./cmd/jaira worker ls --all  4. the table is longer: the replaced and finished ones are there too  5. go test ./core/role -run TestWorkerListOfTwoOfTheSameSecond -count=1  6. it prints ok; this is the restart within one second itself, which cannot be hit reliably by hand"
given-back: 0 before round 1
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
- **2026-12-27 05:32 · Sascha** — critique: let stand: the pairwise loop in listWorkers instead of reusing liveWorker's rule. liveWorker keeps a gone tab only where nothing runs; the list also hides a gone one behind a newer gone one. The shared part is look.runs().
- **2026-12-27 05:32 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 05:32 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 05:32 · Sascha** — waiting: bug hunt (background agent) since 05:32
- **2026-12-27 05:45 · Sascha** — hunt report: 0 findings, 0 change | read whole: internal/cli/workers.go, core/role/worker_test.go, core/worker (worker.go, screen.go), the release note; ran: heavy go test ./core/role -run TestWorker -count=5 (ok), go vet of the three packages (clean) | not checked: the rest of package internal/cli, spawn.sh/claude-bg.sh beyond the record they write, a real Herdr or Claude service (stubs only). The hunter saw the whole ticket and the diff before reading its own rules, so this hunt was not blind to the ticket's story
- **2026-12-27 05:45 · Sascha** — bughunt: done at 2db5977cb - 0 findings (0 change, 0 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/9BE8WP.md core/role/worker_test.go internal/cli/workers.go
- **2026-12-27 05:45 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 05:45 · Sascha** — waiting: review (fresh agent, jaira-role-lane) since 05:45
- **2026-12-27 05:56 · Sascha** — review: done at 2db5977cb
- **2026-12-27 05:56 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 05:57 · Sascha** — report: 'jaira worker ls' leaves a stopped worker out when a running one of the same ticket and role is of the same second; test over both orders, release note | signoff, context 127k of 1000k, cache warm 60 min after the last answer | open: a person accepts it; whole suite: not run yet (tests: affected); pushed to origin feat/9be8wp, no pull request
- **2026-12-27 05:58 · Sascha** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
