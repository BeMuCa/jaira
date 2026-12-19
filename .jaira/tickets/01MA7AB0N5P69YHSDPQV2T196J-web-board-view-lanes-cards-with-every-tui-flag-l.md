---
id: 01MA7AB0N5P69YHSDPQV2T196J
title: "Web board view: lanes, cards with every TUI flag, live updates"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "The board page shows the lanes of the selected board as columns with cards that carry the same information as the TUI cards, and updates live."
context: |-
  TUI source of truth: internal/tui/view.go:renderCard and the board layout. Empty lanes draw thin (TUI key z); z widen toggle stays.
  Card (Kanzo look: title, one-line goal, chips): title, handle, @assignee; flags: spec (not ready), blocked, asks (question), sign off (human-exit lane), unworked, last changed by, pull states (needs pull / behind ref), unsent, Plan n/m, DoD n/m, commit count, executed-by model; logbook cards show 'filed <day>'. Left colour bar = first 3 tag colours, right bar = first 3 milestone colours (.jaira/tags registry).
  Cards sort by updated_at newest first (decision D7, no manual order).
  TUI also shows: sessions panel (agents with focus, ticket, model, reasoning), warnings counter, a 'N to file' counter, recent logbook cards at the foot of the terminal lane, compact view v, plain mode c, snake animation c. In the web the snake becomes an animated border around a card an agent is working on.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: "Lane columns render in board order with name, count and the lane kind icon (work, human, terminal, parking); empty lanes are thin vertical strips with the name; z toggles widening; horizontal scroll works"
tags:
  - web
blocked-by:
  - 01MA7AAWTXH4X07XHQEB4ZWKCM
related: []
commits: []
created-at: 2026-12-19T14:12:21Z
updated-at: 2026-12-19T23:16:38Z
updated-by: Kinan
claimed-by: DZQ75T-977577
claimed-at: 2026-12-19T22:49:50Z
question: ""
blocker-rule: "a wrong, missing or stale card, lane or flag; a card that does not update live; ticket text rendered as markup; data loss; a crash - spacing and visual taste are never one"
outcome-what: "The board page: lanes as columns (kind icon, count, thin empty strips, z widens), four-row cards with every TUI flag, tag bar left and milestone bar right, logbook cards under the terminal lane, band round worked cards (c), b cycles boards, warnings and N-to-file header chips, collapsible Agents strip, trailing ? lane column; the board payload gains me, logbook, to_file, per-ticket card flags and lane flags; dist rebuilt, release note added."
outcome-why: "The web board needs to show the same facts as the terminal board and update live; rule-bound flags (gate, claim, identity) are computed once on the server so the page repeats no rule."
outcome-resolves: "Goal of 2T196J: the board page shows the selected board's lanes with TUI-equivalent cards and updates live. Checked: concurrency (Board holds the source lock; web fingerprint now covers the logbook), error paths (stale mark keeps the last board, live store refetches on reconnect), unusual input (empty board/lane, 500 tickets, null tags/commits, text never HTML), permissions (no new endpoint, loopback only)."
review-summary: none
round: 3
back-from: optimize
back-by: lane
back-count: 1
review-gaps: "sent back: columns.ts unknown-lane loop is dead (server set.Columns appends them); STALE_MS -> stale_after_ms payload number; web_card settled() dup of settledCount; dead payload fields web.Board.Me and web.Lane.Agentic; card.ts cut dup of shortAssignee; keys.ts editable selector repeated; BoardPage nextBoard ternary redundant; unused barrel exports (barColour, Column, CardInfo, BoardMilestone, SessionLine). Left: roughAge vs time.age (differ), tui fileReminder alias (test-only), pre-existing tui checklistProgress dup"
---

# Web board view: lanes, cards with every TUI flag, live updates

## Definition of Done

- [x] Lane columns render in board order with name, count and the lane kind icon (work, human, terminal, parking); empty lanes are thin vertical strips with the name; z toggles widening; horizontal scroll works
  proof: widgets/board/ui/Board.svelte + entities/board/model/columns.test.ts (order, thin, count); z toggle checked in a browser
- [x] Cards show every flag listed in the context with the same wording as the TUI, tag bar left and milestone bar right with the registry colours; sorted by updated_at newest first
  proof: entities/ticket/model/card.test.ts 'every flag, in the terminal board order'; internal/cli/web_board.go sorts updated_at newest first
