---
id: 01M8N51D5BG2H7M9K6FDNB5M9V
title: "Lane-Art Diskussion: zwei Worker schreiben abwechselnd, 'jaira agree' haelt die Einigung auf beiden Tickets fest, ohne Einigung geht es in human"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Zwei verlinkte Tickets stehen in einer discuss-Lane, ihre Worker tauschen Runden aus, und erst eine gemeinsame Einigung laesst beide weiter."
context: |-
  Was heute fehlt: Zwei Agenten an zusammengehoerenden Tickets haben keinen Ort, an dem sie gemeinsam entscheiden. Jeder entscheidet fuer sich.
  Berk am 30.11.: 'Ich meinte eher, dass es eine Lane gibt, wo die beiden dann diskutieren.'
  Entwurf: discuss: true in der Lane-Datei, dazu das vorhandene max-rounds. Eine Runde = eine Uebergabe (YA7KW7) an das andere Ticket. 'jaira agree <id> --with <andere-id> "<text>"' schreibt denselben Text auf beide. Nach max-rounds ohne agree wird die naechste Runde abgelehnt; die Frage geht mit beiden Standpunkten in human.
  jaira startet keinen Agenten: wer dran ist, steht in 'show --for-lane'.
  Uebernimmt DoD 2 und 3 von YTE87T.
  Wartet auf Berks Freigabe des Schnitts: YTE87T steht dafuer mit Frage in human. Nicht vorher bauen. Der ganze Entwurf steht in der Notiz 'Brainstorm 2 (Teamlead, 2026-11-30)' auf YTE87T.
definition-of-done: "Eine Lane mit discuss: true laedt; 'show --for-lane' sagt, wer dran ist und welche Runde laeuft; Test"
tags:
  - gates
blocked-by:
  - 01M4X5KN18G4VMHQAT10YA7KW7
related: []
follows: 01M4X5KRHB3FMQDH04Z1YTE87T
commits: []
created-at: 2026-11-30T02:37:41Z
updated-at: 2026-11-30T02:37:41Z
---

# Lane-Art Diskussion: zwei Worker schreiben abwechselnd, 'jaira agree' haelt die Einigung auf beiden Tickets fest, ohne Einigung geht es in human

## Definition of Done

- [ ] Eine Lane mit discuss: true laedt; 'show --for-lane' sagt, wer dran ist und welche Runde laeuft; Test
- [ ] 'jaira agree' schreibt die Einigung auf beide Tickets; ohne sie verlaesst keines der beiden die Lane; Test
- [ ] Nach max-rounds ohne Einigung wird die naechste Runde abgelehnt und nennt den Move in human mit Frage; Test
- [ ] Release-Note

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

