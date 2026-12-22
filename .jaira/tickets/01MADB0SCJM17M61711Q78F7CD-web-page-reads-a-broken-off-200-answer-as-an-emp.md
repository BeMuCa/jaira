---
id: 01MADB0SCJM17M61711Q78F7CD
title: Web page reads a broken-off 200 answer as an empty object and crashes
status: testing
ready: true
creator: Kinan
goal: "An answer of 'jaira web' that breaks off is shown as a failed load, and never replaces the board or the ticket on screen."
context: |-
  A 200 answer whose body breaks off reaches the page as an empty object, and the page crashes on it.
  Where: core/web/ui/src/shared/api/http.ts, line 18: res.json().catch(() => ({})). The {} is meant for error answers without JSON, but it is also returned when res.ok is true.
  Seen: 'npm run e2e' in core/web/ui with JAIRA_E2E_BROWSER=firefox, 1 of 4 full runs on 2026-12-21, while the machine was busy. The last test, 'no page error in any of it', failed with: can't access property "length", t.data.lanes is undefined; and: can't access property "trim", t is undefined. The first is the board page, the second probably the ticket panel.
  Likely trigger there: a page reload while a load is under way. Not proven; read from the code. The same can happen when the server ends in the middle of an answer.
  Not seen in Chromium, which is the only browser CI runs. The line is older than the drag and drop ticket 8BKBNK, where it was found.
definition-of-done: "request() rejects when a 2xx answer has no readable JSON body, and still reports the status for an error answer without JSON; a node test covers both"
tags:
  - web
blocked-by: []
related: []
follows: 01MA7AB4MYB8N2TQ1GMJ8BKBNK
commits: []
created-at: 2026-12-21T22:19:41Z
updated-at: 2026-12-22T00:07:58Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-2398951
claimed-at: 2026-12-22T00:01:42Z
outcome-what: "request() rejects a 2xx answer whose body is not readable JSON; error answers without JSON still report their status. Tests in shared/api/http.test.ts and shared/lib/live.test.ts, dist rebuilt, release note."
outcome-why: "A broken-off 200 reached the page as {} and crashed the board and ticket panel."
outcome-resolves: "DoD 1: http.test.ts. DoD 2: the live store keeps the board and sets boardError, which the board page shows as the stale mark (live.test.ts). DoD 3: 9 Firefox e2e runs in a row passed (runs 2-10; run 1 timed out on page.goto under load). Checked: error paths and unusual input (empty, cut, non-JSON); no concurrency or permission change. Edge: a broken-off answer to a write reports failure though the write landed."
review-summary: none
review-gaps: "live.test.ts: the new test wrote the rig's fail() helper out by hand; it now calls it (4 lines to 2). Left alone: http.ts, where request() is the only fetch in the page, the error message exists once and nothing is orphaned; the five unreadable bodies in http.test.ts, which take different paths (stream error, parse error, no body)."
---

# Web page reads a broken-off 200 answer as an empty object and crashes

## Definition of Done

- [x] request() rejects when a 2xx answer has no readable JSON body, and still reports the status for an error answer without JSON; a node test covers both
  proof: core/web/ui/src/shared/api/http.ts request(); core/web/ui/src/shared/api/http.test.ts (broken off, cut short, empty, no body, not JSON x 2xx and 502)
- [x] With a board on screen, a board answer that breaks off leaves that board there with the stale mark and no page error; a browser or node check covers it
  proof: test 'a board answer that breaks off leaves the board on screen and marks it stale' in core/web/ui/src/shared/lib/live.test.ts; stale mark: BoardPage.svelte:39 fed by App.svelte:92 boardError
- [x] npm run e2e passes in Firefox 5 times in a row; dist rebuilt and a release note line added
  proof: Firefox 'npm run e2e' on a throwaway merge with origin/feat/8bkbnk: runs 2-10 in a row 37/37 pass; dist rebuilt; core/release/notes/78F7CD.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-21 23:26 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (orca orchestration send)
- **2026-12-21 23:27 · Kinan** — npm run e2e is not on feat/web-board yet, only on origin/feat/8bkbnk (core/web/ui/e2e/move.e2e.ts). Definition of done 3 is checked in a throwaway worktree outside the repository that merges origin/feat/8bkbnk with this branch; that merge is never pushed and 8BKBNK's commits never land on feat/78f7cd.
- **2026-12-21 23:49 · Kinan** — teamlead: before signoff merge origin/feat/web-board (a09dd15c or newer, holds 7VBM68), keep both sides, rebuild dist, go test -race ./... and npm test, push, send the sha. No acceptance page: Kinan tests the whole umbrella branch at the end. The teamlead merges into feat/web-board.
- **2026-12-21 23:50 · Kinan** — Go side: every 2xx that request() reads is writeJSON (web.go:545); only /api/events (EventSource) and static files are not. So no legitimate empty 2xx body. Callers: all catch a rejection; board, ticket loader, review page keep what they show. Edge left: a broken-off answer to a WRITE shows an error though the write landed; settings page then shows the old value until reopened.
- **2026-12-22 00:00 · Kinan** — e2e: run 1 failed once, page.goto Timeout 8000ms in the first test, while go test -race ran beside it (load ~35) on a freshly downloaded Firefox; runs 2-10 all 37/37. Install needed: npx playwright install firefox.
- **2026-12-22 00:01 · Kinan** — critique round 1: no findings. The fix sits in request(), the one place every load goes through; the signature is unchanged, and the callers read (live.ts loadBoard, ticket loader.ts, the pages) already keep what they show on a rejection. Considered and let stand: the shorter 'if (!res.ok) {...}; return res.json()' would show the browser's own parse error as the stale mark, so the own message earns its lines. The write edge (a broken-off answer to a write reports an error though it landed) stands as noted on 2026-12-21 23:50. 70 changed lines outside .jaira, so optimize stays its own lane.
- **2026-12-22 00:07 · Kinan** — optimize round 1: test-only cleanup, http.ts and dist unchanged (rebuild is byte-identical). The shortened store test still fails when the res.ok check is taken out of request(). Gates: npm test 166/166, go test -race ./... green in golang:1.27.
