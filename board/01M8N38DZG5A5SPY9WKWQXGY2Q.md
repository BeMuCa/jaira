---
id: 01M8N38DZG5A5SPY9WKWQXGY2Q
title: "jaira epic rm nimmt keine ID heraus, deren Ticket es nicht mehr gibt"
status: backlog
ready: false
creator: Berk
goal: "jaira epic rm <epic> <id> nimmt eine Zeile heraus, deren Ticket weg ist, und sagt, dass das Ticket fehlte - wie milestone rm seit QT6ETN."
context: |-
  Gefunden beim Arbeiten an QT6ETN (milestone rm).
  Heute: internal/cli/epics.go:202 editEpic ruft resolveAll fuer add UND rm. resolveRef (internal/cli/tickets.go:1919) lehnt jede ID ohne Ticket ab: 'does not name a ticket here, so the link would point at nothing', exit 3.
  Folge: eine Epic-Zeile, deren Ticket geloescht wurde, laesst sich nur per Hand am Epic-Ref loswerden.
  Nicht in QT6ETN gefixt, weil core/epic.Assign (core/epic/epic.go:699) nur fertige IDs nimmt; der Fix braucht dort einen Abgleich gegen e.Members(), wie memberNamed in internal/cli/milestones.go (QT6ETN).
  Nicht nachgestellt, nur aus dem Code gelesen.
definition-of-done: "jaira epic rm <epic> <id einer fehlenden Ticket> nimmt die Zeile heraus, exit 0, und meldet, dass das Ticket fehlte"
tags:
  - cli
blocked-by: []
related: []
follows: 01M8N2J5W69DK9T1M8W0QT6ETN
commits: []
created-at: 2026-11-30T02:06:34Z
updated-at: 2026-11-30T02:06:34Z
---

# jaira epic rm nimmt keine ID heraus, deren Ticket es nicht mehr gibt

## Definition of Done

- [ ] jaira epic rm <epic> <id einer fehlenden Ticket> nimmt die Zeile heraus, exit 0, und meldet, dass das Ticket fehlte
- [ ] Test dafuer
- [ ] Release-Notiz in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

