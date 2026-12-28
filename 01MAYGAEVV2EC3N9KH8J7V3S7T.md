---
id: 01MAYGAEVV2EC3N9KH8J7V3S7T
title: Der Code-Diff in den Details zeigt Zeilen aus CRLF-Dateien leer an
status: backlog
ready: false
creator: alex
goal: Der Diff neben den Ticket-Details zeigt Zeilen aus Dateien mit CRLF-Zeilenenden lesbar an.
context: |-
  Hat ein Ticket eine Datei mit CRLF-Zeilenenden geaendert, sind deren Zeilen im Diff leer, und die Ticket-Spalte links daneben ist auf derselben Hoehe auch weg.
  Ursache: internal/tui/diffpane.go parseDiff ersetzt nur Tabs. Das \r am Zeilenende bleibt stehen, der Renderer springt damit an den Zeilenanfang und ueberschreibt die Zeile.
  Nachgestellt am 2026-12-28 nur mit der Renderer-Bibliothek (Bughunt zu N3KZX0), nicht in einem echten Terminal.
definition-of-done: "Steuerzeichen aus dem Dateiinhalt erreichen den Bildschirm nicht; ein Test zeichnet Diff-Zeilen mit CR am Ende und in der Mitte und prueft, dass Text und linke Spalte stehen bleiben"
tags:
  - tui
blocked-by: []
related: []
follows: 01MAYB1SDNTZBVFW6K92N3KZX0
commits: []
created-at: 2026-12-28T14:19:26Z
updated-at: 2026-12-28T14:19:26Z
---

# Der Code-Diff in den Details zeigt Zeilen aus CRLF-Dateien leer an

## Definition of Done

- [ ] Steuerzeichen aus dem Dateiinhalt erreichen den Bildschirm nicht; ein Test zeichnet Diff-Zeilen mit CR am Ende und in der Mitte und prueft, dass Text und linke Spalte stehen bleiben

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

