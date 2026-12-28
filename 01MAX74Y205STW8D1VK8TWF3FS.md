---
id: 01MAX74Y205STW8D1VK8TWF3FS
title: "Ein kleines Board fuer kleine Aufgaben, auf das der Teamlead leichte Tickets legt"
status: backlog
ready: false
creator: Berk
goal: "jaira liefert einen Board-Typ fuer kleine Aufgaben mit kurzer Lane-Kette, und der Teamlead legt Tickets nach Groesse und Risiko darauf statt immer auf das volle Board."
context: |-
  Fuer kleine Aufgaben ist die volle Lane-Kette zu schwer. Es fehlt ein kleines Board, auf das der Teamlead solche Tickets legt.
  Ausloeser: Vergleich ueber sieben Features vom 28.12.2026 (ein Lauf je Zelle): jaira brauchte 6- bis 8-mal so viele Tokens; bei zwei der sieben Features brachte der volle Ablauf mit Opus keine bessere Note.
  Berks Entscheidung vom 28.12.2026: kein Ueberspringen einzelner Lanes, sondern ein eigenes kleineres Board; der Teamlead entscheidet, welche Tickets dorthin gehen.
  Schon da: jaira boards create --type (Y2C9QN), Beschreibung je Board, und jaira-teamlead waehlt das Board nach der Beschreibung (core/role/builtin/jaira-teamlead/SKILL.md, "A new ticket goes on the board its subject belongs to"). Es fehlt dort die Wahl nach Groesse und Risiko, nicht nur nach Thema.
  Ein frisches Board ohne critique, optimize und testing ist schon fast so ein Board.
  Erste Skizze: todo, in-progress, review (frischer Agent), signoff, done. Welche Lanes und Modelle es werden, sagt der laufende Benchmark (Berks Rechner: ~/jaira-bench/ERGEBNISSE.md), der einen leichten Arm mitmisst.
definition-of-done: "jaira boards create <name> --type <kleiner Typ> legt das kleine Board an, und jaira boards types nennt es mit seinem Zweck; Test"
tags:
  - lanes
blocked-by: []
related:
  - 01M5659DPY9FK72XVMZFY2C9QN
  - 01M6PDEWCNE5PBHCX4EZE06PWN
  - 01MAX74VGC2HEWM5T54EQE6JH6
commits: []
created-at: 2026-12-28T02:19:53Z
updated-at: 2026-12-28T02:19:53Z
---

# Ein kleines Board fuer kleine Aufgaben, auf das der Teamlead leichte Tickets legt

## Definition of Done

- [ ] jaira boards create <name> --type <kleiner Typ> legt das kleine Board an, und jaira boards types nennt es mit seinem Zweck; Test
- [ ] Lanes, Prompts und Modellstufen des Typs sind mit dem Benchmark-Ergebnis begruendet, das am Ticket steht
- [ ] jaira-teamlead sagt, welches Ticket auf das kleine und welches auf das volle Board geht (Groesse und Risiko); ein Test pinnt den Text
- [ ] Ein Ticket, das sich als zu gross herausstellt, wechselt ohne Datenverlust auf das volle Board; Test
- [ ] Release-Note

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

