---
id: 01MB445C66SFCCYCGXWCER83JE
title: "jaira web: nach dem Bearbeiter (assignee) filtern"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Im Web-Board laesst sich danach filtern, auf wem ein Ticket steht, getrennt vom heutigen Personenfilter."
context: "Wunsch der Person, 2026-12-30: heute trifft der Personenfilter Ersteller, Bearbeiter oder letzten Aenderer (core/web/ui/src/features/filter-tickets/model/filter.ts:155), darum sieht man nicht, was auf jemandem steht. Kleiner Fix: eigener Filterwert 'Bearbeiter' (nur assignee), der heutige Personenfilter bleibt."
definition-of-done: "Ein Filter nach Bearbeiter zeigt nur Tickets, deren assignee die gewaehlte Person ist; Test"
tags: []
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T18:42:23Z
updated-at: 2026-12-30T18:44:36Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T18:42:37Z"
claimed-by: NVV6MG-1736040
claimed-at: 2026-12-30T18:42:51Z
executed-by: sonnet-5-6 medium
---

# jaira web: nach dem Bearbeiter (assignee) filtern

## Definition of Done

- [x] Ein Filter nach Bearbeiter zeigt nur Tickets, deren assignee die gewaehlte Person ist; Test
  proof: core/web/ui/src/features/filter-tickets/model/filter.test.ts: 'the assignee filter reads the assignee alone'; filter.ts matches()
- [x] Der heutige Personenfilter verhaelt sich unveraendert; gespeicherte Filter bleiben gueltig
  proof: same test (?person=Berk unchanged); URL key person untouched, existing filter.test.ts tests pass
- [x] dist gebaut; core/release/notes/<ID>.md
  proof: core/web/ui/dist rebuilt (assets/index-BJ7bc5NK.js); core/release/notes/ER83JE.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 18:42 · Sascha** — Teamlead 2026-12-30: small fix. subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 18:42 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
