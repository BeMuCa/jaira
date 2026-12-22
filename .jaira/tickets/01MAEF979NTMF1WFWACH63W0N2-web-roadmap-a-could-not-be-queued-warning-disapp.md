---
id: 01MAEF979NTMF1WFWACH63W0N2
title: "Web roadmap: a 'could not be queued' warning disappears at the next write"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: A not-queued warning on the roadmap page stays until the person dismisses it or the same milestone is written again and queued.
context: |-
  The roadmap page forgets that a change was not queued as soon as any other write goes through.
  The change is then lost at the next fetch and nobody was told twice.
  Where: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:92, every write replaces 'notice' from push_error.
  Use the answer field not_queued (added by TQ4YRM): the not-queued text alone. push_error still holds it joined in front of a push failure, so do not show it twice.
  The ticket panel already does this: features/edit-ticket/model/notices.ts (pushFailure, noteQueue).
  Left out of TQ4YRM because RoadmapPage.svelte belongs to branch feat/cf12t1.
  The RoadmapData type in entities/milestone/model/types.ts lacks not_queued.
definition-of-done: "A not-queued warning on the roadmap page stays through other successful writes and a second unqueued write of another milestone, until dismissed or that milestone is written and queued; tested"
tags:
  - web
blocked-by: []
related: []
follows: 01MADCS4JCQQG3SES03NTQ4YRM
commits: []
created-at: 2026-12-22T08:53:26Z
updated-at: 2026-12-22T11:22:35Z
updated-by: Kinan
claimed-by: DZQ75T-1165988
claimed-at: 2026-12-22T10:07:56Z
outcome-what: "Roadmap page keeps not-queued warnings per milestone in the edit-ticket store (empty ticket id), shown until Dismiss or a queued write of that milestone; the send order decides between overlapping writes."
outcome-why: "Every later write replaced the notice line, so the only word of a change that will never reach teammates disappeared."
outcome-resolves: "Warning survives other writes, board and repo switches, and late answers; push failure text unchanged and not doubled; a queued milestone change from the ticket panel ends it. npm test 472/472, e2e 109/109 Chromium and Firefox. Checked: overlapping writes, refused writes (no change), repo switch, text rendered as text."
---

# Web roadmap: a 'could not be queued' warning disappears at the next write

## Definition of Done

- [x] A not-queued warning on the roadmap page stays through other successful writes and a second unqueued write of another milestone, until dismissed or that milestone is written and queued; tested
  proof: core/web/ui/e2e/move.e2e.ts: 'a roadmap warning of a change not queued stays until dismissed or its milestone is queued', 'a milestone queued from the ticket panel ends its roadmap warning'; features/edit-ticket/model/notices.test.ts: 'a roadmap warning, under the empty id, stays apart from the tickets of its repo'
- [x] A failed-push notice behaves as before and the not-queued text shows once
  proof: core/web/ui/e2e/move.e2e.ts: 'a push failure beside a change not queued is told once each'
- [x] the warning belongs to its repo: it is still there after going to the board and back or to another repo and back, also when the answer came after the switch, and never shows on another repo; browser test
  proof: core/web/ui/e2e/move.e2e.ts: 'a roadmap warning belongs to its repo'
- [x] of two overlapping writes of one milestone the one sent last decides: a late answer of the older one neither clears nor restores the warning; browser test
  proof: core/web/ui/e2e/move.e2e.ts: 'a late answer of an older write does not clear a newer warning', '... does not restore a newer warning' (both fail without the send number)
