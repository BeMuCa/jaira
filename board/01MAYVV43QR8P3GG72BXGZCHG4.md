---
id: 01MAYVV43QR8P3GG72BXGZCHG4
title: "jaira web: Aenderungen am Board erscheinen sofort statt nach Timer"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer das Board im Web offen hat, sieht jede Aenderung sofort."
context: |-
  Heute fragt die Seite in Abstaenden nach; bis dahin zeigt sie einen alten Stand.
  Entscheidung Alex 2026-12-28: Funktionen aus PR 392 (kinan9011) kommen in Teilen, selbst gebaut, in unserem schlichten Design ohne Marke. Den Seiten-Code des PRs (core/web/ui) nicht oeffnen: seine Vorlage steht unter AGPL, jaira unter MIT. Hier steht das Verhalten, das reicht.
definition-of-done: "Aendert ein Agent, das Terminal oder ein Fetch ein Ticket, zeigt die offene Seite es ohne Neuladen; Test"
tags:
  - web
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T17:40:46Z
updated-at: 2026-12-28T19:42:27Z
updated-by: Sascha
claimed-by: NX2CFP-24777
claimed-at: 2026-12-28T19:16:29Z
executed-by: opus-5-6 medium
outcome-what: "jaira web streams changes to the open page: GET /api/events (server-sent events) fed by the TUI's file watcher, now shared as core/boardwatch. Every page follows it, rereads at once, says Offline and reconnects by itself; an open ticket rereads itself in place; a background page holds no connection."
outcome-why: The page asked by timer and showed an old state for up to a minute.
outcome-resolves: "All five items, see their proofs; both critique findings done. Checked: concurrency (-race, one read at a time), error paths (watcher that cannot start, dead connection), input (bursts), permissions (guard test)."
review-summary: none
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: "rewrote the event loop in core/web/events.go without its isSent flag; the repository had no other event stream, and only one file watcher is left (core/boardwatch, used by the TUI and the web). Left: GET /api/sync, no longer asked by the page but read by tests and by hand; the project list is counted again with each change, over all projects, at most once a second"
test-verdict: "pass: affected gates green (tui, web, boardwatch, cli Web with -race, vet also for Windows, always-tests, page check, 195 page tests, dist matches), DoD 1-5 verified, page driven in Chrome; whole suite: not run yet"
hunt-verdict: "fail: bughunt done at e90fdb024, 4 change, 1 blocker: a read that hangs holds back every later change"
---

# jaira web: Aenderungen am Board erscheinen sofort statt nach Timer

## Definition of Done

- [x] Aendert ein Agent, das Terminal oder ein Fetch ein Ticket, zeigt die offene Seite es ohne Neuladen; Test
  proof: TestWebTellsAnOpenPageOfEveryChange (CLI, worktree agent, fetch) in internal/cli/web_events_test.go; Chrome: title from the terminal on screen 365 ms after the command
- [x] Bricht die Verbindung ab, verbindet die Seite sich neu und holt den ganzen Stand; bis dahin sagt sie, dass sie offline ist; Test
  proof: follow.test.ts 'a lost connection is said...' and 'a silent connection counts as lost'; TestHubEndsTheEventsOfAProjectOpenedAgain; Chrome: Offline 58 ms after the stop, whole state 3.1 s after the restart
- [x] Ein angefangener Text, eine offene Karte und die Scrollposition bleiben beim Aktualisieren stehen
  proof: Chrome run: form text, epic editor, chat draft, open ticket with a new note, scroll of column, page, ticket and chat all kept; code: TicketDetails.svelte reread() and older, ChatView.svelte isAtEnd, AssigneeSelect.svelte
- [x] Eine offene Seite im Hintergrund kostet den Server fast nichts; gemessen, Zahl in der Notiz
  proof: follow.test.ts 'a page in the background holds no connection and no timer'; measured 0 ms CPU and 0 requests in 61 s, see note
- [x] Zugriff wie bisher (Host, Origin, --allow-host); dist neu gebaut; core/release/notes/<ID>.md
  proof: TestEventsAreGuarded, route inside guard() in core/web/web.go; core/web/ui/dist rebuilt by npm run build; core/release/notes/GZCHG4.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 19:16 · Sascha** — parent session: ticket
