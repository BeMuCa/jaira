---
id: 01MB271J56NWN8B5ZP9QDNKCYF
title: "Beim Ablehnen mit R fragt ein Fenster nach und erklaert, was passiert"
status: signoff
ready: true
creator: Berk
goal: "Wer auf dem Board R drueckt, sieht erst ein Fenster, das erklaert, was Ablehnen bewirkt, und lehnt nur mit einer zweiten, bewussten Taste ab."
context: |-
  Berk am 30.12.2026: traut sich nicht, R zu druecken, weil das Ticket sofort abgelehnt sein koennte.
  Heute (internal/tui/model.go, startReject/confirmReject): R oeffnet nur eine Eingabezeile ganz unten, enter lehnt ab, eine Begruendung ist Pflicht. Was mit dem Ticket geschieht, steht nirgends.
  Wunsch: Fenster mit optionaler Begruendung, y = ablehnen, x = abbrechen, dazu ein Satz wie 'Bist du sicher? Es landet dann in ...'.
  Achtung: y und x sind auch Buchstaben der Begruendung. Vorschlag: erst die Begruendung tippen, enter geht zu den Knoepfen, dort gelten y und x; esc bricht immer ab.
  Ziel des Tickets: mit Datei im Checkout wandert es nach .jaira/archive/, ohne Datei wird es auf seinem Ref als abgelehnt markiert. Es wird nichts geloescht.
definition-of-done: "R oeffnet ein Fenster mit ID und Titel, einem Satz, wohin das Ticket geht und wie man es zurueckholt, einem Feld fuer die Begruendung und den Knoepfen ablehnen (y) und abbrechen (x); Test"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T00:54:15Z
updated-at: 2026-12-30T09:19:31Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
claimed-by: DNKCYF-worker
claimed-at: 2026-12-30T05:35:19Z
outcome-what: "R opens a window: ID, title, where the ticket goes and how it comes back, a field for the reason and the buttons y reject and x cancel. enter goes from the reason to the buttons; only y there rejects, esc cancels everywhere."
outcome-why: "R opened one line at the bottom where enter rejected at once, and nothing said what happens to the ticket."
outcome-resolves: "Window and keys in internal/tui/reject.go; confirmReject takes an empty reason. Checked: concurrency (a ticket changed meanwhile is refused as before), error paths (a failed ref write says nothing was written), input (paste, y and x as letters, long reason, low window), permissions unchanged."
executed-by: opus-5-6 medium
review-summary: "Delta review from ea30a99d1 (13 changed lines), on top of the full first review. R opens a window that names the ticket, says where it goes and how it comes back, and takes a reason; enter leads to the buttons, only y there rejects, x or esc cancels. New since the first review: where the window is too narrow for both buttons on one line they stand under each other, so cancel is no longer cut at 30 columns, and the window test has a 30x24 case. That answers the one fix-now finding."
review-gaps: |-
  note: edge: internal/tui/reject.go:88 - in a terminal under 38 columns and at most 12 rows both buttons vanish: stacked they need 5 lines with the head and one reason line, the window has 4, and "…" stands in their place (run at 30x10, 36x12, 37x12; from 38 columns up both are there at every height tried). The keys still work and nothing is written wrongly; before the fix one cut button row was left there. Fix: drop the title line when the room is negative, and add 30x12 to TestTheRejectWindowSaysWhatHappens
  note: limit: in a low window (60x14, 120x8) the explanation is shortened or left out so that the buttons and the end of the reason stay in view; the comment on rejectWindow says so
  note: elsewhere: internal/tui/model.go:2367 (notify) - a background error message that arrives while a reason is typed closes the window and drops the text, and the next letters run as board keys (q closes the message, x archives the card under the cursor; jaira restore undoes it). The old prompt did the same; new ticket
test-verdict: "pass: go test ./internal/tui -run 'Reject|EveryScreen|Unseen' green after the fix, 30x24 included; item 7 left for the person; whole suite: not run"
hunt-verdict: "pass: stop-after-fix, no hunt in round 2"
review-verdict: "accept: the fix-now finding is closed, items 1 to 6 are met and tested, no blocker; one small edge left (no buttons under 38 columns at 12 rows or fewer); item 7 waits for the person"
review-round: 2
review-verdict-gaps: |-
  note: edge: internal/tui/reject.go:88 - in a terminal under 38 columns and at most 12 rows both buttons vanish: stacked they need 5 lines with the head and one reason line, the window has 4, and "…" stands in their place (run at 30x10, 36x12, 37x12; from 38 columns up both are there at every height tried). The keys still work and nothing is written wrongly; before the fix one cut button row was left there. Fix: drop the title line when the room is negative, and add 30x12 to TestTheRejectWindowSaysWhatHappens
  note: limit: in a low window (60x14, 120x8) the explanation is shortened or left out so that the buttons and the end of the reason stay in view; the comment on rejectWindow says so
  note: elsewhere: internal/tui/model.go:2367 (notify) - a background error message that arrives while a reason is typed closes the window and drops the text, and the next letters run as board keys (q closes the message, x archives the card under the cursor; jaira restore undoes it). The old prompt did the same; new ticket
review-check: "1. im Terminal ~/jaira-demo/demo-tui6.sh starten, warten bis 'enter opens the board' da steht, enter - ein Wegwerf-Board mit vier Tickets, nichts davon ist echt; ein neuer Start stellt alles wieder her  2. R druecken - ein Fenster nennt das Ticket, sagt wohin es geht und wie man es zurueckholt  3. yx tippen - beide Buchstaben stehen in der Begruendung, sonst passiert nichts  4. zweimal enter - die Knoepfe leuchten, das Ticket ist noch da  5. x - das Fenster ist zu, das Ticket ist noch da  6. auf 'Reject me: a ticket with a file' gehen, R, enter, y - die Meldung sagt 'no reason given' und nennt die Datei fuer jaira restore; esc  7. auf 'Reject me: a ticket only on its ref' gehen, R - hier steht statt des Archivs der Ref und 'jaira pull'; esc"
round: 2
back-from: review
back-by: lane
back-count: 1
stop-after-fix: "true"
given-back: 0 before round 2
---

