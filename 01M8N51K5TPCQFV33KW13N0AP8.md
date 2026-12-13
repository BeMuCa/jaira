---
id: 01M8N51K5TPCQFV33KW13N0AP8
title: "Board Map in der TUI: die Compact View zeigt alle aktiven Boards als Lane-Graphen und ihre Verbindungen"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "In einer Ansicht sieht man die Lane-Graphen aller aktiven Boards und wie sie ueber Join-, Uebergabe- und Diskussions-Lanes verbunden sind."
context: |-
  Was heute fehlt: Die Compact View (Taste v, internal/tui/pipeline.go, WFHPZT) zeigt den Lane-Graph eines Boards. Mehrere Boards zusammen sieht man nicht.
  Berk am 30.11.: 'Wir koennten die Lane-Graph-Sicht mit der Multi-Board-Geschichte kombinieren. Die Multi-Board-Sicht zeigt die aktiven Boards als Liste oder in einer groesseren Ansicht, wo man die Lane-Graphs pro Board sieht und wie sie ueber Join-, Discuss-Lanes usw. kombiniert sind.'
  Entwurf: eine zweite Stufe der Compact View. Je aktivem Board (KVMG0K, .jaira/active-boards) eine Zeile aus renderStep; Kanten und 'wartet 1/2' aus 'jaira boards map'. Enter auf einem Board oeffnet dessen Compact View.
  Erst bauen, wenn WFHPZT und KVMG0K auf master sind (beide in signoff) und 'jaira boards map' steht.
  Wartet auf Berks Freigabe des Schnitts: YTE87T steht dafuer mit Frage in human. Nicht vorher bauen. Der ganze Entwurf steht in der Notiz 'Brainstorm 2 (Teamlead, 2026-11-30)' auf YTE87T.
definition-of-done: "Aus der Compact View oeffnet eine Taste die Board Map: je aktivem Board ein Lane-Graph untereinander; Test"
tags:
  - tui
blocked-by:
  - 01M8N51GDXFWX16V2Y7G8469F5
related: []
follows: 01M4X5KRHB3FMQDH04Z1YTE87T
commits: []
created-at: 2026-11-30T02:37:48Z
updated-at: 2026-12-13T22:38:20Z
updated-by: Berk
---

# Board Map in der TUI: die Compact View zeigt alle aktiven Boards als Lane-Graphen und ihre Verbindungen

## Definition of Done

- [ ] Aus der Compact View oeffnet eine Taste die Board Map: je aktivem Board ein Lane-Graph untereinander; Test
- [ ] Verbindungen zwischen Boards und wartende Tickets sind sichtbar; bei schmalem Terminal wird gekuerzt statt umgebrochen; Test
- [ ] seen by a person: die Board Map mit zwei verbundenen Boards im Terminal
- [ ] Release-Note

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-09 12:54 · Berk** — Berk am 09.12.: Sobald die globale Board-Karte gebaut ist, Berk fragen, ob sie als eigenes Board ganz oben in die Reihenfolge der aktiven Boards soll: Shift+hoch zeigt dann Lanes Backlog und Feature-Ideen, eine Luecke, dann jedes Board als farbiger Block mit Statuszahlen (aktiv bearbeitet n, wartet auf Mensch n, done n) statt Tickets, und man sieht, welche Backlog-Tickets zu welchem Board gehen. Entwurf der Karte: Fable-Brainstorm vom 09.12.
- **2026-12-13 22:38 · Berk** — 13.12.2026 Berk: Entwurf der globalen Board-Karte angenommen. Schnitt 1 (Karte ohne Linien) ist jetzt ein eigenes Ticket, das diesem folgt. Dieses Ticket behaelt Schnitt 2: Linien zwischen Boards (Uebergabe gelesen/ungelesen, Share-Lane DEGZ5T, Join VBYDNG, Daten aus 8469F5). Taste: b aus der Graph-Ansicht, nicht 'zweite Stufe von v'; DoD 1 ist damit ueberholt. Spaeter Schnitt 3: Leben (Animation, Paar hervorheben, Worker-Zaehler).
