---
id: 01MAM37K4EBQ8HXS7EQ26Z68HG
title: "Board-Einstellung: in den Lanes nur betroffene Tests, die ganze Suite einmal vor dem PR"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "Jedes Board kann waehlen, ob ein Worker im Ticket sofort alle Tests laufen laesst oder nur die betroffenen und die ganze Suite einmal am Ende; kein Test faellt weg."
context: |-
  Heute verlangt die Testing-Lane in der ersten Runde die ganze Suite (core/lane/builtin/27-testing.md:54, gleich in .jaira/lanes/testing.md).
  Mehrere Worker auf einem Rechner blockieren sich damit gegenseitig: am 2026-12-24 lief eine Suite unter Last 33 Minuten und lief in ihre Zeitgrenze.
  4N1B66 (Berk) wollte die Regel fest in die Lane schreiben; sein Code ist auf keinem Remote. Berk am 2026-11-03: die ausgelieferte Lane bleibt, jedes Team entscheidet selbst, wie es testet; nur dieses Board bekommt die Regel.
  Alex am 2026-12-24: als Einstellung fuer alle, Vorgabe wie heute.
definition-of-done: "Eine Einstellung in einer Board-Datei unter .jaira, mit dem Code geteilt: 'alles sofort' (Vorgabe, Verhalten wie heute) oder 'nur betroffene, alles am Ende'; ein falscher Wert wird gemeldet; Test (decision Alex 2026-12-24)"
tags:
  - gates
blocked-by: []
related: []
follows: 01M5MNX3NGYBHKCQ2YBQ4N1B66
commits:
  - 14b40310e692f9a57d15b2bafc3264a79790e358
  - 74483725ac26232ac3d3b6cd444b7caf012f6cda
  - b08d3fc38bbb6a9fa7a47dd278fcb846178dee67
  - 702bc0fa947f523e4967add6b7747a0ef23a472b
  - 5cfe96f6b49df3a9f0cfbba062cadea767e730cd
created-at: 2026-12-24T13:18:16Z
updated-at: 2026-12-24T18:44:52Z
updated-by: Sascha
claimed-by: NVV6MG-3495575
claimed-at: 2026-12-24T15:51:41Z
outcome-what: "A board file .jaira/tests (all, the default, or affected) decides which tests the lanes run, and .jaira/tests-always names quick repository-wide checks every ticket runs under affected; show --for-lane and roles list carry it as tests, tests_rule, tests_source; validate warns on a wrong value; S switches it; testing, optimize and review lanes and six roles follow it; this board is set to affected with two quick checks"
outcome-why: "Every worker ran the whole suite in its first testing round, so several on one machine blocked each other"
outcome-resolves: "Each board chooses; under affected the one whole run is jaira-role-pr's or the teamlead's before a person accepts the last ticket, and nobody reports finished without it or a green CI, so no test is dropped"
review-summary: "Delta review from 702bc0fa9: one condition added to the jaira-role-pr text, its test and its checksum. On a stack, the noted green run of the top branch now counts for a lower branch only when the top branch holds that lower branch's head. So a fix made on the lower branch and not yet merged upwards no longer passes as tested. jaira-role-signoff already had the same condition. The rest is unchanged and was read whole at b08d3fc38: .jaira/tests chooses between the whole suite in every ticket (default) and only the affected tests plus the quick checks in .jaira/tests-always, with one whole run before the last acceptance."
round: 5
back-from: signoff
back-by: person
back-count: 1
review-gaps: "note: limit: the whole suite has not run on this branch; under tests: affected it is due once, before a person accepts the last ticket"
test-verdict: "pass: at 5cfe96f6b, one condition in a role text: core/role subset, core/shipped and both tests-always checks RC=0; the change writes nothing at run time; DoD 6 left for the person; whole suite: not run yet, the teamlead runs it on 5cfe96f6b"
hunt-verdict: "pass: stop-after-fix, no hunt in round 5"
review-verdict: "accept: the one-line fix closes the last edge, no blocker, no edge left; the whole suite is still due before the acceptance"
review-round: 5
review-verdict-gaps: "note: limit: the whole suite has not run on this branch; under tests: affected it is due once, before a person accepts the last ticket"
review-check: |-
  1. In a checkout of the branch feat/6z68hg run: go run ./cmd/jaira  - the board opens
  2. Press S  - the Settings screen opens
  3. Press j until the row 'Tests in the lanes' is marked  - beside the name it reads: affected — from .jaira/tests, shared with the board
  4. Press enter  - it now reads: all — the default
  5. Press enter again  - it reads affected again, with the same source as in step 3
  6. Judge whether value and source are easy to read beside the name  - this is the open item 'seen by a person'
  7. Press esc, then q, and run: git status --short .jaira/tests  - it prints nothing, the file is as before
  8. Run: go run ./cmd/jaira roles list  - one line starts with: tests: affected
  9. Run: grep -n -A3 'whole suite: green at' core/role/builtin/jaira-role-pr/SKILL.md  - the first hit says: on a lower branch of a stack, the top branch in place of HEAD, and only where HEAD is an ancestor of it
