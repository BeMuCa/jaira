---
id: 01M67C1AJERNF8P9985F1Z6MRY
title: "Settings bekommt eine Seite Boards: Liste wie im b-Fenster, Zweck, Lane-Ansicht mit Prompts, und Board anlegen mit Lane-Schnellauswahl"
status: backlog
ready: true
creator: berkc
assignee: Berk
goal: "Boards werden an einer Stelle in den Settings angesehen und angelegt, so wie Lanes: unter 'Lanes' steht 'Boards'."
context: |-
  Wunsch von berkc am 30.10.2026 (ersetzt die Taste B auf der Lane-Seite aus 4G07X9):
  - Settings: unter 'Lanes' ein Eintrag 'Boards'.
  - Links die Board-Namen, Reihenfolge wie im b-Fenster (KVMG0K): aktive mit Haken zuerst, dann der Rest.
  - Rechts Metadaten/Zweck des gewaehlten Boards.
  - Von dort in eine Lane-Ansicht: die Lanes des Boards als laengliche Tabs, so wie das Board aktiv aussaehe; jede Lane mit ihrem Prompt ansehbar. q zurueck zur Board-Auswahl.
  - Board anlegen: alle vorhandenen Lanes als Checkliste ([ ] Feature Ideas, [ ] Backlog ...) zum schnellen Ankreuzen; ein Board darf leer starten; i auf einer Lane zeigt einen Einzeiler, was sie tut.
  Baut auf 4G07X9 (Katalog, boards create) und KVMG0K (aktive Boards, .jaira/active-boards) auf - beide in signoff, nicht gemergt.
definition-of-done: "Settings-Eintrag Boards unter Lanes mit Liste (aktive zuerst), Zweck, Lane-Ansicht mit Prompts, q zurueck; Test"
tags:
  - tui
blocked-by: []
related:
  - 01M5GFAV1C3DV9NWZFXC4G07X9
  - 01M5GFAS95B6CDJQYQFCKVMG0K
  - 01M5659DPY9FK72XVMZFY2C9QN
commits: []
created-at: 2026-10-30T21:39:13Z
updated-at: 2026-11-30T04:00:39Z
updated-by: Berk
claimed-by: worker-1z6mry
claimed-at: 2026-11-30T04:00:39Z
---

# Settings bekommt eine Seite Boards: Liste wie im b-Fenster, Zweck, Lane-Ansicht mit Prompts, und Board anlegen mit Lane-Schnellauswahl

## Definition of Done

- [ ] Settings-Eintrag Boards unter Lanes mit Liste (aktive zuerst), Zweck, Lane-Ansicht mit Prompts, q zurueck; Test
- [ ] Board anlegen: Lane-Checkliste, leer erlaubt, i zeigt Einzeiler; Board landet auch im Katalog; Test
- [ ] Die Taste B auf der Lane-Seite entfaellt
- [ ] Release-Note-Zeile
- [ ] 'jaira boards' zeigt je Board aktiv/inaktiv und '--json' gibt es aus (aus 57TDND uebernommen, Teamlead 2026-11-30); Test
- [ ] jaira-teamlead ordnet neue Tickets nur aktiven Boards zu; ein Test pinnt den Skill-Text (aus 57TDND uebernommen, Teamlead 2026-11-30)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 02:39 · Berk** — Teamlead 2026-11-30: Basis. Braucht 4G07X9 (Katalog, boards create, Taste B) UND KVMG0K (aktive Boards, b-Fenster) - beide in signoff, nicht auf master, beide ueber 1000 Commits hinter master. Zweig feat/1z6mry von origin/master, dann origin/feat/4G07X9-boards-catalogue und origin/feat/KVMG0K-board-switch hineinmergen. Mit git merge-tree geprueft: 4G07X9 geht sauber; KVMG0K hat einen Konflikt in core/gitrepo/git.go. Der PR dieses Tickets zeigt deren Commits mit, bis sie gemergt sind. Zwei DoD-Punkte kommen aus 57TDND (boards zeigt aktiv, Teamlead nimmt nur aktive).
