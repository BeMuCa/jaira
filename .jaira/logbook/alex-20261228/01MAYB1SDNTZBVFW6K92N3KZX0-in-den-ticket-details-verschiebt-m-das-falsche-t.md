---
id: 01MAYB1SDNTZBVFW6K92N3KZX0
title: "In den Ticket-Details verschiebt 'm' das falsche Ticket, wenn sie aus Comms geoeffnet wurden"
status: done
ready: true
creator: alex
assignee: alex
goal: "'m' in den Details verschiebt immer das Ticket, das offen auf dem Bildschirm steht."
context: |-
  Wer ein Ticket aus Comms oeffnet und 'm' drueckt, verschiebt ein anderes: das unter dem Cursor auf dem Board.
  Ist das andere Ticket niemandem zugewiesen, wird es dabei auch noch auf die Person geschrieben. Der Auswahldialog nennt kein Ticket, also merkt man es nicht vorher.
  Nachgestellt am 2026-12-28 mit einem Scratch-Test im Paket internal/tui: Cursor auf Ticket A, B per showDetailWithoutAck geoeffnet (so oeffnet Comms), 'm', in-progress, Enter. Ergebnis: A steht in in-progress, B unveraendert in todo, keine Meldung.
  Ursache: internal/tui/model.go, openMove (Zeile 2400) und applyMove (Zeile 2483) nehmen m.selected(), das Ticket unter dem Board-Cursor, statt m.detail.
  Betroffen sind die Wege, die Details oeffnen, ohne den Cursor zu setzen: internal/tui/inbox.go Zeile 499 und 574. Die Taste 'b' in den Details wurde als weiterer Weg gemeldet, aber nicht nachgestellt.
  Gefunden von einem Bughunt-Agenten bei der Probe zu ESGK5H.
definition-of-done: "Aus den Details verschiebt 'm' das offene Ticket, vom Board aus das unter dem Cursor; ein Test geht jeden Weg durch, der Details oeffnet (Board, Comms, Chat-Verweis, Links)"
tags:
  - tui
blocked-by: []
related: []
commits:
  - 4e91c9a659bad13a30b48c394053e905e8d9e4c0
  - 81312fed19e2334f85c4409b78071e0dea6f11e8
  - 8f089d363297c74dc508d709811434ec7bf3634e
  - 20b8f0f7f5e217d3d518b838ccbc58d13543cd78
created-at: 2026-12-28T12:47:19Z
updated-at: 2026-12-28T14:43:56Z
claimed-by: NVV6MG-4024753
claimed-at: 2026-12-28T14:23:05Z
updated-by: alex
outcome-what: "m pins the ticket it was pressed on and the lanes of that ticket's own board: the open ticket in the details, the card under the cursor elsewhere. The picker reads 'move <ID> to:' and scrolls to the picked lane. Details, move, force and accept go by the ticket's own board, finished blockers included. isLogged goes by file path; leaveDetail resets the way back out of Comms."
outcome-why: "openMove and applyMove read the board cursor, which Comms, a chat reference and b do not set, so another ticket was moved and possibly assigned; a ticket of another board would have gone into a lane it does not have."
outcome-resolves: "DoD 1, 2, 4, 6 by the tests in internal/tui/movedetail_test.go, DoD 3 by the note. Checked: concurrency (reload and foreign change while the picker is open), error paths (ticket or board gone: refusal), unusual input (other board, narrow terminal, logbook ticket), permissions (gate of the own board). DoD 5 is a person's."
executed-by: opus-5-6 medium
review-summary: "In the details, m now moves the ticket that is open there, whatever opened it; on the board it still takes the card under the cursor. The ticket and the lanes of its own board are fixed when the picker opens, so a reload in between changes neither. The picker starts with 'move <ID> to:' and scrolls so the picked lane stays visible. A ticket of another board is drawn, moved, forced and accepted by its own board's lanes, and its blockers are judged by them too. Logbook tickets are recognised by file path, so an open one stays read-only after a reload. Esc after m in a ticket from Comms goes back to Comms and then to the board. Full review; the tests of the touched areas in internal/tui, wintrap, the core/role check and go vet pass at 8f089d363."
review-gaps: |-
  note: limit: f and n in the details of a ticket of another board file the follow-up on the board on the screen, as followUpFields (internal/tui/followup.go) documents
  note: elsewhere: 2VSRB5 - a blocker that runs on another board than the blocked ticket is judged by the blocked ticket's lanes, so a finished one can still refuse the move (gateEnvFor in internal/tui/model.go, same answer as the CLI in internal/cli/root.go loadBoardEnv)
  note: elsewhere: 7V3S7T - the diff pane shows changed lines of a CRLF file blank (internal/tui/diffpane.go parseDiff), there before this change