stop-after-fix: "true"
---

# Board-Einstellung: in den Lanes nur betroffene Tests, die ganze Suite einmal vor dem PR

## Definition of Done

- [x] Eine Einstellung in einer Board-Datei unter .jaira, mit dem Code geteilt: 'alles sofort' (Vorgabe, Verhalten wie heute) oder 'nur betroffene, alles am Ende'; ein falscher Wert wird gemeldet; Test (decision Alex 2026-12-24)
  proof: core/settings/settings.go TestsFor; TestTestsForReadsTheBoardAndNamesAWrongValue, bad_tests in internal/cli/validate.go
- [x] jaira show --for-lane testing sagt dem Worker, welche der beiden Regeln gilt; Lane- und Rollentexte (worker, dispatcher, tester) folgen ihr; Test
  proof: TestLanePayloadAndRolesListCarryTheBoardsTestsRule, TestPromptsFollowTheBoardsTestsRule
- [x] Bei 'alles am Ende' ist festgelegt, wer die ganze Suite wann startet: einmal ueber den letzten Stand des Branches oder Stapels, vor dem PR; ohne diesen gruenen Lauf oder eine gruene CI meldet niemand fertig, und ein DoD-Punkt 'ganze Suite gruen' bleibt bis dahin offen; Test
  proof: core/settings/settings.go TestsRule, jaira-role-pr/SKILL.md steps 3-4; TestTestsRuleSaysWhoRunsTheWholeSuite
- [x] Dieses Board stellt auf 'nur betroffene, alles am Ende'
  proof: .jaira/tests
- [x] Im Einstellungsbildschirm (S) umschaltbar; docs und core/release/notes/<ID>.md
  proof: TestSettingsEnterSwitchesTheTests; docs/COMMANDS.md 'Which tests the lanes run'; core/release/notes/6Z68HG.md
- [x] seen by a person: board, S, row 'Tests in the lanes': enter switches between all and affected, value and source stand readable beside it
  proof: seen by Sascha in the cockpit
