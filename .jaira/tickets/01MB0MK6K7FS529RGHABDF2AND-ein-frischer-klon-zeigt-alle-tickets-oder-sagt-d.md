---
id: 01MB0MK6K7FS529RGHABDF2AND
title: "Ein frischer Klon zeigt alle Tickets oder sagt, dass welche fehlen"
status: in-progress
ready: true
creator: Sascha
goal: "Wer klont und jaira startet, sieht dasselbe Board wie alle anderen."
context: |-
  Ein einfacher Klon holt refs/jaira/* nicht. 'jaira list' und 'jaira next' zeigen dann nur Tickets mit Datei, gemeldet am 2026-12-29: 10 von 26, ohne ein Wort dazu.
  Seit 0.8.7 leben offene Tickets nur auf ihrem Ref, der Rest ist also der groessere Teil. Das trifft das Kernversprechen: klonen, starten, denselben Stand sehen.
  Heute hilft 'jaira fetch', aber niemand sagt es.
definition-of-done: "Der erste Befehl in einem Klon mit Remote, aber ohne refs/jaira/*, holt sie; Test mit frischem Klon"
tags:
  - refs
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-29T10:12:36Z
updated-at: 2026-12-29T13:14:46Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-2237067
claimed-at: 2026-12-29T13:00:59Z
---

# Ein frischer Klon zeigt alle Tickets oder sagt, dass welche fehlen

## Definition of Done

- [x] Der erste Befehl in einem Klon mit Remote, aber ohne refs/jaira/*, holt sie; Test mit frischem Klon
  proof: internal/cli/firstfetch_test.go TestTheFirstCommandInAFreshCloneShowsTheWholeBoard; core/refsync/first.go FirstFetch
- [x] Ist das Remote nicht erreichbar, sagt eine Zeile auf stderr, dass Tickets fehlen koennen und dass 'jaira fetch' sie holt; Test
  proof: internal/cli/firstfetch_test.go TestAnUnreachableRemoteIsSaidUntilAFetchWorked; internal/cli/fetch.go sayNotFetched
- [x] Danach startet jaira so schnell wie vorher; kein Netzaufruf bei jedem Befehl; Messung im Ticket
  proof: note 'measured on a clone of this board' (15 git processes and 0 network calls before and after); TestARemoteWithoutTicketsIsAskedOnce
- [x] Das TUI zeigt dasselbe; Test
  proof: internal/tui/firstfetch_test.go TestABoardInAFreshCloneShowsAllOrSaysSo
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/DF2AND.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 13:00 · Sascha** — Teamlead 2026-12-29: starts from master. Speed is a constraint of the project: no network call in the normal start, only once in a clone that has a remote and no refs/jaira/* at all. While you build run only the tests your change touches, whole packages once before the review and through 'heavy', never two at a time; CI runs the rest.
- **2026-12-29 13:01 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 13:03 · Sascha** — design (settled from code, 2026-12-29): openStore fetches refs/jaira once, synchronously, at most 30 s, when this clone has never fetched them. A marker in the clone's common .git dir (not ~/.jaira: that is keyed by path, and a second clone at the same path would inherit it) says fetched/tried/due plus the remote name. After ONE failed try no command waits again: each prints one stderr line until any fetch (background, 'jaira fetch', board) succeeds. JAIRA_NO_FETCH=1: no fetch, only the line.
- **2026-12-29 13:13 · Sascha** — measured on a clone of this board (server load ~20, before/after interleaved, 7 runs each): fresh clone, first 'jaira list': before 31 tickets, after 329 in 2.6 s (one fetch, 428 refs). Every later 'jaira list': before median 1265 ms / min 1011, after median 1339 / min 998 = noise; git processes 15 before and 15 after, network calls 0 and 0.
- **2026-12-29 13:14 · Sascha** — waiting: whole touched packages (heavy go test, background task) since 13:14
