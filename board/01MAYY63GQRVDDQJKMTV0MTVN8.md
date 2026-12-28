---
id: 01MAYY63GQRVDDQJKMTV0MTVN8
title: "Lieferung: eine Abnahme und ein Pull Request fuer alle ihre Tickets, auch im Cockpit"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: Eine Lieferung wird einmal abgenommen und kommt in einem Pull Request.
context: |-
  Wunsch von Alex am 2026-12-28: der Teamlead sagt, welche Tickets zusammen gehen; dann laufen auch Tests, Abnahme und Pull Request zusammen, um Maschine und Zeit zu sparen.
  Heute startet Accept im Cockpit fuer jedes Ticket einen eigenen Tab <ID>/pr und einen eigenen Pull Request.
  'jaira roles pr-gate' kann schon einen Branch mit mehreren Tickets pruefen, und jaira-role-acceptance nimmt mehrere IDs. Es fehlt, dass Cockpit und PR-Rolle die Lieferung kennen.
definition-of-done: "Accept auf ein Ticket einer Lieferung nimmt es ab und oeffnet noch keinen Pull Request; das Cockpit zeigt '2 von 3 abgenommen'; mit dem letzten entsteht genau einer; Test"
tags:
  - cockpit
blocked-by:
  - 01MAYY5W8QY2FQPEAEN9M9JEDZ
related: []
commits: []
created-at: 2026-12-28T18:21:43Z
updated-at: 2026-12-28T18:21:43Z
---

# Lieferung: eine Abnahme und ein Pull Request fuer alle ihre Tickets, auch im Cockpit

## Definition of Done

- [ ] Accept auf ein Ticket einer Lieferung nimmt es ab und oeffnet noch keinen Pull Request; das Cockpit zeigt '2 von 3 abgenommen'; mit dem letzten entsteht genau einer; Test
- [ ] 'Accept all' nimmt die ganze Lieferung ab, nachdem es jedes Ticket mit Titel und offenen Hinweisen genannt hat; Test
- [ ] Die Branches werden in einem Branch vereint, ohne squash: jeder Commit behaelt Autor und Ticket-ID; ein Konflikt nennt die beiden Tickets und geht an den Worker; Test
- [ ] Der Pull Request nennt jedes Ticket mit einem Absatz; kommt eines zurueck, gehen die anderen weiter; Test
- [ ] Tickets ohne Lieferung laufen wie heute; Terminal, Cockpit und Web verhalten sich gleich; Test
- [ ] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

