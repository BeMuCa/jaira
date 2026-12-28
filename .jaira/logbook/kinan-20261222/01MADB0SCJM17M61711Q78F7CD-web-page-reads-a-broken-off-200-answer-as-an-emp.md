---
id: 01MADB0SCJM17M61711Q78F7CD
title: Web page reads a broken-off 200 answer as an empty object and crashes
status: done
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
commits:
  - 35de0929a0abefe0d2a1018bc73da54a16aa223c
  - 05ec28ff756b55c8a3344822f522cc39b1e52e1b
  - 66e8ed2b7a4e3c60681a0e69693924bdf1691f88
  - 6e724f62cbf27f9b661de7110d133ace04adf31a
  - c0cb7f9bde4e174376bc94d9745198a9ea47be12
  - 1e2514dd3f323d04f9ab86ecd904758dd6ac53ed
  - aabac02c582c0d9dc869291c4328d14103935f73
created-at: 2026-12-21T22:19:41Z
updated-at: 2026-12-22T07:21:51Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-2398951
claimed-at: 2026-12-22T00:01:42Z
outcome-what: "request() rejects a 2xx answer whose body is not readable JSON; error answers without JSON still report their status. Tests in shared/api/http.test.ts and shared/lib/live.test.ts, dist rebuilt, release note."
outcome-why: "A broken-off 200 reached the page as {} and crashed the board and ticket panel."
outcome-resolves: "DoD 1: http.test.ts. DoD 2: the live store keeps the board and sets boardError, which the board page shows as the stale mark (live.test.ts). DoD 3: 9 Firefox e2e runs in a row passed (runs 2-10; run 1 timed out on page.goto under load). Checked: error paths and unusual input (empty, cut, non-JSON); no concurrency or permission change. Edge: a broken-off answer to a write reports failure though the write landed."
review-summary: "The page has one function that talks to 'jaira web' (request() in core/web/ui/src/shared/api/http.ts). Until now it turned any answer it could not read into an empty object, also when the status said success, and the board and ticket panel crashed on the missing fields. Now a success answer that cannot be read is an error with the text 'the answer from jaira web broke off or is not JSON'; an error answer without JSON still reports its status. The loaders already keep what is on screen when a load fails, so nothing else had to change. Also in the diff: tests for five kinds of unreadable answer and for the board that stays with the stale mark, the rebuilt page, a release note line."
review-gaps: |-
  note: edge: class: a failed reread that nobody is told about. When the reread of an already open ticket breaks off, the panel keeps the ticket but shows no message (TicketPanel.svelte:371 shows the error only when no ticket is there), so the ticket part of the goal is met only on first open. Same for a 500, before this change too. Fix: show the error line above the ticket
  note: edge: class: a write that landed but is reported as failed. If the answer to an added note, checklist item or follow-up ticket breaks off, the box says failed and keeps the text; pressing again adds it twice (drafts.ts submit). New with this change, before it counted as saved. Fix: say in the message that it may have been saved, or reread before a second send
  note: limit: the Firefox e2e runs (2-10 green, run 1 timed out under load) were made in a throwaway merge with 8BKBNK, because the e2e script is not on this branch; run it once more on feat/web-board when both are in
  note: elsewhere: live.ts:229 a change between the first read and the opening of the event stream is not shown until the next change; there before this change, filed as 1KE1PC
