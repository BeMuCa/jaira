---
id: 01M9K7FFS1KCVA7AXNP07K5SWE
title: "Das Werkzeug heisst <neuer Name>: Befehl, Skills, Plugin, Doku"
status: backlog
ready: false
creator: Sascha
goal: "jaira bekommt seinen neuen Namen, ohne dass bestehende Boards brechen."
context: |-
  Entschieden am 2026-12-11 (Alex): jaira wird umbenannt, und zwar vollstaendig (siehe Folgeticket fuer Dateiformat und Migration).
  Offen, vor dem Start klaeren: der neue Name. Noch nicht gewaehlt (Alex/Berk).
  Dieses Ticket ist nur die sichtbare Haelfte: Binary, Befehle, Skills jaira-*, Cockpit-Plugin, CLAUDE.md/AGENTS.md-Block, README, Release-Pipeline.
  Dateiformat (.jaira/, refs/jaira/*, ~/.jaira/) bleibt in diesem Ticket unveraendert, damit es allein auslieferbar ist.
  Der alte Befehl 'jaira' muss weiter funktionieren (Alias/Shim mit Hinweis), weil Agenten und Skripte ihn fest aufrufen.
  Rust-Rewrite ist ausdruecklich NICHT Teil davon (abgelehnt, siehe docs/STACK.md).
definition-of-done: "<neu> --help und alle Befehle laufen auf einem bestehenden .jaira-Board unveraendert"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-11T18:57:33Z
updated-at: 2026-12-11T18:57:33Z
---

# Das Werkzeug heisst <neuer Name>: Befehl, Skills, Plugin, Doku

## Definition of Done

- [ ] <neu> --help und alle Befehle laufen auf einem bestehenden .jaira-Board unveraendert
- [ ] 'jaira <cmd>' funktioniert weiter und sagt einmal auf stderr, dass der Befehl jetzt <neu> heisst
- [ ] Skills, Plugin und der generierte CLAUDE.md-Block tragen den neuen Namen; <neu> update --roles --lanes ersetzt die alten
- [ ] Release-Note mit '- ! ' fuer die Umbenennung

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

