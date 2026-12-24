---
id: 01MAM37K4EBQ8HXS7EQ26Z68HG
title: "Board-Einstellung: in den Lanes nur betroffene Tests, die ganze Suite einmal vor dem PR"
status: critique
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
commits: []
created-at: 2026-12-24T13:18:16Z
updated-at: 2026-12-24T14:59:54Z
updated-by: Sascha
claimed-by: NVV6MG-1346645
claimed-at: 2026-12-24T14:30:10Z
outcome-what: "A board file .jaira/tests (all, the default, or affected) decides which tests the lanes run; show --for-lane and roles list carry it as tests, tests_rule, tests_source; validate warns on a wrong value; S switches it; testing, optimize and review lanes and five roles follow it; this board is set to affected"
outcome-why: "Every worker ran the whole suite in its first testing round, so several on one machine blocked each other"
outcome-resolves: "Each board chooses; under affected the one whole run is jaira-role-pr's before the pull request, and nobody reports finished without it or a green CI, so no test is dropped"
review-summary: "core/lane/builtin/26-optimize.md: under tests: all the rule speaks of rounds of testing, so 'the tests tests_rule names' leaves optimize without an answer and changes the default; keep 'run the tests' and add only the affected case"
round: 2
back-from: critique
back-by: lane
back-count: 1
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
- [ ] seen by a person: board, S, row 'Tests in the lanes': enter switches between all and affected, value and source stand readable beside it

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
