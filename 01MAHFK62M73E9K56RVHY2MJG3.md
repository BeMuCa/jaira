---
id: 01MAHFK62M73E9K56RVHY2MJG3
title: "jaira release verliert eine Notiz, die noch nicht gesendet ist"
status: backlog
ready: false
creator: Sascha
goal: "Ein Ticket gibt niemand frei, solange ein Schreibvorgang dazu noch in der Warteschlange liegt."
context: |-
  Was falsch ist: 'jaira release' loescht die Datei, obwohl eine Notiz noch nicht auf dem Ref ist. Die Notiz ist dann weder auf dem Ref noch im Arbeitsbaum.
  So passiert es: Remote nicht erreichbar, 'jaira note', Remote wieder da, 'jaira release'. Exit 0, 'is back on the board'. Das naechste 'jaira fetch' sendet die Notiz nicht; sie liegt nur noch in der Outbox-Datei im Zustandsordner, mit veralteter Lease.
  Ursache: core/refsync/refsync.go Release schreibt den Ref, ohne nach Wartendem zu fragen. Reject und das Auffrischen in Pull fragen (Pending, ErrUnsent).
  Gefunden vom bughunt zu 6XM7R2, zweimal nachgestellt; der Fehler war vorher da (19419ee230).
definition-of-done: Release mit wartendem Schreibvorgang wird mit ErrUnsent abgelehnt oder sendet ihn zuerst; Datei und Notiz bleiben; Test mit nicht erreichbarem Remote
tags:
  - concurrency
blocked-by: []
related: []
follows: 01MAHEHMA3AYESF3Y59T6XM7R2
commits: []
created-at: 2026-12-23T12:56:36Z
updated-at: 2026-12-23T12:56:36Z
---

# jaira release verliert eine Notiz, die noch nicht gesendet ist

## Definition of Done

- [ ] Release mit wartendem Schreibvorgang wird mit ErrUnsent abgelehnt oder sendet ihn zuerst; Datei und Notiz bleiben; Test mit nicht erreichbarem Remote

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

