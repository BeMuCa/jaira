---
id: 01MAS6GTJNCBAXZ6DKB3469JKD
title: Steuerzeichen aus einem Ticket-Ref erreichen das Terminal
status: backlog
ready: false
creator: Sascha
goal: "Text aus einem fremden Ticket kann das Terminal nicht steuern, egal welcher Befehl ihn ausgibt."
context: |-
  'jaira list' gibt den Lane-Namen eines Tickets ungereinigt aus.
  Beispiel: Ein Ref mit status: "\e]0;PWN\a\e[31mdone" schickt rohe Escape-Codes ans Terminal (jaira list | cat -v zeigt sie).
  Stelle: internal/cli/tickets.go:845, seit Commit 29a6fbb83.
  Wer Push-Rechte auf das Board hat, kann so Farben, Titel oder Cursor im Terminal der anderen veraendern.
  Gefunden vom Bug-Hunt auf V8EH26 am 26.12.2026. Dort ist nur 'jaira journal' geschuetzt: journal.OneLine in core/journal/journal.go entfernt Steuerzeichen.
  Offen: ob andere Ausgaben (show, next, resume, TUI) dieselbe Luecke haben, ist nicht geprueft.
definition-of-done: "Jede Textausgabe von Ticket-Feldern (list, show, next, resume, TUI) entfernt Steuerzeichen; ein Test ueber alle diese Befehle mit einem Lane-Namen und einem Titel, die Escape-Codes tragen"
tags:
  - cli
blocked-by: []
related: []
follows: 01MAS2NBY8CNTHKT8JSFV8EH26
commits: []
created-at: 2026-12-26T12:51:57Z
updated-at: 2026-12-26T12:51:57Z
---

# Steuerzeichen aus einem Ticket-Ref erreichen das Terminal

## Definition of Done

- [ ] Jede Textausgabe von Ticket-Feldern (list, show, next, resume, TUI) entfernt Steuerzeichen; ein Test ueber alle diese Befehle mit einem Lane-Namen und einem Titel, die Escape-Codes tragen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

