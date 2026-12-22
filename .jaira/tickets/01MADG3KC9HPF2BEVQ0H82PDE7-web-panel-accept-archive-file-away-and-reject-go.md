---
id: 01MADG3KC9HPF2BEVQ0H82PDE7
title: "Web panel: Accept, Archive, File away and Reject go ahead while text on the ticket is unsaved"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "A ticket is never accepted, filed or rejected from the web panel while text typed on it is still unsaved"
context: |-
  Accept, Archive, File away and Reject in the web panel do not check for unsaved text.
  When it happens: a save before the press was refused, or the 'changed elsewhere' question is still open. The text stays on screen as unsaved, but the ticket is accepted or filed without it.
  Where: core/web/ui/src/features/edit-ticket/ui/Actions.svelte:89, drafts.ts:234.
  Found by the review of 7VBM68, which Kinan accepted on 2026-12-22 with this open. The review recommends stopping the buttons; it needs no server change.
definition-of-done: "With unsaved text on the ticket the four actions stop and say 'you have unsaved text' until it is saved or discarded; a test covers it"
tags:
  - web
blocked-by: []
related: []
follows: 01MA7AC5ZATBSKW5YFWB7VBM68
commits: []
created-at: 2026-12-21T23:48:36Z
updated-at: 2026-12-22T03:07:25Z
updated-by: Kinan
claimed-by: DZQ75T-1915458
claimed-at: 2026-12-22T02:56:36Z
outcome-what: "Accept, File away, Archive and Reject check for unsaved text inside the ticket's write queue and stop with 'you have unsaved text'"
outcome-why: "A refused save or an open 'changed elsewhere' question left text on screen while the ticket was accepted or filed without it"
outcome-resolves: Unsaved text stops all four until saved or discarded; a save that succeeds lets the press go on; without unsaved text they work as before
---

# Web panel: Accept, Archive, File away and Reject go ahead while text on the ticket is unsaved

## Definition of Done

- [x] With unsaved text on the ticket the four actions stop and say 'you have unsaved text' until it is saved or discarded; a test covers it
  proof: drafts.requireSaved in the ticket's write queue (Actions.svelte close + Reject send); e2e 'with unsent text Accept, Reject, File away and Archive stop...', 'the save a press starts is waited for...', unit test in drafts.test.ts
- [x] Without unsaved text the four actions work as before
  proof: e2e 'Reject and Archive go through...', the Accept and File away halves of 'with unsent text...'; 53/53 e2e in chromium and firefox

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 02:56 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (orca orchestration send --to). Worked together with the other of Z5WFVA/82PDE7 on branch feat/z5wfva, umbrella feat/web-board.
- **2026-12-22 02:57 · Kinan** — Settled from the code by the dispatcher: pressing a button blurs the text field, and that queues a save. So the check belongs in the ticket's write queue, directly before the action is sent, not only at the press: a save that succeeds lets the action go on, one that is refused or ends in 'changed elsewhere' stops it. Every draft on the ticket counts as unsaved text, except the reject reason that Reject itself sends.
- **2026-12-22 03:07 · Kinan** — Message stays beside the button until that button is pressed again, like every other refusal there. Reject shows it as 'Not saved: you have unsaved text' (the NewText failure line). Restore and Delete are not checked; drag, drop and the m picker on the board are not either, the ticket names only the four panel buttons.
