---
id: 01MAMZ8F95MT5XGB3E8KWNVF8M
title: "Cockpit: Reports ist ein Reiter im Overview, und jeder Bericht steht beim Ticket seines Workers"
status: critique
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
updated-at: 2026-12-24T23:08:19Z
updated-by: Sascha
claimed-by: NVV6MG-838256
claimed-at: 2026-12-24T21:28:45Z
outcome-what: "Reports is the Overview's fourth tab with the number of new reports; the separate window is gone and the band buttons, /cockpit report and /cockpit ticket open that tab. A report without a status line is filed under the sender's ticket: the session's record by address (written from the start line on), else a name with the handle beside its role word, else the text."
outcome-why: "Reports looked like a tab and opened a second window, and two reports of 2026-12-24 stood under each other's ticket."
outcome-resolves: "Tab, 80 columns, all paths, the two messages and the four hunt findings are tested. Open: a person looks at the four tabs."
review-summary: "register.tsx sorted(): put ticketOf(peerName(report)) back as the last resort after the text"
review-gaps: "Removed: two over-long comment lines rewrapped, nothing else to take out; no unused import, no orphaned text (noRoomReports and the cockpit-ticket pane went with the change). Left: reportsTab is the old window's drawing moved, not rewritten; readRecords reads the store once per message of another session, which is rare."
hunt-verdict: "fail: 4 change findings of e62da2a32, 2 blockers (wrong ticket by stale record, by a name that only looks like a handle)"
test-verdict: "pass: affected groups green on e62da2a32; whole cockpit suite is the teamlead's"
round: 3
back-from: critique
back-by: lane
back-count: 1
---

# Cockpit: Reports ist ein Reiter im Overview, und jeder Bericht steht beim Ticket seines Workers

## Definition of Done

- [x] Reports ist ein Reiter wie Queue, Log und Workers: gleiche Stelle, gleicher aktiver Zustand, kein zweites Fenster; Zahl der ungelesenen am Reiter (decision Alex 2026-12-24)
  proof: board.test.ts 'it is a tab like the others: same place, the open one marked, no second window'; overview-pane.tsx tabButton('reports')
- [x] Im Reiter: Liste der Tickets, Oeffnen eines Tickets und aller Berichte, zurueck, Uebersetzen, aeltere, alles wie bisher im Fenster; nichts faellt weg
  proof: board.test.ts group 'the Reports tab (DY4JXP, WNVF8M)': list, one, all, older, newest, Translate, Original; register.tsx reportsTab
- [x] Alle anderen Wege zu den Berichten (Knoepfe im Band, /cockpit report <ID>) oeffnen das Overview mit diesem Reiter; das alte Fenster gibt es nicht mehr
  proof: board.test.ts '/cockpit report opens the tab on the ticket, or on the list; with no room for a pane it answers in text' and 'held tickets stay on one line'; register.tsx openReports, no cockpit-ticket pane left
- [x] Ein Bericht ohne Statuszeile gehoert zum Ticket des Absenders (Name oder Tab der Sitzung), erst danach zaehlt der Text; Test mit den beiden Nachrichten vom 2026-12-24
  proof: triage.test.ts '/tmp is full, sent by RQ4TKC' and 'a blocked ticket, sent by N5Q921'; register.tsx senderTicket
- [x] Kopfzeile passt in 80 Spalten
  proof: board.test.ts 'Overview: the tabs and Close on one line that fits 80 columns' with Reports (240)
- [ ] seen by a person: Overview geoeffnet, zwischen allen vier Reitern gewechselt
- [x] core/release/notes/WNVF8M.md
  proof: core/release/notes/WNVF8M.md
- [x] Eingabeklassen beim Absender: Kennung mit und ohne Ziffer im Namen (N5Q921, KTASHP), Name ohne Ticket aber Sitzung bekannt, Name mit mehreren Tickets (Teamlead), Subagent ohne Namen, Task-Notification; Statuszeile geht immer vor; Kurzfassung im Chat und Ablage nennen dasselbe Ticket
  proof: triage.test.ts group 'a report belongs to the ticket of its sender (WNVF8M)'; board.test.ts 'the record names the ticket from the start line on, and the next one after another start'
- [x] Ohne Board und bei nicht lesbarem Board zeigt das Overview den Reiter Reports; Berichte gelten nur als gelesen, solange der Reiter wirklich offen ist
  proof: board.test.ts 'nothing kept, and a board that cannot be read', 'without a board /cockpit report opens the tab too', 'a report that comes in while another tab is shown is counted on the tab and stays new'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] failing test: the two messages of 2026-12-24 and the sender classes
- [x] senderTicket: status line, then the sender's session record or name, then the text; digest gets the same ticket
- [x] Reports as fourth tab of drawOverview with the unread count; drawing moves out of the old pane, old pane removed
- [x] band buttons, /cockpit report, /cockpit ticket open the Overview on that tab, text only where no pane has room
- [x] tests moved to the tab, 80 columns, no board, unread board, tab left = nothing read
- [x] README, usage text, release note, shipped hashes

