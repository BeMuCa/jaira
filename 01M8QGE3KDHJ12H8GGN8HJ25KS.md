---
id: 01M8QGE3KDHJ12H8GGN8HJ25KS
title: "Brainstorm: Wissensgraph aus Tickets, Logbook, Milestones und Epics"
status: brainstorm
ready: false
creator: Berk
goal: "Entscheiden, ob jaira einen abgeleiteten Graphen ueber Tickets, Logbook, Milestones, Epics, Roads, Tags und Dateipfade bekommt, und wofuer genau - oder es begruendet verwerfen."
context: |-
  Anlass: berkc 30.11/01.12 - das Logbook (.jaira/logbook/) wird heute von niemandem genutzt; ein Graph koennte es nutzbar machen. berkc ist unsicher, ob das nuetzlich ist.
  Idee: nichts Neues speichern, sondern aus vorhandenen Feldern erzeugen (follows, parent, related, blocked_by, Milestone- und Epic-Zugehoerigkeit, Commits -> geaenderte Dateien) als eine JSON-Datei; Anwendungen z.B. ein planender Agent bekommt die 3 aehnlichsten erledigten Tickets, Duplikat-Check vor jaira create, 'was hat diese Datei noch angefasst'.
  Gesucht: ein Ticket zur Nutzung des Logbooks gibt es nicht (Suche 01.12 ueber alle offenen Tickets und das Logbook). Naechstes: HT600Q (Modell pro Lane an alten Tickets messen), VWPFJ8 (Lektionen).
  Vorher klaeren: Pros/Cons (Fable-Bericht 01.12 als Note), Ueberschneidung mit git log/grep/gitnexus, Token-Kosten des Einspeisens, Regel 'kleiner als paca'. berkc nannte ein Repo 'code trail' als moegliches Vorbild - pruefen.
  Messbar machen wie bei VWPFJ8: per lane-eval mit/ohne Graph.
definition-of-done: "Eine Note fasst Vorteile, Nachteile und guenstigere Alternativen zusammen und nennt eine Empfehlung"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-01T00:35:21Z
updated-at: 2026-12-01T00:37:10Z
assignee: Berk
updated-by: Berk
---

# Brainstorm: Wissensgraph aus Tickets, Logbook, Milestones und Epics

## Definition of Done

- [ ] Eine Note fasst Vorteile, Nachteile und guenstigere Alternativen zusammen und nennt eine Empfehlung
- [ ] berkc hat entschieden: umsetzen (dann Folge-Tickets mit konkretem Anwendungsfall) oder verwerfen (dann reject mit Grund)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

