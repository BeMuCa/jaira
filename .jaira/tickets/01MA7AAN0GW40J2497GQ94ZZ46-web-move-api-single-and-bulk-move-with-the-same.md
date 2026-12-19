---
id: 01MA7AAN0GW40J2497GQ94ZZ46
title: "Web move API: single and bulk move with the same gates as the CLI"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "POST endpoints move one or many tickets through move.Move, and a refusal comes back as structured data a UI can show."
context: |-
  The TUI moves tickets with move.Move (core/move/move.go) after gate.CheckAdvance (core/gate/gate.go); see internal/tui/model.go:moveTo, sendsBackFromPerson and internal/tui/signoff.go:accept.
  The web has no move today. Drag and drop in the UI (a later ticket) needs: a pre-check that says why a move is refused, a force option, a question for human lanes, a reason for parking lanes, and a note when work leaves a person's lane.
  The CLI also fires hooks after a move (internal/cli/refs.go fireHook("move"), plugin hook move.Moved in internal/cli/plugin.go). The web must fire the same ones.
  A web move is a person's move: ByPerson true, ClaimOnPull true, as in the TUI.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: "POST /api/repos/{repo}/tickets/{id}/move {to, force, question, reason, note} moves through move.Move with ByPerson and ClaimOnPull as the TUI does, and returns the new ticket"
tags:
  - web
blocked-by:
  - 01MA7A9ACFNYZQ75VJNHHQD6AT
related: []
commits: []
created-at: 2026-12-19T14:12:09Z
updated-at: 2026-12-19T18:30:47Z
updated-by: Kinan
claimed-by: DZQ75T-3267799
claimed-at: 2026-12-19T18:11:29Z
outcome-what: "POST /api/repos/{repo}/tickets/{id}/move and POST .../tickets/move move one or many tickets through move.Move as a person's move (ByPerson, ClaimOnPull, note on a send-back out of a person's lane, Interactive for signoff to done); a refusal is 409 {refused, force_allowed, needs}, bulk is 200 with one result per ticket. Env builder moved to edit.GateEnv, send-back rule to lane.Set.PersonSendBack; jaira web queues plugin events; move hook fires after the lock."
outcome-why: "The web board needs drag and drop with the same gates as the CLI and TUI, and a refusal a UI can show and answer (question, reason, note, outcome, force) without parsing text."
outcome-resolves: "DoD 1-9 of 94ZZ46: single and bulk move, structured refusal, force, send-back note, accept path, hooks and plugins, tests in internal/cli/web_move_test.go, release note. Checked concurrency (one write lock, hook after unlock, queued plugins), error paths (a refused move keeps staged text as the CLI does, per-ticket errors never abort a batch), unusual input (control chars, CRLF, forged checklist lines, duplicate and handle ids, empty ids), permissions (a local POST can accept; spec D decision)."
review-summary: |-
  internal/cli/web_move.go:120-136 re-lists the staged fields (question, blocked-reason, outcome what/why/resolves) that internal/cli/flow.go:153-176 already stages; pull the shared SetScalar loop into one helper (e.g. edit.StageScalars(t, map[field]value)) that flow.go and web_move.go both call, so a field added to the move contract cannot reach one path and miss the other
  internal/cli/web_move.go:109 copies the send-back note format "sent back to %s from %s: %s" from internal/tui/model.go:2172; put it beside lane.Set.PersonSendBack (core/lane/rounds.go) as one function both call, as was already done for the rule itself
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Web move API: single and bulk move with the same gates as the CLI

## Definition of Done

- [x] POST /api/repos/{repo}/tickets/{id}/move {to, force, question, reason, note} moves through move.Move with ByPerson and ClaimOnPull as the TUI does, and returns the new ticket
  proof: internal/cli/web_move.go:50 moveOne -> move.Move; TestWebMovesATicket
- [x] A refused move answers with a structured body: the gate reasons, whether force is allowed, and which extra input is needed (question, reason, send-back note); with force true the same move succeeds as the TUI f/y path does
  proof: core/web/write.go MoveRefusal; TestWebMoveRefusalIsData (refusal body, force)