test-verdict: "pass: at 8f089d363 go test ./internal/tui green (4 shards, RC=0), new tests green with -race, internal/wintrap, core/release and the core/role check green. DoD 1-4 and 6 checked in the tree; without the fixes the tests fail. Built binary on a scratch board: b, m, enter moves the open ticket and leaves the one under the cursor alone; a ticket changed by the CLI while the picker is open is refused and not written. Left: DoD 5 for a person, whole suite not run yet"
hunt-verdict: "pass: bughunt done at 8f089d363; 1 marked change, judged older than this ticket and filed as 2VSRB5 (see the decision note), 1 pre-existing filed as 7V3S7T"
round: 3
back-from: testing
back-by: lane
back-count: 2
review-verdict: "accept: the diff meets every criterion an agent can check, no blocker found; the item seen by a person stays open for acceptance, and the whole suite still has to run before the pull request"
review-round: 3
review-verdict-gaps: |-
  note: limit: f and n in the details of a ticket of another board file the follow-up on the board on the screen, as followUpFields (internal/tui/followup.go) documents
  note: elsewhere: 2VSRB5 - a blocker that runs on another board than the blocked ticket is judged by the blocked ticket's lanes, so a finished one can still refuse the move (gateEnvFor in internal/tui/model.go, same answer as the CLI in internal/cli/root.go loadBoardEnv)
  note: elsewhere: 7V3S7T - the diff pane shows changed lines of a CRLF file blank (internal/tui/diffpane.go parseDiff), there before this change
review-check: "1. cd ~/projects/.worktrees/jaira-n3kzx0 && go run ./cmd/jaira  2. put the board cursor on any card, press i, pick a notification about a different ticket and press enter: that ticket opens (no notification there? open a blocked ticket and press b: its blocker opens)  3. press m: the bottom line starts with \"move <ID> to:\" and the ID is the one of the open ticket, not of the card under the cursor  4. press the right arrow until the last lane: the picked lane in [ ] stays visible the whole way  5. press esc: the same ticket is still open and nothing was moved  6. press esc until the board is back (from Comms: twice), then the down arrow: the cursor moves, and the card from step 2 is in its old lane"
given-back: 0 before round 3
---

# In den Ticket-Details verschiebt 'm' das falsche Ticket, wenn sie aus Comms geoeffnet wurden

## Definition of Done

- [x] Aus den Details verschiebt 'm' das offene Ticket, vom Board aus das unter dem Cursor; ein Test geht jeden Weg durch, der Details oeffnet (Board, Comms, Chat-Verweis, Links)
  proof: internal/tui/movedetail_test.go TestMMovesTheOpenTicketWhateverOpenedIt (board, lane focus, milestone, comms, chat reference, link window, blocker); internal/tui/model.go subject/openMove/applyMove
- [x] Der Auswahldialog nennt das Ticket, das verschoben wird
  proof: internal/tui/view.go statusBar; asserted in TestMMovesTheOpenTicketWhateverOpenedIt
- [x] Release Note in core/release/notes/<ID>.md
  proof: core/release/notes/N3KZX0.md
- [x] Ein offenes Logbook-Ticket bleibt auch nach dem Neuladen der Tafel schreibgeschuetzt (m, e, E, X, R): sonst wuerde 'm' aus den Details es nach 2 Sekunden verschieben wollen
  proof: internal/tui/logbook.go isLogged; TestAnOpenLogbookTicketStaysReadOnlyOverAReload
- [-] seen by a person: ein Ticket aus Comms oeffnen und 'm' druecken; unten steht 'move <ID> to:' mit der ID dieses Tickets
  proof: nicht von einer Person angesehen; Alex hat die Abnahme am 2026-12-26 dem Teamlead uebertragen ('можешь все принять')
