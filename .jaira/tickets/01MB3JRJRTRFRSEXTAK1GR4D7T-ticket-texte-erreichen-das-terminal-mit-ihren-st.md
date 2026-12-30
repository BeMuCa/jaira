---
id: 01MB3JRJRTRFRSEXTAK1GR4D7T
title: Ticket-Texte erreichen das Terminal mit ihren Steuerzeichen
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein Titel oder Text eines Tickets kann das Terminal dessen, der ihn anzeigt, nicht steuern"
context: "Wer auf die Tafel pushen darf, kann in einen Titel Escape-Folgen schreiben. 'jaira show' (internal/cli/tickets.go printDetail) und das Beispiel-Hook-Skript (core/hook/example/notify.sh, printf nach /dev/tty) geben sie roh aus. Geprueft: ein Titel mit ESC ]0;...BEL kommt durch. Aelter als FPR3Z9, gefunden vom Bughunt dort."
definition-of-done: jaira show und das Beispiel-Hook geben Steuerzeichen aus Ticket-Feldern nicht roh aus; Test
tags:
  - cli
blocked-by: []
related: []
follows: 01MB2W3TMA85KDKAKYQDFPR3Z9
commits: []
created-at: 2026-12-30T13:38:18Z
updated-at: 2026-12-30T19:01:06Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T19:00:34Z"
claimed-by: NVV6MG-1849418
claimed-at: 2026-12-30T19:00:49Z
---

# Ticket-Texte erreichen das Terminal mit ihren Steuerzeichen

## Definition of Done

- [ ] jaira show und das Beispiel-Hook geben Steuerzeichen aus Ticket-Feldern nicht roh aus; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 19:00 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR. Carry BKXBXJ along in the same worktree and branch (both small, terminal text): its own checklist and lanes, commits name both ids, 'jaira export BKXBXJ' for its ticket file.
