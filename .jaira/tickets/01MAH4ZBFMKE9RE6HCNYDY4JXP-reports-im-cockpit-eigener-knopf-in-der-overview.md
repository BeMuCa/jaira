---
id: 01MAH4ZBFMKE9RE6HCNYDY4JXP
title: "Reports im Cockpit: eigener Knopf in der Overview, je Ticket oder alle, mit Uebersetzung auf Knopfdruck"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Die Person findet die Berichte der Worker jederzeit wieder, sieht sie nach Ticket oder alle zusammen und kann sie in ihrer eigenen Sprache lesen."
context: |-
  Was falsch ist: das Fenster mit den Berichten eines Tickets ('Reports') oeffnet sich nur ueber einen Klick auf das Ticket hinter 'Held back:'. Damit gelten die Berichte als gelesen, das Ticket verschwindet aus der Zeile, und nach dem Schliessen findet die Person das Fenster nicht wieder. Es bleibt nur der Befehl '/cockpit ticket <ID>', den niemand kennt.
  Das Zweite: die Berichte stehen in der Sprache, in der sie geschrieben wurden, also Deutsch, Englisch oder Russisch durcheinander. Die Einstellung 'language' in ~/.jaira/settings.json wirkt dort nicht.
  Ausloeser: Alex, 23.12.2026, am ersten Tag mit 0.6.14.
  Wunsch von Alex: ein Knopf 'Reports' in der Overview, oben neben den Workern. Dort klickt man einzelne Tickets an oder sieht alles, was da ist.
  Schon da: Overview in core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx und overview.ts; das Ticket-Fenster in register.tsx (Pane, openTicket, readReports); die Ablage in filter.ts (10 Berichte und 20 zurueckgehaltene je Ticket, 20 Tickets); eine Uebersetzung mit Haiku samt Speicher fuer die Review-Notizen in register.tsx (rephrased, translatePrompt). Diese wiederverwenden, keine zweite bauen.
definition-of-done: "Die Overview hat oben neben den Workern einen Knopf 'Reports'; er ist auch da, wenn nichts zurueckgehalten ist; Test (Entscheidung Alex 23.12.2026)"
tags:
  - cockpit
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T09:51:00Z
updated-at: 2026-12-23T10:48:20Z
updated-by: Sascha
claimed-by: NX2CFP-3279207
claimed-at: 2026-12-23T10:11:18Z
outcome-what: "Reports-Knopf im Kopf der Overview oeffnet ein Fenster: Liste der Tickets mit Berichten, ein Ticket oder alle (neueste zuerst, zehn auf einmal), ungelesene mit 'new', Translate je Bericht auf Knopfdruck, die Uebersetzung liegt am Bericht. '<n> waiting for <Person>' steht in der Overview statt im Band. Das Band hat keine Leerzeilen und keine Ueberschrift mehr, jede Zeile bleibt eine Zeile. 'Execute still at work' verschwindet, sobald das Ticket die Lane wechselt oder Execute endet."
outcome-why: "Das Fenster war nur ueber 'Held back:' erreichbar und danach nicht wiederzufinden, die Berichte standen in drei Sprachen, und das Band war zu hoch."
outcome-resolves: "Die Person findet die Berichte jederzeit wieder, je Ticket oder alle, und liest sie in ihrer Sprache; das Band braucht 2 statt 6 bis 7 Zeilen."
review-summary: none
round: 5
back-from: testing
back-by: lane
back-count: 2
review-gaps: "made readReports' isTold required (its default lost its last caller); left reportsOf building the ticket list for every view (twenty tickets, cheap); round 2 over the fix: nothing to remove"
test-verdict: "pass: whole cockpit suite green in 4 shards (exit 0), go build/vet and core/mod, core/release tests green; DoD 1-9 checked in the tree; live in a terminal: list, one ticket, all, Translate with Haiku, back, band measured at 80/120/200 columns; a store that refuses the translation leaves the original and says so; a report arriving while the model is asked and the translation both land"
hunt-verdict: "fail: translating arrivals without a press misses reports already read, and pays again each minute where the store refuses writes"
---

# Reports im Cockpit: eigener Knopf in der Overview, je Ticket oder alle, mit Uebersetzung auf Knopfdruck

## Definition of Done

- [x] Die Overview hat oben neben den Workern einen Knopf 'Reports'; er ist auch da, wenn nichts zurueckgehalten ist; Test (Entscheidung Alex 23.12.2026)
  proof: hooks/overview-pane.tsx key overview-reports; test 'the button is there with nothing kept, on every tab and on a board that cannot be read'
- [x] Das Fenster zeigt die Tickets mit Berichten zum Anklicken und eine Ansicht mit allen Berichten, neueste zuerst; gelesene bleiben sichtbar, ungelesene sind erkennbar; Test (Entscheidung Alex 23.12.2026)
  proof: hooks/filter.ts reportsIn/reportTickets; tests 'lists the tickets, newest first, read ones too' and 'all reports, newest first across tickets, ten at a time'
