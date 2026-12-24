---
id: 01MAKHBB6NQHJKNMGA72WKMZ1K
title: "jaira web: Overview des Cockpits am Handy - Worker, Queue, Pull Requests, Log und Berichte"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Person sieht am Handy, welche Worker laufen, was ansteht und was in den letzten Tagen geschah, ohne an den Rechner zu gehen."
context: |-
  Welche Worker laufen, die Queue, die Pull Requests und das Log zeigt nur das Overview-Fenster des Cockpits am Rechner.
  Entschieden von Alex am 2026-12-24:
  - Die Seite weiss nichts selbst: sie legt eine Bitte ab, ein offenes Cockpit fuehrt sie mit seinem eigenen Code aus und schreibt die Antwort zurueck, die Seite zeigt sie. So wie Execute heute (KZ1CGZ).
  - Bitten und ihre Antworten gibt es nur nach Face ID (Sitzung aus KZ1CGZ, core/phone); ohne laufendes Cockpit sagt die Seite das.
  - Teil von Release 0.7.0. Reihenfolge: erst Uebersetzen/Erklaeren samt Weg, dann Antworten, dann Overview; alle drei aendern register.tsx und core/web.
  Was es gibt: overview.ts liest die Daten, overview-pane.tsx zeichnet sie (Tabs Queue, Log, Workers); 'Held back' haelt die Berichte der Worker.
  Nur lesen: hier aendert nichts etwas am Board oder an einem Worker.
  Berichte gehoeren der Session, die sie bekam: laufen mehrere Cockpits, muss die Seite sagen, von welchem sie stammen.
definition-of-done: "Ansicht Workers: jeder Agent mit Ticket, Lane, Zustand und Dauer, dazu Kontext und Cache wie im workers-Werkzeug; wer auf einen Dialog wartet, faellt auf; Test"
tags:
  - web
  - cockpit
blocked-by:
  - 01MAKHB897AB16X4MQ13KTASHP
related:
  - 01M6H731JRQMNRBG1Y9XZMN3MW
follows: 01MAJKK1Q0EMA70YNV2QKZ1CGZ
commits: []
created-at: 2026-12-24T08:05:45Z
updated-at: 2026-12-24T08:05:45Z
---

# jaira web: Overview des Cockpits am Handy - Worker, Queue, Pull Requests, Log und Berichte

## Definition of Done

- [ ] Ansicht Workers: jeder Agent mit Ticket, Lane, Zustand und Dauer, dazu Kontext und Cache wie im workers-Werkzeug; wer auf einen Dialog wartet, faellt auf; Test
- [ ] Ansichten Queue, Pull Requests und Log zeigen dasselbe wie das Overview-Fenster, aus denselben Funktionen in overview.ts; Test an denselben Beispielen
- [ ] Die Berichte der Worker sind lesbar, die zurueckgehaltenen eingeschlossen, mit der Session, von der sie stammen; Test
- [ ] Jede Ansicht sagt, wie alt ihr Stand ist, und laesst sich neu laden; ohne Cockpit steht der letzte Stand mit Alter da; Test
- [ ] Ohne Face-ID-Sitzung gibt der Server keine dieser Daten heraus; Test
- [ ] Lesbar auf 390 px Breite ohne seitliches Scrollen; mit Screenshot geprueft
- [ ] docs/PHONE.md und core/release/notes/<ID>.md beschreiben die Ansichten

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

