---
id: 01MB285TZFGRDW7HC5JPPZ2DQ5
title: "In den Notifications sieht man sofort, was zu welchem Abschnitt gehoert und ob er offen ist"
status: signoff
ready: true
creator: Berk
assignee: Berk
goal: "Wer die Notifications oeffnet, erkennt auf einen Blick, wo ein Abschnitt anfaengt, welche Meldungen dazugehoeren und ob noch aeltere verborgen sind."
context: |-
  Berk am 30.12.2026 nach der Demo zu CN3SY9, mit Screenshot:
  - Die Meldungen stehen so weit links wie die Ueberschriften. Sie sollen eingerueckt sein.
  - Zwischen den Abschnitten fehlt Abstand.
  - Der Pfeil wirkt falsch: bei PR und TAKEN OVER zeigt er 'zu', darunter steht trotzdem eine Meldung. Grund: zugeklappt heisst seit CN3SY9 'nur Neues zeigen', das sieht man dem Pfeil nicht an.
  Vorschlag: Pfeil nach unten, sobald Meldungen darunter stehen; sind aeltere verborgen, eine graue Zeile '2 aeltere, enter zeigt alle'. Pfeil nach rechts nur, wenn nichts darunter steht.
  Code: Zeichnen der Abschnitte in internal/tui/inbox.go auf feat/cn3sy9.
definition-of-done: Meldungen sind unter ihrer Ueberschrift eingerueckt; Test
tags:
  - tui
blocked-by: []
related: []
follows: 01MAVJYVV2K84W0D10DQCN3SY9
commits: []
created-at: 2026-12-30T01:14:04Z
updated-at: 2026-12-30T09:19:39Z
updated-by: Berk
claimed-by: PZ2DQ5-worker
claimed-at: 2026-12-30T05:59:11Z
outcome-what: "Notifications are indented under their heading, a blank line stands between two sections, everything is equally bright, and the arrow points down whenever something stands below. A grey line says how many seen entries are hidden; enter on it shows them."
outcome-why: "Entries stood as far left as headings, sections ran into each other, and a folded section with new entries below had a closed arrow."
outcome-resolves: "layNotes and renderNotifications in internal/tui/inbox.go. Checked: no writes changed, so no concurrency or permission question; input: empty list, one row of height, all new, all seen."
executed-by: opus-5-6 medium
review-summary: "The notification list now shows its structure. Entries are indented under their section heading, a blank line stands between two sections, and no section is grey any more. The arrow points down whenever something stands below the heading, right only when nothing does. If a section hides entries already seen while it shows others, a grey line below says how many ('2 seen, enter shows'); enter on it or on the heading shows them, enter again on the heading folds up. If the last visible entry leaves by itself, the selection goes from that line to the heading. A detail text that just fits no longer loses its last line. Read whole diff and the touched code; tried on a demo board at 150x42 and 80x20."
review-gaps: "note: limit: a section where everything is hidden has only its heading with arrow right and the count, no grey line; the key stands in the footer and, once the heading is selected, on the right - decided in the note of 2026-12-30 06:01, a line below would contradict the arrow"
test-verdict: "pass: go test ./internal/tui -run 'Hidden|Low|Section|Notif|Gone|Comms' green after the fix, before it also Inbox|Chat|Answer|Move|Fold; wintrap and shipped-version checks green on this branch; real board in tmux at 130x40: indent, blank lines, arrows down with '1 seen, enter shows' and to the right on a section with nothing below. Writes nothing new. Item 4 left for the person; whole suite: not run (tests: affected)"
hunt-verdict: "pass: bughunt done at 61a8b5ea1, 1 change fixed, 1 pre-existing fixed; stop-after-fix, no hunt in round 2"
stop-after-fix: "true"
round: 2
back-from: testing
back-by: lane
back-count: 1
review-verdict: "accept: items 1, 2, 3, 5 and 6 are met by code and tests, item 4 waits for the person; no defects found. Green at bd4f182a2: notification, selection and window tests of internal/tui, internal/wintrap, the core/role version test, core/release, go vet, gofmt. The whole suite was not run (tests: affected)"
review-round: 2
review-verdict-gaps: "note: limit: a section where everything is hidden has only its heading with arrow right and the count, no grey line; the key stands in the footer and, once the heading is selected, on the right - decided in the note of 2026-12-30 06:01, a line below would contradict the arrow"
review-check: "1. im Terminal ~/jaira-demo/demo-tui6.sh starten, warten bis 'enter opens the board' da steht, enter - ein Wegwerf-Board mit vier Tickets, nichts davon ist echt; ein neuer Start stellt alles wieder her  2. i druecken - die Meldungen stehen eingerueckt unter ihrer Ueberschrift, zwischen den Abschnitten ist eine Leerzeile, alles ist gleich hell  3. auf die Pfeile schauen - REJECTED zeigt nach rechts, darunter steht nichts; alle anderen zeigen nach unten, darunter steht etwas  4. mit Pfeil runter auf die graue Zeile '1 seen, enter shows' unter PR, enter - die Zeile ist weg, die gesehene Meldung steht da  5. mit Pfeil hoch auf die Ueberschrift PR, enter - gesehene Meldungen klappen wieder ein"
given-back: 0 before round 2
---

