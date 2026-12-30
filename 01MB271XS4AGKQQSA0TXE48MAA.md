---
id: 01MB271XS4AGKQQSA0TXE48MAA
title: "Aus einer Notification zu jedem Ticket springen, das darin vorkommt"
status: critique
ready: true
creator: Berk
goal: "Wer in den Notifications eine Ticket-ID liest, kommt mit einer Taste zu diesem Ticket und mit esc zurueck."
context: |-
  Berk am 30.12.2026: wenn in einer Notification ein Ticket erwaehnt wird, soll man hinspringen koennen.
  Heute (0.8.10, internal/tui/inbox.go): enter oeffnet nur das Ticket, um das es im Eintrag geht. Bei einer Frage aus einem Chat (QUESTIONS FROM CHATS) oeffnet enter die Antwort, obwohl dort oft ein Ticket genannt ist. Weitere IDs im Text sind nie erreichbar. Im Chat-Tab gibt es das schon mit der Taste m.
definition-of-done: m auf einem Eintrag oeffnet das genannte Ticket; bei mehreren erscheint die Auswahl wie im Chat; Test
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T00:54:27Z
updated-at: 2026-12-30T07:53:26Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
claimed-by: E48MAA-worker
claimed-at: 2026-12-30T07:32:28Z
outcome-what: "m on a notification opens the ticket it names, in every section and also for questions from chats; with several a list as in the chat, and esc leads back to the same entry."
outcome-why: "Only the ticket an entry is about could be opened, and on a question from a chat enter is taken by the answer."
outcome-resolves: "internal/tui/notetickets.go, wired into keyComms and openChatRef. Checked: nothing is written but the seen mark as before; a ticket that cannot be read shows its error; input: no name, twice the same, whole ID, branch, more tickets than lines; text of others only leads to tickets that exist here."
executed-by: opus-5-6 medium
review-summary: "In the Notification tab, m now collects every ticket an entry is about or names (its own ID, title, text, branch, and the question and options of a chat) and keeps only tickets that exist here. One opens straight away, several show the 'open which?' list the chat already had, which now scrolls in a low window. esc returns to the same entry. Enter and the chat's m use the same opening step: board and ref-only tickets open, a ticket in the logbook days the board shows opens read-only, an older, archived or rejected one stays in Comms and the footer says where it is and which command reads it. A stale file left beside a filed ticket is no longer opened. Seen on the demo board in a real terminal: comment with two tickets, chat question with three, esc back both times, enter still answers the question."
review-gaps: |-
  note: edge: fix-now: internal/tui/notetickets.go:92 - the footer takes the place from the index of the last reload although LoadAnywhere just returned the file: archive a ticket elsewhere while Comms is open, and m and enter say "not on this board, nor filed away here" until the next reload (reproduced); fix: when err == nil take the place from t.Rejected and link.PlaceOf(path), the index only when nothing was found, plus a test that archives after the index is built
  note: elsewhere: internal/tui/model.go:2034 - a key in the ticket detail that opens another ticket uses store.Load: a blocker in the logbook gives "not found", or its left-behind file opens; there before this change, new ticket
test-verdict: "pass: go test ./internal/tui -run 'TestM|Chosen|Chat|Mention|Comms|Inbox|Logbook|Enter|Answer|Missing' green, the new tests fail without the corrections; real board in tmux: m on the entry naming two tickets lists both, enter opens the second, esc leads back to the entry; m on the question from a chat lists three. Failure path: an unknown or filed ticket is named in the footer, nothing opens. Writes nothing new. Item 6 left for the person; whole suite: not run (tests: affected)"
hunt-verdict: "pass: closing hunt done at 39fd2b8cf, 3 readings, 1 blocker found and fixed, 1 small change finding as a note, 1 pre-existing (b on a blocker opens a file left behind); nothing on permissions or secrets"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: criteria 1 to 5 hold in the code, the tests and on the demo board, 6 is the person's; no blocker, one small edge goes back to be closed first"
review-round: 2
review-verdict-gaps: |-
  note: edge: fix-now: internal/tui/notetickets.go:92 - the footer takes the place from the index of the last reload although LoadAnywhere just returned the file: archive a ticket elsewhere while Comms is open, and m and enter say "not on this board, nor filed away here" until the next reload (reproduced); fix: when err == nil take the place from t.Rejected and link.PlaceOf(path), the index only when nothing was found, plus a test that archives after the index is built
  note: elsewhere: internal/tui/model.go:2034 - a key in the ticket detail that opens another ticket uses store.Load: a blocker in the logbook gives "not found", or its left-behind file opens; there before this change, new ticket