- [x] POST /api/repos/{repo}/tickets/move {ids[], to, force, ...} moves each ticket on its own gate and returns per-ticket result: moved or refused with reasons; one refusal never blocks the others
  proof: web_move.go:188 MoveMany; TestWebBulkMove
- [x] A move out of a person's lane without a note is refused; signoff to done through the API is the accept path of internal/tui/signoff.go; an agent-only rule (cannot leave a human lane) is unchanged
  proof: web_move.go:102 PersonSendBack note, :153 accept shape; TestWebMoveOutOfAPersonsLaneNeedsANote, TestWebAcceptsFromSignoff
- [x] Move hooks (fireHook move, plugin move.Moved) fire for web moves exactly as for CLI moves; a push follows the write
  proof: web_move.go:172 fireMoved + move.Moved; TestWebMoveFiresTheMoveHook, TestWebMoveTellsASubscribedPlugin; pushNow in core/web/write.go writes()/moveMany
- [x] Tests cover single move, refusal body, force, question/reason/note cases, bulk with mixed results; go test ./... -race green; release note line added
  proof: internal/cli/web_move_test.go (9 tests); go test -race ./... green; core/release/notes/94ZZ46.md
- [x] edge: a send-back out of a person's lane (requires-human-exit or requires-question) without a note is refused with needs [note] and force_allowed false; an unknown target lane is 400 and cannot be forced; a move to the lane the ticket is already in writes nothing
  proof: TestWebMoveOutOfAPersonsLaneNeedsANote (force_allowed false), TestWebMoveRefusesWhatCannotBeForced (400), TestWebMovesATicket (same lane no write)
- [x] edge: bulk with empty ids is 400, duplicate ids move once, an unknown, stale or ref-only id is a per-ticket refusal (not found / conflict) that leaves the others moving; one push after the whole batch
  proof: TestWebBulkMove (empty ids 400, duplicates once, NOSUCH 404, one pushNow in moveMany core/web/write.go:382)
- [x] edge: question, reason, note and outcome text go through the core/edit cleaners (control characters, CRLF), the same validation the CLI applies
  proof: web_move.go:60-75 edit.CleanText/CleanNote; TestWebMoveRefusesWhatCannotBeForced (NUL, ESC, forged checklist -> 400), CRLF folded in TestWebMoveRefusalIsData

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] read move.Move, gate.CheckAdvance, TUI moveTo/forceMove/accept and CLI flow.go move so the web request matches them field by field
- [x] core: move loadBoardEnv's body (internal/cli/root.go) into core/edit as a store-scoped GateEnv(s, board, people, pr) returning env, tickets, warnings; CLI wraps it with peopleList/prWaiter and prints warnings; web passes coreidentity.People(root) and a per-source prWaiter; no process global on the web path
- [x] core: move TUI sendsBackFromPerson into core/lane as Set.PersonSendBack(from, to); TUI calls it, web reuses it (one rule)
- [x] core/web: types MoveInput {to, force, question, reason, note, what, why, resolves}, MoveRefusal error {refused []gate.Violation, force_allowed, needs []string} wrapping ErrConflict, MoveResult {id, moved, ticket?, refusal?}; Writer gains Move(id, MoveInput) and MoveMany(ids, MoveInput)
- [x] core/web: routes POST tickets/{id}/move (409 with the refusal body, else the ticket like every write) and POST tickets/move {ids[], ...} (200, per-ticket results, push once); writes() renders a MoveRefusal body instead of plain {error}
- [x] failing tests first in internal/cli/web_write_test.go: single move, refusal body with codes and needs, force overrides, question into human, reason into blocked, note on send-back from signoff, signoff->done accept, bulk mixed, unknown lane 400, same lane no write
- [x] internal/cli web_write.go: webSource.Move under begin(): validate to (400 unknown), clean texts with edit cleaners, note-needed pre-check via PersonSendBack, pick accept shape (Interactive, from requires-human-exit to Terminal) or moveTo shape (ByPerson, ClaimOnPull, Note), Stage question/reason/outcome like flow.go, Folder=LogbookFolder(actor), Prepare=StampCommits; map Refused to MoveRefusal (needs from Violation.Field: question, blocked-reason->reason, outcome-*->what/why/resolves)
- [x] fire fireHook("move") after every landed web move; move.Moved fires plugins itself; start queueEvents in the jaira web command so plugins never run under the write lock; test the hook script sees the web move
- [x] webSource.MoveMany: dedupe ids, each ticket on its own env/gate, errors become per-ticket refusals, never abort the batch
- [x] docs: spec rows in docs/superpowers/specs/2026-12-19-web-board-design.md updated to the union body, bulk path tickets/move, refusal shape, status built; release note core/release/notes/94ZZ46.md (one line)
- [x] run go test ./... -race in docker; tick DoD with proofs