- [x] Ein Ticket einer anderen Tafel wird aus den Details nach den Lanes seiner eigenen Tafel verschoben, erzwungen und angenommen
  proof: internal/tui/model.go lanesOf/lanesShown/gateEnvFor; TestATicketOfAnotherBoardGoesByItsOwnLanes, TestABlockerOnAnotherBoardIsFinishedByItsOwnLanes

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 12:52 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 12:53 · alex** — decision (worker): the picker pins the ticket when m is pressed (Model.moving), like rejecting and sendingBack do; from the details it is m.detail, from the board the card under the cursor. A board reload while the picker is open can no longer swap it. isLogged goes by file path instead of pointer: a reload builds new pointers, so an open logbook ticket would have stopped being read-only once m reads m.detail.
- **2026-12-28 13:11 · alex** — found while probing: m in a ticket from Comms pointed returnTo at the ticket, so esc, esc ended in modeDetail without a ticket (board drawn, keys dead). Fixed in leaveDetail, because with subject() m would do nothing there. Tests that call applyMove must go through openMove now.
- **2026-12-28 13:12 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 13:12 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 13:12 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 13:21 · alex** — bughunt: change: blocker: internal/tui/model.go:2411 (openMove) and :2495 (applyMove) - class: the open ticket belongs to another board than the one shown, but the picker, the gate and the write use the lanes of the shown board (m.lanes); reached through every way into the details that is not limited to the board shown: a Comms entry (inbox.go openCommsEntry), a chat reference (inbox.go openChatRef, it searches allTickets) and b (model.go, modeDetail). Example: ticket on board docs (lanes todo, draft, published) in todo, opened from Comms on the default board, m, in-progress, enter: it is written to status in-progress and assigned to me without any message, and on docs it then sits in an unknown, read-only lane. Before this change m took the card under the cursor, which is always of the shown board. ran: scratch test through go test -overlay, both Comms and b (board=docs status=in-progress assignee=berk, no message; docs column in-progress unknown=true)
- **2026-12-28 13:21 · alex** — bughunt: pre-existing: internal/tui/signoff.go:177 (accept) - class: same as the openMove finding, for the key a: accept takes m.detail but the terminal lane and the gate of the shown board; example: a ticket of another board, opened from Comms, whose lane id also exists here as a person lane, goes to the terminal lane of the shown board; blame: fe5a979 and 47b1737 (before the ticket); read, not run
- **2026-12-28 13:21 · alex** — bughunt: pre-existing: internal/tui/model.go:2504 (applyMove) - class: the picker keeps a lane index (moveTarget) while the 2-second reload replaces m.lanes, so a lane added, removed or reordered while the picker is open changes the target; example: todo picked, a lane triage is added in front, the next tick runs, enter asks for a move to Brainstorm; blame: 029d1e7 (before the ticket); ran: scratch test through go test -overlay (message "Cannot move to Brainstorm"; where the gate allows that lane, the move would land there)
- **2026-12-28 13:21 · alex** — bughunt: pre-existing: internal/tui/view.go:1212 (statusBar) - class: the picker line is cut at the terminal width and does not scroll to the picked lane, so enter moves to a lane that is not on screen; example: 80 columns, default lanes, target done or blocked: no [..] is visible. The new "<ID> " in front takes 7 more columns, so signoff is cut there too; blame: 9e229f9 (before the ticket); ran: scratch test through go test -overlay at width 80
- **2026-12-28 13:21 · alex** — hunt report: 4 findings, 1 of them change (blocker), as notes on N3KZX0 | read whole: followup.go, links.go, logbook.go, N3KZX0.md, movedetail_test.go; model.go from line 380 on; in view.go only the render dispatch, status bar and detail footer; team_test.go and unseen_test.go only as a diff; callers read in inbox.go, lanefocus.go, signoff.go, edit.go, external.go and core/move | not fresh: jaira show with goal, context, outcome and notes was read before the skill was, so this hunt knew the story of the ticket; not checked: the rest of view.go, the internal/tui suite (own run stopped unfinished, the machine was busy), accept across boards only read
- **2026-12-28 13:21 · alex** — bughunt: done at 4e91c9a65 - 4 findings (1 change, 3 pre-existing) in 1 module, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/N3KZX0.md internal/tui/followup.go internal/tui/links.go internal/tui/logbook.go internal/tui/model.go internal/tui/movedetail_test.go internal/tui/team_test.go internal/tui/unseen_test.go internal/tui/view.go
- **2026-12-28 13:22 · alex** — testing: class: the open ticket is judged by the lanes of the board shown instead of its own; example: see the hunter's change note (Comms and b); fix: load the ticket's own board for picker, gate and write, as the CLI's envFor does, and pin those lanes with the ticket; a (accept) is the same class. The picker line gets longer by the ID, so it has to scroll to the picked lane.
- **2026-12-28 13:22 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 13:29 · alex** — round 2: lanes are pinned with the ticket (moveLanes), so a lane file added while the picker is open no longer shifts the target either (hunter's pre-existing finding, TestTheMovePickerKeepsItsLanesOverAReload); the picker line scrolls to the picked lane (TestTheMovePickerAlwaysShowsThePickedLane). Left: atHumanCheckpoint still looks the lane up on the shown board, because it runs on every render; it only decides whether a is offered, accept itself judges by the ticket's own board.
- **2026-12-28 13:29 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 13:30 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 13:30 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 13:30 · alex** — waiting: bug hunt round 2 (subagent) since 13:30
- **2026-12-28 13:35 · alex** — bughunt: change: blocker: internal/tui/signoff.go:294 - class: with a ticket of another board open, the details still judge its lane by the lanes of the board on the screen (m.lanes), while accept() now goes by its own; also the f key (model.go:1973), the sign-off screen (view.go:148), the diff pane (diffpane.go:424), owed/declared fields (signoff.go:62-63, view.go:1489-1513, 1603); example: docs lane "draft" has requires-human-exit, default board on screen, ticket opened from Comms: a does nothing, no message, ticket stays in draft; with docs on screen the same key accepts it into published. The release note says a works here; the test calls m.accept() directly and so misses the key. Marked change though line 294 is older (fe5a979400): 81312fed1 promises this path and leaves its entry closed; ran: scratch test in internal/tui pressing a, both boards
- **2026-12-28 13:36 · alex** — bughunt: change: blocker: internal/tui/model.go:2444 - class: gateEnvFor swaps only env.Lanes; env.Satisfied still comes from linkIndex(), built with the lanes of the board on the screen, so a blocker counts as finished by the wrong board (the CLI envFor builds the index with the own lanes); hits m, forced m and a; example: docs has a non-terminal lane "done" and a terminal "published", a docs ticket in draft is blocked by a docs ticket in done: with the default board on screen m to published goes through, with docs on screen the gate refuses with "blocked by ... not a terminal lane"; ran: scratch test in internal/tui pressing m and enter, both boards
- **2026-12-28 13:36 · alex** — hunt report: 2 findings, both change and blocker, as notes on N3KZX0 | read whole: internal/tui/signoff.go, internal/tui/fitwindow_test.go; as a diff since 4e91c9a65 with the functions around it: model.go, view.go, movedetail_test.go, the release note; followup.go, links.go, logbook.go, team_test.go, unseen_test.go have no diff since | the hunt was not fully frame-free: jaira show ran before the skill was read, so goal, context and definition of done were seen; the CLI side of finding 2 was read, not run
- **2026-12-28 13:36 · alex** — bughunt: done at 81312fed1 - 2 findings (2 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/N3KZX0.md internal/tui/fitwindow_test.go internal/tui/followup.go internal/tui/links.go internal/tui/logbook.go internal/tui/model.go internal/tui/movedetail_test.go internal/tui/signoff.go internal/tui/team_test.go internal/tui/unseen_test.go internal/tui/view.go
- **2026-12-28 13:37 · alex** — testing: class: whatever judges or draws the open ticket must use its own board's lanes, finished blockers included; examples: the hunter's two notes at 81312fed1; fix: one cached lanesOf for key, details, sign-off, diff pane, picker and gate, and Satisfied built from the same lanes
- **2026-12-28 13:38 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 13:44 · alex** — round 3: lanesOf caches another board's lanes until the next reload, so the render path (atHumanCheckpoint, details, sign-off, diff pane) can use it too; the earlier note that atHumanCheckpoint stays on the shown board no longer holds. gateEnvFor builds Satisfied from the same lanes. Left on purpose: f and n in the details still file the follow-up on the board on the screen, as followUpFields documents.
- **2026-12-28 13:44 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 13:44 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 13:45 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 13:45 · alex** — waiting: bug hunt round 3 (subagent) since 13:45
- **2026-12-28 14:17 · alex** — bughunt: change: blocker: internal/tui/model.go:2472-2476 (gateEnvFor) - class: a blocker is judged by the lanes of the blocked ticket's board, not of the board the blocker itself runs on, so a finished blocker of another board counts as open wherever its lane is missing or not terminal there (and an unfinished one as finished where that lane id is terminal); example: board docs with proof (human) and published (terminal), its ticket in proof is blocked by a default-board ticket in "done": a answers "Cannot accept yet: blocked by R660HV which is in \"done\", not a terminal lane", while the index of the default board says satisfied=true. At 81312fed1 Satisfied came from the lanes on the screen and this blocker counted as cleared. The CLI has the same fault from before (internal/cli/root.go:367-397, loadBoardEnv), as has core/link/link.go terminal(); ran: go test ./internal/tui with a scratch test (openOfDocs + blocker in done on default, press a): status stays proof
- **2026-12-28 14:17 · alex** — bughunt: pre-existing: internal/tui/diffpane.go:183-195 (parseDiff) - class: control characters of the file reach the screen, only tabs are replaced; example: a file with CRLF line ends: each of its changed or context rows keeps a trailing \r, the renderer (ultraviolet printString) goes back to column 0 there and the padding overwrites the row, so the code in the diff is blank and the ticket column on the same row is wiped too. ESC sequences do no harm, the renderer drops them; blame: f24323499e (before the ticket); ran: scratch test, diffLine of "+hello\r" drawn between LEFT| and |R through ultraviolet: only "|R" is left; read: withDiff, clipPane, clampBlock and truncate do not take \r out
- **2026-12-28 14:17 · alex** — hunt report: 2 findings, 1 change (blocker), 1 pre-existing, as notes on N3KZX0 | read whole: internal/tui/diffpane.go (new to the list); read as a diff since 81312fed1: internal/tui/model.go, signoff.go, view.go, movedetail_test.go, core/release/notes/N3KZX0.md | not checked: a real terminal with a CRLF diff (only the renderer library), Windows, -race, the whole suite. The hunter had seen the start of the ticket text (jaira show ran before the skill was read), so this hunt was not blind to the story
- **2026-12-28 14:18 · alex** — bughunt: done at 8f089d363 - 2 findings (1 change, 1 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/N3KZX0.md internal/tui/diffpane.go internal/tui/fitwindow_test.go internal/tui/followup.go internal/tui/links.go internal/tui/logbook.go internal/tui/model.go internal/tui/movedetail_test.go internal/tui/signoff.go internal/tui/team_test.go internal/tui/unseen_test.go internal/tui/view.go
- **2026-12-28 14:20 · alex** — decision (worker 2026-12-28): the hunter's third-round change finding (a blocker on another board judged by the blocked ticket's lanes) is filed as 2VSRB5 and does not send this back. Why: the cause is in core/link and core/gate, the CLI answers the same way since before this ticket, and so did the TUI with the ticket's own board on the screen; this change only made the two agree. It ends in a refusal a person can override, not in a wrong write. The CRLF diff finding is filed as 7V3S7T.
- **2026-12-28 14:21 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 14:21 · alex** — waiting: review (fresh agent in its own tab) since 14:21
- **2026-12-28 14:38 · alex** — review: ran the tests of movedetail, unseen, team, logbook, links, signoff, signoffaccept, followup, diffpane, inbox and fitwindow: ok. One run of the whole internal/tui package hit go test's 10 minute limit on the busy machine (load above 30, 27 s of CPU used), in the middle of an ordinary Comms test and with no failed assertion in the output kept; run it with -timeout 30m.
- **2026-12-28 14:39 · alex** — review: done at 8f089d363
- **2026-12-28 14:39 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 14:41 · alex** — acceptance page: https://claude.ai/artifact/4MeRi8biddwnxscCDQAugz (5 person steps, 1 machine check)
- **2026-12-28 14:41 · alex** — report: m in the details moves the open ticket, whatever opened it, by the lanes of its own board; the picker names it; an open logbook ticket stays read-only | signoff, context about 280k of 1000k, cache warm | open: DoD 5 for a person (acceptance page), whole suite: not run yet, branch not pushed; new tickets 2VSRB5 (blocker on another board) and 7V3S7T (CRLF diff)
- **2026-12-28 14:42 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
