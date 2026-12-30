---
id: 01MAWXMRRZ61XRW6A7V5R20N86
title: "jaira web: bei mehreren Boards im Projekt laesst sich das Board waehlen"
status: done
ready: true
creator: alex
assignee: alex
goal: "Hat ein Projekt mehrere Boards, waehlt man im Web eines davon und sieht nur dessen Tickets und Lanes, am Rechner und am Handy."
context: |-
  Alex am 2026-12-27: 'wie werden im Web die Boards gewechselt?' - gar nicht.
  Heute wechselt man im Web nur das Projekt. 'All tickets' zeigt die Tickets aller Boards zusammen; die Karte nennt das fremde Board, dessen eigene Lanes stehen am Ende als '<lane> (<board>)' (core/web/ui/src/widgets/board/model/columns.ts).
  Einen Filter nach Board gibt es nicht. Im TUI gibt es den Wechsel: shift+hoch/runter und b.
  Bei einem Projekt mit nur einem Board (wie jaira selbst) stoert es nicht.
definition-of-done: "Hat das Projekt mehr als ein Board, steht neben dem Projekt eine Auswahl mit allen Boards und 'All boards' (wie heute); hat es nur eines, ist nichts Neues zu sehen; Test fuer beides"
tags:
  - web
blocked-by: []
related:
  - 01M6H72R30DJETQF6HNJV9S8RN
commits:
  - ab1142119913e7e413d3a6b12f7e786795700a70
  - b2d5fcc22926ccad87c288cddcec577b38f08223
created-at: 2026-12-27T23:33:46Z
updated-at: 2026-12-28T00:49:34Z
updated-by: alex
claimed-by: NVV6MG-1393296
claimed-at: 2026-12-28T00:41:01Z
executed-by: opus-5-6 medium
outcome-what: "jaira web has a board choice beside the project on the page Board. A chosen board narrows All tickets, Epics and New ticket to it, stands in the address as ?board=<name>, and falls back to all boards when it is gone. GET /api/boards replaces /api/lanes; the form and the create call take a board."
outcome-why: "With several boards the page mixed all their tickets under the lanes of today's board and gave no way to look at one. Checked: concurrency (late answers of the form for another board are dropped), error paths (unknown board is 400 and writes nothing), unusual input (unknown, malformed, wrongly cased board), permissions (the signed phone write carries the board inside the signature)."
outcome-resolves: A person picks a board at a computer or a phone and sees only its tickets in its own lanes.
review-summary: "On the page Board of jaira web a second select now stands beside the project, but only where the project has more than one board: 'All boards' or one of them. The server gives each board with its own lanes (GET /api/boards, in place of /api/lanes); the page then keeps only the tickets of the chosen board, unnamed on the card, and draws them in that board's lanes, in All tickets and under Epics. Every epic stays listed with its whole progress. The choice is kept in the address as ?board=<name>, goes along in the links of the bar, and falls back to all boards when that board is gone. New ticket asks the form for the chosen board, says which lane and board it lands on, and sends the board with the ticket, on a phone inside the signed text; an unknown board is refused with 400 and nothing is written."
review-gaps: |-
  note: edge: core/web/ui/src/entities/board/model/choice.ts:31 - a ticket whose board: line is no valid name (hand-edited, e.g. "Bugs") shows under All boards only, while jaira list --board default lists it on today's; needs a choice: count it on default as the CLI does, or name it as a problem as Waiting does (web_waiting.go:108)
  note: limit: Waiting and Overview always cover every board, and an epic's progress counts all its tickets whatever board is chosen; both said in jaira web --help
