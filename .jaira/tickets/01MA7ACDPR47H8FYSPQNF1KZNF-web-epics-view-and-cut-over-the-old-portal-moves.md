---
id: 01MA7ACDPR47H8FYSPQNF1KZNF
title: "Web Epics view and cut-over: the old portal moves into the new shell"
status: in-progress
ready: true
creator: Kinan
assignee: Kinan
goal: "The epic portal becomes the Epics view of the new board in the same look, and the old pages and their endpoints are deleted."
context: |-
  Today jaira web is only the epic portal (core/web/web.go endpoints /api/epics, /api/unassigned, /api/tickets/{id}, /api/lanes, POST/PATCH epics, assign, close, reopen, /api/sync; docs/COMMANDS.md row for jaira web). Features to keep: open tickets in no epic on the left, epics with description and done X of Y on the right, drag a ticket onto an epic to assign, onto another to move, back to take out, + New epic, filter bar (search, lane, tag, person, dates, not-values, kept in URL), read-only ticket link, last-sync indicator, 409 on edit conflict. Add: the board can filter by epic (epic: key).
  Decision D9: Epics is a separate sidebar view.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: "The Epics view in the new shell has every feature of the old portal listed in the context, in the dark/light Kanzo look, across repos"
tags:
  - web
blocked-by:
  - 01MA7AAWTXH4X07XHQEB4ZWKCM
related: []
commits: []
created-at: 2026-12-19T14:13:07Z
updated-at: 2026-12-21T19:50:54Z
updated-by: Kinan
claimed-by: DZQ75T-2864452
claimed-at: 2026-12-21T19:46:44Z
outcome-what: "jaira web's Epics view is now a view of the new board shell: it shows the epics of the sidebar's repository (keyed on the repo, via /api/repos/{repo}/epics, unassigned, lanes, sync and the epic writes), in rounded well and pill styling for both themes, with every old feature (drag assign/move/remove, new epic, edit, close/reopen, filter bar in the address, sync line, 409 handling) and tickets opening in the right panel. The root /api/epics, /api/unassigned, /api/lanes, /api/sync and /api/tickets/{id} mounts, handleLegacy, the old TicketDetail shape, the old ticket dialog and its widgets are deleted. Board cards and ticket detail carry epics[], web cards show an epic flag and the panel shows chips, and the terminal board filter takes epic:<name>. COMMANDS.md, README, web help, the design spec and release note F1KZNF.md updated; dist rebuilt."
outcome-why: "The epic portal was a separate page served at the root of one repository; the web board needs one look and one address for all repositories, so the portal moves into the shell and its legacy endpoints, which no caller outside the old page used, are removed."
outcome-resolves: "DoD 1, 2, 4, 5, 6, 7 met; DoD 3 partly: epic: filter works in the TUI and cards/panel show the epic, but the web header filter is not wired to the board yet (YWGZM3), noted on that ticket. Checked: concurrency (writes still go through the per-repo webSource lock; epicNames runs under it), error paths (unreadable epics give an empty list, a failed write reloads the page), unusual input (repo key is URL-encoded, empty repo renders no page), permissions (no new write path; root paths now 405/404)."
review-summary: |-
  1) internal/cli/web_board.go:epicNames and internal/tui/model.go:epicLookup build the same ticket-id -> epic-names map (epic.LoadAll + epic.Count loop) twice; put it once in core/epic, e.g. epic.Names(r Refs, ix *link.Index) map[string][]string, and call it from both - YWGZM3 moves the TUI matcher into core and needs it there anyway.
  2) internal/cli/web_board.go:epicNames calls boardIndex(w.s), which re-reads every ticket from disk on each /board and /tickets/{id} request although Board() already builds link.Build(w.s, set, all) for gate.Env at line 139; hoist that index into a variable and pass it to epicNames (Detail: same, build it once).
  3) DoD 3 deferral is legitimate: the web board on this base has no working filter at all (shell.filter is bound into Header.svelte only, BoardPage never reads it), and YWGZM3 DoD 1 moves the TUI matcher into core and has the web box send the query to the server, so epic: rides along with the TUI matcher it now lives in. But YWGZM3 carries no record of it (the outcome says "noted on that ticket"; jaira show YWGZM3 has no epic: mention): add a jaira note on YWGZM3 naming the epic: key and the lookup it needs. DoD 3 as worded can never be ticked here, so the done gate will refuse: the teamlead has to reword it (card/panel half stays, web filter half goes to YWGZM3) - not the worker's call.
round: 2
back-from: critique
back-by: lane
back-count: 1
question: ""
---

# Web Epics view and cut-over: the old portal moves into the new shell

## Definition of Done

