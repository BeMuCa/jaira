---
id: 01MADG3KC9HPF2BEVQ0H82PDE7
title: "Web panel: Accept, Archive, File away and Reject go ahead while text on the ticket is unsaved"
status: testing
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
updated-at: 2026-12-22T03:12:32Z
updated-by: Kinan
claimed-by: DZQ75T-1915458
claimed-at: 2026-12-22T02:56:36Z
outcome-what: "Accept, File away, Archive and Reject check for unsaved text inside the ticket's write queue and stop with 'you have unsaved text'"
outcome-why: "A refused save or an open 'changed elsewhere' question left text on screen while the ticket was accepted or filed without it"
outcome-resolves: Unsaved text stops all four until saved or discarded; a save that succeeds lets the press go on; without unsaved text they work as before
review-summary: none
review-gaps: "Browser tests (core/web/ui/e2e/move.e2e.ts): the Actions region locator was written out three times and onAccept rebuilt what act() does; now one actions() and one act(). Product code: nothing to cut. close() in Actions.svelte is post() plus the unsaved-text check inside the queued write, so it cannot call post(); its repo and id parameters hold the values from the click. requireSaved is the only such check in the page; dirty() in create-ticket covers the create form's own draft, not a ticket's."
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
- **2026-12-22 03:08 · Kinan** — critique, first pass, whole diff of 758444e5 read: no findings. The check sits in the ticket's write queue as the 02:57 note settles, and is one function in drafts.ts used by all four buttons. Traced: a refused save and an open 'changed elsewhere' question keep their draft, so they stop the press; a save that lands drops it, so the press goes on. An Accept queued behind a follow-up save runs after that form's drafts are cleared. Drafts without a box of their own are listed with a Discard button (Unsaved.svelte), so nobody gets stuck. Left alone on the 03:07 note: the refusal stays until the button is pressed again; Restore, Delete and moves on the board are not checked. drafts.test.ts 31/31; a fresh build is identical to the committed dist.
- **2026-12-22 03:12 · Kinan** — optimize: read together with afaca543. Only e2e/move.e2e.ts changed; a fresh npm run build gives the committed dist unchanged. npm test 429/429, npm run e2e 53/53 in chromium and in firefox.
