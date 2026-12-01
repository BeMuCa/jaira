---
id: 01M8QGE60YC8T7AEV8S0K5GKTW
title: "Ein Milestone laesst sich im Board loeschen, ohne seine Tickets zu loeschen"
status: backlog
ready: false
creator: Berk
goal: "Im Board (M-Picker oder Milestone-Roadmap) loescht eine Taste einen Milestone nach Rueckfrage; seine Tickets bleiben auf dem Board, nur die Zuordnung verschwindet."
context: |-
  N71NVG (signoff) bringt 'jaira milestone delete <milestone>' nur als CLI-Befehl: der Ref bleibt mit einer Loesch-Marke, damit der Milestone auf keinem Klon zurueckkommt, und die Tickets bleiben unberuehrt.
  Wunsch berkc 01.12: dasselbe auch manuell vom Board aus, auch wenn noch nicht alle Tickets fertig sind; die Tickets werden dabei nicht mitgeloescht.
  Baut auf dem Loeschweg von N71NVG auf, kein zweiter Weg.
definition-of-done: Im M-Picker und auf der Milestone-Roadmap loescht eine Taste den gewaehlten Milestone nach einer Rueckfrage mit Name und Ticket-Anzahl; TUI-Test
tags:
  - tui
blocked-by: []
related: []
follows: 01M2K275PSXDASRN6Y1VN71NVG
commits: []
created-at: 2026-12-01T00:35:23Z
updated-at: 2026-12-01T00:35:23Z
---

# Ein Milestone laesst sich im Board loeschen, ohne seine Tickets zu loeschen

## Definition of Done

- [ ] Im M-Picker und auf der Milestone-Roadmap loescht eine Taste den gewaehlten Milestone nach einer Rueckfrage mit Name und Ticket-Anzahl; TUI-Test
- [ ] Die Tickets des Milestones bleiben auf dem Board in ihrer Lane; nur die Milestone-Farbe am Kartenrand verschwindet; Test
- [ ] Der Weg ist derselbe wie 'jaira milestone delete' (N71NVG), der Milestone kommt nach einem Fetch auf einem anderen Klon nicht zurueck; Test
- [ ] Release-Note-Zeile in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

