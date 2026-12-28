---
id: 01MAWXMRRZ61XRW6A7V5R20N86
title: "jaira web: bei mehreren Boards im Projekt laesst sich das Board waehlen"
status: testing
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
commits: []
created-at: 2026-12-27T23:33:46Z
updated-at: 2026-12-28T00:13:07Z
updated-by: alex
claimed-by: NVV6MG-3726499
claimed-at: 2026-12-27T23:35:39Z
executed-by: opus-5-6 medium
outcome-what: "jaira web has a board choice beside the project on the page Board. A chosen board narrows All tickets, Epics and New ticket to it, stands in the address as ?board=<name>, and falls back to all boards when it is gone. GET /api/boards replaces /api/lanes; the form and the create call take a board."
outcome-why: "With several boards the page mixed all their tickets under the lanes of today's board and gave no way to look at one. Checked: concurrency (late answers of the form for another board are dropped), error paths (unknown board is 400 and writes nothing), unusual input (unknown, malformed, wrongly cased board), permissions (the signed phone write carries the board inside the signature)."
outcome-resolves: A person picks a board at a computer or a phone and sees only its tickets in its own lanes.
review-summary: none
review-gaps: "removed a field and a made-up lane in the test's fakeSource that no test read. Left: withBoard beside withProject (address.ts) - alike, but the project is always there and goes first, the board may be none; onBoard beside the Go onBoard of the CLI - other side of the wire."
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
