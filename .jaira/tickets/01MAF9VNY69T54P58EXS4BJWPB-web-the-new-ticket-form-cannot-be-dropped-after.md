---
id: 01MAF9VNY69T54P58EXS4BJWPB
title: "Web: the new-ticket form cannot be dropped after a conflict on a deleted ticket"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "The new-ticket form never gets stuck: when its ticket was deleted elsewhere, the page says so, the typed text can be copied or discarded, and the next new ticket can be created without a reload."
context: |-
  In the web board the new-ticket form gets stuck, and no new ticket can be created until the page is reloaded.

  How it happens:
  - You create a ticket in the web board and type in its form.
  - The same field is changed elsewhere, so the form shows a conflict that is not settled.
  - The ticket is then deleted elsewhere (terminal board, command line, a teammate).
  - Every save now fails with 'not found', also after you clear the field.
  - Pressing n for a new ticket is refused: 'The ticket before this one is not saved yet'.

  Where: core/web/ui/src/features/create-ticket/model/draft.ts, save() reads the ticket first and fails, so left() stays false and make() refuses. The form is ui/DraftForm.svelte.

  Known: reproduced in the first review of YWGZM3 (filed in the logbook) and noted there as an edge. The reload that frees the page throws the typed text away.

  Kinan asked on 2026-12-22 to fix this before feat/web-board goes to master.
definition-of-done: "When the server answers that the form's ticket no longer exists (404), the form says that the ticket was deleted elsewhere, keeps the typed text visible and offers a Discard button"
tags:
  - web
blocked-by: []
related: []
commits: []
created-at: 2026-12-22T16:37:54Z
updated-at: 2026-12-22T17:05:01Z
updated-by: Kinan
claimed-by: DZQ75T-1303572
claimed-at: 2026-12-22T16:58:44Z
outcome-what: "The web board's new-ticket form offers a Discard button when its ticket was deleted elsewhere or is off the board (read answers filed_away: archived, rejected, logbook). A 404 counts as deleted only when the board of that repository reads and its warnings name no file of that ticket, so an unreadable file or an unknown repository shows no Discard. Page only, no Go change."
outcome-why: "The form could never be saved or left, so no further new ticket could be created without a reload that threw the typed text away."
outcome-resolves: "Items 1-7 ticked with tests: npm test 494/0, random test 400000 runs, npm run e2e 143/0 in Chromium and Firefox. Critique round 1 findings 1-3 fixed."
review-summary: |-
  1. MUST (item 5 not met): core/web/ui/src/features/create-ticket/model/draft.svelte.ts:24 takes every 404 of a known repository for a deletion. A ticket file that is still there but cannot be parsed (git conflict markers in the frontmatter, an emptied file) also reads as 404, so the form would say "deleted elsewhere" and offer Discard. Reproduced against the built server. The page can tell without a Go change: replace the GET /api/repos check by one GET /api/repos/<repo>/board. It answers 404 itself for an unknown repository, and its warnings name "<ticket id>-...md" for an unreadable file and nothing for a deleted one. Any failure of that board read, or a warning that starts with the ticket id, is passed on without status 404 (show the warning as the reason); only what is left is deleted. Add a browser case with real conflict markers: no "deleted elsewhere", no Discard, text kept, and Save saves once the file is repaired; fit the unknown-repository mock to the new request.
  2. SHOULD, same edit: core/web/ui/src/features/create-ticket/model/draft.ts:103 look() nests two then-callbacks in part() in a catch, returns null and needs d.gone!. Flat shape: one try/catch around api.read, one assignment of d.gone (filed_away: off, 404: deleted, else undefined), then throw the GONE text, or "Not saved: name (reason)", or return the ticket. part() has no other caller left: inline it and delete it.
  3. SMALL, same edit: draft.test.ts, comment "A write's 404 beside a read that answers is a ticket filed away, not deleted" is wrong since item 7: that case is a ticket still on the board. draft.ts:59 filed_away belongs on Ticket (the read), not on Held, which is also the answer of a patch.
  Let stand: Discard queued behind a running save, no Undo, the shared off-board text, 404 re-read in save (the three-turn limit of 409), the closed form reached through the toast "Back to it".
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Web: the new-ticket form cannot be dropped after a conflict on a deleted ticket