review-check: "1. cd ~/code/X_General/jaira-GZ9QM1 && PATH=$HOME/.local/go/bin:$PATH go build -o ~/jaira-demo/jaira-e48 ./cmd/jaira && sed s/jaira-tui6/jaira-e48/ ~/jaira-demo/demo-tui6.sh > ~/jaira-demo/demo-e48.sh && bash ~/jaira-demo/demo-e48.sh  (a throwaway board; wait for 'enter opens the board', press enter)  2. press i, then arrow down 5 times - the cursor is on 'review comment on your pull request' under PR  3. press m - a list 'open which?' shows two tickets, Rate limit the login and Docs for the login  4. press arrow down, enter, then esc - Docs for the login opens, and esc brings you back to the same comment  5. press arrow down 3 times, then m - the cursor is on the chat question 'Which one first?' and the list shows three tickets  6. press enter, then esc - the first ticket opens, and esc brings you back to the same question"
stop-after-fix: "true"
---

# Aus einer Notification zu jedem Ticket springen, das darin vorkommt

## Definition of Done

- [x] m auf einem Eintrag oeffnet das genannte Ticket; bei mehreren erscheint die Auswahl wie im Chat; Test
  proof: internal/tui/notetickets_test.go TestMOpensTheTicketANotificationNames, TestMOnAChatQuestionListsItsTickets
- [x] Das gilt fuer alle Abschnitte, auch fuer Fragen aus Chats; Test
  proof: internal/tui/notetickets_test.go TestMOpensTheTicketANotificationNames (one per kind of section), TestMOnAChatQuestionListsItsTickets
- [x] esc fuehrt zurueck zum selben Eintrag; Test
  proof: internal/tui/notetickets_test.go (each test checks the entry after esc)
- [x] Tickets im Logbook, im Archiv oder nur auf dem Ref oeffnen sich lesend oder sagen, wo sie liegen; Test
  proof: internal/tui/notetickets_test.go TestMOnTicketsOffTheBoard, TestMOpensATicketThatIsOnlyOnItsRef
- [x] Release-Notiz in core/release/notes/<HANDLE>.md; Hilfe (?) stimmt
  proof: core/release/notes/E48MAA.md; line 'i' of the help in internal/tui/view.go
- [ ] seen by a person: m on the notification that names two tickets and on the question from a chat, on the demo board

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] find every known ticket a notification names, in any of its fields
- [x] open it with the chat's list and way back; say where a filed one is
- [x] tests per section, chat question, filed, ref only, low window
- [x] help and release note

