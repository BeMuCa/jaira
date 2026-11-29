---
id: 01M8MAW59QPW7D11Q6AYPN2SP7
title: "Ein Agent prueft beim Fortsetzen, ob das Ticket noch ihm gehoert, und hoert auf, wenn es jemand uebernommen hat"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Ein Agent, der ein Ticket fortsetzt (resume, neue Runde, nach Pause oder Limit), stellt vor dem naechsten Schritt fest, ob Assignee und Claim noch bei ihm liegen; liegt das Ticket inzwischen bei jemand anderem, arbeitet er nicht weiter und meldet es."
context: |-
  Was falsch ist: Ein Worker kann Stunden pausieren (Nutzungslimit, Warten auf eine Antwort). Uebernimmt in der Zeit jemand das Ticket (jaira take aus WQNRQN, oder Assignee per Hand geaendert), arbeitet der alte Agent beim Fortsetzen einfach weiter und erzeugt doppelte, widerspruechliche Arbeit.
  Wunsch von berkc am 29.11.2026: 'agenten wenn sie resumen immer checken ob das ticket immernoch ihnen zugewiesen ist'.
  Heute: jaira claim lehnt einen fremden, noch lebenden Claim ab (internal/cli/claim.go:125). Die Skills (core/role/builtin/jaira-worker/SKILL.md) sagen beim Fortsetzen nichts dazu, und jaira move / dod pruefen den Assignee nicht.
  Haengt zusammen mit WQNRQN (jaira take / handover).
definition-of-done: "jaira resume, move, dod und note warnen (oder verweigern mit eigenem Exit-Code), wenn Assignee oder Claim des Tickets nicht mehr zur aufrufenden Person/Session gehoert; Test"
tags:
  - gates
blocked-by: []
related: []
follows: 01M6HZQN4HSDJ55MYC5AWQNRQN
commits: []
created-at: 2026-11-29T19:00:27Z
updated-at: 2026-11-29T19:00:27Z
---

# Ein Agent prueft beim Fortsetzen, ob das Ticket noch ihm gehoert, und hoert auf, wenn es jemand uebernommen hat

## Definition of Done

- [ ] jaira resume, move, dod und note warnen (oder verweigern mit eigenem Exit-Code), wenn Assignee oder Claim des Tickets nicht mehr zur aufrufenden Person/Session gehoert; Test
- [ ] jaira-worker, jaira-dispatcher und jaira-role-lane sagen: vor jedem Fortsetzen 'jaira fetch' und 'jaira show <id> --json', Assignee pruefen; gehoert es nicht mehr dir, nichts schreiben, Stand notieren, melden
- [ ] shipped.sha256 und core/shipped-Tests stimmen; Release-Note-Zeile

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

