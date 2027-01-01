---
id: 01MB4FADXTTFDGYXF79CJY664C
title: "Lieferung: bekannte Kanten von 'ship branch' und 'ship accept'"
status: backlog
ready: false
creator: Sascha
goal: Die nach 0MTVN8 offenen Kanten beim Liefern einer Lieferung sind behoben oder bewusst verworfen
context: |-
  Was heute nicht stimmt (aus den Review-Notizen von 0MTVN8, nichts davon verliert Arbeit):
  1. Ticket zurueckgegeben, nachdem der Lieferungs-PR offen ist: der alte PR bleibt mit dessen Commits offen, der neue kommt von jaira-ship-<name>-2; nichts benennt oder schliesst den alten (register.tsx leaveShip).
  2. Fix auf jaira-ship-<name> nach der Ankunft wird mit ship_missing abgelehnt, bis er auf einem Member-Branch liegt (core/gitrepo/combine.go).
  3. 'ship accept' und 'Accept all' haben kein Rollback: scheitert ein Move mittendrin, bleiben die frueheren abgenommen.
  4. Eine beantwortete Frage bleibt im Feld question und gilt als offen.
  5. Member, der nur in Merge-Betreffs eines anders benannten Branches steht, gilt als 'without'.
  6. Rebaseter Member: alter Commit auf altem jaira-ship-* wird mit ship_missing abgelehnt.
definition-of-done: Jede der Kanten ist behoben oder mit Begruendung als Grenze in docs/COMMANDS.md genannt
tags:
  - cli
  - cockpit
blocked-by: []
related: []
follows: 01MAYY63GQRVDDQJKMTV0MTVN8
commits: []
created-at: 2026-12-30T21:57:23Z
updated-at: 2026-12-30T21:57:23Z
---

# Lieferung: bekannte Kanten von 'ship branch' und 'ship accept'

## Definition of Done

- [ ] Jede der Kanten ist behoben oder mit Begruendung als Grenze in docs/COMMANDS.md genannt

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

