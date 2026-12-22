---
id: 01MADH7GKZ874TH2M5Y2Z5WFVA
title: "Web panel: Accept puts a ticket in done after another session sent it back"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "Accept in the web panel is refused, and names the ticket's lane, when the ticket is no longer in the lane the panel shows."
context: |-
  Accept in the web panel can put unfinished work in done.
  It happens when another session has moved the ticket back and the panel still shows signoff.
  Reproduced against a build of 691b2fbe: ticket sent from signoff back to in-progress by the CLI, then the request Accept sends, {"to":"done"}. Answer 200, ticket in done, no refusal.
  The same request with "from":"signoff" is answered 409 'it is in in-progress now, not signoff; nothing was written'.
  Cause: core/web/ui/src/features/edit-ticket/ui/Actions.svelte, the Accept button posts '/move' with only to. The server field from exists since 8BKBNK; Accept was built in 7VBM68, before the two were merged.
  Fix: send from as well: { to: p.accept_to, from: ticket.status }. Keep the value from the click; do not read it again when the write runs.
  The panel shows a refusal beside the button already. No server change is needed.
  The window is short, as the panel follows the disk live; it is longer while updates are offline or a save of the same ticket is still waiting.
definition-of-done: "Accept sends from, the lane the panel shows at the click"
tags:
  - web
blocked-by: []
related:
  - 01MADG3KC9HPF2BEVQ0H82PDE7
follows: 01MA7AB4MYB8N2TQ1GMJ8BKBNK
commits: []
created-at: 2026-12-22T00:08:13Z
updated-at: 2026-12-22T02:58:52Z
updated-by: Kinan
claimed-by: DZQ75T-1915458
claimed-at: 2026-12-22T02:56:26Z
outcome-what: "The web panel's Accept sends from, the lane the panel showed at the click; two browser tests, dist rebuilt, release note"
outcome-why: "Accept posted only to, so a ticket another session had sent back was still put in done"
outcome-resolves: Accept on a ticket that left the shown lane is answered 409 beside the button and the ticket stays; in signoff it still moves to done
---

# Web panel: Accept puts a ticket in done after another session sent it back

## Definition of Done

- [x] Accept sends from, the lane the panel shows at the click
  proof: core/web/ui/src/features/edit-ticket/ui/Actions.svelte: Accept posts {to, from: ticket.status}, the body built at the click
- [x] A browser test: the panel shows signoff, the CLI moves the ticket to in-progress before the request arrives, Accept is refused beside the button and the ticket stays in in-progress
  proof: core/web/ui/e2e/move.e2e.ts 'Accept after another session sent the ticket back is refused beside the button', green in chromium and firefox
- [x] Accept on a ticket still in signoff moves it to done as before
  proof: core/web/ui/e2e/move.e2e.ts 'Accept in the panel moves a ticket still in signoff to done', green in chromium and firefox
- [x] dist is rebuilt and a release note line is added
  proof: core/web/ui/dist rebuilt with npm run build; core/release/notes/Z5WFVA.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 02:56 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (orca orchestration send --to). Worked together with the other of Z5WFVA/82PDE7 on branch feat/z5wfva, umbrella feat/web-board.
- **2026-12-22 02:56 · Kinan** — blocked-by 8BKBNK cleared by the dispatcher: 8BKBNK is merged into feat/web-board (49121a10) and only waits in signoff for Kinan; its server field 'from' is in this branch.
