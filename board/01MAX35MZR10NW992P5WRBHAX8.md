---
id: 01MAX35MZR10NW992P5WRBHAX8
title: "Graph anpassen: l klappt unten die Lanes auf, und die gewaehlte wird im Graph platziert"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: Beim Anpassen des Graphs holt man eine vorhandene Lane aus einer Leiste und setzt sie an eine sichtbare Stelle im Board.
context: |-
  Heute kommt eine Lane nur ueber die Lanes-Seite oder per Datei ins Board, ohne zu sehen, wo sie landet.
  Berks Ablauf vom 28.12.2026:
  - G, dann a (anpassen, JV6Q8C), dann l: unten klappt eine Leiste auf, eine Lane je Block, links/rechts blaettern, Pfeile am Rand.
  - 1 zeigt die eigenen Lanes, 2 die geteilten.
  - Im Block steht der Name, darunter die Kurzbeschreibung. i springt zur Lanes-Seite mit der langen Beschreibung und zurueck.
  - enter nimmt die Lane, sie erscheint gruen im Graph und wird mit den Pfeilen gesetzt: vor oder hinter eine andere Lane. s speichert, esc verwirft.
  - Parallel neben eine andere Lane wollte Berk auch. Das kann das Board heute nicht (Lanes sind eine Reihenfolge) und ist ein eigenes Ticket.
  - Diese Ansicht soll auch die Boards-Seite in den Settings zeigen (1Z6MRY); ein leeres Board bekommt hier seine erste Lane.
definition-of-done: "l oeffnet die Leiste, 1/2 wechselt eigene und geteilte Lanes, links/rechts waehlt, Name und Kurzbeschreibung sind zu sehen; Test"
tags:
  - tui
blocked-by: []
related: []
follows: 01M9WPNK7AFFJ021WMNCJV6Q8C
commits: []
created-at: 2026-12-28T01:10:22Z
updated-at: 2026-12-28T01:10:22Z
---

# Graph anpassen: l klappt unten die Lanes auf, und die gewaehlte wird im Graph platziert

## Definition of Done

- [ ] l oeffnet die Leiste, 1/2 wechselt eigene und geteilte Lanes, links/rechts waehlt, Name und Kurzbeschreibung sind zu sehen; Test
- [ ] i zeigt die lange Beschreibung auf der Lanes-Seite, esc fuehrt zurueck in dieselbe Leiste mit derselben Auswahl; Test
- [ ] enter setzt die Lane gruen in den Graph, Pfeile verschieben sie vor oder hinter jede Lane, s schreibt Lane-Datei und Reihenfolge, esc schreibt nichts; Test
- [ ] In einem Board ohne Lanes laesst sich so die erste setzen; Test
- [ ] seen by a person: eine geteilte Lane zwischen Critique und Optimize gesetzt
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

