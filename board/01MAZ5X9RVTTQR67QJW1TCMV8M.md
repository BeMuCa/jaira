---
id: 01MAZ5X9RVTTQR67QJW1TCMV8M
title: "Schlange unter Windows: eine kurze Speicherspitze gilt bis zum Ende des Laufs als Dauerverbrauch"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Auch unter Windows zaehlt in der Schlange, was ein Lauf dauernd braucht, nicht seine hoechste Spitze."
context: |-
  Rest aus dem Review von 5KQQRJ (2026-12-28), nur unter Windows; im Code gelesen, nicht auf Windows ausgefuehrt.
  core/queue/run_windows.go:93 liefert den bisherigen Hoechstwert des Speichers, der nie sinkt. queue.go:250 nimmt ihn als 'steady'. Nach einer Spitze ueber dem Plan duerfen kleine Laeufe bis zum Ende des Laufs wieder an einem wartenden grossen vorbei.
definition-of-done: Fuer steady wird unter Windows der jetzige Speicher des Jobs gelesen; Test mit einer Spitze am Anfang
tags:
  - core
blocked-by: []
related: []
follows: 01MAY9FFTE3N2BF49QGX5KQQRJ
commits: []
created-at: 2026-12-28T20:36:43Z
updated-at: 2026-12-28T20:36:43Z
---

# Schlange unter Windows: eine kurze Speicherspitze gilt bis zum Ende des Laufs als Dauerverbrauch

## Definition of Done

- [ ] Fuer steady wird unter Windows der jetzige Speicher des Jobs gelesen; Test mit einer Spitze am Anfang
- [ ] In der CI auf windows-latest gruen
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

