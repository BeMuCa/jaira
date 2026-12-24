---
id: 01MAMZ8F95MT5XGB3E8KWNVF8M
title: "Cockpit: Reports ist ein Reiter im Overview, und jeder Bericht steht beim Ticket seines Workers"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Im Overview des Cockpits oeffnet Reports an derselben Stelle wie Queue, Log und Workers, und neben jedem Worker steht sein eigener letzter Bericht."
context: |-
  Alex am 2026-12-24 mit Bildschirmfoto: man versteht nicht, dass Reports ein neues Fenster oeffnet, statt an derselben Stelle zu zeigen.
  Heute: Queue, Log und Workers sind Reiter, Reports steht daneben als gleicher Knopf, oeffnet aber ein zweites Fenster (openReports in register.tsx, 'Not a tab' in overview-pane.tsx).
  Auf demselben Foto: bei N5Q921 stand der Bericht des Workers von RQ4TKC ('/tmp on this machine is full') und bei RQ4TKC die Frage von N5Q921. Beide Nachrichten nannten das andere Ticket im Text.
  Stelle: register.tsx:342, ohne Statuszeile wird das Ticket erst aus dem Text genommen (ticketOf(said)) und erst danach aus dem Namen des Absenders.
definition-of-done: "Reports ist ein Reiter wie Queue, Log und Workers: gleiche Stelle, gleicher aktiver Zustand, kein zweites Fenster; Zahl der ungelesenen am Reiter (decision Alex 2026-12-24)"
tags:
  - cockpit
blocked-by: []
related: []
follows: 01MAMHS19TA0PY979EXJRQ4TKC
commits: []
created-at: 2026-12-24T21:28:05Z
updated-at: 2026-12-24T22:12:11Z
updated-by: Sascha
claimed-by: NVV6MG-838256
claimed-at: 2026-12-24T21:28:45Z
---

# Cockpit: Reports ist ein Reiter im Overview, und jeder Bericht steht beim Ticket seines Workers

## Definition of Done

- [ ] Reports ist ein Reiter wie Queue, Log und Workers: gleiche Stelle, gleicher aktiver Zustand, kein zweites Fenster; Zahl der ungelesenen am Reiter (decision Alex 2026-12-24)
- [ ] Im Reiter: Liste der Tickets, Oeffnen eines Tickets und aller Berichte, zurueck, Uebersetzen, aeltere, alles wie bisher im Fenster; nichts faellt weg
- [ ] Alle anderen Wege zu den Berichten (Knoepfe im Band, /cockpit report <ID>) oeffnen das Overview mit diesem Reiter; das alte Fenster gibt es nicht mehr
- [ ] Ein Bericht ohne Statuszeile gehoert zum Ticket des Absenders (Name oder Tab der Sitzung), erst danach zaehlt der Text; Test mit den beiden Nachrichten vom 2026-12-24
- [ ] Kopfzeile passt in 80 Spalten
- [ ] seen by a person: Overview geoeffnet, zwischen allen vier Reitern gewechselt
- [ ] core/release/notes/WNVF8M.md
- [ ] Eingabeklassen beim Absender: Kennung mit und ohne Ziffer im Namen (N5Q921, KTASHP), Name ohne Ticket aber Sitzung bekannt, Name mit mehreren Tickets (Teamlead), Subagent ohne Namen, Task-Notification; Statuszeile geht immer vor; Kurzfassung im Chat und Ablage nennen dasselbe Ticket
- [ ] Ohne Board und bei nicht lesbarem Board zeigt das Overview den Reiter Reports; Berichte gelten nur als gelesen, solange der Reiter wirklich offen ist

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [ ] failing test: the two messages of 2026-12-24 and the sender classes
- [ ] senderTicket: status line, then the sender's session record or name, then the text; digest gets the same ticket
- [ ] Reports as fourth tab of drawOverview with the unread count; drawing moves out of the old pane, old pane removed
- [ ] band buttons, /cockpit report, /cockpit ticket open the Overview on that tab, text only where no pane has room
- [ ] tests moved to the tab, 80 columns, no board, unread board, tab left = nothing read
- [ ] README, usage text, release note, shipped hashes

## Progress
- **2026-12-24 21:28 · Sascha** — teamlead 2026-12-24: based on feat/rq4tkc, whose worker still adds fixes; merge it before the review. It goes into the release with that stack. Do not try the plugin in a live session of others. TMPDIR under ~/.cache; run only the affected test groups, 'heavy --small'; the whole cockpit suite is the teamlead's.
- **2026-12-24 21:28 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 21:31 · Sascha** — decision (worker 2026-12-24): '/cockpit report [ID]' opens the Overview on the Reports tab, as DoD 3 says, and prints the full text into the chat only where no pane can be placed. The model reads reports with its own tool (mcp report), so nothing it needs goes away. '/cockpit ticket ID' stays and does the same.
- **2026-12-24 21:31 · Sascha** — decision (worker 2026-12-24): a press on the Reports tab always starts on the list of tickets, as the old button did; the list marks nothing as read.
- **2026-12-24 21:44 · Sascha** — waiting: affected cockpit test groups (heavy --small, queued behind other repos' runs) since 21:36; code, README and release note are written, uncommitted. Test runner: a scratch copy of the plugin with describe.only, board.test.ts and the small files side by side.
- **2026-12-24 22:12 · Sascha** — waiting: affected cockpit test groups, four parts (heavy --small) since 21:50; machine load ~16, so 5 s test timeouts there are load, not findings - rerun them
