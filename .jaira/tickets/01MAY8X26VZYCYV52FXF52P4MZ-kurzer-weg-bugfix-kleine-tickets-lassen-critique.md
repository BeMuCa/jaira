---
id: 01MAY8X26VZYCYV52FXF52P4MZ
title: "Kurzer Weg 'bugfix': kleine Tickets lassen critique, optimize und die Fehlersuche aus"
status: critique
ready: true
creator: alex
assignee: alex
goal: "Ein kleiner Bugfix kommt mit wenigen Schritten bis signoff; der Teamlead entscheidet das je Ticket, und jeder sieht, dass weniger geprueft wurde."
context: |-
  Wunsch von Alex am 2026-12-28: kleine Tickets brauchen nicht alle Lanes, der Teamlead darf auf Risiko springen. Den Weg unten hat Alex am selben Tag angenommen.
  Heute laeuft eine Aenderung von drei Zeilen durch fast dieselben Lanes wie ein grosses Feature. Auslassen kann man nur brainstorm und pre-process (requires-option in der Lane-Datei): sie laufen nur, wenn das Ticket sie ankreuzt.
  Kurzer Weg: in-progress mit Test, testing ohne Bughunt, review im frischen Agenten einmal, signoff, done. Es fallen weg: brainstorm, pre-process, critique, optimize, Bughunt. Die ganze Testsuite laeuft wie immer im Pull Request.
  Warum das Review bleibt: 1YAR2C war eine kleine Aenderung an einem Skript und brach Strg-C auf dem Mac (RNZ0DZ).
  Zu beachten: heute verlangen die Teamlead-Rolle, signoff und die Abnahme einen Bughunt auf dem letzten Commit; testing schuldet hunt-verdict.
definition-of-done: "Ein Ticket traegt den kurzen Weg als Feld, gesetzt bei 'jaira create' oder mit 'jaira set', mit einem Satz, warum das Risiko vertretbar ist; ohne Grund abgelehnt; Test"
tags:
  - lanes
  - roles
blocked-by: []
related:
  - 01MAY2VEW5YJZVR7CRYB868H39
  - 01M6PDEWCNE5PBHCX4EZE06PWN
  - 01M55VN02AXPN8W084A3VW1WB1
commits: []
created-at: 2026-12-28T12:09:47Z
updated-at: 2026-12-28T18:41:34Z
claimed-by: NVV6MG-1997986
claimed-at: 2026-12-28T16:43:26Z
updated-by: Sascha
executed-by: opus-5-6 medium
outcome-what: "Tickets carry short-path: bugfix with a reason; lane files say with bugfix-skips what it leaves out; next_lane, move, gate, board, TUI, web, cockpit and roles follow it. .jaira/bugfix holds the limit and the forbidden paths"
outcome-why: A three-line fix went through as many steps as a large one
outcome-resolves: "A small fix goes in-progress, testing without hunt, fresh review, signoff; it shows what was not checked and returns to the full path when it outgrows the limit or the review finds a blocker"
review-summary: "internal/cli/flow.go showForLane hands no lane red-test, and show, --json and the TUI sign-off do not print it: put it into the lane input on the short path and beside the short path rows"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Kurzer Weg 'bugfix': kleine Tickets lassen critique, optimize und die Fehlersuche aus

## Definition of Done

- [x] Ein Ticket traegt den kurzen Weg als Feld, gesetzt bei 'jaira create' oder mit 'jaira set', mit einem Satz, warum das Risiko vertretbar ist; ohne Grund abgelehnt; Test
  proof: internal/cli/setfields.go checkShortPath/settleShortPath, create.go; TestTheShortPathThroughTheCommands (refused without a reason, with an unknown word, with a reason alone)
- [x] next_lane, 'jaira move', das Cockpit und die Rollen folgen dem kurzen Weg; kein Gate verlangt etwas aus einer ausgelassenen Lane; Test
  proof: core/lane/next.go OnPath, core/gate/gate.go shortPathOwes; TestTheShortPathFollowsTheLaneFiles, TestTheShortPathIsWalkedInFull; roles jaira-worker, jaira-dispatcher; cockpit 'a ticket on the short path says so in the band'
- [x] Pflicht bleiben: ein Test, der ohne die Aenderung rot ist, das Review im frischen Agenten, die Definition of Done und signoff
  proof: core/gate/gate.go CodeNeedsRedTest, CodeShortPathJump; TestTheShortPathIsWalkedInFull, TestTheShortPathCannotLeaveOutTheReview
- [x] Board, TUI, Web, Cockpit, signoff und Abnahme zeigen 'bugfix' und was nicht geprueft wurde; ein fehlender Bughunt gilt dort nicht als Fehler
  proof: internal/tui TestAShortPathShowsEverywhere; web waiting.test.ts 'a ticket on the short path says what nobody checked'; cockpit test of the same name; roles jaira-role-signoff, jaira-role-acceptance
