---
id: 01MANFQKZPTQ113P3SGSB59CSN
title: "Cockpit: say for sure which ticket the sender of a report works on"
status: backlog
ready: false
creator: Sascha
goal: "A report without a status line stands under the ticket of the worker that sent it, also when that worker has no usable record or works on another board."
context: |-
  A report without a 'jaira:' line is filed under its sender's ticket only where the sender's session record names a ticket of the receiver's own board. In every other case its words decide, and a report that writes about another ticket lands under that one. It is not lost.
  Cases left open in WNVF8M on purpose (decision teamlead 2026-12-25): no record (no Herdr pane, older build), a worker of another repository, a ticket file only in the worker's worktree, jaira gives no answer.
  Tried and taken back in WNVF8M, each brought a new wrong ticket: reading the ticket out of the session's name (SHA256 looks like one), taking 'not found' from jaira as proof (it also says so for a file it cannot read or a ref not fetched), asking in the root of the sender's repository (its board may sit in a subdirectory or only in the worktree), checking the first start line (a real worker lost its record).
  Code: core/mod/builtin/jaira-cockpit/hooks/register.tsx senderTicket, hooks/sessions.ts SessionRecord. The way not tried: the sender confirms its ticket itself when it writes its record, in the directory it works in.
definition-of-done: "The sender's record says whether its ticket was confirmed, checked where the sender works, and the receiver asks jaira nothing"
tags:
  - cockpit
blocked-by: []
related: []
follows: 01MAMZ8F95MT5XGB3E8KWNVF8M
commits: []
created-at: 2026-12-25T02:15:59Z
updated-at: 2026-12-25T02:15:59Z
---

# Cockpit: say for sure which ticket the sender of a report works on

## Definition of Done

- [ ] The sender's record says whether its ticket was confirmed, checked where the sender works, and the receiver asks jaira nothing
- [ ] Tests: no record, another repository, board in a subdirectory, ticket file only in the worktree, a start line without a ticket, jaira without an answer

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

