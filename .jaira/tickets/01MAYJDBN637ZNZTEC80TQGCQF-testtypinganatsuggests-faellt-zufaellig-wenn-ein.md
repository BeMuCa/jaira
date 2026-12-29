---
id: 01MAYJDBN637ZNZTEC80TQGCQF
title: "TestTypingAnAtSuggests faellt zufaellig, wenn eine Ticket-ID mit BE anfaengt"
status: in-progress
ready: true
creator: alex
assignee: Sascha
goal: Der Test haengt nicht von zufaelligen IDs ab.
context: |-
  Gesehen am 2026-12-28 in PR 393 auf Linux: internal/tui/chatmention_test.go:150, '"@be" suggests "Berk Can,Berk Cansu,BESBC6", want "Berk Can,Berk Cansu"'.
  Der Test tippt '@be'; das zufaellig erzeugte Ticket hiess BESBC6 und wurde zu Recht mit vorgeschlagen. Das Programm ist richtig, der Test nicht.
definition-of-done: "Der Test gibt seinen Tickets feste IDs, die zu keinem getippten Anfang passen; andere Tests in internal/tui mit demselben Muster sind durchgesehen"
tags:
  - ci
blocked-by: []
related:
  - 01MAWY4WK88Y5STWGG9KT81WNT
commits: []
created-at: 2026-12-28T14:55:58Z
updated-at: 2026-12-29T23:28:03Z
updated-by: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-459131
claimed-at: 2026-12-29T23:12:53Z
---

# TestTypingAnAtSuggests faellt zufaellig, wenn eine Ticket-ID mit BE anfaengt

## Definition of Done

- [ ] Der Test gibt seinen Tickets feste IDs, die zu keinem getippten Anfang passen; andere Tests in internal/tui mit demselben Muster sind durchgesehen
- [ ] Mit einer ID, die mit BE anfaengt, ist belegt, dass sie vorgeschlagen wird

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 23:12 · Sascha** — Teamlead 2026-12-29 (Alex away, usage limit short): Subagents on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes. Only touched tests, through 'heavy'; the whole suite runs once in the batch PR. Push your branch to origin, open no PR.
- **2026-12-29 23:13 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 23:28 · Sascha** — Feste Handles (71XQZZ..) stehen in newTestStore (internal/tui/render_test.go), nicht nur im einen Test: jeder Test des Pakets teilt die Fixture. Durchgesehen: Filtertexte anderer Tests (auth, Refactor, Epic, milestone:...) enthalten I/O/U oder Bindestrich und koennen keine ID treffen. waiting: internal/tui Testlauf (jaira queue) seit 23:28