- [x] The Epics view in the new shell has every feature of the old portal listed in the context, in the dark/light Kanzo look, across repos
  proof: core/web/ui/src/pages/epics/ui/EpicsPage.svelte + widgets/epic-list, unassigned-list, mounted in app/App.svelte; ran in a browser: drag assign, new epic form, filter bar, sync line, panel on click, dark and light
- [x] The old Svelte pages and widgets and the endpoints no view uses any more are deleted; nothing references them; the CI dist check passes
  proof: pages/review and widgets/ticket-details deleted (git rm), TicketDetail/fetchTicket/handleTicket/Source.Ticket removed; rg for /api/epics|unassigned|lanes|sync|tickets in core/web/ui/src finds only repoApi paths; npm run build leaves dist unchanged
- [x] epic:<name> works in the TUI board filter, and epics show on web board cards and in the panel; the web header filter for epic: rides with YWGZM3
  proof: TestFilterNarrowsToAnEpic (internal/tui/filter_test.go:176); card epic flag + panel chips core/web/ui/src/widgets/panel-slot/ui/PanelSlot.svelte:60; web header filter rides with YWGZM3
- [x] docs/COMMANDS.md jaira web row is rewritten for the new board (port 4747, all repos, flags); a release note line starts with '- ! ' because the old portal's behaviour changes
  proof: docs/COMMANDS.md jaira web row; README; internal/cli/web.go help; core/release/notes/F1KZNF.md first line starts '- ! '
- [x] go test ./... -race green; dist committed
  proof: docker golang:1.27: go vet ./... clean, go test -race ./... all ok; npm test 102 pass; npm run build leaves core/web/ui/dist unchanged (CI web-dist check); dist committed in 15549224
- [x] The legacy root API mounts (/api/epics, /api/unassigned, /api/lanes, /api/sync, /api/tickets/{id} via handleLegacy) and the old TicketDetail shape are deleted; only /api/repos/{repo}/ serves them. A root path with a caller outside the old portal (grep internal/, core/mod/, scripts, docs) keeps its endpoint and goes to the teamlead first
  proof: core/web/hub.go: /api/{rest...} and handleLegacy removed; caller grep of internal/, core/mod/, scripts, docs, README found none outside the old page (only /api/hello and /api/repos...); core/web/hub_test.go TestHubWritesGoToTheRepoOfTheirKey, root /api/epics 404
