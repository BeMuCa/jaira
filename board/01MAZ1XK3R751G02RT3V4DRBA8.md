---
id: 01MAZ1XK3R751G02RT3V4DRBA8
title: TestHerdrHcGivesNoHcTimePastTheLimit misst echte Sekunden und wird auf einem langsamen Windows-Rechner rot
status: done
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
commits:
  - eaf4546e8a43edae507938d1facf34f3c82d6238
created-at: 2026-12-28T19:26:59Z
updated-at: 2026-12-28T20:21:21Z
updated-by: Sascha
outcome-what: Die Tests von herdr-hc.sh haengen nicht mehr an der Geschwindigkeit des Rechners
outcome-why: sie wurden auf langsamen Windows-Rechnern rot und hielten drei Pull Requests auf
outcome-resolves: "Der Test wird nur noch rot, wenn das Skript wirklich zu viel Zeit gibt"
---

# TestHerdrHcGivesNoHcTimePastTheLimit misst echte Sekunden und wird auf einem langsamen Windows-Rechner rot

## Definition of Done

- [x] Es ist geklaert, ob das Skript oder nur der Test falsch rechnet; steht in der Notiz
  proof: Skript richtig, Test falsch: es rechnet vor mktemp, der Test notierte die Sekunde danach (Commit eaf4546e8)
- [x] Der Test haengt nicht mehr an der Geschwindigkeit des Rechners; 20 Laeufe unter Last gruen
  proof: TestHerdrHcGivesNoHcTimePastTheLimit mit eigener Uhr; 20 von 20 gruen bei Last um 30; mit dem Fehler vor f7ee578b2 rot (5 Ueberschreitungen)
- [-] Gibt das Skript wirklich zu viel Zeit, ist es behoben; Test
  proof: das Skript gibt nicht zu viel Zeit, siehe Punkt 1

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 20:20 · Sascha** — Accepted by the teamlead (Alex 2026-12-26: 'можешь все принять'). Reine Teständerung, Diff vom Teamlead gelesen, keine eigene Fehlersuche; Windows zeigt erst die CI von PR 396. Mitgenommen: all_taken und silent_tab_close, die am selben Tag auf Windows rot waren.
