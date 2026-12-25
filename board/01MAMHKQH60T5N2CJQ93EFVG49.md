---
id: 01MAMHKQH60T5N2CJQ93EFVG49
title: "Hintergrundlaeufe: gleichzeitige Befehle starten sie doppelt, und ein Stempel aus der Zukunft haelt sie an"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein faelliger Hintergrundlauf startet genau einmal, auch bei gleichzeitigen Befehlen und nach einer verstellten Uhr."
context: |-
  Zwei Fehler an derselben Stelle: Due/Spawn in core/bgrun/bgrun.go und Stale/PollCache in core/selfupdate/cache.go.
  1. Pruefen und Stempeln sind zwei Schritte ohne Sperre. Gleichzeitige Befehle sehen alle den alten Stempel, jeder startet einen eigenen Lauf. Im Versuch mit 8 Goroutinen: 30 von 200 Runden.
  2. Ein Stempel aus der Zukunft gilt als frisch. Ging die Uhr einmal 1000 Stunden vor, stehen fetch, snapshot und Release-Pruefung bis dahin still, ohne Meldung.
  Gefunden vom Bughunt zu XP80GG am 2026-12-24, war schon vorher da.
  Zuerst ansehen: 5NKCF2 (Branch feat/5nkcf2) bringt core/bgrun/lock.go mit und sperrt den fetch schon; hier bleibt nur, was danach noch offen ist.
definition-of-done: "Test: viele gleichzeitige Spawn-Aufrufe auf einen Stempel starten einen Lauf, fuer bgrun und selfupdate"
tags:
  - concurrency
blocked-by: []
related: []
follows: 01MAKXYTGRBH51XAH0DYXP80GG
commits: []
created-at: 2026-12-24T17:29:34Z
updated-at: 2026-12-24T17:29:34Z
---

# Hintergrundlaeufe: gleichzeitige Befehle starten sie doppelt, und ein Stempel aus der Zukunft haelt sie an

## Definition of Done

- [ ] Test: viele gleichzeitige Spawn-Aufrufe auf einen Stempel starten einen Lauf, fuer bgrun und selfupdate
- [ ] Test: ein Stempel aus der Zukunft gilt als faellig, fuer bgrun und selfupdate

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

