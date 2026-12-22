---
id: 01MADABG882W8ZPV9G7W7QZGSR
title: Web board stays on Loading after a broken repo is fixed
status: critique
ready: true
creator: Kinan
goal: "The selected repo shows its board again once it can be opened, without pressing r"
context: |-
  Selected repo fails to open, then gets fixed: the page stays on Loading with the old boardError until r or a ticket change.
  core/web/ui/src/shared/lib/live.ts:195-203: a 'repos' event only reloads the list; reconcile() returns early for an unchanged repo and board.
  Found by the bug hunt on YWGZM3, older than it (b4f9e80b). Reproduced with a script: only /api/repos is fetched.
definition-of-done: "A repos event for a selected repo that had a boardError refetches its board, with a test in live.test.ts"
tags:
  - web
blocked-by: []
related: []
follows: 01MA7AC9XJVA2EWBB890YWGZM3
commits: []
created-at: 2026-12-21T22:08:03Z
updated-at: 2026-12-22T07:44:40Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-3770686
claimed-at: 2026-12-22T07:25:43Z
outcome-what: "live.ts: flag 'recheck' set by repos events, changes of the shown repo, r, every stream open and a broken list entry of the shown repo; loadRepos and a failed loadBoard read the board once more when it is set; tests, release note, dist rebuilt"
outcome-why: "The board read decided on a repo list older than the event, so a repaired repo stayed on Loading with the old error"
outcome-resolves: "DoD 1-5 each covered by node tests in live.test.ts. Checked: concurrency (events and repo selection during an in-flight board or list read), errors (500, 404 loop bounded: 404's own list reread does not set the flag; the info.error branch sends no request), no new input or permissions. npm test 449/449, npm run build ok"
review-summary: "core/web/ui/src/shared/lib/live.ts:165 loadBoard returns early on info.error without setting recheck, and live.ts:170 clears recheck for a read of the repo shown before; so a broken repo selected while a newer /api/repos answer is in flight stays on Loading with the old error once that answer says it is repaired. Set 'recheck = true' in the info.error branch: nothing was read, the decision rests on the list alone"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Web board stays on Loading after a broken repo is fixed

## Definition of Done

- [x] A repos event for a selected repo that had a boardError refetches its board, with a test in live.test.ts
  proof: live.test.ts 'a repaired repo shows its board again, seen through a repos event'; live.ts loadRepos recheck
- [x] the same holds when the repair is seen through r, a reconnect or a change event, and for a repo that broke while its board was on screen (node tests)
  proof: live.test.ts 'a repaired repo shows its board again, seen through r / a reconnect / a change event / a garbled event', 'a repo that breaks while shown says so...'
- [x] no endless reload: a board answered with 404 while /api/repos still lists the repo is read once per event, not in a loop (node test)
  proof: live.test.ts 'a 404 for a repo still listed reads the board once per event, not in a loop'
- [x] a repos event that arrives while the failing board read, or an older /api/repos answer, is still in flight leads to one more board read (node tests)
  proof: live.test.ts 'a repos event while the failing board read is in flight...', '...older list answer is in flight...'
- [x] a broken repo selected while the /api/repos answer that repairs it is in flight gets its board (node test)
  proof: live.test.ts 'a broken repo selected while the list that repairs it is in flight gets its board' (failed before the fix); live.ts loadBoard info.error branch sets recheck

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] after 1KE1PC, on top of its live.ts. Tests first in core/web/ui/src/shared/lib/live.test.ts, one per definition-of-done case: list entry with error then repaired via repos, r, reconnect, change; board read failed with 500 then repos event; broke while shown; 404 loop; event during the failing read; event during an older list answer
- [x] live.ts: one flag 'recheck' (asked to look again, no board read started since). Set it in onEvent for 'repos' and for a change of the shown repo, and in reloadAll(). Clear it in loadBoard right before deps.get, not in the early returns
- [x] live.ts loadRepos: after reconcile(), if recheck and (boardError or the shown repo's list entry has an error) call loadBoard(). live.ts loadBoard: after setting boardError for a failed read, if recheck call loadBoard()
- [x] leave the 404 branch calling loadRepos() without setting recheck: that is what ends the loop; add the rule to the list in the file header
- [x] write core/release/notes/7QZGSR.md, one line starting '- '
- [x] in core/web/ui: npm test, npm run build; commit src, core/web/ui/dist, the note and the ticket file together as fix(7QZGSR); no browser test needed

## Progress
- **2026-12-22 07:25 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead); one worktree feat/1ke1pc for 1KE1PC, 7QZGSR, 8HWPKK
- **2026-12-22 07:29 · Kinan** — Class of fault: the board read decides on a repo list that is older than the event. reloadAll() and a change event start loadRepos and loadBoard together; loadBoard sees the old list entry with its error and returns without fetching, and the good list that follows does not trigger it again. So one press of r does not help either, only the second does.
Why a flag and not 'boardError is set, so refetch after every list answer': loadBoard answers a 404 by calling loadRepos; with the repo still listed that would fetch, 404, list, fetch without end. The flag is cleared when a fetch starts and only an event, r or an open sets it, so each of those buys at most one more read.
The server adds no loop: hub.go publishes 'repos' only when the list or an error text changed, not on a failed board read.
A repo that breaks while shown now drops its old board from memory (data null, as when it was broken from the start). The page already shows 'This repository cannot be opened' then; without it the old board came back stale after the repair.
Tried on a scratch copy of live.ts: all cases above pass, no existing test breaks through this change.
- **2026-12-22 07:43 · Kinan** — critique: core/web/ui/src/shared/lib/live.ts:165 loadBoard returns early on info.error without setting recheck, and live.ts:170 clears recheck for a read of the repo shown before; so a broken repo selected while a newer /api/repos answer is in flight stays on Loading with the old error once that answer says it is repaired. Set 'recheck = true' in the info.error branch: nothing was read, the decision rests on the list alone
Steps, reproduced with createLive: repo a is shown, b is listed as broken; r (or a stream open, or a repos plus a change event for a) starts a list read and a board read of a; the board of a answers first; b is selected and its old list entry says broken; the list answers with b repaired. Result: boardError 'cannot open', data null, no request for the board of b until the next event or r.
The window is as short as one /api/repos answer, and the base commit has the same fault, but it is this ticket's own class (board decision on a list older than the event) and breaks the rule in the header of live.ts.
Tried on a scratch copy: with that one line the 44 tests of live.test.ts pass, and a random run of 20000 sequences (break, repair, repo gone, select, pause, reconnect, r, answers out of order) ends wrong 0 times instead of 8. No loop: that branch sends no request. Please add the steps above as a node test and rebuild core/web/ui/dist.
Let stand: the flag itself. Reading the list first and then always the board would be simpler, but reads the board twice at start, which definition-of-done item 2 of 1KE1PC forbids.
