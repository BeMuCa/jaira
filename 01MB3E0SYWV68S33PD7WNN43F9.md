---
id: 01MB3E0SYWV68S33PD7WNN43F9
title: "Sammel: Mandatsschutz auch in TUI archive/delete und bei reject"
status: backlog
ready: false
creator: Sascha
goal: "under the mandate no route takes another person's ticket off the board"
context: "Left open by 13AAMN (bug hunt, older than that ticket). 1) The board TUI archives and deletes without asking the mandate: internal/tui/model.go:2960 and :2992. 2) internal/cli/reject.go:78 asks who holds the ticket before the write, not again under the lock, so a ticket handed over in between is still rejected."
definition-of-done: TUI archive and delete refuse as the CLI does; test
tags:
  - gates
blocked-by: []
related: []
follows: 01MB2W24NAPKFR4D7RFT13AAMN
commits: []
created-at: 2026-12-30T12:15:25Z
updated-at: 2026-12-30T12:15:25Z
---

# Sammel: Mandatsschutz auch in TUI archive/delete und bei reject

## Definition of Done

- [ ] TUI archive and delete refuse as the CLI does; test
- [ ] reject asks again on the state that goes; test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

