---
id: 01MAEF979NTMF1WFWACH63W0N2
title: "Web roadmap: a 'could not be queued' warning disappears at the next write"
status: done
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
commits:
  - 338c4c6f32264d90ec08350208621018015a40d6
  - b57fc55e6f2d9d8df83d231b00d1be6d7914ff9c
  - 65265fbc9cd5a733804490df3fd0a66e91729dd8
  - fd20f159e9ed53bc9db4a16435c07f3dd514da66
  - 8d110e524cd6f71372b79c874c2db40b76d49bbe
  - 01e4b02111e801a370a66ed2edcadbec61937817
created-at: 2026-12-22T08:53:26Z
updated-at: 2026-12-22T14:26:05Z
updated-by: Kinan
claimed-by: DZQ75T-1165988
claimed-at: 2026-12-22T10:07:56Z
outcome-what: "Both warning findings and the ordering finding fixed: answers of milestone writes name queued and unqueued IDs (msRecorder), and the edit-ticket store orders tickets', panel's and roadmap's answers by send number per repo and ID."
outcome-why: "A write that changed nothing cleared the warning, a successor's failure was filed under the removed milestone, and panel and roadmap writes overtook each other."
outcome-resolves: "Unchanged Save keeps the warning; a successor's failure stands under the successor; an older panel answer clears nothing newer. npm test 476/476, e2e 116/116 Chromium and Firefox, go test -race internal/cli core/web."
review-summary: "A roadmap warning that a change could not be queued for the remote is now kept per repository and milestone in the store the ticket panel already uses, instead of in the one line every write replaces. The server names in each answer the milestones it queued (queued) and those it could not (unqueued, with the text). Only a milestone named as queued ends its warning, so a save that changes nothing ends none. Of two overlapping writes the one sent last decides, across roadmap and ticket panel. A failed push keeps its own line, and the not-queued text is no longer repeated in it."
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: a queued write on the roadmap does not end a warning shown in a ticket panel for the same milestone, though the other way round it does; there Dismiss ends it. docs/superpowers/specs/2026-12-19-web-board-design.md line 104 says shorter than that that a queued ID ends the warning
  note: limit: reloading the page forgets the warnings, as in the ticket panel
test-verdict: "pass: 65265fbc, clean clone: go vet ok, go test -race 42 packages ok, npm test 477/477, npm run build leaves dist unchanged, e2e 118/118 Chromium and Firefox. DoD 1-5 verified (e2e roadmap warning tests, notices.test.ts). Browser probe with a really broken milestone queue: warning survives another milestone's write and a repo and board switch, goes when that milestone is queued; real queued/unqueued use the milestone id as the fakes do."
hunt-verdict: "pass: bughunt done at ebb050a7, 0 change open, 0 pre-existing"
review-verdict: "accept: all five definition-of-done items hold; a run with a queue that really cannot be written gave the answers the page relies on; no blocker"
review-round: 2
review-verdict-gaps: |-
  note: limit: a queued write on the roadmap does not end a warning shown in a ticket panel for the same milestone, though the other way round it does; there Dismiss ends it. docs/superpowers/specs/2026-12-19-web-board-design.md line 104 says shorter than that that a queued ID ends the warning
  note: limit: reloading the page forgets the warnings, as in the ticket panel
review-check: |-
  Setup, once for all eight tickets, in a terminal inside a checkout of this branch:
  1. mkdir -p ~/jaira-try && docker run --rm -u $(id -u):$(id -g) -v "$PWD":"$PWD" -v ~/jaira-try:/out -v ~/.cache/jaira-go:/c -e HOME=/tmp -e GOCACHE=/c/build -e GOMODCACHE=/c/mod -e GOFLAGS=-buildvcs=false -w "$PWD" golang:1.27 go build -o /out/jaira ./cmd/jaira
  2. cd ~/jaira-try && export JAIRA_HOME=~/jaira-try/home && for r in one two; do git init -q --bare $r.git; git clone -q $r.git $r; (cd $r && ../jaira init </dev/null); done
  3. ./jaira web --port 4800   -> the browser opens a board with the repositories one and two. Nothing here touches your real boards.
  Then:
  4. Choose repository one, open Roadmap in the sidebar and make two milestones, alpha and beta.
  5. In a second terminal: chmod -R a-w ~/jaira-try/home/state/one-*/outbox   (nothing can be queued for the remote)
  6. Select alpha and press c -> a line says alpha was written here but could not be queued, with Dismiss. Select beta and press c -> a second line for beta.
  7. chmod -R u+w ~/jaira-try/home/state/one-*/outbox   then select beta and press c -> only beta's line goes, alpha's stays.
  8. Go to the board and back, then to repository two and back -> alpha's line is still there in one and never shows in two.
  9. Select alpha and press c -> its line goes.
