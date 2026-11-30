---
id: 01M8Q5H8DXAKQT9Z7FT3XG9MA2
title: "jaira logbook <milestone> zaehlt ein Mitglied, das sich nicht lesen laesst, als schon abgelegt"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Ein Milestone wird nur abgelegt, wenn jedes Mitglied wirklich abgelegt oder fertig ist; ein unlesbares Mitglied haelt das Ablegen auf und wird genannt."
context: |-
  Gefunden im Bughunt von 8PSE04 (30.11.), schon vorher vorhanden.
  internal/cli/logbook.go (Branch feat/8pse04, ~Zeile 401): in der Schleife ueber ms.Members() fuehrt 'if err != nil || s.LeftBehind(t) != nil { continue }' dazu, dass ein Ticket, dessen Datei kaputt ist oder nicht gelesen werden kann, als 'schon vom Board' gilt.
  Folge: 'jaira logbook <milestone>' legt den Milestone ab, obwohl ein Ticket darin noch offen sein kann - der Plan verschwindet vom Board, die Arbeit nicht.
  Der Fall LeftBehind (Kopie neben der abgelegten Fassung) ist gewollt und bleibt; nur der Lesefehler soll nicht mehr als 'fertig' zaehlen.
definition-of-done: Ein Milestone mit einem unlesbaren Mitglied wird nicht abgelegt; die Meldung nennt das Ticket und den Lesefehler; ein Test zeigt es
tags:
  - cli
blocked-by: []
related: []
follows: 01M8N2JREFGWFDFSN7FR8PSE04
commits: []
created-at: 2026-11-30T21:24:50Z
updated-at: 2026-11-30T21:24:50Z
---

# jaira logbook <milestone> zaehlt ein Mitglied, das sich nicht lesen laesst, als schon abgelegt

## Definition of Done

- [ ] Ein Milestone mit einem unlesbaren Mitglied wird nicht abgelegt; die Meldung nennt das Ticket und den Lesefehler; ein Test zeigt es
- [ ] Ein Mitglied, das abgelegt oder archiviert ist oder als zurueckgelassene Kopie erkannt wird, haelt das Ablegen weiter nicht auf; ein Test zeigt es
- [ ] Release-Notiz in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

