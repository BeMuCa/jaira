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
updated-at: 2026-12-31T06:26:17Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-31T04:19:32Z"
claimed-by: NVV6MG-3148646
claimed-at: 2026-12-31T04:19:52Z
question: ""
outcome-what: "New 'jaira ship test <name> [--find]', opt-in via .jaira/ship-tests; pr-gate asks for a green run"
outcome-why: Five finished tickets cost one full suite run instead of five
outcome-resolves: "DoD 1-4, 6 ticked with tests; 5 moved to JM3GTA; 6 hunt findings fixed"
executed-by: sonnet-5-6 medium
review-summary: none
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: "one reader for .jaira/ship-tests, each shipment asked once in pr-gate; left: shipSuite beside shipRun (suite runner vs shipment walk), the base defaulting repeated in ship branch and ship test (4 lines)"
test-verdict: "pass: tests of the change green; whole suite: not run yet"
hunt-verdict: "fail: fix check found 2 blockers (board in a subdirectory reads as off; an interrupted run counts as red)"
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
- **2026-12-31 05:58 · Sascha** — testing: tests of the change green (internal/cli ship+pr-gate+docs, core/gitrepo, core/ship, wintrap, core/role text tests); whole core/role package ran into go's 10m limit, not run through: whole suite: not run yet. Scratch board: green once, second run starts nothing, two writers one refused (exit 1, raw git update-ref message - edge, from Combine), suite that does not start exit 1 with nothing taken out and no worktree left.
- **2026-12-31 05:59 · Sascha** — waiting: bug hunter (background agent, sonnet) since 05:59
- **2026-12-31 06:00 · Sascha** — bughunt: change: blocker: core/gitrepo/trial.go:104 (with trial.go:41 and ship_run.go:322-367) - class: the halving probes differ from the red head in more than the units, and the search charges every such difference to a unit, so an innocent ticket is removed. Differences: commits naming no member (or a non-member) are in every probe from the first; probes are built on the current base tip while a single member branch head may be behind it; merge commits (conflict resolutions) are dropped. Example 1: branch with feat(A), feat(B), 'chore: unnamed' adding the bad file -> A is taken out. Example 2: one branch holds A and B, cut from a broken main that was fixed afterwards -> B is taken out; ran: scratch repos, jaira ship test s1 --base main --find (both reproduced; merge-commit case: read)
- **2026-12-31 06:00 · Sascha** — bughunt: change: blocker: internal/cli/ship_run.go:92 (shipNote, called at :286) - class: filed (logbook) members are counted as members but take no note and cannot be written; example: both tickets done and filed before 'ship test' -> the suite runs green, exit 3 ship_filed, nothing recorded, each rerun runs the whole suite again and pr-gate --merge stays ship_untested for good. Same class: writeShip uses s.Load, so --find (ship_run.go:398) or depart (:358) fails 'not found' after the suites when the unit or a dependent is filed; ran: jaira logbook A, B; jaira ship test s1 --base main; jaira roles pr-gate --merge main (exit 3, 3); writeShip part: read
- **2026-12-31 06:00 · Sascha** — bughunt: change: blocker: core/gitrepo/trial.go:176 - class: the .jaira exclusion is anchored at the repository root (':(exclude,top).jaira'), so with a board in a subdirectory its ticket files count as code; example: board in proj/, ship test green, then a commit of proj/.jaira/tickets -> pr-gate --merge refuses ship_untested (the same steps with the board at the root pass); ran: scratch repo with board in proj/, jaira roles pr-gate --merge main (exit 0 before the ticket commit, 3 after)
- **2026-12-31 06:00 · Sascha** — bughunt: change: internal/cli/ship_run.go:131 - class: no signal handling, so the deferred cleanup never runs when the run is interrupted; example: Ctrl-C or a killed job during the suite leaves a registered detached worktree and the jaira-ship-test-* checkout in TMPDIR, one full copy of the repository per interrupted run; ran: timeout -s INT 3 jaira ship test s1 with suite 'sleep 8', then git worktree list (the tree is still there)
- **2026-12-31 06:00 · Sascha** — bughunt: change: internal/cli/ship_run.go:40 - class: an empty .jaira/ship-tests is read as off, though core/ship/config.go:27 says such a file is refused; example: a committed 0-byte file (or FileAt failing) -> ship test says ship_tests_off and pr-gate --merge/--land merge untested; read
- **2026-12-31 06:00 · Sascha** — bughunt: change: internal/cli/ship_run.go:419 (and ridesAlong :373) - class: the advice 'revert them there first' cannot clear what it complains about, since Added and pr-gate go by commit subjects in base..head; example: after reverting the removed ticket's commit on the shared branch, depart still refuses 'cannot leave without it' and pr-gate --merge still lists that ticket as pending; read
- **2026-12-31 06:00 · Sascha** — hunt report: 6 findings, all change (3 blockers), notes on 3777YG | read whole: internal/cli ship*.go, roles.go pr-gate part, core/gitrepo trial.go combine.go git.go, core/ship, the two role texts and docs as a diff; the rest of package cli only where called | not checked: behaviour under the queue memory limit (a tool that exits 1 when its child is OOM-killed would count as red), two ship test runs at once
- **2026-12-31 06:00 · Sascha** — bughunt: done at 9e2693914 - first hunt, 6 findings (6 change, 3 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitrepo/trial.go core/release/notes/3777YG.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/ship/config.go core/ship/config_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/roles.go internal/cli/ship.go internal/cli/ship_deliver.go internal/cli/ship_run.go internal/cli/ship_run_test.go
- **2026-12-31 06:04 · Sascha** — fixed all 6 hunt findings at the cause: probes are now the red head minus later units (base, unnamed commits and merge resolutions identical in every probe); green run also kept in refs/jaira-green/ of the clone; filed tickets named, not written; SameCode excludes the board's own .jaira wherever the board is; empty ship-tests refused; interrupt removes the checkout; advice says drop, not revert. Edge left: two 'ship test' at once, the loser gets git's raw update-ref message (exit 1, nothing lost).
- **2026-12-31 06:12 · Sascha** — waiting: bug hunter, fix check (background agent, sonnet) since 06:12
- **2026-12-31 06:15 · Sascha** — bughunt: change: blocker: internal/cli/ship_run.go:35 - class: git ls-tree run with -C in a subdirectory filters by that directory, so shipOn (FilesAt -> ls-tree rev:./.jaira) is always false for a board in a subdirectory of the repo; example: board in proj/, ship-tests committed on main: "jaira ship test s1 --base main" exits 3 ship_tests_off, and shipTested (roles pr-gate --merge/--land) lets an untested shipment through; cat-file (FileAt) still finds the file, so this round brought it in. FilesAt itself (core/gitrepo/named.go:169) has the flaw, shipOn is its only caller. ran: built binary, same setup at root works, in proj/ says "main holds no .jaira/ship-tests"
- **2026-12-31 06:15 · Sascha** — bughunt: change: blocker: internal/cli/ship_run.go:163-179 - class: jaira now catches SIGINT/SIGTERM during a suite run but never asks ctx.Err(), so an interrupted suite that exits 1..125 by itself counts as red and the command goes on; example: suite script with "trap 'exit 1' INT TERM", Ctrl-C during "ship test --find" on a probe: the next probe still runs and the good ticket is taken out of the shipment while the culprit stays. A plain "ship test" answers ship_red. ran: built binary, signal to the process group: 5 of 6 runs red instead of ship_suite_failed; with --find the wrong ticket lost ships-with
- **2026-12-31 06:15 · Sascha** — hunt report: 2 findings, both change and blockers, as notes on 3777YG | read as a diff since 9e2693914 with callers: core/gitrepo/trial.go, internal/cli/ship_run.go, internal/cli/ship_run_test.go, docs/COMMANDS.md | not run: the test suite; not checked: a --find where a member commit is already landed in the base under another hash
- **2026-12-31 06:15 · Sascha** — bughunt: done at 06088eec1 - fix check, 2 findings (2 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitrepo/trial.go core/release/notes/3777YG.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/ship/config.go core/ship/config_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/roles.go internal/cli/ship.go internal/cli/ship_deliver.go internal/cli/ship_run.go internal/cli/ship_run_test.go
- **2026-12-31 06:26 · Sascha** — waiting: go test core/gitrepo core/settings wintrap (heavy queue, background) since 06:26
