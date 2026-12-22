---
id: 01MA7AB4MYB8N2TQ1GMJ8BKBNK
title: "Web drag and drop: move tickets between lanes, one or many"
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: "Dragging a card onto a lane moves the ticket through the same gates as the CLI, with dialogs for every case the gate needs; several selected cards move together."
context: |-
  Behaviour to mirror from the TUI (internal/tui/model.go moveTo, send-back prompt, signoff.go accept): refused moves show the gate reasons and offer force behind a confirm (TUI f then y); a drop into a human or question lane asks the question; a drop into a parking lane (blocked) asks the reason; a move out of a person's lane asks 'what is still open' and saves it as a note; signoff to done is accept.
  Kanzo reference (read screenshots/behaviour only): native HTML5 drag and drop, a drop line shows the target, Ctrl/Cmd-click selects several cards and drags them together with a count badge, board refresh is paused while dragging, a cancelled drag restores state.
  Backend: move API of the ticket 'Web move API' (POST move and bulk move).

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: A card dragged onto another lane calls the move API; the card moves at once (optimistic) and snaps back with the refusal dialog when the gate refuses; live refresh is paused during the drag and resumes after
tags:
  - web
blocked-by:
  - 01MA7AB0N5P69YHSDPQV2T196J
  - 01MA7AAN0GW40J2497GQ94ZZ46
related: []
commits: []
created-at: 2026-12-19T14:12:25Z
updated-at: 2026-12-22T00:19:57Z
updated-by: Kinan
claimed-by: DZQ75T-1638057
claimed-at: 2026-12-21T23:47:04Z
outcome-what: "Web board: drag and drop, multi-select, m lane picker and force; every move names the lane the page showed (from) and is refused when the ticket has left it, in a bulk move under any spelling of the ticket's id and never decided by order; a late refusal is still shown after a board switch; the Shift anchor follows the picks"
outcome-why: "Moving tickets in the browser needs the same gates as jaira move, and must not undo another session's move"
outcome-resolves: "DoD 1-9 are covered by core/web/ui/e2e/move.e2e.ts (38 cases) and the Go tests (TestWebBulkMoveFromIsKeyedByTicket for the lane check); DoD 10 is a person's check and is open"
review-summary: "none"
round: 6
back-from: critique
back-by: lane
back-count: 1
review-gaps: "Round 6 (05f4a3a6, db941b25, merge 691b2fbe) removed: core/web/from.go, the refusal of one JSON object with the same from key sent twice, with its test rows and its words in spec and release note; the last lane named now counts, as for every other repeated field. Left: nothing else found. Round 4 (d3cd8f60) removed: the lane check and its refusal text written twice, now move.CheckFrom, called by core/move and web_move.go; the second-board fixture written three times in the e2e test. Left: two ways to stage in core/move (the CLI needs the one before the gate), the early check in web_move.go (it answers before the note and outcome guards), two drag types, MoveDialog's own key check, overlapping drag-end listeners, doubled drop handlers in Board.svelte (YWGZM3 edits it). Earlier rounds removed: request-group type written three times, the 'first' flag of send(), dialog checks and CSS without effect, two unused exports, repeated e2e blocks. Older fault filed as 78F7CD."
test-verdict: "pass: at dcbb574c go build, go vet, go test -race core/move core/web internal/cli core/release green; npm test 166/166; dist identical; e2e 37/37 Chromium and Firefox. Scratch board: stale drag, m picker, Retry (question, reason, note), Force, bulk drag and bulk Retry leave the CLI's move and file byte for byte; no from still moves; two quick own moves land; page+CLI 30 rounds lose nothing. The four 22:28 change findings are fixed, neighbours tried. DoD 1-9 stand; DoD 10 (seen by a person) left for the person. Not run: whole go test ./..., Safari."
hunt-verdict: "fail: bughunt done at dcbb574c, 1 change (blocker, API only: one ticket under two spellings in tickets/move drops the from check), 0 pre-existing"
---

# Web drag and drop: move tickets between lanes, one or many

## Definition of Done

- [x] A card dragged onto another lane calls the move API; the card moves at once (optimistic) and snaps back with the refusal dialog when the gate refuses; live refresh is paused during the drag and resumes after
  proof: core/web/ui/e2e/move.e2e.ts: 'a drag to another lane moves the ticket on disk', 'a refused drop snaps back', 'a write during a drag shows only after it', 'a card in flight stays put' (Chromium and Firefox 23/23)
- [x] Refusal dialog lists the gate reasons; Force asks a second confirm and then moves; the result matches 'jaira show <id>' lane afterwards
  proof: core/web/ui/e2e/move.e2e.ts: 'a refused drop snaps back with the reasons; force asks again and moves' (jaira show status before and after the second confirm)
- [x] Drop into a human/question lane asks for the question; into a parking lane asks for the reason; out of a person's lane asks what is still open and stores it as a note; signoff to done works as accept
  proof: core/web/ui/e2e/move.e2e.ts: 'a drop into human/blocked asks', 'out of signoff asks what is still open and stores it as a note', 'signoff to done is accept'
- [x] Ctrl/Cmd-click multi-select with a count badge on the drag image; the result dialog lists moved and refused tickets with reasons; one refusal never blocks the rest
  proof: core/web/ui/e2e/move.e2e.ts: 'Ctrl-clicked cards move together with a count; one refusal does not block the rest'
- [x] Keyboard: m opens a lane picker (TUI m) and moves the card; drop targets work on thin strips; Esc cancels a drag
  proof: core/web/ui/e2e/move.e2e.ts: 'm opens the lane picker', 'a thin empty strip takes a drop', 'Esc cancels a drag'
- [x] A Playwright smoke test drags a card between lanes and asserts the lane on disk; go test ./... -race green; dist committed; release note line added
  proof: core/web/ui/e2e/move.e2e.ts drag test asserts lane on disk; go vet and go test ./... -race RC=0 in golang:1.27; dist rebuilt with no diff and committed with this change; core/release/notes/8BKBNK.md