test-verdict: "pass: go test -race of core/web, internal/wintrap and internal/cli (Web|Page|Form|Lane|Create) green, the shipped-version check of core/role green, vet 0, 176 page tests green, dist rebuilt identical; DoD 1-5 checked; real page at 1280x800 and 390x844 on a project with three boards: 24 checks ok; an unknown board is 400 and writes nothing; two parallel creates on two boards both arrived. Whole suite: not run yet (tests: affected)"
hunt-verdict: "pass: bughunt done at b2d5fcc22, 1 change (no blocker: a hand-broken board: line shows under All boards only; note), 0 pre-existing"
review-verdict: "accept: all five definition-of-done items hold in the code; no blocker. Run here: core/web, internal/wintrap, internal/cli (Web|Page|Form) and the shipped-version check green, 176 page tests green, dist rebuilt identical, and a real server with two boards answered boards, tickets and form as described. The browser screenshots of item 4 were not repeated here. Whole suite still open (tests: affected)"
review-round: 1
review-check: "1. (cd ~/projects/.worktrees/jaira-r20n86 && D=$(mktemp -d) && go build -o $D/jaira ./cmd/jaira && mkdir $D/demo && cd $D/demo && export HOME=$D && git init -q && git config user.name Tester && git config user.email t@example.com && ../jaira init && ../jaira boards create bugs --description \"bugs\" && ../jaira create \"Ticket on default\" && ../jaira create \"Ticket on bugs\" --board bugs && ../jaira web --no-open --port 18763)  2. open http://127.0.0.1:18763/#tickets - both tickets are there and a select \"All boards\" stands beside the project  3. choose bugs - only \"Ticket on bugs\" is left and the address holds board=bugs  4. reload the page - still bugs, still one ticket  5. open the tab New ticket - below the form it says \"It lands in backlog on board bugs\"  6. make the window as narrow as a phone - project and board stand side by side on top, and choosing default shows only \"Ticket on default\""
review-verdict-gaps: |-
  note: edge: core/web/ui/src/entities/board/model/choice.ts:31 - a ticket whose board: line is no valid name (hand-edited, e.g. "Bugs") shows under All boards only, while jaira list --board default lists it on today's; needs a choice: count it on default as the CLI does, or name it as a problem as Waiting does (web_waiting.go:108)
  note: limit: Waiting and Overview always cover every board, and an epic's progress counts all its tickets whatever board is chosen; both said in jaira web --help
given-back: 0 before round 1
---

# jaira web: bei mehreren Boards im Projekt laesst sich das Board waehlen

## Definition of Done

- [x] Hat das Projekt mehr als ein Board, steht neben dem Projekt eine Auswahl mit allen Boards und 'All boards' (wie heute); hat es nur eines, ist nichts Neues zu sehen; Test fuer beides
  proof: core/web/ui/src/entities/board/ui/BoardSwitch.svelte in widgets/frame/ui/Frame.svelte; test 'a project with several boards offers each and all of them, one with a single board nothing' (entities/board/model/choice.test.ts)
- [x] Ein gewaehltes Board zeigt nur seine Tickets, in seinen Lanes und deren Reihenfolge, auch unter Epics; 'New ticket' legt dort an; Test
  proof: onBoard/lanesOf in entities/board/model/choice.ts, used by ReviewPage.svelte for all three tabs; test 'a board shows its own tickets only, in its own lanes and their order'; TestThePageCreatesOnTheChosenBoard, TestWebListsLanesInBoardOrderWithKind (internal/cli)
- [x] Die Wahl steht in der Adresse, ein Link oder Neuladen oeffnet dasselbe Board; ein Board, das es nicht mehr gibt, faellt auf 'All boards' zurueck; Test
  proof: withBoard/boardIn/settled in entities/board/model/choice.ts, writeAddress in ReviewPage.svelte; tests 'the board in the address comes back out of it, beside the filter' and 'a board that is not there is all of them'
- [x] Am Handy bedienbar; mit Bildschirmfotos in Rechner- und Handybreite an einem Projekt mit zwei Boards geprueft
  proof: browser run at 1280x800 and 390x844 (touch) on a project with the boards default, art, bugs: 24 checks ok (choice, address, reload, epics, new ticket, gone board, single board, no overflow), screenshots looked at
- [x] core/release/notes/<ID>.md und 'jaira web --help' nennen die Auswahl
  proof: core/release/notes/R20N86.md; internal/cli/web.go:59 (jaira web --help); docs/COMMANDS.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] server: GET /api/boards instead of /api/lanes, form and create take a board, Go tests
- [x] page: board in the address, switch beside the project, tickets/lanes/epics/new ticket narrowed to it, node tests
- [x] help, docs/COMMANDS.md, release note, dist build
- [x] screenshots at computer and phone width on a project with two boards

