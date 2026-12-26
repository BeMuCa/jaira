---
id: 01M6H72R30DJETQF6HNJV9S8RN
title: "jaira web bekommt eine Tab-Leiste; Tab 'Alle Tickets' zeigt jedes offene Ticket in der Spalte seiner Lane"
status: in-progress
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
updated-at: 2026-12-26T12:22:27Z
updated-by: Sascha
claimed-by: NVV6MG-784000
claimed-at: 2026-12-26T12:11:16Z
question: "Look of tabs and board, two choices with a recommendation: see the newest note and ~/.claude/acceptance/jaira/mock-v9s8rn"
---

# jaira web bekommt eine Tab-Leiste; Tab 'Alle Tickets' zeigt jedes offene Ticket in der Spalte seiner Lane

## Definition of Done

- [ ] Tab-Leiste oben; die heutige Epic-Ansicht liegt unveraendert unter einem Tab 'Epics'; Test in core/web
- [ ] Tab 'Alle Tickets': jedes offene Ticket des Boards genau einmal, in Spalten in der Lane-Reihenfolge von /api/lanes, mit derselben Filterleiste; Test fuer einen neuen GET-Endpunkt
- [ ] Der gewaehlte Tab steht in der Adresse; ein Link oeffnet denselben Tab
- [ ] jaira web --help und docs/COMMANDS.md beschreiben die Tabs; eine Zeile in core/release/notes/<ID>.md
- [ ] Die Seite folgt dem Grundrahmen aus N5Q921 (shadcn-svelte) und ist am Rechner und am Handy gut zu bedienen; bei 390 und 1440 px geprueft, hell und dunkel, mit Screenshots (decision Alex 2026-12-26: eigenes UI/UX nach Standards)
- [ ] edges of the board: 0 tickets, 300 tickets, a lane /api/lanes does not have, a very long title, tag or lane name, a ticket with two files: nothing is lost or shown twice, and at 390 px the page does not scroll sideways

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Entwurf der Tab-Leiste und des Boards (Rechner, Handy, hell, dunkel) als Frage an den Teamlead
- [x] GET /api/tickets: jedes offene Ticket genau einmal, Tests in core/web und internal/cli
- [~] entities/ticket + widgets/board: Spalten in Lane-Reihenfolge, unbekannte Lanes dahinter, Test
- [ ] Tabs in der Epics-Seite, Tab als #tickets in der Adresse, Filter bleibt beim Wechsel, Test
- [ ] Aussehen nach dem entschiedenen Entwurf, Handy und Rechner, Tastatur
- [ ] Hilfetext, docs/COMMANDS.md, core/release/notes/V9S8RN.md, dist bauen
- [ ] Browserlauf bei 390 und 1440 px, hell und dunkel, mit Screenshots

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