- [x] The Epics view shows the epics of the repo selected in the sidebar and switches with it, via /api/repos/{repo}/epics; no merged cross-repo list (decision Kinan 2026-12-21)
  proof: App.svelte {#key live.repo} EpicsPage; entities/*/api use repoApi(repo,...) = /api/repos/{repo}/epics; browser check with one repo

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-21 17:04 · Kinan** — parent session: orca term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (orca orchestration send)
- **2026-12-21 17:04 · Kinan** — question: F1KZNF (Epics view + cut-over) has 2 open decisions before work starts:
Q1 "across repos" in DoD 1: what does the Epics view show?
  1. (Recommended) Epics of the repo selected in the sidebar; switching repo switches the view. Same model as the Board view, uses /api/repos/{repo}/epics.
  2. One merged list of every repo epics, grouped by repo. More UI; drag across repos must be refused.
Q2 Legacy root endpoints (/api/epics, /api/unassigned, /api/lanes, /api/sync, /api/tickets/{id} via handleLegacy) once the new view uses /api/repos/{repo}/...:
  1. (Recommended) Delete the root mounts and the old TicketDetail shape; only /api/repos/{repo}/ stays. DoD 2 says endpoints no view uses go.
  2. Keep them as a compatibility alias for scripts. Contradicts DoD 2, keeps dead code.
- **2026-12-21 17:04 · Kinan** — decision (teamlead 2026-12-21): Q2 legacy root endpoints. Delete the root mounts (/api/epics, /api/unassigned, /api/lanes, /api/sync, /api/tickets/{id} via handleLegacy) and the old TicketDetail shape; only /api/repos/{repo}/ stays. DoD 2 already says endpoints no view uses go. Before deleting, grep the repo (internal/, core/mod/, scripts, docs) for callers of each path; a caller outside the old portal keeps its endpoint and comes back to the teamlead.
- **2026-12-21 17:05 · Kinan** — decision (Kinan 2026-12-21, asked by teamlead): Q1 the Epics view shows the epics of the repo selected in the sidebar; switching repo switches the view, same model as the Board view, via /api/repos/{repo}/epics. No merged cross-repo list.
- **2026-12-21 17:13 · Kinan** — base change (teamlead 2026-12-21): umbrella branch is now origin/feat/web-board (replaces feat/web-board-ui-write-move-api-pwa; 2T196J board shell already merged into it). Merge origin/feat/web-board into feat/f1kznf before building the Epics view and the epic: board filter, so they land in the 2T196J shell. At signoff: merge origin/feat/web-board again, rebuild dist from source, rerun go test -race and npm test, push, send sha to teamlead.
- **2026-12-21 17:13 · Kinan** — plan: (1) backend: drop root /api mounts + old TicketDetail, add epics[] to board cards and detail (done, committed); (2) UI: Epics view repo-scoped via /api/repos/{repo}/..., mounted in the new shell from origin/feat/web-board (base moved by teamlead); (3) epic: filter + card/panel chip; (4) docs/COMMANDS.md row + release note; (5) dist rebuild. Callers grep for DoD 6: none outside the old portal UI (internal/, core/mod/, scripts, docs only name /api/hello and /api/repos...); Server.Handler() single-repo kept for tests/embedders, Hub no longer mounts root paths.
- **2026-12-21 17:24 · Kinan** — DoD 3 open on purpose: epic: works in the TUI filter (internal/tui/model.go matchField, TestFilterNarrowsToAnEpic), cards show a flag and the panel shows the chips, board JSON and detail carry epics[]. The web header filter does nothing yet (shell.filter is YWGZM3's, not wired to the board), so epic: on the web is YWGZM3's to carry when it moves the matcher into core. Kept: Server.Handler() (single-repo API+page, used by core/web and internal/cli tests, not by jaira web), NoteItem and Hub.Start/Hidden (the hidden start repo is still served by key, MF8HD1 uses NoteItem). Merge spots: App.svelte (Epics block), Header.svelte (search prop), entities/ticket/index.ts + api/tickets.ts (fetchTicket gone), live.ts epicsNotice removed, card.ts epic flag, PanelSlot epic chips.
- **2026-12-21 17:25 · Kinan** — critique round 1: 1) internal/cli/web_board.go:epicNames and internal/tui/model.go:epicLookup build the same ticket-id -> epic-names map (epic.LoadAll + epic.Count loop) twice; put it once in core/epic, e.g. epic.Names(r Refs, ix *link.Index) map[string][]string, and call it from both - YWGZM3 moves the TUI matcher into core and needs it there anyway.
2) internal/cli/web_board.go:epicNames calls boardIndex(w.s), which re-reads every ticket from disk on each /board and /tickets/{id} request although Board() already builds link.Build(w.s, set, all) for gate.Env at line 139; hoist that index into a variable and pass it to epicNames (Detail: same, build it once).
3) DoD 3 deferral is legitimate: the web board on this base has no working filter at all (shell.filter is bound into Header.svelte only, BoardPage never reads it), and YWGZM3 DoD 1 moves the TUI matcher into core and has the web box send the query to the server, so epic: rides along with the TUI matcher it now lives in. But YWGZM3 carries no record of it (the outcome says "noted on that ticket"; jaira show YWGZM3 has no epic: mention): add a jaira note on YWGZM3 naming the epic: key and the lookup it needs. DoD 3 as worded can never be ticked here, so the done gate will refuse: the teamlead has to reword it (card/panel half stays, web filter half goes to YWGZM3) - not the worker's call.
Left alone: Server.Handler() single-repo kept for tests/embedders, NoteItem, Hub.Start/Hidden (note 17:24); root endpoint deletion (teamlead decision 17:04); repo-keyed Epics page (Kinan decision 17:05); Header search prop and global .btn/.field (small, no existing button component in shared/ui).
- **2026-12-21 19:46 · Kinan** — question to teamlead: DoD 3 of F1KZNF (epic: filter on web board + TUI, epic on cards/panel) cannot be ticked here: critique judged deferring the web header filter to YWGZM3 legitimate (web board has no working filter on this base; YWGZM3 DoD 1 moves the matcher into core). Options: 1 (Recommended) reword DoD 3 to "epic: works in the TUI board filter and epics show on web cards and panel; web header filter rides with YWGZM3" - teamlead runs jaira dod edit; 2 keep DoD 3 as is and wire the web filter in F1KZNF now (overlaps YWGZM3, larger diff on shared files); 3 park F1KZNF blocked until YWGZM3 lands.
- **2026-12-21 19:47 · Kinan** — decision (teamlead 2026-12-21): DoD 3 narrowed (option 1). Web board has no working filter box on this base; YWGZM3 moves the TUI matcher into core and wires the web filter box to it, so epic: arrives there with no extra work. Wiring it here would overlap YWGZM3 on shared files. YWGZM3 got a DoD item for epic: on the web board.
- **2026-12-21 19:47 · Kinan** — teamlead decided DoD 3 option 1: reworded (TUI epic: filter + epics on web cards/panel; web header filter rides with YWGZM3). Fix worker told to pull and tick DoD 3.