- [x] A card whose ticket has a live agent session gets an animated border; the sessions panel lists agents (focus, ticket, model); warnings and 'N to file' counters show
  proof: entities/ticket/ui/BoardCard.svelte band; internal/cli/web_card_test.go TestBandOf; Header.svelte chips; SessionsStrip.svelte
- [x] Logbook cards appear at the foot of the terminal lane for the logbook-days setting; board switcher cycles the repo's boards (TUI b)
  proof: columns.test.ts 'the logbook sits under the terminal lane', nextBoard test; web_card_test.go TestWebBoardLogbookCards
- [x] A ticket changed by the CLI in another terminal moves or updates on the open board within about 1 s with a short slide animation and without a reload; clicking a card opens the panel route; go test ./... -race green and dist committed
  proof: checked in a browser: CLI 'jaira move' showed on the open page within 1.2 s, no reload; go test -race ./... green; dist rebuilt
- [ ] seen by a person: the board in a browser, dark and light - lane columns, thin empty strips, card flags and the tag/milestone bars read right
- [ ] seen by a person: 'jaira move <id> --to <lane>' typed in a terminal slides the card on the open page within about 1 s
- [x] Card has four rows: title, one-line goal (muted, truncated, omitted when empty), handle+assignee, flags
  proof: entities/ticket/ui/BoardCard.svelte four rows; card.test.ts 'a goal is one line'
- [x] Warnings and 'N to file' counters are header chips next to the open count; the sessions panel is a collapsible strip between header and lanes, one line per agent, hidden when there are none
  proof: widgets/header/ui/Header.svelte chips; widgets/sessions-strip/ui/SessionsStrip.svelte hidden at none; session.test.ts
- [x] a ticket whose lane is not on the board is shown in a trailing '? <lane>' column as the TUI does, never dropped; logbook cards are not counted in the lane count (TUI view.go:579)
  proof: columns.test.ts 'an unknown lane is titled with a question mark'; web_card_test.go TestWebBoardCardCarriesTheRuleBoundFlags; count excludes logbook
- [x] ticket text (title, goal, assignee, tag and milestone names) renders as text, never as HTML: a title '<img src=x onerror=alert(1)>' shows literally; no {@html} on card fields
  proof: entities/ticket/ui/boardcard.test.ts (no @html in any board component); checked in a browser: '<img onerror>' title shows literally
- [x] input classes covered by node or Go tests: empty board, empty lane, ticket without goal/tags/milestones, more than 3 tags and milestones, tag without registry colour (card shade), long title and multi-line goal (one line, truncated), 500 tickets in one lane renders without freezing
  proof: columns.test.ts (empty board, empty lane, 500 tickets), card.test.ts (no tags, >3 tags, unregistered tag, multi-line goal), colour.test.ts
- [x] error paths: board fetch failure or SSE drop keeps the last board on screen with a visible stale/error mark and refetches on reconnect; two quick CLI writes end with the page showing the later state
  proof: shared/lib/live.test.ts (failed board keeps data, stale answers dropped, reconnect reloads); BoardPage.svelte stale mark

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] server: add lane flags (requires_question, requires_human_exit, agentic, context) to web.Lane and per-ticket derived fields (blocked, unworked, band kind, mine, updated_by_me) in webSource.Board, with Go tests per flag
- [x] server: board payload gets me, logbook cards (LoggedSince + logbook-days, with filed day) and to_file count; watcher and fingerprint cover the logbook dir; tests
- [x] ui: Header chips next to the open count - warnings (count, opens the list) and 'N to file' (shows the jaira logbook command), each hidden at 0; per DECISION Q2 / DoD 9
- [x] ui: ANSI-256 to theme palette mapping for tag and milestone bars, with a node test
- [x] ui: Board widget - lanes in order, name, count, kind icon, thin empty strips with sideways name, z toggle, horizontal scroll
- [x] ui: TicketCard rewrite - four rows (title; one-line goal muted, truncated, CR/LF flattened, row omitted when empty; handle+assignee; flags) per DECISION Q1 / DoD 8, flags in spec Card-spec order and TUI wording, tag bar left and milestone bar right (3 slots each), logbook card read-only with 'filed <day>'; flag derivation as a pure TS function with a node test against fixtures
- [x] ui: animated band per band kind, c toggle, off under prefers-reduced-motion
- [x] ui: sessions strip between header and lanes - collapsible, one line per agent (focus, handle, model), hidden when sessions is empty; per DECISION Q2 / DoD 9
- [x] ui: b cycles boards; click opens the panel route
- [x] ui: live update - one refetch per change event, coalesced, a stale response never overwrites a newer one; keyed each with animate:flip slide; SSE reconnect refetches; check a CLI move reaches the page within 1 s
- [x] release note core/release/notes/2T196J.md; npm run build, commit dist; go test ./... -race and npm test green
- [x] ui: board page and route - new pages/board wired into App routing as the default view, unknown board (404) falls back to default with a visible message