## Progress
- **2026-12-27 23:35 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 23:39 · alex** — Open decisions: none for a person. Settled: (1) the choice is on the page Board only - Waiting and Overview always cover every board, a select without effect there would lie; the links of the bar carry it along. (2) Address: ?board=<name>, today's board is ?board=default, no board= is 'All boards'. (3) Epics belong to the project, not to a board: every epic stays listed and its progress counts all of it; only its ticket list is narrowed - hidden, a ticket of this board could not be dragged into it. (4) All boards of the repository are offered, not only those in .jaira/active-boards. (5) GET /api/boards (each board with its lanes) replaces /api/lanes, which only this page read.
- **2026-12-27 23:46 · alex** — waiting: Go tests of core/web + internal/cli (web) and the probe build, both background runs of this session, since 23:46
- **2026-12-27 23:48 · alex** — waiting: rebuild of the page and go test ./internal/cli (web), background runs of this session, since 23:48
- **2026-12-27 23:51 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 23:51 · alex** — critique: nothing to change. Weighed: names of the boards in GET /api/projects instead of a read of its own - left, the page needs their lanes anyway and only the page Board does; the choice as one more chip in the filter bar - left, it changes which lanes are drawn, not only which tickets, and the ticket wants it beside the project.
- **2026-12-27 23:51 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 23:54 · alex** — waiting: go test ./core/web in the heavy queue (background run of this session) since 23:54; then commit, testing lane with the hunter
- **2026-12-28 00:13 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 00:13 · alex** — waiting: bug hunter (background agent) and the tests of the testing lane since 00:13
- **2026-12-28 00:21 · alex** — bughunt: change: core/web/ui/src/entities/board/model/choice.ts:31 - class: a ticket whose board: line is no valid board name (upper case, space, underscore; hand-edited, the CLI refuses to write one) is on no board of the choice, while lane.BoardOf puts it on today's everywhere in the CLI; internal/cli/web_source.go:207 boardName hands the raw text to the page and the new filter compares it literally. example: "board: Bugs": jaira list and jaira boards count it on default, the page shows it neither under default nor under bugs, and no line says that one is missing; under All boards it is there. Not marked a blocker: it needs a malformed file and All boards still shows the ticket. ran: jaira list --board default (lists it), onBoard() from choice.ts through node (default: one; bugs: two; "Bugs" in neither)
- **2026-12-28 00:21 · alex** — hunt report: 1 finding, 1 change (an edge, no blocker), as a note on R20N86 | read whole: core/web web.go and write.go, internal/cli web.go, web_source.go and web_write.go, with makeTicket, boardLanes and core/lane boards.go/active.go behind them, and of the page App, Frame, ReviewPage, NewTicketForm, write.ts, entities/board, ProjectSwitch, Board, EpicList; test files and docs/COMMANDS.md read as a diff only; dist rebuilt from src: identical; page tests: 176 pass | not checked: the Go tests and the running server in a browser - my build of the binary did not get its turn in the heavy queue, so the web half of the finding is confirmed through the page function and by reading boardName, not end to end
- **2026-12-28 00:21 · alex** — bughunt: done at b2d5fcc22 - 1 finding (1 change, 0 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/R20N86.md core/web/change_test.go core/web/hub_test.go core/web/ui/dist/assets/index-4H8I5SWj.js core/web/ui/dist/assets/index-B_nFzAMj.css core/web/ui/dist/assets/index-CS8l9oD0.js core/web/ui/dist/index.html core/web/ui/src/app/App.svelte core/web/ui/src/entities/board/api/boards.ts core/web/ui/src/entities/board/index.ts core/web/ui/src/entities/board/model/choice.test.ts core/web/ui/src/entities/board/model/choice.ts core/web/ui/src/entities/board/model/types.ts core/web/ui/src/entities/board/ui/BoardSwitch.svelte core/web/ui/src/entities/lane/api/lanes.ts core/web/ui/src/entities/lane/index.ts core/web/ui/src/entities/project/ui/ProjectSwitch.svelte core/web/ui/src/features/write-ticket/api/write.ts core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/widgets/frame/ui/Frame.svelte core/web/web.go core/web/web_test.go core/web/write.go core/web/write_test.go docs/COMMANDS.md internal/cli/web.go internal/cli/web_source.go internal/cli/web_test.go internal/cli/web_write.go internal/cli/web_write_test.go
- **2026-12-28 00:22 · alex** — waiting: race runs of core/web and internal/cli (background runs of this session) since 00:22
- **2026-12-28 00:40 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 00:40 · alex** — waiting: review by a fresh agent since 00:40
- **2026-12-28 00:46 · alex** — review: done at b2d5fcc22
- **2026-12-28 00:46 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 00:48 · alex** — report: jaira web has a board choice beside the project on the page Board; it narrows All tickets, Epics and New ticket, stands in ?board=<name>, and /api/boards replaces /api/lanes | signoff, context 298k of 1000k, cache warm 60 min after the last answer | open: a person tries the page (https://claude.ai/artifact/PZML1HQJf6XGkypFsMkdu9); note: a hand-broken board: line shows under All boards only; whole suite: not run yet; branch not pushed
- **2026-12-28 00:48 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
