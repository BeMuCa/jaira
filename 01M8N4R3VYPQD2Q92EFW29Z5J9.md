---
id: 01M8N4R3VYPQD2Q92EFW29Z5J9
title: "Die Lane signoff heisst auch so, und die human-Lane heisst Question statt HITL"
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Jeder Lane-Name sagt, was dort passiert, ohne Verwechslung: Review = ein Modell prueft, Signoff = eine Person nimmt ab, Question = eine Person beantwortet eine Frage."
context: |-
  Heute: die Lane mit der ID signoff wird als 'Human Review' angezeigt, die Lane human als 'HITL' (core/lane/builtin/45-signoff.md und 30-human.md, ebenso .jaira/lanes/ auf diesem Board).
  Berk verwechselte am 30.11.2026 signoff und review ('Signoff und Review lane sind das gleiche aber wir nutzen 2 namen'). 'Human Review' enthaelt die Woerter von zwei anderen Lanes (review, human).
  Berk hat am 30.11.2026 entschieden: Anzeigename 'Signoff' fuer signoff und 'Question' fuer human.
  Achtung: mitgelieferte Lane-Dateien aendern sich; jaira update muss alte Boards nachziehen, ohne von Hand geaenderte Lane-Dateien zu ueberschreiben (Regel: Update verliert nie Daten).
definition-of-done: "Mitgelieferte Lane signoff heisst 'Signoff', human heisst 'Question'; TUI, Hilfe und Doku nennen diese Namen"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-11-30T02:32:37Z
updated-at: 2026-11-30T02:45:16Z
updated-by: Berk
claimed-by: worker-29z5j9
claimed-at: 2026-11-30T02:44:01Z
---

# Die Lane signoff heisst auch so, und die human-Lane heisst Question statt HITL

## Definition of Done

- [ ] Mitgelieferte Lane signoff heisst 'Signoff', human heisst 'Question'; TUI, Hilfe und Doku nennen diese Namen
- [ ] jaira update benennt sie auf einem bestehenden Board um, wenn die Datei sonst unveraendert ist; eine von Hand geaenderte bleibt und wird gemeldet
- [ ] Release-Notiz in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

