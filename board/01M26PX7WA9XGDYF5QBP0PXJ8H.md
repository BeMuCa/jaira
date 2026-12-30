---
id: 01M26PX7WA9XGDYF5QBP0PXJ8H
title: jaira list gibt auf Wunsch eine Zeile pro Ticket
status: backlog
ready: false
creator: BeMuCa
goal: "Ein Agent bekommt 'lane handle titel' aus jaira list, ohne die Ausgabe durch Python zu schicken."
context: |-
  Aus notes/jaira_findings_2026-09-11.md, Punkt 4. Berk hat in der Session vom 11.09. die JSON-Ausgabe von 'jaira list' jedes Mal durch ein Python-Snippet gepipet, nur um 'status handle title' zu bekommen.
  Verifiziert am 10.09.: 'jaira list --help' kennt --actionable, --assignee, --lane, -q/--query, --tag. Kein --oneline, kein --compact.
  Warum die vorhandenen Formen nicht reichen: die Menschen-Ausgabe gruppiert nach Lane und kuerzt Titel auf Spaltenbreite (im Board sichtbar als 'Lanes geben Artefakte aus und reichen sie an die na...'). Gut zum Lesen, unbrauchbar zum Weiterverarbeiten. Die --json-Ausgabe traegt das komplette Ticket und braucht einen Parser.
  Es fehlt die Form dazwischen: grep-bar, vollstaendig, eine Zeile.
definition-of-done: "'jaira list --oneline' gibt eine Zeile pro Ticket als '<lane> <handle> <titel>', ungekuerzt, ohne Gruppen-Ueberschriften, kombinierbar mit --lane, --tag und --actionable; ein Test haelt das Format fest; go test ./... -race gruen"
tags:
  - cli
blocked-by: []
commits: []
created-at: 2026-09-10T22:27:12Z
updated-at: 2026-09-10T22:27:12Z
---

# jaira list gibt auf Wunsch eine Zeile pro Ticket

## Definition of Done

- [ ] 'jaira list --oneline' gibt eine Zeile pro Ticket als '<lane> <handle> <titel>', ungekuerzt, ohne Gruppen-Ueberschriften, kombinierbar mit --lane, --tag und --actionable; ein Test haelt das Format fest; go test ./... -race gruen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

