---
id: 01MAXW0W7Z7TT219ZJNSNHE8HV
title: "jaira snapshot scheitert fuer immer, wenn der Snapshot-Branch auf dem Remote geloescht wurde"
status: backlog
ready: false
creator: alex
goal: "jaira snapshot legt den Branch neu an, wenn er auf dem Remote fehlt."
context: |-
  Ist der Branch jaira/board auf dem Remote geloescht und lokal noch da, scheitert jeder Snapshot aus diesem Klon mit Exit 1: 'the ticket moved since it was read ... (stale info)'. Im Hintergrundlauf sieht das niemand; es gibt keine Sicherung mehr und kein Ref wird abgeraeumt.
  Nachstellen: git push origin :refs/heads/jaira/board, ein Ticket aendern, jaira snapshot zweimal.
  Ursache: core/snapshot/snapshot.go bei etwa 127-152 laesst 'couldn't find remote ref' durch und nimmt dann den alten lokalen Branch als Lease, den der Remote nicht hat.
  Seit fe864ec705, also vor 2XBQ9C. Gefunden vom Bughunt von 2XBQ9C.
definition-of-done: "Nach dem Loeschen des Branches auf dem Remote legt jaira snapshot ihn wieder an, Exit 0; Test, ohne die Aenderung rot"
tags:
  - core
  - refs
blocked-by: []
related: []
follows: 01MAXTTQCNVRWZZJKMWQ2XBQ9C
commits: []
created-at: 2026-12-28T08:24:40Z
updated-at: 2026-12-28T08:24:40Z
---

# jaira snapshot scheitert fuer immer, wenn der Snapshot-Branch auf dem Remote geloescht wurde

## Definition of Done

- [ ] Nach dem Loeschen des Branches auf dem Remote legt jaira snapshot ihn wieder an, Exit 0; Test, ohne die Aenderung rot
- [ ] Zwei gleichzeitige Snapshots ueberschreiben sich weiter nicht; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

