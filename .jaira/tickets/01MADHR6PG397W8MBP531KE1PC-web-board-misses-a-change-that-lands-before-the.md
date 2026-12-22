---
id: 01MADHR6PG397W8MBP531KE1PC
title: Web board misses a change that lands before the live stream opens
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: A change made while the web page is starting shows up without waiting for another change.
context: |-
  The web board can keep a ticket in its old lane right after the page loads.
  It stays wrong until some other change arrives.
  Where: core/web/ui/src/shared/lib/live.ts, start(): the first board read and the event stream '/api/events' start at the same time.
  onopen rereads only after a dropped stream, and core/web/events.go subscribe() replays nothing to a new subscriber.
  Found by the bug hunt of 78F7CD (finding 'bughunt: pre-existing', live.ts:229). Older than that ticket.
  Shown with createLive and a stream opened 20 ms after the first answers: 0 reads after onopen.
definition-of-done: A change that lands between the first board read and the stream opening is shown on the page; a node test in core/web/ui covers it
tags:
  - web
blocked-by: []
related: []
follows: 01MADB0SCJM17M61711Q78F7CD
commits: []
created-at: 2026-12-22T00:17:20Z
updated-at: 2026-12-22T07:43:31Z
updated-by: Kinan
claimed-by: DZQ75T-3770686
claimed-at: 2026-12-22T07:25:39Z
outcome-what: "live.ts: every open of /api/events rereads repos and board, the first included (or marks dirty while paused); the 'dropped' flag is gone; header rule updated; tests, release note, dist rebuilt"
outcome-why: "A change landing between the first board read and the stream opening was never sent again, so the page stayed stale until another change"
outcome-resolves: "DoD 1: the first open rereads, covered by a node test. DoD 2: one board read when the stream opens before the repo list answer, nothing while paused until resume, reconnect rereads; all in live.test.ts. Checked: concurrency (coalesced loads queue at most one), errors (reload failures go the existing path); no new input or permissions. npm test 432/432, npm run build ok"
review-summary: none
review-gaps: none
---

# Web board misses a change that lands before the live stream opens

## Definition of Done

- [x] A change that lands between the first board read and the stream opening is shown on the page; a node test in core/web/ui covers it
  proof: live.test.ts 'a change between the first board read and the stream opening is shown'; live.ts connect() onopen
- [x] a page whose stream opens before the repo list is answered reads the board once, not twice; an open while paused loads nothing until resume; a reconnect still rereads everything (node tests in live.test.ts)
  proof: live.test.ts 'a stream open before the repo list is answered reads the board once', 'an open while paused loads nothing until resume', 'every open rereads, the first one too, and a browser-side reconnect'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] tests first in core/web/ui/src/shared/lib/live.test.ts: turn 'the very first open does not reload; a browser-side reconnect does' into 'every open rereads'; add: a change between the first board answer and onopen is shown; onopen before the /api/repos answer gives exactly one board read; onopen while paused loads nothing, resume reloads once
- [x] live.ts connect(): onopen always calls reloadAll(), or sets dirty while paused; delete the variable 'dropped' and its line in onerror; fix the rule list in the file header (every open rereads, the first one too)
- [x] keep start() as it is: connect() first, then reloadAll() at once; do not make the first read wait for the stream
- [x] write core/release/notes/1KE1PC.md, one line starting '- '
- [x] in core/web/ui: npm test, npm run build; commit src, core/web/ui/dist, the note and the ticket file together as fix(1KE1PC); no browser test needed

## Progress
- **2026-12-22 07:25 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead); one worktree feat/1ke1pc for 1KE1PC, 7QZGSR, 8HWPKK
- **2026-12-22 07:29 · Kinan** — Decision: reread on every open of /api/events, the first included. events.go handleEvents subscribes before it flushes the first bytes, so whatever happens after onopen arrives as an event, and the reread covers whatever happened before it.
Cost of the double read: /api/repos is answered from memory. The board is read twice only when the stream opens after the first repo list answer, which is exactly the case with the gap. If the stream opens first (connect() runs first), the board read has not begun yet and happens once.
Rejected: reading only after onopen. It avoids every double read, but a proxy that holds the stream back would leave the page on Loading for ever; it would need a timer.
Paused: onopen sets dirty, resume() reloads. Reconnect: same path as before.
Tried on a scratch copy of live.ts together with the 7QZGSR and 8HWPKK changes: only the one old test named in step 1 breaks.
- **2026-12-22 07:43 · Kinan** — critique: no finding. Read live.ts together with 7QZGSR and 8HWPKK. Stands on the note of 07:29: the double read at start is accepted, reading only after onopen was rejected.
