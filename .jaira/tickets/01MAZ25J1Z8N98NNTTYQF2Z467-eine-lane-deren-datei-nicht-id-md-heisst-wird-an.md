---
id: 01MAZ25J1Z8N98NNTTYQF2Z467
title: "Eine Lane, deren Datei nicht <id>.md heisst, wird an drei Stellen nicht gefunden"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "jaira findet die Datei einer Lane ueberall an ihrem Inhalt, nicht am Namen."
context: |-
  Gefunden im Review von NP4YQC (2026-12-28); war vorher schon so.
  'jaira lanes remove' sucht seit NP4YQC die Datei, die die Lane enthaelt. Drei andere Stellen nehmen weiter <id>.md an: core/lane/lane.go:974, internal/cli/lanes.go:72, core/lane/corrections.go:158.
definition-of-done: "Alle drei Stellen nutzen dieselbe Suche wie 'lanes remove'; Test je Stelle mit einer anders benannten Datei"
tags:
  - core
blocked-by: []
related: []
follows: 01MAYSJ6Z7QWBFFHHW58NP4YQC
commits: []
created-at: 2026-12-28T19:31:20Z
updated-at: 2026-12-30T01:44:24Z
updated-by: Sascha
claimed-by: NVV6MG-2485398
claimed-at: 2026-12-30T00:38:52Z
---

# Eine Lane, deren Datei nicht <id>.md heisst, wird an drei Stellen nicht gefunden

## Definition of Done

- [x] Alle drei Stellen nutzen dieselbe Suche wie 'lanes remove'; Test je Stelle mit einer anders benannten Datei
  proof: core/lane/order.go LaneFile/Use; TestCorrectionFindsALaneFileByContent, TestMigrationFindsALaneFileByContent, TestLanesUseFindsTheLaneFileByContent
- [x] Halten zwei Dateien dieselbe Lane, nennt jaira beide, statt eine zu raten; Test
  proof: TestCorrectionNamesBothFilesOfOneLane, TestMigrationFindsALaneFileByContent/two, TestLanesUseFindsTheLaneFileByContent
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/F2Z467.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 00:38 · Sascha** — Teamlead 2026-12-30 (Alex away, usage limit short): Subagents on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes. Only touched tests, through 'heavy'; the whole suite runs once in the batch PR. Push your branch to origin, open no PR.
- **2026-12-30 00:39 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 00:50 · Sascha** — waiting: tests of core/lane, internal/cli in the queue (bpwy443mv) since 00:50. Code: lane.Use/LaneFile in core/lane/order.go, lanes use, migrateLegacy, applyCorrections; not yet committed.
- **2026-12-30 01:44 · Sascha** — Siblings left as they are (user catalogue, not the three places): core/lane/share.go Drift and internal/tui/lanes.go:694 look up the catalogue copy as <id>.md. 'lanes use --force' now refuses to overwrite a <id>.md that holds another lane (exit 3, lane_file_taken). First test run took all of core/role by my mistake (600s timeout); rerun targeted: green.