- [x] edge inputs, each with a node or browser check: a drop on the own lane sends nothing; a drop of text, a file or an epic-page ticket is ignored; an unknown lane is no drop target; a card that is on-ref-only, behind-ref or filed cannot be dragged or picked; a selected card that a refresh or filter took off the board is not moved; a blank question, reason or note keeps Retry disabled; ticket text in the dialogs is drawn as text, never as markup
  proof: core/web/ui/e2e/move.e2e.ts: own lane, foreign drops, unknown lane, filed card, gone selected card, blank question/reason, markup title as text; core/web/ui/src/features/move-ticket/model/select.test.ts for on-ref-only and behind-ref
- [x] failure and concurrency: a network error or a 404/409 per ticket puts the card back and shows the message; a board answer older than the move does not make the card jump back; the live refresh always resumes, also when the dragged card or the board leaves the page mid-drag; a card whose move is in flight cannot be dragged again; trim_error and push_error of a landed move are shown
  proof: e2e 'a landed card does not jump back when the board answers late' (app/model/store.svelte.ts assigns only changed keys); 'a card in flight stays put'; 'a board switched during a retry of two groups still sends the second'
- [x] a retry sends each ticket only the fields it was asked for (a note never lands on a ticket that needed none) and keeps what was already typed when the next refusal is a different one: signoff back to in-progress with a note, then refused by a gate, then forced, still stores the note
  proof: core/web/ui/e2e/move.e2e.ts: 'a note asked first survives a later gate refusal and the force' (signoff to human); core/web/ui/src/features/move-ticket/model/moves.test.ts 'retries: each ticket gets only the fields it was ever asked for'
- [ ] seen by a person: in your own browser, drag one card and then three Ctrl-clicked cards: the drag image shows the count badge, the target lane and a thin empty strip light up, Esc puts the cards back, in dark and light theme

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] failing node tests, then features/move-ticket/model/moves.ts (pure, no Svelte): MoveInput/MoveResult/Refusal types of POST tickets/move; overlay(data, pending) puts pending cards on top of the target lane; settled(pending, data) drops an entry once the board shows the ticket at updated_at >= the answer, or no longer shows it; retries(results, asked, fields, force) groups refused tickets by the union of fields ever asked and sends each group only those; worthTelling(results, push_error)
- [x] failing node tests, then features/move-ticket/model/select.ts: toggle (Ctrl/Cmd), range within one lane (Shift), prune to the draggable cards on screen, canDrag(ticket, filed, pending), dragged(id, picked) = all picked when the card is one of them, else only it
- [x] features/move-ticket/api/move.ts: always POST /api/repos/{repo}/tickets/move, for one ticket too, because its 200 answer carries the refusal data; no change to shared/api/http.ts and no new Go endpoint
- [x] features/move-ticket/model/move.svelte.ts: state (picked, dragging, pending, dialog) and move(ids, to): overlay at once, POST, drop the overlay of refused or failed tickets, open the dialog, refresh; begin/end drag call the hold callback, end is idempotent and runs on drop, dragend and unmount; everything resets when repo or board changes
- [x] features/move-ticket/model/drag.ts and ui/Lane drop handling: own MIME type application/x-jaira-move (not the epic one), drag image with count badge built off-screen and removed after dragstart, dragover/dragleave/drop for wide lanes and thin strips, drop line at the top of the lane, unknown lane refuses
- [x] widgets/board/ui/Board.svelte, small edits only: draggable li with data-id, capture-phase Ctrl/Cmd/Shift click that picks instead of opening, picked and over classes, aria-label for a picked card; entities/ticket/ui/BoardCard.svelte gets nothing unless Firefox refuses to drag from its title button (then move the click overlay off the button)
- [x] features/move-ticket/ui/MoveDialog.svelte (native dialog, as RoadmapPage does): moved and refused tickets with every reason; one labelled field per needed name (question, reason, note = what is still open, what, why, resolves); Retry disabled while one is blank; Force (button or f) only for tickets with force_allowed, then a second confirm naming the ticket and refusal count; errors, trim_error and push_error as lines; Close leaves the refused tickets where they were
- [x] features/move-ticket/ui/LanePicker.svelte: native dialog with the lanes of the board without unknown ones, current lane preselected, arrows/j/k + Enter + Esc; it moves the picked cards, else the focused card, else the open ticket
- [x] keys.ts: one additive case m -> move in boardKey plus its test (drop it if YWGZM3 landed first with the same name); BoardPage.svelte: handle move, Esc clears the selection when no panel is open, mount both dialogs; App.svelte: pass repo, hold (pause/resume) and refresh to BoardPage, nothing else
- [x] browser test core/web/ui/e2e/move.e2e.ts, run by a new script "e2e" (node --test) with the devDependency playwright 1.65.2: it needs JAIRA_BIN, builds a git repo with jaira init and tickets in a temp HOME and JAIRA_HOME, starts jaira web --port 0 --no-open, and asserts lanes and notes with jaira show --json
- [x] e2e cases: drag to another lane, drag onto a thin strip, refused drop snaps back and lists the reasons, force after the confirm, question for human, reason for blocked, note out of signoff incl. a gate refusal after it, signoff to done, bulk with one refusal, m picker, Esc cancels a drag, a CLI write during a drag shows only after it, a drop on the own lane sends no request
- [x] run the same e2e once in Firefox (JAIRA_E2E_BROWSER=firefox) for the drag-from-a-button question and record the result in a note
- [x] ci.yaml, job web-dist: after the dist check add setup-go 1.26, git user config, go build, npx playwright install --with-deps chromium, npm run e2e with JAIRA_BIN
- [x] spec Drag and drop section and key map: the page asks only what the server names in needs, one endpoint for one or many, no result dialog when everything moved without a remark; core/release/notes/8BKBNK.md with one line per change (drag, multi-select, m, force)
- [x] npm ci && npm run build && npm test && npm run e2e; go vet and go test ./... -race -timeout 20m in docker golang:1.27; git checkout -- .jaira/lanes; commit code, dist, release note and ticket file together as feat(8BKBNK)

