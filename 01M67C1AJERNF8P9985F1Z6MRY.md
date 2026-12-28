---
id: 01M67C1AJERNF8P9985F1Z6MRY
title: "Settings bekommt eine Seite Boards: Liste wie im b-Fenster, Zweck, Lane-Ansicht mit Prompts, und Board anlegen mit Lane-Schnellauswahl"
status: human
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
updated-at: 2026-12-28T01:06:44Z
updated-by: Berk
claimed-by: worker-1z6mry
claimed-at: 2026-11-30T04:00:39Z
question: "Board anlegen 'leer erlaubt': (A, empfohlen) Checkliste startet ohne Haken, anlegen braucht mindestens eine Lane - klein, kein Formatwechsel; (B) echtes Board mit 0 Lanes - aendert was ein Board auf Platte ist (order-Datei statt Lane-Datei), alle Board-Leser muessen 0 Lanes vertragen, Lanes nur per Hand nachtraeglich; (C) 0 Haken = Lanes des heutigen Boards. Details in der Notiz."
---

# Settings bekommt eine Seite Boards: Liste wie im b-Fenster, Zweck, Lane-Ansicht mit Prompts, und Board anlegen mit Lane-Schnellauswahl

## Definition of Done

- [ ] Settings-Eintrag Boards unter Lanes mit Liste (aktive zuerst), Zweck, Lane-Ansicht mit Prompts, q zurueck; Test
- [ ] Board anlegen: Lane-Checkliste, leer erlaubt, i zeigt Einzeiler; Board landet auch im Katalog; Test
- [ ] Die Taste B auf der Lane-Seite entfaellt
- [ ] Release-Note-Zeile
- [ ] 'jaira boards' zeigt je Board aktiv/inaktiv und '--json' gibt es aus (aus 57TDND uebernommen, Teamlead 2026-11-30); Test
- [ ] jaira-teamlead ordnet neue Tickets nur aktiven Boards zu; ein Test pinnt den Skill-Text (aus 57TDND uebernommen, Teamlead 2026-11-30)
- [ ] Ein Board mit 0 Lanes laesst sich anlegen, auswaehlen, in den Katalog legen und wieder oeffnen, ohne Fehler; Test
- [ ] Nach Auswahl eines Boards zeigt die Seite dessen Graph-Ansicht statt einer eigenen Lane-Liste, sobald T00F1K auf master ist; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 02:39 · Berk** — Teamlead 2026-11-30: Basis. Braucht 4G07X9 (Katalog, boards create, Taste B) UND KVMG0K (aktive Boards, b-Fenster) - beide in signoff, nicht auf master, beide ueber 1000 Commits hinter master. Zweig feat/1z6mry von origin/master, dann origin/feat/4G07X9-boards-catalogue und origin/feat/KVMG0K-board-switch hineinmergen. Mit git merge-tree geprueft: 4G07X9 geht sauber; KVMG0K hat einen Konflikt in core/gitrepo/git.go. Der PR dieses Tickets zeigt deren Commits mit, bis sie gemergt sind. Zwei DoD-Punkte kommen aus 57TDND (boards zeigt aktiv, Teamlead nimmt nur aktive).
- **2026-11-30 04:02 · Berk** — worker-1z6mry: base gemergt (14f0c1d9b 4G07X9 sauber; 0e63bf574 KVMG0K, Konflikt core/gitrepo/git.go: IsSHA (master) und FirstAuthor (KVMG0K) beide behalten, gitrepo-Tests gruen, go vet ./... gruen). CLAUDE.md/AGENTS.md: die 4G07X9-Zeile zu 'jaira boards create'/'boards types' ist dessen gewollte Aenderung, keine Board-Drift - behalten. Ohne Rueckfrage entschieden (widersprechen erlaubt): (1) Checkliste startet ohne Haken, wie im Kontext '[ ] Feature Ideas, [ ] Backlog' - bisher waren die Lanes des heutigen Boards vorangekreuzt; (2) Boards-Seite: j/k waehlen, enter Lane-Ansicht, n neues Board, space aktiv/inaktiv (wie im b-Fenster), q/esc zurueck; (3) Lane-Ansicht: h/l Tab wechseln, j/k Prompt scrollen, q zurueck; (4) i zeigt Lane.Description als Einzeiler; (5) boardForm wandert aus laneScreen heraus und wird von der Boards-Seite benutzt, Zeilenordnung aus openBoards() als gemeinsame Funktion.
- **2026-11-30 04:02 · Berk** — worker-1z6mry: OFFENE FRAGE 'leer erlaubt'. Heute ist ein Board nur ein Board, wenn .jaira/boards/<name>/lanes/ eine Lane-Datei hat (core/lane/boards.go Boards/LoadBoard/hasLaneFiles); CreateBoardWithLanes lehnt 0 Lanes ab ('a board needs at least one lane', core/lane/boardtypes.go:216). Kein Kommando und keine TUI-Seite fuegt einem benannten Board Lanes hinzu (lane.Add schreibt nur .jaira/lanes/). Optionen: (A, empfohlen) Checkliste startet leer, anlegen braucht mindestens einen Haken - klein, kein Formatwechsel, Fehlermeldung im Formular. (B) Board mit 0 Lanes wird echt: eine order-Datei macht es zum Board; Boards/LoadBoard/SaveToCatalogue/Adopt/b-Fenster/Board-Ansicht/jaira create --board muessen 0 Lanes vertragen; Lanes kommen danach nur per Hand-Datei dazu - deutlich groesser, aendert was ein Board auf Platte ist. (C) 0 Haken = Board mit den Lanes des heutigen Boards - klein, aber 'leer' heisst dann 'Standard', ueberraschend.
- **2026-12-28 01:06 · Berk** — Berk 28.12.2026: Antwort auf die offene Frage - ein Board darf leer starten, so stand es schon im Ticket. Also Option B: ein Board mit 0 Lanes ist ein echtes Board. Dazu passt der Wunsch vom selben Tag: nach Auswahl eines Boards zeigt die Seite dessen Graph-Ansicht, und Lanes werden dort hinzugefuegt (JV6Q8C und Folgeticket). Damit kommen Lanes in ein leeres Board nicht nur per Hand-Datei.
