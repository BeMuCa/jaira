---
id: 01M8MV5W63Y3CBDT8CHNCG7QZQ
title: Ein Board laesst sich duplizieren; das mitgelieferte Default-Board bleibt unveraendert und eine Kopie meldet neue Lane-Versionen
status: backlog
ready: false
creator: Berk
goal: "Wer Lanes anpassen will, dupliziert ein Board (default -> 'default (1)') und aendert die Kopie; bringt ein jaira-Update neue Lane-Prompts, zeigt die Kopie das an und laesst das Update pro Lane uebernehmen."
context: |-
  Heute: jaira update --lanes ersetzt nur Lane-Dateien, die byte-gleich einer frueher ausgelieferten Version sind (core/lane/refresh.go RefreshShipped), auf allen Boards des Repos. Eine von Hand geaenderte Lane wird nur genannt (exit 3), nie zusammengefuehrt; eine neu ausgelieferte Lane wird keinem Board hinzugefuegt ('adding a lane is jaira lanes add'). Wer eine Lane anpasst, bekommt also nie wieder Prompt-Verbesserungen und merkt es kaum.
  Wunsch berkc 30.11: das Default-Board selbst soll nicht anpassbar sein; anpassen nur an einer Kopie. Die Kopie merkt sich, von welcher Lane-Version sie abstammt. Neue Version verfuegbar -> kleine Marke (Pfeil nach oben) rechts oben an der Lane, Frage 'Update uebernehmen?'.
  Verwandt: Y2C9QN (Board aus Board-Typ anlegen, Milestone abnahme-2026-11), core/lane/share.go Drift (vergleicht Lanes mit einem Katalog).
  Offen fuer brainstorm: 3-Wege-Merge (Basis = Abstammungsversion) oder nur ersetzen/behalten; was mit Boards passiert, die heute schon editierte Lanes haben; ob neue Lanes einer neuen Version auch angeboten werden.
definition-of-done: Ein Befehl legt eine Kopie eines Boards mit allen Lane-Dateien an; jede kopierte Lane merkt sich ihre Herkunftsversion
tags:
  - cli
  - tui
blocked-by: []
related: []
follows: 01M5659DPY9FK72XVMZFY2C9QN
commits: []
created-at: 2026-11-29T23:45:22Z
updated-at: 2026-11-29T23:45:22Z
---

# Ein Board laesst sich duplizieren; das mitgelieferte Default-Board bleibt unveraendert und eine Kopie meldet neue Lane-Versionen

## Definition of Done

- [ ] Ein Befehl legt eine Kopie eines Boards mit allen Lane-Dateien an; jede kopierte Lane merkt sich ihre Herkunftsversion
- [ ] Eine Aenderung an einer Lane des mitgelieferten Default-Boards wird verweigert und nennt den Kopier-Befehl
- [ ] Nach einem jaira-Upgrade mit neuer Lane-Version zeigt das Board an der betroffenen Lane der Kopie eine Marke; ein Tastendruck zeigt den Unterschied und uebernimmt ihn oder behaelt die eigene Fassung
- [ ] Release-Note core/release/notes/<ID>.md, eine Zeile je Aenderung

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