---

# Web roadmap: a 'could not be queued' warning disappears at the next write

## Definition of Done

- [x] A not-queued warning on the roadmap page stays through other successful writes and a second unqueued write of another milestone, until dismissed or that milestone is written and queued; tested
  proof: e2e: 'a roadmap warning of a change not queued stays until dismissed or its milestone is queued' (Save without changes keeps it); TestWebMilestoneAnswerNamesWhatWasQueued
- [x] A failed-push notice behaves as before and the not-queued text shows once
  proof: core/web/ui/e2e/move.e2e.ts: 'a push failure beside a change not queued is told once each'
- [x] the warning belongs to its repo: it is still there after going to the board and back or to another repo and back, also when the answer came after the switch, and never shows on another repo; browser test
  proof: core/web/ui/e2e/move.e2e.ts: 'a roadmap warning belongs to its repo'
- [x] of two overlapping writes of one milestone the one sent last decides: a late answer of the older one neither clears nor restores the warning; browser test
  proof: e2e: 'a late answer of an older write ...', 'an older answer of the panel does not clear a newer roadmap warning'; notices.test.ts: 'the roadmap and the panel write one milestone: one order for both, per repo'
- [x] npm test and npm run e2e green; dist rebuilt; release note line added
  proof: npm test 476/476, e2e 116/116 Chromium and Firefox, go vet, go test -race internal/cli core/web; dist rebuilt; core/release/notes/63W0N2.md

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
- [x] Write core/release/notes/63W0N2.md, one line: - When the web roadmap says that a milestone change "could not be queued for the remote", fix the cause it names and make the change again if it is gone after the next fetch; the warning now stays through other changes until you dismiss it or that milestone is saved and queued.
- [x] Run npm test and npm run build in core/web/ui, build the Go binary with the new dist, run npm run e2e with JAIRA_BIN in Chromium and in Firefox. Commit sources, dist, tests, note and ticket file together as fix(63W0N2).

