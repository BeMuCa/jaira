---
id: 01MAZ1XK3R751G02RT3V4DRBA8
title: TestHerdrHcGivesNoHcTimePastTheLimit misst echte Sekunden und wird auf einem langsamen Windows-Rechner rot
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Der Test wird nur rot, wenn herdr-hc.sh einem Aufruf wirklich zu viel Zeit gibt."
context: |-
  In PR 397 (FVD0FM) am 2026-12-28 rot auf windows-latest 2/3, obwohl der PR core/role nicht anfasst.
  core/role/role_test.go:1363: '2 hc calls were given time past 5 s (second, time given): 1 5 / 1 4 / 2 3 / 4 2'.
  Bei Sekunde 4 bekam ein Aufruf noch 2 Sekunden, also 6 statt 5; vermutlich Rundung auf ganze Sekunden, noch nicht nachgestellt.
  Jeder solche Fehlschlag kostet rund 17 Minuten CI fuer die Wiederholung.
definition-of-done: "Es ist geklaert, ob das Skript oder nur der Test falsch rechnet; steht in der Notiz"
tags:
  - core
blocked-by: []
related:
  - 01MAYJDBN637ZNZTEC80TQGCQF
commits: []
created-at: 2026-12-28T19:26:59Z
updated-at: 2026-12-28T19:26:59Z
---

# TestHerdrHcGivesNoHcTimePastTheLimit misst echte Sekunden und wird auf einem langsamen Windows-Rechner rot

## Definition of Done

- [ ] Es ist geklaert, ob das Skript oder nur der Test falsch rechnet; steht in der Notiz
- [ ] Der Test haengt nicht mehr an der Geschwindigkeit des Rechners; 20 Laeufe unter Last gruen
- [ ] Gibt das Skript wirklich zu viel Zeit, ist es behoben; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