## Progress
- **2026-12-19 20:13 · Kinan** — branch feat/2t196j starts from feat/web-board-ui-write-move-api-pwa (the merged web-board milestone: HQD6AT, 4ZWKCM, V5CF3Y, 1N76JV, 94ZZ46, 0HX4Q1). If that branch is sent back, rebase this one.
- **2026-12-19 20:15 · Kinan** — pre-process, closed by spec/TUI (no question needed): (a) key b on the board cycles boards as TUI model.go:1786 nextBoard does; spec key map 'b open the blocker' is the drawer's b (TUI detail view), not a conflict. (b) The animated border is TUI snakeOf (internal/tui/snake.go:62): human-lane tickets, and agent/fresh-review lanes only while the claim is live (lease or ClaimProcessAlive) - the spec 'Band' paragraph says the same; it is not read from sessions. (c) Flags that need Go rules (blocked = BlockedBy && !gate.Actionable, unworked = Agentic && gate.OutputOwed, asks/sign off from lane flags, band kind, is-me for assignee/updated_by) are computed server-side in webSource.Board and sent as extra fields; the page re-implements no gate rule (spec: one rule set). (d) Logbook cards: store.LoggedSince(now, settings.Load().LogbookWindow()) as the TUI loadLogbook does, added to the board payload under the terminal lane; 'N to file' = TUI readyToFile count. (e) Not in this ticket: compact view v, plain mode, the full key map (YWGZM3), drag and drop (8BKBNK). Known edge: a claim lease that expires changes no file, so the band drops only at the next change event or rescan - accepted.
- **2026-12-19 20:15 · Kinan** — QUESTION 1 - does a card carry a one-line goal row? The ticket context says 'Kanzo look: title, one-line goal, chips'; the spec Card spec says 'the three content rows of the TUI card' (title / handle+assignee / flags), no goal. Options: 1. (recommended) Four rows: title, one-line goal (muted, truncated, omitted when empty), handle+assignee, flags - matches the Kanzo look the context asks for, the TUI facts stay complete; cost: taller cards, fewer per screen. 2. Three rows exactly as the spec and TUI: denser, goal only in the drawer. 3. Goal as a hover tooltip on the title: no height cost, invisible on touch.
- **2026-12-19 20:15 · Kinan** — QUESTION 2 - where do the sessions panel and the warnings / 'N to file' counters live? Spec layout (sidebar, header, board, drawer) places neither; Kanzo has no equivalent. Options: 1. (recommended) Counters as chips in the header next to the open count ('⚠ 3' opens the warning list, '⌸ 2 to file' shows the command); sessions as a collapsible strip between header and lanes, one line per agent (● focus · handle · model, ○ dimmed when quiet), hidden when there are none - mirrors the TUI (panel above the board, counters in the bar). 2. Sessions as an 'Agents' section in the sidebar, counters in the header: board keeps full height, but the sidebar is narrow and collapses on small screens. 3. A footer status bar holding counters and a sessions popover, like the TUI hint bar: closest to TUI, least visible.
- **2026-12-19 22:44 · Kinan** — DECISION (person, 2026-12-19): Q1 cards carry four rows: title, one-line goal (muted, truncated, omitted when empty), handle+assignee, flags. Q2 warnings and 'N to file' counters are chips in the header next to the open count; the sessions panel is a collapsible strip between header and lanes, one line per agent, hidden when there are none.
- **2026-12-19 22:45 · Kinan** — pre-process round 2 (after DECISION): plan step 3 (was WAITS ON ANSWER) now carries the header chips, step 6 the four-row card (Q1), step 8 the sessions strip (Q2). Step 12 (board page + route) was missing - pages/ has only review, so do it before step 5 although it is listed last. Server already sends sessions, unsent, warnings, tags, milestones (core/web/hub.go Board); only lane flags, derived per-ticket fields, me, logbook cards and to_file are new. Found: webSource.Board (internal/cli/web_board.go:132) files a ticket under t.Status even when that lane is not on the board, and the page iterates lanes only, so it would vanish - DoD 10 asks for the TUI's trailing '? <lane>' column. Edges added as DoD 10-13 (unknown lane, text-not-HTML, input classes, error paths/stale responses). Permissions: loopback-only and no new write endpoint, nothing more to check. Windows/paths: no new path handling beyond the logbook dir the watcher must cover (step 2). blocker-rule narrowed so spacing/taste never sends work back; DoD 6/7 are for a person. Go runs only via docker in this setup. Kanzo: layout reference only, no code/CSS/markup/icons.
- **2026-12-19 23:00 · Kinan** — Design choices not in the code: (1) the card's flags that need Go rules arrive as ticket.card from internal/cli/web_card.go, lane flags on web.Lane; asks/sign-off are derived on the page from lane flags. (2) Logbook cards are filtered to the board (lane.BoardOf) - the TUI shows every board's logbook under its terminal lane; showing another board's finished work under this board's terminal lane looked wrong. (3) A ticket on a lane absent from board.lanes gets a trailing '? <lane>' column on the page too, so nothing is dropped even if the server misfiles. (4) Band under prefers-reduced-motion stays as a still ring, not removed: the state would otherwise vanish. (5) BoardCard is new; TicketCard stays for the epics page. (6) Dead end: animate:flip on a display:contents wrapper does nothing, the keyed <li> in Board.svelte carries flip/crossfade. (7) fileReminder (10) is duplicated from tui in web_card.go. Not done / for the person: DoD 6 and 7 (dark/light look; CLI move slides the card) - I checked a live move reaches the page within 1.2 s headless but did not judge the look. Filter field and 'Needs me' in the header still do nothing on the board (YWGZM3).
- **2026-12-19 23:02 · Kinan** — critique round 1: card logic is mostly reused (gate.Actionable/OutputOwed, lane flags, ticketJSONAs), payload ok, DoD 1-5 and 8-13 hold, 6/7 for a person; live store is coalesced and drops answers for a changed repo/board (live.ts:174, earlier milestone, tested); no {@html} in board components; unknown lane gets '? <lane>'; Kanzo: only a generic writing-mode:vertical-rl in common, nothing copied. Send back for Go duplicates of TUI rules: (1) web_card.go bandOf copies tui snakeOf/claimInLease - move the rule to core, call it from both; (2) fileReminder + to-file count copy tui readyToFile - one core func; (3) meMatcher duplicates core/identity.IsMe - add a caching identity.Matcher in core/identity; (4) card as a struct web.Card in core/web, not map[string]any. Left for optimize: columns.ts unknown-lane fallback duplicates the server; session.ts STALE_MS copies session.StaleAfter. TS flag wording necessarily mirrors the TUI (spec Card table), not a finding.
- **2026-12-19 23:06 · Kinan** — critique round 1 fixed: snake rule now lane.BandOf + ticket.ClaimInLease (core), used by tui.snakeOf and web cardFlags; lane.ReadyToFile/FileReminder shared by tui readyToFile and web ToFile; identity.Matcher(dir) caches aliases (IsMe uses it) replaces web meMatcher; web.Card struct replaces map. TUI isMe left: it also matches m.me and tests inject myAliases, so not the same rule. Wire JSON unchanged, UI untouched, dist not rebuilt.
- **2026-12-19 23:09 · Kinan** — critique round 2 (b65e9bf3 only): all four round-1 findings closed. (1) band rule is lane.BandOf + ticket.ClaimInLease in core; tui.snakeOf and web cardFlags both call it, no bandOf/claimInLease copy left (grep code+docs+comments). (2) lane.ReadyToFile/FileReminder used by tui readyToFile and web ToFile; tui fileReminder is now only an alias of lane.FileReminder that its tests read, not a copy. (3) identity.Matcher replaces meMatcher, IsMe delegates to it; tui Model.isMe left as the implementer noted (m.me fallback + injected myAliases), accepted. (4) web.Card has the same 9 fields and json names as CardInfo in core/web/ui/src/entities/board/model/types.ts (Band '' | agent | review | human). The expired-claim case dropped from the cli TestBandOf is still covered by internal/tui/snake_test.go:110. go build ./... (no import cycle, core/lane -> core/ticket only), vet, go test of core/lane, ticket, identity, web, internal/tui, internal/cli all green in docker. Left for optimize as before: columns.ts unknown-lane fallback, session.ts STALE_MS.
- **2026-12-19 23:10 · Kinan** — optimize round 1: remove, no behaviour change intended in any item:
1. core/web/ui/src/entities/board/model/columns.ts:26-31 (the 'known' set and the loop pushing {unknown:true} lanes): dead. internal/cli/web_board.go:132 already builds lanes from set.Columns(statuses), which appends lane.Passthrough for every unknown status, and every key of b.Tickets is one of those lanes (web_card_test.go:77 proves 'nowhere' arrives as a lane with Unknown). Delete the loop; rewrite the columns.test.ts:39 case to feed a lane with unknown:true from the payload instead of a missing lane.
2. core/web/ui/src/entities/ticket/model/session.ts:5 STALE_MS copies core/session.StaleAfter (session.go:36). Decision: payload number, not a per-session bool - the strip re-dims on a 30 s timer with no disk change, so a server-computed bool would go stale. Add StaleAfterMS int64 json:"stale_after_ms" to web.Board (core/web/hub.go), set it to session.StaleAfter.Milliseconds() in web_board.go, add stale_after_ms: number to BoardData, pass it into sessionLines(sessions, staleMs, now) from SessionsStrip; delete STALE_MS.
3. internal/cli/web_card.go:31 settled() duplicates settledCount in internal/cli/tickets.go:528 (same package, same body). Delete settled, call settledCount.
4. web.Board.Me (core/web/hub.go 'Me') and b.Me = coreidentity.Current in web_board.go: nothing in ui/src reads data.me - cards use card.assignee_me. Delete the field, the assignment, me: string in types.ts and the assertion at web_card_test.go:80. If the needs-me filter (YWGZM3) wants it, it can read card.assignee_me.
5. web.Lane.Agentic (core/web/web.go) and agentic?: boolean in types.ts: never read by the page; 'unworked' comes from card.unworked. Delete both and the Agentic: line in webLane (web_source.go).
6. core/web/ui/src/entities/ticket/model/card.ts cut() and assignee.ts shortAssignee are the same code-point cut. Make shortAssignee return cut(name, ASSIGNEE_MAX) (or move cut into assignee.ts and import it in card.ts) - one implementation.
7. core/web/ui/src/shared/lib/keys.ts: boardKey repeats closesPanel's editable-target selector verbatim. One const EDITABLE used by both.
8. core/web/ui/src/pages/board/ui/BoardPage.svelte key(): nextBoard(data.boards, data.board === 'default' ? '' : data.board) - the ternary is redundant, nextBoard already maps '' to 'default' and indexOf('default') finds it; pass data.board. Mind that nextBoard returns '' for default either way.
9. entities/board/index.ts exports barColour (only colour.ts and its test, which imports ./colour.ts) and types Column, CardInfo, BoardMilestone; entities/ticket/index.ts exports SessionLine - none used outside their slice. Drop them from the barrels.
Left alone: roughAge vs shared/lib/time.ts age() genuinely differ (age has no minutes; 'quiet 25m' needs them). internal/tui/model.go:1010 'const fileReminder = lane.FileReminder' only serves filereminder_test.go - acceptable, or point the test at lane.FileReminder. Pre-existing duplicate: internal/tui/view.go:929 checklistProgress is a third copy of settledCount (not this ticket's). Per-card milestoneColours filter is O(cards x milestones), fine at 500 tickets.
- **2026-12-19 23:16 · Kinan** — optimize send-back done: dropped dead unknown-lane loop in columns.ts (TS test now feeds the server's unknown lane), STALE_MS replaced by payload stale_after_ms (core/session.StaleAfter), web_card.go uses settledCount, removed web.Board.Me and web.Lane.Agentic, shortAssignee = cut, one EDITABLE selector in keys.ts, nextBoard normalises 'default' itself, barrel exports barColour/Column/BoardMilestone/SessionLine dropped (CardInfo kept: card.test.ts imports it). Release note line updated. dist rebuilt with host node (vite build).
