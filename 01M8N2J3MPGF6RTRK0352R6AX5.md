---
id: 01M8N2J3MPGF6RTRK0352R6AX5
title: "Auf der Roadmap nimmt y im Dialog 'Take ... off the roadmap?' den Milestone nicht herunter"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Auf der Milestone-Roadmap (L) oeffnet x den Dialog, und y nimmt den Milestone wirklich von der Roadmap - wie jaira milestone set <name> --no-roadmap."
context: |-
  Berk, 30.11.2026, jaira 0.6.6, Board im Repo requirementsgenie: x auf der Blase oeffnet 'Take llm-kosten off the roadmap? ... y take it out · n keep it', aber y tut nichts. Vorher genauso mit projekt-verlauf.
  Laut Code: x in internal/tui/layer.go:223-226, Dialog und y in layer.go:602-615 und layerdraw.go:741-744, geschrieben wird ueber milestone.Edit (write.go:142-205).
  'jaira milestone set projekt-verlauf --no-roadmap' lief in einer Kopie des Boards durch (exit 0) - der CLI-Weg geht, der TUI-Weg nicht.
  Datei und Ref von projekt-verlauf waren byte-gleich; nach Berks x/y blieb die Datei unveraendert (mtime 20.11.).
definition-of-done: "Ein Test oeffnet den Dialog mit x, drueckt y und findet den Milestone danach ohne after:-Zeile"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-11-30T01:54:23Z
updated-at: 2026-11-30T02:02:07Z
updated-by: Berk
claimed-by: worker-2r6ax5
claimed-at: 2026-11-30T02:02:07Z
---

# Auf der Roadmap nimmt y im Dialog 'Take ... off the roadmap?' den Milestone nicht herunter

## Definition of Done

- [ ] Ein Test oeffnet den Dialog mit x, drueckt y und findet den Milestone danach ohne after:-Zeile
- [ ] Ursache als Notiz am Ticket (Datei:Zeile)
- [ ] Release-Notiz in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

