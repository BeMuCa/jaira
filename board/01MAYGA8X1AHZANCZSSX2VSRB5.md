---
id: 01MAYGA8X1AHZANCZSSX2VSRB5
title: Ein Blocker auf einer anderen Tafel wird nach den falschen Lanes beurteilt
status: backlog
ready: false
creator: alex
goal: "Ob ein Blocker fertig ist, entscheiden die Lanes der Tafel, auf der er selbst laeuft."
context: |-
  Ein fertiger Blocker auf einer anderen Tafel blockiert weiter, und ein offener kann als fertig gelten.
  Beispiel: Tafel docs hat die Lanes proof und published (terminal). Ein docs-Ticket wartet auf ein Ticket der Tafel default, das in done steht. jaira antwortet: blocked by ... in "done", not a terminal lane.
  Umgekehrt: steht der Blocker in einer Lane, deren Name nur auf der Tafel des wartenden Tickets terminal ist, gilt er als fertig.
  Ursache: core/link/link.go terminal() und core/gate/gate.go (Schleife ueber blocked-by, Rueckfall auf env.Lanes) fragen nur einen Lane-Satz, den der Tafel des wartenden Tickets.
  Betroffen sind CLI (internal/cli/root.go loadBoardEnv, internal/cli/links.go) und TUI (internal/tui/model.go gateEnvFor).
  In der TUI mit einem Test nachgestellt am 2026-12-28 (Bughunt zu N3KZX0); in der CLI nur gelesen, nicht ausgefuehrt.
definition-of-done: "Fertig ist ein Blocker, wenn seine Lane auf seiner eigenen Tafel terminal ist; ein Test prueft beide Richtungen (fertig dort und hier unbekannt; offen dort und hier terminal) fuer link.Index und fuer das Gate"
tags:
  - gates
blocked-by: []
related: []
follows: 01MAYB1SDNTZBVFW6K92N3KZX0
commits: []
created-at: 2026-12-28T14:19:20Z
updated-at: 2026-12-28T14:19:20Z
---

# Ein Blocker auf einer anderen Tafel wird nach den falschen Lanes beurteilt

## Definition of Done

- [ ] Fertig ist ein Blocker, wenn seine Lane auf seiner eigenen Tafel terminal ist; ein Test prueft beide Richtungen (fertig dort und hier unbekannt; offen dort und hier terminal) fuer link.Index und fuer das Gate

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

