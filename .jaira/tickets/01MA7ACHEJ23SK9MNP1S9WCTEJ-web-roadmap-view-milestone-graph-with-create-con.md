---
id: 01MA7ACHEJ23SK9MNP1S9WCTEJ
title: "Web Roadmap view: milestone graph with create, connect and edit"
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: The milestone roadmap of the TUI (key L) works in the browser.
context: |-
  TUI source: internal/tui/layer.go and layerdraw.go; design in docs/superpowers/specs/2026-10-13-milestone-layer-design.md. Milestones are bubbles filled by done/total with arrows to predecessors. Actions: create (n) or connect (c) at a [+], edit name/goal/predecessors (a new name renames everywhere), next free colour, remove from roadmap (x), open a bubble to list its tickets, show the board filtered to that milestone (b). Writes go through core/milestone Create, Edit, Rename. Draw as SVG.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: "The Roadmap view draws milestones as bubbles with fill by done/total and arrows for predecessors, same data as the TUI"
tags:
  - web
blocked-by:
  - 01MA7AARXF7HVE5QYNZXV5CF3Y
  - 01MA7AAWTXH4X07XHQEB4ZWKCM
related: []
commits: []
created-at: 2026-12-19T14:13:11Z
updated-at: 2026-12-21T17:46:35Z
updated-by: Kinan
claimed-by: DZQ75T-671070
claimed-at: 2026-12-21T17:46:26Z
outcome-what: "Roadmap view in the web board: the terminal's L milestone roadmap as SVG bubbles (fill by done/total, arrows, [+] targets) with create, connect, edit (name, goal, after), next colour, remove from roadmap, a ticket list per bubble and 'Show on board'. The TUI's milestone write compositions moved into core/milestone/roadmap.go (CreatePlaced, EditFields, Connect, NextColour, Unplace, Placement, Connectable); the TUI calls them, layer_test.go untouched. New hub routes GET roadmap, roadmap/connectable and POST/PATCH milestones... answered by internal/cli webSource."
outcome-why: "The TUI roadmap had no web counterpart, and its write rules lived inside the TUI. One extracted rule serves both screens, so a person at a [+] does the same thing on either, and layout, counts and member rows cannot differ."
outcome-resolves: "DoD 1-7 (8 is for a person to look at in both themes). Checked concurrency, error paths, unusual input and permissions; found and fixed that the loop and colour checks work on IDs while page URLs carry names (Connect, NextColour, Unplace now resolve the milestone first)."
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "folded the typed-name rule (trim, 'a milestone needs a name', NormalizeName) that lived three times - tui submitLayerForm, milestone.EditFields, cli roadmapName - into milestone.TypedName and dropped roadmapName; EditFields' predecessor check loop was ParseNames' loop again, now both call checkNames. Left: tui memberRow duplicates milestone.Member field for field (replacing it touches openMember and rejectref_test, outside this change's need); nil-slice-to-[] guards in Roadmap() are JSON shape, kept; UI reuses entities/board colour slots and has no second filter tokenizer, nothing removed there"
---

# Web Roadmap view: milestone graph with create, connect and edit

## Definition of Done

- [x] The Roadmap view draws milestones as bubbles with fill by done/total and arrows for predecessors, same data as the TUI
  proof: widgets/roadmap-graph/ui/RoadmapGraph.svelte; internal/cli/web_roadmap.go Roadmap(); TestWebRoadmapCreateConnectEditColourUnplace
- [x] Create, connect, edit (name, goal, predecessors, colour), rename and remove-from-roadmap work through core/milestone and show up in 'jaira milestone ls'
  proof: TestWebRoadmapCreateConnectEditColourUnplace (each write read back through 'jaira milestone ls --json'); core/milestone/roadmap_test.go
- [x] Opening a bubble lists its tickets; 'show on board' opens the board filtered to that milestone
  proof: pages/roadmap/ui/RoadmapPage.svelte detail drawer and onshow; pages/roadmap/model/show.test.ts
- [x] go test ./... -race green; dist committed; release note line added
  proof: go test ./... -race green, npm test 117 pass, dist rebuilt, core/release/notes/9WCTEJ.md
- [x] Every milestone write endpoint answers a refusal with its status and changes nothing: empty or invalid name 400, unknown milestone 404, taken name, predecessor loop, filed or ambiguous milestone 409; a goal with LF or CRLF is never written as two lines; one test per class
  proof: TestWebRoadmapRefusalsWriteNothing (400/404/409 classes, board unchanged); core/web TestRoadmapRefusalsKeepTheirStatus; TestWebRoadmapCreateConnectEditColourUnplace (CRLF goal flattened)
