---
id: 01MAXW0R9FS85YV12N8VCPBWXE
title: "Snapshot loescht den Ref eines Tickets, das aus dem Logbuch zurueckgeholt wurde"
status: backlog
ready: false
creator: alex
goal: "Ein zurueckgeholtes Ticket behaelt seinen Ref, solange es auf dem Board steht."
context: |-
  jaira snapshot loescht den Ref eines Tickets hier und auf dem Remote, obwohl es wieder auf dem Board steht.
  Weg dahin: jaira logbook, auf master pushen, jaira restore, auf master pushen, jaira snapshot. Ausgabe: 'landed and cleared from the refs: <ID>'. Danach zeigt git ls-remote keinen Ref; andere sehen das Ticket nicht, bis jemand es wieder schreibt.
  Ursache: Landed in core/gitref/gitref.go fragt 'git rev-list -1 <branch> -- .jaira/logbook/*/<id>*' und nimmt jeden Commit, der den Pfad je beruehrt hat, auch den, der die Datei wieder herausnahm. reap in core/snapshot/snapshot.go loescht daraufhin.
  Seit fe864ec705, also vor 2XBQ9C. Gefunden vom Bughunt von 2XBQ9C, nachgestellt in einem Wegwerf-Repo.
definition-of-done: "Nach logbook, restore und snapshot steht der Ref noch auf dem Remote; Test, ohne die Aenderung rot"
tags:
  - core
  - refs
blocked-by: []
related: []
follows: 01MAXTTQCNVRWZZJKMWQ2XBQ9C
commits: []
created-at: 2026-12-28T08:24:36Z
updated-at: 2026-12-28T08:24:36Z
---

# Snapshot loescht den Ref eines Tickets, das aus dem Logbuch zurueckgeholt wurde

## Definition of Done

- [ ] Nach logbook, restore und snapshot steht der Ref noch auf dem Remote; Test, ohne die Aenderung rot
- [ ] Ein Ticket, das im Logbuch oder Archiv des Zielbranches liegt, wird weiter abgeraeumt; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