- [x] Auch bei 'nur betroffene' laufen in jedem Ticket die schnellen Pruefungen ueber das ganze Repository, die ein Board dafuer nennt; dieses Board nennt internal/wintrap und TestEveryInstalledFileIsAShippedVersion; und die ganze Suite laeuft, bevor eine Person das letzte Ticket des Stapels annimmt; Test
  proof: .jaira/tests-always; core/settings/settings.go TestsAlways and TestsRule; TestTestsAlwaysAreInTheAffectedRule, TestTestsRuleSaysWhoRunsTheWholeSuite, TestPromptsFollowTheBoardsTestsRule

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-24 14:29 · Sascha** — teamlead 2026-12-24, rules on this server: on upstream/master, alone. WCTRBP (feat/wctrbp) and DPRT1V (feat/dprt1v) change the same role texts (jaira-worker, jaira-dispatcher, jaira-teamlead) for the queue: keep your lines there few and in their own paragraph, so the branches merge. Look first how .jaira/pr and .jaira/land hold a board's choice and do it the same way. Work by the new rule yourself already: tests of what the change touches, no whole suite; the teamlead runs that once before the pull request. Push to origin (the fork) after every commit, never to upstream; no pull request. Small runs through 'heavy --small', heavy ones through 'heavy'; TMPDIR=$HOME/.cache/go-tmp; never a test binary built under another name (XP80GG); afterwards look with pgrep for leftovers of your own. Leave jaira-web (7420), jaira-web-preview (7421), ~/.cache/jaira-preview and ~/.jaira alone; own JAIRA_HOME for tests. Never install into ~/.local/bin.
- **2026-12-24 14:30 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 14:31 · Sascha** — decision (worker 2026-12-24): .jaira/tests, one line, 'all' (default, as today) or 'affected'; read off the checkout's disk like .jaira/release, not off the base, because it only says how a lane tests. The rule sentence lives once in core/settings and is carried as tests/tests_rule/tests_source by 'show --for-lane' and 'roles list'; lane and role texts point at it, so a board with its own testing lane gets it too. A wrong or unreadable value falls back to all and is named in tests_source. The one whole run is jaira-role-pr step 3, which already ticks the open suite items (step 4).
- **2026-12-24 14:58 · Sascha** — critique: core/lane/builtin/26-optimize.md: under tests: all the rule speaks of rounds of testing, so 'the tests tests_rule names' leaves optimize without an answer and changes the default; keep 'run the tests' and add only the affected case
- **2026-12-24 15:08 · Sascha** — bughunt: change: core/settings/settings.go SetBoardTests (os.WriteFile) - class: a shared board file truncated and rewritten in place, so a parallel reader or a crash/full disk halfway sees an empty file; same pattern older in SetBoardChatModel; example: S writes affected again or over an old value while a worker runs show --for-lane: the worker reads "all - .jaira/tests is there but says nothing" and starts the whole suite; ran: scratch go test in core/settings, writer loop beside TestsFor: 15389 of 25943 reads wrong; fix: ticket.WriteAtomic, which settings.Update already uses. Edge: the window is one write long and the file is written rarely
- **2026-12-24 15:08 · Sascha** — bughunt: change: core/settings/settings.go TestsRule - class: two shipped texts answer "who runs the whole suite" differently; example: under affected tests_rule says jaira-role-pr runs it "or whoever pushes that branch in its place", while jaira-worker/SKILL.md "Which tests you run" says never, "not before a push", and jaira-dispatcher/SKILL.md "Before anything is pushed" gives it to jaira-role-pr alone; a worker that pushes the branch gets both and either starts the suite the setting is there to avoid or leaves it to nobody; read. Edge: it is still reported as "not run yet"
- **2026-12-24 15:08 · Sascha** — bughunt: change: core/role/builtin/jaira-role-pr/SKILL.md steps 3-4 - class: a proof that names a commit the run did not cover; example: a stack, role started on the lower branch: step 3 now sends the run to the top branch, step 4 still ticks with "exit 0 at $(git rev-parse --short HEAD)", the HEAD of the lower branch, on which the suite never ran, and a fault in the lower one that the upper one repairs stays hidden; read. Fix: name the commit the suite ran on. Edge
- **2026-12-24 15:08 · Sascha** — bughunt: change: core/role/builtin/jaira-role-signoff/SKILL.md "DoD" and jaira-role-tester/SKILL.md "On a jaira board" - class: roles that read or tick definition-of-done items were not told of the item affected leaves open on purpose; examples: signoff names only "seen by a person:" as no missing work, so an open "whole suite green" item reads as missing work, and its accept line passes it with --force without naming it; tester may tick an item that is literally "tests pass" after a run of the affected tests only; read. Edge
- **2026-12-24 15:08 · Sascha** — hunt report: 4 findings, all change, no blocker, all as notes on 6Z68HG | read whole: core/settings/settings.go, internal/tui/settings.go, internal/cli/validate.go, the testing lane, jaira-role-tester; read in part, around the change and its callers: internal/cli/flow.go, internal/cli/roles.go, the optimize and review lanes, the other role texts, tests, docs | could not check: the three text findings are read, no agent was run against them; internal/shipped .gz not unpacked. The hunter ran jaira show before reading its skill and so saw the goal, outcome and notes: this read was not blind
- **2026-12-24 15:08 · Sascha** — bughunt: done at 74483725a - 4 findings (4 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/optimize.md .jaira/lanes/review.md .jaira/lanes/testing.md .jaira/tests core/lane/builtin/26-optimize.md core/lane/builtin/27-testing.md core/lane/builtin/40-review.md core/release/notes/6Z68HG.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/testsrule_test.go core/settings/settings.go core/settings/settings_test.go core/shipped/lanes/optimize.6bba336cbefb1186.md.gz core/shipped/lanes/optimize.f340d8a1beee6163.md.gz core/shipped/lanes/review.1322acc2cc0597a6.md.gz core/shipped/lanes/testing.87df458b43a1e733.md.gz core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/flow.go internal/cli/roles.go internal/cli/testsrule_test.go internal/cli/validate.go internal/tui/settings.go internal/tui/settings_test.go
- **2026-12-24 15:16 · Sascha** — testing: class: a fault outside the touched packages stays unseen until after acceptance; example: DoD 7; fix: .jaira/tests-always, one command per line, a file of its own beside tests (like pr-when beside pr) so the S switch never has to keep foreign lines; carried inside tests_rule; whole suite before a person accepts the last ticket
- **2026-12-24 15:32 · Sascha** — round 2: all four hunt findings closed: WriteAtomic (chat model too), one answer to who runs the suite (jaira-role-pr or the teamlead, never a worker), the proof names the commit the suite ran on, signoff and tester know the open item. The whole run leaves 'whole suite: green at <sha>' on the tickets, because signoff otherwise only knows CI
- **2026-12-24 15:33 · Sascha** — waiting: bug hunt round 2 (background agent) since 15:33
- **2026-12-24 15:50 · Sascha** — bughunt: change: core/role/builtin/jaira-role-pr/SKILL.md:356-359 - class: the suite runs on a stack's top branch, but its green note is checked against the HEAD of whichever branch is read; also jaira-role-signoff/SKILL.md:120-122; example: stack low <- top, note 'whole suite: green at <top>' on every ticket: on low 'git diff --quiet <top> HEAD' exits 1, because top holds more code, so jaira-role-pr runs the whole suite again for each lower branch and signoff shows its tests as ? although top is green; ran: the shipped git diff line in a scratch repository (top: exit 0, low: exit 1). Fix: for a stack compare <sha> with the head of the top branch, in both files. Edge: costs extra runs, never lets an untested state through
- **2026-12-24 15:50 · Sascha** — hunt report: 1 finding, change, edge, no blocker, as a note on 6Z68HG | read as a diff since 74483725a: all listed files; new and read whole: .jaira/tests-always; the two new shipped .gz not unpacked; read around the change: jaira-role-pr, jaira-role-signoff | green: both .jaira/tests-always commands, core/role TestsRule|Shipped, internal/cli BoardsTestsRule, core/settings Tests|ChatModel. Could not check: core/role as a whole package, stopped by me after 9 minutes under load, no result; the finding was shown with git, no agent was run against the role texts. Not blind: I ran the full jaira show before reading the skill and saw goal, outcome and notes
- **2026-12-24 15:50 · Sascha** — bughunt: done at b08d3fc38 - 1 findings (1 change, 0 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/optimize.md .jaira/lanes/review.md .jaira/lanes/testing.md .jaira/tests .jaira/tests-always core/lane/builtin/26-optimize.md core/lane/builtin/27-testing.md core/lane/builtin/40-review.md core/release/notes/6Z68HG.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-role-signoff/SKILL.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/testsrule_test.go core/settings/settings.go core/settings/settings_test.go core/shipped/lanes/optimize.6bba336cbefb1186.md.gz core/shipped/lanes/optimize.f340d8a1beee6163.md.gz core/shipped/lanes/review.0083dd5e85fbe750.md.gz core/shipped/lanes/review.1322acc2cc0597a6.md.gz core/shipped/lanes/testing.87df458b43a1e733.md.gz core/shipped/lanes/testing.fff1a51dab952fca.md.gz core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/flow.go internal/cli/roles.go internal/cli/testsrule_test.go internal/cli/validate.go internal/tui/settings.go internal/tui/settings_test.go
- **2026-12-24 15:51 · Sascha** — waiting: review (fresh agent, run-lane.sh) since 15:51
- **2026-12-24 15:55 · Sascha** — review: ran green at b08d3fc38: core/settings, core/lane, core/board, core/shipped, core/validate, internal/wintrap; core/role -run 'TestsRule|Shipped' and the shipped-version check; internal/tui -run Settings; internal/cli -run 'TestsRule|Validate'; go vet of the four touched packages. A binary built from the branch gives tests, tests_rule and tests_source for this board. Not seen: the S screen live (no tmux here, a pty script got no keys through), only its test. Whole suite: not run, as the board's rule says
- **2026-12-24 15:55 · Sascha** — review: done at b08d3fc38
- **2026-12-24 15:55 · Sascha** — review: fix-now: (1) jaira-role-pr step 3 and jaira-role-signoff tests check: on a stack compare the green commit with the head of the top branch; (2) jaira-teamlead 'The whole suite, once': after a run of its own also tick the items that waited for it
- **2026-12-24 15:56 · Sascha** — stop-after-fix set by the worker: two fix-now lines in role texts, no code
- **2026-12-24 16:00 · Sascha** — waiting: review round 2 (fresh agent, run-lane.sh) since 16:00
- **2026-12-24 16:01 · Sascha** — review: delta since b08d3fc38; ran green at 702bc0fa9: core/shipped, core/settings, internal/wintrap, core/role -run 'TestsRule|Shipped' (holds the shipped-version check). Whole suite not run, as the board's rule says
- **2026-12-24 16:01 · Sascha** — review: done at 702bc0fa9
- **2026-12-24 16:02 · Sascha** — report: a board chooses in .jaira/tests whether its lanes run the whole suite (default) or only the affected tests plus the quick checks of .jaira/tests-always; this board is set to affected | signoff, context 230k of 1000k, cache warm while it works and 60 min after its last answer | open: whole suite: not run yet (teamlead, before the acceptance); DoD 6 for the person, page https://claude.ai/artifact/P9Dfd9cNf7VNWxDZjVYVDD; one edge note: jaira-role-pr on a lower stack branch should also ask that HEAD is an ancestor of the top branch, else an unmerged fix counts as tested
- **2026-12-24 16:03 · Sascha** — teamlead 2026-12-24: sent back for one line only: jaira-role-pr/SKILL.md:356-359 gets the condition signoff already has (the lower branch's head is an ancestor of the top branch), else an untested fix counts as tested. Then stop-after-fix, no new hunt; the teamlead runs the whole suite over that commit.
- **2026-12-24 16:10 · Sascha** — waiting: review of the one-line delta (fresh agent, run-lane.sh) since 16:10
- **2026-12-24 16:27 · Sascha** — review: delta since 702bc0fa9; ran green at 5cfe96f6b: core/role -run 'TestsRule|Shipped' (holds the shipped-version check), core/shipped, core/settings, internal/wintrap. Whole suite not run, as the board's rule says
- **2026-12-24 16:27 · Sascha** — review: done at 5cfe96f6b
- **2026-12-24 16:28 · Sascha** — report: jaira-role-pr counts a green run on the top branch for a lower one only when the lower branch's head is an ancestor of it; no edge left | signoff, context 260k of 1000k, cache warm while it works and 60 min after its last answer | open: whole suite on 5cfe96f6b (teamlead, before the acceptance); DoD 6 for the person, page https://claude.ai/artifact/P9Dfd9cNf7VNWxDZjVYVDD
- **2026-12-24 17:12 · Sascha** — whole suite (teamlead 2026-12-24): go test -race ./... on 5cfe96f6b, 38 packages green, core/role red only in TestServerWatchLeavesTheTicketFileWhereItIsNotInTheWay (2 of 6 cases, a fixed 3 s window, known as FSMPVV, red on master too under load). The same test alone on the same commit, without -race: all 6 green. So no failure of this change; not one single green run.
- **2026-12-24 17:28 · Sascha** — Accepted from signoff: angenommen:
- note: limit: the whole suite has not run on this branch; under tests: affected it is due once, before a person accepts the last ticket
- **2026-12-24 17:29 · Sascha** — cockpit: accepted by the person, signoff -> done
