---
id: 01M9RRX38QGD9S92NFD56PCCSD
title: "Board-Karte Schnitt 1: b aus der Graph-Ansicht zeigt Teamlead in der Mitte und alle aktiven Boards als Mini-Graph, noch ohne Linien"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Aus der Graph-Ansicht oeffnet b eine Karte aller aktiven Boards um einen Teamlead-Knoten, mit Pfeiltasten-Navigation, damit man alle Boards auf einen Blick sieht."
context: |-
  Was heute fehlt: Es gibt keine Ansicht ueber alle Boards eines Repos. Die Graph-Ansicht (WFHPZT) zeigt nur ein Board.
  Ausloeser: Berks Idee 09.12.2026 (Teamlead in der Mitte, Boards drumherum, Verbindungen, Pfeiltasten, Farben) und ein Brainstorm dazu (Fable). Berk am 13.12.2026: 'Vorschlag ist gut, setzen wir um'.
  Der Brainstorm teilt in drei Schnitte; dies ist Schnitt 1 (Karte ohne Linien). Schnitt 2 (Linien = Uebergaben/Join zwischen Boards) bleibt in 3N0AP8 und wartet auf DEGZ5T, VBYDNG, 8469F5.
  Inhalt Schnitt 1:
  - b in der Graph-Ansicht oeffnet die Karte; esc zurueck.
  - Mitte: fester Teamlead-Knoten mit Namen und 'n Fragen warten' (Tickets in human/signoff aller Boards). Keine Live-Session-Daten: eine Session kennt heute keine Rolle (core/session/session.go).
  - Rundherum je aktivem Board (KVMG0K) ein Mini-Graph: Name, offene Tickets, Worker; Lanes als ○ leer, ● mit Tickets, ◐ Agent arbeitet, ↺ Schleife, ◇ Menschen-Lane.
  - Boards mit Tickets in einer Menschen-Lane bekommen eine Markierung, oben rechts die Summe.
  - Pfeiltasten waehlen ein Board, enter sieht hinein (wird nicht das angezeigte Board), space bleibt nur im b-Fenster von KVMG0K.
  - Unter 110 Spalten und ab 9 aktiven Boards: Liste statt Ring.
  Nicht bauen: freie Linienfuehrung, Verbindungen in der Karte bearbeiten, Maus/Zoom/Knoten verschieben, Lane-zu-Lane-Verdrahtung.
  Basis: WFHPZT (Graph) und KVMG0K (aktive Boards), beide noch nicht auf master; T00F1K baut den Pro-Board-Graph um.
definition-of-done: b in der Graph-Ansicht oeffnet die Karte mit Teamlead-Knoten in der Mitte und je aktivem Board einem Mini-Graph; esc geht zurueck; Test
tags:
  - tui
blocked-by: []
related:
  - 01M857RDEP36JX7Y3S52WFHPZT
  - 01M5GFAS95B6CDJQYQFCKVMG0K
  - 01M9RRWJ76YQMT7AQRXYT00F1K
follows: 01M8N51K5TPCQFV33KW13N0AP8
commits: []
created-at: 2026-12-13T22:38:17Z
updated-at: 2026-12-15T11:15:49Z
updated-by: Berk
---

# Board-Karte Schnitt 1: b aus der Graph-Ansicht zeigt Teamlead in der Mitte und alle aktiven Boards als Mini-Graph, noch ohne Linien

## Definition of Done

- [ ] b in der Graph-Ansicht oeffnet die Karte mit Teamlead-Knoten in der Mitte und je aktivem Board einem Mini-Graph; esc geht zurueck; Test
- [ ] Der Teamlead-Knoten zeigt die Zahl der Tickets in Menschen-Lanes aller Boards, jedes Board mit solchen Tickets ist markiert; Test
- [ ] Pfeiltasten waehlen ein Board, enter zeigt es, esc kehrt zur Karte zurueck; Test
- [ ] Unter 110 Spalten oder ab 9 aktiven Boards zeigt die Karte eine Liste; Test
- [ ] seen by a person: Karte mit drei Boards bei 120 und bei 80 Spalten auf einem Testboard ohne Remote
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-15 11:15 · Berk** — Berk 15.12.2026 zu den offenen Fragen aus dem Brainstorm global.md (L490-L497): Share-Lane = eigene Lane. Teamlead-Erkennung: eher (c) fester Knoten ohne Live-Daten; nur der Teamlead des Nutzers selbst ist relevant. space auf der Karte schaltet ein Board aktiv/inaktiv (ergaenzen, KVMG0K hat es nur auf dem Board). enter auf einem Board macht es zum aktuellen Board. b mit je nach Ansicht anderer Bedeutung ist ok. Linien gehen von Board zu Board, nicht von Lane zu Lane. Zur Graph-Taste: G oeffnet den Graph, v und die Compact-Ansicht sind weg.
