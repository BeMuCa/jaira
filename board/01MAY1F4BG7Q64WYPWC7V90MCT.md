---
id: 01MAY1F4BG7Q64WYPWC7V90MCT
title: "Restore legt ein Ticket doppelt aufs Board, wenn die Datei dort anders heisst"
status: backlog
ready: false
creator: alex
goal: Nach jaira restore liegt jedes Ticket genau einmal auf dem Board.
context: |-
  jaira restore <datei> prueft nur, ob auf dem Board eine Datei gleichen Namens liegt, nicht, ob dort schon eine mit derselben ID liegt.
  Beispiel: <id>-neuer-titel.md auf dem Board, <id>-alter-titel.md im Archiv. jaira restore <id>-alter-titel.md endet mit Exit 0, danach zeigt jaira list das Ticket zweimal.
  Stelle: RestoreFrom in core/ticket/store.go, die Pruefung vor unreject. Alt, aus b4be15cdb.
  Meilensteine sind schon geschuetzt: checkMilestoneRestore in internal/cli/archive.go.
  Gefunden vom Bughunt zu 3VFAH9 am 2026-12-28, dort ausgefuehrt.
definition-of-done: "Restore weist eine Datei ab, deren ID schon auf dem Board liegt, nennt die vorhandene Datei und laesst das Archiv unveraendert; Test"
tags:
  - core
blocked-by: []
related: []
follows: 01MAXB75VG8DCB390BW93VFAH9
commits: []
created-at: 2026-12-28T09:59:50Z
updated-at: 2026-12-28T09:59:50Z
---

# Restore legt ein Ticket doppelt aufs Board, wenn die Datei dort anders heisst

## Definition of Done

- [ ] Restore weist eine Datei ab, deren ID schon auf dem Board liegt, nennt die vorhandene Datei und laesst das Archiv unveraendert; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