- [x] npm test and npm run e2e green; dist rebuilt; release note line added
  proof: npm test 472/472, e2e 109/109 Chromium and Firefox; dist rebuilt; core/release/notes/63W0N2.md

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Start after YGCASV is committed: both change the notice area of core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte. entities/milestone/model/types.ts, Written: add `not_queued?: string` and extend the comment: push_error holds that text too, in front of a push failure.
- [x] features/edit-ticket/model/store.svelte.ts: add `export const noteUnqueued = (repo: string, milestone: string, message?: string) => noteQueue(queued, repo, "", milestone, message)` with the comment "a write of the milestone itself (roadmap page) has no ticket: it stands under the empty id". notices.ts keeps its code; say in the comments of noteQueue and queuedOf that the id is empty for the roadmap page.
- [x] store.svelte.ts, sent(): when milestone is set and t.not_queued is empty, also call noteUnqueued(repo, milestone): a queued write from the ticket panel sends the whole milestone file, so it ends the roadmap warning too. An unqueued panel write leaves the roadmap warning alone.
- [x] features/edit-ticket/index.ts: export noteUnqueued from the store and pushFailure from ./model/notices. The page imports noteUnqueued, unqueuedOf, dismissUnqueued and pushFailure from @/features/edit-ticket; pages may import features, so nothing moves to shared.
- [x] RoadmapPage.svelte, write(): take `const r = repo; const n = ++sends.asked;` first. Wrap fn: shown.write(async () => { const a = await fn(); if (a.id && n > (sends.answered[a.id] ?? 0)) { sends.answered[a.id] = n; noteUnqueued(r, a.id, a.not_queued); } return a; }). Declare `const sends = { asked: 0, answered: {} as Record<string, number> }` in a `<script lang="ts" module>` block, not as $state: like the store it must outlive the page, or a late answer from before a visit to the board counts as new. The wrap notes the warning for repo r even when shown.write() answers null because another repo is shown.
- [x] RoadmapPage.svelte, write(), after the await: `if (w) { const failed = pushFailure(w); notice = failed ? `Saved here, but not pushed: ${failed}` : ""; }`. The text for a failed push stays word for word.
- [x] RoadmapPage.svelte, markup after the refused list of YGCASV and before notice: {#each unqueuedOf(repo, "") as [milestone, text] (milestone)} <div class="mark" role="status">{text} <button class="dismiss" onclick={() => dismissUnqueued(repo, "", milestone)}>Dismiss</button></div> {/each}. The repo effect must not clear these; they are keyed by repo. Reuse the .dismiss style.
- [x] features/edit-ticket/model/notices.test.ts: test "a roadmap warning, under the empty id, stays apart from the tickets of its repo": noteQueue with id "" for m1 and m2 and with id "T1" for m1; queuedOf(q, "r", "") lists m1 and m2 only, queuedOf(q, "r", "T1") lists its own only, clearing "" / m1 leaves m2 and T1.
- [x] e2e/move.e2e.ts, beside the roadmap tests: helper `unqueue(name, path, push = "")` that routes the writes on path, fetches the real answer and fulfils it with not_queued: `${name} could not be queued` and push_error: that text, plus `; ${push}` when push is given (see the test "a milestone write that was not queued stays in the panel until dismissed"). Helper `const warnings = () => page.locator("div.mark[role=status]")`.
- [x] e2e test "a roadmap warning of a change not queued stays until dismissed or its milestone is queued": Next colour on a with unqueue: one warning. The same on b with its own text: two warnings. unrouteAll, Next colour on b: only the one of a is left. Edit b and Save: still there. Next colour on a: gone. Then unqueue a once more and press Dismiss: gone.
- [x] e2e test "a push failure beside a change not queued is told once each": unqueue with push "remote is away": p.mark reads exactly "Saved here, but not pushed: remote is away" and the not-queued text is on the page once. A clean write of b empties p.mark and leaves the warning. A further case with push_error only and no not_queued gives the p.mark line and no warning.
- [x] e2e test "a roadmap warning belongs to its repo": hold the unqueued colour answer of a back, m.toTwo(), let it through, m.untouched(); then page.goBack() and wait for m.bubble(m.a): the warning shows. Set location.hash to the same repo key with /board, wait for section.lane, page.goBack(), wait for the bubble: still there. Never page.reload() here, which empties the store.
- [x] e2e test "a late answer of an older write does not clear a newer warning": two Next colour on a; the route holds the clean answer of the first and answers the second with not_queued; then let the first through: the warning is still there. The other way round (first unqueued and late, second clean): no warning.
- [x] e2e test "a milestone queued from the ticket panel ends its roadmap warning": create a ticket, unqueue a, open the ticket over the roadmap by the address (?ticket=<id>), tick milestone a under Change milestones: the roadmap warning is gone.
- [ ] Write core/release/notes/63W0N2.md, one line: - When the web roadmap says that a milestone change "could not be queued for the remote", fix the cause it names and make the change again if it is gone after the next fetch; the warning now stays through other changes until you dismiss it or that milestone is saved and queued.
- [ ] Run npm test and npm run build in core/web/ui, build the Go binary with the new dist, run npm run e2e with JAIRA_BIN in Chromium and in Firefox. Commit sources, dist, tests, note and ticket file together as fix(63W0N2).

## Progress
- **2026-12-22 10:13 · Kinan** — Planning. The note on YGCASV describes the three kinds of notice on the roadmap page; this ticket adds the third.
Why the store of features/edit-ticket and not page state: the page is destroyed when the person goes to the board (key b), and page state would forget the warning there. The store lives as long as the browser tab and is keyed by repo.
Why nothing moves to shared: a page may import a feature, and one store lets a queued write from the ticket panel end the roadmap warning.
Why the wrap inside shown.write(): it answers null when another repo is shown by then, and the warning would be lost although nothing sends that change later.
Why the send number: two quick presses on Next colour overlap, and the slow push of the first can answer after the second. The rule is the one shown.ts has for data.
Not covered: a page reload empties the store, as in the ticket panel. A queued roadmap write does not clear a warning in a ticket panel; there Dismiss does.
- **2026-12-22 11:22 · Kinan** — In e2e, holdBack() lets a request through with r.continue(), which skips every other page.route on it. To hold an answer that another route rewrites, write the route with r.fallback().
