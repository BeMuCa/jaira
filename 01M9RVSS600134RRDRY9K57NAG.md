---
id: 01M9RVSS600134RRDRY9K57NAG
title: "Die Tastenzeile unter dem Board nennt c still, z thin empty und v compact nicht mehr"
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Die Tastenzeile unten auf dem Board zeigt nur die Tasten, die man oft braucht; c, z und v stehen nur noch in der Hilfe (?)."
context: |-
  Was stoert: Die Tastenzeile unter dem Board (internal/tui/view.go, keys := ... 'v compact', zHint 'z thin empty', cHint 'c still') ist lang und bricht auf zwei bis drei Zeilen um.
  Ausloeser: Berk 13./14.12.2026 beim Ausprobieren: diese drei will er dort nicht sehen; v faellt mit WFHPZT als eigene Ansicht ohnehin weg.
  Die Tasten selbst bleiben und funktionieren weiter; nur der Hinweis unten verschwindet. Die Hilfe (?) nennt sie weiter.
  Berk hat gesagt: umsetzen und direkt annehmen.
definition-of-done: "Die Tastenzeile unter dem Board enthaelt weder 'c still' noch 'z thin empty' noch 'v compact'; Test"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-13T23:28:54Z
updated-at: 2026-12-13T23:42:35Z
updated-by: Berk
claimed-by: fix-K57NAG
claimed-at: 2026-12-13T23:42:17Z
---

# Die Tastenzeile unter dem Board nennt c still, z thin empty und v compact nicht mehr

## Definition of Done

- [x] Die Tastenzeile unter dem Board enthaelt weder 'c still' noch 'z thin empty' noch 'v compact'; Test
  proof: internal/tui/lanewindow_test.go TestHintBarOmitsCompactThinAndStill
- [x] c, z und v tun dasselbe wie vorher und stehen weiter in der Hilfe (?); Test
  proof: TestHintBarOmitsCompactThinAndStill (help text still names z, c, v; keys untouched in view.go)
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/K57NAG.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

