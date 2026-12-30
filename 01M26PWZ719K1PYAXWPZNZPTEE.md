---
id: 01M26PWZ719K1PYAXWPZNZPTEE
title: next --per-lane --json antwortet auf die Lane-Frage in einer Zeile pro Lane
status: backlog
ready: false
creator: BeMuCa
goal: "Die Frage 'welche Lane hat Arbeit' kostet einen Bruchteil der Token, die sie heute kostet."
context: |-
  Aus notes/jaira_findings_2026-09-11.md, Punkt 3. 'jaira next --per-lane --json' dumpt pro Lane das komplette Ticket: context, definition_of_done, dod_items, alle review-Felder, goal, executed_by.
  Nachgemessen am 10.09. auf einem Wegwerf-Board mit EINEM Ticket - schon dort geht die Ausgabe ueber 30 Zeilen fuer eine einzige Lane. Auf einem echten Board sind das ein paar tausend Token pro Aufruf, und es ist der Aufruf, den eine Session als Erstes absetzt.
  Codestelle: internal/cli/flow.go:465, emitPerLane, Zeile '"ticket": ticketJSON(e.first, env.Lanes)' - das volle Ticket-JSON.
  Gewuenscht ist ein --compact (oder --summary) mit handle, lane, title, dod n/m. Wer das ganze Ticket braucht, hat 'jaira show'.
  Die menschliche Tabellenform darueber ist bereits genau das - eine Zeile pro Lane. Nur die JSON-Form ist es nicht.
definition-of-done: "'jaira next --per-lane --json --compact' gibt pro Lane nur Handle, Lane, Titel, agentic, Tier, waiting und DoD-Zaehler; die Ausgabe ohne das Flag bleibt unveraendert; ein Test haelt beide Formen fest; go test ./... -race gruen"
tags:
  - cli
blocked-by: []
commits: []
created-at: 2026-09-10T22:27:03Z
updated-at: 2026-09-10T22:27:03Z
---

# next --per-lane --json antwortet auf die Lane-Frage in einer Zeile pro Lane

## Definition of Done

- [ ] 'jaira next --per-lane --json --compact' gibt pro Lane nur Handle, Lane, Titel, agentic, Tier, waiting und DoD-Zaehler; die Ausgabe ohne das Flag bleibt unveraendert; ein Test haelt beide Formen fest; go test ./... -race gruen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

