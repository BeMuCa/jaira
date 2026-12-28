---
id: 01MAYB1SDNTZBVFW6K92N3KZX0
title: "In den Ticket-Details verschiebt 'm' das falsche Ticket, wenn sie aus Comms geoeffnet wurden"
status: critique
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
commits: []
created-at: 2026-12-28T12:47:19Z
updated-at: 2026-12-28T13:44:40Z
claimed-by: NVV6MG-2550901
claimed-at: 2026-12-28T12:52:23Z
updated-by: alex
outcome-what: "m pins the ticket it was pressed on and the lanes of that ticket's own board: the open ticket in the details, the card under the cursor elsewhere. The picker reads 'move <ID> to:' and scrolls to the picked lane. Details, move, force and accept go by the ticket's own board, finished blockers included. isLogged goes by file path; leaveDetail resets the way back out of Comms."
outcome-why: "openMove and applyMove read the board cursor, which Comms, a chat reference and b do not set, so another ticket was moved and possibly assigned; a ticket of another board would have gone into a lane it does not have."
outcome-resolves: "DoD 1, 2, 4, 6 by the tests in internal/tui/movedetail_test.go, DoD 3 by the note. Checked: concurrency (reload and foreign change while the picker is open), error paths (ticket or board gone: refusal), unusual input (other board, narrow terminal, logbook ticket), permissions (gate of the own board). DoD 5 is a person's."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "none removed; move, force and accept share gateEnvFor, picker and gate share lanesOf (the TUI twin of the CLI's envFor, which needs the CLI's flags and stays separate); left: startReject keeps its argument, unseen() keeps its m.detail branch because accept uses it"
test-verdict: "fail: a on a ticket of another board does nothing"
hunt-verdict: "fail: bughunt done at 81312fed1, 2 change"
round: 3
back-from: testing
back-by: lane
back-count: 2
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
- [ ] seen by a person: ein Ticket aus Comms oeffnen und 'm' druecken; unten steht 'move <ID> to:' mit der ID dieses Tickets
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