- **2026-12-28 19:19 · Sascha** — Entscheidungen vor dem Bau (Worker): 1) Server-Sent Events GET /p/<key>/api/events statt WebSocket: nur eine Richtung, kein neues Paket, laeuft durch guard() wie jedes GET. 2) Der Dateiwaechter der TUI (refs, Tickets) wandert nach core/boardwatch, Web und TUI teilen ihn; er laeuft nur, solange eine Seite verbunden ist. 3) Eine Seite im Hintergrund trennt die Verbindung ganz und fragt nichts; sichtbar geworden verbindet sie sich und liest alles neu. Grund auch: Browser erlauben ueber HTTP/1.1 nur 6 Verbindungen je Host, offene Tabs wuerden sich sonst blockieren. 4) Der Minuten-Reread bleibt als Netz fuer Dateisysteme ohne Ereignisse (Windows-Laufwerk in WSL2). 5) Die Ereignisse tragen keinen Inhalt, nur 'change' und den Sync-Stand. Seiten-Code von PR 392 nicht geoeffnet.
- **2026-12-28 19:31 · Sascha** — Gemessen (Board mit 341 Tickets, 61 s, CPU des jaira-web-Prozesses): keine Seite 0 ms, Seite im Hintergrund 0 ms und 0 Anfragen und kein Dateiwaechter, Seite sichtbar 380 ms und 5 Anfragen. Ein Reread nach einer Aenderung kostet rund 0,3 s, hoechstens einer je Sekunde (eventGap). Hintergrund wurde im Browser durch ein gesetztes visibilityState simuliert, Headless-Chrome versteckt keine Tabs.
- **2026-12-28 19:31 · Sascha** — Herausgefunden: EventSource verbindet nach einem Fehlerstatus (Proxy antwortet 502, solange jaira web steht) nie wieder, darum macht follow.ts das Neuverbinden selbst. Der Chat scrollte bei jedem Reread ans Ende; das fiel bei 15 s kaum auf, jetzt nur noch, wenn man schon unten ist. Bekannte Grenze: Fragen der Chats und Lane-Dateien loesen kein Ereignis aus, sie kommen wie bisher mit dem Minuten- bzw. 15-s-Reread.
- **2026-12-28 19:31 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 19:31 · Sascha** — critique: internal/cli/web.go: the Watch adapter needs a goroutine and a 'gone' channel only because boardwatch never closes its channel; close it in collect() when the watcher is closed, then 'for range changes { changed() }' is enough, and the TUI's waitForChange of a board left behind ends too instead of waiting for ever.
ReviewPage.svelte and MessagesPage.svelte carry the same reread() for the open ticket; TicketDetails.svelte should listen itself (onChange) and fetch its own ticket, then the pages only pass onChange(load). Stehen gelassen: GET /api/sync bleibt, obwohl die Seite es nicht mehr fragt (Tests und wer es mit curl liest).
- **2026-12-28 19:32 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 19:35 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 19:35 · Sascha** — critique, second pass: both findings are answered (channel closes, TicketDetails rereads itself); nothing left.
- **2026-12-28 19:35 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 19:36 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 19:36 · Sascha** — waiting: bug hunt (background agent) since 20:36
- **2026-12-28 19:40 · Sascha** — bughunt: change: blocker: core/web/ui/src/entities/sync/model/follow.ts:105 - class: a read that hangs or is slow holds back every later change and reconnect, because oneAtATime waits for it without a limit and core/web/ui/src/shared/api/http.ts:23 fetches without a timeout; follow.ts gives up a silent event stream after 25 s, but not the reads that died with it. example: a read of the open ticket is under way when the computer sleeps or the phone changes its network; the stream comes back, Offline goes, and the open ticket shows the old state until it is closed and opened again (TicketDetails.svelte:20 has no minute timer). Needs a read in flight at that moment, so it is rare. Also at: the pages (App, ReviewPage, WaitingPage, MessagesPage), where the timer heals it after 15 s or a minute; WaitingPage.svelte load() now awaits readWorkers, which the server allows 20 s (workersWithin), so on an unlocked page a second change can wait that long. ran: jaira web in headless Chrome, one GET of the open ticket made to never answer: control change shown, the next two changes and a reconnect not shown; the WaitingPage part: read
- **2026-12-28 19:40 · Sascha** — bughunt: change: core/web/ui/src/pages/review/ui/ReviewPage.svelte:163 - class: the message of a failed press lives in the same error field that every good load() clears (line 120), and a load now runs on each change instead of about once a minute. example: a ticket is dragged or removed on Epics, the server refuses it, an agent writes any other ticket: the refusal is gone before it can be read. Same field: open() of a ticket that cannot be read. Beside it, read only: edit() awaits load(), but one overtaken by a newer load returns without writing, so EditEpicForm.submit rebases on the old epic and the next Save is refused once more. ran: headless Chrome, DELETE answered with 409, then 'jaira set' on another ticket: the alert was gone after 339 ms
- **2026-12-28 19:40 · Sascha** — bughunt: change: core/boardwatch/watch.go:36 - class: a watched folder that is missing at the start, or is removed and made again, is never watched (again); only the folders under refs/ are followed that way. example: git checkout of a branch without .jaira/tickets and back while a page is open: edits of ticket files there send no event any more until no page is connected; changes that move a ref still arrive, the lists catch up by the minute, an open ticket does not. The TUI had the same gap before (07bbabdaa internal/tui/model.go:1144); marked change because jaira web now rests on it. ran: scratch test on boardwatch.Watch: write seen, RemoveAll + MkdirAll of the tickets folder, next write not seen
- **2026-12-28 19:40 · Sascha** — bughunt: change: core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte:20 - class: the open ticket is reread on an event only, it has no net where no event comes. example: board on a Windows drive in WSL2, or no inotify watch left (Watch fails or its Add errors are dropped): the lists follow by the minute, the open ticket keeps its old state, while 'jaira web --help' (internal/cli/web.go:133) promises up to a minute. Before this change an open ticket was never reread, so it is no step back, only the promise is wrong. read
- **2026-12-28 19:41 · Sascha** — hunt report: 4 findings, all change, 1 blocker, as notes on GZCHG4 | read whole: core/boardwatch, core/web events.go hub.go log.go, internal/cli/web.go, sync/model, App, ReviewPage, MessagesPage, ChatView, AssigneeSelect, EditEpicForm, TicketDetails; in part: core/web/web.go, WaitingPage.svelte (not its last part and template), internal/tui/model.go (watcher and board switch only); dist not read | not checked: a real sleep or network change (the hang was simulated), Windows and macOS watchers, a real phone. The hunter saw the full ticket once by mistake before reading its role, so this was not a fully blind hunt
- **2026-12-28 19:41 · Sascha** — bughunt: done at e90fdb024 - 4 findings (4 change, 0 pre-existing) in 8 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/boardwatch/refs.go core/boardwatch/watch.go core/release/notes/GZCHG4.md core/web/events.go core/web/events_test.go core/web/hub.go core/web/log.go core/web/ui/dist/assets/index-C1onHvli.css core/web/ui/dist/assets/index-CIoRNo6Q.js core/web/ui/dist/assets/index-cpcE4zO1.js core/web/ui/dist/assets/index-eD06cyKf.css core/web/ui/dist/index.html core/web/ui/src/app/App.svelte core/web/ui/src/entities/sync/api/sync.ts core/web/ui/src/entities/sync/index.ts core/web/ui/src/entities/sync/model/follow.test.ts core/web/ui/src/entities/sync/model/follow.ts core/web/ui/src/entities/sync/model/live.svelte.ts core/web/ui/src/features/edit-epic/ui/EditEpicForm.svelte core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte core/web/ui/src/pages/messages/ui/ChatView.svelte core/web/ui/src/pages/messages/ui/MessagesPage.svelte core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte core/web/web.go docs/COMMANDS.md internal/cli/web.go internal/cli/web_events_test.go internal/tui/model.go
- **2026-12-28 19:42 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