# Beim Ablehnen mit R fragt ein Fenster nach und erklaert, was passiert

## Definition of Done

- [x] R oeffnet ein Fenster mit ID und Titel, einem Satz, wohin das Ticket geht und wie man es zurueckholt, einem Feld fuer die Begruendung und den Knoepfen ablehnen (y) und abbrechen (x); Test
  proof: internal/tui/reject_test.go TestTheRejectWindowSaysWhatHappens
- [x] y und x lassen sich in der Begruendung normal tippen und loesen dort nichts aus; esc bricht ueberall ab; Test
  proof: internal/tui/reject_test.go TestRejectKeysBeforeAndOnTheButtons
- [x] Ohne Begruendung geht es auch; das Archiv sagt dann, dass keine angegeben wurde; Test
  proof: internal/tui/reject_test.go TestRejectWithoutAReasonSaysSo
- [x] Nichts wird vor der zweiten Taste geschrieben; Test, auch fuer ein Ticket nur auf seinem Ref
  proof: internal/tui/reject_test.go TestRejectKeysBeforeAndOnTheButtons; rejectref_test.go TestRejectACardThatLivesOnlyOnItsRef (ref read before y)
- [x] Bei 60 Spalten bleibt das Fenster lesbar
  proof: internal/tui/reject_test.go TestTheRejectWindowSaysWhatHappens at 60x24 and 60x14; fitwindow_test.go TestEveryScreenFitsTheTerminal/reject
- [x] Release-Notiz in core/release/notes/<HANDLE>.md; Hilfe (?) stimmt
  proof: core/release/notes/DNKCYF.md; help line in internal/tui/view.go ('R: a window asks, then rejects it with a reason')
- [ ] seen by a person: the window of R on the demo board, once with y and x typed into the reason

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] a window with two steps in reject.go: reason, then the buttons y and x
- [x] say where the ticket goes, by file or ref only
- [x] no reason: write 'no reason given'
- [x] tests: keys, sizes, both kinds of ticket, nothing written before y
- [x] help and release note

## Progress
- **2026-12-30 05:35 · Berk** — decision (worker 2026-12-30): enter on the buttons does nothing, so two enters never reject; backspace there goes back to the reason. Without a reason rejected-why says 'no reason given'. 'jaira reject' keeps asking for --why.
- **2026-12-30 05:36 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 05:38 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 05:38 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 05:46 · Berk** — bughunt: pre-existing: internal/tui/model.go:1427 (also 1412 wentOnMsg; notify default 2367) - class: a background message takes the keys of a text prompt that is open, and the prompt is not returned to; notify sends modeReject, modeCreate, modeFilter and modeDelete back to the board, only modeSendBack and modeEdit are kept. The letters still being typed close the message (q) and then run as board commands. Example: R, type "no ", a fetch fails with an error other than unreachable, keep typing "queue exists": q closes the message and the x archives the ticket under the cursor without asking; the typed reason is dropped. blame: 9f6e62955, 94af63817, 95a04de58 (all before the ticket; the reject prompt took typed text the same way before); ran: scratch go test sending refFetchedMsg{err} into the open window (ticket file gone, message "Archived ...")
- **2026-12-30 05:46 · Berk** — bughunt: change: internal/tui/reject.go:77 - class: the button row is not fitted to the window width, unlike every other line of the window; example: in a terminal under 38 columns the row is cut, "[ y reject ]  [ x ca" at 30 columns, so the cancel button is unreadable (the esc cancel hint below it stays); no blocker, nothing is written wrongly; ran: scratch go test rendering View() at 20 to 150 columns by 6 to 40 rows (cut at 20 and 30, whole from 38 up)
- **2026-12-30 05:46 · Berk** — hunt report: 2 findings, 1 change (no blocker), 1 pre-existing, both notes on DNKCYF | read whole: the 7 listed files; read in part: modal.go, keylayout.go, paste.go, refs.go, Store.Reject and Syncer.Reject | not checked: the rest of the internal/tui package was not read whole; no real terminal was driven, only the model through go test; the full suite was not run
- **2026-12-30 05:46 · Berk** — bughunt: done at ea30a99d1 - first hunt, 2 findings (1 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/DNKCYF.md internal/tui/fitwindow_test.go internal/tui/model.go internal/tui/reject.go internal/tui/reject_test.go internal/tui/rejectref_test.go internal/tui/view.go
- **2026-12-30 05:47 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 05:49 · Berk** — review: done at ea30a99d1
- **2026-12-30 05:49 · Berk** — review: fix-now: internal/tui/reject.go:77 - put [ y reject ] and [ x cancel ] on two lines when they do not fit the window width (terminal under 38 columns), and add a narrow size to TestTheRejectWindowSaysWhatHappens
- **2026-12-30 05:49 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-30 05:52 · Berk** — stop-after-fix set by the worker: the correction is under 50 lines and touches no lock and no parser. The buttons stand under each other where a line does not hold both.
- **2026-12-30 05:52 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 05:52 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 05:52 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 05:52 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 05:58 · Berk** — review: done at 9059d7cfa
- **2026-12-30 05:58 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-30 09:19 · Berk** — report: R asks in a window before it rejects | signoff, context unknown | open: seen by a person, notes in review-gaps
