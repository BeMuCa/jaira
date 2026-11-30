---
id: 01M8N51NTS2HRJF2W93NGCCHN4
title: "Ein Ticket faechert in Kind-Tickets auf und wartet in einer Join-Lane, bis sie geliefert haben"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Arbeit, die parallel laufen soll, wird zu Kind-Tickets, und das Eltern-Ticket laeuft erst weiter, wenn sie da sind."
context: |-
  Was heute fehlt: Ein Ticket hat genau eine Lane. Zwei Lanes zugleich gehen nicht.
  Berk am 30.11.: 'Kann man 2 Lanes parallel ansetzen?' Beispiel: 3 Agenten drehen die optimize-Schleife, daneben laeuft eine Skill-Lane.
  Entschieden im Brainstorm: status bleibt eine Lane (eine Menge daraus zu machen aendert Gates, Move, Loops, TUI und das Format). Parallel = Kinder (--parent) plus Join-Lane mit join-wait N.
  Offen fuer die Plan-Lane: braucht es ein Kommando ('jaira fanout <id> <n>'), oder reicht ein Absatz in jaira-worker und jaira-teamlead mit 'jaira create --parent'? Schreibende Kinder brauchen je einen eigenen Worktree.
  Erst nach der Lane-Art Join.
  Wartet auf Berks Freigabe des Schnitts: YTE87T steht dafuer mit Frage in human. Nicht vorher bauen. Der ganze Entwurf steht in der Notiz 'Brainstorm 2 (Teamlead, 2026-11-30)' auf YTE87T.
definition-of-done: "Ein Eltern-Ticket in einer Join-Lane laeuft erst weiter, wenn join-wait Kinder uebergeben haben; Test"
tags:
  - concurrency
blocked-by:
  - 01M8N51A5KBYYB7ANA4KVBYDNG
related: []
follows: 01M4X5KRHB3FMQDH04Z1YTE87T
commits: []
created-at: 2026-11-30T02:37:50Z
updated-at: 2026-11-30T11:45:13Z
updated-by: Berk
---

# Ein Ticket faechert in Kind-Tickets auf und wartet in einer Join-Lane, bis sie geliefert haben

## Definition of Done

- [ ] Ein Eltern-Ticket in einer Join-Lane laeuft erst weiter, wenn join-wait Kinder uebergeben haben; Test
- [ ] jaira-worker und jaira-teamlead beschreiben das Auffaechern in einem Absatz; ein Test pinnt den Text

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 11:45 · Berk** — Berk 30.11.: Kind-Tickets sind der Weg. Die Abhaengigkeit wird beim Anlegen festgelegt: Ticket A bekommt mit, dass es auf Ticket B wartet (z.B. blocked-by/depends-on B), und die Join-Lane laesst A erst weiter, wenn B die geforderte Lane erreicht hat. Pruefen, ob das vorhandene blocked-by dafuer reicht, statt ein neues Feld zu bauen.
