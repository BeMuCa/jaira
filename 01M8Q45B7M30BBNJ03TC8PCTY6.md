---
id: 01M8Q45B7M30BBNJ03TC8PCTY6
title: "Board-Ansicht mit z und Lane-Fokus zurueck auf den alten Stand (ca. Ende August): keine Strich-Unterteilung, keine zusammengelegten Streifen, keine auf volle Breite gezogene Lane"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Das Board sieht mit und ohne z wieder aus wie im alten Stand, den Berk als deutlich besser kennt, und z laesst bei einem Filter ohne Treffer nicht nur leere Streifen uebrig."
context: |-
  Berk 30.11., zwei Screenshots aus jaira 0.6.10-dggq8q (master + DGGQ8Q):
  (1) Board requirementsgenie, Filter h2E aktiv, z an: es bleiben nur drei duenne Streifen 'FBBTPIC', 'Optimize' (Cursor) und 'THRHDB' - mehrere leere Lanes sind zu EINEM Streifen mit Anfangsbuchstaben zusammengelegt, auch die Cursor-Lane ist duenn, kein Ticket sichtbar.
  (2) Eine Lane (HITL, 1 Ticket) ist ueber die ganze Terminalbreite gezogen, mit einer Strich-Linie unter dem Kopf; links ein Streifen 'FBBTPICOT', rechts ein Streifen 'Review—Human Review—Done—Blocked' mit Strichen zwischen den Lane-Namen.
  Berk: 'das Tickets mit Strich unterteilen auf jeden Fall raus. Wir wollen wirklich die alte Version zurueck. Mit welchem Ticket wurde es so umgestellt?'
  Bekannt: Breitenformel seit 27.08. (QPJNQP) unveraendert, minColWidth=22 internal/tui/view.go:81, thinColWidth=4 :87, boardFit :207-237. Lane-Fokus/zusammengelegte Streifen kamen spaeter (internal/tui/lanefocus.go, Kommentar :44 nennt 22-34). Welche Tickets das eingefuehrt haben, ist Teil dieses Tickets.
  T6P2AV (Min/Max-Breite, signoff) ist evtl. unnoetig, wenn der alte Stand zurueck ist - Berk entscheidet nach Ansehen.
definition-of-done: "Notiz am Ticket: welche Commits/Tickets die zusammengelegten Streifen, die Strich-Unterteilung und die gestreckte Einzel-Lane eingefuehrt haben, mit Datum und sha"
tags:
  - tui
blocked-by: []
related:
  - 01M8Q25SYR3VMVA095G5T6P2AV
follows: 01M8N2J01TWTRC731TWMDGGQ8Q
commits: []
created-at: 2026-11-30T21:00:51Z
updated-at: 2026-11-30T21:04:08Z
updated-by: Berk
claimed-by: 8pcty6-worker
claimed-at: 2026-11-30T21:04:08Z
---

# Board-Ansicht mit z und Lane-Fokus zurueck auf den alten Stand (ca. Ende August): keine Strich-Unterteilung, keine zusammengelegten Streifen, keine auf volle Breite gezogene Lane

## Definition of Done

- [ ] Notiz am Ticket: welche Commits/Tickets die zusammengelegten Streifen, die Strich-Unterteilung und die gestreckte Einzel-Lane eingefuehrt haben, mit Datum und sha
- [ ] Mit z zeigt das Board jede leere Lane als eigenen duennen Streifen wie im alten Stand, keine zusammengelegten Streifen mit Strichen; ein Test zeigt es
- [ ] Die Strich-Unterteilung aus Berks Screenshot ist weg; ein Test zeigt es
- [ ] Der Tastatur-Fix aus DGGQ8Q bleibt erhalten
- [ ] seen by a person: Berk hat das Board mit und ohne z und mit Filter in seinem Terminal angesehen
- [ ] Release-Notiz in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

