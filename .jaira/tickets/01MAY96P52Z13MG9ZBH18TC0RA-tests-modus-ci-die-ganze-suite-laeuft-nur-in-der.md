---
id: 01MAY96P52Z13MG9ZBH18TC0RA
title: "Tests-Modus 'ci': die ganze Suite laeuft nur in der CI des Pull Requests"
status: critique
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
updated-at: 2026-12-28T19:28:29Z
updated-by: Sascha
claimed-by: NX2CFP-15785
claimed-at: 2026-12-28T19:14:50Z
executed-by: opus-5-6 medium
outcome-what: "New value 'ci' for .jaira/tests ('ci 10m' sets the time per package), set with 'jaira roles tests' or the settings screen; roles and lanes run only the tests of the change; 'jaira roles pr-gate --merge' and land.sh refuse until the pull request's CI is green for the checked-out commit and name the red tests"
outcome-why: The whole suite ran here and again in the CI; workers and reviewers waited up to 50 minutes in the queue for a run the CI makes anyway
outcome-resolves: "A board with a CI leaves the whole suite to it, and only the tests of the change run on the own machine"
review-summary: none
review-gaps: "folded the three copies of 'mode, tests-always, limit, rule' (show --for-lane, roles list, roles tests) into settings.TestsHere; left: the settings screen writes 'ci' without the time, so stepping round resets a 'ci 10m' to 5m"
test-verdict: "pass: vet and the affected packages green (settings, pr, gitrepo, lane, shipped, release, wintrap, tui Settings, cli Roles|PRGate|LanePayload|Validate|PR|Update|Lanes with -race; core/role whole), RC=0 each; scratch board: ci without a CI applies as affected and says so, with one it applies, wrong value exits 2, read-only .jaira exits 1 with the file unchanged, two writers leave one whole value and no temp file; pr-gate --merge without origin exits 3. whole suite: not run yet. Not tried: a real pull request on a forge (gh and glab are stubs in the tests)"
hunt-verdict: "fail: 4 change findings at 10937666b, 2 blockers: GitLab CI state not tied to the commit; a CI file that cannot test this pull request counts as one"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
  proof: internal/cli/roles_tests.go ciHoldsMerge; TestPRGateMergeWaitsForTheCIUnderTestsCI, TestGitLabCIIsTheHeadCommitsOwn, TestFailedTestsNamesTheRedJobsAndTheirTests, TestLandMergesOnlyWhereTheBoardLetsIt/tests_ci_*
