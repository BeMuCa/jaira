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
updated-at: 2026-12-21T22:22:31Z
updated-by: Kinan
claimed-by: DZQ75T-1703502
claimed-at: 2026-12-21T22:11:08Z
outcome-what: "Drag and drop on the web board (668097cb), the six critique round 1 fixes (e02c9e76), the merge with the detail panel (89b69ba8), and the two round 2 fixes: m and the move dialogs now work while the panel is wide, and the release note names the order selected, open, focused."
outcome-why: "Cards could only be moved from the terminal; round 2 found that m over a wide panel opened an undrawn modal dialog and froze the page for the mouse."
outcome-resolves: "A drag, a multi-drag or m moves tickets through the CLI's gates with a dialog for each case; DoD 1-9 are ticked with tests. Gates: go vet and go test -race ./... green, npm test 165/165, dist rebuilt with no difference, e2e 29/29 in Chromium (3 runs) and Firefox (2 runs). Checked: covered board takes no focus or click and adds no scrollbar; roadmap dialog same style and pixels; error paths, concurrency, input and permissions unchanged by round 2 (CSS, note, tests only). Open: DoD 10, the person's look."
review-summary: none
round: 3
back-from: critique
back-by: lane
back-count: 2
review-gaps: "Removed: request-group type written three times, the 'first' flag of send(), dialog checks and CSS without effect, two unused exports, repeated blocks in the e2e test. Left: two drag types, MoveDialog's own key check, overlapping drag-end listeners, doubled drop handlers in Board.svelte (YWGZM3 edits it). Older fault filed as 78F7CD."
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