## Progress
- **2026-12-21 20:51 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (orca orchestration send --to ...). Dispatcher: no open person decisions; the spec sections 'Drag and drop', D6, D7, D10 and the move API row (94ZZ46) answer them. YWGZM3 owns shared/lib/keys.ts and the full key map and runs in parallel: keep changes to keys.ts, App.svelte and the board page small and additive.
- **2026-12-21 20:52 · Kinan** — Decision (teamlead 2026-12-21): 8BKBNK builds the m lane picker and the move (DoD 5). YWGZM3 only names m in shared/lib/keys.ts and in the ? overlay and builds no picker. YWGZM3 owns keys.ts; add m there additively if 8BKBNK lands first.
- **2026-12-21 20:53 · Kinan** — Plan, where the browser test lives and why.

- File: core/web/ui/e2e/move.e2e.ts. Run: JAIRA_BIN=<binary> npm run e2e in core/web/ui.
- Package: playwright 1.65.2 as devDependency, driven by node --test. Not @playwright/test: the page's tests already run on node --test, so no second runner and no config file.
- Not in go test: go test ./... would then need Node and a browser on three platforms. npm test stays browserless too (its glob is src/**).
- 1.65.2 on purpose: it wants chromium build 1255, which is in ~/.cache/ms-playwright on this host. 1.66.x wants another build and a download.
- CI: extra steps at the end of job web-dist in .github/workflows/ci.yaml. That job already has Node and npm ci, and runs after the check that dist matches the sources, so the browser sees the build that ships.
- No Go on this host: build the binary first with docker golang:1.27 and CGO_ENABLED=0, then run the test on the host.
- Playwright docs: hover the target twice before mouse.up, or dragover is not sent in every browser. Escape during a drag cancels it and sends dragend.
- **2026-12-21 20:53 · Kinan** — Plan, design choices and what they rest on.

- The page has no gate rule of its own. It sends the move and asks only for what the refusal names in needs (internal/cli/web_move.go). A ticket that already has a question is therefore not asked again.
- One endpoint for one or many: POST tickets/move. The single move answers 409, and shared/api/http.ts drops everything of an error but its text.
- The moved card is an overlay over the board data, not a change to it. It goes away when the board shows the ticket with updated_at at or after the answer. Otherwise a board answer that was under way before the move makes the card jump back.
- pause()/resume() exist already in app/model/store.svelte.ts. Trap: when a drop takes the dragged element off the page, dragend may never arrive, so the drag also ends on drop and on unmount.
- Trap in retries: a send-back out of signoff is refused first for the note, then maybe by a gate that no longer names the note. A force without the note is refused again. So the page remembers every field a ticket was asked for.
- Trap in bulk: one body serves all ids, so a note would land on tickets that needed none. Retries are sent per group of equal needs.
- When every ticket moved and nothing is to be said, no dialog opens. The board shows it.
- Not checked: whether Firefox starts a drag from the card's title button, whose click area covers the whole card. The plan has a Firefox run for it.
- Left out: dragging from the board to the epic list (spec line). They are two views, and the definition of done does not ask for it.
- 7VBM68 builds Accept in the panel; it can call move() of features/move-ticket. YWGZM3's filter hides cards, so the selection is cut to the cards on screen.
- feat/8bkbnk is at 471319bb, before MF8HD1's panel (9f6785bd). BoardPage.svelte, App.svelte and keys.ts will conflict in a few lines when merged.
- **2026-12-21 21:14 · Kinan** — Firefox (JAIRA_E2E_BROWSER=firefox, Playwright firefox-1572): 23/23, Chromium 23/23. Two Firefox-only faults found and fixed: no drag starts from a button, so BoardCard's click overlay is now its own span, not title::after; and Playwright's Firefox sends mousemove with buttons=1 right after dragstart, so the lost-dragend fallback ends a drag only on a move with no button down. CI runs Chromium only.
- **2026-12-21 21:26 · Kinan** — critique round 1, whole diff at 668097cb. Six findings; 1 is the blocker, 2 and 3 are real faults, 4 to 6 are small.

1. BLOCKER, DoD 8 is not met: a landed card can jump back to its old lane.
- Seen in Chromium with the committed dist: GET .../board delayed by 700 ms, one card dragged todo to backlog. Lanes on screen: todo, backlog, todo (about 0.6 s), backlog. With no delay it does not show.
- Cause: core/web/ui/src/app/model/store.svelte.ts:19 does Object.assign(live, s) on every state change. live is $state, so the raw s.data gets a new proxy each time even when it is the same board. The effect in pages/board/ui/BoardPage.svelte:35 ("each new board answer") therefore also runs for a repo-list answer, for connected, and for pause/resume. settled() in features/move-ticket/model/moves.ts:73 counts those as board answers (seen) and drops the overlay while the old board is still on screen.
- Fix, tried in a scratch copy, the same run then shows todo, backlog only: in store.svelte.ts keep the last state and assign only the keys whose value is not === the last one. Do not patch settled() instead. The store fix also stops the whole board being recomputed on every pause and repo answer.
- Test: add to core/web/ui/e2e/move.e2e.ts a drag with page.route('**/board?**') that fetches first and fulfils 700 ms later; sample the card's lane until the board has settled and assert it never returns to todo. The present test 'a card in flight stays put' (line 373) covers only answers that arrive before the move is answered.

2. features/move-ticket/model/move.svelte.ts:107: 'if (gen !== generation) return' sits inside the loop over the groups.
- A retry with two groups whose board is switched while the first is under way never sends the second. The person pressed Retry or Force for all of them and hears nothing. Found by reading, not run.
- Fix: post every group; when the generation changed, skip only the bookkeeping (pending, results, dialog).

3. features/move-ticket/ui/MoveDialog.svelte:68: after Retry, focus is on <body>.
- Seen in Chromium: signoff to human, note filled, Retry clicked, refused again for the question. document.activeElement is BODY and f opens no confirm.
- Cause: disabled={d.busy} on the focused button drops its focus. The confirm step at line 59 removes the focused button too.
- From the code: keyTaken() then sees body as the target and no longer blocks, so m opens a picker over the dialog and b switches the board, which drops what was typed.
- Fix: put focus back into the dialog whenever busy ends or confirming changes and the active element is no longer inside it. Extend the e2e test 'a note asked first survives...' to press f there instead of clicking Force.

4. Small. entities/ticket/ui/BoardCard.svelte:38: span.hit exists only to be clicked and repeats the title button's onclick and title.
- Simpler: one onclick on div.card, pointer-events: none on .title, no span and no .hit rule. Enter on the button still clicks and bubbles to the card. It also lets the flag tooltips (line 51) be hovered, which the overlay covers.
- Not tried in Firefox. Run the e2e with JAIRA_E2E_BROWSER=firefox; if a drag then does not start, keep the span and say so in a note.

5. Small. features/move-ticket/model/moves.ts:16: dod_unticked is declared and read nowhere. Delete the line.

6. Small. MoveDialog.svelte:79 and LanePicker.svelte:39 repeat the dialog colours, border, shadow and backdrop of pages/roadmap/ui/RoadmapPage.svelte:285. Put that part once in app/styles.css and keep only the width in each file. ReviewPage's own dialog may stay as it is.

Looked at and left alone:
- One bulk endpoint, the asked memory, one request per group of equal needs, playwright under node --test, the CI steps in web-dist (notes 20:53).
- Epic-list drop left out (note 20:53).
- Esc and the board keys while focus is inside a dialog: keyTaken covers them.
- Two drag MIME types beside features/assign-to-epic/model/drag.ts: a ticket of the epic page must not be a board drop (DoD 7).
- DoD 10 stays open for the person.
Rebuild and commit dist with the fix.
- **2026-12-21 21:28 · Kinan** — Teamlead 2026-12-21: MF8HD1 is merged into origin/feat/web-board, now 4dcf961d; origin/feat/mf8hd1 is deleted. Merge origin/feat/web-board only, at the next code commit; keep both sides, rebuild core/web/ui/dist from source, never hand-merge dist.
- **2026-12-21 21:45 · Kinan** — Round 2: all six critique findings fixed (e02c9e76). Merged origin/feat/web-board 4dcf961d: only real conflicts were BoardPage.svelte (kept both: panel owns b, m opens the picker) and dist (rebuilt). Two faults between move and panel fixed in the merge: with the panel mounted before the board, one Esc closed it AND cleared the selection (PanelSlot now preventDefaults); m now takes picked, else the OPEN ticket, else the focused card (teamlead brief), because after j/k the focus stays on the old card. e2e flakes seen and fixed in the test itself: a card still crossfading counted twice in li.picked, and m pressed before the new ticket reached its lane.
- **2026-12-21 21:49 · Kinan** — critique round 2, whole diff at 89b69ba8 plus the merge against both parents. One real fault, one wording fix.

1. m with the WIDE panel open freezes the page for the mouse.
- Seen in Chromium with the committed dist: open a ticket, press the Wide panel button, press m. No picker appears. The dialog is open and modal but 0 px wide, so the page takes no click (Close panel does nothing) and j + Enter send no move. Esc then closes the panel and the picker suddenly appears over the board.
- Cause: core/web/ui/src/app/App.svelte:244 '.main.covered { display: none; }' came with the panel (MF8HD1). LanePicker and MoveDialog are mounted inside .main, in pages/board/ui/BoardPage.svelte. showModal() under display:none makes the page inert and draws nothing. The merge brought the two together, so it is fixed here. A refusal dialog would be hidden the same way.
- Fix, tried in a scratch copy: hide the covered board without display:none.
  App.svelte: .main.covered { position: absolute; inset: 0; visibility: hidden; }
  app/styles.css, in the existing dialog.modal rule: visibility: visible;
  With it the panel keeps the full width, the picker shows and has the focus, Enter sends the move, the refusal dialog shows, and Esc closes only the dialog.
- Do not make m do nothing while the panel is wide: the release note promises m for the open ticket.
- Test: in core/web/ui/e2e/move.e2e.ts, beside 'm with the panel open moves the picked cards, else the open ticket': open a card, click 'Wide panel', press m, assert the picker is visible, choose a lane that refuses, assert the refusal dialog is visible and the panel is still wide after Esc.

2. Small, wording. core/release/notes/8BKBNK.md line 3 says 'the selected, focused or open ticket'. The code (BoardPage.svelte, pick) takes selected, then open, then focused. Write it in that order.

Rebuild and commit dist with the fix.

Round 1 findings, checked again:
- 1 store.svelte.ts: fixed at the cause. Address correction, notify and the panel refetch still get every real change. The late-answer e2e passes.
- 2 retry groups, 3 dialog focus, 4 one click handler per card, 5 unused field, 6 shared dialog frame: fixed, nothing broken by them found.

Merge, looked at and left alone:
- Esc: PanelSlot preventDefault plus the !ticket guard in BoardPage are both needed; which window listener runs first depends on whether the panel or the board mounted first.
- b belongs to the panel while a ticket is open. m takes picked, then open, then focused (note 21:45).
- After a click on the picker's heading the focus stays in the dialog and Esc closes only the picker.
- After a move with m the focus is on the page, not on the moved card. Keyboard card selection is YWGZM3's.

Run here: npm test 165/165, e2e 28/28 in Chromium. Not run: Firefox (not installed in this host's playwright cache now), go test (this ticket changes no Go code).
- **2026-12-21 22:07 · Kinan** — Critique round 2, both fixed: a wide panel hid the covered board with display:none, so m opened an undrawn modal; it now uses visibility:hidden and dialog.modal is visible. Release note word order fixed. One more fix, test only: 'picking click does not open' failed 2 of 3 full runs, because the lane order of three same-second tickets varies and Shift then took all three before Meta un-picked one. Meta now goes first, Shift second.
- **2026-12-21 22:09 · Kinan** — critique round 3, only dec50d08 against the two round 2 findings. Both are fixed, nothing new found.
- Wide panel: fixed where it was caused, core/web/ui/src/app/App.svelte:244. The covered board stays out of the layout (position: absolute) and is visibility: hidden, so it takes no focus and no click.
- styles.css:49 makes dialog.modal visible again. That covers the lane picker, the move dialog and the roadmap dialog, and changes nothing for them outside a covered board. No other rule in src sets visibility, so nothing else shows through.
- The dialog in pages/review has no class modal and stays hidden under a wide panel. Let stand: it opens only from a click on that page, which a covered page does not take.
- Release note: the order selected, open, focused matches BoardPage.svelte:55.
- The committed dist CSS carries both rules. The tests were read, not run, in this pass.
- **2026-12-21 22:22 · Kinan** — optimize, whole change 4dcf961d..dec50d08. No behaviour change; edits only in features/move-ticket and the browser test, because YWGZM3 and 7VBM68 edit the shared files.

Removed:
- moves.ts, move.svelte.ts: the request-group type was written out three times, now one Group. send() lost its 'first' flag: a dialog without results is the first send.
- LanePicker, MoveDialog: checks for an already open dialog (cannot occur), overflow: auto (the browser's own rule for modal dialogs), a test for input fields the dialog does not have.
- drag.ts, moves.ts: exports nobody imports (MOVE_MIME, Refusal).
- e2e/move.e2e.ts: the block that stalls moves (3 copies), the picker locator (3) and the picked-cards locator (7) are one helper each; an .or() on two texts of which one shows; a Tab press before an explicit focus.

Looked at and left:
- drag.ts beside features/assign-to-epic/model/drag.ts: two drag types on purpose (DoD 7).
- MoveDialog's own modifier check instead of keyTaken(): keyTaken() is true inside every dialog, so f would never work.
- endDrag on the card, the window and the mouse move: overlapping safety nets for a lost dragend. Window ondrop looks redundant.
- Board.svelte: the three drop handlers stand on the thin and the full lane; one spread would save two lines. Left, YWGZM3 edits this file.

Found outside this ticket, filed as 78F7CD: shared/api/http.ts:18 returns {} for a 200 answer that breaks off. It failed the last e2e test in 1 of 4 Firefox runs, on a busy machine.
- **2026-12-21 22:28 · Kinan** — bughunt: change: blocker: core/web/ui/src/features/move-ticket/model/move.svelte.ts:99 - class: lost update, a move is sent without the lane or version the page showed, so it lands on whatever lane the ticket has by then; refresh is held during a drag (move.svelte.ts:57), so the page cannot notice. The lane picker (BoardPage.svelte:99) and Retry (move.svelte.ts:81) use the same send; POST tickets/move has no field for it, while PATCH has version. example: a card is dragged from todo, another session claims it and moves it to in-progress, the drop on backlog moves it in-progress to backlog with no dialog and the other session's move is undone; ran: scratch Playwright test against a build of d7bebbf7 (hold card, jaira claim + jaira move --to in-progress, mouse up): jaira show says backlog, 0 dialogs. Picker: read only. Retry: ran, it also acts from the new lane, there the gate of in-progress happened to refuse
- **2026-12-21 22:28 · Kinan** — bughunt: change: core/web/ui/src/features/move-ticket/model/move.svelte.ts:109 - class: the answer of a move is dropped when the board or repo on screen changed meanwhile, so a refusal, error, trim_error or push_error is never shown anywhere; example: drop a todo card on human, switch to board two before the answer, the refusal 'needs the question' appears neither on two nor after going back, and the ticket is still in todo; ran: scratch Playwright test with the move request stalled and a real second board: 0 dialogs, ticket not moved. The comment at :107 shows the drop is deliberate, the lost refusal is its consequence
- **2026-12-21 22:28 · Kinan** — bughunt: change: core/web/ui/src/widgets/board/ui/Board.svelte:37 - class: the anchor of a Shift range is not the last picked card when the picks came by Shift or were cleared: Shift-click never sets it, and Esc (BoardPage.svelte:63) and the prune (BoardPage.svelte:44) leave it standing; example 1: Shift-click card 1, Shift-click card 4 picks 2 cards, not 4; example 2: Ctrl-click card 1, Esc (0 picked), Shift-click card 4 picks all 4, and a drag then moves all 4; ran: scratch Playwright test, counts 2 and 4 (prune: read)
- **2026-12-21 22:28 · Kinan** — bughunt: change: core/web/ui/e2e/move.e2e.ts:244 - class: a test that passes without the situation it names; example: 'a board switched during a retry of two groups' copies the lanes to .jaira/boards/two, but a board's lanes live in .jaira/boards/two/lanes, so the server answers 404 'no such board two', the page falls back to the default board and no switch to another board is ever tested; ran: GET /api/repos/<key>/board?board=two with that fixture gives 404, with two/lanes it gives 200; the test is green with both, so the code itself holds
- **2026-12-21 22:28 · Kinan** — bughunt: pre-existing: core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte:91 - class: the answer of a write is applied without checking that its repo is still the one shown, and reading++ at :90 also discards the new repo's own read; activatePlus at :111 has the same gap (read); example: press Next colour in repo one, switch to repo two before the answer, and repo two's roadmap page shows the milestones of repo one until the next live change; blame: 1a38b1dd (before the ticket); ran: scratch Playwright test with two repos and a stalled POST .../colour: the address says repo2, the page shows only-in-one
- **2026-12-21 22:28 · Kinan** — hunt report: 5 findings, 4 of them change (1 blocker), 1 pre-existing, all notes on 8BKBNK | read whole: features/move-ticket, widgets/board Board, pages/board, BoardCard, RoadmapPage, App.svelte, store.svelte.ts, keys.ts, styles.css, e2e and unit tests, ci.yaml, package.json, release note; none as a diff; beside them lib/live.ts, PanelSlot, core/web/write.go and internal/cli/web_move.go for the call paths; dist rebuilt and identical to the committed one, npm test 165/165 | not checked: Firefox and Safari (only Chromium ran), package-lock.json and the design spec line by line, the full committed e2e suite was not run as a whole; not confirmed: whether retyping an outcome after a refused retry from a lane that does not produce it ends in an error without a Retry button (guardOutcome, flow.go:921)
- **2026-12-21 22:28 · Kinan** — bughunt: done at d7bebbf7 - 5 findings (4 change, 1 pre-existing) in 9 modules, first hunt; concurrency, error paths, input, permissions checked; files: .github/workflows/ci.yaml core/release/notes/8BKBNK.md core/web/ui/dist/assets/index-BKZjYnQq.js core/web/ui/dist/assets/index-C4ux01ga.js core/web/ui/dist/assets/index-CEmrA6Nm.css core/web/ui/dist/assets/index-CRID5Xso.css core/web/ui/dist/assets/index-CcAQD1AF.js core/web/ui/dist/assets/index-D6mJtlXL.css core/web/ui/dist/assets/index-DXXAN6Lm.js core/web/ui/dist/assets/index-DYQeA1aQ.css core/web/ui/dist/assets/index-Da5xPtft.css core/web/ui/dist/assets/index-ykNBru_z.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/package-lock.json core/web/ui/package.json core/web/ui/src/app/App.svelte core/web/ui/src/app/model/store.svelte.ts core/web/ui/src/app/styles.css core/web/ui/src/entities/ticket/ui/BoardCard.svelte core/web/ui/src/features/move-ticket/api/move.ts core/web/ui/src/features/move-ticket/index.ts core/web/ui/src/features/move-ticket/model/drag.ts core/web/ui/src/features/move-ticket/model/move.svelte.ts core/web/ui/src/features/move-ticket/model/moves.test.ts core/web/ui/src/features/move-ticket/model/moves.ts core/web/ui/src/features/move-ticket/model/select.test.ts core/web/ui/src/features/move-ticket/model/select.ts core/web/ui/src/features/move-ticket/ui/LanePicker.svelte core/web/ui/src/features/move-ticket/ui/MoveDialog.svelte core/web/ui/src/pages/board/ui/BoardPage.svelte core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/shared/lib/keys.test.ts core/web/ui/src/shared/lib/keys.ts core/web/ui/src/widgets/board/ui/Board.svelte docs/superpowers/specs/2026-12-19-web-board-design.md
- **2026-12-21 22:38 · Kinan** — testing: class: a move acts on whatever lane the ticket has now, not the one the page showed (hunter's blocker, move.svelte.ts:99; reproduced here: card held in todo, 'jaira move --to in-progress' by the CLI, drop on backlog -> disk backlog, 0 dialogs); fix: at the cause, POST tickets/move carries the lane each ticket was shown in and the server refuses inside its write when the ticket is elsewhere; drag, m picker, Retry and Force all send it; test each. The other three 'bughunt: change:' notes ride along this round (dropped answer after a board switch, Shift anchor, vacuous two-board test: fixture needs .jaira/boards/two/lanes).
- **2026-12-21 22:38 · Kinan** — testing: note: edge: e2e 'a card in flight stays put' failed once in Chromium (move.e2e.ts:516: a CLI move made while the page's move was stalled did not show within 8 s). 1 failure in 11 full Chromium runs, 0 in 25 runs of that test alone, 0 in 3 full Firefox runs; 8 of the 11 had diagnostics and all passed. Cause unknown: missed live refresh or slow test. Not the 78F7CD signature (that is a page error). If it recurs, log /api responses at that line.
- **2026-12-21 22:38 · Kinan** — testing: bughunt pre-existing finding (RoadmapPage late write answer) is another subject, filed as 7JB5TH.
- **2026-12-21 22:51 · Kinan** — in-progress, testing send-back: all four fixed, each test seen failing first (e2e 6 of 7 new cases red on d7bebbf7's page + the new server field ignored by it; Shift case rerun red after its fixture was repaired; Go red with the field plumbed and no check). Stale lane: POST tickets/move takes from {id: lane}, tickets/{id}/move takes from; checked in core/move inside Store.Mutate (the ticket's lock file, so CLI sessions count). Force does not override it: force overrides gates, not another session's move. With from set, staged question/reason/outcome are written in that locked write, not before it. Seen, not changed: move.Move's claim-on-pull can still overwrite a claim taken between its read and its write (a claim changes no lane). The 'card in flight stays put' flake did not recur (1 Chromium + 1 Firefox full run). Gates: go vet, go test -race ./..., npm test 166/166, dist rebuilt identical, e2e 37/37 Chromium and Firefox. origin/feat/web-board still at 4dcf961d, no merge.
- **2026-12-21 22:53 · Kinan** — critique round 4, only dec50d08..d3cd8f60 (without dist) against the testing note of 22:38 and the four bughunt change notes of 22:28. All four are answered; no finding. Read, not run.

The lane check (from):
- Right place: core/move/move.go asks inside Store.Mutate, on the file re-read under the ticket's lock file. The CLI, the terminal board and a second server take the same lock.
- A refused ticket has nothing staged: with from set, question, reason and outcome are written only by a Mutate that has checked the lane first, on the landing and on the gate-refused path.
- Staging in memory before CheckFresh is safe: Mutate asks CheckFresh again on the bytes from disk before it writes.
- The check in internal/cli/web_move.go moveOne is needed too: 'already there', the send-back note and the outcome guard answer before move.Move is reached.
- The version token of edit.Patch was the existing alternative. It would refuse a move after any note or tick by another session, so the lane is the better thing to compare.
- The page: drag start and m read the lane from the board with the overlay on it, so right after an own move they name the new lane, which is where the server has it. Retry and Force repeat the first one, which a refusal leaves true.

Let stand, no defect against the definition of done:
- The refusal text of the lane check is written out twice (move.go here(), web_move.go moveOne). One exported helper in core/move would do; optimize may take it.
- core/move has two ways to stage, before the gate without from and inside the write with it. The CLI relies on the first.
- m pressed on a todo card, another session moves it, todo chosen in the picker: nothing is sent and nothing is said. The board shows the new lane and no move is undone.
- POST tickets/move with the same ticket under two spellings in ids and from keyed by the second only: the first is moved unchecked. The page always sends full ids once.
- After switching to another board and back before the answer, the dialog still says to go back there and offers no retry.
- **2026-12-21 22:59 · Kinan** — optimize, only d7bebbf7..d3cd8f60: two folds, no behaviour change. move.CheckFrom replaces the lane check written in core/move/move.go and internal/cli/web_move.go; boardTwo() replaces three copies of the second-board fixture in e2e/move.e2e.ts. Nothing dead found. Gates: go vet, go test -race ./..., npm test 166/166, dist rebuilt identical, e2e 37/37 in Chromium and Firefox.
- **2026-12-21 23:03 · Kinan** — bughunt: change: blocker: internal/cli/web_move.go:211 (guard that misses it: core/web/write.go:413) - class: POST tickets/move looks the from lane up by the spelling of the id that is processed first, while duplicates are merged by ticket; so when ids names one ticket in two spellings and from is keyed by the later one, the lane check is dropped without a word. Example: the ticket is in in-progress, {"ids":["<handle>","<full id>"],"to":"backlog","from":{"<full id>":"todo"}} answers moved=true and the ticket is in backlog, so the move of the other session is undone; the same request with only the full id is refused 409. Blocker because a move that had to be refused is written; reach: API clients only, the page always sends full ids once. blame: d3cd8f60; ran: scratch test over the web handler, go test ./internal/cli -run TestHuntDupKey (fails for the two spellings, holds for one)
- **2026-12-21 23:03 · Kinan** — hunt report: 1 finding, 1 of them change (blocker), noted on 8BKBNK | read whole, new since the last round: core/move/move.go, core/web/write.go, internal/cli/web_move.go, internal/cli/web_write.go and the move tests; read as a diff since d7bebbf7: web UI move-ticket feature, board page, board widget, e2e test, release note, design spec; the built dist was not read, only checked to carry the new stale-dialog text | not checked: the browser e2e was not run (no browser run in this hunt), so the UI side rests on reading and 166 passing unit tests; core/move, core/web and the TestWeb tests of internal/cli pass at this commit; the first command of this hunt printed the start of the ticket's definition of done, so the hunter was not fully blind to its story
- **2026-12-21 23:03 · Kinan** — bughunt: done at dcbb574c - 1 finding (1 change, 0 pre-existing) in 7 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: .github/workflows/ci.yaml core/move/from_test.go core/move/move.go core/release/notes/8BKBNK.md core/web/ui/dist/assets/index-BKZjYnQq.js core/web/ui/dist/assets/index-C4ux01ga.js core/web/ui/dist/assets/index-CEmrA6Nm.css core/web/ui/dist/assets/index-CRID5Xso.css core/web/ui/dist/assets/index-CcAQD1AF.js core/web/ui/dist/assets/index-D6mJtlXL.css core/web/ui/dist/assets/index-DXXAN6Lm.js core/web/ui/dist/assets/index-DYQeA1aQ.css core/web/ui/dist/assets/index-Da5xPtft.css core/web/ui/dist/assets/index-FE5nSVa0.js core/web/ui/dist/assets/index-ykNBru_z.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/package-lock.json core/web/ui/package.json core/web/ui/src/app/App.svelte core/web/ui/src/app/model/store.svelte.ts core/web/ui/src/app/styles.css core/web/ui/src/entities/ticket/ui/BoardCard.svelte core/web/ui/src/features/move-ticket/api/move.ts core/web/ui/src/features/move-ticket/index.ts core/web/ui/src/features/move-ticket/model/drag.ts core/web/ui/src/features/move-ticket/model/move.svelte.ts core/web/ui/src/features/move-ticket/model/moves.test.ts core/web/ui/src/features/move-ticket/model/moves.ts core/web/ui/src/features/move-ticket/model/select.test.ts core/web/ui/src/features/move-ticket/model/select.ts core/web/ui/src/features/move-ticket/ui/LanePicker.svelte core/web/ui/src/features/move-ticket/ui/MoveDialog.svelte core/web/ui/src/pages/board/ui/BoardPage.svelte core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/shared/lib/keys.test.ts core/web/ui/src/shared/lib/keys.ts core/web/ui/src/widgets/board/ui/Board.svelte core/web/write.go docs/superpowers/specs/2026-12-19-web-board-design.md internal/cli/web_move.go internal/cli/web_move_from_test.go internal/cli/web_move_test.go internal/cli/web_write.go
- **2026-12-21 23:04 · Kinan** — Teamlead 2026-12-22, for the umbrella merge: 7VBM68's 9577180c changes core/web/write.go. Writer methods CreateTicket, PatchTicket and SetItem also return a Written value, writesWith builds the answer before pushNow, and moveMany reads its tickets before the push. The move request type is untouched. Keep this ticket's from-lane check inside the locked write; whoever merges second resolves keeping both.
- **2026-12-21 23:09 · Kinan** — testing: class: the from check is keyed by the spelling of the id, not by the ticket (hunter's blocker of 23:03, reproduced against a built server); example: besides the hunter's case, from naming BOTH spellings with different lanes also moves, the first spelling wins and the stale claim is ignored; fix: resolve from keys to ticket ids before the dedupe, refuse entries for one ticket that disagree, test: both id orders, either spelling keyed, both keyed. Flakes 'card in flight stays put' and 78F7CD did not recur (1 full run per browser).
- **2026-12-21 23:21 · Kinan** — Rule from Kinan, via teamlead 2026-12-22: every follow-up ticket created from this ticket, by the dispatcher or any worker, gets --assignee Kinan.
- **2026-12-21 23:25 · Kinan** — in-progress, testing round 2: bulk from is now keyed by ticket (internal/cli/web_move.go byTicket): ids and from keys resolve alike before the dedupe. Two lanes for one ticket: that ticket refused (400), others move. A key naming no ticket of ids: whole request 400. One key sent twice with two lanes: 400 (core/web/from.go; a plain Go map keeps the last one silently). Single move: one from string and one path id, no lookup, so not affected; a repeated 'from' field in its JSON takes the last one like every other field in every request, left as is. Gates: go vet, go test -race ./... (41 ok), npm test 166/166, dist rebuilt identical, e2e Chromium 36/37 then 37/37 ('card in flight stays put' failed once at move.e2e.ts:525, the 22:38 flake), Firefox 4 runs of this code: 1 green, 3 red only on 78F7CD (t.data.lanes is undefined); a build of dcbb574c failed the same way in 1 of 2. origin/feat/web-board still 4dcf961d, no merge.
- **2026-12-21 23:47 · Kinan** — critique round 5, only d3cd8f60..05f4a3a6 (without dist) against the testing note of 23:09 and the bughunt note of 23:03, plus the failing browser test. One finding, in the test. The bulk from fix is right.

1. core/web/ui/e2e/move.e2e.ts:520, 'a card in flight stays put': the test sometimes drags the wrong card. The page misses no refresh.
- The notes of 22:38 and 23:25 name the wrong line. Line 525 (516 at d7bebbf7) is the first inLane(id, 'backlog'), right after the drag. The CLI move comes later, at line 528, and is never reached.
- What happens: the test creates 'slow', then 'noise', and drags 'slow' without waiting for 'noise' to be on the board. When the 'noise' card arrives between the hover and the mouse down in hold(), it lands on top of the lane and pushes 'slow' down. The mouse then grabs 'noise'.
- Proof, a scratch copy of the test with logging, Chromium, busy host: 6 of 40 runs failed. All 4 failures looked at sent the id of 'noise', and the page showed 'noise' in backlog and 'slow' still in todo.
- Whom it hurts: CI runs this test, so a pull request goes red at random.
- Fix: add one line before 'const release = await stall();' (line 523):
    await inLane(other, 'todo');
  The two tests at lines 466 and 479 already wait like this. With the line: 0 of 40 runs failed, side by side with the runs above.
- Test only. No change to the page, dist or the release note. Do not raise the timeout and do not add a retry.
- The other tests that create several tickets and then drag were read: they wait for every card, or drag a card of a picked group. No change needed there.

The refresh path, read end to end for this: watcher plus a 2 s rescan that compares a fingerprint, the header cache, the event stream, pause and resume, the overlay. No way found for a CLI move to stay unseen.

Bulk from, looked at and left alone:
- The class is closed at its cause. byTicket (internal/cli/web_move.go) resolves ids and from keys the same way before the first move, under the write lock. Two lanes for one ticket refuse that ticket, a key that names none of ids refuses the request. CheckFrom inside the write is unchanged.
- Without from nothing changes: same dedupe, same order, same gates. One detail: an error found before the ticket is loaded now names the full id, not the spelling sent. The page always sends full ids.
- core/web/from.go (39 lines) only guards one JSON object that carries the same key twice with two lanes. No client library writes that, and the same slip in the single move is let through. It is right and it refuses rather than moves, so it is no reason for a send-back; I would not have written it. optimize may drop it, with its three test rows and the words about it in the spec and the release note, or keep it. Not a decision for a person.
- The Go tests were read, not run.
- **2026-12-21 23:49 · Kinan** — Teamlead 2026-12-22: origin/feat/web-board is now a09dd15c with 7VBM68 merged (inline edit in the panel, write.go version/409 handling, loader.ts). Merge that head or a newer one before signoff, keep both sides, rebuild dist from source, rerun go test -race ./... and npm test, push, send the sha. No acceptance page: Kinan tests the whole umbrella branch at the end, DoD 10 included. The teamlead merges feat/8bkbnk into feat/web-board and deletes it; the dispatcher stops at signoff.
- **2026-12-22 00:05 · Kinan** — in-progress, after critique round 5: db941b25 makes 'a card in flight stays put' wait for 'noise' before the drag (60 runs green: 40 before the merge, 20 after). Merged origin/feat/web-board a09dd15c (7VBM68). Conflicts: core/web/write.go moveMany keeps MoveMany(ids, in, from) with its error answer and reads the moved tickets before the push; spec keeps this ticket's two move rows and 7VBM68's create and dod rows; dist rebuilt from source. The panel+move case had no browser test, added one to move.e2e.ts: m and Esc in a panel field, and a drag of the open ticket while its Goal is being typed against a newer value on disk (conflict shown, nothing overwritten). Gates: go vet, go test -race ./..., npm test 202/202, fresh dist no difference, e2e Chromium 38/38 twice. Firefox not run. DoD 10 stays for Kinan.
- **2026-12-22 00:08 · Kinan** — critique round 6, only db941b25 and the merge 691b2fbe against both parents. No finding.
- Nothing lost: every line either side changed since 4dcf961d is in the merge, dist aside. Beyond the two sides the merge adds only the new browser test. Checked by comparing the diffs of both sides, not only the conflicts.
- core/web/write.go moveMany: right. The from check and its error answer stay, tickets are read before the push as in 7VBM68, and a request refused as a whole pushes nothing, as before.
- Spec: this ticket's two move rows and 7VBM68's create and dod rows are all there.
- Merged without a conflict and read together: App.svelte, web_write.go, keys, Esc, the panel's drafts and the move overlay. They fit. A save that a move overtakes gets a 409, reads again and writes only its own field.
- db941b25 is the fix round 5 asked for.
- Run on a build of 691b2fbe: the new panel test, 'a card in flight stays put' and the page error check, 3 times each in Chromium and in Firefox, all green. The rest of the suite, the Go tests and the dist rebuild were not rerun.
- One fault in 7VBM68's code, not a reason to send this back: Accept in the panel sends no from, so a ticket another session sent back to in-progress goes to done. Reproduced. Filed as Z5WFVA.
- For optimize: core/web/from.go, see the round 5 note, is still its call.
- **2026-12-22 00:19 · Kinan** — optimize, only dcbb574c..691b2fbe (05f4a3a6, db941b25, this ticket's part of the merge): core/web/from.go dropped, nothing else found.
- What it did: refuse one JSON object in tickets/move that carries the same from key twice with two lanes.
- Why dropped: 39 lines for a request no JSON client library writes. The client contradicts itself there, no other session's move is hidden by a normal client. Every other field of the API, the single move's from included, takes the last of a repeated key.
- What changes: such a request now checks the last lane named, instead of a 400.
- Unchanged and still tested: two spellings of one ticket with two lanes (that ticket 400), a key that names no ticket of ids (request 400), a stale lane (409). A from of the wrong type stays 400 through decode in core/web/write.go; read, not tested.
- Its three test rows and the words in the spec and the release note went with it.
Gates: go vet, go test -race ./..., npm test 202/202, dist rebuilt with no difference, e2e 38/38 Chromium. Firefox not run.
