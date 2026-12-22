---
id: 01MADHR6PG397W8MBP531KE1PC
title: Web board misses a change that lands before the live stream opens
status: done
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
commits:
  - 116b72c40068981bb38d5252af70656f7cece34d
  - ec8db0638cf9a78097854048f26cc17f9b77fa09
  - 760c800691d7eb9a84d33bc7b0699ff7485f0a6a
  - 84beab9ca9334f38802cfe3ebeaac3bf44ea31d7
created-at: 2026-12-22T00:17:20Z
updated-at: 2026-12-22T14:23:37Z
updated-by: Kinan
claimed-by: DZQ75T-515273
claimed-at: 2026-12-22T07:57:17Z
outcome-what: "live.ts: every open of /api/events rereads repos and board, the first included (or marks dirty while paused); the 'dropped' flag is gone; header rule updated; tests, release note, dist rebuilt"
outcome-why: "A change landing between the first board read and the stream opening was never sent again, so the page stayed stale until another change"
outcome-resolves: "DoD 1: the first open rereads, covered by a node test. DoD 2: one board read when the stream opens before the repo list answer, nothing while paused until resume, reconnect rereads; all in live.test.ts. Checked: concurrency (coalesced loads queue at most one), errors (reload failures go the existing path); no new input or permissions. npm test 432/432, npm run build ok"
review-summary: "The page now reads the repository list and the board again every time its live event stream (/api/events) opens, the first time included. Before, it did so only after the stream had dropped once. The server never repeats an event it sent before the stream was open, so a change in that gap was lost until the next one. If a drag is on when the stream opens, the reread waits until the drag ends. If the stream opens before the repository list has arrived, the board is still read only once. Checked on ec8db063: npm test 449/449, a fresh build equals the committed core/web/ui/dist, and in Chromium with the stream held back 1.5 seconds a ticket moved in that gap appeared in its new lane by itself."
review-gaps: "note: limit: when the stream opens after the repository list has arrived, the board is read twice at page load; decided in the ticket's note of 07:29, reading only after the open would leave the page on Loading when a proxy holds the stream back"
test-verdict: "pass: gates at ec8db063: go vet and go test -race -count=1 ./... RC=0, npm test 449/449, build ok with dist unchanged, e2e Chromium 55/55 and Firefox 55/55; DoD 1-2 verified in live.test.ts; scratch page in Chromium and Firefox: with /api/events held a late ticket is absent, appears once the stream opens; a plain load reads the board 1-2 times (2 when the stream opens after the list answer); change writes nothing, so no two-writer run"
hunt-verdict: "pass: bughunt done at ec8db063, 0 change, 0 pre-existing"
review-verdict: "accept: both definition-of-done items hold in the code, the new tests fail on the base code and pass here; no defect found"
review-round: 1
review-check: |-
  1. Normally the gap is a few milliseconds, so slow the page down: open the web board in Chrome, press F12, open the Network tab and set the throttling list from "No throttling" to "Slow 4G"
  2. In a terminal in the same repository type jaira tag <id of a card you can see> test but do not press Enter yet
  3. Reload the page and press Enter in the terminal the moment the cards appear
  4. Do not touch the page: within a few seconds the card shows the tag "test"
  5. Hitting the gap by hand stays luck. The exact case is covered by: cd core/web/ui && node --experimental-strip-types --test --test-name-pattern "stream opening is shown" src/shared/lib/live.test.ts - it ends with "pass 1"
review-verdict-gaps: "note: limit: when the stream opens after the repository list has arrived, the board is read twice at page load; decided in the ticket's note of 07:29, reading only after the open would leave the page on Loading when a proxy holds the stream back"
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
- **2026-12-22 07:48 · Kinan** — hunt report: 0 findings (0 change) | modules read whole: live.ts and its test, plus what each change touches; not read as a diff. Not run: unit, Go and e2e suites (asked not to); no browser. A vite build into a scratch dir matches the committed dist; minified bundles not read by eye; deleted old bundle names are listed but no longer exist. A 20000-seed fuzz of createLive (break, repair, stream drop, pause, repo switch) converged every time.
- **2026-12-22 07:48 · Kinan** — bughunt: done at ec8db063 - 0 findings in 5 files, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/1KE1PC.md core/web/ui/dist/assets/index-D7yzpAm_.js core/web/ui/dist/index.html core/web/ui/src/shared/lib/live.test.ts core/web/ui/src/shared/lib/live.ts
- **2026-12-22 07:57 · Kinan** — review: done at ec8db063
- **2026-12-22 07:58 · Kinan** — report: the page rereads list and board on every open of the event stream, the first included | signoff, context 134k of 1000k, cache warm 60 min after the last answer | nothing open; board is read twice when the stream opens after the list answer, accepted
- **2026-12-22 14:23 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
