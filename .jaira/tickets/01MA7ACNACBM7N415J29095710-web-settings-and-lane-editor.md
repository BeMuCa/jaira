---
id: 01MA7ACNACBM7N415J29095710
title: Web settings and lane editor
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: The TUI settings screen (S) and lane settings are available in the browser.
context: |-
  TUI source: internal/tui/settings.go, lanes.go, defaultboard.go. Settings: default board, logbook days, agents per ticket (dispatch lanes|worker), chat model, notes language, plus web-only theme and notifications. Lane screen: select, reorder (H/L), remove (x), add from the catalogue, new lane (n), edit the lane file in a textarea (E in the TUI), publish (p), refresh a drifted lane (R), adopt a shared lane (a). Writes go through core/settings and core/lane.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: A Settings page edits every setting the TUI settings screen edits and persists it the same way (core/settings)
tags:
  - web
blocked-by:
  - 01MA7AAWTXH4X07XHQEB4ZWKCM
related: []
commits: []
created-at: 2026-12-19T14:13:15Z
updated-at: 2026-12-21T20:16:08Z
updated-by: Kinan
claimed-by: DZQ75T-2864912
claimed-at: 2026-12-21T19:46:46Z
question: ""
outcome-what: "Web Settings page (sidebar or S) editing logbook days, agents per ticket, chat model, notes language, default board and theme, plus a lane editor on it: reorder, remove, add from catalogue, new lane, edit the lane file as text with parse errors under the textarea, publish, refresh drifted, adopt shared. New API GET/PATCH /settings and /lane-editor/* (core/web/config.go, internal/cli/web_config.go) calling core/settings and core/lane; the TUI's lane-edit helpers moved to core/lane/edit.go and shared."
outcome-why: "The TUI settings screen and lane screen had no browser counterpart, so the web board could not change settings or lanes. One write path (core/settings, core/lane) keeps the page, the TUI and 'jaira lanes' in agreement."
outcome-resolves: "DoD 1-7 met with tests (internal/cli/web_config_test.go); item 8 (seen by a person: Settings page and lane editor in a browser, light and dark) left open for a person; I looked at both themes in headless Chromium. Checked: concurrency (all writes under webSource.mu, stale lane save is 409 by sha256 version; a concurrent CLI writer is not locked out, same as the other web writes), error paths (all validation before any write, lane file via atomic write, new-lane O_EXCL and removal of a half-written file), unusual input (empty, broken YAML, >1 MiB, CRLF, placeholder id, path-like ids), permissions (client sends ids only, resolved against lane.Load/Installable/Shared; loopback and JSON-only guard unchanged)."
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "replaced the local oneOf helper in internal/cli/web_config.go with slices.Contains (stdlib, used across core) and named the dispatch choices once (dispatchChoices) instead of three literals. Left: AddLane's installable() pre-check beside lane.Add's own loop (needed to answer 404 vs 409; lane.Add returns plain errors); error-string match to 409 in RemoveLane/PublishLane (same as internal/cli/lanes.go); the TUI helpers moved to core/lane/edit.go are a move, not a copy - tui callers use them; parseDays repeats its error text twice in settings.ts (cosmetic)."
---

# Web settings and lane editor

## Definition of Done

- [x] A Settings page edits every setting the TUI settings screen edits and persists it the same way (core/settings)
  proof: internal/cli/web_config.go PatchSettings (settings.Update, SetBoardChatModel, SaveDefaultBoard); TestWebSettingsRoundTripAndKeepOtherKeys, TestWebDefaultBoardSettingRoundTrip
- [x] A lane editor lists the board's lanes and supports reorder, remove, add from catalogue, create, edit the lane file in a textarea with validation errors shown, publish, refresh a drifted lane, adopt a shared lane
  proof: widgets/lane-editor/ui/LaneEditor.svelte; internal/cli/web_config.go; TestWebLaneActionsAgreeWithTheCLI, TestWebLaneEditWritesThroughToTheCatalogueAndRefreshPullsBack, TestWebAdoptASharedLane, TestWebNewLaneRules
- [x] Changes show on the board immediately and 'jaira lanes' agrees; go test ./... -race green; dist committed; release note line added
  proof: go test ./... -race green; onwrite -> live.refresh(); TestWebLaneActionsAgreeWithTheCLI compares jaira lanes --json; dist rebuilt; core/release/notes/095710.md
