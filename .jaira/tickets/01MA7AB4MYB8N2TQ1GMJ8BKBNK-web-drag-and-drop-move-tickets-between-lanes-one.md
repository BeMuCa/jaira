---
id: 01MA7AB4MYB8N2TQ1GMJ8BKBNK
title: "Web drag and drop: move tickets between lanes, one or many"
status: critique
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
updated-at: 2026-12-21T21:23:32Z
updated-by: Kinan
claimed-by: DZQ75T-1744893
claimed-at: 2026-12-21T20:51:05Z
outcome-what: "Board drag and drop: features/move-ticket (drag, multi-select, m lane picker, refusal/force dialog, optimistic overlay with held refresh), small edits to Board, BoardPage, App, keys.ts, BoardCard; browser test core/web/ui/e2e run by npm run e2e and CI job web-dist; spec and release note."
outcome-why: The web board could not move a ticket.
outcome-resolves: "DoD 1-9 are ticked with tests; DoD 10 (seen by a person, dark and light) is open for the person. The page has no gate rule of its own: it sends POST tickets/move and asks only for what a refusal names in needs. Checked: concurrency (in flight, older board answer, held refresh, two dialogs queue), error paths (network, 404/409, trim/push error, retry that never arrives), unusual input (blank fields, markup titles, foreign drops, unknown lane), permissions (ticket text drawn as text only; no new endpoint)."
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
  proof: core/web/ui/e2e/move.e2e.ts: network error, 404, 409, trim_error/push_error, in flight, write during drag, board leaving mid-drag; core/web/ui/src/features/move-ticket/model/moves.test.ts settled for the older board answer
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
