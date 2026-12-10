---
id: 01M9DDXDCZQTHANPSG2MHXHQ1X
title: "Das Board-Fenster (b) zeigt die Beschreibung jedes Boards, und ein Befehl setzt sie"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Mensch und Teamlead sehen an einer Stelle, wofuer jedes Board da ist, und koennen es setzen, ohne eine Datei zu suchen."
context: |-
  Folgt auf KVMG0K (Board-Fenster auf b, Shift+Pfeil wechselt Boards; Branch feat/KVMG0K-board-switch, in signoff, nicht auf master).
  Boards haben schon eine Beschreibung: die Datei 'description' neben der order-Datei (.jaira/lanes/description, .jaira/boards/<name>/lanes/description; core/lane/boards.go:121-155).
  'jaira boards' zeigt sie. Gesetzt wird sie nur von Hand; kein Befehl schreibt sie.
  Das b-Fenster aus KVMG0K zeigt Name, Ersteller und Lanes, aber nicht die Beschreibung.
  Berk am 09.12.: der Teamlead entscheidet, auf welchem Board ein Ticket laeuft, also braucht ein Board ein Ziel bzw. eine Beschreibung.
definition-of-done: "Das b-Fenster zeigt unter jedem Board seine Beschreibung, oder 'keine Beschreibung' mit dem Befehl, der sie setzt"
tags:
  - tui
blocked-by: []
related: []
follows: 01M5GFAS95B6CDJQYQFCKVMG0K
commits: []
created-at: 2026-12-09T12:54:34Z
updated-at: 2026-12-09T12:54:34Z
---

# Das Board-Fenster (b) zeigt die Beschreibung jedes Boards, und ein Befehl setzt sie

## Definition of Done

- [ ] Das b-Fenster zeigt unter jedem Board seine Beschreibung, oder 'keine Beschreibung' mit dem Befehl, der sie setzt
- [ ] Ein Befehl setzt die Beschreibung eines Boards (z. B. 'jaira boards describe <board> <text>') und schreibt dieselbe Datei
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