- [x] class: every web lane/settings write takes ids, never paths, from the client — a lane id, shared folder or file is resolved server-side against lane.Load / lane.Installable / lane.Shared, and '../x', an unknown id or an unknown folder is 400/404 with nothing written; one test per endpoint
  proof: TestWebLaneEndpointsTakeIDsNeverPaths: every endpoint 404 on ../x, encoded paths, unknown id/folder, snapshot unchanged
- [x] a lane file save that does not parse (empty, broken frontmatter, over 1 MiB, placeholder id, id moved onto another lane's id) is refused with the error shown under the textarea and the file byte-identical; CRLF line endings save and load like LF; a save against a stale version is 409; tests for each
  proof: TestWebLaneFileSaveRefusalsLeaveTheFileAlone, TestWebLaneFileCRLFSavesAndLoadsLikeLF, TestWebNewLaneRules; SaveLaneFile/checkLane in internal/cli/web_config.go
- [x] settings PATCH refuses a negative, non-numeric or >9999 logbook_days, an unknown dispatch, and unknown keys (400) and writes through settings.Update so other keys of settings.json survive; remove of a lane holding tickets and a move past either end are refused as the CLI refuses them (409); tests for each
  proof: TestWebSettingsRefusalsWriteNothing, TestWebSettingsRoundTripAndKeepOtherKeys, TestWebLaneRemoveRefusesALaneHoldingTickets, TestWebLaneActionsAgreeWithTheCLI (move past ends 409)
- [x] acceptance rule: refusing a lane save is better than writing a lane file the board cannot load
  proof: internal/cli/web_config.go SaveLaneFile/NewLane parse before any write; id kept; file byte-identical on refusal (snapshot assertions)
- [ ] seen by a person: the Settings page and the lane editor in a browser (jaira web), light and dark — every row and lane action works and a refusal shows its message

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] move the TUI's shared lane-edit helpers out of internal/tui/lanes.go into core/lane (catalogueNewLane, writeThrough, catalogueTwin, placeholderID, isBuiltinID, and the builtin-override export of editLane) as exported funcs; TUI calls them unchanged in behaviour; internal/tui tests stay green, helper tests move to core/lane
- [x] core/web: add a Config interface beside Writer (web/config.go) and a Config field on Handle; settings + lane-editor routes registered in a new configRoutes(mux) called from the hub; every write goes through the existing writes rules (JSON content type, decode strict, 1 MiB, ErrInvalid/NotFound/Conflict -> 400/404/409)
- [x] internal/cli/web_config.go: webSource implements Config by calling core/settings and core/lane only (same calls the TUI screens make, no rule of its own); openWebRepo sets Config: src
- [x] GET/PATCH /api/repos/{repo}/settings: logbook_days (0..9999), dispatch (lanes|worker), chat_model (board's .jaira/chat-model; one of settings.ChatModelChoices or none; answer also carries effective model + source), language (LanguageChoices or none), default_board {lanes[], options[]} via LoadDefaultBoard/SaveDefaultBoard + Validate warnings; writes via settings.Update / SetBoardChatModel; failing test first per field
- [x] lane-editor API under /api/repos/{repo}/lane-editor (not /lanes: legacy GET lanes keeps its shape): GET -> board lanes {id,name,source board|catalogue|builtin, drifted}, available (lane.Installable), shared (lane.Shared incl. prompt + creator) and warnings, template; POST lanes {id} add; DELETE lanes/{id}; POST lanes/{id}/move {delta}; POST lanes/{id}/publish; POST lanes/{id}/refresh; POST adopt {folder,id,overwrite}
- [x] lane file edit: GET lane-editor/lanes/{id}/file -> {content, version(sha256 of bytes), path, builtin}; PUT {content, version}: lane.Parse first (400 with the parse error, nothing written), id change onto an id the board already has -> 409, stale version -> 409, builtin -> catalogue override as TUI E does, project file -> write + core/lane writeThrough to its catalogue twin; answer carries lane.Load warnings for the board and the write-through message
- [x] create: POST lane-editor/new {content}: parse, refuse placeholder id and an id already on the board (409), write ProjectLanesDir/<id>.md with O_EXCL, then core/lane catalogue copy (never overwrite); answer as for PUT
- [x] Go tests in internal/cli/web_config_test.go over the hub: each settings field round-trips and 'jaira' reads the same value back; each lane action then 'jaira lanes' output agrees; edge tests listed in the DoD; go test ./... -race via docker golang
- [x] UI api: entities/lane/api/editor.ts and features/edit-settings/api (new files) typed to the answers above, plus pure helpers with node tests (e.g. version/conflict handling, choice stepping)
- [x] UI: pages/settings (SettingsPage.svelte): rows for logbook days, agents per ticket, chat model, notes language, default board (lane + option checkboxes), theme (props mode/onmode from App, reuses setMode) — notifications stay the header bell of JJMYP0; each row shows its server error under it
- [x] UI: widgets/lane-editor: lane list with up/down reorder, remove (confirm), add from catalogue, new lane (textarea prefilled with template), edit file textarea with parse error + warnings shown, publish, refresh on drifted lanes, shared lanes with prompt shown before Adopt and an overwrite confirm on collision; states loading/empty/error; note when a named board is selected that the editor edits the default board's lanes
- [x] shared files, additive only: App.svelte one import + one {:else if route.view === 'settings'} branch + one window keydown for S; keys.ts one opensSettings predicate with a test (ignores inputs like closesPanel); route.ts unchanged ('settings' is already a view); after every write the page re-reads the board (lane dirs are watched, settings.json and ~/.jaira/lanes are not)
- [x] docs: amend docs/superpowers/specs/2026-12-19-web-board-design.md — settings row lists the fields, add the lane-editor endpoints, drop 'Editing lane definitions in the page' from out of scope (this ticket decides it)
- [x] npm test + npm run build in core/web/ui, commit dist; core/release/notes/095710.md one-line notes; gofmt only changed files

## Progress
- **2026-12-21 16:17 · Kinan** — parent session: term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50
- **2026-12-21 16:17 · Kinan** — question: 095710 base branch: feat/095710 sits on origin/master 16e8bd45, but master has none of the web board — 4ZWKCM (UI shell, this ticket's blocker), HQD6AT, V5CF3Y, 94ZZ46 live only on origin/feat/web-board-ui-write-move-api-pwa (40e36c0b), the milestone branch 2T196J/MF8HD1 also branch from. Settings/lane editor cannot be built without the shell.
1. (Recommended) Rebase feat/095710 onto origin/feat/web-board-ui-write-move-api-pwa (branch has no commits yet, so it is a plain reset) — same base as 2T196J/MF8HD1, merges back like the others.
2. Stay on origin/master and build without the shell (would duplicate the shell; not workable).
Open design decisions: none — the ticket context lists every setting and lane-editor action, the spec settles theme as client-side.
- **2026-12-21 16:17 · Kinan** — decision (teamlead): base is origin/feat/web-board-ui-write-move-api-pwa (40e36c0b), the web-board milestone branch, same as 2T196J/MF8HD1 — not master. feat/095710 reset onto it before any work.
- **2026-12-21 16:17 · Kinan** — dispatcher: ticked the planning option — two DoD items span a Settings page, a lane editor with eight actions, new settings/lanes API endpoints and dist; the cheap-tier in-progress lane gets a strong-tier plan first.
- **2026-12-21 16:21 · Kinan** — pre-process: plan reasoning. (1) Spec 2026-12-19-web-board-design.md lists 'Editing lane definitions in the page' as out of scope and its settings row names only default board + logbook days; this ticket's DoD (same day, explicit) asks for both, so the ticket wins and plan step 13 amends the spec. (2) Notifications are NOT on the Settings page: JJMYP0 DoD 5 (decision Kinan 2026-12-21) puts the toggle as a bell in the header. Theme already toggles in the sidebar (app/model/theme setMode); the Settings page reuses it via props. (3) Settings = what internal/tui/settings.go edits: logbook days, dispatch, chat model (board file .jaira/chat-model), notes language, plus the Default board screen (lane.LoadDefaultBoard/SaveDefaultBoard). The 'Lanes' row is the lane editor. (4) Lane edits work on the default board's lane dir only (lane.Add/Remove/MoveLane use ProjectLanesDir) — same as the TUI; the page says so when a named board is selected. (5) The TUI's write-through/catalogue helpers live in internal/tui/lanes.go; core/web cannot reuse them there, so step 1 moves them to core/lane (one write path, per spec). (6) Implementation follows the Writer pattern: interface in core/web, impl on webSource in internal/cli. Path prefix lane-editor, because legacy GET /api/repos/{repo}/lanes must keep its shape. (7) Board refresh: lane dirs are watched by the hub, but settings.json and ~/.jaira/lanes are not, so the page re-reads the board after each write. (8) Skipped: deleting a catalogue-only lane file (TUI x on an available lane) — not in the DoD. (9) Shared files with 2T196J/MF8HD1: App.svelte one branch + one key handler, keys.ts one predicate; route.ts already has the 'settings' view.
- **2026-12-21 17:13 · Kinan** — teamlead: umbrella branch is now origin/feat/web-board (replaces feat/web-board-ui-write-move-api-pwa, same history). At signoff: merge origin/feat/web-board into feat/095710, resolve keeping both sides, rebuild dist from source (never hand-merge dist), rerun go test -race and npm test, push, send the sha to the teamlead.
- **2026-12-21 19:46 · Kinan** — dispatcher: pre-process done, in-progress worker never ran; fast-forwarded feat/095710 to origin/feat/web-board per teamlead, starting fresh sonnet in-progress worker
- **2026-12-21 19:57 · Kinan** — in-progress: Go side done and green (core/lane/edit.go helpers moved from tui; core/web/config.go; internal/cli/web_config.go + tests). Decisions: DoD item 6 says a move past either end is refused as the CLI refuses, but the CLI treats it as a no-op; I follow the DoD number (409) since the page disables the arrows anyway. A lane save that changes the lane's id is refused 409 even onto a free id (order file, tickets and 'lanes remove' find a lane by id; acceptance rule: refuse over writing a file the board mishandles). Literal ../ in the URL path is cleaned by the mux (307) before any handler; encoded %2F reaches the handler and 404s. UI in progress: settings page + widgets/lane-editor.
- **2026-12-21 20:05 · Kinan** — default board on the page is resolved against the offer (lane.Load("")), not the board's lanes as the TUI screen does: against the board's own file lanes every built-in's default read as unticked, so a first Save would silently narrow nothing but showed a lie. Not fixed in the TUI (out of scope). Not done: deleting a catalogue-only lane file (TUI x on an available lane), per plan note 8.
- **2026-12-21 20:07 · Kinan** — critique round 1: internal/cli/web_config.go:31-33,95 adds its own chat-model regex (modelWord, 1-64 chars, no trim) beside core/settings/settings.go:254 modelName, the rule BoardChatModel reads the file back with; two rules for one value can drift (a 65-char id saves in the TUI file but is refused here) — export the core/settings check (e.g. settings.ValidModel(v) bool wrapping modelName) or make SetBoardChatModel refuse a non-model name, call it from PatchSettings, drop modelWord and the regexp import
core/web/ui/src/shared/lib/keys.ts:43-45 adds opensSettings as a second every-page key predicate beside globalKey (keys.ts:38, whose comment already says it is the keys that work on every page), and App.svelte:88 grows a nested ternary to call both — extend globalKey to return 'roadmap' | 'settings' | null (L and S), make App.svelte one call (const v = globalKey(e); if (v) { e.preventDefault(); pick(v); }), drop opensSettings and fold its test into the globalKey test; rebuild dist
Let stand: lane.Remove/Publish error-string match to 409 (same as internal/cli/lanes.go:177); config route helper mirrors roadmapRead in core/web/roadmap.go; web editTarget does not reuse lane.OverridePath on purpose (GET must not export); theme on both sidebar and Settings page per pre-process note (2); default board resolved against lane.Load("") per note 20:05; move-past-end 409 and id-change 409 per in-progress note 19:57.
- **2026-12-21 20:12 · Kinan** — in-progress round 2: critique findings fixed. settings.ValidModel (core/settings, wraps modelName, refuses untrimmed) replaces modelWord regex in web_config.go; opensSettings folded into globalKey ('roadmap'|'settings'|null), App.svelte one call; dist rebuilt.
- **2026-12-21 20:13 · Kinan** — critique round 2: round-1 finding (web_config.go modelWord regex beside core/settings modelName) fixed in eec61227 — PatchSettings now calls settings.ValidModel, regexp import gone, TestValidModel covers 65 chars/untrimmed/shell chars. opensSettings folded into globalKey('roadmap'|'settings'), tests moved with it. Read only the round-1 finding and eec61227 per the later-pass rule; nothing new. review-summary=none, on to optimize (diff far above 50 lines, lanes stay two).
