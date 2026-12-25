---
id: 01MAMQK9WKXADCVJH6KJM95NQG
title: "jaira web: Abnahme und Overview fuer Rechner und Handy"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Am Rechner nimmt man Tickets an und sieht den Stand der Arbeit so bequem wie am Handy, jeweils in einer Anordnung, die zum Bildschirm passt."
context: |-
  Alex am 2026-12-24: die Seite soll am Rechner und am Handy nutzbar sein, mit shadcn-svelte.
  Heute ist /waiting eine Spalte fuer 390 px: am Rechner viel leere Flaeche, langes Scrollen, Workers und Queue als gestapelte Karten.
  Der Grundrahmen kommt aus dem Ticket davor. Die Karten und kurzen Meldungen aus RQ4TKC sind mit Alex abgestimmt und bleiben.
definition-of-done: "Ein Entwurf beider Ansichten, Rechner und Handy, ist von Alex gesehen und bestaetigt, bevor Code entsteht (decision Alex 2026-12-24)"
tags:
  - web
  - acceptance
blocked-by:
  - 01MAMQK6E8XC4GNJ6F1FN5Q921
related: []
follows: 01MAMQK6E8XC4GNJ6F1FN5Q921
commits: []
created-at: 2026-12-24T19:14:11Z
updated-at: 2026-12-24T19:28:28Z
updated-by: Sascha
---

# jaira web: Abnahme und Overview fuer Rechner und Handy

## Definition of Done

- [ ] Ein Entwurf beider Ansichten, Rechner und Handy, ist von Alex gesehen und bestaetigt, bevor Code entsteht (decision Alex 2026-12-24)
- [ ] Abnahme am Rechner: links die Liste der wartenden Tickets und Fragen, rechts das offene Ticket mit Notizen, ok / fix / ticket, Text und Execute, ohne Seitenwechsel; am Handy bleibt eine Spalte
- [ ] Overview am Rechner: Workers, Queue, Pull requests, Log und Reports als Tabellen oder Listen, die eine Bildschirmbreite nutzen; Status als Punkt mit Wort, Einzelheiten beim Anklicken; am Handy kompakte Karten
- [ ] Die Nummer mit Runde und die kurzen Meldungen aus RQ4TKC sehen in beiden Ansichten gleich aus und behalten ihren Wortlaut
- [ ] Markierungen und getippter Text bleiben beim Wechsel des Tickets und der Fenstergroesse erhalten; Test
- [ ] Bei 390, 768 und 1440 px ohne seitliches Scrollen, hell und dunkel, mit Screenshots geprueft
- [ ] seen by a person: am Rechner und am iPhone ein Ticket geoeffnet und den Overview benutzt
- [ ] docs/PHONE.md und core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-24 19:28 · Sascha** — teamlead 2026-12-24: the mock is in ~/.claude/acceptance/jaira/mock-m95nqg/ (index.html to click, 8 screenshots), sent to Alex, not confirmed yet. Its choices: on the phone an open ticket fills the page; after Execute the result card with 'Next: <ID>'; on the computer text and Execute stay fixed below, the list can be dragged wider; notes carry icon and word. Left open there: unlock on a computer (CHNDPH), Epics, phone registration, connection errors, Queue group 'waiting for <colleague>', 'older' in Reports.
