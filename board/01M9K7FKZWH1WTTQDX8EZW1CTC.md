---
id: 01M9K7FKZWH1WTTQDX8EZW1CTC
title: "Bestehende Boards ziehen auf das neue Dateiformat um, gemischte Teams brechen nicht"
status: backlog
ready: false
creator: Sascha
goal: "Board-Daten tragen den neuen Namen, und ein Team mit alten und neuen Binaries verliert waehrend des Umstiegs nichts."
context: |-
  Entschieden am 2026-12-11 (Alex): auch das Dateiformat wird umbenannt, nicht nur der Befehl.
  Betroffen: .jaira/ im Repo, refs/jaira/* auf dem Remote, jaira/board-Snapshot-Branch, ~/.jaira/ (settings, secrets, Cache).
  Das Risiko: Teammate A hat schon das neue Binary, B noch 0.6.x. B schreibt weiter nach refs/jaira/*, A liest refs/<neu>/*. Tickets gehen scheinbar verloren.
  Darum muss das neue Binary eine Zeit lang beide Orte lesen, und ein altes Binary muss merken, dass das Board umgezogen ist.
  Vorbild im Code: die Milestone-Migration auf ID-Namen (docs/COMMANDS.md, jaira fetch) - alte Refs bleiben, Schreibvorgaenge alter Builds werden eingemischt.
  Haengt am neuen Namen und an Ticket 01M9K7FFS1KCVA7AXNP07K5SWE.
definition-of-done: "<neu> migrate (oder der erste Lauf) verschiebt .jaira/ nach .<neu>/ und refs/jaira/* nach refs/<neu>/*; zweiter Lauf aendert nichts"
tags:
  - concurrency
blocked-by:
  - 01M9K7FFS1KCVA7AXNP07K5SWE
related: []
commits: []
created-at: 2026-12-11T18:57:37Z
updated-at: 2026-12-11T18:57:37Z
---

# Bestehende Boards ziehen auf das neue Dateiformat um, gemischte Teams brechen nicht

## Definition of Done

- [ ] <neu> migrate (oder der erste Lauf) verschiebt .jaira/ nach .<neu>/ und refs/jaira/* nach refs/<neu>/*; zweiter Lauf aendert nichts
- [ ] Test: altes Binary schreibt nach refs/jaira/* nach der Migration; das neue Binary zeigt dieses Ticket
- [ ] Ein 0.6.x-Binary auf einem migrierten Board meldet 'Board umgezogen, bitte upgraden' statt eines leeren Boards
- [ ] ~/.jaira/ wird nach ~/.<neu>/ uebernommen, Secrets eingeschlossen; go test ./... -race gruen
- [ ] Release-Note mit '- ! ' fuer die Migration

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