test-verdict: "pass: go test -race ./... 41 packages ok, no FAIL; npm test 202/202; dist rebuild identical; DoD 1-3 verified (6 tests fail with the res.ok throw removed); Firefox e2e 38/38 on throwaway merge with 8bkbnk 691b2fbe (dist-only conflicts); cut 2xx answers in Firefox and Chromium: no page error, board and panel stay, board shows stale mark, writes show 'Not saved'; panel refetch failure stays silent (note, older than change); change writes nothing, so no two-writer case"
hunt-verdict: "pass: bughunt done at 66e8ed2b, 1 change (retry after broken-off write answer duplicates a note; not a blocker, note for the person), 1 pre-existing filed as 1KE1PC"
review-verdict: "accept: all three definition-of-done items hold, no blocker; two edges for the person"
review-round: 1
review-verdict-gaps: |-
  note: edge: class: a failed reread that nobody is told about. When the reread of an already open ticket breaks off, the panel keeps the ticket but shows no message (TicketPanel.svelte:371 shows the error only when no ticket is there), so the ticket part of the goal is met only on first open. Same for a 500, before this change too. Fix: show the error line above the ticket
  note: edge: class: a write that landed but is reported as failed. If the answer to an added note, checklist item or follow-up ticket breaks off, the box says failed and keeps the text; pressing again adds it twice (drafts.ts submit). New with this change, before it counted as saved. Fix: say in the message that it may have been saved, or reread before a second send
  note: limit: the Firefox e2e runs (2-10 green, run 1 timed out under load) were made in a throwaway merge with 8BKBNK, because the e2e script is not on this branch; run it once more on feat/web-board when both are in
  note: elsewhere: live.ts:229 a change between the first read and the opening of the event stream is not shown until the next change; there before this change, filed as 1KE1PC
