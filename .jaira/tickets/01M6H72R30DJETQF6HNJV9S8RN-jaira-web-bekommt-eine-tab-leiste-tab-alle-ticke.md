---
id: 01M6H72R30DJETQF6HNJV9S8RN
title: "jaira web bekommt eine Tab-Leiste; Tab 'Alle Tickets' zeigt jedes offene Ticket in der Spalte seiner Lane"
status: testing
ready: true
creator: berkc
assignee: "Sascha"
goal: "Ein PM sieht im Browser alle offenen Tickets nach Lane geordnet und wechselt per Tab zwischen den Ansichten, die die Folge-Tickets fuellen."
context: |-
  Was heute fehlt: jaira web hat genau eine Ansicht - Epics rechts, Tickets ohne Epic links (core/web/web.go:300-315). Ein Ticket, das in einem Epic steckt, sieht man nur dort.
  Es gibt keine Stelle fuer weitere Ansichten; die Folge-Tickets (Aktiv, Milestones & Epics, Schreiben, Braucht dich) brauchen eine.
  Teil der Aufteilung von CMN1YT (jaira web als Zentrale fuer PMs = Leute ohne Claude und ohne CLI); dort stehen Brainstorm und Antworten des Maintainers.
  Bekannt: Filterleiste (Suche, Lane, Tag, Person, Datum) und Lane-Farben gibt es schon (Hilfetext internal/cli/web.go). Wiederverwenden, nicht neu bauen.
  Entschieden: ein Tab erscheint erst, wenn sein Ticket gebaut ist - keine leeren Tabs.
  Ausgeschlossen: Tickets bearbeiten (eigenes Ticket 'Schreiben').
definition-of-done: "Tab-Leiste oben; die heutige Epic-Ansicht liegt unveraendert unter einem Tab 'Epics'; Test in core/web"
tags:
  - web
blocked-by: []
related: []
follows: 01M67K6Z3NSBTBXAK4EVCMN1YT
commits: []
created-at: 2026-11-03T17:25:01Z
updated-at: 2026-12-26T13:14:52Z
updated-by: Sascha
claimed-by: NVV6MG-784000
claimed-at: 2026-12-26T12:11:16Z
question: ""
outcome-what: "jaira web: the page Epics is now Board with the tabs 'All tickets' (new: every open ticket of every board in the column of its lane, GET /api/tickets, unread files named) and 'Epics' (as before); tab in the address as a hash, one filter for both; on a phone one lane at a time with a row of lanes to jump, filters behind a button"
outcome-why: "a ticket inside an epic was only seen there, and there was no place for the views the follow-up tickets build"
outcome-resolves: "DoD 1-8, proofs on the items; 9 is a person's. Checked: concurrency (reads only, under the source's lock; the load started last writes the page), error paths (failed load says so, 'Loading' until the first answer), unusual input (unknown lane, two files, long names, 255 tickets), permissions (GET only, behind the same host guard)"
executed-by: opus-5-6 medium
review-summary: "none"
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: "took out a guard for filed tickets with an open ref: Syncer.Extra already drops them; nothing else to remove"
test-verdict: "pass: affected tests green (internal/cli TestWeb, Epic, Link, docs; core/web, link, epic, board, wintrap, role; npm 137 at 8356e1053, page unchanged since), whole suite: not run yet; a ticket in two files says the same in All tickets, in no epic, in its epic and opened, all four orders; browser 36 checks green at 390 and 1440 px; the change writes nothing; DoD 9 left for the person"
hunt-verdict: "fail: a ticket in two files: lane from the newer, done from the file read last; see the bughunt note of 13:08"
---

# jaira web bekommt eine Tab-Leiste; Tab 'Alle Tickets' zeigt jedes offene Ticket in der Spalte seiner Lane

## Definition of Done

- [x] Tab-Leiste oben; die heutige Epic-Ansicht liegt unveraendert unter einem Tab 'Epics'; Test in core/web
  proof: core/web/ui/src/pages/review/ui/ReviewPage.svelte (Tabs.Content value=epics); core/web/ui/src/pages/review/model/tab.test.ts; TestOpenTickets in core/web/web_test.go
- [x] Tab 'Alle Tickets': jedes offene Ticket des Boards genau einmal, in Spalten in der Lane-Reihenfolge von /api/lanes, mit derselben Filterleiste; Test fuer einen neuen GET-Endpunkt
  proof: TestWebListsEveryOpenTicketOnce, TestWebListsOpenTicketsOfEveryBoard (internal/cli/web_test.go), TestOpenTickets (core/web/web_test.go), widgets/board/model/columns.test.ts; FilterBar shared in ReviewPage.svelte
