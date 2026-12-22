---
id: 01M8N2J3MPGF6RTRK0352R6AX5
title: "Auf der Roadmap nimmt y im Dialog 'Take ... off the roadmap?' den Milestone nicht herunter"
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Auf der Milestone-Roadmap (L) oeffnet x den Dialog, und y nimmt den Milestone wirklich von der Roadmap - wie jaira milestone set <name> --no-roadmap."
context: |-
  Berk, 30.11.2026, jaira 0.6.6, Board in einem anderen Repo: x auf der Blase oeffnet 'Take llm-kosten off the roadmap? ... y take it out · n keep it', aber y tut nichts. Vorher genauso mit projekt-verlauf.
  Laut Code: x in internal/tui/layer.go:223-226, Dialog und y in layer.go:602-615 und layerdraw.go:741-744, geschrieben wird ueber milestone.Edit (write.go:142-205).
  'jaira milestone set projekt-verlauf --no-roadmap' lief in einer Kopie des Boards durch (exit 0) - der CLI-Weg geht, der TUI-Weg nicht.
  Datei und Ref von projekt-verlauf waren byte-gleich; nach Berks x/y blieb die Datei unveraendert (mtime 20.11.).
definition-of-done: "Ein Test oeffnet den Dialog mit x, drueckt y und findet den Milestone danach ohne after:-Zeile"
tags:
  - tui
blocked-by:
  - 01M8N2J01TWTRC731TWMDGGQ8Q
related: []
commits: []
created-at: 2026-11-30T01:54:23Z
updated-at: 2026-12-22T19:58:01Z
updated-by: Sascha
claimed-by: worker-2r6ax5
claimed-at: 2026-11-30T02:02:07Z
question: "Same root cause as DGGQ8Q (keylayout.go reads the Kitty base key, QWERTZ y arrives as z); the fix is already on feat/dggq8q (0400bf4fd). How should 2R6AX5 land? 1 (Recommended) stack feat/2r6ax5 on feat/dggq8q: this branch adds only the roadmap test (x, QWERTZ y, no after: line) and a release-note line; merge after DGGQ8Q. Cost: a stacked branch. 2 cherry-pick the fix here too, plus the test: both branches carry the same 10 lines; git merges identical hunks cleanly but the change shows twice in review. 3 close 2R6AX5 as covered by DGGQ8Q and add its roadmap test to DGGQ8Q: one branch, but that mixes two tickets in one worktree, which the brief forbids."
round: 2
back-from: human
back-by: person
back-count: 1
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
- **2026-11-30 02:02 · Berk** — Nachgestellt (tmux, Scratch-Board ohne Remote, Build von master 4a3a361f9): Milestone beta nach alpha, L, auf beta, x oeffnet den Dialog. Die Taste Y einer deutschen QWERTZ-Tastatur, wie ein Kitty-Terminal sie meldet (ESC[121::122u = Text y, PC-101-Basistaste z), tut nichts, after: bleibt. Ein einfaches y nimmt beta herunter (after:-Zeile weg) - der Schreibweg (layer.go:612 removeFromLayer, milestone.Edit) ist in Ordnung. Ursache: internal/tui/keylayout.go:101-111 (physicalRune) nimmt Key.BaseCode auch fuer lateinische Buchstaben; layer.go:175 liest die Taste ueber cmdKey, bekommt z statt y, und keyLayerRemove (layer.go:602-609) kennt kein z. Dieselbe Ursache wie DGGQ8Q (dort z statt y im Board); der Fix liegt dort schon: feat/dggq8q 0400bf4fd, keylayout.go:106.
- **2026-12-07 00:29 · Berk** — Entscheidung berkc 07.12 (Interview): Option 1 - feat/2r6ax5 auf feat/dggq8q stapeln, dieser Branch bringt nur den Roadmap-Test und die Release-Note-Zeile. ACHTUNG 07.12: feat/dggq8q und 0400bf4fd sind weder lokal noch auf origin zu finden; kein Code-Commit nennt DGGQ8Q. Erst muss der Branch von DGGQ8Q gepusht sein.
- **2026-12-22 19:57 · Sascha** — Sascha took this ticket over from Berk
- **2026-12-22 19:58 · Sascha** — Sascha hat nur den Namen eines fremden Projekts aus dem Kontext entfernt (das Repo ist oeffentlich). Das Ticket gehoert weiter Berk, Lane und Inhalt sind unveraendert. Vor der naechsten Aenderung einmal: jaira pull 2R6AX5