review-check: "Works on this branch and on the umbrella branch feat/web-board. Use Chrome or Firefox.\n\n1. In the repository, build jaira: docker run --rm -u $(id -u):$(id -g) -e HOME=/tmp -e CGO_ENABLED=0 -e GOFLAGS=-buildvcs=false -v \"$PWD\":/src -v /tmp:/out -w /src golang:1.27 go build -o /out/jaira-web-test ./cmd/jaira\n   You see no error, and the file /tmp/jaira-web-test exists.\n2. Make a throwaway board: mkdir /tmp/board-78 && cd /tmp/board-78 && git init && /tmp/jaira-web-test init && /tmp/jaira-web-test create \"First ticket\" --goal g --context c --dod d\n3. Start the page: /tmp/jaira-web-test web --port 4999\n   The browser opens the board with \"First ticket\" on it.\n4. Press F12, open the Console, and paste this line (Firefox first asks you to type \"allow pasting\"). It makes every board answer break off:\n   window.realFetch = window.fetch; window.fetch = async (u, o) => String(u).includes('/board?') ? new Response('{\"lanes\":[') : realFetch(u, o)\n5. In a second terminal: cd /tmp/board-78 && /tmp/jaira-web-test create \"Second ticket\" --goal g --context c --dod d\n   Within about two seconds the page shows a red line: \"Showing the last board that loaded. Updates are paused: the answer from jaira web broke off or is not JSON\". \"First ticket\" is still there. The console shows no red \"undefined\" error.\n6. Paste in the Console: window.fetch = realFetch\n7. In the second terminal: /tmp/jaira-web-test create \"Third ticket\" --goal g --context c --dod d\n   The red line goes away, and all three tickets are on the board.\n8. Paste in the Console: window.fetch = async (u, o) => String(u).includes('/tickets/') ? new Response('{\"id\":') : realFetch(u, o)\n9. Click \"First ticket\".\n   The panel says \"The ticket could not be opened.\" and below it \"the answer from jaira web broke off or is not JSON\". The board stays.\n10. Clean up: press Ctrl-C in the first terminal, then: rm -rf /tmp/board-78 /tmp/jaira-web-test"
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
- **2026-12-22 00:08 · Kinan** — merged origin/feat/web-board a09dd15c before testing, so testing and review judge the merged code. Conflicts in dist only, rebuilt from source; npm test 202/202. go test -race runs before the push.
- **2026-12-22 00:10 · Kinan** — bughunt: change: core/web/ui/src/shared/api/http.ts:20 - class: a write that landed but whose 2xx answer breaks off is now reported as failed, and the retry repeats a write that only adds; every POST through drafts.submit (features/edit-ticket/model/drafts.ts:298): note, new checklist items, follow-up ticket (ui/Actions.svelte:61); example: note "hello" is written, the box says "failed" and keeps the text, a second press writes it again; before this change the same answer counted as success, one note. Not marked a blocker: it needs a broken answer plus a second press, loses nothing, and a connection that dies before the headers already did the same; the message does not say the write may have landed. ran: real request() + createDrafts against a local server that cuts the first answer - new http.ts stores [hello, hello], old http.ts stores [hello]
- **2026-12-22 00:10 · Kinan** — bughunt: pre-existing: core/web/ui/src/shared/lib/live.ts:229 - class: a change between the first read and the event stream opening is never shown; start() reads and connects at the same time, onopen rereads only after a drop, and the server replays nothing to a new subscriber (core/web/events.go subscribe); example: the board is read, a ticket moves, then the stream opens - the page keeps the old lane until the next event; blame: b4f9e80b1 (before the ticket); ran: createLive with a stream opened 20 ms after the first answers - 0 reads after onopen
- **2026-12-22 00:10 · Kinan** — hunt report: 2 findings, 1 change (edge, not a blocker) and 1 pre-existing, both as notes on 78F7CD | read whole: shared/api, shared/lib/live.ts with its test, the callers drafts.ts, store.svelte.ts, loader.ts, core/web/events.go; in part: the other request() callers and the answer helpers in core/web; dist checked only for the new code (it is in index-D5Q7qIvZ.js), npm test 202/202 | not checked: a real browser; dist was not rebuilt and compared. Not fully blind: the hunter ran jaira show before reading the role and saw the definition of done and one progress line
- **2026-12-22 00:10 · Kinan** — bughunt: done at 66e8ed2b - 2 findings (1 change, 1 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/78F7CD.md core/web/ui/dist/assets/index-9E6H26Mu.js core/web/ui/dist/index.html core/web/ui/src/shared/api/http.test.ts core/web/ui/src/shared/api/http.ts core/web/ui/src/shared/lib/live.test.ts
- **2026-12-22 00:18 · Kinan** — testing: note: edge: a failed REFETCH of the open ticket shows no error in the panel (old ticket stays, no crash). TicketPanel.svelte shows 'error' only when no ticket is shown (line 371), so the goal's 'shown as a failed load' holds for the board and a first panel load, not for a panel refetch. Older than this change (same for a 500). Fix if wanted: show the loader's error above the shown ticket. Seen in Firefox and Chromium through a proxy that cuts the answer.
- **2026-12-22 00:18 · Kinan** — merge 66e8ed2b: go test -race ./... passed in golang:1.27, pushed.
- **2026-12-22 00:18 · Kinan** — testing: the bughunt's pre-existing finding (live.ts:229, change between first read and stream open) is another subject, filed as 1KE1PC. Its change finding (retry after a broken-off write answer adds the note twice) reproduced in both browsers: 2 notes stored. Not a blocker: needs a cut answer plus a second press, nothing lost; for the person.
- **2026-12-22 00:20 · Kinan** — review: checked in Chromium with the real binary at 66e8ed2b: steps 2-9 of review-check behave as written, no page error. npm test 202/202, dist rebuild byte-identical, and with the res.ok check taken out 6 of the new tests fail. Go tests not rerun; no Go file changed.
- **2026-12-22 00:20 · Kinan** — review: done at 66e8ed2b
- **2026-12-22 00:21 · Kinan** — report: request() rejects a 2xx answer without readable JSON, so board and ticket stay on screen; umbrella a09dd15c merged, pushed at 66e8ed2b | signoff, context 136k of 1000k, cache warm 60 min after the last answer | open for the person, none blocking: a write that landed but whose answer broke off can be stored twice on a second press; an open ticket whose reread fails shows no error; rerun the Firefox e2e on feat/web-board once 8BKBNK is in; 1KE1PC filed
- **2026-12-22 07:21 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets"); moved to done with --force on that word.
