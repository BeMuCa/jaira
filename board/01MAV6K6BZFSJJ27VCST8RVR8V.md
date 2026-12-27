---
id: 01MAV6K6BZFSJJ27VCST8RVR8V
title: Lange Listen in der TUI scrollen nicht mit dem Cursor mit
status: backlog
ready: false
creator: Sascha
goal: "In den Listen der Projekte, Milestones und Personen ist die gewaehlte Zeile immer zu sehen, auch wenn die Liste laenger ist als das Terminal."
context: |-
  Bei langen Listen verschwindet die gewaehlte Zeile vom Bildschirm.
  Beispiel: 20 Projekte oder 20 Milestones im Terminal 80x24, Cursor auf der letzten Zeile: weder der Cursor noch die Tastenhinweise sind zu sehen.
  enter, space und x wirken dann auf eine Zeile, die niemand sieht (x fragt vorher nach).
  Ursache: die Liste wird ganz gezeichnet und danach unten abgeschnitten, es gibt kein Fenster, das dem Cursor folgt.
  Stellen: internal/tui/view.go renderProjects und renderMilestones (mit einem Test nachgestellt), internal/tui/users.go renderUsers (nur gelesen, nicht nachgestellt).
  Gefunden bei der Fehlersuche zu SA3BER; der Fehler ist aelter als dieses Ticket (bf665b541, 9e229f911).
definition-of-done: Mit 20 Projekten im Terminal 80x24 und dem Cursor auf der letzten Zeile sind Cursor und Tastenhinweise zu sehen; Test
tags:
  - tui
blocked-by: []
related: []
follows: 01MAS4JM1N0HVYHB4WJKSA3BER
commits: []
created-at: 2026-12-27T07:31:43Z
updated-at: 2026-12-27T07:31:43Z
---

# Lange Listen in der TUI scrollen nicht mit dem Cursor mit

## Definition of Done

- [ ] Mit 20 Projekten im Terminal 80x24 und dem Cursor auf der letzten Zeile sind Cursor und Tastenhinweise zu sehen; Test
- [ ] Dasselbe fuer Milestones und fuer die Personenliste; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

