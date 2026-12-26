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
updated-at: 2026-12-26T12:47:47Z
updated-by: Sascha
claimed-by: NVV6MG-784000
claimed-at: 2026-12-26T12:11:16Z
question: ""
outcome-what: "jaira web: the page Epics is now Board with the tabs 'All tickets' (new: every open ticket in the column of its lane, GET /api/tickets) and 'Epics' (as before); tab in the address as a hash, one filter for both; on a phone one lane at a time with a row of lanes to jump, filters behind a button"
outcome-why: "a ticket inside an epic was only seen there, and there was no place for the views the follow-up tickets build"
outcome-resolves: "DoD 1-8, proofs on the items; 9 is a person's. Checked: concurrency (reads only, under the source's lock; the load started last writes the page), error paths (failed load says so, 'Loading' until the first answer), unusual input (unknown lane, two files, long names, 255 tickets), permissions (GET only, behind the same host guard)"
executed-by: opus-5-6 medium
review-summary: "none"
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "made the Column type private, nobody imports it; BoardCard and TicketCard stay two: one drags, names its lane and its epic member, the other does none of it; Open in web_source.go shares card() and boardPlace() with cards(), but does not read the filed tickets it would drop"
---

# jaira web bekommt eine Tab-Leiste; Tab 'Alle Tickets' zeigt jedes offene Ticket in der Spalte seiner Lane

## Definition of Done

- [x] Tab-Leiste oben; die heutige Epic-Ansicht liegt unveraendert unter einem Tab 'Epics'; Test in core/web
  proof: core/web/ui/src/pages/review/ui/ReviewPage.svelte (Tabs.Content value=epics); core/web/ui/src/pages/review/model/tab.test.ts; TestOpenTickets in core/web/web_test.go
- [x] Tab 'Alle Tickets': jedes offene Ticket des Boards genau einmal, in Spalten in der Lane-Reihenfolge von /api/lanes, mit derselben Filterleiste; Test fuer einen neuen GET-Endpunkt
  proof: TestWebListsEveryOpenTicketOnce (internal/cli/web_test.go), TestOpenTickets (core/web/web_test.go), core/web/ui/src/widgets/board/model/columns.test.ts; FilterBar shared in ReviewPage.svelte
- [x] Der gewaehlte Tab steht in der Adresse; ein Link oeffnet denselben Tab
  proof: core/web/ui/src/pages/review/model/tab.test.ts; browser run: #tickets, #epics, Back and Forward
- [x] jaira web --help und docs/COMMANDS.md beschreiben die Tabs; eine Zeile in core/release/notes/<ID>.md
  proof: internal/cli/web.go (Long), docs/COMMANDS.md row 'jaira web', core/release/notes/V9S8RN.md
- [x] Die Seite folgt dem Grundrahmen aus N5Q921 (shadcn-svelte) und ist am Rechner und am Handy gut zu bedienen; bei 390 und 1440 px geprueft, hell und dunkel, mit Screenshots (decision Alex 2026-12-26: eigenes UI/UX nach Standards)
  proof: browser run at 390 and 1440 px, light and dark: ~/.claude/acceptance/jaira/feat-v9s8rn/*.png
- [x] edges of the board: 0 tickets, 300 tickets, a lane /api/lanes does not have, a very long title, tag or lane name, a ticket with two files: nothing is lost or shown twice, and at 390 px the page does not scroll sideways
  proof: columns.test.ts (300 tickets, unknown lane); TestWebListsEveryOpenTicketOnce (two files); browser run with 255 open tickets, a title of 220 W, a tag of 90 and a lane of 87 characters: no sideways scroll at 390 px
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