- [x] Aus dem Bericht eines Tickets fuehrt ein Knopf zurueck zur Liste; Test
  proof: register.tsx key reports-back; test 'lists the tickets, newest first, read ones too; a ticket shows its reports and leads back'
- [x] Ein Knopf uebersetzt die gezeigten Berichte in die eingestellte Sprache, nur auf Druck; das Original bleibt erreichbar, Uebersetztes wird nicht zweimal bezahlt, und ohne eingestellte Sprache fehlt der Knopf; Test (Entscheidung Alex 23.12.2026)
  proof: register.tsx translateReports; tests 'Translate asks only when pressed, once per report', 'pressed off and on again while the model is asked', 'no language set: no Translate'; live in a terminal with Haiku on E75R4Q
- [x] Scheitert die Uebersetzung, steht das Original da und ein Satz sagt es; Test
  proof: test 'a translation that fails leaves the original and says so; the next press asks again'
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/DY4JXP.md
- [x] Der Knopf '<n> waiting for <andere Person>' steht nicht mehr im Band ueber der Eingabe, sondern in der Overview; Test (Entscheidung Alex 23.12.2026)
  proof: overview-pane.tsx key overview-theirs; test 'only the person's own and nobody's tickets get buttons and count; the teammates' sit in one line of the Overview that opens'
- [x] Das Band ueber der Eingabe braucht weniger Zeilen als vorher, gemessen bei 80, 120 und 200 Spalten vor und nach der Aenderung; was die Person selbst entscheiden muss, bleibt im Band (Entscheidung Alex 23.12.2026)
  proof: live terminal, lines inside the frame before -> after at 200/120/80 columns: one waiting ticket 6/6/7 -> 2/2/2; everything at once (notice, held, threads) 10/12/13 -> 5/5/5; tests 'the band reads top down ... with no blank line between' and 'held tickets stay on one line'
- [x] Eine Meldung im Band, die sich erledigt hat, verschwindet von selbst: '<ID>: Execute still at work after 20 s' steht nicht mehr da, sobald das Ticket die Lane gewechselt hat; Test
  proof: register.tsx settleNotice/dropNotice; tests 'still at work leaves the band once the ticket is in done|filed away'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-23 10:00 · Sascha** — decision (Alex, 2026-12-23): das Band soll weniger Zeilen haben, weil Mods in der Hoehe begrenzt sind. '49 waiting for Berk' hilft im Band nicht und gehoert in die Overview.
