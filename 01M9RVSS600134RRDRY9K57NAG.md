---
id: 01M9RVSS600134RRDRY9K57NAG
title: "Die Tastenzeile unter dem Board nennt c still, z thin empty und v compact nicht mehr"
status: done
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
commits:
  - e96e6d152f5ee21339e1659c43962166bd99490c
created-at: 2026-12-13T23:28:54Z
updated-at: 2026-12-13T23:43:51Z
updated-by: Berk
claimed-by: fix-K57NAG
claimed-at: 2026-12-13T23:42:17Z
outcome-what: "Removed v compact, z thin empty/widen empty and c still/animate from the board key line"
outcome-why: Berk does not want those three in the always-visible hint line; keys unchanged and listed in ?
outcome-resolves: The key line under the board no longer shows them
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
- **2026-12-13 23:43 · Berk** — Berk accepted in the chat on 14.12.2026 ('setz es um und accept es direkt'), Claude executed the move