- [x] Nicht erlaubt, wenn die Aenderung Ticketdaten, Refs, Sperren, Schluessel oder Rechte beruehrt oder gewohntes Verhalten aendert; die Teamlead-Rolle nennt die Regel, ein Board kann Pfade dafuer in einer Datei nennen; Test
  proof: core/shortpath/shortpath.go Judge, .jaira/bugfix; TestJudge, TestAnUnreadableRuleIsAnError; jaira-teamlead 'A small fix may take the short path'. Paths are refused by jaira, 'changes usual behaviour' is judged by the teamlead and the review prompt
- [x] Wird die Aenderung groesser als die Grenze (Vorgabe 100 Zeilen ohne Tests und erzeugte Dateien, einstellbar) oder findet das Review einen Blocker, geht das Ticket auf den vollen Weg zurueck und sagt warum; Test
  proof: core/move/move.go LeavesShortPath; TestAnOutgrownChangeLandsOnTheFullPath, TestABlockerEndsTheShortPath, TestOutgrownMeasuresTheTicketsChange
- [x] Welche Lanes der kurze Weg auslaesst, steht in den Lane-Dateien des Boards; aeltere Boards laufen unveraendert weiter; Test
  proof: core/lane/builtin/*.md bugfix-skips; TestTheShortPathFollowsTheLaneFiles, TestABoardWithoutTheKeyHasNoShortPath, TestABoardWithoutBugfixSkipsRefusesTheShortPath
- [x] Die Teamlead-Rolle sagt, wann sie den kurzen Weg waehlt, zusammen mit der Modellwahl (868H39)
  proof: core/role/builtin/jaira-teamlead/SKILL.md 'Choose the model in the same step'
- [x] core/shipped/shipped.sha256 stimmt; docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: scripts/shipped-history.sh --check exit 0; docs/COMMANDS.md 'The short path for a small fix'; core/release/notes/52P4MZ.md
- [ ] seen by a person: '» bugfix' on a card and 'short path' / 'not checked' in the TUI's details and sign-off, and 'bugfix' in the cockpit's band and Acceptance pane

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] field short-path + short-path-why on the ticket: schema, create flags, set checks, validate, show
- [x] lane key bugfix-skips (lane | list of outputs) read by core/lane; OnPath, Next, gate and hunt read it; a review, person or terminal lane cannot be skipped
- [x] gate on the short path: red-test owed, no jump past an owed lane or the fresh review, hunt not asked for
- [x] core/shortpath: .jaira/bugfix (max-lines, never paths), measure the change with git; core/move leaves the path when it is too big, touches a named path or the review finds a blocker
- [x] show it: board card, TUI detail and sign-off, web, cockpit with light
- [x] lane prompts and roles: worker, dispatcher, teamlead, signoff, acceptance, bughunt; this board's lanes and .jaira/bugfix
- [x] docs/COMMANDS.md, release note, shipped.sha256; tests of what changed

## Progress
- **2026-12-28 16:43 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 16:46 · alex** — decisions (worker): fields are short-path=bugfix and short-path-why, not 'path' (show --json uses path for the file). Lane key bugfix-skips: 'lane' or a list of outputs. .jaira/bugfix holds max-lines and never-paths. Size is lines added plus removed over the ticket's commits plus the uncommitted tree, tests/generated/.jaira left out. Too big: the move lands in the first lane after the work the short path skipped, not where it was sent. A board whose lane files name nothing to skip refuses short-path instead of ignoring it. A change in a second repository cannot be measured, so it is not a short-path ticket. The size check runs on an agent's move only; a person deciding is not sent back.
- **2026-12-28 16:47 · alex** — worked: pre-process on opus-5-6 medium (by jaira move)
- **2026-12-28 17:05 · alex** — waiting: cockpit, role and internal/cli tests (queue shared with other sessions) since 17:05
- **2026-12-28 17:49 · Sascha** — waiting: internal/cli tests in the shared queue and the cockpit's board.test.ts, rerun with a longer timeout (load 22, its 5 s and 600 s limits run out) since 17:49
- **2026-12-28 18:35 · Sascha** — in-progress: the cli test found two faults, both fixed: --short-path-why alone was silently accepted, and .jaira/lanes/corrections (jaira's own record) counted as lines of the change
- **2026-12-28 18:35 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 18:36 · Sascha** — critique: red-test is demanded but shown nowhere; hand it to the lanes (input), show and sign-off. Rest of the diff read, nothing else
- **2026-12-28 18:36 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 18:41 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
