---
id: 01MA7AB8GXSNJW09K8SDMF8HD1
title: "Web detail panel, read view: everything the TUI detail shows"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "Opening a card shows a right-hand panel with all the information of the TUI detail and sign-off screens, in Kanzo's panel style."
context: |-
  TUI source: internal/tui/view.go:detailBody and internal/tui/signoff.go. The panel (resizable edge, wide toggle, URL hash holds the open ticket) shows: id and lane (with 'waiting on your answer / sign-off'), assignee, creator, when, executed-by, tier, mode, tags; goal, context, done-when, blocked by (with chain), follows, waiting on, question; Outcome (what, why, resolves); Review (summary, gaps, verdict, check) with gaps coloured blocker/edge/limit/elsewhere; lane-declared fields incl. owed ones; commits with git stat; the 'before this can start' missing list; Plan, DoD and After-done checklists with proofs; the notes (older ones folded) rendered as markdown (marked + dompurify are already deps); links window (core/link/link.go:Build) incl. logbook and archive.
  Read-only here; editing is the next ticket.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: The panel shows every section listed in the context for a ticket; empty sections are hidden
tags:
  - web
blocked-by:
  - 01MA7AAWTXH4X07XHQEB4ZWKCM
related: []
commits: []
created-at: 2026-12-19T14:12:29Z
updated-at: 2026-12-19T23:09:46Z
updated-by: Kinan
claimed-by: DZQ75T-948164
claimed-at: 2026-12-19T22:44:43Z
outcome-what: "The web ticket panel shows every section of the TUI detail and sign-off screens (owed lane fields, gap colours, commits with git stat, checklists with proofs, markdown notes folded after five, links incl. logbook and archive), with wide toggle, y/j/k/b/l keys, Esc and hash state; GET tickets/{id} gains a panel key; the TUI helpers (git stat, lane fields, missing, body stripping) moved to core and both screens call them."
outcome-why: "The page had only a thin read-only ticket view, so a person could not see from the web what the TUI detail tells: what was done, what is owed, what the review found, where it stands."
outcome-resolves: "DoD 1-9 of MF8HD1; DoD 10 (seen by a person, dark and light theme) is left for acceptance."
review-summary: none
round: 3
back-from: optimize
back-by: lane
back-count: 1
review-gaps: "optimize round 1, sent back with 6 removals: (1) core/ticket/bodyview.go:53 StripNotes re-implements the Progress-section bounds a third time beside AppendNote (body.go:97) and Notes (body.go:165) - share one unexported span helper; (2) PanelSlot.svelte else-branch <h2>{ticket?.title ?? 'Ticket not on this board'}</h2> and .body h2 are orphaned (sole caller App.svelte always passes children), and onwide?/wide=false/{#if onwide} are optional for no caller - make them required; (3) TicketPanel.svelte:187-188 ticket.follows.slice(-6) twice where handleOf exists (entities/ticket/model/handle.ts); (4) entities/ticket/index.ts:7 re-exports PanelData and LinkRef that nothing imports; (5) TicketPanel value-or-owed-by row markup copied 5x (goal, outcome, review x2, lane fields) - one snippet; (6) internal/cli/web_panel.go:19-22 note loop is a copy of web_source.go:332-334 - one webNotes(body) helper. Left: NoteItem double startsWith('0001') (trivial), --flag-* tokens equal to --gap-* (semantic names, keep), editTicketFile test helper (no existing raw-frontmatter editor), boardIndex per Detail call (same cost as board load, runs on open/change only), loadPanel forwarder. Tests not rerun: no code changed in this lane."
---

# Web detail panel, read view: everything the TUI detail shows

## Definition of Done

