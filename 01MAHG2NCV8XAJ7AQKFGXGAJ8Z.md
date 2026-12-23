---
id: 01MAHG2NCV8XAJ7AQKFGXGAJ8Z
title: Zwei gleichzeitige Moves ueberschreiben sich den Bericht des Umsetzers
status: backlog
ready: false
creator: Sascha
goal: "Ein Bericht (outcome-what, -why, -resolves) wird auch bei zwei gleichzeitigen Moves nie still ersetzt."
context: |-
  Was falsch ist: zwei 'jaira move <id> --to todo --what ...' mit verschiedenem Text, gleichzeitig, aus einer Lane, die den Bericht nicht liefert: beide enden mit Exit 0, ein Bericht ist weg. Nacheinander wird der zweite richtig mit Exit 3 abgelehnt.
  Ursache: guardOutcome in internal/cli/flow.go prueft das Ticket, das vor der Sperre gelesen wurde. Der Schreibvorgang in core/move/move.go (Stage in Mutate) prueft nicht noch einmal.
  Gefunden vom bughunt zu 6XM7R2: 15 von 15 parallelen Paaren. Der Fehler war vorher da (bff0eb78b7, 6144c2ed64).
definition-of-done: "guardOutcome gilt auf dem unter der Sperre gelesenen Ticket; Test mit zwei gleichzeitigen Moves: genau einer endet mit outcome_not_yours"
tags:
  - concurrency
blocked-by: []
related: []
follows: 01MAHEHMA3AYESF3Y59T6XM7R2
commits: []
created-at: 2026-12-23T13:05:03Z
updated-at: 2026-12-23T13:05:03Z
---

# Zwei gleichzeitige Moves ueberschreiben sich den Bericht des Umsetzers

## Definition of Done

- [ ] guardOutcome gilt auf dem unter der Sperre gelesenen Ticket; Test mit zwei gleichzeitigen Moves: genau einer endet mit outcome_not_yours

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

