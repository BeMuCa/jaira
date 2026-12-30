---
id: 01MAYY5W8QY2FQPEAEN9M9JEDZ
title: "Lieferung: Tickets, die zusammen getestet, abgenommen und gemergt werden, tragen ein Feld"
status: todo
ready: true
creator: Sascha
assignee: Sascha
goal: "Am Ticket steht, mit wem es zusammen ausgeliefert wird, und jeder sieht es."
context: |-
  Wunsch von Alex am 2026-12-28: der Teamlead sagt, welche Tickets zusammen gehen; dann laufen auch Tests, Abnahme und Pull Request zusammen, um Maschine und Zeit zu sparen.
  Was es heute gibt, sagt etwas anderes: blocked-by = wartet auf ein anderes; related = hat damit zu tun, ohne Folge; follows = daraus entstanden; Milestone und Epic = Thema, nicht Auslieferung.
  Es fehlt: 'geht zusammen raus'. Beispiel: CFN1YW und MRBFRQ duerfen nur zusammen auf master; heute steht das nur in Notizen und im Kopf des Teamleads.
  Vorschlag: ein Feld ships-with mit dem Namen der Lieferung, auf jedem ihrer Tickets gleich, statt Verweisen von Ticket zu Ticket, die auseinanderlaufen.
definition-of-done: "'jaira ship create <name> <id>...', 'add', 'rm', 'ls' und 'show' setzen und zeigen das Feld; ein Ticket ist in hoechstens einer Lieferung; Test"
tags:
  - core
blocked-by: []
related:
  - 01MAY96P52Z13MG9ZBH18TC0RA
  - 01MAY8X26VZYCYV52FXF52P4MZ
commits: []
created-at: 2026-12-28T18:21:36Z
updated-at: 2026-12-30T07:38:36Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T07:11:12Z"
claimed-by: NVV6MG-1678767
claimed-at: 2026-12-30T07:11:35Z
---

# Lieferung: Tickets, die zusammen getestet, abgenommen und gemergt werden, tragen ein Feld

## Definition of Done

- [ ] 'jaira ship create <name> <id>...', 'add', 'rm', 'ls' und 'show' setzen und zeigen das Feld; ein Ticket ist in hoechstens einer Lieferung; Test
- [ ] Board, 'jaira show', 'list --json' und Web zeigen die Lieferung und wie viele ihrer Tickets fertig sind (2 von 3)
- [ ] Zwei Clones, die gleichzeitig Tickets hinzufuegen, verlieren keines; Test
- [ ] Die Teamlead-Rolle sagt, wann Tickets zusammen gehen: gleiche Dateien, eines ohne das andere kaputt, oder mehrere kleine; nie mehr als 5, nie Riskantes mit Harmlosem; der Grund steht als Notiz
- [ ] Ein Ticket, das haengt oder zurueckkommt, nimmt der Teamlead heraus, die anderen gehen weiter, ausser sie brauchen es (blocked-by); Test
- [ ] docs/COMMANDS.md, core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 07:10 · Sascha** — Teamlead 2026-12-30: one worker carries M9JEDZ and DQTME4 together in the worktree jaira-m9jedz, one branch; each ticket keeps its own checklist and lanes, commits name both ids, 'jaira export <id>' for the second ticket file. Bughunt and review may read the common diff once and are noted on both. Subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 07:38 · Sascha** — waiting: affected tests (background) since 07:38