- [x] Hat das Repo keine CI fuer Pull Requests, sagt jaira das und nimmt 'affected'; Test
  proof: core/settings/testsci.go PullRequestCI (forge, branch, filters), TestsFor; TestTestsCINeedsACIForPullRequests, TestPullRequestCIAsksForTheForgeAndTheBranch; validate: TestRolesTestsSetsTheMode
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
- **2026-12-28 19:24 · Sascha** — waiting: bug hunt (background agent) since 20:24
- **2026-12-28 19:24 · Sascha** — bughunt: change: blocker: internal/cli/roles_tests.go:109-124 (with core/pr/gitlab.go:19-29, 336 fromGitLab) - class: on GitLab the CI state is not tied to the commit the gate compares; HeadSHA is the merge request sha, CI is head_pipeline.status, and head_pipeline.sha is never read. GitLab sets head_pipeline when a pipeline is created, so after a push whose pipeline is not created yet, or never is ([skip ci], workflow rules), the answer still carries the pipeline of the older commit. Example: sha NEWNEW with head_pipeline {sha OLDOLD, status success} is read as CI success for NEWNEW, so pr-gate --merge under ci lets an untested commit through; an old red one is named as red for the new commit (core/pr/failed.go:112 takes the same pipeline). gitlab.go is older, but only the new gate rests on "green for exactly this commit". Careful in the fix: a merged-results pipeline has the sha of the merge commit, not of the branch. ran: scratch test with pr.Read and that glab answer (prints ci success for NEWNEW); how GitLab itself updates head_pipeline is known behaviour, not tried live
- **2026-12-28 19:25 · Sascha** — bughunt: change: blocker: core/settings/testsci.go:26-84 - class: a CI file counts as "tests every pull request here" although it cannot test this one, so ci applies instead of affected and nobody is told. Ran PullRequestCI, all true: (a) on: pull_request_target alone, a labeler for example - it checks out the base by default, its green check is the whole rollup, the gate opens and the whole suite ran nowhere; (b) .gitlab-ci.yml in a repository on GitHub, or .github/workflows in one on GitLab (the forge is never asked) - nothing ever runs, every merge ends in ci_none; (c) pull_request with branches: [release] while the pull requests go to master - ci_none for ever; (d) pull_request with paths: [docs/**] or paths-ignore - ci_none for every pull request outside the filter, with no way out named. (a) is the wrong result, (b)-(d) hold a merge no CI will ever release. A workflow that runs on pull_request but holds no tests cannot be told apart by jaira; that part is a limit. ran: scratch test over PullRequestCI with these files
- **2026-12-28 19:25 · Sascha** — bughunt: change: internal/cli/roles_tests.go:80-84 - class: the lanes read .jaira/tests off the disk (core/settings/settings.go TestsFor), the merge gate off the base, and where only the disk says ci nothing says so; the lanes skip the suite and tick "whole suite: runs in CI", the gate does not look at the CI. Example: the branch that brings in ".jaira/tests ci" itself, or a file set and not committed: jaira show gives tests ci, and jaira roles pr-gate --merge master exits 0 without asking the forge. .jaira/land has a message for exactly this mismatch (roles.go, "says agent here, but not in ..."), tests has none. land.sh still waits for gh pr checks, a merge on the gate alone does not. ran: scratch test, .jaira/land agent and a pull_request workflow on master, SetBoardTests(ci) on disk: exit 0, "an agent may merge it"
- **2026-12-28 19:25 · Sascha** — bughunt: change: internal/tui/settings.go:243 - class: a step on the settings screen writes the mode without the time limit the file held, and the row does not say it is lost. Example: a board on "ci 10m": enter goes to all (file removed), two more go to affected and ci, which is now 5m for everybody on the board. read: switchTests drops the limit BoardTests returns and passes "" to SetBoardTests
- **2026-12-28 19:25 · Sascha** — hunt report: 4 findings, all change (2 blockers), as notes on 8TC0RA | read whole: core/pr (failed, pr, github, gitlab), core/settings (settings, testsci), core/gitrepo/named.go, internal/cli roles_tests, roles pr-gate, validate, internal/tui/settings.go, land.sh; read as a diff only: the rest of internal/cli/flow.go and roles.go, role and lane prompts, docs, tests, core/shipped | not checked: a live GitLab or GitHub, the packed files and hashes in core/shipped; the start of the ticket (goal, context, items) was seen by mistake before the role was loaded, the findings rest on the code
- **2026-12-28 19:25 · Sascha** — bughunt: done at 10937666b - 4 findings (4 change, 0 pre-existing) in 7 modules, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/optimize.md .jaira/lanes/review.md .jaira/lanes/testing.md core/gitrepo/named.go core/lane/builtin/26-optimize.md core/lane/builtin/27-testing.md core/lane/builtin/40-review.md core/pr/failed.go core/pr/failed_test.go core/release/notes/8TC0RA.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-role-signoff/SKILL.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-teamlead/scripts/land.sh core/role/builtin/jaira-worker/SKILL.md core/role/land_test.go core/role/testsrule_test.go core/settings/settings.go core/settings/settings_test.go core/settings/testsci.go core/shipped/lanes/optimize.c71146764fa923e2.md.gz core/shipped/lanes/review.cf56ab8f359384b4.md.gz core/shipped/lanes/testing.f8ad38aa71ad2b64.md.gz core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/flow.go internal/cli/roles.go internal/cli/roles_tests.go internal/cli/roles_tests_test.go internal/cli/testsrule_test.go internal/cli/validate.go internal/tui/settings.go internal/tui/settings_test.go
- **2026-12-28 19:25 · Sascha** — hunt correction: in the GitLab finding, fromGitLab is at core/pr/gitlab.go:180, not 336
- **2026-12-28 19:26 · Sascha** — bughunt: done at 10937666b - 4 findings (4 change, 0 pre-existing) in 7 modules, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/optimize.md .jaira/lanes/review.md .jaira/lanes/testing.md core/gitrepo/named.go core/lane/builtin/26-optimize.md core/lane/builtin/27-testing.md core/lane/builtin/40-review.md core/pr/failed.go core/pr/failed_test.go core/release/notes/8TC0RA.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-role-signoff/SKILL.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-teamlead/scripts/land.sh core/role/builtin/jaira-worker/SKILL.md core/role/land_test.go core/role/testsrule_test.go core/settings/settings.go core/settings/settings_test.go core/settings/testsci.go core/shipped/lanes/optimize.c71146764fa923e2.md.gz core/shipped/lanes/review.cf56ab8f359384b4.md.gz core/shipped/lanes/testing.f8ad38aa71ad2b64.md.gz core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/flow.go internal/cli/roles.go internal/cli/roles_tests.go internal/cli/roles_tests_test.go internal/cli/testsrule_test.go internal/cli/validate.go internal/tui/settings.go internal/tui/settings_test.go
- **2026-12-28 19:26 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 19:28 · Sascha** — round 2 fixes: (1) GitLab: a pipeline counts only when its sha is the head or a merge commit with the head as parent, else pending; 'jaira pr' reads it the same way. (2) a CI counts only when it is the forge's own and runs on pull_request for every change to the default branch: pull_request_target, 'paths' and other branches fall back to affected; paths-ignore counts, and ci_none names the way out. (3) the gate asks the CI when the base OR this checkout's board says ci. (4) the settings screen keeps 'ci 10m' over a whole round
- **2026-12-28 19:28 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
