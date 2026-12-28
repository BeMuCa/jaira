---
id: 01MAZ25J1Z8N98NNTTYQF2Z467
title: "Eine Lane, deren Datei nicht <id>.md heisst, wird an drei Stellen nicht gefunden"
status: backlog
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
updated-at: 2026-12-28T19:31:20Z
---

# Eine Lane, deren Datei nicht <id>.md heisst, wird an drei Stellen nicht gefunden

## Definition of Done

- [ ] Alle drei Stellen nutzen dieselbe Suche wie 'lanes remove'; Test je Stelle mit einer anders benannten Datei
- [ ] Halten zwei Dateien dieselbe Lane, nennt jaira beide, statt eine zu raten; Test
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