## Progress
- **2026-12-30 07:05 · Berk** — decision (worker 2026-12-30): a name counts without @, in either case and inside a branch (feat/a3k9qp), but only if such a ticket exists here. The entry's own ticket comes first. A ticket in the logbook opens to be read while the board shows it (logbook days); an older one, an archived or a rejected one is named in the footer with 'jaira show <id>', because the board's edit keys would act on a detail opened from there.
- **2026-12-30 07:05 · Berk** — decision (worker 2026-12-30): enter on such a notification now does the same instead of a 'not found' window, and stays in Comms.
- **2026-12-30 07:06 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 07:06 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 07:06 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 07:12 · Berk** — bughunt: change: blocker: internal/tui/notetickets.go:73 - class: a ticket that is filed away and still has a stale file under .jaira/tickets (a copy left behind, store.LeftBehind) is opened from that stale file, because store.Load answers with it and the logbook/archive branches below are never reached; example: filed copy is done, left-behind copy says review: m on a notification naming it opens the review copy as a normal open ticket, not read-only (e opens the editor), although the board does not list it and store.LoadAnywhere reads the filed copy (done); same for a filing inside and outside the logbook window. m reaches it only since this change (ticketsIn takes the id from FiledAwayIDs); enter on an entry with that ID did the same before, through the same function now; ran: scratch test in internal/tui with a filed ticket whose older board file was put back, keys m and enter, filed 1 and 60 days ago (4/4 open the stale copy)
- **2026-12-30 07:12 · Berk** — bughunt: change: internal/tui/notetickets.go:41 - class: a handle written directly against letters of a script without spaces is not found, because every unicode letter counts as part of the word; example: "チケット71XQZZを確認" names 71XQZZ and m says "this notification names no ticket that is known here"; ran: scratch test calling ticketsIn with that text (0 tickets; "(71XQZZ)" and "71XQZZ_fix" give 1)
- **2026-12-30 07:12 · Berk** — hunt report: 2 findings, both change, 1 a blocker, notes on E48MAA | read whole: inbox.go, notetickets.go with its test, the release note; NOT read whole: inbox_test.go and view.go (only their hunks in the diff), and of the rest of internal/tui, core/ticket, core/link, core/refsync, core/remote only the functions these call; go test ./internal/tui passes | not checked: a real terminal, only the model driven by key presses
- **2026-12-30 07:12 · Berk** — bughunt: done at 8d6c46827 - first hunt, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/E48MAA.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/notetickets.go internal/tui/notetickets_test.go internal/tui/view.go
- **2026-12-30 07:32 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 07:35 · Berk** — fixed: a ticket is opened through LoadAnywhere, which knows a file left behind beside its filed copy; a handle ends at every letter no ID has
- **2026-12-30 07:36 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 07:36 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 07:36 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 07:38 · Berk** — bughunt: pre-existing: internal/tui/model.go:2034 - class: the detail opens another ticket with store.Load, which sees only the board and takes a file left behind beside its filed copy; example: b on a ticket blocked by one filed in the logbook, with an older file of it still under tickets/, shows the old file in review instead of the filed one in done; without the old file b says 'ticket: not found' although the blocker is in the logbook; blame: 7deb8b94d9, cca6f9e01a (before the ticket); ran: scratch test through go test -overlay that presses b in both cases
- **2026-12-30 07:38 · Berk** — hunt report: 1 finding, 0 change, 1 pre-existing, as a note here | read as a diff: internal/tui/notetickets.go and its test, plus the functions it touches: LoadAnywhere, Load, leftBehind and FiledAwayIDs in core/ticket/store.go, PlaceOf and Lookup in core/link/link.go, Extra in core/refsync/refsync.go, the Comms callers and what fills an entry's ID | not checked: the full suite, only the tests of m, enter and the mentions in internal/tui ran (pass)
- **2026-12-30 07:38 · Berk** — bughunt: done at 39fd2b8cf - fix check, 1 findings (0 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/E48MAA.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/notetickets.go internal/tui/notetickets_test.go internal/tui/view.go
- **2026-12-30 07:44 · Berk** — bughunt: change: internal/tui/notetickets.go:92 - class: where a ticket is gets answered from two readings of different age: LoadAnywhere (line 75) reads the disk now, the footer's place comes from m.linkIndex() as of the last reload, and its path is thrown away; example: an agent logs or archives the ticket in another terminal while Comms is open, then m or enter within the 2 s until the next rescan says 'X is not on this board, nor filed away here', although LoadAnywhere has just returned its file in the logbook or archive; the same key after the reload is right. By reading, a rejection that only changed a ref can do the same for up to 30 s (refReadEvery). m.logged (line 84) is as old, so a freshly logged ticket does not open either. Not a blocker: only the footer text, nothing is written, and it corrects itself at the next reload; ran: scratch test in internal/tui, m.linkIndex() then store.Archive/Logbook/Reject then m and enter (wrong in 8 of 8, right after reload in 8 of 8)
- **2026-12-30 07:44 · Berk** — hunt report: 1 finding (1 change, 0 blockers), a note on E48MAA | read whole: notetickets.go, notetickets_test.go, inbox.go, the release note; of inbox_test.go and view.go only the changed hunks and the helpers they use, of the rest of internal/tui, core/ticket, core/link, core/inbox, core/refsync and core/remote only the functions the change calls or is called by | not checked: the ref-only half of the finding (30 s) was read, not run; no real terminal, only rendered output at widths 10-200 and heights 4-29 (no crash); the touched tests pass with -race -count=3, the whole suite was not run
- **2026-12-30 07:44 · Berk** — bughunt: done at 39fd2b8cf - closing hunt, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/E48MAA.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/notetickets.go internal/tui/notetickets_test.go internal/tui/view.go
- **2026-12-30 07:45 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 07:51 · Berk** — review: done at 39fd2b8cf
- **2026-12-30 07:51 · Berk** — review: fix-now: internal/tui/notetickets.go:92 - when LoadAnywhere found the ticket, take the place for the footer from t.Rejected and link.PlaceOf(path) instead of the index of the last reload; test: build the index, archive the ticket, then m and enter name the archive
- **2026-12-30 07:51 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-30 07:53 · Berk** — stop-after-fix set by the worker: the correction is under 50 lines and touches no lock and no parser. The place in the footer comes from the file just read.
- **2026-12-30 07:53 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
