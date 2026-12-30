---
id: 01MB2RG48ECHNEE66FQ7J8M1B7
title: "Eine Fehlermeldung im Hintergrund unterbricht das Tippen nicht, und kein Buchstabe loest dabei eine Board-Taste aus"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Wer auf dem Board gerade Text eingibt, kann ungestoert zu Ende schreiben, auch wenn im Hintergrund etwas fehlschlaegt, und veraendert dabei nie aus Versehen ein Ticket."
context: |-
  Gefunden am 30.12.2026 im Review von DNKCYF, den Fehler gab es schon vorher.
  Kommt waehrend einer Eingabe (z. B. Begruendung, neuer Titel, Filter) eine Fehlermeldung aus dem Hintergrund, schliesst sie das Eingabefeld. Die naechsten getippten Buchstaben gelten dann als Board-Tasten: ein x archiviert die Karte ohne Rueckfrage.
  Archivieren laesst sich mit jaira restore rueckgaengig machen, aber man merkt es nicht unbedingt.
definition-of-done: Eine Meldung aus dem Hintergrund laesst jedes offene Eingabefeld mit seinem Text stehen und wird danach gezeigt; Test fuer alle Eingaben des Boards
tags:
  - tui
blocked-by: []
related: []
follows: 01MB271J56NWN8B5ZP9QDNKCYF
commits: []
created-at: 2026-12-30T05:59:18Z
updated-at: 2026-12-30T05:59:18Z
---

# Eine Fehlermeldung im Hintergrund unterbricht das Tippen nicht, und kein Buchstabe loest dabei eine Board-Taste aus

## Definition of Done

- [ ] Eine Meldung aus dem Hintergrund laesst jedes offene Eingabefeld mit seinem Text stehen und wird danach gezeigt; Test fuer alle Eingaben des Boards
- [ ] Buchstaben, die waehrend einer Eingabe getippt werden, loesen nie eine Board-Taste aus, auch nicht direkt nach einer Meldung; Test mit x
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

