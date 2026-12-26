---
id: 01MAS5K697T55W8JBGB6TC2VR4
title: Eine Uebersicht zeigt alle Worker auf allen Rechnern der Person
status: backlog
ready: false
creator: Sascha
goal: "Ein Blick zeigt, was gerade wo laeuft und was auf die Person wartet, am Handy wie beim Teamlead."
context: |-
  Heute zeigt der Overview nur die Worker, die eine Cockpit-Session auf ihrem eigenen Rechner sieht. Was auf einem zweiten Rechner laeuft, steht dort nicht.
  Wunsch: Alex am 26.12.2026, 'was passiert gerade und wo'.
  Grundlage: die Rueckmeldungen aus MXTWXJ. Sie kommen nur bei Ereignissen; ein Rechner, der still ist, muss deshalb als 'zuletzt gehoert um' erscheinen und nicht als laufend.
definition-of-done: "Je Worker: Rechner, Projekt, Ticket, Lane, seit wann, Zustand, wartet auf die Person ja oder nein; im Web und als jaira-Befehl mit --json; Test"
tags:
  - web
  - cockpit
blocked-by:
  - 01MAS5K1QEDG315CX6XGMXTWXJ
related:
  - 01MAS2NFNPP34HNDCVZARJFNYS
commits: []
created-at: 2026-12-26T12:35:46Z
updated-at: 2026-12-26T12:35:46Z
---

# Eine Uebersicht zeigt alle Worker auf allen Rechnern der Person

## Definition of Done

- [ ] Je Worker: Rechner, Projekt, Ticket, Lane, seit wann, Zustand, wartet auf die Person ja oder nein; im Web und als jaira-Befehl mit --json; Test
- [ ] Ein Rechner ohne Nachricht seit einer festen Zeit ist als 'zuletzt gehoert um' markiert; Test
- [ ] Projektnamen und Tickets eines Rechners sieht nur die Person selbst, nie jemand anderes auf dem Ref; Test
- [ ] Bei 390 und 1440 px ohne seitliches Scrollen, hell und dunkel, mit Screenshots geprueft
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

