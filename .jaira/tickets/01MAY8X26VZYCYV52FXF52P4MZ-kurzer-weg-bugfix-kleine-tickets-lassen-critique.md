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
updated-at: 2026-12-28T18:57:06Z
claimed-by: NVV6MG-1997986
claimed-at: 2026-12-28T16:43:26Z
updated-by: Sascha
executed-by: opus-5-6 medium
outcome-what: "Tickets carry short-path: bugfix with a reason; lane files say with bugfix-skips what it leaves out; next_lane, move, gate, board, TUI, web, cockpit and roles follow it. .jaira/bugfix holds the limit and the forbidden paths"
outcome-why: A three-line fix went through as many steps as a large one
outcome-resolves: "A small fix goes in-progress, testing without hunt, fresh review, signoff; it shows what was not checked and returns to the full path when it outgrows the limit or the review finds a blocker"
review-summary: "none"
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: none
test-verdict: "pass: affected core, cli, tui, web and own cockpit tests"
hunt-verdict: "7 change findings, 2 blockers"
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
- **2026-12-28 18:41 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 18:42 · Sascha** — critique+optimize: one pass over the second round; every new function has a caller, no duplicate of an existing helper. Known: a ticket that changes .jaira/bugfix itself is not caught by the limit (board data is not counted); the fresh review sees it in the diff
- **2026-12-28 18:42 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 18:42 · Sascha** — waiting: bug hunt (subagent) since 18:42
- **2026-12-28 18:48 · Sascha** — bughunt: change: blocker: core/gitrepo/change.go:33 - class: the change is measured only by commits naming the ticket (or touching its file) that HEAD of the running checkout reaches, and an empty or partial result counts as small, though the comment promises an error whenever git cannot say; it reaches move (core/move/move.go:290) and set (internal/cli/setfields.go:84), for max-lines and never alike. Example 1: 500 committed lines on branch work, 'jaira move --to testing' run from master: exit 0, still bugfix, no warning; the same move on the branch goes to critique. Example 2: 500 lines in a commit without the handle, recorded with --commits <sha>: t.Commits is read only for foreign commits, so it passes to testing and on to review. Same pattern, other direction: unrelated untracked files in that checkout (200 lines) put a one-line ticket on the full path; ran: probe board, all three cases
- **2026-12-28 18:48 · Sascha** — bughunt: change: blocker: core/shortpath/shortpath.go:85 - class: a never/generated line whose syntax compile does not know is taken literally, so the rule matches nothing and nobody is told, though docs/COMMANDS.md says 'read as in .gitignore' and Load says an unreadable line is an error. Example: 'never: lock_[a-z]*.go' lets lock_unix.go through to testing, git check-ignore matches that same pattern, and jaira validate is silent. Neighbours validate also accepts: a quoted path (never: "core/ticket/") and a comment behind the path (never: core/ticket/ # data); ran: probe board with move, validate and git check-ignore
- **2026-12-28 18:48 · Sascha** — bughunt: change: core/lane/shortpath.go:81 - class: FullPathFrom and NotChecked look only at bugfix-skips, not at whether the lane is on this ticket's full path (requires-option). Example: critique with requires-option: critique, unticked, and a change of 300 lines: every move past the work is redirected to critique and refused with step_not_chosen (exit 3), the refusal does not say that the ticket outgrew the path, next_lane still says testing, and the ticket is stuck until somebody ticks the option or takes short-path off. not_checked also names a lane the full path would not have run (read). Custom boards only: no shipped lane after the work has requires-option; ran: probe board
- **2026-12-28 18:48 · Sascha** — bughunt: change: core/move/move.go:294 - class: the landing on the full path is judged and recorded as a send-back by the lane it leaves, although that lane passed the work. Example 1: testing passes, the move to review lands in critique, and the ticket reads round 2, back from testing by lane, count 1. Example 2: after three real returns from testing, the change grows while in testing and the move to review is refused with max_rounds (exit 3), which talks about a send-back nobody asked for and does not mention the size; ran: probe board
- **2026-12-28 18:48 · Sascha** — bughunt: change: internal/cli/setfields.go:269 - class: settleShortPath runs only when short-path or its reason is written, not when the board changes under them. Example: 'jaira set <id> board=small' on a bugfix ticket, where small has no bugfix-skips: exit 0, the ticket keeps showing bugfix with not_checked [] while every lane runs, and jaira validate is silent; 'jaira create --board small --short-path bugfix' refuses the same state with no_short_path; ran: probe board
- **2026-12-28 18:48 · Sascha** — bughunt: change: core/gitrepo/change.go:39 - class: a commit that only carries the ticket's file along counts with all its other files as this ticket's change (first source of CommitsForTicket, old code, but the size check is a new caller). Example: a new ticket's file committed with 500 lines of another ticket's work, then a one-line fix: 'it changes 501 lines', and it lands in critique; a never path in that commit counts too (read). Fails to the safe side, with a wrong reason; ran: probe board
- **2026-12-28 18:48 · Sascha** — bughunt: change: core/shortpath/shortpath.go:177 - class: the limit is read from the working tree the ticket itself changes, and .jaira/bugfix is board data, so it is neither counted nor held to a never rule. Example: .jaira/bugfix set to max-lines: 100000 in the ticket's own commit, with 3000 lines of code: the move to testing passes without a word; ran: probe board
- **2026-12-28 18:49 · Sascha** — hunt report: 7 findings, all change, 2 of them blocker, as notes on 52P4MZ; no pre-existing one confirmed | read whole: core/shortpath, core/gitrepo change.go hunt.go derive.go (its lookup part), core/lane shortpath.go next.go, core/move/move.go, core/gate/gate.go, internal/cli setfields.go create.go; read only as the diff with the code around it, although this is a first hunt: internal/cli flow.go tickets.go root.go validate.go web_source.go web_waiting.go, internal/tui, core/web, the cockpit mod, core/lane/lane.go, core/ticket/schema.go, core/validate, core/gitrepo/git.go, lane prompts, roles, docs | not checked: old defects in the files read as a diff; the rendered web page, cockpit and TUI; the compiled web bundle and the .gz files; test suites not run. The hunter had opened the whole ticket with jaira show before the role was loaded, so it was not blind to the ticket's story
- **2026-12-28 18:49 · Sascha** — bughunt: done at c749ed83a - 7 findings (7 change, 0 pre-existing) in 9 modules, first hunt; concurrency, error paths, input, permissions checked; the larger files only as a diff, see the hunt report; files: .jaira/bugfix .jaira/lanes/brainstorm.md .jaira/lanes/critique.md .jaira/lanes/in-progress.md .jaira/lanes/optimize.md .jaira/lanes/pre-process.md .jaira/lanes/review.md .jaira/lanes/testing.md core/gate/gate.go core/gate/shortpath_test.go core/gitrepo/change.go core/gitrepo/git.go core/gitrepo/hunt.go core/lane/builtin/05-brainstorm.md core/lane/builtin/15-pre-process.md core/lane/builtin/20-in-progress.md core/lane/builtin/25-critique.md core/lane/builtin/26-optimize.md core/lane/builtin/27-testing.md core/lane/builtin/40-review.md core/lane/lane.go core/lane/next.go core/lane/shortpath.go core/lane/shortpath_test.go core/lane/template.go core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/move/move.go core/move/shortpath_test.go core/release/notes/52P4MZ.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-acceptance/SKILL.md core/role/builtin/jaira-role-signoff/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/shipped/lanes/brainstorm.5419215fa0adef37.md.gz core/shipped/lanes/critique.161e707df2eeb719.md.gz core/shipped/lanes/in-progress.54d9c8297e490d41.md.gz core/shipped/lanes/optimize.6b3a59bd24432adb.md.gz core/shipped/lanes/pre-process.7a1213634ea089e7.md.gz core/shipped/lanes/review.bd62b12d55d13cbf.md.gz core/shipped/lanes/testing.948ff47b31a95c7d.md.gz core/shipped/shipped.sha256 core/shortpath/shortpath.go core/shortpath/shortpath_test.go core/ticket/decode_once_test.go core/ticket/schema.go core/validate/validate.go core/web/ui/dist/assets/index-Beh2GgcR.js core/web/ui/dist/assets/index-Xn9Z-CpN.js core/web/ui/dist/index.html core/web/ui/src/entities/ticket/model/types.ts core/web/ui/src/entities/ticket/ui/BoardCard.svelte core/web/ui/src/entities/ticket/ui/TicketCard.svelte core/web/ui/src/pages/waiting/model/waiting.test.ts core/web/ui/src/pages/waiting/model/waiting.ts core/web/ui/src/pages/waiting/ui/WaitingCard.svelte core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte core/web/web.go docs/COMMANDS.md internal/cli/create.go internal/cli/flow.go internal/cli/root.go internal/cli/setfields.go internal/cli/shortpath_test.go internal/cli/tickets.go internal/cli/validate.go internal/cli/web_source.go internal/cli/web_waiting.go internal/cli/web_waiting_test.go internal/tui/helpmarks_test.go internal/tui/lanefocus.go internal/tui/model.go internal/tui/shortpath_test.go internal/tui/signoff.go internal/tui/view.go
- **2026-12-28 18:50 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 18:57 · Sascha** — hunt round 1: 6 of 7 fixed, each with a test. A checkout that lacks the ticket's commits or holds none of its change refuses the move; unknown syntax in .jaira/bugfix is an error; a ticket that changes .jaira/bugfix or a lane file takes the full path; the landing is no send-back; a board change is checked; an unticked optional lane is no landing place. Left as a limit: a commit that only carries the ticket's file along counts whole (as in jaira's own commit list); it errs towards the full path
- **2026-12-28 18:57 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
