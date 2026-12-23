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
updated-at: 2026-12-23T10:31:16Z
updated-by: Sascha
claimed-by: NX2CFP-3279207
claimed-at: 2026-12-23T10:11:18Z
outcome-what: "Reports-Knopf im Kopf der Overview oeffnet ein Fenster: Liste der Tickets mit Berichten, ein Ticket oder alle (neueste zuerst, zehn auf einmal), ungelesene mit 'new', Translate je Bericht auf Knopfdruck, die Uebersetzung liegt am Bericht. '<n> waiting for <Person>' steht in der Overview statt im Band. Das Band hat keine Leerzeilen und keine Ueberschrift mehr, jede Zeile bleibt eine Zeile. 'Execute still at work' verschwindet, sobald das Ticket die Lane wechselt oder Execute endet."
outcome-why: "Das Fenster war nur ueber 'Held back:' erreichbar und danach nicht wiederzufinden, die Berichte standen in drei Sprachen, und das Band war zu hoch."
outcome-resolves: "Die Person findet die Berichte jederzeit wieder, je Ticket oder alle, und liest sie in ihrer Sprache; das Band braucht 2 statt 6 bis 7 Zeilen."
review-summary: |-
  register.tsx changeReports: cuts the ticket out of the key by hand; filter.ts ticketOfKey does that - export and use it
  texts.ts reportsNone: the same sentence as filterWords.none - use that one
  texts.ts overviewWords.reports: the same word as t.paneReports, which overview-pane.tsx can import - use that one
  types/index.d.ts theirsOpen, texts.ts head comment, register.tsx head comment: still say the band shows the teammates' tickets, that only the Acceptance pane translates, and 'the pane per ticket' - say what is true now
round: 2
back-from: critique
back-by: lane
back-count: 1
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