# In den Notifications sieht man sofort, was zu welchem Abschnitt gehoert und ob er offen ist

## Definition of Done

- [x] Meldungen sind unter ihrer Ueberschrift eingerueckt; Test
  proof: internal/tui/inbox_test.go TestTheNotificationListIsInSectionsByKind
- [x] Zwischen zwei Abschnitten steht eine Leerzeile; bei wenig Hoehe bleibt die Auswahl sichtbar; Test
  proof: internal/tui/inbox_test.go TestTheNotificationListIsInSectionsByKind (blank line), TestTheSelectedNotificationIsInALowWindow (1 to 13 rows)
- [x] Der Pfeil zeigt nur dann 'zu', wenn unter der Ueberschrift nichts steht; sind aeltere Meldungen verborgen, sagt eine Zeile wie viele und mit welcher Taste sie erscheinen; Test
  proof: internal/tui/inbox_test.go TestEnterFoldsASection, TestEnterOnTheHiddenCountShowsThem, TestSectionsOpenFoldedUpWithOnlyTheNew
- [ ] seen by a person: Notifications auf dem Demo-Board
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/PZ2DQ5.md
- [x] Alle Abschnitte und Meldungen sind gleich hell; Grau trennt nicht mehr zwischen 'du bist dran' und 'nur zur Info'; Test
  proof: internal/tui/inbox_test.go TestTheNotificationListIsInSectionsByKind (no row dimmed but the count of the hidden)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] a row under the entries that says how many are hidden, and arrows by what stands below
- [x] indent, blank line, one brightness
- [x] keep the selection in view with the extra lines
- [x] tests and release note

## Progress
- **2026-12-30 02:04 · Berk** — Berk am 30.12.2026: nicht in hell und dunkelgrau unterteilen, alles hell lassen.
- **2026-12-30 06:01 · Berk** — decision (worker 2026-12-30): the grey line says '2 seen, enter shows', not 'older': hidden are the entries already seen, and one of them can be newer than an unseen one below. It is a row of its own, so enter works on it as on the heading. A section with nothing below has the arrow to the right and its count, no such line.
- **2026-12-30 06:01 · Berk** — decision (worker 2026-12-30): enter on a heading first shows what is hidden and folds up only when nothing is. Before, enter on a folded section whose entries were all visible did nothing you could see.
- **2026-12-30 06:02 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 06:03 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 06:03 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 06:08 · Berk** — waiting: bug hunt (subagent) and the internal/tui test run since 07:08
- **2026-12-30 06:09 · Berk** — bughunt: change: internal/tui/inbox.go:184 - class: the row that counts the hidden entries exists only while the section shows another entry, but the selection can stand on it, so a reload that changes the entries around it takes the selected row away (same at loadInbox:115-124, which then treats it like an entry that left); example: section with one shown and one hidden entry, cursor on '1 seen, enter shows', the shown entry leaves by itself (acked in another worktree, ticket moved on): the detail says 'The selected entry is gone.' though no entry was selected and the hidden one is still there, and enter does nothing until an arrow is pressed; the heading, which now stands for the same hidden entries, would be the row to select; not a blocker, nothing is lost; ran: scratch test in internal/tui (oldAndNew, i, down, inbox.Ack fresh, reload): commsGone=hidden:TAKEN OVER, enter leaves the rows as they are
- **2026-12-30 06:09 · Berk** — bughunt: pre-existing: internal/tui/inbox.go:1113 - class: the detail of an entry ends in a line break, which clipHeight (modal.go:156) counts as one more line, so a detail that exactly fills the pane loses its last line to '…'; example: a detail of 6 lines in 6 rows does not show its last line, in 7 rows it does; blame: the trailing line break and clipHeight are older than the ticket, and the call at inbox.go:1030, rewritten by the ticket, gave the same before; ran: scratch test on 61a8b5ea1 and with inbox.go of its parent (last line missing in both)
- **2026-12-30 06:09 · Berk** — hunt report: 2 findings, 1 of them change (an edge, no blocker) and 1 pre-existing, both notes on PZ2DQ5 | read whole: internal/tui/inbox.go, inbox_test.go, inboxanswer.go and the release note; of the rest of internal/tui only fitWindow, clipHeight, truncate and the users of the row list | the notification tests pass and a random walk (25 boards, 80 keys each: height, width, cursor in view, unique row ids) found nothing; the whole internal/tui suite was not run, the suite queue was taken by another run
- **2026-12-30 06:09 · Berk** — bughunt: done at 61a8b5ea1 - first hunt, 2 findings (1 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/PZ2DQ5.md internal/tui/inbox.go internal/tui/inbox_test.go
- **2026-12-30 06:09 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 06:10 · Berk** — stop-after-fix set by the worker: the correction is under 50 lines and touches no lock and no parser. The count row that leaves hands the selection to its heading; a detail that exactly fits keeps its last line.
- **2026-12-30 06:10 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 06:11 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 06:11 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 06:11 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 06:18 · Berk** — review: done at bd4f182a2
- **2026-12-30 06:18 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-30 09:19 · Berk** — report: notifications by section, arrows that are true, all bright | signoff, context unknown | open: seen by a person, notes in review-gaps