## Definition of Done

- [x] When the server answers that the form's ticket no longer exists (404), the form says that the ticket was deleted elsewhere, keeps the typed text visible and offers a Discard button
  proof: core/web/ui/src/features/create-ticket/model/draft.test.ts 'a deleted ticket: the form says so, keeps the text, and Discard frees the next one'; core/web/ui/e2e/move.e2e.ts 'a deleted new ticket: ...' (Chromium 142/0, Firefox 142/0)
- [x] Discard drops the form, and the next new ticket is created without a reload; nothing brings the deleted ticket back
  proof: core/web/ui/e2e/move.e2e.ts 'a deleted new ticket: ...' (next ticket created without reload, no Undo, deleted card gone); core/web/ui/src/features/create-ticket/model/draft.test.ts 'a deleted ticket: ...' asserts s.removed is empty
- [x] Any other failure (no connection, 409, 500) behaves as before: no Discard button, the typed text stays and a retry saves it
  proof: core/web/ui/src/features/create-ticket/model/draft.test.ts 'a read|write failing with <status>: no Discard, the text stays, a retry saves it'; core/web/ui/e2e/move.e2e.ts 'a 500, a lost connection or an unknown repository: ...' (Chromium 143/0, Firefox 143/0)
- [x] Unit tests cover the 404, the Discard and the other failures; a browser test plays the whole case (conflict, deletion elsewhere, Discard, new ticket) in Chromium and Firefox
  proof: npm test 494/0; DRAFT_RUNS=400000 random test pass; npm run e2e Chromium 143/0 and Firefox 143/0; core/web/ui/e2e/move.e2e.ts 'a deleted new ticket: ...'
- [x] A 404 that does not mean the ticket was deleted never says 'deleted elsewhere', and the typed text stays: a repository the server does not know shows no Discard; a write to a ticket that was filed away elsewhere is covered by the item on tickets off the board
  proof: core/web/ui/e2e/move.e2e.ts 'a new ticket whose file cannot be read: not deleted, no Discard, saves once repaired' (conflict markers and emptied file), 'a 500, a lost connection or an unknown repository: ...'; core/web/ui/src/features/create-ticket/model/draft.test.ts 'a ticket filed away between the read and the write is off the board'
- [x] Discard drops only the draft it was pressed on, and only if the last read still said that the ticket is deleted or off the board; a save that is running ends first, and no request goes to that ticket afterwards
  proof: core/web/ui/src/features/create-ticket/model/draft.test.ts 'Discard pressed while a save is out waits for its answer', 'Discard pressed on A does not drop B', 'a ticket off the board: ...' (no api call after Discard); core/web/ui/e2e/move.e2e.ts 'a deleted new ticket: ...' (no request holds the id after Discard)
- [x] (decision teamlead 2026-12-22) When the form's ticket was filed away, archived or rejected elsewhere, the form says that the ticket is off the board, keeps the typed text and offers the same Discard button; a test covers it, and a conflict, a 500 or a lost connection still shows no Discard
  proof: core/web/ui/src/features/create-ticket/model/draft.test.ts 'a ticket off the board: the form says so without writing, Discard drops it, a restored one saves'; core/web/ui/e2e/move.e2e.ts 'a new ticket archived|filed in the logbook|rejected elsewhere: ...'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] model/draft.ts, Draft: add 'gone?: boolean' next to 'removing' (the last read said the ticket is deleted). Failing unit tests first in draft.test.ts; give rig() a switch that makes read and every write reject with status 404.