## Progress
- **2026-12-22 10:13 · Kinan** — Planning. The note on YGCASV describes the three kinds of notice on the roadmap page; this ticket adds the third.
Why the store of features/edit-ticket and not page state: the page is destroyed when the person goes to the board (key b), and page state would forget the warning there. The store lives as long as the browser tab and is keyed by repo.
Why nothing moves to shared: a page may import a feature, and one store lets a queued write from the ticket panel end the roadmap warning.
Why the wrap inside shown.write(): it answers null when another repo is shown by then, and the warning would be lost although nothing sends that change later.
Why the send number: two quick presses on Next colour overlap, and the slow push of the first can answer after the second. The rule is the one shown.ts has for data.
Not covered: a page reload empties the store, as in the ticket panel. A queued roadmap write does not clear a warning in a ticket panel; there Dismiss does.
- **2026-12-22 11:22 · Kinan** — In e2e, holdBack() lets a request through with r.continue(), which skips every other page.route on it. To hold an answer that another route rewrites, write the route with r.fallback().
- **2026-12-22 11:48 · Kinan** — critique at 338c4c6f, round 1, must fix. (1) Definition of done 1: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:111-113 and core/web/ui/src/features/edit-ticket/model/store.svelte.ts:30 take every answer without not_queued as 'this milestone was queued'. That is not so when the write changed nothing: core/milestone/write.go:206 (editLocked) returns before saveAll and queues nothing. Goal of a not queued, warning shows, Edit a, Save with the same values: 200 without not_queued, the warning goes, the change is still only here and the next fetch overwrites it. The same with Connect or Remove sent twice. (2) Definition of done 1: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:113 files the warning under the milestone of the request, but Remove also saves the milestones behind it (write.go saveAll with succ). If only the one behind could not be queued, its warning stands under the removed one: a later write of the removed one clears it, a queued write of the right one does not. Fix for the first two: let the answer name the milestones it did queue and the one it could not. internal/cli/web_roadmap.go and the ticket milestones write can pass a recorder around w.y that notes the IDs of RecordMilestone calls (embed the Syncer, so CatchUpMilestones still runs). The store clears exactly the queued IDs and files the warning under the failed one. No change to core/refsync; core/milestone keeps recording nothing for an unchanged file (write_test.go asserts it). (3) Definition of done 4: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:5,107-113 keeps the send order in the page, while core/web/ui/src/features/edit-ticket/model/store.svelte.ts:30 clears the same warning with no order. A panel write of the milestone queued earlier and answered late clears the newer roadmap warning, and an older unqueued roadmap answer restores one a newer panel write ended. The key lacks the repo too: two checkouts of one repository have the same milestone IDs. Move the counter into the store beside queued, key it by repo and milestone, take the number for both writers when the request is sent. Tests: Go, an unchanged Edit and a Remove whose successor alone fails; browser, a Save without changes keeps the warning, and an older panel answer does not clear a newer one. Let stand: the empty ticket id as the roadmap's place in the store (queuedOf keeps it apart, tested); the send number is not a copy of shown.ts, which orders data per page and not warnings per milestone; a queued roadmap write does not end a panel's warning (planning note).
- **2026-12-22 12:18 · Kinan** — Critique round 1 fixed. Departures from the plan, on the teamlead's order: the page's send counter (RoadmapPage module script) is gone; the edit-ticket store orders every writer's answer by send number per repo and ID (noteRecorded). A warning is cleared only for an ID the answer names as queued. internal/cli/web_late.go: msRecorder around w.y notes each RecordMilestone, so a Remove whose successor alone fails files the warning under the successor. core/refsync, core/ticket, core/milestone unchanged. Still so: a queued roadmap write does not end a panel's warning (planning note).
- **2026-12-22 12:39 · Kinan** — critique at ab54c23f, round 2: all three findings of round 1 are fixed. The answer names the milestones queued and not queued (msRecorder), only a named one clears its warning, a successor's failure stands under the successor, and one send order per repository and ID covers panel and roadmap. No new finding. Two plan items (release note, test runs and commit) are still open although both were done; tick them before the last lane.
- **2026-12-22 13:01 · Kinan** — hunt report: 0 findings | read whole: web_late.go, web_roadmap.go, web_write.go, push.ts, notices.ts, store.svelte.ts, write.ts, Pickers.svelte, RoadmapPage.svelte | not checked: test files, e2e, spec doc and release notes not read; no browser run, UI timing findings are by reading
- **2026-12-22 13:01 · Kinan** — bughunt: done at 65265fbc - 0 findings, first hunt; concurrency, error paths, input, permissions checked; files: internal/cli/web_late.go internal/cli/web_roadmap.go internal/cli/web_source.go internal/cli/web_write.go core/web/ui/src/entities/milestone/model/types.ts core/web/ui/src/features/edit-ticket/api/write.ts core/web/ui/src/features/edit-ticket/index.ts core/web/ui/src/features/edit-ticket/model/notices.ts core/web/ui/src/features/edit-ticket/model/store.svelte.ts core/web/ui/src/features/edit-ticket/ui/Pickers.svelte core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte
- **2026-12-22 13:21 · Kinan** — bughunt: done at 14c52ae4 - 0 findings, follow-up hunt: no change of this ticket's own since 65265fbc, nothing read; files: internal/cli/web_late.go internal/cli/web_roadmap.go internal/cli/web_source.go internal/cli/web_write.go core/web/ui/src/entities/milestone/model/types.ts core/web/ui/src/features/edit-ticket/api/write.ts core/web/ui/src/features/edit-ticket/index.ts core/web/ui/src/features/edit-ticket/model/notices.ts core/web/ui/src/features/edit-ticket/model/store.svelte.ts core/web/ui/src/features/edit-ticket/ui/Pickers.svelte core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte
- **2026-12-22 13:52 · Kinan** — bughunt: done at ebb050a7 - 0 findings, follow-up hunt: no change of this ticket's own since 14c52ae4, nothing read; files: internal/cli/web_late.go internal/cli/web_roadmap.go internal/cli/web_source.go internal/cli/web_write.go core/web/ui/src/entities/milestone/model/types.ts core/web/ui/src/features/edit-ticket/api/write.ts core/web/ui/src/features/edit-ticket/index.ts core/web/ui/src/features/edit-ticket/model/notices.ts core/web/ui/src/features/edit-ticket/model/store.svelte.ts core/web/ui/src/features/edit-ticket/ui/Pickers.svelte core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte
- **2026-12-22 14:00 · Kinan** — review: done at ebb050a7
- **2026-12-22 14:18 · Kinan** — report: a not-queued warning on the roadmap stays until dismissed or that milestone is queued; head ebb050a7 on umbrella a61456ca | signoff, context 271k of 1000k, cache warm 60 min after the last answer | nothing for a person; follow-up KK1RZX
- **2026-12-22 14:25 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
