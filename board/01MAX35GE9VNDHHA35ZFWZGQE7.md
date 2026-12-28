---
id: 01MAX35GE9VNDHHA35ZFWZGQE7
title: "Graph: w zeigt, welche Lanes derselbe Worker macht und wo ein neuer anfaengt"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Im Graph sieht man auf Tastendruck, welche Lanes ein und derselbe Worker bearbeitet und an welcher Stelle ein neuer uebernimmt."
context: |-
  Der Graph (Branch feat/T00F1K-graph) zeigt Tier und Agentenzahl je Lane, aber nicht, ob der Worker wechselt.
  - Berk am 28.12.2026: das soll sichtbar sein, mit einer eigenen Taste zum Ein- und Ausschalten.
  - Die Regel steht schon in den Einstellungen: dispatch=worker heisst ein Agent durch alle Lanes, dispatch=lanes heisst ein neuer je Lane. Eine Lane mit frischem Kontext (review) bekommt immer einen neuen, eine Lane mit agents: N bekommt N.
  - Drei Entwuerfe als PNG: ~/jaira-reports/jaira/2026-12-28/graph-workers/ (A Farbe und Nummer, B Klammer ueber den Lanes, C Hinweis am Pfeil). Berk waehlt noch, vorher nicht bauen.
definition-of-done: "Berk hat einen der drei Entwuerfe gewaehlt, die Wahl steht als Notiz am Ticket"
tags:
  - tui
blocked-by: []
related: []
follows: 01M9RRWJ76YQMT7AQRXYT00F1K
commits: []
created-at: 2026-12-28T01:10:18Z
updated-at: 2026-12-28T01:10:18Z
---

# Graph: w zeigt, welche Lanes derselbe Worker macht und wo ein neuer anfaengt

## Definition of Done

- [ ] Berk hat einen der drei Entwuerfe gewaehlt, die Wahl steht als Notiz am Ticket
- [ ] w schaltet die Anzeige im Graph ein und aus; Tastenzeile und Hilfe nennen sie; Test
- [ ] Die Anzeige folgt dispatch, frischem Kontext und agents: N; je ein Test
- [ ] Ohne Farbe bleibt der Wechsel lesbar; Test ohne ANSI-Farben
- [ ] seen by a person: der Graph mit eingeschalteter Anzeige bei 158x42
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