- **2026-12-23 10:00 · Sascha** — Stand des Bands am 23.12.2026, 10:52, bei rund 130 Spalten: fuenf Zeilen im Rahmen. Kopfzeile mit Overview; '0E2HAS: Execute still at work after 20 s ...', obwohl das Ticket seit zwei Stunden in done ist; Leerzeile; '49 waiting for Berk'; Leerzeile; Kontextzeile mit Cache und Fragen. Ohne die erledigte Meldung, den Knopf und die Leerzeilen bleiben zwei.
- **2026-12-23 10:11 · Sascha** — teamlead 2026-12-23: der Branch sitzt auf feat/zzg7v8 (ZZG7V8, signoff). Kommt es zurueck, wird es nachgezogen. Volle Testlaeufe einzeln: flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock nice -n 10 <befehl>.
- **2026-12-23 10:11 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 10:15 · Sascha** — decisions before the work: 1) one window for all reports: the existing ticket pane shows list / all / one ticket; 'Reports' in the Overview's head opens it, so there is one drawing and one Translate. 2) What the window shows in full counts as read, as before; the list alone marks nothing. 3) A translation is kept on the report itself in the store: it lives as long as the report and is never paid twice; one Haiku call per report, since all of them in one answer do not fit. 4) '<n> waiting for <person>' goes on top of the Overview's Queue tab, folded. 5) Only the 'still at work' line clears itself (ticket changed lane, or Execute ended); other notices may ask for something and stay until the next.
- **2026-12-23 10:30 · Sascha** — in-progress: the heading 'Waiting for you' went too (the head line already says '<n> waiting for you'); the per-ticket 'by rule / by Haiku' split stays, because DWWQMQ and ZZG7V8 check it - on a narrow band fewer tickets are named and the rest sit behind '+n more', which opens the Reports list. A press of the person kept as a brief line is not counted as new. Checked live in tmux with --plugin-dir (its own store, not the installed cockpit's).
- **2026-12-23 10:31 · Sascha** — critique round 1: register.tsx changeReports: cuts the ticket out of the key by hand; filter.ts ticketOfKey does that - export and use it
texts.ts reportsNone: the same sentence as filterWords.none - use that one
texts.ts overviewWords.reports: the same word as t.paneReports, which overview-pane.tsx can import - use that one
types/index.d.ts theirsOpen, texts.ts head comment, register.tsx head comment: still say the band shows the teammates' tickets, that only the Acceptance pane translates, and 'the pane per ticket' - say what is true now
- **2026-12-23 10:32 · Sascha** — optimize round 1: openReports marks only what it shows as 'new', so a line the cockpit kept about the person's own press stays unread for /cockpit report, unlike before; mark every report shown. Not a cleanup, so back once.
- **2026-12-23 10:32 · Sascha** — waiting: full test run and bug hunt (background agents of this session) since 11:32
- **2026-12-23 10:35 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:497 (openReports) with :4076 (render of the Reports window) - class: a report that comes in while the window is open. 'new', 'read' and the translation are worked out once in openReports, but the render reads the store afresh, so the next redraw (within a minute, the board refresh) draws the report without all three; example: T8QS1Y's reports (or All reports) open and translated, a held-back report arrives: it stands on top as written, without 'new', under a button that says 'Original'; it is not marked read, so the band still says 'Held back: T8QS1Y 1'. The person cannot tell it from one read before. Before this change the render itself marked it read (readReports). Same cause: the open list is not redrawn at all and still says '1 report' a minute later while the store has two; ran: scratch tests on a copy of the mod, session.receive with the window open, clock +60 s (one ticket and All: no ' · new', seen unset; list: old count)
- **2026-12-23 10:35 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2316 (askHaiku) with :584 (translateReport) - edge. class: a model call that never answers; $.model.complete has no timeout unless timeoutMs is given, and none is (filedBy gives one). example: the call for one report hangs: the window says 'translating…' for good and no sentence says it failed; closing the view, coming back and pressing Translate again asks nothing, because translatingReports still holds the hung call, until the mod is reloaded. The Acceptance pane's Translate had no timeout before either, but asks again on the next press; the questions pane (translateAsks) stays busy the same way, that part is older; ran: scratch test, model held, clock +1 h, window left and opened again, Translate pressed (still 'translating…', 1 model call in all)
- **2026-12-23 10:35 · Sascha** — hunt report: 2 findings, both change (1 blocker, 1 edge), as notes on DY4JXP | read whole: board.ts, filter.ts, overview-pane.tsx, register.tsx, texts.ts, types/index.d.ts, release note; tests/board.test.ts not whole: its helpers and the Reports and 'still at work' tests only | not checked: the full test suite was not run, no live terminal; the hunter had seen the ticket's text before starting (jaira show ran beside loading the role), so the eyes were not fully fresh
- **2026-12-23 10:35 · Sascha** — bughunt: done at 764b2c5e0 - 2 findings (2 change, 0 pre-existing) in 8 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/filter.ts core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/DY4JXP.md
- **2026-12-23 10:37 · Sascha** — fix after the hunt: what the window shows is worked out in one place (readShown), run when it opens, when this session keeps a report and each minute while it is open; every Translate has a 90 s limit, the older two panes too, since they share askHaiku
- **2026-12-23 10:37 · Sascha** — waiting: full test run and second bug hunt since 11:37
- **2026-12-23 10:47 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:534 (followReports) - edge. class: a report that is already marked read when the open window first sees it. followReports translates only when readShown found something unread, so such a report is drawn as written under a button that says "Original", with no sentence about it; only pressing Original and then Translate again fixes it. Two ways in: (1) sorted() keeps every message that passes whole with seen: true (register.tsx:355), so a short status line of a worker; (2) another session or a report call read it before the minute came round. example: T8QS1Y open and translated, "Ticket T8QS1Y: review -> signoff, review-verdict=..." arrives: it stands untranslated above the translated one. The existing test misses it because its message is a held one. Not marked blocker because the original is shown and nothing is lost, but it is the rest of the class of the first hunt's blocker (translation part); ran: scratch tests on a copy of the mod, session.receive and a store row with seen: true, clock +60 s (model calls stay 1, button "Original", new report as written)
- **2026-12-23 10:47 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:534 (followReports) with :523 (readShown drops the false of changeReports) - edge. class: a store that refuses writes (full, I/O) while the window is open and translated. The report cannot be marked read, so every minute counts it as new again, and translateReport asks the model again because its answer could not be kept either: one paid call per such report per minute, without a press, until the window is closed. Needs at least one report already translated, else the switch goes off by itself. example: one translated report, one new one, store refuses report: keys; ran: scratch test with storeRefuses, 5 minutes on the clock (model calls 2, 3, 4, 5, 6)
- **2026-12-23 10:47 · Sascha** — hunt report: 2 findings, both change, both edges, as notes on DY4JXP; both sit in followReports taking "unread" for "not translated yet" | read as a diff since 764b2c5e0: register.tsx (with the functions around it), tests/board.test.ts, types/index.d.ts; the other files are unchanged since | not checked: no live terminal, a real 90 s model timeout only through the type docs and the mock, a mod reload while the window is open (reportsOpen starts false again) not tried; of the mod only board.test.ts was run (732 pass, scratch tests included). The hunter had read the ticket text (jaira show ran beside loading the role), so the eyes were not fully fresh
- **2026-12-23 10:47 · Sascha** — bughunt: done at 9624d19c2 - 2 findings (2 change, 0 pre-existing) in 8 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/filter.ts core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/DY4JXP.md
- **2026-12-23 10:48 · Sascha** — decision: nothing is translated without a press any more (DoD 4 'nur auf Druck'). A report that arrives, or '+n older', stands as written; Translate stays beside Original as long as one shown report has no translation. That removes the rule both edges of the second hunt came from instead of adding another.
