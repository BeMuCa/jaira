---
id: 01MB37N7QBH4FVSAR28VRZ1KC9
title: "Das Cockpit zeigt, ob ein Ticket eine Antwort, eine Erledigung oder nur Kenntnisnahme braucht"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Wer im Cockpit ein wartendes Ticket sieht, erkennt sofort, ob er etwas beantworten, etwas tun oder nur etwas zur Kenntnis nehmen soll, genau wie auf dem Board."
context: |-
  Das Board unterscheidet seit 98KPD2 Frage, Aufgabe und Information. Das Cockpit zeigt alle drei weiter als offene Frage.
  Die Art steht in der Ausgabe von --json als question_kind, der Text ohne Vorsatz daneben.
  Der Umbau war in 98KPD2 nicht moeglich, weil ein anderer Agent gleichzeitig am Cockpit arbeitete.
definition-of-done: "Band, Overview und Abnahme-Ansicht nennen die Art; Test"
tags:
  - cockpit
blocked-by: []
related: []
follows: 01MB271PN1J1FRERXQ3Q98KPD2
commits: []
created-at: 2026-12-30T10:24:14Z
updated-at: 2026-12-30T10:24:14Z
---

# Das Cockpit zeigt, ob ein Ticket eine Antwort, eine Erledigung oder nur Kenntnisnahme braucht

## Definition of Done

- [ ] Band, Overview und Abnahme-Ansicht nennen die Art; Test
- [ ] Eine Aufgabe laesst sich als erledigt melden, eine Information bestaetigen, eine Frage beantworten, mit denselben Folgen wie auf dem Board; Test
- [ ] Ein aelteres jaira ohne question_kind zeigt alles wie bisher; Test
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

