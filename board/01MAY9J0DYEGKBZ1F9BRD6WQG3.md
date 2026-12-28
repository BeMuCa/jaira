---
id: 01MAY9J0DYEGKBZ1F9BRD6WQG3
title: jaira update laesst in Worktrees keine ungespeicherten eigenen Dateien liegen
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Nach dem Landen raeumt reap.sh auf, ohne dass jairas eigene Dateien es verhindern."
context: "Rueckmeldung eines anderen Teamleads vom 2026-12-28: das Board-Update schreibt AGENTS.md und lanes/review.md in jeden Worktree, ungespeichert. reap.sh behaelt darum Worktree und Tab ('uncommitted changes'), in den letzten Tagen bei fast jedem Landen. Auch hier setzt der Teamlead AGENTS.md und CLAUDE.md vor jedem Merge von Hand zurueck."
definition-of-done: "Ursache benannt: welcher Befehl oder Hook schreibt den Block und die Lane in einen Worktree"
tags:
  - roles
  - cli
blocked-by: []
related:
  - 01MAY10PPX8BHD7G4GY06X32GG
commits: []
created-at: 2026-12-28T12:21:13Z
updated-at: 2026-12-28T12:21:13Z
---

# jaira update laesst in Worktrees keine ungespeicherten eigenen Dateien liegen

## Definition of Done

- [ ] Ursache benannt: welcher Befehl oder Hook schreibt den Block und die Lane in einen Worktree
- [ ] In einem Worktree schreibt jaira sie nicht, oder reap.sh erkennt unveraenderte jaira-Dateien und raeumt trotzdem auf; was eine Person geaendert hat, haelt weiter auf; Test
- [ ] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

