---
id: 01MAYJDBN637ZNZTEC80TQGCQF
title: "TestTypingAnAtSuggests faellt zufaellig, wenn eine Ticket-ID mit BE anfaengt"
status: backlog
ready: true
creator: alex
assignee: alex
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
updated-at: 2026-12-28T14:55:58Z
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