- [x] Der gewaehlte Tab steht in der Adresse; ein Link oeffnet denselben Tab
  proof: pages/review/model/tab.test.ts; browser run: #tickets, #epics, Back and Forward with a filter changed in between
- [x] jaira web --help und docs/COMMANDS.md beschreiben die Tabs; eine Zeile in core/release/notes/<ID>.md
  proof: internal/cli/web.go (Long), docs/COMMANDS.md row 'jaira web', core/release/notes/V9S8RN.md
- [x] Die Seite folgt dem Grundrahmen aus N5Q921 (shadcn-svelte) und ist am Rechner und am Handy gut zu bedienen; bei 390 und 1440 px geprueft, hell und dunkel, mit Screenshots (decision Alex 2026-12-26: eigenes UI/UX nach Standards)
  proof: browser run at 390 and 1440 px, light and dark: ~/.claude/acceptance/jaira/feat-v9s8rn/*.png
- [x] edges of the board: 0 tickets, 300 tickets, a lane /api/lanes does not have, a very long title, tag or lane name, a ticket with two files: nothing is lost or shown twice, and at 390 px the page does not scroll sideways
  proof: columns.test.ts (300 tickets, unknown lane, lane of another board); TestWebListsEveryOpenTicketOnce (two files, either newer); browser run with 254 open tickets, a title of 220 W, a tag of 90 and a lane of 87 characters, a broken file: no sideways scroll at 390 px
- [x] Der Menuepunkt heisst Board, darueber stehen die Tabs 'All tickets' und 'Epics', wie im Entwurf desktop-tabs (decision Alex 2026-12-26)
  proof: core/web/ui/src/widgets/frame/model/pages.ts (PAGES), core/web/ui/src/pages/review/model/tab.ts (TABS); ~/.claude/acceptance/jaira/feat-v9s8rn/tickets-desktop-light.png
- [x] Am Handy steht eine Lane auf einmal, seitlich zu wischen, oben eine Reihe Lanes mit Zahl zum Springen, wie im Entwurf phone-A (decision Alex 2026-12-26)
  proof: core/web/ui/src/widgets/board/ui/Board.svelte (nav Lanes, snap-x); ~/.claude/acceptance/jaira/feat-v9s8rn/tickets-phone-light.png; browser run: jump to four lanes, swipe moves the strip
- [ ] seen by a person: on the iPhone, Board > All tickets: a swipe stops at the next lane, a lane scrolls up and down on its own, and the bar at the bottom covers no card

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Entwurf der Tab-Leiste und des Boards (Rechner, Handy, hell, dunkel) als Frage an den Teamlead
- [x] GET /api/tickets: jedes offene Ticket genau einmal, Tests in core/web und internal/cli
- [x] entities/ticket + widgets/board: Spalten in Lane-Reihenfolge, unbekannte Lanes dahinter, Test
- [x] Tabs in der Epics-Seite, Tab als #tickets in der Adresse, Filter bleibt beim Wechsel, Test
- [x] Aussehen nach dem entschiedenen Entwurf, Handy und Rechner, Tastatur
- [x] Hilfetext, docs/COMMANDS.md, core/release/notes/V9S8RN.md, dist bauen
- [x] Browserlauf bei 390 und 1440 px, hell und dunkel, mit Screenshots

## Progress
- **2026-12-26 12:09 · Sascha** — Sascha took this ticket over from Berk
- **2026-12-26 12:09 · Sascha** — Alex 2026-12-26: wir uebernehmen V9S8RN und danach CW2X0F von Berk; fuer beide gab es noch keinen Code. Ziel ist das Web in kleinen Teilen mit voller Funktion, eigenem UI/UX und sauberen Schichten.
Vorlage: PR #290 (geschlossen, git fetch upstream pull/290/head): widgets/board, entities/board, BoardCard, features/filter-board. Logik daraus uebernehmen, nach dem Lesen, und Kinan im Commit als Quelle nennen. Das Aussehen ist unser eigenes. Nur lesen: kein Verschieben, kein Anlegen.
Reihenfolge: zuerst ein Entwurf der Tab-Leiste und des Boards fuer Rechner und Handy als Bild oder HTML-Datei, als Frage an den Teamlead geben, waehrenddessen nur Teile bauen, die vom Aussehen nicht abhaengen (Daten, API, Tests).
Last: der Server hat 4 Kerne und ist voll; schwere Laeufe nur ueber heavy, nur die betroffenen Tests, alle am Ende einmal.
- **2026-12-26 12:11 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-26 12:19 · Sascha** — question to the teamlead: the look of tabs and board. Mock with real tickets: ~/.claude/acceptance/jaira/mock-v9s8rn/*.png
1. Where the tabs stand: (a, recommended) the entry 'Epics' in the bar becomes 'Board', on top of that page stand the tabs 'All tickets' and 'Epics' (desktop-tabs-*.png); room for the follow-up tabs, the phone's bar keeps 3 entries. (b) 'Tickets' as a fourth entry in the bar, no tabs on top (desktop-navbar-light.png); on a phone 5 or more entries no longer fit
2. Lanes on a phone: (a, recommended) one lane at a time, swipe sideways, a row of lanes with counts on top jumps (phone-A-*.png). (b) lanes one below the other, to fold (phone-B-*.png)
Decided meanwhile, object if wrong: '/' stays Epics so old links hold, the new tab is '/#tickets'; the filter stays when changing tabs; finished tickets are not open, so no 'done' column; empty lanes are narrow strips; the logbook/archive filter 'Where' is not shown on All tickets, as only open ones are there; on a phone the filters fold behind a button
- **2026-12-26 12:22 · Sascha** — Built before the answer about the look: GET /api/tickets (Source.Open in core/web/web.go, internal/cli/web_source.go) and the two models without looks, widgets/board/model/columns.ts and pages/review/model/tab.ts; nothing imports them yet, so dist is unchanged. Next: the tabs in ReviewPage.svelte, load() asks fetchTickets on the tickets tab and fetchUnassigned on Epics; the epics stay loaded on both, the Key filter needs them. Browser for screenshots: ~/.cache/jaira-n5q921/env.sh sets LD_LIBRARY_PATH and fonts, playwright-core lies in chk/ there. List may name a ticket twice (two files): oncePerTicket is what keeps the board at one card.
- **2026-12-26 12:22 · Sascha** — answer: Alex 2026-12-26 hat beide Entwuerfe wie empfohlen bestaetigt: 1a Tabs oben, 2a wischen. Die uebrigen Annahmen aus der Frage gelten (Teamlead).
- **2026-12-26 12:44 · Sascha** — Chosen while building: both tabs stay mounted, so a half-typed epic form survives a tab change; the filter folds behind the button on a phone on Epics too, as it is one bar; columns say the lane id, not its name ('Implementing'), as badges and filter do. A long lane name now is cut in LaneBadge (it widened Epics at 390 px before). Screenshots force DejaVu Sans: this server's only other font is an emoji font, which draws spaces and digits wide; no fault of the page.
- **2026-12-26 12:44 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 12:44 · Sascha** — critique: core/web/ui/src/entities/ticket/ui/BoardCard.svelte keys the tag badges by the tag; a hand-edited ticket that names a tag twice makes Svelte throw (each_key_duplicate) and the whole board goes: draw each tag once in the source of the list, not by key. Let stand: one page for both tabs instead of a second page component, since filter, sync, heartbeat and the ticket dialog are shared
- **2026-12-26 12:47 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 12:47 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 12:47 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 12:48 · Sascha** — waiting: bug hunt (background agent) since 12:48
- **2026-12-26 12:52 · Sascha** — bughunt: change: blocker: internal/cli/web_source.go:180 - class: Open picks the shown file with oncePerTicket (newest updated-at wins) but asks ix.Satisfied, whose index keeps the file listed last, so for a ticket in two files the lane shown and the finished check can come from different files; examples: older file says done and is listed last, newer says todo: the open ticket is missing from All tickets; the other way round a finished ticket is listed, in the column done. TestWebListsEveryOpenTicketOnce misses it, as both its files are open; ran: scratch board with <id>-x.md and <id>-x-zz.md, GET /api/tickets
- **2026-12-26 12:52 · Sascha** — bughunt: change: blocker: internal/cli/web_source.go:172 - class: in a repository with more than one board every ticket is judged by the lanes of today's board (boardIndex, Lanes); web_waiting.go:109-116 does it per board. Example: a ticket on board bugs in its terminal lane fixed is listed as open, in a column "? fixed", which the help calls a lane the board does not have; an open one of bugs in backlog stands in the column of the default board, and nothing on the card names its board. The old list /api/unassigned has the same check, the new endpoint repeats it; ran: board bugs with done renamed to fixed, GET /api/tickets
- **2026-12-26 12:52 · Sascha** — bughunt: change: core/web/ui/src/pages/review/ui/ReviewPage.svelte:179 - class: a tab change is a history entry of its own, but the filter is written only into the current one and hashchange reads only the tab, so after Back or Forward the address and the filter on the page differ; example: #tickets without filter, tab Epics, search "bug", Back: the address has no q, the page still filters by bug (2 cards), a reload shows 4; a link copied there shows another list than the page; ran: headless Chromium at 1440 and 390 px
- **2026-12-26 12:52 · Sascha** — bughunt: change: internal/cli/web_source.go:172 - class: a ticket file that cannot be read is dropped without a word (boardIndex swallows PartialError, internal/cli/links.go:119-123; Epics and Unassigned do so too since before), while All tickets says it shows every open ticket and "No open ticket on this board." when none is left; Waiting names such files (web_waiting.go:60-70). Example: a ticket with broken frontmatter is not in the answer, and the answer carries no hint; ran: GET /api/tickets with one broken file (200, ticket missing)
- **2026-12-26 12:52 · Sascha** — bughunt: pre-existing: internal/cli/web_source.go:131-136 - class: /api/unassigned lists a ticket in two files twice under one id, and UnassignedList.svelte:22 keys by id; example: one ticket in two files: Svelte throws each_key_duplicate and the tab Epics stays at "Loading…", its tickets never show; blame: 81e879eddd (before the ticket); ran: headless Chromium on #epics. oncePerTicket is there already
- **2026-12-26 12:52 · Sascha** — hunt report: 5 findings, 4 change (2 of them blockers) and 1 pre-existing, all as notes here | read whole: core/web/web.go, core/web/hub.go, internal/cli/web.go, internal/cli/web_source.go and the page sources of the change; read in part: core/link/link.go, core/ticket/store.go, internal/cli/web_waiting.go; the built dist and the test and doc files not read as code | the hunter saw the ticket text once by mistake before reading the code, so not fully unbriefed; swiping on a real iPhone (Safari) not checked, only Chromium headless; go and node suites not run
- **2026-12-26 12:52 · Sascha** — bughunt: done at ad026b180 - 5 findings (4 change, 1 pre-existing) in 34 files, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/V9S8RN.md core/web/ui/dist/assets/index-BK4DXFcX.css core/web/ui/dist/assets/index-Cz_65VCf.css core/web/ui/dist/assets/index-DNa7X2Hm.js core/web/ui/dist/assets/index-vQoMF1Do.js core/web/ui/dist/index.html core/web/ui/src/app/App.svelte core/web/ui/src/entities/lane/ui/LaneBadge.svelte core/web/ui/src/entities/ticket/api/tickets.ts core/web/ui/src/entities/ticket/index.ts core/web/ui/src/entities/ticket/model/types.ts core/web/ui/src/entities/ticket/ui/BoardCard.svelte core/web/ui/src/features/filter-tickets/index.ts core/web/ui/src/features/filter-tickets/model/filter.test.ts core/web/ui/src/features/filter-tickets/model/filter.ts core/web/ui/src/features/filter-tickets/ui/FilterBar.svelte core/web/ui/src/pages/review/model/tab.test.ts core/web/ui/src/pages/review/model/tab.ts core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/widgets/board/index.ts core/web/ui/src/widgets/board/model/columns.test.ts core/web/ui/src/widgets/board/model/columns.ts core/web/ui/src/widgets/board/ui/Board.svelte core/web/ui/src/widgets/frame/model/pages.test.ts core/web/ui/src/widgets/frame/model/pages.ts core/web/ui/src/widgets/frame/ui/Frame.svelte core/web/web.go core/web/web_test.go docs/COMMANDS.md docs/PHONE.md internal/cli/web.go internal/cli/web_source.go internal/cli/web_test.go
- **2026-12-26 12:53 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 13:04 · Sascha** — Answer to the bug hunt: finished is now read off the very file shown, by the lanes of the ticket's own board; tickets of other boards stay in the list and name their board, as leaving them out would hide work; unread files are named above the lanes. Back: Chromium sends no hashchange when the filter in the address differs too, so the tab itself stayed wrong; popstate it is. The double ticket on Epics is fixed too (oncePerTicket in board()); Epics by board and its unread files are J7XP5R.
- **2026-12-26 13:04 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 13:05 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 13:05 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 13:05 · Sascha** — waiting: bug hunt round 2 (background agent) since 13:05
- **2026-12-26 13:08 · Sascha** — bughunt: change: blocker: internal/cli/web_source.go:84 - class: a ticket lying in two files under tickets/ is judged by two different files: the cards are now reduced to the file written last (oncePerTicket), but the index built inside boardIndex still holds whichever file List read last, and everything beside the lane comes from that index: done on the card (cards(), ix.Satisfied), done X of Y (Epics(), epic.Count), the open check of the no-epic list (Unassigned(), epic.Unassigned), and the finished check in SetClosed, which calls boardIndex itself; Ticket() opens a third choice, the first file by name. Example: older file "done", newer file "todo", the older read last: All tickets lists it open in todo; its epic card says lane=todo done=true and the epic 1/1; outside an epic it is missing from "in no epic"; the other way round the card says lane=done done=false and the open epic 0/1, and a finished ticket is listed in "in no epic". In the opened ticket the lane can differ from the card just clicked (card todo, detail done). Counting by the last-read file is older than the ticket; new in 8356e1053 is that card lane and done contradict each other. ran: scratch test over /api/tickets, /api/unassigned, /api/epics and /api/tickets/<id> with both orders of lane and date (2 of 4 orders wrong in the lists)
- **2026-12-26 13:08 · Sascha** — bughunt: pre-existing: core/link/link.go:200 - class: whether a ticket is finished is asked of the lanes of the default board, whatever board the ticket runs on; reaches the Epics tab through core/epic/epic.go:895 (no-epic list) and core/epic/epic.go:824 (done X of Y), and jaira epic ls through the same calls. Example: board bugs with a terminal lane "fixed" and a working lane "done": a ticket in bugs/fixed is listed as open in "in no epic", one in bugs/done is missing there, while the All tickets tab shows exactly the opposite (correct) for both. blame: ebe430563 and 9cb410a73 (before the ticket); ran: scratch test over /api/tickets and /api/unassigned
- **2026-12-26 13:08 · Sascha** — hunt report: 2 findings, 1 change (blocker), 1 pre-existing, both as notes on V9S8RN | read as a diff since ad026b180: internal/cli/web_source.go, internal/cli/web.go, core/web/web.go, their tests, the page sources, docs/COMMANDS.md; new to the list: .jaira/tags; the committed dist equals a fresh build | not checked: the page in a real browser, only its sources and the API answers
- **2026-12-26 13:08 · Sascha** — bughunt: done at 8356e1053 - 2 findings (1 change, 1 pre-existing) in 16 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: .jaira/tags README.md core/release/notes/V9S8RN.md core/web/ui/dist/assets/index-BK4DXFcX.css core/web/ui/dist/assets/index-Cz_65VCf.css core/web/ui/dist/assets/index-DNa7X2Hm.js core/web/ui/dist/assets/index-vQoMF1Do.js core/web/ui/dist/index.html core/web/ui/src/app/App.svelte core/web/ui/src/entities/lane/ui/LaneBadge.svelte core/web/ui/src/entities/ticket/api/tickets.ts core/web/ui/src/entities/ticket/index.ts core/web/ui/src/entities/ticket/model/types.ts core/web/ui/src/entities/ticket/ui/BoardCard.svelte core/web/ui/src/features/filter-tickets/index.ts core/web/ui/src/features/filter-tickets/model/filter.test.ts core/web/ui/src/features/filter-tickets/model/filter.ts core/web/ui/src/features/filter-tickets/ui/FilterBar.svelte core/web/ui/src/pages/review/model/tab.test.ts core/web/ui/src/pages/review/model/tab.ts core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/widgets/board/index.ts core/web/ui/src/widgets/board/model/columns.test.ts core/web/ui/src/widgets/board/model/columns.ts core/web/ui/src/widgets/board/ui/Board.svelte core/web/ui/src/widgets/frame/model/pages.test.ts core/web/ui/src/widgets/frame/model/pages.ts core/web/ui/src/widgets/frame/ui/Frame.svelte core/web/web.go core/web/web_test.go docs/COMMANDS.md docs/PHONE.md internal/cli/web.go internal/cli/web_source.go internal/cli/web_test.go core/web/ui/dist/assets/index-Dqkp7YsP.js
- **2026-12-26 13:09 · Sascha** — testing: class: one ticket, two sources that disagree (two files; a ref and a filed copy); example: Epics says lane todo and done at once; fix: at the cause, boardIndex keeps one state per ticket before the index is built. Seen beside it: Open lists a ticket filed in the logbook whose ref still says signoff. The pre-existing finding is J7XP5R.
- **2026-12-26 13:09 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 13:14 · Sascha** — Two files: fixed in boardIndex (internal/cli/links.go), so jaira epic and jaira links follow too; the opened ticket reads the same file as its card (webSource.shown). A ticket filed here whose ref is still open needs no guard: Syncer.Extra leaves it out, the test holds it.
- **2026-12-26 13:14 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 13:14 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 13:14 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
