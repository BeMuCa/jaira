---
id: 01MA7AAWTXH4X07XHQEB4ZWKCM
title: "Web UI shell: Kanzo-style layout, dark and light themes, sidebar, live store"
status: in-progress
ready: true
creator: Kinan
assignee: Kinan
goal: "The new web UI has its shell: sidebar, header, theme tokens, icons, hash routing and an SSE-fed store, so board and panel tickets only fill in views."
context: |-
  The UI lives in core/web/ui (Svelte 5 + Vite + TS, feature-sliced folders app/entities/features/pages/shared/widgets, dist committed, CI rebuilds and fails on a diff).
  Look to match: ~/projects/kanzo/docs/img/*-dark.jpg and *-light.jpg (read the screenshots; do not copy Kanzo source, it is AGPL).
  Shell: 260px left sidebar (repo list with open counts, boards of the repo, views Board / Epics / Roadmap / Logbook, Settings, Release notes, Install app), header (repo name, open count, filter box, needs-me toggle, New ticket), main area, resizable right panel slot. Collapsible sidebar rail.
  Tokens: monochrome (dark: near-black background and #171717-like cards; light: neutral), accents amber/red/blue, jaira tag colours as chips; system font stack, 14px; inline SVG icon set; 180 ms ease-out motion that respects prefers-reduced-motion.
  The old epic portal stays reachable at the Epics route until its own ticket replaces it.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: "Theme tokens exist for dark and light; the default follows prefers-color-scheme, a toggle persists in localStorage, and the theme is applied before first paint (no flash)"
tags:
  - web
blocked-by:
  - 01MA7A9ACFNYZQ75VJNHHQD6AT
related: []
commits: []
created-at: 2026-12-19T14:12:17Z
updated-at: 2026-12-19T16:48:14Z
updated-by: Kinan
claimed-by: DZQ75T-85991
claimed-at: 2026-12-19T16:23:17Z
blocker-rule: "a wrong result (route, theme or store state lost or wrong after reload or an event), data loss, a crash, a security hole, or the epic portal no longer working; a pixel difference from the Kanzo screenshots is never one"
outcome-what: "The web UI has its shell: sidebar (repos with open counts and error dot, boards, views, theme toggle, rail, drawer under 700px), header, resizable right panel slot, dark and light tokens applied before first paint, hash routing (#/repo/view?board=&ticket=), and an SSE-fed live store (coalesced loads, stale answers dropped, backoff reconnect, pause/resume). Epics mounts the old portal unchanged; Board shows a lane list with counts; dist rebuilt."
outcome-why: "Board, panel and filter tickets of the web-board epic need a shell and a store to fill in, so they only add views."
outcome-resolves: "DoD 1-9 with proofs (node tests: theme, route, live 19 cases; go test -race green); DoD 10 (seen by a person) left open. Checked: concurrency (one load in flight plus one queued, stale answers dropped), error paths (repos failing or junk, board 400/404/500, stream death), unusual input (unicode and reserved chars in the hash, malformed percent escape, storage that throws), permissions (loopback API only, no new endpoints, no innerHTML)."
review-summary: "none"
round: 4
back-from: optimize
back-by: lane
back-count: 2
review-gaps: "send-back round 2: unread CSS tokens --blue and --radius, --amber duplicating --waiting (Header .toggle.on), needless export on clampPanel; round-1 removals verified; kept --red (differs from --error), inline pre-paint script, uncalled pause/resume (DoD 4)"
---

# Web UI shell: Kanzo-style layout, dark and light themes, sidebar, live store

## Definition of Done

- [x] Theme tokens exist for dark and light; the default follows prefers-color-scheme, a toggle persists in localStorage, and the theme is applied before first paint (no flash)
  proof: core/web/ui/index.html inline script sets data-theme before paint; src/app/styles.css [data-theme] blocks; src/shared/lib/theme.ts + theme.test.ts; verified in chromium: reload with jaira-theme=dark gives dark
- [x] Sidebar, header and panel slot render with the Kanzo layout from the screenshots in both themes; the sidebar collapses to a rail; narrow screens (<700px) stay usable
  proof: widgets/sidebar, header, panel-slot; src/app/App.svelte; screenshots of both themes at 1440 and 360px (drawer, rail via toggleRail, scrollWidth 360 = no overflow)
- [x] Hash routing keeps repo, board, view and open ticket in the URL; reload restores them; the old portal opens from the Epics route
  proof: src/shared/lib/route.ts, src/app/model/route.svelte.ts; route.test.ts; App.svelte mounts ReviewPage on view epics
- [x] A single store loads /api/repos and the board of the selected repo and subscribes to /api/events (SSE) with reconnect; it exposes pause()/resume() so drag and drop can stop refreshes
  proof: src/shared/lib/live.ts (createLive: SSE, backoff reconnect, pause/resume), src/app/model/store.svelte.ts exports pause/resume
- [x] npm build output core/web/ui/dist is committed and the CI diff check passes; go test ./... -race green; release note line added
  proof: core/web/ui/dist rebuilt from sources; core/release/notes/4ZWKCM.md; go test ./... -race green, go vet and gofmt clean
- [x] the store survives every input class with a node test each: empty repo list, a repo with error, a selected repo removed from /api/repos, an unknown board (404), a burst of change events (one reload in flight + one queued), an answer for a repo no longer selected (dropped), the stream dying and coming back (reconnect with backoff, full reload), events while paused (one reload on resume)
  proof: src/shared/lib/live.test.ts: empty list, repo error, repo removed, 404 and 400 board, burst coalescing, stale answer dropped, reconnect with backoff, pause then one reload on resume
- [x] route round-trips repo, board, view and ticket through the hash for board names with spaces and non-ASCII; ?repo=<key> from 'jaira web' lands in the hash and leaves the search, so the portal filter query is not clobbered
  proof: src/shared/lib/route.test.ts round-trip with spaces/unicode/reserved chars; stripRepo test; checked in chromium: ?repo=..&q=x became ?q=x#/<repo>/epics
- [x] theme and layout survive a browser without localStorage (private mode throws): defaults apply, nothing crashes
  proof: src/shared/lib/theme.test.ts storage that throws; readSetting/writeSetting in layout.svelte.ts
- [x] the portal under Epics keeps working unchanged: its existing npm tests pass and its colour variables still resolve in both themes
  proof: no portal source changed; npm test all pass; ReviewPage mounted unchanged in App.svelte and rendered in dark and light with the kept variable names in styles.css
- [ ] seen by a person: jaira web in a real browser, both themes, wide and at 360px, beside ~/projects/kanzo/docs/img task-light.jpg / *-dark.jpg; reload in dark mode shows no light flash

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] npm ci in core/web/ui (node_modules absent in this worktree); confirm npm run build reproduces the committed dist before touching anything
- [x] tokens: rewrite src/app/styles.css as [data-theme=dark|light] blocks; KEEP the existing names (--bg --panel --card --text --muted --line --track --accent --waiting --error --lane-l --lane-c) so the portal still renders, add --amber --red --blue, --radius, --sidebar-w:260px, --ease: 180ms ease-out (0ms under prefers-reduced-motion), 14px system font; body padding moves off body into the portal wrapper
- [x] theme: shared/lib/theme.ts (pure: resolve(stored, prefersDark) -> dark|light, read/write 'jaira-theme' in localStorage inside try/catch) + node test; inline <script> in index.html sets document.documentElement.dataset.theme before the module loads (no flash); system mode follows matchMedia change events
- [x] tag colours: shared/lib/ansi.ts ansi256 -> hex (16 base, 6x6x6 cube, 24 greys) + node test, used for tag chips via a --chip var; out-of-range or missing value -> card shade
- [x] icons: shared/ui/Icon.svelte, an own inline-SVG set (24px stroke paths drawn here: board, epics, roadmap, logbook, settings, notes, download, search, plus, sidebar, chevron, close, sun, moon, dot); nothing taken from Kanzo
- [x] router: shared/lib/route.ts pure parse(hash, search)/format(route) for #/<repo>/<view>[?board=..&ticket=..], views board|epics|roadmap|logbook|settings|notes; ?repo=<key> (what jaira web opens) is moved into the hash and stripped from search with replaceState before the portal mounts; unknown view -> default; node test round-trips every field incl. board names with spaces/unicode
- [x] router store: app/model/route.svelte.ts holds the route in $state, writes it back with history.replaceState for ticket/panel and pushState for repo/board/view, listens to hashchange (back/forward)
- [x] live store core: shared/lib/live.ts pure controller (injected fetch + EventSource factory + timer) that loads /api/repos then /api/repos/{key}/board?board=, subscribes to /api/events, reloads repos on 'repos', reloads the board only on 'change' for the selected repo key, coalesces a burst into one in-flight + one queued load, drops answers for a repo/board no longer selected (sequence number), reconnects with backoff 1s..30s when the stream errors to CLOSED and reloads everything on reconnect, pause()/resume() with paused events remembered as one dirty flag replayed on resume
- [x] node tests for live.ts with a fake EventSource: burst coalescing, stale answer dropped on repo switch, reconnect + reload, pause holds and resume replays once, repo removed from /api/repos falls back to the first repo, unknown board (404) falls back to the default board, repo with error shows the error and does not fetch a board
- [x] entities/board: types for the /api/repos and /board answers (RepoInfo, Board, Lane{id,name,kind}) + api fetchers through shared/api/request; app/model/store.svelte.ts wraps live.ts in runes for the components
- [x] widgets/sidebar: repo list with open counts and an error dot, boards of the selected repo, views Board/Epics/Roadmap/Logbook, Settings, Release notes, Install app (shown only after beforeinstallprompt), theme toggle (system/dark/light); collapse to a 56px icon rail, state in localStorage
- [x] widgets/header: repo name, open count, filter input, needs-me toggle, New ticket button; filter text and needs-me live in shell state only, their behaviour is YWGZM3's; New ticket disabled with a title until YWGZM3
- [x] widgets/panel-slot: right panel opened by route.ticket, resizable by a pointer-drag handle (clamped 320px..60vw, width in localStorage, keyboard-resizable with arrows), Esc and close button clear route.ticket; content is a slot MF8HD1 fills (shows handle + title from the board for now)
- [x] app/App.svelte: grid sidebar | header+main | panel; Epics route mounts the existing ReviewPage unchanged inside a padded wrapper (it reads the start repo's legacy endpoints; one muted line says so when another repo is selected - cross-repo is F1KZNF); Board route shows a minimal lane list with counts from the store (2T196J replaces it); other views show 'coming' placeholders
- [x] default view stays Epics until 2T196J lands the board view, so no user loses the working portal on this branch; Board stays reachable from the sidebar
- [x] narrow screens (<700px): sidebar becomes an off-canvas drawer behind a header button, panel becomes a full-width overlay, header wraps; check at 360px
- [x] release note core/release/notes/4ZWKCM.md, one line: jaira web opens in a sidebar layout with dark/light theme; the epic portal is under Epics
- [x] npm test, npm run build, commit dist together with sources; go test ./... -race; run jaira web and screenshot both themes, wide and 360px, against ~/projects/kanzo/docs/img/*-dark.jpg/*-light.jpg

## Progress
- **2026-12-19 16:23 · Kinan** — dispatcher: branch feat/4zwkcm stacked on feat/hqd6at (HQD6AT pushed, not merged; person's choice 2026-12-19). Runs in a wave beside V5CF3Y. Open decisions: none, spec D1-D13 settles shape. Planning option on, as for HQD6AT.
- **2026-12-19 16:25 · Kinan** — pre-process: why the plan looks like this.
1. Token names: the old portal (pages/review, widgets/*) reads --bg --panel --card --text --muted --line --track --accent --waiting --error --lane-l --lane-c. The new tokens keep those names and switch them per [data-theme]; renaming would break the Epics route until F1KZNF ports it.
2. Theme before paint: no CSP header is set by core/web (grep Content-Security: none), so a tiny inline script in index.html setting data-theme is allowed and is the only way to avoid a flash; Vite keeps a non-module inline script as is.
3. Default view stays Epics: until 2T196J draws the board, a Board default would replace a working page with a lane-count placeholder. 2T196J flips the default.
4. Epics across repos is F1KZNF (its DoD says 'across repos'). Legacy /api/* serves only the start repo, and /api/repos/{k}/tickets/{id} answers the show shape, not the portal's TicketDetail, so prefixing the portal's requests per repo would break its detail view. Shell mounts the portal as is and says which repo it shows.
5. ?repo=<key>: internal/cli/web.go:111 opens /?repo=<key>. ReviewPage rewrites location.search from its filter (replaceState toQuery), which would drop it; the router must consume it first.
6. Pure logic (theme, ansi, route, live controller) goes in plain .ts so 'node --experimental-strip-types --test' (package.json test script) runs it; .svelte.ts runes files cannot run there.
7. Filter box, needs-me, New ticket are drawn here but behave in YWGZM3; detail panel content is MF8HD1; board view 2T196J. Keep the shell to slots.
8. node_modules is not installed in this worktree: npm ci first.
9. Kanzo: only docs/img/*.jpg looked at (task-light.jpg, kanzo-dark.jpg). Layout read off them: ~260px light-grey sidebar, rounded lane columns on a slightly darker field, white rounded cards, right panel ~30% width with a key/value grid. No Kanzo src opened.
- **2026-12-19 16:28 · Kinan** — in-progress: pure libs done with node tests (theme, ansi, route, live). Decisions: live reloads /api/repos on every change event (sidebar open counts) but the board only for the selected repo; a 404 on a board falls back to default; answers arriving while paused are dropped and replayed once on resume. route pushes history only for repo/board/view, replaceState for ticket.
- **2026-12-19 16:36 · Kinan** — in-progress: server answers 400 (not 404) for a board name with a space or non-ASCII, so the store falls back to default on 400 too. Not done by design: tag chip colours (ansi256) and board cards are 2T196J's; ansi.ts is ready. Epics start-repo notice relies on ?repo= at page load (no start flag in /api/repos). Seen-by-person item 10 left open.
- **2026-12-19 16:37 · Kinan** — critique F1 (speculative, no caller): core/web/ui/src/shared/lib/ansi.ts + ansi.test.ts and its export in shared/lib/index.ts have no caller - the 16:36 note says tag chips are 2T196J's. Remove all three here; 2T196J adds them with their first caller.
- **2026-12-19 16:37 · Kinan** — critique F2 (state that cannot occur): 'Install app' waits for beforeinstallprompt, but core/web serves no web app manifest (grep manifest in core/web: none), so Chromium never fires it and the entry can never show. Drop the install state from app/model/shell.svelte.ts, the canInstall/oninstall props and row in widgets/sidebar/ui/Sidebar.svelte, and the wiring in App.svelte; file a follow-up ticket 'jaira web installable: manifest + icon' that adds manifest and button together.
- **2026-12-19 16:37 · Kinan** — critique F3 (simpler shape): shared/lib/theme.ts has readMode/writeMode and readSetting/writeSetting, the same try/catch localStorage wrapper twice. Keep only readSetting/writeSetting; readMode becomes parseMode(readSetting(THEME_KEY)), writeMode becomes writeSetting(THEME_KEY, mode). Tests in theme.test.ts follow.
- **2026-12-19 16:37 · Kinan** — critique F4 (duplication): app/model/store.svelte.ts repeats createLive's initial LiveState literal from shared/lib/live.ts. Export one initialState() (or const) from live.ts and use it in both places, so a new LiveState field cannot be forgotten in one of them. Left alone on purpose: RepoInfo living in shared/lib/live.ts (shared may not import entities), Epics default view (pre-process note 3), ?repo= handling (note 5).
- **2026-12-19 16:40 · Kinan** — in-progress round 2: F1 removed ansi.ts/test/export (2T196J adds with caller). F2 chose to drop the install state, prop, row and the unused download icon (not hide): no manifest is served, so it could never show; ticket 0HX4Q1 (PWA) adds manifest and button together. F3 readMode/writeMode gone, theme.svelte.ts uses parseMode(readSetting(THEME_KEY)) / writeSetting. F4 live.ts exports initialState(), used by createLive and store.svelte.ts. npm test 54 pass, build ok, go vet and go test -race green.
- **2026-12-19 16:40 · Kinan** — critique round 2: F1-F4 resolved in cf0ffd63 (ansi.ts/test/export gone; install state, props, row and download icon gone, follow-up 0HX4Q1 in backlog; readMode/writeMode replaced by parseMode(readSetting)/writeSetting; live.ts initialState() used by createLive and store.svelte.ts). No new findings; earlier let-stands (RepoInfo in shared/lib/live.ts, Epics default view, ?repo= handling) stay closed. Outcome-resolves still names ansi tests - stale prose, not a design point.
- **2026-12-19 16:41 · Kinan** — optimize: dead code left by this change, no behaviour change, delete in-progress: (1) core/web/ui/src/shared/ui/Icon.svelte 'chevron' path - nothing renders name=chevron; (2) core/web/ui/src/app/model/theme.svelte.ts: the 'theme' field of the $state is written but read by nobody (only theme.mode is read in App.svelte) - keep resolve() result as a local in apply(), drop the Theme import if unused; (3) unused exports: HttpError re-export in core/web/ui/src/shared/api/index.ts (live.ts reads .status by duck typing, nobody imports the class), 'export' on BACKOFF_MIN/BACKOFF_MAX in shared/lib/live.ts and PANEL_MIN/NARROW in app/model/layout.svelte.ts (only used inside their file). Rebuild dist after. Considered and kept: inline theme script in index.html duplicates shared/lib/theme.ts on purpose (pre-paint); store pause()/resume() uncalled yet but DoD 4 demands them; RepoInfo re-export is used by Sidebar; live.ts calls request paths directly instead of entity fetchX helpers because Deps injects get().
- **2026-12-19 16:44 · Kinan** — in-progress (optimize send-back): removed chevron icon, unread theme.theme state, un-exported HttpError (index), BACKOFF_MIN/MAX, PANEL_MIN, NARROW. dist rebuilt. Kept inline pre-paint script and pause/resume.
- **2026-12-19 16:45 · Kinan** — critique round 3 (after optimize): 75338ba3 answers all optimize points - chevron path gone, theme.theme state gone (resolve() inlined in apply()), HttpError/BACKOFF_MIN/MAX/PANEL_MIN/NARROW now file-local and still used there; npm test 54 pass. tsc --noEmit: 18 TS2307 here vs 15 on feat/hqd6at, all the same pre-existing class (no *.svelte module declaration, no @types/node for node:url in vite.config.ts); the 3 extra are this ticket's new widgets/header, panel-slot, sidebar index.ts following the existing pattern. CI runs no tsc; not this ticket's to fix - a tsconfig/svelte-check ticket would be. No findings.
- **2026-12-19 16:45 · Kinan** — optimize round 2: round-1 items verified gone (chevron, theme.theme, HttpError/BACKOFF_MIN/MAX/PANEL_MIN/NARROW now file-local). Left over, no behaviour change, delete in-progress: (1) core/web/ui/src/app/styles.css: tokens --blue and --radius are defined in both theme blocks / :root and read by nothing (grep 'var(--blue' and 'var(--radius)' in src: 0 hits) - drop them; (2) --amber duplicates --waiting with identical values in both themes (#b97a0d / #e8b14f); its one reader is widgets/header/ui/Header.svelte:53 .toggle.on - use var(--waiting) and drop --amber; (3) export on clampPanel in app/model/layout.svelte.ts - only used inside the file, no test imports it - drop the export. Rebuild dist after. Kept: --red (Sidebar .err, differs from --error), inline pre-paint script, pause/resume.
- **2026-12-19 16:48 · Kinan** — optimize round 2 done: dropped unread --blue and --radius, --amber merged into --waiting (Header .toggle.on), clampPanel un-exported (no test imports it); dist rebuilt, npm test and go test -race green
