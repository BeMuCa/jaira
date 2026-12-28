---
id: 01MAXKS5R8P2R1R6EDMRRY612E
title: "Give back im Cockpit ersetzt einen Worker, obwohl er die Nachricht vielleicht bekommen hat"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Nach Give back arbeitet genau ein Worker am Ticket, auch wenn das Terminal langsam antwortet."
context: |-
  Fund der Review von 1YAR2C am 2026-12-28; aelter als 1YAR2C.
  core/mod/builtin/jaira-cockpit/hooks/register.tsx:3368 liest jeden Fehler von 'pane send-text' als 'die Nachricht kam nicht an', schliesst den Tab des wartenden Workers und startet einen neuen.
  Ein abgebrochenes 'hc send' kann aber angekommen sein: dann hat der alte Worker schon angefangen und sein Tab wird mitten in der Arbeit geschlossen.
  Seit 1YAR2C sagt herdr-hc.sh in diesem Fall 'may have worked all the same' und endet mit 137.
definition-of-done: "Endet das Senden mit dieser Meldung, sieht das Cockpit nach, ob der Worker arbeitet, bevor es seinen Tab schliesst; Test"
tags:
  - cockpit
blocked-by: []
related:
  - 01MAXCEZH08H6KA0JG7S1YAR2C
  - 01MAWY1W8D2PQYA1X3Y4SPXYHR
commits: []
created-at: 2026-12-28T06:00:39Z
updated-at: 2026-12-28T06:00:39Z
---

# Give back im Cockpit ersetzt einen Worker, obwohl er die Nachricht vielleicht bekommen hat

## Definition of Done

- [ ] Endet das Senden mit dieser Meldung, sieht das Cockpit nach, ob der Worker arbeitet, bevor es seinen Tab schliesst; Test
- [ ] Eine klare Absage (Tab weg, Dialog offen) startet weiter einen neuen Worker; Test
- [ ] core/release/notes/<ID>.md; core/shipped/shipped.sha256 stimmt

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

