---
id: 01MARYB69CTNN4X25VZHMT14P0
title: "Ein Folgeticket startet auf dem Branch des Vorgaengers, ohne dessen Abnahme abzuwarten"
status: ideas
ready: false
creator: Sascha
goal: "Eine Kette aus Tickets steht nicht mehr still, waehrend der fertige Code des Vorgaengers auf Review und Abnahme wartet."
context: |-
  Heute startet ein Ticket mit blocked-by erst, wenn der Vorgaenger fertig ist, auch wenn dessen Code schon auf seinem Branch liegt.
  Folge: Jedes Glied einer Kette wartet einmal das ganze Review samt Abnahme ab.
  Aufgefallen: 25.12.2026, Probelauf mit mehreren Agenten.
  Stand im Code: blockedBy in core/gate/gate.go kennt nur 'Ticket fertig' und 'PR gemerged' (pr#<n>). pr#<n> hilft hier nicht, weil der Merge erst nach der Abnahme kommt.
  Von Hand geht es schon: Die Teamlead-Rolle beschreibt unter 'Stacking', wie man vom Branch des Vorgaengers abzweigt. Das gilt dort aber erst nach der Abnahme.
  Offene Frage: Was passiert mit dem Folgeticket, wenn der Vorgaenger zur Nacharbeit zurueckkommt? Anhalten, den neuen Stand uebernehmen oder nur melden?
  Ebenfalls offen: Ab welcher Lane des Vorgaengers darf es losgehen, und waehlt man das je Ticket oder je Board?
tags:
  - gates
blocked-by: []
related: []
commits: []
created-at: 2026-12-26T10:29:03Z
updated-at: 2026-12-26T10:29:03Z
---

# Ein Folgeticket startet auf dem Branch des Vorgaengers, ohne dessen Abnahme abzuwarten

## Definition of Done

- [ ] <A checkable statement, readable by someone who was not here>

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