- [x] Layout, done/total and member rows come from the same core functions the TUI calls (milestone.Layout, link index), and the TUI's own layer writes call the extracted core/milestone functions, layer_test.go unchanged and green
  proof: internal/cli/web_roadmap.go Roadmap() uses milestone.Layout and link.Build; internal/tui/layer.go calls the core/milestone roadmap functions; internal/tui/layer_test.go untouched and go test ./internal/tui green
- [x] Empty roadmap shows only the far [+]; twin names show their label with ID; names and goals render as text, never as HTML
  proof: widgets/roadmap-graph/model/geometry.test.ts (empty roadmap offers only the far +); TestWebRoadmapTwinLabelsAndPlainText; RoadmapGraph.svelte renders text nodes, no @html
- [ ] seen by a person: the Roadmap view in the browser, dark and light theme, shows the same bubbles, fills and arrows as the TUI L view on the same board

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Read first: internal/tui/layer.go (submitLayerForm, createMilestone, renameMilestone, connectMilestone, connectable, nextMilestoneColour, removeFromLayer, memberRows, milestoneDone), internal/tui/layer_test.go, core/web/write.go writes()/writesWith(), internal/cli/web_write.go SetMilestones (lock, RecordError, webErr)
- [x] Base: git fetch. The board page and the ANSI-256 to hex helper (entities/board/model/colour.ts barColour) live on feat/2t196j (2T196J, Done) and are not in this branch's base yet. If origin/feat/web-board-ui-write-move-api-pwa contains origin/feat/2t196j, merge that base; otherwise merge origin/feat/2t196j. Reuse barColour; write no second colour table
- [x] Extract the TUI's milestone write compositions into core/milestone/roadmap.go, bodies moved not rewritten: CreatePlaced(name, goal, after), EditFields(id, name, goal, preds) (prechecks, then Rename, then goal+after, as submitLayerForm), Connect(id, after), NextColour(id), Unplace(id), Connectable(all, after) and Placement(all, kind, id). TUI calls them; layer_test.go stays green unchanged
- [x] core/milestone/roadmap_test.go: one test per function, incl. taken name refused (ExistsError), cycle refused (PredecessorError), twin names, unplace reattaches successors, NextColour skips used colours, EditFields that renames then fails leaves the rename and says so
- [x] core/web: RoadmapData type (bubbles, lanes, arrows from milestone.Grid with json tags; milestones[{id,name,label,colour,goal,after_labels,placed,done,total,members[{id,handle,title,where,place}]}]) and a Roadmap interface as a new Handle.Roadmap field (nil answers 404), so BoardSource and its test fakes stay untouched
- [x] core/web routes, registered before the /api/repos/{repo}/{rest...} catch-all: GET roadmap; GET roadmap/connectable?kind=right|below|far&id=; POST milestones {name,goal,after[]}; PATCH milestones/{id} {name,goal,after[]}; POST milestones/{id}/connect {after[]}; POST milestones/{id}/colour; POST milestones/{id}/unplace. Strict decode, push like writes(), answer the fresh roadmap plus push_error. hub tests with a fake: each route, 403 foreign Origin, 415 text/plain, 404 when Roadmap is nil
- [x] internal/cli webSource implements Roadmap: LoadAll + Layout + Labels; done/total and member rows from link.Build(...).Satisfied/Lookup exactly as the TUI milestoneDone/memberRows (lane name, logbook, archived, rejected, not on this board). Writes under w.begin() with w.s as lock and w.y as recorder; RecordError is success; NormalizeName and empty name 400, unknown milestone 404, ExistsError/PredecessorError/FiledError/AmbiguousError 409. Wire Roadmap: src in web_board.go
- [x] internal/cli web tests (web_write_test.go style): create, connect, edit with rename, next colour, unplace through HTTP, each then visible in 'jaira milestone ls --json' (DoD 2 proof); done/total counts a logbook-filed member as done like the TUI; goal with LF and CRLF refused or flattened, never written as two lines
- [x] UI entity: entities/milestone (types + api/roadmap.ts on shared/api/http): roadmap read, connectable read, the five writes
- [x] Pure geometry in pages/roadmap/model/geometry.ts: grid to SVG coordinates, [+] targets (right, below, far) and their placement as in TUI placement(), arrow paths (parent solid, extra dashed), fill width from done/total with TUI filledCells rule (never full before all done, never empty after one done). geometry.test.ts for empty roadmap, one lane, joins, cross-lane arrows, 0/0 and n/n
- [x] widgets/roadmap-graph: RoadmapGraph.svelte draws SVG bubbles (fill by done/total, colour via barColour per theme, name and done/total as text nodes, no {@html}), arrows with markers, [+] buttons, selection; scrolls for large boards; aria-labels on bubbles and [+]
- [x] features/edit-milestone: dialog form (create: name, goal; edit: name, goal, after), connect picker fed by the connectable endpoint, remove-from-roadmap confirm, next colour action; server refusal text shown in the dialog; after any write or refusal the page re-reads the roadmap (a rename can land while the rest is refused)
- [x] pages/roadmap/ui/RoadmapPage.svelte: read on open and on every live board event; keys local to the page (arrows, enter, e, c, x, n, Esc as the TUI layer); detail drawer lists the members, a member click opens the ticket panel (go({ticket})); 'Show on board' replaces the milestone: term of shell.filter with milestone:<label> (TUI setFilterTerm syntax) and goes to view board
- [x] Shared files stay additive: App.svelte one import plus one {:else if route.view === 'roadmap'} branch; keys.ts one global L binding to the roadmap with a keys.test.ts case; route.ts untouched ('roadmap' is already a view)
- [x] Release note core/release/notes/9WCTEJ.md: one '- ' line each for the Roadmap view and for the new milestone endpoints
- [x] Gates locally: gofmt -l on changed Go files, go vet ./..., docker run --rm -v $PWD:/src -w /src golang:1.27 go test ./... -race, GOOS=windows go build ./cmd/jaira, npm ci && npm run build && npm test in core/web/ui, git add -N core/web/ui/dist && git diff --exit-code -- core/web/ui/dist after commit, scripts/check-ticket-commits.sh
- [x] Commit: git checkout -- .jaira/lanes first; git add by path the code, core/web/ui/dist, the release note and .jaira/tickets/<this ticket>.md; subject names 9WCTEJ

