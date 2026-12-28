---
id: 01MAY96P52Z13MG9ZBH18TC0RA
title: "Tests-Modus 'ci': die ganze Suite laeuft nur in der CI des Pull Requests"
status: testing
ready: true
creator: alex
assignee: Sascha
goal: Ein Projekt mit CI laesst die ganze Testsuite nur dort laufen; auf dem eigenen Rechner laufen nur die Tests der Aenderung.
context: |-
  Wunsch von Alex am 2026-12-28: der Modus, den das Board von jaira schon so benutzt, soll allgemein erlaubt sein, um Zeit zu sparen.
  Heute kennt .jaira/tests zwei Werte: 'all' (Vorgabe) und 'affected'. Auch bei 'affected' laeuft die ganze Suite noch einmal lokal, vor der letzten Abnahme oder vor dem Pull Request (jaira-role-pr); die CI laesst sie danach noch einmal laufen.
  Hier entscheidet der Teamlead das von Hand und sagt es jedem Worker und Reviewer einzeln. Am 2026-12-28 wartete ein Review rund 50 Minuten in der Schlange auf einen Lauf, den die CI ohnehin macht (M822AE).
definition-of-done: "'.jaira/tests' kennt 'ci': lokal laufen nur die Tests der Aenderung und .jaira/tests-always, die ganze Suite nur in der CI des Pull Requests; 'all' und 'affected' bleiben wie sie sind; Test"
tags:
  - gates
  - roles
blocked-by: []
related:
  - 01M5MNX3NGYBHKCQ2YBQ4N1B66
  - 01MAY8X26VZYCYV52FXF52P4MZ
commits: []
created-at: 2026-12-28T12:15:02Z
updated-at: 2026-12-28T19:22:38Z
updated-by: Sascha
claimed-by: NX2CFP-15785
claimed-at: 2026-12-28T19:14:50Z
executed-by: opus-5-6 medium
outcome-what: "New value 'ci' for .jaira/tests ('ci 10m' sets the time per package), set with 'jaira roles tests' or the settings screen; roles and lanes run only the tests of the change; 'jaira roles pr-gate --merge' and land.sh refuse until the pull request's CI is green for the checked-out commit and name the red tests"
outcome-why: The whole suite ran here and again in the CI; workers and reviewers waited up to 50 minutes in the queue for a run the CI makes anyway
outcome-resolves: "A board with a CI leaves the whole suite to it, and only the tests of the change run on the own machine"
review-summary: none
review-gaps: "folded the three copies of 'mode, tests-always, limit, rule' (show --for-lane, roles list, roles tests) into settings.TestsHere; left: the settings screen writes 'ci' without the time, so stepping round resets a 'ci 10m' to 5m"
---

# Tests-Modus 'ci': die ganze Suite laeuft nur in der CI des Pull Requests

## Definition of Done

- [x] '.jaira/tests' kennt 'ci': lokal laufen nur die Tests der Aenderung und .jaira/tests-always, die ganze Suite nur in der CI des Pull Requests; 'all' und 'affected' bleiben wie sie sind; Test
  proof: core/settings/settings.go TestsIn/TestsRule; TestTestsRuleLeavesTheWholeSuiteToTheCI, TestRolesTestsSetsTheMode; all/affected: TestTestsForReadsTheBoardAndNamesAWrongValue
- [x] testing, review, Worker, Dispatcher, Tester, PR- und Teamlead-Rolle starten unter 'ci' nie die ganze Suite und warten nicht auf sie; auch kein Paket, das allein laenger als eine einstellbare Zeit braucht
  proof: TestPromptsFollowTheBoardsTestsRule (part tests: ci) over 6 roles and the lanes testing, review, optimize; time per package: 'ci 10m', TestTestsCINeedsACIForPullRequests
- [x] Ein DoD-Punkt, der die ganze Suite verlangt, haelt das Ticket vor signoff nicht auf; signoff zeigt 'ganze Suite: laeuft in der CI'
  proof: core/lane/builtin/27-testing.md pass 1 and 40-review.md tick/accept the item with proof 'whole suite: runs in CI'; jaira-role-signoff/SKILL.md check 'tests' shows the same words
- [x] Gemergt wird unter 'ci' nur, wenn die CI fuer genau den letzten Commit gruen ist; rot haelt den Merge auf und nennt den Test; Test
  proof: internal/cli/roles_tests.go ciHoldsMerge; TestPRGateMergeWaitsForTheCIUnderTestsCI, TestFailedTestsNamesTheRedJobsAndTheirTests, TestLandMergesOnlyWhereTheBoardLetsIt/tests_ci_*
- [x] Hat das Repo keine CI fuer Pull Requests, sagt jaira das und nimmt 'affected'; Test
  proof: core/settings/testsci.go PullRequestCI, TestsFor; TestTestsCINeedsACIForPullRequests; validate: TestRolesTestsSetsTheMode
- [x] Der Modus ist auf der Settings-Seite des Boards und mit einem Befehl zu setzen, nicht nur in der Datei
  proof: jaira roles tests ci: TestRolesTestsSetsTheMode; settings row 'Tests in the lanes': TestSettingsEnterSwitchesTheTests
- [x] core/shipped/shipped.sha256 stimmt; docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: TestEveryInstalledFileIsAShippedVersion; docs/COMMANDS.md 'Which tests the lanes run'; core/release/notes/8TC0RA.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 19:14 · Sascha** — parent session: ticket
- **2026-12-28 19:16 · Sascha** — decisions the ticket left open, settled by the worker (say so if one is wrong): (1) the time limit rides in the same line: 'ci' or 'ci 10m', default 5m - one file, no second setting. (2) command: 'jaira roles tests [all|affected|ci] [--limit 10m]', beside 'roles list', which already shows it. (3) 'has CI for pull requests' = a workflow under .github/workflows triggered by pull_request(_target) incl. synchronize (types: [closed] alone is none), or a .gitlab-ci.yml; without one, or with .jaira/pr none (no pull request at all), affected applies and roles list, the lane payload, validate and the settings row say why. (4) a DoD item asking for the whole suite is TICKED under ci with the proof 'whole suite: runs in CI', because otherwise done needs --force while the CI only starts with the pull request; the merge gate is what holds it. (5) the merge gate is 'jaira roles pr-gate --merge': .jaira/tests read as the base holds it, CI of the pull request green and its head == HEAD. A person merging on the forge by hand is not held by jaira.
- **2026-12-28 19:21 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 19:22 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 19:22 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