## Progress
- **2026-12-19 18:11 · Kinan** — decision (person, 2026-12-19): branch feat/94zz46 starts from feat/v5cf3y, so it builds on that unaccepted ticket's code; if that ticket is sent back, rebase this branch.
- **2026-12-19 18:14 · Kinan** — pre-process findings. (1) Body contract: the DoD lists {to, force, question, reason, note}, the spec row lists {to, what?, why?, resolves?, question?, force?}. Decision: accept the union {to, force, question, reason, note, what, why, resolves} on both endpoints. Without what/why/resolves a drag out of in-progress could never pass its produces gate. The spec rows get updated to the union, and the bulk path becomes tickets/move as the DoD says. (2) The TUI never stages question/reason. move.Request.Question only feeds the gate and is never written. So the web stages question, reason and outcome via move.Request.Stage, as the CLI does (flow.go). Like the CLI, a refused move keeps what it staged. (3) There is one person-move shape and one accept shape. A forward move out of a requires-human-exit lane into the terminal lane is signoff.go:accept (Interactive true, no note, no ClaimOnPull). Every other move is model.go:moveTo (ByPerson, ClaimOnPull, Note). Interactive is never set otherwise, so CLI and agent rules stay as they are. Known risk: any local process that can POST JSON to 127.0.0.1 can accept. The spec already decided that a web write is a person's write. (4) loadBoardEnv in internal/cli reads the global peopleList and g.jsonOut. The web path must not touch process globals (spec rule), so the env builder moves into core/edit, and CLI, TUI and web call it. (5) firePlugins runs synchronously when events==nil and would stall the web lock for up to 5 s per plugin. jaira web must run queueEvents as runBoard does. (6) A missing send-back note is refused before the gate and cannot be forced: the TUI also asks for the reason before f is ever offered. An unknown target lane is answered 400 and cannot be forced either, because force would write a status that no lane has.
- **2026-12-19 18:24 · Kinan** — Done: GateEnv in core/edit (CLI wraps it), PersonSendBack in core/lane, web Move/MoveMany in internal/cli/web_move.go, queueEvents in jaira web. Not exposed: move.Result.SettleErr/Kept/Trimmed (settle outcome) is not in the web answer; DoDUnticked warning neither. Hook fires after the write lock is released (fireHookAs) so a 5s script never stalls the page. Same-lane move writes nothing even with question/note given (CLI writes them); chosen so a drop on the own lane is a pure no-op.
- **2026-12-19 18:25 · Kinan** — critique (round 1): two copies of rules that already have a home. (1) internal/cli/web_move.go:120-136 stages question/blocked-reason/outcome what/why/resolves with its own field list, beside the same list in internal/cli/flow.go:153-176; extract the SetScalar loop into one shared helper (core/edit) both call. executed-by, assignee and commits stay CLI-only in flow.go. (2) the send-back note text 'sent back to <to> from <from>: <why>' is formatted in internal/cli/web_move.go:109 and internal/tui/model.go:2172; give it one function next to lane.Set.PersonSendBack in core/lane/rounds.go. Let stand: per-ticket GateEnv rebuild in MoveMany (gates read other tickets, a cached env would go stale), same-lane no-op (note 18:24), accept detection matching signoff.go:accept (note 18:14 point 3), unknown lane 400 / unforceable note refusal (note 18:14 point 6).
- **2026-12-19 18:30 · Kinan** — critique round fix: move staging fields now one helper edit.StageMoveFields (core/edit/stage.go) used by flow.go and web_move.go; send-back note wording now lane.SendBackNote (core/lane/rounds.go) used by tui and web_move.