- [x] The panel shows every section listed in the context for a ticket; empty sections are hidden
  proof: core/web/ui/src/widgets/ticket-panel/ui/TicketPanel.svelte (every section behind an {#if}); internal/cli/web_panel_test.go TestWebDetailCarriesThePanel
- [x] Notes and body render as sanitized markdown; older notes are folded; review gaps use the four blocker/edge/limit/elsewhere colours
  proof: TicketPanel.svelte renderMarkdown for body+notes, SHOWN=5 fold; core/web/ui/src/shared/lib/gaps.test.ts; --gap-* tokens in app/styles.css
- [x] Checklists show state and proof per item; commits show the git stat; the missing-before-start list shows
  proof: TicketPanel.svelte checks snippet (marker+proof), Commits <pre class=stat>, Before this can start; web_panel_test.go stat+missing
- [x] Links view lists linked tickets incl. logbook and archive; blocker chain can be followed; copy-id (y) copies the full id; j/k go to next and previous ticket
  proof: TicketPanel.svelte links section + blockers(); entities/ticket/model/full.test.ts; neighbour.test.ts; keys.test.ts panelKey; links logbook/archive in TestWebDetailCarriesThePanel
- [x] Panel is resizable, has a wide toggle, closes with Esc, and its state lives in the URL hash; go test ./... -race green; dist committed
  proof: PanelSlot.svelte grip + wide button; route.ts wide=1 + route.test.ts; keys.ts closesPanel; go test -race ./... green; dist rebuilt
- [x] edge inputs render without breaking the panel: a ticket with only a title (every optional section hidden); 200+ notes (folded); raw HTML, <script> and javascript: links in body, notes, context and gaps (escaped or stripped); CRLF bodies; blocked_by holding a pull request ref or a handle that matches no ticket (shown as text, not a link); a foreign commit repo@sha and a failing git stat (sha list fallback)
  proof: gaps.test.ts, full.test.ts (PR ref, unknown handle as text), loader.test.ts; web_panel_test.go bare ticket + foreign sha + failing stat; Svelte text interpolation escapes context/gaps, renderMarkdown escapes raw HTML
- [x] a ticket id in the hash that is on the ref, in the logbook or in the archive opens read-only with its place; an unknown id shows 'not found' in the panel; a repo that cannot be opened shows its error; nothing throws
  proof: loader.ts notFound/error states + TicketPanel.svelte not-found/error branches; placeOf in full.ts; browser-checked NOSUCH shows not found
- [x] concurrency: a live change event for the repo refetches the open ticket; an answer that arrives after the user went on (fast j/k) is dropped, so the panel never shows a ticket other than the one in the hash
  proof: App.svelte $effect on live.data refetches; entities/ticket/model/loader.ts seq drop + loader.test.ts 'answer after the user went on is dropped'
- [x] GET /api/repos/{repo}/tickets/{id} keeps every jaira show --json key unchanged and adds one key, panel; the TUI detail and sign-off screens call the same moved core helpers (git stat, lane fields, missing, body stripping); the spec's API row says so
  proof: internal/cli/web_panel_test.go TestWebDetailCarriesThePanel (every show key + panel); core/gitrepo/stat.go, core/gate/lanefields.go, core/ticket/bodyview.go called by internal/tui; spec API row
- [ ] seen by a person: the panel in a browser in dark and light theme: the sections read like the TUI detail, the gap colours are distinguishable, the grip resizes, wide covers the board, Esc closes, a reload reopens the same ticket

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] move the TUI detail helpers into core, behaviour unchanged, TUI calls them: gitStat.of -> core/gitrepo.Stat(root, shas); laneFields+fieldsWithTheirOwnRow -> core/gate.LaneFields(set, t, owed); missing -> core/gate.Missing(t); dropLeadingTitle, stripChecklistSections -> core/ticket; existing TUI tests stay green
- [x] failing Go test in internal/cli web hub tests: GET /api/repos/{repo}/tickets/{id} answers every jaira show --json key plus panel{notes, rest, waiting, owed, sources, lane_fields, missing, commits{shas, source, stat}, links{<kind>:[...]}} for a ticket with an owed field, commits (one foreign), blocked_by into the logbook and the archive, and a Progress section
- [x] implement webSource.Detail panel: ticket.Notes for notes; rest = body minus the title, checklists and Progress; waiting = answer|sign-off from the lane's RequiresQuestion/RequiresHumanExit; owed/sources from gate.OwedBy/DeclaredBy; commits = gate.Env DeriveCommits union MergeCommits + CommitsSource + gitrepo.Stat (stat empty on error); links = linksJSON groups from boardIndex(store).Relations; reuse the gate.Env web_move.go builds
- [x] update the spec API row for GET tickets/{id} (the panel key) in docs/superpowers/specs/2026-12-19-web-board-design.md
- [x] UI pure helpers with node tests: shared/lib/gaps.ts (line -> blocker|edge|limit|elsewhere, unmarked = edge); route.ts wide=1 param (parse/format, opening wide does not push history); shared/lib/neighbour.ts (next/prev id in the ticket's lane from board tickets, ends clamp); panel key guard reusing closesPanel's text-field check
- [x] entities/ticket: FullTicket type + fetchFull(repo, id) on /api/repos/{repo}/tickets/{id}; request token so a stale answer is dropped; refetch on the store's change event for that repo
- [x] widgets/ticket-panel/TicketPanel.svelte: header (handle, lane + waiting flag, place for ref/logbook/archive), meta rows, goal/context/done-when, blocked-by (links, PR refs and unknown handles as text), follows, waiting on (only in a parking lane), question, Outcome, Review with gap classes (label + colour), Lane fields with 'owed by <lane>', Commits stat in <pre> (sha list fallback), 'Before this can start' list, Plan/DoD/After-done checklists with state marker and proof, rest + notes via renderMarkdown (newest 5, older folded), Links grouped by kind; every section hidden when empty
- [x] PanelSlot: wide toggle button in the bar (aria-pressed), wide covers the main area; App.svelte renders TicketPanel as PanelSlot children; keys y (clipboard full id + 'copied'), j/k (neighbour via go({ticket}) replace), b (first non-PR blocker, repeat follows), l (scroll to Links), not while a text field has focus; not-found and repo-error states in the panel
- [x] theme tokens for the four gap classes and the waiting flags in app/styles.css, dark and light; no Kanzo code, CSS or icons (layout taken from docs/img/task-*.jpg only)
- [x] release note core/release/notes/MF8HD1.md: one line per user-visible change (panel opens from a card with every TUI detail section; y/j/k/b/l keys; wide toggle)
- [x] build dist via docker node image (npm ci && npm run build && npm test in core/web/ui), commit dist; docker go test ./... -race and go vet green
- [x] tick DoD 1-9 with proofs (file:line or test name); leave DoD 10 (seen by a person) for acceptance

## Progress
- **2026-12-19 20:13 · Kinan** — branch feat/mf8hd1 starts from feat/web-board-ui-write-move-api-pwa (the merged web-board milestone: HQD6AT, 4ZWKCM, V5CF3Y, 1N76JV, 94ZZ46, 0HX4Q1). If that branch is sent back, rebase this one.
- **2026-12-19 20:15 · Kinan** — pre-process: open decisions checked, none left. Each one closed by a source:
1. Wide toggle: the Kanzo task screenshot has an expand button in the panel bar. Wide = the panel covers the whole main area, like the TUI full-screen detail. Narrow = the width the grip sets (layout.panelW, 320px to 60% of the window).
2. URL hash: the context says the hash holds the open ticket (route.ts already has ticket=). wide=1 goes in the hash too, so the stricter reading of DoD 5 holds. The width stays in localStorage (jaira-panel-w), as before.
3. Older notes folded: newest 5 shown, a button shows the rest. Same as the SHOWN=5 the epic portal's TicketDetails.svelte already uses.
4. j/k: the next or previous ticket in the same lane, in board order (updated_at newest first, D7). This is TUI moveCard. Read from live.data.tickets[lane], not from the board view's cursor.
5. Blocker chain: each blocked-by handle is a link that opens that ticket in the panel. b opens the first blocker that is not a pull request; pressing b again follows the chain (TUI model.go case b).
6. Links view: a Links section in the panel (the spec drawer lists links), grouped like jaira links --json (core/link Relations, logbook and archive included). l scrolls to it.
7. Commits: the derived and recorded union with its source label, as in the TUI sign-off screen (signoff.go). The TUI detail shows recorded only; the union is the superset.
8. Gap colours: from .jaira/lanes/review.md. The class is the word after 'note:' (blocker, edge, limit, elsewhere). An unmarked line counts as edge. Each class shows a text label beside its colour, never colour alone (spec card rule).
9. Read-only: no action buttons. Editing is the next ticket.
Seam to 2T196J (board view, planned in parallel): the card click or enter calls go({ticket: id}) and highlights route.ticket. Nothing else. This ticket changes only the PanelSlot block of App.svelte; 2T196J replaces the view === 'board' block.
Data: the panel reads GET /api/repos/{repo}/tickets/{id}. That answer gains one key, panel. The jaira show --json keys stay unchanged (version is the precedent). The TUI helpers move into core so the TUI and the web share one path: gitStat to core/gitrepo, laneFields and missing to core/gate, dropLeadingTitle and stripChecklistSections to core/ticket.
- **2026-12-19 22:58 · Kinan** — in-progress: no board view or cards exist in the UI yet (board page is a lane-count list), so the panel opens only from the address ?ticket=<id>; a card click is the board ticket's job. Panel loader refetches on live.data replacement (one board load per repo change event), no extra SSE hook needed. The start repo of 'jaira web' is hidden from the repo list, so browser-checking a worktree board needs another listed repo. Panel notes/body are markdown; goal, context, gaps, outcome are plain text (Svelte escapes), like the TUI. StripChecklistSections swallows prose between the DoD list and the next heading (TUI behaviour, kept). Checked: concurrency (stale answer dropped, tested), error paths (stat failure -> sha list, 404/other error states), unusual input (bare ticket, CRLF in gaps, PR ref/unknown handle, foreign sha), permissions (no new write path; reads only, git gets only IsSHA ids).
- **2026-12-19 22:59 · Kinan** — critique round 1: core/gate/lanefields.go:87 gate.Missing is a line-for-line copy of the pre-existing core/validate/validate.go:347 missing() (goal, definition-of-done via HasDoD, context, assignee): the move out of internal/tui left two copies in core instead of one. Export validate.Missing, delete gate.Missing, and call validate.Missing from internal/tui/view.go:753, internal/tui/checklist_test.go:168 and internal/cli/web_panel.go:368 (validate imports neither gate nor tui, so no cycle); update the spec API row in docs/superpowers/specs/2026-12-19-web-board-design.md to name validate.Missing.
Let stand, no finding: LaneFields/Stat/body stripping moved with no copy left in internal/tui; panel key is additive and reuses linksJSON, edit.DeriveCommits+MergeCommits as signoff.go does; only rest and notes reach {@html}, both through the existing renderMarkdown (escape + DOMPurify), everything else is Svelte text; wide=1 only with a ticket, Esc/keys share the TAKEN guard; gaps.ts is new UI logic (the TUI colours no gaps) so it is no second copy; no Kanzo code or CSS copied (its panel is a fixed .panel-edge design with other tokens).
- **2026-12-19 23:02 · Kinan** — critique fix: exported validate.Missing, deleted gate.Missing copy; tui view.go, tui checklist_test.go, cli web_panel.go and the web-board spec API row now use validate.Missing. gofmt, vet, test -race clean.
- **2026-12-19 23:03 · Kinan** — critique round 2 (81cdd376 only): round-1 finding closed. validate.Missing body is identical to the deleted gate.Missing (goal, HasDoD, context, assignee, same order); git grep finds no gate.Missing or lowercase validate.missing outside .jaira history; spec row and web_panel.go comment name validate.Missing; strings still used in gate/lanefields.go; go build ./..., vet and test of validate/gate/tui/cli green in docker, so no import cycle. Only loss: the deleted copy's why-comment on HasDoD; TestChecklistCountsAsADefinitionOfDone pins that behaviour, not a finding.
- **2026-12-19 23:06 · Kinan** — optimize: send-back, no behaviour change in any item. Do: (1) core/ticket/bodyview.go StripNotes duplicates the Progress-section bounds logic of AppendNote (body.go:97) and Notes (body.go:165): extract one unexported helper returning the section's start/end and use it in Notes and StripNotes. (2) core/web/ui/src/widgets/panel-slot/ui/PanelSlot.svelte: delete the {:else}<h2> fallback and the .body h2 rule (App.svelte always passes children now), make children, wide and onwide required and drop the {#if onwide} guard. (3) TicketPanel.svelte:187-188 use handleOf(ticket.follows) instead of .slice(-6). (4) entities/ticket/index.ts: drop PanelData and LinkRef from the type re-export (no importer). (5) TicketPanel.svelte: one snippet for the value / (source) / 'owed by X' row, used by goal, outcome, review summary+verdict+check and lane fields. (6) internal/cli/web_panel.go:19-22 and web_source.go:332-334 build the same []web.Note from ticket.Notes: one helper. Rebuild dist after the UI edits; go test -race and the ui node tests must stay green.
- **2026-12-19 23:09 · Kinan** — optimize send-back done: noteSpan helper shared by AppendNote/Notes/StripNotes; PanelSlot else-branch, .body h2 and optional wide/onwide/children removed; handleOf (now exported from entities/ticket) replaces slice(-6); PanelData/LinkRef re-exports dropped; one val snippet replaces 5 value-or-owed rows (goal wrapped in p.text, so owed-goal loses default p margin); webNotes helper in web_source.go. dist rebuilt via node:22 docker as uid 1000. gofmt, vet, go test -race, npm test clean.