## Progress
- **2026-12-21 17:08 · Kinan** — parent session: orca term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50. Dispatcher: no open decisions before plan — DoD fixes the shape to TUI parity of the L roadmap; milestone write endpoints (spec: 'rest of milestones... is planned') are a plan detail. Base: origin/feat/web-board-ui-write-move-api-pwa 40e36c0b.
- **2026-12-21 17:08 · Kinan** — dispatcher: ticked the planning option — the ticket has no plan, in-progress runs on the cheap tier, and the change spans new Go milestone write endpoints plus an SVG graph editor; pre-process (strong) writes the plan first.
- **2026-12-21 17:12 · Kinan** — pre-process reasoning: (1) Layout is computed server-side with milestone.Layout and sent as data, so the web and the TUI cannot draw different graphs; the page only maps grid cells to SVG. (2) The TUI's write compositions (create placed, edit with rename, connect, next colour, unplace, connectable) live in internal/tui/layer.go; they move into core/milestone/roadmap.go so TUI and web call one rule, as web_write.go already does for tickets via core/edit. (3) Roadmap is a new Handle field, not new methods on BoardSource or Writer, so existing fakes in core/web tests need no change. (4) The board page and barColour (ANSI-256 to hex) exist only on feat/2t196j (Done), not in this base: in-progress merges it first rather than copying a colour table. (5) 'Show on board' writes milestone:<label> into shell.filter and switches to the board view; the board actually narrowing by that term is YWGZM3's filter work (backlog). Milestone names are kebab (tag.Normalize), so the term needs no quoting. Concurrency: page writes go through webSource's mutex and the milestone file lock, so a CLI writing at the same time is serialised; permissions: the hub's existing Origin and Content-Type checks apply to the new routes and are tested.
- **2026-12-21 17:13 · Kinan** — teamlead: umbrella branch is now origin/feat/web-board (replaces feat/web-board-ui-write-move-api-pwa). At signoff: merge origin/feat/web-board into feat/9wctej, keep both sides, rebuild dist from source, rerun go test -race and npm test, push, send the sha to the teamlead.
- **2026-12-21 17:16 · Kinan** — Base: origin/feat/web-board (29f81f11) contains 2T196J, merged it (fast-forward from 40e36c0b). Extraction: core/milestone/roadmap.go. EditFields returns (ms, renamed, err) so the TUI can still reload after a rename that landed when the rest was refused; a RecordError comes back last, after everything else succeeded. SetGoal already flattens LF/CRLF with strings.Fields, so goal handling needs only a test.
- **2026-12-21 17:21 · Kinan** — Bug found by the refusal test: the loop check (CheckAfter) and colour skip work on IDs, and the page's URLs carry names. Connect/NextColour/Unplace now resolve the milestone first (core/milestone/roadmap.go); unit test TestRoadmapWritesTakeANameAsWellAnID. The TUI always passed IDs so it never showed. Go side done (core/milestone, core/web/roadmap.go, internal/cli/web_roadmap.go + tests); UI next.
- **2026-12-21 17:33 · Kinan** — Deviations: geometry lives in widgets/roadmap-graph/model (not pages/roadmap) because the widget draws with it and a widget must not import from a page. App.svelte got the import, the roadmap branch and a window keydown for the global L; keys.ts got globalKey (appended). The route.ts is untouched. Run in a real browser (chromium via playwright) on a scratch board: bubbles, fills, dashed extra arrow, dark theme, edit refusal (loop) shown in the dialog and nothing written, n at a [+] created a sibling. Item 8 stays open for a person: compare against the TUI L view on one board in both themes. Checked: concurrency (writes under webSource.mu plus the milestone file lock), error paths (rename that lands stays, page re-reads after any refusal; RecordError is success), unusual input (empty, invalid, twin and ambiguous names, CRLF goals, filed milestone), permissions (hub Origin/Content-Type guard applies to the new routes, tests).
- **2026-12-21 17:35 · Kinan** — critique round 1: internal/cli/web_roadmap.go Roadmap() copies the done count and the member where-switch of internal/tui/layer.go milestoneDone/memberRows line for line - move them into one core function (e.g. core/link or core/milestone, taking the index and lane set) and call it from both, which is what DoD 6 asks
core/web/ui/src/features/edit-milestone/ui/Modal.svelte hand-rolls a scrim, role=dialog, Escape and focus - pages/review/ui/ReviewPage.svelte already uses a native <dialog> with showModal(); use that and drop Modal.svelte
core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte key() redefines EDITABLE and the modifier/typing guard that shared/lib/keys.ts has - export the guard from keys.ts (one additive export) and reuse it
internal/cli/web_roadmap.go EditMilestone blank-name check is dead: EditFields already refuses a blank name with InputError (blank never equals cur.Name) - delete it
core/web/roadmap.go roadmapWrite calls h.repo a second time after h.roadmap resolved it - let h.roadmap return the Handle too
Left alone: the server-side layout and the core/milestone extraction (pre-process note 17:12 points 1-3), the name-resolve fix (note 17:21), geometry in widgets/roadmap-graph (note 17:33), show-on-board not narrowing yet (YWGZM3, note 17:12 point 5). App.svelte and keys.ts edits are small and additive, fine beside MF8HD1/095710/F1KZNF; route.ts untouched.
- **2026-12-21 17:41 · Kinan** — Critique round 1 fixed: (1) done count + member rows moved to milestone.Progress (core/milestone/roadmap.go), called by TUI milestoneDone/memberRows and web Roadmap(); (2) Modal.svelte dropped, RoadmapPage holds one native <dialog> (showModal in an effect, close event runs close(), focus first control per step); backdrop click no longer closes; (3) keys.ts exports keyTaken, used by boardKey, globalKey and RoadmapPage; (4) dead blank-name check in EditMilestone deleted; (5) h.roadmap returns the Handle, roadmapWrite no longer calls h.repo twice. Gates: gofmt, vet, go test -race, npm test, build green. DoD 8 still for a person; dialog swap not re-run in a real browser.
- **2026-12-21 17:42 · Kinan** — critique round 2: all five round-1 findings checked in 1d5dd8da and fixed - milestone.Progress shared by TUI milestoneDone/memberRows and web Roadmap() (no import cycle; layer_test.go untouched); Modal.svelte gone, one native <dialog> in RoadmapPage, close() idempotent so close event + button double call is harmless; keyTaken exported from keys.ts and used by boardKey, globalKey, RoadmapPage; dead blank-name check removed; h.roadmap returns the Handle. Nothing new raised (later pass reads only the repair).
