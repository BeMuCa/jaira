---
id: 01M9WPNGQG8EB32ZTY09AK4BS2
title: "Tastenzeile: Warnzeichen und 'to file' sind unverständlich"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Vor der Tastenzeile steht nur, was man versteht und öffnen kann: das Warnzeichen sagt, mit welcher Taste die Warnungen aufgehen, und der Hinweis 'N to file' verschwindet"
context: |-
  Was falsch ist (Berk 15.12.2026, Screenshot der Board-Ansicht): 'Ich versteh alles vor l links nicht. zb wie man das warnzeichen in gelb öffnen kann. Oder das 10 to file.. scheint unnötig.'
  Code (origin/master internal/tui/view.go um Zeile 1172-1187): prefix = '⚠ N' (Anzahl m.warnings) + Flash-Zeile + '⌸ N to file: jaira logbook --all' (fertige Tickets, die noch nicht abgelegt sind).
  Die Warnungen sieht man heute nur im ?-Hilfe-Fenster (view.go ~1929, Abschnitt 'Warnings'). Keine eigene Taste.
  Beispiel einer Warnung: PWAF22 liegt doppelt auf dem Board und im Logbook.
  Die Zeile 'enter open' davor nennt K57NAG schon gekürzt (c, z, v weg).
  Vorschlag: '⚠ 1 warning · ! show' mit eigener Taste, die nur die Warnungen zeigt; 'to file' fällt weg (die Ablage ist Sache des Teamleads / jaira logbook).
definition-of-done: "Das Warnzeichen nennt seine Taste, und die Taste öffnet eine Liste nur der Warnungen; esc schließt (Test)"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-15T11:16:09Z
updated-at: 2026-12-15T11:16:09Z
---

# Tastenzeile: Warnzeichen und 'to file' sind unverständlich

## Definition of Done

- [ ] Das Warnzeichen nennt seine Taste, und die Taste öffnet eine Liste nur der Warnungen; esc schließt (Test)
- [ ] Der Hinweis 'N to file: jaira logbook --all' steht nicht mehr in der Tastenzeile (Test)
- [ ] Release-Note in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

