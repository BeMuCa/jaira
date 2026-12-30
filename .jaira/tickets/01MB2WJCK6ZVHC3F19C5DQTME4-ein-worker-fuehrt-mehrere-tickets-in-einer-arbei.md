---
id: 01MB2WJCK6ZVHC3F19C5DQTME4
title: Ein Worker fuehrt mehrere Tickets in einer Arbeitskopie
status: todo
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein Worker nimmt eine Gruppe von Tickets, arbeitet sie in einer Arbeitskopie und einem Branch ab; Bughunt und Review laufen einmal ueber alle."
context: "Heute startet jede Kleinigkeit einen eigenen Worker mit eigenem Bughunt, Review und CI-Lauf. Die Person am 2026-12-30: Tickets bleiben einzeln, ein Worker macht mehrere auf einmal; keine neuen Refs und kein eigener Notiz-Speicher. Gehoert zur Lieferung (M9JEDZ, 0MTVN8, 3777YG): dasselbe Gruppenfeld nutzen, nichts Zweites bauen."
definition-of-done: "'jaira worker start' und spawn.sh nehmen mehrere Tickets in eine Arbeitskopie; jedes Ticket bleibt eigen, mit eigener Checkliste; Test"
tags: []
blocked-by: []
related: []
follows: 01MAYY5W8QY2FQPEAEN9M9JEDZ
commits: []
created-at: 2026-12-30T07:10:26Z
updated-at: 2026-12-30T07:38:29Z
updated-by: Sascha
claimed-by: NVV6MG-2629813
claimed-at: 2026-12-30T07:38:29Z
---

# Ein Worker fuehrt mehrere Tickets in einer Arbeitskopie

## Definition of Done

- [ ] 'jaira worker start' und spawn.sh nehmen mehrere Tickets in eine Arbeitskopie; jedes Ticket bleibt eigen, mit eigener Checkliste; Test
- [ ] Ein Bughunt und ein Review ueber den gemeinsamen Diff zaehlen am Tor fuer jedes Ticket der Gruppe; Test
- [ ] Die Rollen (teamlead, worker) sagen: was zusammen gemacht werden kann, geht als Gruppe an einen Worker
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 07:10 · Sascha** — Teamlead 2026-12-30: one worker carries M9JEDZ and DQTME4 together in the worktree jaira-m9jedz, one branch; each ticket keeps its own checklist and lanes, commits name both ids, 'jaira export <id>' for the second ticket file. Bughunt and review may read the common diff once and are noted on both. Subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
