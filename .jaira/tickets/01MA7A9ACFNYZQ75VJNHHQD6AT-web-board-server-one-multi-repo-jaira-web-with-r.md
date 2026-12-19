---
id: 01MA7A9ACFNYZQ75VJNHHQD6AT
title: "Web board server: one multi-repo jaira web with read API and live events"
status: in-progress
ready: true
creator: Kinan
assignee: Kinan
goal: "jaira web serves every repo of the project list on port 4747 and exposes the board data of the TUI as a read API plus a live event stream, so a new UI can show what the TUI shows."
context: |-
  Today jaira web (core/web/web.go, internal/cli/web.go, internal/cli/web_source.go) serves one repo and only the epic portal. It cannot show lanes or tickets per lane, and it polls every 60 s, so a local agent move never shows.
  The person wants a Kanzo-style web board (~/projects/kanzo) with every TUI feature and drag and drop. This ticket is the foundation all others read.
  The TUI already has the data code: lane.Load/LoadBoard/Boards, ticket.Store.List, tag.Load, milestone.LoadAll, epic.LoadAll, session.Load, link.Build, core/project.Load. Reuse the serializers behind `jaira list --json` and `jaira show --json`; do not build a second JSON shape.
  The TUI live refresh is fsnotify + 2 s tick in internal/tui/model.go:startWatching and tick(). Extract it into core so TUI and web share it.
  This ticket also writes the spec: docs/superpowers/specs/2026-12-19-web-board-design.md from the decisions below. All other web-board tickets point at it.

  Decisions (person, 2026-12-19):
  D1 New board replaces `jaira web`; the TUI stays.
  D2 Svelte 5 + Vite + TS stays (core/web/ui, dist committed, CI diff check).
  D3 Dark + light themes, default follows the OS, toggle in settings.
  D4 Spec and tickets in English.
  D5 One server for all repos the TUI project list knows (core/project.Load), fixed default port 4747 (4242 is Kanzo), --port overrides, a second `jaira web` on a live jaira server only opens the browser.
  D6 Empty lanes draw as thin strips (like TUI `z`) and still accept drops; horizontal scroll.
  D7 No manual ordering in a lane: sort by updated_at like the TUI. No new frontmatter field.
  D8 TUI parity plus inline extras: notes, DoD/plan/after-done ticks with proof, tags, milestones, epic, markdown body, claim/release, restore, file away.
  D9 Epics are a separate view porting the old portal (core/web/ui); the board can filter by epic.
  D10 Multi-select drag (Ctrl/Cmd-click); every ticket is gated on its own; the result lists moved and refused tickets with reasons.
  D11 Installable PWA (manifest, icon, minimal service worker).
  D12 Background service: `jaira web --install-service` / `--uninstall-service` (systemd user unit, launchd agent, schtasks); `jaira self upgrade` restarts it.
  D13 Browser notifications while the tab/PWA is open; off by default; fire when a ticket enters a lane that needs a person or gets a question.
  Technical rules: loopback only, keep the Host/Origin check of core/web/web.go, writes accept only application/json. Live updates by SSE (/api/events) from a server-side fsnotify watcher per repo (extract from internal/tui/model.go:startWatching) plus a 2 s rescan backstop. Web writes are a person's writes (ByPerson true, identity of that repo) - the rule that an agent cannot leave a human lane is unchanged. ONE write path: validation that sits in internal/cli moves into core so CLI, TUI and web share it. Kanzo (~/projects/kanzo) is AGPL-3.0 and jaira is MIT: re-create the look from docs/img screenshots, copy no Kanzo code or CSS.
definition-of-done: "docs/superpowers/specs/2026-12-19-web-board-design.md exists and holds: decisions D1-D13, the full API list (repos, board, ticket detail, move, bulk move, create, patch, notes, dod, tags, milestones, claim, reject, archive, restore, logbook, delete, epics, milestones, settings, lanes, release notes, events), UI layout, card spec (every flag of internal/tui/view.go:renderCard), drag-and-drop rules, key map, out of scope, and the Kanzo licence rule"
tags:
  - web
blocked-by: []
related: []
commits: []
created-at: 2026-12-19T14:11:25Z
updated-at: 2026-12-19T14:41:24Z
updated-by: Kinan
claimed-by: DZQ75T-1898829
claimed-at: 2026-12-19T14:19:33Z
---

# Web board server: one multi-repo jaira web with read API and live events

## Definition of Done