## Progress
- **2026-12-24 21:28 · Sascha** — teamlead 2026-12-24: based on feat/rq4tkc, whose worker still adds fixes; merge it before the review. It goes into the release with that stack. Do not try the plugin in a live session of others. TMPDIR under ~/.cache; run only the affected test groups, 'heavy --small'; the whole cockpit suite is the teamlead's.
- **2026-12-24 21:28 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 21:31 · Sascha** — decision (worker 2026-12-24): '/cockpit report [ID]' opens the Overview on the Reports tab, as DoD 3 says, and prints the full text into the chat only where no pane can be placed. The model reads reports with its own tool (mcp report), so nothing it needs goes away. '/cockpit ticket ID' stays and does the same.
- **2026-12-24 21:31 · Sascha** — decision (worker 2026-12-24): a press on the Reports tab always starts on the list of tickets, as the old button did; the list marks nothing as read.
- **2026-12-24 21:44 · Sascha** — waiting: affected cockpit test groups (heavy --small, queued behind other repos' runs) since 21:36; code, README and release note are written, uncommitted. Test runner: a scratch copy of the plugin with describe.only, board.test.ts and the small files side by side.
- **2026-12-24 22:12 · Sascha** — waiting: affected cockpit test groups, four parts (heavy --small) since 21:50; machine load ~16, so 5 s test timeouts there are load, not findings - rerun them
- **2026-12-24 22:32 · Sascha** — critique: whole diff read, nothing to change. Let stand: two ways to know the sender (its record by address, then its name) because a record needs a Herdr pane and a name is written by a model; the overviewReading atom, because the tab opens before the board is read and 'could not be read' would be false for that second.
- **2026-12-24 22:33 · Sascha** — waiting: bug hunt (background agent) and the affected test groups on the merged state e62da2a32 since 22:33
- **2026-12-24 22:38 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:385 (senderTicket) with :3076 (writeRecord, called only from turn.complete :4201) and :4150 (isStart) - class: the session record it trusts is not the ticket the session carries now. (1) Too late: it is written only when a turn ends, so a worker's messages out of its whole first turn have no record; where its name names no ticket the report goes under the ticket its text names most, the old mistake. (2) Never renewed: 'carrying' is set once per process, so a second '/jaira-worker T8QS1Y' in a session started with K7P2QX, after /clear too, keeps writing K7P2QX, and that record goes before the name and the text: every report without a status line about T8QS1Y is filed under K7P2QX. The lines that set carrying are older, but reports are filed by the record only since 10f4d4811, so change; ran: scratch copy, claude plugin test: after the start line no session: key in the store; after start K7P2QX, turn, start T8QS1Y, turn the record says K7P2QX, the same with a session.end and a new session id between (not tried in a live /clear: whether it reloads the module is unchecked)
- **2026-12-24 22:38 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/digest.ts:42 (ticketOfName), used by core/mod/builtin/jaira-cockpit/hooks/register.tsx:385 - class: a session name with exactly one word shaped like a handle counts as the sender's ticket and goes before the text, whether or not it is a ticket or the sender carries it. Examples: 'Fix SHA256 check' -> SHA256, 'Release plan 2026Q4' -> 2026Q4, 'Teamlead RQ4TKC release' -> RQ4TKC for whatever that teamlead writes about. The report is then listed under a ticket that does not exist, and asksOn asks jaira about that one, so the real ticket's question is not put first. The other way round a worker's name with the id in small letters ('Jaira-worker wnvf8m ...', which startOf accepts) gives nothing. ran: scratch copy, claude plugin test: 'ticket K7P2QX: question - merge K7P2QX today?' from a session named 'Fix SHA256 check' -> /cockpit report lists only SHA256; before 10f4d4811 the text went first
- **2026-12-24 22:38 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2043-2050 (openOverview) - class: the tab is read before the board is and set again after it, so a tab chosen meanwhile is thrown back; the board read takes seconds. Example: Overview open on Queue, Overview pressed again in the band, Log pressed while jaira list runs: the pane jumps back to Queue; the same for a Held back button or /cockpit report pressed meanwhile: its Reports tab is replaced. Before 10f4d4811 the tab was read after the board. ran: scratch copy, claude plugin test with jaira list held: Log is primary, after the release Queue is
- **2026-12-24 22:38 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:534 (openReports passes board?.dir) - class: 'board' undefined means not looked for yet, but the Overview says 'No jaira board here.' for it. Example: a session that carries a ticket never looks (refreshBoard returns at carries), so /cockpit report there and then the Queue, Log or Workers tab denies a board that exists; workers() at :3444 looks for it first. ran: scratch copy, claude plugin test: start line K7P2QX in /repo with a board, /cockpit report, Queue tab
- **2026-12-24 22:38 · Sascha** — hunt report: 4 findings, all change (2 blockers), notes on WNVF8M | read whole: register.tsx, digest.ts, filter.ts, frame.ts, sessions.ts, overview-pane.tsx, phone-overview.ts; read only as the ticket's diff: texts.ts, types/index.d.ts, README.md, WNVF8M.md, triage.test.ts; board.test.ts only in the parts used; shipped.sha256 not read | not checked: a live /clear, a live cross-session message, how a real session is named. The hunter saw the ticket's goal, outcome and notes once (a full jaira show before the skill was read), so its eyes were not fully fresh
- **2026-12-24 22:38 · Sascha** — bughunt: done at e62da2a32 - 4 findings (4 change, 0 pre-existing) in 7 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/digest.ts core/mod/builtin/jaira-cockpit/hooks/filter.ts core/mod/builtin/jaira-cockpit/hooks/frame.ts core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/phone-overview.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/sessions.ts core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/triage.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/WNVF8M.md core/shipped/shipped.sha256
- **2026-12-24 22:40 · Sascha** — Fix round 1, four hunt findings at the cause: a name counts only beside jaira-worker/dispatcher/role-lane (a handle-shaped word alone proves nothing); the record is written on the start line and a later start line for another ticket replaces what the session carries (a single lane of the same ticket does not); the tab is set before the board read, so a later choice stands; openReports looks for the board as workers() does. waiting: tests of these groups (heavy --small) since 22:40
- **2026-12-24 23:04 · Sascha** — critique: register.tsx sorted() lost the last resort of before: a name with a handle but no role word ('Worker K7P2QX') where the text names no ticket. 3b97afa2b was committed with that test red (triage.test.ts 'without a ticket in its words, the sender names it'); put ticketOf(peerName) back at the end.
