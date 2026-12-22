---
id: 01M6PDEWCNE5PBHCX4EZE06PWN
title: Der Teamlead schneidet eine grosse Aufgabe in mehrere kleine Tickets
status: backlog
ready: false
creator: BeMuCa
goal: "Der Teamlead prueft jedes Ticket vor dem Anlegen gegen eine feste Groessenregel und schneidet, was sie reisst, in mehrere Tickets, die einzeln reviewbar sind und mit follows/blocked-by verbunden werden."
context: |-
  Was schief ist (Berk, 2026-11-05): der Teamlead legt oft zu grosse Tickets an statt mehrerer kleiner. Ein Beispiel aus dieser Sitzung: XZBF0V buendelt sechs Worker-Regeln in einem Ticket.
  Folge: lange Lane-Laeufe, Critique-Schleifen ueber viele Themen, ein Review, das alles auf einmal pruefen muss.
  Heute: jaira-teamlead/SKILL.md hat keine Groessenregel. jaira-role-brainstorm/SKILL.md hat einen Abschnitt 'Splitting' (Zeile 40) - der Teamlead nutzt ihn nicht.
  Vorschlag fuer die Regel, im Ticket zu entscheiden: ein Ticket ist eine Aenderung, die ein Reviewer in einem Durchgang liest; hoechstens vier DoD-Punkte; ein Subsystem; 'und' im Titel ist ein Warnzeichen.
  Zusammenhang: das Interview-Ticket derselben Milestone ruft brainstorm; dieses Ticket legt die Regel fest, die dabei gilt.
definition-of-done: "jaira-teamlead/SKILL.md nennt die Groessenregel und was bei Verletzung passiert (schneiden, verbinden, nennen)"
tags:
  - docs
blocked-by: []
related: []
commits: []
created-at: 2026-11-05T17:52:42Z
updated-at: 2026-12-22T20:13:47Z
assignee: Sascha
updated-by: Sascha
---

# Der Teamlead schneidet eine grosse Aufgabe in mehrere kleine Tickets

## Definition of Done

- [ ] jaira-teamlead/SKILL.md nennt die Groessenregel und was bei Verletzung passiert (schneiden, verbinden, nennen)
- [ ] Die Regel steht auch in jaira-role-brainstorm unter Splitting, gleich formuliert
- [ ] Auf einem Scratch-Board nachgestellt: eine Aufgabe mit drei Themen wird zu drei verbundenen Tickets

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 20:13 · Sascha** — Messung (teamlead, 2026-12-22), 118 Tickets im Logbook seit 15.11.2026, nach geaenderten Zeilen ohne .jaira: bis 300 Zeilen (47): 2,7 Runden, 0,30 Blocker je Ticket; 301-800 (43): 5,2 Runden, 1,23 Blocker; ueber 800 (28): 8,8 Runden, 2,82 Blocker. Blocker je 1000 Zeilen fast gleich (1,9 / 2,4 / 2,3). Kosten je Zeile, nur 51 Tickets mit Kostendaten: klein 4,2-mal, mittel 1,6-mal so teuer wie gross. Also: schneiden senkt die Runden, nicht die Fehler, und sehr kleine Tickets sind teuer. Grenzen: Zusammenhang, kein Beweis; DoD-Punkte kommen oft erst waehrend der Arbeit dazu.
- **2026-12-22 20:13 · Sascha** — Vorschlag fuer die Regel (teamlead, 2026-12-22, noch offen): schneiden, wenn mehr als etwa 800 Zeilen oder mehr als 8 DoD-Punkte zu erwarten sind; Stuecke mittelgross, nicht unter 300 Zeilen ohne eigenen Grund. Die Grenze 'hoechstens vier DoD-Punkte' aus dem Kontext waere danach zu eng. ZTP6AP legt fest, dass der Teamlead den Schnitt dem Menschen vorschlaegt.