- [x] model/draft.ts, save(): judge the 404 at the api.read(d) call, inside the callback given to part(), before part() wraps the error in a plain Error without status. Read answered: d.gone = false. Read failed: d.gone = (status === 404). So the status does not have to survive the rethrow, and part() keeps its shape. Every read sets it, so a retry that fails with 500 or no connection takes Discard away again, and a restored ticket saves normally. Do not clear it at the start of save(): the button would flicker.
- [x] model/draft.ts, save(): with d.gone, throw 'Not saved: the ticket was deleted elsewhere. Copy your text if you need it, then press Discard.' instead of the 'Not saved: goal (...)' text. left() and saveDraft() already put it into s.error, so the form, the notice outside the form and the title box refusal all say it without a change there.
- [x] model/draft.ts, save(), catch of the write: a 404 from a write takes the path of the 409 (undo, count in 'refused', read again; at most 3 times). A write's 404 never sets gone; the read after it decides. Deleted between read and write: that read answers 404. Filed away: that read answers 200, and after the tries the old error stands, without Discard.
- [x] model/draft.svelte.ts, api.read: on a 404 ask GET /api/repos; when d.repo is not in the list, throw a plain Error with the same message (no status), else rethrow the 404. A failed GET /api/repos is thrown as it is, so it counts as no connection. leave() reads through the same call, so it no longer takes an unknown repository for a removed ticket either. Say in one line at Api.read in draft.ts that a 404 from it means the ticket is gone. No Go change.
- [x] model/draft.ts, drafts(): add discard(). It takes d = s.draft at the press, then queued(): if s.draft === d and d.gone, set s.draft = null and s.error = ''. It calls no api, does not go through left(), and does not push to s.removed, so Undo cannot create the ticket again. Queued, so it runs after a save or create that is out; if that save found the ticket again, gone is false and nothing is dropped. Export it from draft.svelte.ts.
- [x] ui/DraftForm.svelte: next to Save, {#if d.gone} a type=button 'Discard' whose click runs 'void discard(); onclose();' in this order, without await. onclose (App.svelte: go({ ticket: '', wide: false })) closes the panel, which else would show 'Ticket X was not found'. The App effect then calls settle(d), which is queued behind discard, finds another draft or none and sends nothing; its refresh() takes the card off the board. No await, so a panel opened meanwhile is not closed. If discard kept the draft, settle saves it as on Esc. Save stays, for the retry. Style it as a secondary button. No change in App.svelte.
- [x] Unit tests in draft.test.ts for items 1 and 2: conflict, then 404: gone, the message, typed text unchanged, also after the field is cleared; submit() of a next title is refused with that message and posts nothing; discard(), then submit() creates it, s.removed is empty, and no call reached the api after the 404. A 404 from the write followed by a read 404 is gone too.
- [x] Unit tests for items 3, 5 and 6: for no status, 409, 500 and 503, at the read and at the write: gone is not true, discard() keeps the draft and its text, and a retry after the fault saves it. The same for a write 404 with a read that answers. 404 followed by a 500 takes gone back; 404 followed by a found ticket saves. discard() pressed while a save is held: dropped when that save ends in 404, kept when it finds the ticket with a conflict; discard() pressed on A never drops B.
- [x] Browser test in e2e/move.e2e.ts for items 1, 2 and 4: create with the lane's +, type a goal, 'jaira set <id> goal=theirs', Save shows the conflict without Discard, 'jaira delete <id> --force', Save (more than 1 s after the conflict: saveDraft ignores an earlier press) says deleted elsewhere, the goal text is still there, a second new ticket is refused in its title box, Discard closes the panel, Enter in the same title box creates the second ticket without a reload. Then the deleted id is not on the board, no Undo is offered, and no request to it was sent after Discard.
- [x] Browser test for items 3 and 5, which only the page adapter can show: page.route answers the ticket's GET with 500, then with 404 while GET /api/repos lists no such repository: text kept, no Discard; unroute, Save saves it. A filed-away ticket ('jaira archive'): no Discard; after 'jaira restore' Save saves it.
- [x] core/release/notes/4BJWPB.md with one '- ' line; npm run build in core/web/ui and commit dist with the source. Run npm test, the random test with DRAFT_RUNS=400000, and npm run e2e with JAIRA_BIN built after the new dist, in Chromium and with JAIRA_E2E_BROWSER=firefox (CI runs Chromium only).

## Progress
- **2026-12-22 16:38 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50. Settled by the teamlead: a Discard button, shown only after the server said 404 for the form's ticket; a 404 never drops the typed text by itself. No change in internal/tui, none in Go code unless the page cannot tell a 404 from other failures without it.
- **2026-12-22 16:41 · Kinan** — Checked against a running 'jaira web' (67d65bde), what answers 404: a deleted ticket: read and every write 404. A ticket filed away elsewhere: read 200, every write 404 (reads look in the archive and logbook, writes do not). A repository the server does not know: read 404, 'no repository ...'. A missing definition-of-done line: 409, not 404. So only the read's 404 decides, and an unknown repository is told apart by GET /api/repos, not by the English error text. No Go change needed.
Rejected: carrying the status on the errors save() and part() throw; left() and saveDraft() would both have to judge it, and could not tell a write's 404 from a read's. Rejected: awaiting discard before closing the panel; it could close a ticket opened meanwhile.
Left out on purpose, for the teamlead: a ticket filed away elsewhere while its form holds unsaved text still blocks the next new ticket until 'jaira restore'. The ticket is not deleted, so this ticket's Discard does not apply. Derived from the answers above, not played in a browser.
- **2026-12-22 16:42 · Kinan** — decision (teamlead 2026-12-22): take the filed-away case in. A ticket filed away, archived or rejected elsewhere while its form holds unsaved text is the same dead end. Same Discard button; the message says that the ticket is off the board (filed away, archived or rejected), not deleted. First play it in a browser to see which answer the page gets. Condition: the page can tell this case from the existing server answers, without a Go change, and a conflict, a 500 or a lost connection still shows no Discard. If it cannot be told apart, stop there and leave it as a note: limit, with the answer seen.
- **2026-12-22 16:43 · Kinan** — Item 7 played in Chromium on 67d65bde UI (read, write): jaira archive: GET 200 filed_away=.jaira/archive/<id>-...md, PATCH 404 'ticket: not found'. jaira logbook: GET 200 filed_away=.jaira/logbook/<who-date>/..., PATCH 404. jaira reject: GET 200 filed_away=.jaira/archive/..., rejected.kind=wontfix, PATCH 404. A ticket on the board answers filed_away=''. So the page can tell, no Go change. Deviation from plan: gone is 'deleted'|'off' instead of boolean, set by the read alone (404 = deleted, filed_away set = off), and nothing is written to an off-board ticket; the plan's 'filed away shows no Discard' is replaced by item 7.
- **2026-12-22 16:55 · Kinan** — Deviations from the plan: (1) plan item 5 compared repo ids by 'id'; /api/repos entries carry 'key' (core/web/hub.go RepoInfo). With 'id' every deleted ticket counted as unknown repository; only the browser test caught it, api.read in draft.svelte.ts has no unit test. (2) Draft.gone is 'deleted'|'off', and look() in draft.ts is the one place that sets it, from the read. (3) Item 7 browser tests replace the plan's 'filed away shows no Discard'. A filed-away ticket is no longer written to at all.
- **2026-12-22 16:57 · Kinan** — critique round 1: 1. MUST (item 5 not met): core/web/ui/src/features/create-ticket/model/draft.svelte.ts:24 takes every 404 of a known repository for a deletion. A ticket file that is still there but cannot be parsed (git conflict markers in the frontmatter, an emptied file) also reads as 404, so the form would say "deleted elsewhere" and offer Discard. Reproduced against the built server. The page can tell without a Go change: replace the GET /api/repos check by one GET /api/repos/<repo>/board. It answers 404 itself for an unknown repository, and its warnings name "<ticket id>-...md" for an unreadable file and nothing for a deleted one. Any failure of that board read, or a warning that starts with the ticket id, is passed on without status 404 (show the warning as the reason); only what is left is deleted. Add a browser case with real conflict markers: no "deleted elsewhere", no Discard, text kept, and Save saves once the file is repaired; fit the unknown-repository mock to the new request.
2. SHOULD, same edit: core/web/ui/src/features/create-ticket/model/draft.ts:103 look() nests two then-callbacks in part() in a catch, returns null and needs d.gone!. Flat shape: one try/catch around api.read, one assignment of d.gone (filed_away: off, 404: deleted, else undefined), then throw the GONE text, or "Not saved: name (reason)", or return the ticket. part() has no other caller left: inline it and delete it.
3. SMALL, same edit: draft.test.ts, comment "A write's 404 beside a read that answers is a ticket filed away, not deleted" is wrong since item 7: that case is a ticket still on the board. draft.ts:59 filed_away belongs on Ticket (the read), not on Held, which is also the answer of a patch.
Let stand: Discard queued behind a running save, no Undo, the shared off-board text, 404 re-read in save (the three-turn limit of 409), the closed form reached through the toast "Back to it".
