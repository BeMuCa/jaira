---
id: 01MAS82KRE2AT4N4T88PYYHT0B
title: "Store.List gives a ticket that lies in two files once, in the state written last"
status: backlog
ready: false
creator: Sascha
goal: "Every command, the board and the web page say the same about a ticket whose id is in two files."
context: |-
  A ticket in two files under .jaira/tickets/ is judged by a different file in different places.
  Example: older file 'done', newer file 'todo', the older read last: 'jaira links' says todo, but the move gate and 'jaira list --actionable' take it as done and let the dependent ticket start. The other way round a finished blocker still blocks.
  Cause: Store.List in core/ticket/store.go returns both files; link.Build keeps the one read last. Callers that do so: internal/cli/root.go:372, tickets.go:1010, validate.go:66, internal/tui/model.go:2105.
  Second case: Store.newest puts the ref in place of BOTH files, by id, when it is newer than only one of them; the file written last is then in no list, and jaira web lists a finished ticket as open.
  It takes a hand edit or a git merge to get there, and List already warns about the double id.
  Known: V9S8RN fixed only boardIndex (epic, links, web) with oncePerTicket in internal/cli/web_waiting.go. Doing that inside List, before newest, would fix all callers and make oncePerTicket superfluous. Check first who needs both files, such as 'jaira validate'.
definition-of-done: "List returns one entry per id: the file written last, or the ref where it is newer than every file; the double is still reported; one test over all orders of file name, lane and date"
tags:
  - core
blocked-by: []
related: []
follows: 01M6H72R30DJETQF6HNJV9S8RN
commits: []
created-at: 2026-12-26T13:19:08Z
updated-at: 2026-12-26T13:19:08Z
---

# Store.List gives a ticket that lies in two files once, in the state written last

## Definition of Done

- [ ] List returns one entry per id: the file written last, or the ref where it is newer than every file; the double is still reported; one test over all orders of file name, lane and date
- [ ] move gate, list --actionable, links, validate, TUI and jaira web agree on such a ticket; oncePerTicket is gone or its reason is written down

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