- [ ] docs/superpowers/specs/2026-12-19-web-board-design.md exists and holds: decisions D1-D13, the full API list (repos, board, ticket detail, move, bulk move, create, patch, notes, dod, tags, milestones, claim, reject, archive, restore, logbook, delete, epics, milestones, settings, lanes, release notes, events), UI layout, card spec (every flag of internal/tui/view.go:renderCard), drag-and-drop rules, key map, out of scope, and the Kanzo licence rule
- [ ] jaira web starts one server for all repos of core/project.Load on 127.0.0.1:4747 (--port overrides, --no-open kept); when a jaira server already answers on the port a second jaira web only opens the browser
- [ ] GET /api/repos lists repos with open-ticket counts; GET /api/repos/{repo}/board?board= returns lanes (with kind), tickets per lane sorted by updated_at newest first, tag and milestone colours, sessions, warnings; GET /api/repos/{repo}/tickets/{id} returns the full detail; the JSON reuses the list/show serializers
- [ ] GET /api/events is an SSE stream; a ticket file changed by the CLI in another terminal produces an event within 1 s, with a 2 s rescan as backstop; the fsnotify watcher is shared code in core, used by the TUI too, and the TUI behaves as before
- [ ] Host/Origin loopback check kept, writes accept only application/json, the old epic portal endpoints still work, fetch every minute and push after write kept
- [ ] core/release/notes/<TICKET>.md has one line for the new port, multi-repo serving and reuse behaviour; go test ./... -race green
- [ ] The repo key in /api/repos/{repo}/ is a slug plus a short hash of the core/project canonical path (e.g. jaira-3f9a1c), stable across restarts and unique for two repos with the same basename
- [ ] The legacy epic-portal endpoints serve the repo jaira web was started in, unchanged; the same handlers are also reachable under /api/repos/{repo}/
- [ ] no process global is read or written on the web path: g.dir, refs, peopleCache and openedStore stay the CLI's; a go test -race hits two repos' board, ticket and a legacy write concurrently and each answer carries its own repo's tickets and actor
- [ ] a repo that cannot be opened (deleted dir, unreadable .jaira, broken lanes) shows in /api/repos with its error and the other repos keep serving; a repo added to or removed from the project list appears or disappears within one 2 s rescan
- [ ] SSE: a client that disconnects ends its goroutine, a slow client never blocks the watcher or other clients (coalesced events), a keepalive comment is sent at least every 30 s
- [ ] port 4747 held by something that is not jaira web: jaira web exits non-zero and names the port and --port; it never opens the browser at a foreign server
- [ ] seen by a person: on Windows, a second 'jaira web' while the first runs opens the browser at the running board instead of failing

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [ ] write docs/superpowers/specs/2026-12-19-web-board-design.md first (DoD 1): D1-D13, the API list, layout, card spec from internal/tui/view.go:renderCard and renderCardBlock, drag rules, key map, out of scope, Kanzo licence rule; re-create the look from ~/projects/kanzo/docs/img only
- [x] core/watch: extract the fsnotify + 200 ms debounce loop of internal/tui/model.go:startWatching into Watch(dirs) (<-chan []string, close func(), error); switch the TUI to it (startWatching, Close, switchBoard), TUI tests stay green
- [x] break the per-process globals for a web repo: ticketJSON/showJSON take the name function (shownName stays the CLI's), webPush takes a *refsync.Syncer instead of the global refs, epicRefs gets the syncer passed in; CLI callers keep their behaviour
- [x] per-repo webSource: own ticket.Store (ticket.Discover(root), EnableCache), own syncer built like internal/tui/refs.go:newSyncer, Actor = coreidentity.Current(root), people via coreidentity.People(root); its own mutex - no write to g.dir, refs, peopleCache or openedStore
- [ ] repo key: slug of basename ([a-z0-9-], lowercased) + '-' + first 6 hex of sha256(project.Canonical path); table test: same basename in two dirs differs, same path stable, path with spaces, Windows-style path
- [x] core/web multi-repo registry: repos from project.Load() plus the start repo (project.Remember on start), reconciled on the 2 s tick (new repo added, vanished repo dropped and its watcher closed); a repo that fails to open is listed with its error, the others serve
- [x] GET /api/hello (identifies a jaira server) and GET /api/repos (key, name, root, open-ticket count, error)
- [x] GET /api/repos/{repo}/board?board=: lanes with kind (reuse webSource.Lanes kind logic), tickets per lane via ticketJSON sorted updated_at desc then id asc (as internal/tui/model.go rebuild), tag colours (tag.Load), milestone colours (milestone.LoadAll), sessions (session.Load), warnings (lanes.Warnings + PartialError problems); unknown board -> 404
- [x] GET /api/repos/{repo}/tickets/{id}: showJSON of the ticket; unknown id -> 404
- [x] mount the legacy portal handlers twice: /api/... on the start repo (unchanged, 404 'no board here' when started outside a board) and /api/repos/{repo}/... on any repo; same handler code, repo picked by a request-scoped Source
- [x] GET /api/events SSE: one watcher per repo on TicketsDir + SessionsDir, plus a 2 s rescan that compares a fingerprint (id+status+updated_at+ref marks) to catch ref moves and missed inotify; event data {repo, paths}; per-client buffered channel, drop-and-coalesce for a slow client; keepalive comment every 15 s; client gone (r.Context) ends the goroutine
- [ ] fetch every minute and push after write per repo (Loop per repo, fetchInChild(root)); repo with no usable remote has neither
- [x] jaira web flags: --port default 4747 (0 keeps 'any free port'), --no-open kept; on EADDRINUSE probe GET /api/hello: a jaira server -> open browser at /?repo=<key> and exit 0; anything else -> exit with 'port 4747 taken by something that is not jaira web; use --port'
- [ ] tests: race test with two repos hit concurrently (board + ticket + legacy write), SSE test (CLI writes a ticket file -> event < 1 s), rescan test with watcher disabled, Host/Origin + application/json write tests extended to /api/repos/{repo}/..., second-instance test against a fake server
- [ ] core/release/notes/HQD6AT.md: one '- ! ' line (default port is now 4747; one server serves every known repo; a second jaira web opens the browser); go test ./... -race; go vet

## Progress
- **2026-12-19 14:21 · Kinan** — decision (person, 2026-12-19): repo key in /api/repos/{repo}/ is slug + short hash of the core/project canonical path, e.g. jaira-3f9a1c - readable and unique when two repos share a basename. Legacy epic-portal endpoints (/api/epics, /api/tickets/{id}, /api/lanes, /api/sync, ...) keep serving the repo jaira web was started in, unchanged; the same handlers also mount under /api/repos/{repo}/.
- **2026-12-19 14:22 · Kinan** — decision (person, 2026-12-19): planning option ticked - run the pre-process lane before in-progress.
- **2026-12-19 14:24 · Kinan** — pre-process: the one non-obvious risk is process globals. internal/cli holds per-process state that assumes ONE repo: g.dir (identity, peopleList), refs (the refsync.Syncer, also behind epicRefs and webPush), peopleCache (shownName, used inside ticketJSON) and openedStore. Today's web_source.go uses all of them, which is fine for one repo and wrong for many. Plan: keep webSource in internal/cli (so it reuses ticketJSON/showJSON as DoD 3 demands, no second JSON shape) but give each repo its own store + syncer the way internal/tui/refs.go:newSyncer already does for the TUI's board switch, and pass the name function and the syncer in instead of reading globals. Ruled out: moving ticketJSON into core - bigger diff, not needed for this ticket.
Decisions taken here (defaults, not the person's): (1) started outside any board, jaira web still serves all repos and the legacy /api/epics... answer 404 'no board here'. (2) /api/repos lists project.Load main checkouts; the legacy endpoints serve the exact directory jaira web started in (may be a linked worktree), as today. (3) --port 0 keeps meaning 'any free port'. (4) a second jaira web registers its repo (project.Remember) and opens /?repo=<key>; the running server picks the repo up on its next 2 s rescan. (5) 'ONE write path, validation moves to core' is not in this ticket's DoD - this ticket adds no new write endpoint, so that move belongs to the write-API ticket.
blocker-rule left at the default; stop-after-fix off (this is code).
- **2026-12-19 14:28 · Kinan** — go is not installed on this host; run go via docker: golang:1.27 with the worktree mounted at /src (wrapper in the session scratchpad). core/watch.Watch(dirs...) returns a never-firing channel + no-op close on fsnotify error, so the TUI keeps its old 'rescan carries on' behaviour.
- **2026-12-19 14:41 · Kinan** — Built: core/web/hub.go (Hub: repo registry, 2 s reconcile, per-repo fetch loop + watcher, /api/hello, /api/repos, board, ticket detail, legacy mount at /api/ and /api/repos/{repo}/...), events.go (SSE broker: per-client pending set, so a slow client coalesces), key.go. Under /api/repos/{repo}/tickets/{id} GET answers the show --json shape (new) - the legacy GET /api/tickets/{id} keeps the old TicketDetail shape; that is the one path where the two mounts differ. Writes now need Content-Type application/json (guard) - this was NOT enforced before although the ticket said 'kept'; existing tests got the header. project.Load drops dirs without .jaira, so a deleted repo disappears from the list instead of showing an error; 'unopenable' (broken lanes, unreadable tickets dir) does show with its error. Start repo that is a linked worktree is served for the legacy endpoints but hidden from /api/repos (its main checkout is listed). Still to do: spec doc, full -race run.
