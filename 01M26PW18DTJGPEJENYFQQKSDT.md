---
id: 01M26PW18DTJGPEJENYFQQKSDT
title: "Bei --json steht eine Warnung im JSON, nicht auf einem zweiten Stream"
status: backlog
ready: false
creator: BeMuCa
goal: "Ein Agent, der 'jaira next --per-lane --json' parst, faellt nie ueber eine Warnung."
context: |-
  Aus der Session vom 11.09. auf dem requirementsgenie-Board (notes/jaira_findings_2026-09-11.md, Punkt 1). Ein Subagent parste 'jaira next --per-lane --json' und bekam vor dem JSON die Zeile '12K4ZE carries an abandoned claim by EE-3NX6GL3-18480, last renewed 3h ago'. Der Parser fiel um.
  Die naheliegende Diagnose ist falsch. Nachgemessen am 10.09. mit genau dem Binary aus ~/.local/bin: die Warnung geht auf STDERR. 'jaira next --per-lane --json 2>/dev/null' liefert reines JSON; '2>&1 1>/dev/null' liefert nur die Warnung.
  Codestelle: internal/cli/flow.go:498, warnStaleClaims schreibt auf cmd.ErrOrStderr(). Der Kommentar darueber sagt woertlich 'Stderr, so it cannot corrupt --json on stdout'. Drin seit 0043cb8 (24.08.), das Binary ist vom 06.09.
  Die Trennung stimmt also und hilft trotzdem nichts: ein Agent ruft jaira ueber ein Bash-Tool auf, das stdout und stderr in EINEN Stream mischt. Fuer den Agenten steht die Warnung damit weiter vor dem JSON.
  Zu entscheiden beim Bauen: bei gesetztem --json die Warnung als Feld ins JSON (etwa 'warnings': [...]) statt auf stderr, oder stderr behalten und den Agent-Block sagen lassen, dass --json-Aufrufe 2>/dev/null brauchen. Das Erste ist das, was ein Konsument erwartet.
definition-of-done: "'jaira next --per-lane --json' gibt bei einem verwaisten Claim nichts aus, was nicht JSON ist, auch wenn stdout und stderr in einem Stream zusammenlaufen; ein Test deckt es ab; go test ./... -race gruen"
tags:
  - cli
blocked-by: []
commits: []
created-at: 2026-09-10T22:26:32Z
updated-at: 2026-09-10T22:26:32Z
---

# Bei --json steht eine Warnung im JSON, nicht auf einem zweiten Stream

## Definition of Done

- [ ] 'jaira next --per-lane --json' gibt bei einem verwaisten Claim nichts aus, was nicht JSON ist, auch wenn stdout und stderr in einem Stream zusammenlaufen; ein Test deckt es ab; go test ./... -race gruen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

